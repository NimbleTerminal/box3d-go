package box3d_test

import (
	"errors"
	"math"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

// qsBodyType returns the BodyType of the body that owns shape.
func qsBodyType(t *testing.T, shape box3d.Shape) box3d.BodyType {
	t.Helper()
	body, err := shape.Body()
	if err != nil {
		t.Fatalf("Shape.Body: %v", err)
	}
	bt, err := body.Type()
	if err != nil {
		t.Fatalf("Body.Type: %v", err)
	}
	return bt
}

func qsSortedShapes(shapes []box3d.Shape) []uint64 {
	out := make([]uint64, len(shapes))
	for i, s := range shapes {
		out[i] = s.Store()
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func qsEqualU64(a, b []uint64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func qsNear(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

func qsSphereProxy(t *testing.T, radius float32) box3d.ShapeProxy {
	t.Helper()
	p, err := box3d.MakeSphereProxy(box3d.Sphere{Radius: radius})
	if err != nil {
		t.Fatalf("MakeSphereProxy: %v", err)
	}
	return p
}

// qsMixedScene builds a static ground and pillar, a kinematic sphere, and a dynamic box.
func qsMixedScene(t *testing.T, w box3d.World, withMovers bool) (ground, pillar box3d.Shape) {
	t.Helper()
	groundBody := addStaticGround(t, w)
	shapes, err := groundBody.Shapes()
	if err != nil || len(shapes) != 1 {
		t.Fatalf("ground.Shapes = %d, %v", len(shapes), err)
	}
	ground = shapes[0]

	pdef := box3d.DefaultBodyDef()
	pdef.Type = box3d.StaticBody
	pdef.Position = box3d.Pos{X: 5, Z: 1}
	pillarBody, err := w.CreateBody(pdef)
	if err != nil {
		t.Fatalf("CreateBody(pillar): %v", err)
	}
	pillar, err = pillarBody.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(0.5, 0.5, 1))
	if err != nil {
		t.Fatalf("CreateBoxShape(pillar): %v", err)
	}
	if !withMovers {
		return ground, pillar
	}

	ddef := box3d.DefaultBodyDef()
	ddef.Type = box3d.DynamicBody
	ddef.Position = box3d.Pos{Z: 3}
	ddef.GravityScale = 0
	dyn, err := w.CreateBody(ddef)
	if err != nil {
		t.Fatalf("CreateBody(dynamic): %v", err)
	}
	if _, err := dyn.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5)); err != nil {
		t.Fatalf("CreateBoxShape(dynamic): %v", err)
	}

	kdef := box3d.DefaultBodyDef()
	kdef.Type = box3d.KinematicBody
	kdef.Position = box3d.Pos{X: -5, Z: 1}
	kin, err := w.CreateBody(kdef)
	if err != nil {
		t.Fatalf("CreateBody(kinematic): %v", err)
	}
	if _, err := kin.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Radius: 0.5}); err != nil {
		t.Fatalf("CreateSphereShape(kinematic): %v", err)
	}
	return ground, pillar
}

func TestStaticOnlyWorldQueriesIgnoreMovingBodies(t *testing.T) {
	w := newZUpWorld(t, 1)
	ground, pillar := qsMixedScene(t, w, true)
	filter := box3d.DefaultQueryFilter()
	everything := box3d.AABB{
		LowerBound: box3d.Vec3{X: -20, Y: -20, Z: -1},
		UpperBound: box3d.Vec3{X: 20, Y: 20, Z: 10},
	}

	// OverlapAABB: the general query sees all four shapes, the static one only the static two.
	all, _, err := w.AppendOverlapAABB(nil, everything, filter)
	if err != nil || len(all) != 4 {
		t.Fatalf("AppendOverlapAABB = %d shapes, %v, want 4", len(all), err)
	}
	static, stats, err := w.AppendOverlapAABBStatic(nil, everything, filter)
	if err != nil {
		t.Fatalf("AppendOverlapAABBStatic: %v", err)
	}
	if want := qsSortedShapes([]box3d.Shape{ground, pillar}); !qsEqualU64(qsSortedShapes(static), want) {
		t.Fatalf("AppendOverlapAABBStatic = %v, want ground and pillar %v", qsSortedShapes(static), want)
	}
	if stats.LeafVisits < 2 {
		t.Fatalf("AppendOverlapAABBStatic stats = %+v, want at least 2 leaf visits", stats)
	}
	for _, s := range static {
		if bt := qsBodyType(t, s); bt != box3d.StaticBody {
			t.Fatalf("static-only overlap returned a shape on a %v body", bt)
		}
	}

	// The callback form reports the same shapes and stops when asked to.
	var visited []box3d.Shape
	if _, err := w.OverlapAABBStatic(everything, filter, func(s box3d.Shape) bool {
		visited = append(visited, s)
		return true
	}); err != nil {
		t.Fatalf("OverlapAABBStatic: %v", err)
	}
	if !qsEqualU64(qsSortedShapes(visited), qsSortedShapes(static)) {
		t.Fatalf("OverlapAABBStatic visited %v, want %v", qsSortedShapes(visited), qsSortedShapes(static))
	}
	calls := 0
	if _, err := w.OverlapAABBStatic(everything, filter, func(box3d.Shape) bool {
		calls++
		return false
	}); err != nil || calls != 1 {
		t.Fatalf("OverlapAABBStatic early stop: calls=%d err=%v, want 1 call", calls, err)
	}

	// OverlapShape: a sphere on the dynamic box overlaps it generally, but nothing static.
	ball := qsSphereProxy(t, 0.4)
	onBox := box3d.Pos{Z: 3}
	if hits, _, err := w.AppendOverlapShape(nil, onBox, ball, filter); err != nil || len(hits) != 1 || qsBodyType(t, hits[0]) != box3d.DynamicBody {
		t.Fatalf("AppendOverlapShape on the dynamic box = %d hits, %v", len(hits), err)
	}
	if hits, _, err := w.AppendOverlapShapeStatic(nil, onBox, ball, filter); err != nil || len(hits) != 0 {
		t.Fatalf("AppendOverlapShapeStatic on the dynamic box = %d hits, %v, want 0", len(hits), err)
	}
	onPillar := box3d.Pos{X: 5, Z: 1}
	if hits, _, err := w.AppendOverlapShapeStatic(nil, onPillar, ball, filter); err != nil || len(hits) != 1 || hits[0] != pillar {
		t.Fatalf("AppendOverlapShapeStatic on the pillar = %v, %v, want the pillar", hits, err)
	}
	visited = visited[:0]
	if _, err := w.OverlapShapeStatic(onPillar, ball, filter, func(s box3d.Shape) bool {
		visited = append(visited, s)
		return true
	}); err != nil || len(visited) != 1 || visited[0] != pillar {
		t.Fatalf("OverlapShapeStatic on the pillar = %v, %v", visited, err)
	}

	// CastRay straight down through the dynamic box: the static cast only reports the ground.
	from := box3d.Pos{Z: 8}
	down := box3d.Vec3{Z: -10}
	rayAll, _, err := w.AppendCastRay(nil, from, down, filter)
	if err != nil || len(rayAll) != 2 {
		t.Fatalf("AppendCastRay = %d hits, %v, want the box and the ground", len(rayAll), err)
	}
	rayStatic, _, err := w.AppendCastRayStatic(nil, from, down, filter)
	if err != nil || len(rayStatic) != 1 || rayStatic[0].Shape != ground {
		t.Fatalf("AppendCastRayStatic = %+v, %v, want only the ground", rayStatic, err)
	}
	if hit := rayStatic[0]; !qsNear(hit.Fraction, 0.8, 1e-4) || !qsNear(hit.Normal.Z, 1, 1e-4) || !qsNear(float32(hit.Point.Z), 0, 1e-3) {
		t.Fatalf("AppendCastRayStatic ground hit = %+v, want fraction 0.8 at z=0 with +Z normal", hit)
	}
	// The closest-hit clipping callback works the same way as on CastRay.
	closest := float32(1)
	var closestShape box3d.Shape
	if _, err := w.CastRayStatic(from, down, filter, func(hit box3d.CastHit) float32 {
		closest, closestShape = hit.Fraction, hit.Shape
		return hit.Fraction
	}); err != nil || closestShape != ground || !qsNear(closest, 0.8, 1e-4) {
		t.Fatalf("CastRayStatic closest = %v on %v, %v", closest, closestShape, err)
	}

	// CastShape: the swept sphere reaches the dynamic box first generally, the ground statically.
	shapeAll, _, err := w.AppendCastShape(nil, from, ball, down, filter)
	if err != nil || len(shapeAll) != 2 {
		t.Fatalf("AppendCastShape = %d hits, %v, want the box and the ground", len(shapeAll), err)
	}
	shapeStatic, _, err := w.AppendCastShapeStatic(nil, from, ball, down, filter)
	if err != nil || len(shapeStatic) != 1 || shapeStatic[0].Shape != ground {
		t.Fatalf("AppendCastShapeStatic = %+v, %v, want only the ground", shapeStatic, err)
	}
	// The sphere surface (radius 0.4) touches z=0 after travelling 7.6 of 10.
	if got := shapeStatic[0].Fraction; !qsNear(got, 0.76, 2e-3) {
		t.Fatalf("AppendCastShapeStatic ground fraction = %v, want about 0.76", got)
	}
	closest = 1
	if _, err := w.CastShapeStatic(from, ball, down, filter, func(hit box3d.CastHit) float32 {
		closest, closestShape = hit.Fraction, hit.Shape
		return hit.Fraction
	}); err != nil || closestShape != ground || !qsNear(closest, 0.76, 2e-3) {
		t.Fatalf("CastShapeStatic closest = %v on %v, %v", closest, closestShape, err)
	}

	// A query filter still applies to static shapes.
	none := box3d.QueryFilter{CategoryBits: 1, MaskBits: 0}
	if hits, _, err := w.AppendOverlapAABBStatic(nil, everything, none); err != nil || len(hits) != 0 {
		t.Fatalf("AppendOverlapAABBStatic with an empty mask = %d hits, %v", len(hits), err)
	}

	// A proxy with more than 64 points is accepted by both forms (the limit is MaxShapeCastPoints).
	pts := make([]box3d.Vec3, 100)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / float64(len(pts))
		pts[i] = box3d.Vec3{X: 0.3 * float32(math.Cos(a)), Y: 0.3 * float32(math.Sin(a)), Z: 0.05 * float32(i%2)}
	}
	big, err := box3d.MakeProxy(pts, 0.05)
	if err != nil {
		t.Fatalf("MakeProxy(100 points): %v", err)
	}
	if hits, _, err := w.AppendOverlapShapeStatic(nil, onPillar, big, filter); err != nil || len(hits) != 1 || hits[0] != pillar {
		t.Fatalf("AppendOverlapShapeStatic with a 100-point proxy = %v, %v", hits, err)
	}
	if hits, _, err := w.AppendOverlapShape(nil, onPillar, big, filter); err != nil || len(hits) != 1 || hits[0] != pillar {
		t.Fatalf("AppendOverlapShape with a 100-point proxy = %v, %v", hits, err)
	}
	if hits, _, err := w.AppendCastShapeStatic(nil, from, big, down, filter); err != nil || len(hits) != 1 || hits[0].Shape != ground {
		t.Fatalf("AppendCastShapeStatic with a 100-point proxy = %+v, %v", hits, err)
	}
	// The body and standalone forms take the same large proxy.
	pillarBody, err := pillar.Body()
	if err != nil {
		t.Fatalf("pillar.Body: %v", err)
	}
	pillarXf := box3d.Transform{P: onPillar, Q: box3d.IdentityQuat()}
	if ov, err := pillarBody.OverlapShape(onPillar, big, filter, pillarXf); err != nil || !ov {
		t.Fatalf("Body.OverlapShape with a 100-point proxy = %v, %v, want an overlap", ov, err)
	}
	if res, err := pillarBody.CastShape(box3d.Pos{X: 5, Z: 8}, big, down, filter, 1, false, pillarXf); err != nil || !res.Hit || res.Shape != pillar {
		t.Fatalf("Body.CastShape with a 100-point proxy = %+v, %v, want a hit on the pillar", res, err)
	}
	target := box3d.Sphere{Center: box3d.Vec3{Z: -5}, Radius: 1}
	out, err := box3d.ShapeCastSphere(target, box3d.ShapeCastInput{Proxy: big, Translation: box3d.Vec3{Z: -10}, MaxFraction: 1})
	if err != nil || !out.Hit || !qsNear(out.Fraction, 0.395, 0.01) {
		t.Fatalf("ShapeCastSphere with a 100-point proxy = %+v, %v, want a hit at about 0.395", out, err)
	}
	if ov, err := box3d.OverlapSphere(box3d.Sphere{Radius: 1}, box3d.LocalTransform{Q: box3d.IdentityQuat()}, big); err != nil || !ov {
		t.Fatalf("OverlapSphere with a 100-point proxy = %v, %v, want an overlap", ov, err)
	}
}

func TestStaticOnlyQueriesMatchGeneralQueriesOnStaticScene(t *testing.T) {
	w := newZUpWorld(t, 1)
	qsMixedScene(t, w, false)
	filter := box3d.DefaultQueryFilter()
	ball := qsSphereProxy(t, 0.3)

	boxes := []box3d.AABB{
		{LowerBound: box3d.Vec3{X: -20, Y: -20, Z: -1}, UpperBound: box3d.Vec3{X: 20, Y: 20, Z: 10}},
		{LowerBound: box3d.Vec3{X: 4, Y: -1, Z: 0.5}, UpperBound: box3d.Vec3{X: 6, Y: 1, Z: 1.5}},
		{LowerBound: box3d.Vec3{X: -3, Y: -3, Z: 5}, UpperBound: box3d.Vec3{X: -2, Y: -2, Z: 6}},
	}
	for i, b := range boxes {
		gen, _, err1 := w.AppendOverlapAABB(nil, b, filter)
		sta, _, err2 := w.AppendOverlapAABBStatic(nil, b, filter)
		if err1 != nil || err2 != nil || !qsEqualU64(qsSortedShapes(gen), qsSortedShapes(sta)) {
			t.Fatalf("box %d: OverlapAABB %v (%v) vs static %v (%v)", i, qsSortedShapes(gen), err1, qsSortedShapes(sta), err2)
		}
	}

	origins := []box3d.Pos{{X: 5, Z: 1}, {X: 0, Z: 0.1}, {X: 0, Z: 7}}
	for i, o := range origins {
		gen, _, err1 := w.AppendOverlapShape(nil, o, ball, filter)
		sta, _, err2 := w.AppendOverlapShapeStatic(nil, o, ball, filter)
		if err1 != nil || err2 != nil || !qsEqualU64(qsSortedShapes(gen), qsSortedShapes(sta)) {
			t.Fatalf("origin %d: OverlapShape %v (%v) vs static %v (%v)", i, qsSortedShapes(gen), err1, qsSortedShapes(sta), err2)
		}
	}

	sameHits := func(label string, gen, sta []box3d.CastHit) {
		t.Helper()
		if len(gen) != len(sta) {
			t.Fatalf("%s: %d general hits vs %d static hits", label, len(gen), len(sta))
		}
		byShape := func(h []box3d.CastHit) {
			sort.Slice(h, func(i, j int) bool { return h[i].Shape.Store() < h[j].Shape.Store() })
		}
		byShape(gen)
		byShape(sta)
		for i := range gen {
			if gen[i] != sta[i] {
				t.Fatalf("%s: hit %d differs:\n  general %+v\n  static  %+v", label, i, gen[i], sta[i])
			}
		}
	}
	rays := []struct {
		from box3d.Pos
		move box3d.Vec3
	}{
		{box3d.Pos{Z: 8}, box3d.Vec3{Z: -10}},
		{box3d.Pos{X: -2, Z: 1}, box3d.Vec3{X: 12}},
		{box3d.Pos{X: 5, Y: 0.2, Z: 6}, box3d.Vec3{Z: -9}},
		{box3d.Pos{X: 0, Z: 4}, box3d.Vec3{X: 3}},
	}
	for i, r := range rays {
		gen, _, err1 := w.AppendCastRay(nil, r.from, r.move, filter)
		sta, _, err2 := w.AppendCastRayStatic(nil, r.from, r.move, filter)
		if err1 != nil || err2 != nil {
			t.Fatalf("ray %d: %v / %v", i, err1, err2)
		}
		sameHits("ray", gen, sta)

		genS, _, err1 := w.AppendCastShape(nil, r.from, ball, r.move, filter)
		staS, _, err2 := w.AppendCastShapeStatic(nil, r.from, ball, r.move, filter)
		if err1 != nil || err2 != nil {
			t.Fatalf("shape cast %d: %v / %v", i, err1, err2)
		}
		sameHits("shape cast", genS, staS)
	}
}

func TestStaticOnlyQueriesRunWhileWorldIsStepping(t *testing.T) {
	w := newZUpWorld(t, 4)
	ground := addStaticGround(t, w)
	groundShapes, err := ground.Shapes()
	if err != nil || len(groundShapes) != 1 {
		t.Fatalf("ground.Shapes = %d, %v", len(groundShapes), err)
	}
	groundShape := groundShapes[0]
	if err := groundShape.EnablePreSolveEvents(true); err != nil {
		t.Fatalf("EnablePreSolveEvents(ground): %v", err)
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{Z: 0.6}
	ball, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	sdef := box3d.DefaultShapeDef()
	sdef.EnablePreSolveEvents = true
	if _, err := ball.CreateSphereShape(sdef, box3d.Sphere{Radius: 0.5}); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}

	filter := box3d.DefaultQueryFilter()
	proxy := qsSphereProxy(t, 0.2)
	region := box3d.AABB{LowerBound: box3d.Vec3{X: -1, Y: -1, Z: -1}, UpperBound: box3d.Vec3{X: 1, Y: 1, Z: 1}}
	from := box3d.Pos{Z: 5}
	down := box3d.Vec3{Z: -10}

	var (
		preSolveCalls  atomic.Int64
		staticOK       atomic.Int64
		generalLocked  atomic.Int64
		bodyLocked     atomic.Int64
		mutationLocked atomic.Int64
		failure        atomic.Value
	)
	fail := func(msg string) { failure.CompareAndSwap(nil, msg) }

	// Every static-only form must work from inside a mid-step callback, where the general
	// queries, the body queries, and mutations all report ErrWorldLocked.
	if err := w.SetPreSolveCallback(func(sA, sB box3d.Shape, _ box3d.Pos, _ box3d.Vec3) bool {
		preSolveCalls.Add(1)

		hits, _, err := w.AppendCastRayStatic(nil, from, down, filter)
		if err != nil || len(hits) != 1 || hits[0].Shape != groundShape {
			fail("AppendCastRayStatic inside PreSolve: unexpected result")
			return true
		}
		if s, _, err := w.AppendOverlapAABBStatic(nil, region, filter); err != nil || len(s) != 1 || s[0] != groundShape {
			fail("AppendOverlapAABBStatic inside PreSolve: unexpected result")
			return true
		}
		if s, _, err := w.AppendOverlapShapeStatic(nil, box3d.Pos{Z: 0.1}, proxy, filter); err != nil || len(s) != 1 || s[0] != groundShape {
			fail("AppendOverlapShapeStatic inside PreSolve: unexpected result")
			return true
		}
		if c, _, err := w.AppendCastShapeStatic(nil, from, proxy, down, filter); err != nil || len(c) != 1 || c[0].Shape != groundShape {
			fail("AppendCastShapeStatic inside PreSolve: unexpected result")
			return true
		}
		n := 0
		if _, err := w.CastRayStatic(from, down, filter, func(box3d.CastHit) float32 { n++; return 1 }); err != nil || n != 1 {
			fail("CastRayStatic inside PreSolve: unexpected result")
			return true
		}
		staticOK.Add(1)

		if _, _, err := w.AppendCastRay(nil, from, down, filter); errors.Is(err, box3d.ErrWorldLocked) {
			generalLocked.Add(1)
		}
		if _, err := ball.CastRay(from, down, filter, 1, box3d.Transform{}); errors.Is(err, box3d.ErrWorldLocked) {
			bodyLocked.Add(1)
		}
		if _, err := ball.TimeOfImpactMover(from, box3d.NewCapsuleZ(0.2, 0.2), down, filter, box3d.Transform{}, box3d.Transform{}); !errors.Is(err, box3d.ErrWorldLocked) {
			fail("TimeOfImpactMover inside PreSolve: want ErrWorldLocked")
		}
		if _, err := w.CreateBody(box3d.DefaultBodyDef()); errors.Is(err, box3d.ErrWorldLocked) {
			mutationLocked.Add(1)
		}
		return true
	}); err != nil {
		t.Fatalf("SetPreSolveCallback: %v", err)
	}

	// Meanwhile another goroutine keeps issuing static-only queries across whole steps. js/wasm is
	// single-threaded, and a goroutine that never blocks would keep a mid-step callback from
	// returning to JavaScript, so there the mid-step callback above is the only concurrent caller.
	stop := make(chan struct{})
	var wg sync.WaitGroup
	var concurrent atomic.Int64
	wg.Add(1)
	go func() {
		defer wg.Done()
		if runtime.GOARCH == "wasm" {
			return
		}
		var hits []box3d.CastHit
		var shapes []box3d.Shape
		for {
			select {
			case <-stop:
				return
			default:
			}
			var err error
			if hits, _, err = w.AppendCastRayStatic(hits[:0], from, down, filter); err != nil || len(hits) != 1 || hits[0].Shape != groundShape {
				fail("concurrent AppendCastRayStatic: unexpected result")
				return
			}
			if shapes, _, err = w.AppendOverlapAABBStatic(shapes[:0], region, filter); err != nil || len(shapes) != 1 {
				fail("concurrent AppendOverlapAABBStatic: unexpected result")
				return
			}
			concurrent.Add(1)
		}
	}()

	for i := 0; i < 120; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			close(stop)
			wg.Wait()
			t.Fatalf("Step(%d): %v", i, err)
		}
	}
	close(stop)
	wg.Wait()

	if msg := failure.Load(); msg != nil {
		t.Fatal(msg)
	}
	if runtime.GOARCH != "wasm" && concurrent.Load() == 0 {
		t.Fatalf("the concurrent goroutine never completed a static-only query")
	}
	if preSolveCalls.Load() == 0 {
		t.Fatalf("PreSolveCallback never ran, so the mid-step path was not exercised")
	}
	if staticOK.Load() != preSolveCalls.Load() {
		t.Fatalf("static-only queries succeeded in %d of %d PreSolve calls", staticOK.Load(), preSolveCalls.Load())
	}
	if generalLocked.Load() != preSolveCalls.Load() || bodyLocked.Load() != preSolveCalls.Load() || mutationLocked.Load() != preSolveCalls.Load() {
		t.Fatalf("inside %d PreSolve calls: general query locked %d, body query locked %d, mutation locked %d",
			preSolveCalls.Load(), generalLocked.Load(), bodyLocked.Load(), mutationLocked.Load())
	}

	// A static-only query in flight still blocks mutations, like any other query.
	if _, err := w.OverlapAABBStatic(region, filter, func(box3d.Shape) bool {
		if _, err := w.CreateBody(box3d.DefaultBodyDef()); !errors.Is(err, box3d.ErrWorldLocked) {
			fail("CreateBody inside a static-only visitor: want ErrWorldLocked")
		}
		return true
	}); err != nil {
		t.Fatalf("OverlapAABBStatic: %v", err)
	}
	if msg := failure.Load(); msg != nil {
		t.Fatal(msg)
	}
	if _, err := w.CreateBody(box3d.DefaultBodyDef()); err != nil {
		t.Fatalf("CreateBody after the queries finished: %v", err)
	}
}

func TestStaticOnlyQueriesRejectBadInput(t *testing.T) {
	w := newZUpWorld(t, 1)
	qsMixedScene(t, w, false)
	filter := box3d.DefaultQueryFilter()
	ball := qsSphereProxy(t, 0.3)
	nan := float32(math.NaN())
	okBox := box3d.AABB{LowerBound: box3d.Vec3{X: -1, Y: -1, Z: -1}, UpperBound: box3d.Vec3{X: 1, Y: 1, Z: 1}}
	overlapFn := func(box3d.Shape) bool { return true }
	castFn := func(box3d.CastHit) float32 { return 1 }

	if _, err := w.OverlapAABBStatic(okBox, filter, nil); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("OverlapAABBStatic(nil fn) = %v, want ErrInvalidConfig", err)
	}
	if _, err := w.OverlapShapeStatic(box3d.Pos{}, ball, filter, nil); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("OverlapShapeStatic(nil fn) = %v, want ErrInvalidConfig", err)
	}
	if _, err := w.CastRayStatic(box3d.Pos{}, box3d.Vec3{Z: -1}, filter, nil); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("CastRayStatic(nil fn) = %v, want ErrInvalidConfig", err)
	}
	if _, err := w.CastShapeStatic(box3d.Pos{}, ball, box3d.Vec3{Z: -1}, filter, nil); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("CastShapeStatic(nil fn) = %v, want ErrInvalidConfig", err)
	}

	badBox := okBox
	badBox.UpperBound.X = nan
	if _, _, err := w.AppendOverlapAABBStatic(nil, badBox, filter); err == nil {
		t.Fatalf("AppendOverlapAABBStatic(NaN box) succeeded")
	}
	inverted := box3d.AABB{LowerBound: okBox.UpperBound, UpperBound: okBox.LowerBound}
	if _, err := w.OverlapAABBStatic(inverted, filter, overlapFn); err == nil {
		t.Fatalf("OverlapAABBStatic(inverted box) succeeded")
	}
	if _, _, err := w.AppendOverlapShapeStatic(nil, box3d.Pos{X: box3d.PosScalar(math.Inf(1))}, ball, filter); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("AppendOverlapShapeStatic(Inf origin) = %v, want ErrNonFinite", err)
	}
	if _, _, err := w.AppendOverlapShapeStatic(nil, box3d.Pos{}, box3d.ShapeProxy{}, filter); err == nil {
		t.Fatalf("AppendOverlapShapeStatic(empty proxy) succeeded")
	}
	if _, _, err := w.AppendCastRayStatic(nil, box3d.Pos{}, box3d.Vec3{Z: nan}, filter); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("AppendCastRayStatic(NaN translation) = %v, want ErrNonFinite", err)
	}
	if _, err := w.CastShapeStatic(box3d.Pos{}, ball, box3d.Vec3{X: nan}, filter, castFn); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("CastShapeStatic(NaN translation) = %v, want ErrNonFinite", err)
	}
	if _, _, err := w.AppendCastShapeStatic(nil, box3d.Pos{}, box3d.ShapeProxy{Points: []box3d.Vec3{{X: nan}}}, box3d.Vec3{Z: -1}, filter); err == nil {
		t.Fatalf("AppendCastShapeStatic(NaN proxy point) succeeded")
	}

	// A destroyed world rejects every form.
	dead := newZUpWorld(t, 1)
	if err := dead.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if _, _, err := dead.AppendOverlapAABBStatic(nil, okBox, filter); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("AppendOverlapAABBStatic on a destroyed world = %v", err)
	}
	if _, _, err := dead.AppendOverlapShapeStatic(nil, box3d.Pos{}, ball, filter); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("AppendOverlapShapeStatic on a destroyed world = %v", err)
	}
	if _, _, err := dead.AppendCastRayStatic(nil, box3d.Pos{}, box3d.Vec3{Z: -1}, filter); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("AppendCastRayStatic on a destroyed world = %v", err)
	}
	if _, _, err := dead.AppendCastShapeStatic(nil, box3d.Pos{}, ball, box3d.Vec3{Z: -1}, filter); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("AppendCastShapeStatic on a destroyed world = %v", err)
	}
	if _, err := (box3d.World{}).CastRayStatic(box3d.Pos{}, box3d.Vec3{Z: -1}, filter, castFn); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("CastRayStatic on the zero world = %v", err)
	}
}

func TestBodyTimeOfImpactMover(t *testing.T) {
	w := newZUpWorld(t, 1)
	filter := box3d.DefaultQueryFilter()

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.KinematicBody
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	sdef := box3d.DefaultShapeDef()
	sdef.Filter.CategoryBits = 0x2
	boxShape, err := body.CreateBoxShape(sdef, box3d.NewCube(0.5))
	if err != nil {
		t.Fatalf("CreateBoxShape: %v", err)
	}

	mover := box3d.NewCapsuleZ(0.3, 0.25) // upright, radius 0.25
	start := box3d.Pos{X: -5}
	still := box3d.Transform{Q: box3d.IdentityQuat()}

	// Stationary body: the capsule surface meets the face at x = -0.5 after 4.25 m of a 10 m sweep.
	res, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 10}, filter, still, still)
	if err != nil {
		t.Fatalf("TimeOfImpactMover: %v", err)
	}
	if !res.Hit || res.Shape != boxShape {
		t.Fatalf("TimeOfImpactMover = %+v, want a hit on the box", res)
	}
	if !qsNear(res.Fraction, 0.425, 0.005) {
		t.Fatalf("stationary fraction = %v, want about 0.425", res.Fraction)
	}
	if !qsNear(res.Normal.X, -1, 1e-3) || !qsNear(res.Normal.Y, 0, 1e-3) || !qsNear(res.Normal.Z, 0, 1e-3) {
		t.Fatalf("stationary normal = %+v, want -X (from the body to the mover)", res.Normal)
	}
	if !qsNear(float32(res.Point.X), -0.5, 0.02) {
		t.Fatalf("stationary hit point = %+v, want x about -0.5", res.Point)
	}

	// A zero quaternion in either transform means identity.
	zeroQ, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 10}, filter, box3d.Transform{}, box3d.Transform{})
	if err != nil || zeroQ != res {
		t.Fatalf("zero-quaternion transforms = %+v, %v, want %+v", zeroQ, err, res)
	}

	// Body and mover closing on each other: the 4.25 m gap closes at 8 m per sweep.
	approach := box3d.Transform{P: box3d.Pos{X: -4}, Q: box3d.IdentityQuat()}
	moving, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 4}, filter, still, approach)
	if err != nil || !moving.Hit || moving.Shape != boxShape {
		t.Fatalf("moving TimeOfImpactMover = %+v, %v", moving, err)
	}
	if !qsNear(moving.Fraction, 0.53125, 0.006) {
		t.Fatalf("moving fraction = %v, want about 0.531", moving.Fraction)
	}
	// The hit is on the leading face, which has moved to x = -0.5 - 4*fraction.
	if want := -0.5 - 4*moving.Fraction; !qsNear(float32(moving.Point.X), want, 0.03) {
		t.Fatalf("moving hit point x = %v, want about %v", moving.Point.X, want)
	}

	// The explicit transforms are used, not the body's own pose.
	if err := body.SetTransform(box3d.Pos{Y: 50}, box3d.IdentityQuat()); err != nil {
		t.Fatalf("SetTransform: %v", err)
	}
	moved, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 10}, filter, still, still)
	if err != nil || !moved.Hit || !qsNear(moved.Fraction, res.Fraction, 1e-4) {
		t.Fatalf("after moving the body away, explicit transforms gave %+v, %v", moved, err)
	}
	if err := body.SetTransform(box3d.Pos{}, box3d.IdentityQuat()); err != nil {
		t.Fatalf("SetTransform: %v", err)
	}

	miss := func(label string, r box3d.BodyTOIResult, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if r.Hit || !r.Shape.IsZero() || r.Fraction != 1 {
			t.Fatalf("%s = %+v, want a miss with fraction 1 and a zero shape", label, r)
		}
	}
	// Moving away, passing wide, and stopping short are all misses.
	r, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: -10}, filter, still, still)
	miss("moving away", r, err)
	r, err = body.TimeOfImpactMover(box3d.Pos{X: -5, Y: 3}, mover, box3d.Vec3{X: 10}, filter, still, still)
	miss("passing wide", r, err)
	r, err = body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 2}, filter, still, still)
	miss("stopping short", r, err)
	// A shape the mover already overlaps is ignored.
	r, err = body.TimeOfImpactMover(box3d.Pos{}, mover, box3d.Vec3{X: 10}, filter, still, still)
	miss("initial overlap", r, err)
	// The query filter is honoured.
	r, err = body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 10}, box3d.QueryFilter{CategoryBits: 1, MaskBits: 0x4}, still, still)
	miss("filtered out", r, err)

	// Only convex shapes take part: a body with just a mesh never reports a hit.
	mesh, err := box3d.NewBoxMesh(box3d.Vec3{}, box3d.Vec3{X: 0.5, Y: 0.5, Z: 0.5}, true)
	if err != nil {
		t.Fatalf("NewBoxMesh: %v", err)
	}
	defer mesh.Destroy()
	mdef := box3d.DefaultBodyDef()
	mdef.Position = box3d.Pos{Y: 20}
	meshBody, err := w.CreateBody(mdef)
	if err != nil {
		t.Fatalf("CreateBody(mesh): %v", err)
	}
	if _, err := meshBody.CreateMeshShape(box3d.DefaultShapeDef(), mesh, box3d.Vec3{X: 1, Y: 1, Z: 1}); err != nil {
		t.Fatalf("CreateMeshShape: %v", err)
	}
	r, err = meshBody.TimeOfImpactMover(start, mover, box3d.Vec3{X: 10}, filter, still, still)
	miss("mesh-only body", r, err)

	// Invalid input.
	nan := float32(math.NaN())
	if _, err := body.TimeOfImpactMover(box3d.Pos{X: box3d.PosScalar(math.NaN())}, mover, box3d.Vec3{X: 1}, filter, still, still); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("NaN origin = %v, want ErrNonFinite", err)
	}
	if _, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: nan}, filter, still, still); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("NaN translation = %v, want ErrNonFinite", err)
	}
	if _, err := body.TimeOfImpactMover(start, box3d.Capsule{Radius: 0}, box3d.Vec3{X: 1}, filter, still, still); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("zero-radius mover = %v, want ErrInvalidGeometry", err)
	}
	if _, err := body.TimeOfImpactMover(start, box3d.Capsule{Center1: box3d.Vec3{X: nan}, Radius: 0.2}, box3d.Vec3{X: 1}, filter, still, still); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("NaN mover = %v, want ErrNonFinite", err)
	}
	badQ := box3d.Transform{Q: box3d.Quat{X: 3, Y: 0, Z: 0, W: 0}}
	if _, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 1}, filter, badQ, still); err == nil {
		t.Fatalf("non-unit start rotation succeeded")
	}
	if _, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 1}, filter, still, box3d.Transform{P: box3d.Pos{Z: box3d.PosScalar(math.Inf(-1))}}); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("Inf end position = %v, want ErrNonFinite", err)
	}

	// Stale handles.
	if err := body.Destroy(); err != nil {
		t.Fatalf("body.Destroy: %v", err)
	}
	if _, err := body.TimeOfImpactMover(start, mover, box3d.Vec3{X: 1}, filter, still, still); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("destroyed body = %v, want ErrInvalidBody", err)
	}
	if _, err := (box3d.Body{}).TimeOfImpactMover(start, mover, box3d.Vec3{X: 1}, filter, still, still); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("zero body = %v, want ErrInvalidBody", err)
	}
}

func TestCollideMeshAndConvexShapes(t *testing.T) {
	// An X-Z grid mesh centred on the origin with its collision side facing +Y.
	grid, err := box3d.NewGridMesh(4, 4, 1.0, 1, true)
	if err != nil {
		t.Fatalf("NewGridMesh: %v", err)
	}
	defer grid.Destroy()
	triCount, err := grid.TriangleCount()
	if err != nil || triCount == 0 {
		t.Fatalf("TriangleCount = %d, %v", triCount, err)
	}
	bounds, err := grid.Bounds()
	if err != nil {
		t.Fatalf("Bounds: %v", err)
	}
	top := bounds.UpperBound.Y
	one := box3d.Vec3{X: 1, Y: 1, Z: 1}

	cube, err := box3d.NewCubeHull(0.5)
	if err != nil {
		t.Fatalf("NewCubeHull: %v", err)
	}
	defer cube.Destroy()

	// A cube resting on the grid, sunk 1 cm.
	resting := box3d.LocalTransform{P: box3d.Vec3{X: 0.25, Y: top + 0.49, Z: 0.25}, Q: box3d.IdentityQuat()}
	ms, err := box3d.CollideMeshAndHull(grid, one, cube, resting, false, false, 0)
	if err != nil {
		t.Fatalf("CollideMeshAndHull: %v", err)
	}
	if len(ms) != 1 {
		t.Fatalf("resting cube produced %d manifolds, want 1 for a flat mesh", len(ms))
	}
	m := ms[0]
	if !qsNear(m.Normal.Y, 1, 1e-3) || !qsNear(m.Normal.X, 0, 1e-3) || !qsNear(m.Normal.Z, 0, 1e-3) {
		t.Fatalf("resting cube normal = %+v, want +Y (from the mesh to the hull)", m.Normal)
	}
	pts := m.ActivePoints()
	if len(pts) < 3 {
		t.Fatalf("resting cube has %d contact points, want a face contact of at least 3", len(pts))
	}
	for i, p := range pts {
		// AnchorB is the contact relative to the hull origin, on its bottom face; AnchorA is the
		// same point relative to the mesh origin.
		if !qsNear(p.AnchorB.Y, -0.5, 0.02) {
			t.Fatalf("point %d AnchorB = %+v, want y about -0.5 (the cube's bottom face)", i, p.AnchorB)
		}
		wantA := box3d.Vec3{X: p.AnchorB.X + resting.P.X, Y: p.AnchorB.Y + resting.P.Y, Z: p.AnchorB.Z + resting.P.Z}
		if !qsNear(p.AnchorA.X, wantA.X, 1e-4) || !qsNear(p.AnchorA.Y, wantA.Y, 1e-4) || !qsNear(p.AnchorA.Z, wantA.Z, 1e-4) {
			t.Fatalf("point %d AnchorA = %+v, want AnchorB + offset = %+v", i, p.AnchorA, wantA)
		}
		if p.Separation > 0 || p.Separation < -0.05 {
			t.Fatalf("point %d separation = %v, want a shallow penetration", i, p.Separation)
		}
		if p.TriangleIndex < 0 || int(p.TriangleIndex) >= triCount {
			t.Fatalf("point %d TriangleIndex = %d, want [0, %d)", i, p.TriangleIndex, triCount)
		}
		if box3d.TriangleFeature(p.TriangleFeature) == box3d.TriangleFeatureNone {
			t.Fatalf("point %d has no triangle feature", i)
		}
		if p.NormalImpulse != 0 || p.TotalNormalImpulse != 0 || p.Persisted {
			t.Fatalf("point %d carries solver state: %+v", i, p)
		}
	}

	// This agrees with the contact the solver builds for a cube resting on the same mesh.
	w := newZUpWorld(t, 1)
	if err := w.SetGravity(box3d.Vec3{Y: -9.81}); err != nil {
		t.Fatalf("SetGravity: %v", err)
	}
	floor, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody(floor): %v", err)
	}
	if _, err := floor.CreateMeshShape(box3d.DefaultShapeDef(), grid, one); err != nil {
		t.Fatalf("CreateMeshShape: %v", err)
	}
	cdef := box3d.DefaultBodyDef()
	cdef.Type = box3d.DynamicBody
	cdef.Position = box3d.Pos{X: 0.25, Y: box3d.PosScalar(top + 0.5), Z: 0.25}
	crate, err := w.CreateBody(cdef)
	if err != nil {
		t.Fatalf("CreateBody(crate): %v", err)
	}
	crateShape, err := crate.CreateHullShape(box3d.DefaultShapeDef(), cube)
	if err != nil {
		t.Fatalf("CreateHullShape: %v", err)
	}
	for i := 0; i < 30; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	contacts, err := crateShape.ContactData()
	if err != nil || len(contacts) != 1 || len(contacts[0].Manifolds) != 1 {
		t.Fatalf("resting crate ContactData = %+v, %v, want one contact with one manifold", contacts, err)
	}
	solver := contacts[0].Manifolds[0]
	if len(solver.ActivePoints()) != len(pts) {
		t.Fatalf("solver manifold has %d points, CollideMeshAndHull has %d", len(solver.ActivePoints()), len(pts))
	}
	if !qsNear(float32(math.Abs(float64(solver.Normal.Y))), 1, 1e-3) {
		t.Fatalf("solver manifold normal = %+v, want along Y", solver.Normal)
	}
	for i, p := range solver.ActivePoints() {
		if box3d.TriangleFeature(p.TriangleFeature) == box3d.TriangleFeatureNone {
			t.Fatalf("solver point %d has no triangle feature: %+v", i, p)
		}
	}

	// A sphere touching the same surface gives a single one-point manifold.
	ball := box3d.Sphere{Radius: 0.5}
	sm, err := box3d.CollideMeshAndSphere(grid, one, ball, resting, false, false, 0)
	if err != nil || len(sm) != 1 || len(sm[0].ActivePoints()) != 1 {
		t.Fatalf("CollideMeshAndSphere = %+v, %v, want one manifold with one point", sm, err)
	}
	if !qsNear(sm[0].Normal.Y, 1, 1e-3) {
		t.Fatalf("sphere normal = %+v, want +Y", sm[0].Normal)
	}
	if p := sm[0].Points[0]; !qsNear(p.AnchorB.Y, -0.5, 0.02) || p.Separation > 0 || p.Separation < -0.05 {
		t.Fatalf("sphere contact = %+v, want the bottom of the sphere, slightly penetrating", p)
	}
	// The sphere's own centre offset is honoured.
	shifted := box3d.Sphere{Center: box3d.Vec3{Y: 2}, Radius: 0.5}
	if far, err := box3d.CollideMeshAndSphere(grid, one, shifted, resting, false, false, 0); err != nil || len(far) != 0 {
		t.Fatalf("sphere lifted by its centre offset = %d manifolds, %v, want none", len(far), err)
	}

	// Well above the mesh there is no contact, with or without the speculative margin.
	above := box3d.LocalTransform{P: box3d.Vec3{Y: top + 3}, Q: box3d.IdentityQuat()}
	for _, speculative := range []bool{false, true} {
		if got, err := box3d.CollideMeshAndHull(grid, one, cube, above, speculative, true, 0); err != nil || len(got) != 0 {
			t.Fatalf("cube 3 m above (speculative=%v) = %d manifolds, %v", speculative, len(got), err)
		}
		if got, err := box3d.CollideMeshAndSphere(grid, one, ball, above, speculative, true, 0); err != nil || len(got) != 0 {
			t.Fatalf("sphere 3 m above (speculative=%v) = %d manifolds, %v", speculative, len(got), err)
		}
	}
	// A cube hovering 12 mm up is outside the mesh rest offset (5 mm) but inside the speculative
	// distance (20 mm): only the speculative margin reports the separated contact.
	hover := box3d.LocalTransform{P: box3d.Vec3{X: 0.25, Y: top + 0.5 + 0.012, Z: 0.25}, Q: box3d.IdentityQuat()}
	if got, err := box3d.CollideMeshAndHull(grid, one, cube, hover, false, false, 0); err != nil || len(got) != 0 {
		t.Fatalf("hovering cube without speculation = %d manifolds, %v, want none", len(got), err)
	}
	spec, err := box3d.CollideMeshAndHull(grid, one, cube, hover, true, false, 0)
	if err != nil || len(spec) != 1 || len(spec[0].ActivePoints()) == 0 {
		t.Fatalf("hovering cube with speculation = %+v, %v, want one manifold", spec, err)
	}
	for i, p := range spec[0].ActivePoints() {
		if p.Separation <= 0 || p.Separation > 0.02 {
			t.Fatalf("speculative point %d separation = %v, want a small positive gap", i, p.Separation)
		}
	}

	// The mesh scale is applied. Stretching X and Z keeps the cube on the surface; a small sphere
	// near the +X edge is on the unscaled mesh but past the edge once X and Z are halved.
	if got, err := box3d.CollideMeshAndHull(grid, box3d.Vec3{X: 2, Y: 1, Z: 2}, cube, resting, false, false, 0); err != nil || len(got) != 1 {
		t.Fatalf("scaled-up mesh = %d manifolds, %v, want 1", len(got), err)
	}
	pebble := box3d.Sphere{Radius: 0.2}
	nearEdge := box3d.LocalTransform{P: box3d.Vec3{X: bounds.UpperBound.X - 0.3, Y: top + 0.19, Z: 0.3}, Q: box3d.IdentityQuat()}
	if got, err := box3d.CollideMeshAndSphere(grid, one, pebble, nearEdge, false, false, 0); err != nil || len(got) != 1 {
		t.Fatalf("small sphere near the mesh edge = %d manifolds, %v, want 1", len(got), err)
	}
	if got, err := box3d.CollideMeshAndSphere(grid, box3d.Vec3{X: 0.5, Y: 1, Z: 0.5}, pebble, nearEdge, false, false, 0); err != nil || len(got) != 0 {
		t.Fatalf("small sphere past the edge of the half-scale mesh = %d manifolds, %v, want none", len(got), err)
	}

	// A cube pushed into the corner of an inward-facing room touches three faces, which cluster
	// into separate manifolds; maxManifolds caps how many come back.
	room, err := box3d.NewHollowBoxMesh(box3d.Vec3{}, box3d.Vec3{X: 2, Y: 2, Z: 2})
	if err != nil {
		t.Fatalf("NewHollowBoxMesh: %v", err)
	}
	defer room.Destroy()
	corner := box3d.LocalTransform{P: box3d.Vec3{X: 1.51, Y: -1.51, Z: 1.51}, Q: box3d.IdentityQuat()}
	full, err := box3d.CollideMeshAndHull(room, one, cube, corner, false, false, 0)
	if err != nil {
		t.Fatalf("CollideMeshAndHull(corner): %v", err)
	}
	if len(full) < 2 || len(full) > box3d.MaxMeshManifolds {
		t.Fatalf("corner cube produced %d manifolds, want between 2 and %d", len(full), box3d.MaxMeshManifolds)
	}
	seen := map[[3]int]bool{}
	for i, cm := range full {
		if len(cm.ActivePoints()) == 0 {
			t.Fatalf("corner manifold %d has no points", i)
		}
		n := [3]int{int(math.Round(float64(cm.Normal.X))), int(math.Round(float64(cm.Normal.Y))), int(math.Round(float64(cm.Normal.Z)))}
		if seen[n] {
			t.Fatalf("corner manifolds share the normal %v: %+v", n, full)
		}
		seen[n] = true
	}
	for capacity := 1; capacity <= len(full); capacity++ {
		got, err := box3d.CollideMeshAndHull(room, one, cube, corner, false, false, capacity)
		if err != nil || len(got) != capacity {
			t.Fatalf("maxManifolds=%d returned %d manifolds, %v", capacity, len(got), err)
		}
	}
	if got, err := box3d.CollideMeshAndHull(room, one, cube, corner, false, false, 1000); err != nil || len(got) != len(full) {
		t.Fatalf("maxManifolds=1000 returned %d manifolds, %v, want %d", len(got), err, len(full))
	}
	cornerBall, err := box3d.CollideMeshAndSphere(room, one, ball, corner, false, false, 0)
	if err != nil || len(cornerBall) < 2 {
		t.Fatalf("corner sphere produced %d manifolds, %v, want at least 2", len(cornerBall), err)
	}
	if got, err := box3d.CollideMeshAndSphere(room, one, ball, corner, false, false, 1); err != nil || len(got) != 1 {
		t.Fatalf("corner sphere with maxManifolds=1 returned %d, %v", len(got), err)
	}

	// Invalid input.
	nan := float32(math.NaN())
	if _, err := box3d.CollideMeshAndHull(grid, box3d.Vec3{X: 1, Y: 0, Z: 1}, cube, resting, false, false, 0); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("zero scale component = %v, want ErrInvalidGeometry", err)
	}
	if _, err := box3d.CollideMeshAndSphere(grid, box3d.Vec3{X: nan, Y: 1, Z: 1}, ball, resting, false, false, 0); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("NaN scale = %v, want ErrNonFinite", err)
	}
	if _, err := box3d.CollideMeshAndHull(grid, one, cube, box3d.LocalTransform{P: box3d.Vec3{X: nan}}, false, false, 0); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("NaN transform = %v, want ErrNonFinite", err)
	}
	if _, err := box3d.CollideMeshAndSphere(grid, one, box3d.Sphere{Radius: nan}, resting, false, false, 0); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("NaN sphere = %v, want ErrNonFinite", err)
	}
	if _, err := box3d.CollideMeshAndSphere(grid, one, box3d.Sphere{Radius: 0}, resting, false, false, 0); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("zero-radius sphere = %v, want ErrInvalidGeometry", err)
	}
	if _, err := box3d.CollideMeshAndHull(box3d.Mesh{}, one, cube, resting, false, false, 0); !errors.Is(err, box3d.ErrInvalidMesh) {
		t.Fatalf("zero mesh = %v, want ErrInvalidMesh", err)
	}
	if _, err := box3d.CollideMeshAndHull(grid, one, box3d.Hull{}, resting, false, false, 0); !errors.Is(err, box3d.ErrInvalidHull) {
		t.Fatalf("zero hull = %v, want ErrInvalidHull", err)
	}

	// Stale handles.
	spareMesh, err := box3d.NewGridMesh(2, 2, 1.0, 1, false)
	if err != nil {
		t.Fatalf("NewGridMesh(spare): %v", err)
	}
	if err := spareMesh.Destroy(); err != nil {
		t.Fatalf("spareMesh.Destroy: %v", err)
	}
	if _, err := box3d.CollideMeshAndHull(spareMesh, one, cube, resting, false, false, 0); !errors.Is(err, box3d.ErrInvalidMesh) {
		t.Fatalf("destroyed mesh = %v, want ErrInvalidMesh", err)
	}
	if _, err := box3d.CollideMeshAndSphere(spareMesh, one, ball, resting, false, false, 0); !errors.Is(err, box3d.ErrInvalidMesh) {
		t.Fatalf("destroyed mesh (sphere) = %v, want ErrInvalidMesh", err)
	}
	spareHull, err := box3d.NewCubeHull(0.3)
	if err != nil {
		t.Fatalf("NewCubeHull(spare): %v", err)
	}
	if err := spareHull.Destroy(); err != nil {
		t.Fatalf("spareHull.Destroy: %v", err)
	}
	if _, err := box3d.CollideMeshAndHull(grid, one, spareHull, resting, false, false, 0); !errors.Is(err, box3d.ErrInvalidHull) {
		t.Fatalf("destroyed hull = %v, want ErrInvalidHull", err)
	}
}

func TestMoverPlaneResultIndices(t *testing.T) {
	w := newZUpWorld(t, 1)
	filter := box3d.DefaultQueryFilter()

	// Two unit-thick strips on z = 0: x in [-2, 0] uses material slot 0, x in [0, 2] slot 1.
	mdef := box3d.DefaultMeshDef()
	mdef.Vertices = []box3d.Vec3{
		{X: -2, Y: -1}, {X: 0, Y: -1}, {X: 2, Y: -1},
		{X: -2, Y: 1}, {X: 0, Y: 1}, {X: 2, Y: 1},
	}
	mdef.Indices = []uint32{
		0, 1, 4, 0, 4, 3, // left strip
		1, 2, 5, 1, 5, 4, // right strip
	}
	mdef.MaterialIndices = []uint8{0, 0, 1, 1}
	mesh, err := box3d.NewMesh(mdef)
	if err != nil {
		t.Fatalf("NewMesh: %v", err)
	}
	defer mesh.Destroy()
	triMaterials, err := mesh.MaterialIndices()
	if err != nil || len(triMaterials) != 4 {
		t.Fatalf("Mesh.MaterialIndices = %v, %v", triMaterials, err)
	}

	floor, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody(floor): %v", err)
	}
	fdef := box3d.DefaultShapeDef()
	matLeft := box3d.DefaultSurfaceMaterial()
	matLeft.UserMaterialID = 100
	matRight := box3d.DefaultSurfaceMaterial()
	matRight.UserMaterialID = 200
	fdef.Materials = []box3d.SurfaceMaterial{matLeft, matRight}
	meshShape, err := floor.CreateMeshShape(fdef, mesh, box3d.Vec3{X: 1, Y: 1, Z: 1})
	if err != nil {
		t.Fatalf("CreateMeshShape: %v", err)
	}

	// A short upright capsule standing 5 cm into the floor.
	mover := box3d.NewCapsuleZ(0.1, 0.3)
	checkMesh := func(x float32, wantMaterial int32) {
		t.Helper()
		origin := box3d.Pos{X: box3d.PosScalar(x), Z: 0.35}
		planes, err := w.AppendCollideMover(nil, origin, mover, filter)
		if err != nil || len(planes) == 0 {
			t.Fatalf("x=%v: AppendCollideMover = %d planes, %v", x, len(planes), err)
		}
		for i, p := range planes {
			if p.Shape != meshShape {
				t.Fatalf("x=%v plane %d is on %v, want the mesh shape", x, i, p.Shape)
			}
			r := p.Result
			if r.TriangleIndex < 0 || int(r.TriangleIndex) >= len(triMaterials) {
				t.Fatalf("x=%v plane %d TriangleIndex = %d, want [0, %d)", x, i, r.TriangleIndex, len(triMaterials))
			}
			if got := int32(triMaterials[r.TriangleIndex]); got != wantMaterial {
				t.Fatalf("x=%v plane %d names triangle %d with material %d, want a triangle with material %d", x, i, r.TriangleIndex, got, wantMaterial)
			}
			if r.MaterialIndex != wantMaterial {
				t.Fatalf("x=%v plane %d MaterialIndex = %d, want %d", x, i, r.MaterialIndex, wantMaterial)
			}
			if r.ChildIndex != 0 {
				t.Fatalf("x=%v plane %d ChildIndex = %d, want 0 for a plain mesh", x, i, r.ChildIndex)
			}
			if !qsNear(r.Plane.Normal.Z, 1, 1e-3) {
				t.Fatalf("x=%v plane %d normal = %+v, want +Z", x, i, r.Plane.Normal)
			}
		}
		// The callback form reports the same planes, indices included.
		var viaFn []box3d.PlaneResult
		if err := w.CollideMover(origin, mover, filter, func(s box3d.Shape, ps []box3d.PlaneResult) bool {
			if s != meshShape {
				t.Errorf("x=%v: CollideMover visited %v, want the mesh shape", x, s)
			}
			viaFn = append(viaFn, ps...)
			return true
		}); err != nil {
			t.Fatalf("x=%v: CollideMover: %v", x, err)
		}
		if len(viaFn) != len(planes) {
			t.Fatalf("x=%v: CollideMover gave %d planes, AppendCollideMover %d", x, len(viaFn), len(planes))
		}
		for i := range viaFn {
			if viaFn[i] != planes[i].Result {
				t.Fatalf("x=%v plane %d: callback %+v vs append %+v", x, i, viaFn[i], planes[i].Result)
			}
		}
	}
	checkMesh(-1, 0)
	checkMesh(1, 1)

	// A compound of two boxes with different materials, well away from the mesh.
	cube, err := box3d.NewCubeHull(0.5)
	if err != nil {
		t.Fatalf("NewCubeHull: %v", err)
	}
	defer cube.Destroy()
	matA := box3d.DefaultSurfaceMaterial()
	matA.UserMaterialID = 11
	matB := box3d.DefaultSurfaceMaterial()
	matB.UserMaterialID = 22
	comp, err := box3d.NewCompound(box3d.CompoundDef{
		Hulls: []box3d.CompoundHullDef{
			{Hull: cube, Transform: box3d.LocalTransform{P: box3d.Vec3{X: -3}, Q: box3d.IdentityQuat()}, Material: matA},
			{Hull: cube, Transform: box3d.LocalTransform{P: box3d.Vec3{X: 3}, Q: box3d.IdentityQuat()}, Material: matB},
		},
	})
	if err != nil {
		t.Fatalf("NewCompound: %v", err)
	}
	defer comp.Destroy()
	compMaterials, err := comp.Materials()
	if err != nil {
		t.Fatalf("Compound.Materials: %v", err)
	}
	cbdef := box3d.DefaultBodyDef()
	cbdef.Position = box3d.Pos{Y: 20}
	compBody, err := w.CreateBody(cbdef)
	if err != nil {
		t.Fatalf("CreateBody(compound): %v", err)
	}
	compShape, err := compBody.CreateBakedCompoundShape(box3d.DefaultShapeDef(), comp)
	if err != nil {
		t.Fatalf("CreateBakedCompoundShape: %v", err)
	}
	childAt := func(x float32) (box3d.PlaneResult, box3d.CompoundChild) {
		t.Helper()
		// Stand on top of the box at local x (its top face is at z = 0.5).
		origin := box3d.Pos{X: box3d.PosScalar(x), Y: 20, Z: 0.85}
		planes, err := w.AppendCollideMover(nil, origin, mover, filter)
		if err != nil || len(planes) != 1 || planes[0].Shape != compShape {
			t.Fatalf("compound x=%v: AppendCollideMover = %+v, %v, want one plane on the compound", x, planes, err)
		}
		child, err := comp.Child(int(planes[0].Result.ChildIndex))
		if err != nil {
			t.Fatalf("compound x=%v: Child(%d): %v", x, planes[0].Result.ChildIndex, err)
		}
		return planes[0].Result, child
	}
	left, leftChild := childAt(-3)
	right, rightChild := childAt(3)
	if left.ChildIndex == right.ChildIndex {
		t.Fatalf("both boxes reported ChildIndex %d", left.ChildIndex)
	}
	if leftChild.Type != box3d.HullShape || !qsNear(leftChild.Transform.P.X, -3, 1e-4) {
		t.Fatalf("left ChildIndex %d resolves to %+v, want the hull at x=-3", left.ChildIndex, leftChild.Transform)
	}
	if rightChild.Type != box3d.HullShape || !qsNear(rightChild.Transform.P.X, 3, 1e-4) {
		t.Fatalf("right ChildIndex %d resolves to %+v, want the hull at x=3", right.ChildIndex, rightChild.Transform)
	}
	materialID := func(r box3d.PlaneResult) uint64 {
		t.Helper()
		if r.MaterialIndex < 0 || int(r.MaterialIndex) >= len(compMaterials) {
			t.Fatalf("MaterialIndex %d is outside the compound's %d materials", r.MaterialIndex, len(compMaterials))
		}
		return compMaterials[r.MaterialIndex].UserMaterialID
	}
	if got := materialID(left); got != 11 {
		t.Fatalf("left box material id = %d, want 11", got)
	}
	if got := materialID(right); got != 22 {
		t.Fatalf("right box material id = %d, want 22", got)
	}
	if left.TriangleIndex != 0 || right.TriangleIndex != 0 {
		t.Fatalf("hull children reported triangle indices %d and %d, want 0", left.TriangleIndex, right.TriangleIndex)
	}

	// Body.AppendCollideMover on a convex shape reports zero indices.
	pdef := box3d.DefaultBodyDef()
	pdef.Type = box3d.DynamicBody
	pdef.Position = box3d.Pos{Y: -20}
	post, err := w.CreateBody(pdef)
	if err != nil {
		t.Fatalf("CreateBody(post): %v", err)
	}
	postShape, err := post.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5))
	if err != nil {
		t.Fatalf("CreateBoxShape(post): %v", err)
	}
	bodyPlanes, err := post.AppendCollideMover(nil, box3d.Pos{Y: -20, Z: 0.85}, mover, filter, box3d.Transform{P: box3d.Pos{Y: -20}}, 0)
	if err != nil || len(bodyPlanes) != 1 || bodyPlanes[0].Shape != postShape {
		t.Fatalf("Body.AppendCollideMover = %+v, %v, want one plane on the box", bodyPlanes, err)
	}
	if r := bodyPlanes[0].Result; r.TriangleIndex != 0 || r.ChildIndex != 0 || r.MaterialIndex != 0 || !qsNear(r.Plane.Normal.Z, 1, 1e-3) {
		t.Fatalf("Body.AppendCollideMover plane = %+v, want zero indices and a +Z normal", r)
	}
}

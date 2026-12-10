package box3d_test

import (
	"errors"
	"math"
	"sync/atomic"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func TestFloatOverflowAndScaleGuards(t *testing.T) {
	w := newZUpWorld(t, 1)

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.StaticBody
	sb, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(static): %v", err)
	}

	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{Z: 2}
	db, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(dynamic): %v", err)
	}
	if _, err := db.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Radius: 0.5}); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}

	// MinShapeScale guard on CreateTransformedHullShape and CreateMeshShape.
	hull, err := box3d.NewCubeHull(0.5)
	if err != nil {
		t.Fatalf("NewCubeHull: %v", err)
	}
	defer hull.Destroy()

	sdef := box3d.DefaultShapeDef()
	if _, err := db.CreateTransformedHullShape(
		sdef, hull, box3d.Vec3{}, box3d.IdentityQuat(),
		box3d.Vec3{X: 0.005, Y: 1, Z: 1},
	); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("expected ErrInvalidGeometry for sub-MinShapeScale hull, got %v", err)
	}

	mesh, err := box3d.NewGridMesh(2, 2, 1.0, 1, true)
	if err != nil {
		t.Fatalf("NewGridMesh: %v", err)
	}
	defer mesh.Destroy()

	if _, err := sb.CreateMeshShape(sdef, mesh, box3d.Vec3{X: 1, Y: 0.001, Z: 1}); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("expected ErrInvalidGeometry for sub-MinShapeScale mesh, got %v", err)
	}
	// Oversized scale exceeding LocalHugeCoord AABB bound.
	if _, err := sb.CreateMeshShape(sdef, mesh, box3d.Vec3{X: 1e6, Y: 1, Z: 1}); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("expected ErrInvalidGeometry for overflowing scaled mesh AABB, got %v", err)
	}

	// Step bounds.
	if err := w.Step(0, 4); err != nil {
		t.Fatalf("Step(0, 4) should be valid no-op step, got %v", err)
	}
	if err := w.Step(1e-9, 4); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("expected ErrInvalidStep for tiny dt=1e-9, got %v", err)
	}
	if err := w.Step(10.0, 2); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("expected ErrInvalidStep for substep h=5s > 1s, got %v", err)
	}

	// Velocity & force overflow guards.
	if err := db.SetLinearVelocity(box3d.Vec3{X: 1e20}); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for huge linear velocity, got %v", err)
	}
	if err := db.SetAngularVelocity(box3d.Vec3{X: 1e25}); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for huge angular velocity, got %v", err)
	}
	if err := db.ApplyForceToCenter(box3d.Vec3{Z: 1e25}, true); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for huge force, got %v", err)
	}
}

func TestBaseTimersHashAndLengthUnits(t *testing.T) {
	t0 := box3d.GetTicks()
	ms := box3d.GetMilliseconds(t0)
	if ms < 0 || math.IsNaN(float64(ms)) {
		t.Fatalf("unexpected GetMilliseconds: %v", ms)
	}
	t1 := t0
	ms2 := box3d.GetMillisecondsAndReset(&t1)
	if ms2 < 0 || t1 < t0 {
		t.Fatalf("unexpected GetMillisecondsAndReset: ms=%v t1=%v t0=%v", ms2, t1, t0)
	}

	h1 := box3d.Hash(box3d.DefaultHashSeed, []byte("box3d-go"))
	h2 := box3d.Hash(box3d.DefaultHashSeed, []byte("box3d-go"))
	if h1 == 0 || h1 != h2 {
		t.Fatalf("unexpected Hash results: %d vs %d", h1, h2)
	}

	origST := box3d.GetStallThreshold()
	if err := box3d.SetStallThreshold(0.25); err != nil {
		t.Fatalf("SetStallThreshold: %v", err)
	}
	if got := box3d.GetStallThreshold(); math.Abs(float64(got-0.25)) > 1e-6 {
		t.Fatalf("GetStallThreshold = %v, want 0.25", got)
	}
	_ = box3d.SetStallThreshold(origST)

	origLU := box3d.GetLengthUnitsPerMeter()
	defer func() { _ = box3d.SetLengthUnitsPerMeter(origLU) }()
	if err := box3d.SetLengthUnitsPerMeter(-1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for negative length units, got %v", err)
	}
	if err := box3d.SetLengthUnitsPerMeter(100.0); err != nil {
		t.Fatalf("SetLengthUnitsPerMeter(100): %v", err)
	}
	if got := box3d.GetLengthUnitsPerMeter(); got != 100.0 {
		t.Fatalf("GetLengthUnitsPerMeter = %v, want 100", got)
	}
	if err := box3d.SetLengthUnitsPerMeter(origLU); err != nil {
		t.Fatalf("restore SetLengthUnitsPerMeter: %v", err)
	}

	var logCalled atomic.Int32
	box3d.SetLogFcn(func(msg string) {
		if msg != "" {
			logCalled.Add(1)
		}
	})
	defer box3d.SetLogFcn(nil)

	w := newZUpWorld(t, 1)
	if box3d.WorldCount() < 1 || box3d.MaxWorldCount() < 1 {
		t.Fatalf("unexpected WorldCount=%d MaxWorldCount=%d", box3d.WorldCount(), box3d.MaxWorldCount())
	}
	if err := w.DumpMemoryStats(); err != nil {
		t.Fatalf("DumpMemoryStats: %v", err)
	}
	if logCalled.Load() == 0 {
		t.Fatalf("expected DumpMemoryStats to emit log callbacks")
	}
}

func TestMathExtAndHandleStoreLoad(t *testing.T) {
	cs := box3d.ComputeCosSin(float32(math.Pi / 3))
	if math.Abs(float64(cs.Cosine)-0.5) > 2e-3 || math.Abs(float64(cs.Sine)-math.Sqrt(3)/2) > 2e-3 {
		t.Fatalf("ComputeCosSin(pi/3) = %+v", cs)
	}
	ang := box3d.Atan2(1.0, 1.0)
	if math.Abs(float64(ang)-math.Pi/4) > 2e-3 {
		t.Fatalf("Atan2(1,1) = %v", ang)
	}

	u1 := box3d.Vec3{X: 1, Y: 0, Z: 0}
	u2 := box3d.Vec3{X: 0, Y: 1, Z: 0}
	q12, err := box3d.QuatBetweenUnitVectors(u1, u2)
	if err != nil {
		t.Fatalf("QuatBetweenUnitVectors: %v", err)
	}
	rotU1 := q12.RotateVector(u1)
	if rotU1.Sub(u2).Length() > 1e-4 {
		t.Fatalf("QuatBetweenUnitVectors rotated %+v -> %+v, want %+v", u1, rotU1, u2)
	}

	m := box3d.Matrix3FromQuat(q12)
	inv := m.Invert()
	prod := m.Mul(inv)
	if prod.CX.Sub(box3d.Vec3{X: 1}).Length() > 1e-4 {
		t.Fatalf("M * M^-1 CX = %+v", prod.CX)
	}
	qBack := box3d.QuatFromMatrix(m)
	if math.Abs(float64(qBack.Dot(q12))) < 0.999 {
		t.Fatalf("QuatFromMatrix(Matrix3FromQuat) mismatch: %+v vs %+v", qBack, q12)
	}

	sd := box3d.SegmentDistance(box3d.Vec3{X: -1}, box3d.Vec3{X: 1}, box3d.Vec3{Y: -1, Z: 2}, box3d.Vec3{Y: 1, Z: 2})
	if math.Abs(float64(sd.Point1.Distance(sd.Point2)-2.0)) > 1e-4 {
		t.Fatalf("SegmentDistance = %+v, expected distance 2", sd)
	}

	aabb, err := box3d.MakeAABB([]box3d.Vec3{{X: -1, Y: -2, Z: -3}, {X: 1, Y: 2, Z: 3}}, 0.5)
	if err != nil || !aabb.IsValid() || !aabb.IsSane() {
		t.Fatalf("MakeAABB err=%v aabb=%+v", err, aabb)
	}
	pl := box3d.Plane{Normal: box3d.Vec3{Z: 1}, Offset: 2}
	if !pl.IsValid() || pl.Separation(box3d.Vec3{Z: 5}) != 3 {
		t.Fatalf("unexpected Plane separation: %v", pl.Separation(box3d.Vec3{Z: 5}))
	}

	// Store / Load handle roundtrips.
	w := newZUpWorld(t, 1)
	if box3d.LoadWorld(w.Store()) != w {
		t.Fatalf("LoadWorld roundtrip mismatch")
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bA, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody A: %v", err)
	}
	bdef.Position = box3d.Pos{X: 2}
	bB, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody B: %v", err)
	}
	sh, err := bA.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Radius: 0.5})
	if err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}
	jdef := box3d.DefaultDistanceJointDef()
	jdef.Base.BodyA = bA
	jdef.Base.BodyB = bB
	jdef.Length = 2
	jnt, err := w.CreateDistanceJoint(jdef)
	if err != nil {
		t.Fatalf("CreateDistanceJoint: %v", err)
	}

	if w.LoadBody(bA.Store()) != bA || box3d.LoadBody(bA.Store()) != bA {
		t.Fatalf("LoadBody roundtrip mismatch")
	}
	if w.LoadShape(sh.Store()) != sh || box3d.LoadShape(sh.Store()) != sh {
		t.Fatalf("LoadShape roundtrip mismatch")
	}
	if w.LoadJoint(jnt.Store()) != jnt || box3d.LoadJoint(jnt.Store()) != jnt {
		t.Fatalf("LoadJoint roundtrip mismatch")
	}
}

func TestWorldBodyShapeExtensionsAndCallbacks(t *testing.T) {
	var taskCount atomic.Int32
	var frictionMixCalls atomic.Int32
	var restMixCalls atomic.Int32
	var filterCalls atomic.Int32
	var preSolveCalls atomic.Int32
	var lockedErrObserved atomic.Bool

	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{Z: -9.81}
	wdef.WorkerCount = 4
	wdef.UserData = "world-tag"
	wdef.Capacity = box3d.WorldCapacity{
		StaticBodyCount:   4,
		DynamicBodyCount:  8,
		StaticShapeCount:  4,
		DynamicShapeCount: 8,
		ContactCount:      16,
	}
	wdef.FrictionCallback = func(fA float32, matA uint64, fB float32, matB uint64) float32 {
		frictionMixCalls.Add(1)
		return 0.42
	}
	wdef.RestitutionCallback = func(rA float32, matA uint64, rB float32, matB uint64) float32 {
		restMixCalls.Add(1)
		return 0.25
	}
	wdef.EnqueueTask = func(runTask func(), taskName string) any {
		taskCount.Add(1)
		runTask()
		return taskName
	}
	wdef.FinishTask = func(userTask any) {}

	w, err := box3d.NewWorld(wdef)
	if err != nil {
		t.Fatalf("NewWorld: %v", err)
	}
	defer w.Destroy()

	ud, err := w.UserData()
	if err != nil || ud != "world-tag" {
		t.Fatalf("World.UserData = %v, %v", ud, err)
	}

	if err := w.SetCustomFilterCallback(func(sA, sB box3d.Shape) bool {
		filterCalls.Add(1)
		// Verify world mutations are locked inside mid-step callbacks!
		if err := w.EnableSleeping(false); errors.Is(err, box3d.ErrWorldLocked) {
			lockedErrObserved.Store(true)
		}
		return true
	}); err != nil {
		t.Fatalf("SetCustomFilterCallback: %v", err)
	}
	if err := w.SetPreSolveCallback(func(sA, sB box3d.Shape, pt box3d.Pos, nrm box3d.Vec3) bool {
		preSolveCalls.Add(1)
		return true
	}); err != nil {
		t.Fatalf("SetPreSolveCallback: %v", err)
	}

	// World tuning roundtrips.
	if err := w.EnableSleeping(true); err != nil {
		t.Fatalf("EnableSleeping: %v", err)
	}
	if v, err := w.IsSleepingEnabled(); err != nil || !v {
		t.Fatalf("IsSleepingEnabled = %v, %v", v, err)
	}
	if err := w.EnableContinuous(true); err != nil {
		t.Fatalf("EnableContinuous: %v", err)
	}
	if v, err := w.IsContinuousEnabled(); err != nil || !v {
		t.Fatalf("IsContinuousEnabled = %v, %v", v, err)
	}
	if err := w.SetRestitutionThreshold(0.5); err != nil {
		t.Fatalf("SetRestitutionThreshold: %v", err)
	}
	if v, err := w.RestitutionThreshold(); err != nil || v != 0.5 {
		t.Fatalf("RestitutionThreshold = %v, %v", v, err)
	}
	if err := w.SetContactTuning(30, 5, 3); err != nil {
		t.Fatalf("SetContactTuning: %v", err)
	}
	if err := w.SetContactRecycleDistance(0.02); err != nil {
		t.Fatalf("SetContactRecycleDistance: %v", err)
	}
	if v, err := w.ContactRecycleDistance(); err != nil || math.Abs(float64(v-0.02)) > 1e-6 {
		t.Fatalf("ContactRecycleDistance = %v, %v", v, err)
	}
	if err := w.SetMaximumLinearSpeed(300); err != nil {
		t.Fatalf("SetMaximumLinearSpeed: %v", err)
	}
	if v, err := w.MaximumLinearSpeed(); err != nil || v != 300 {
		t.Fatalf("MaximumLinearSpeed = %v, %v", v, err)
	}
	if err := w.EnableWarmStarting(true); err != nil {
		t.Fatalf("EnableWarmStarting: %v", err)
	}
	if v, err := w.IsWarmStartingEnabled(); err != nil || !v {
		t.Fatalf("IsWarmStartingEnabled = %v, %v", v, err)
	}
	if err := w.EnableSpeculative(true); err != nil {
		t.Fatalf("EnableSpeculative: %v", err)
	}

	// Ground mesh with 2 surface materials.
	gbDef := box3d.DefaultBodyDef()
	gbDef.Type = box3d.StaticBody
	gbDef.Name = "ground_mesh"
	ground, err := w.CreateBody(gbDef)
	if err != nil {
		t.Fatalf("CreateBody(ground): %v", err)
	}
	mdef := box3d.DefaultMeshDef()
	mdef.Vertices = []box3d.Vec3{
		{X: -10, Y: -10, Z: 0},
		{X: 10, Y: -10, Z: 0},
		{X: 10, Y: 10, Z: 0},
		{X: -10, Y: 10, Z: 0},
	}
	mdef.Indices = []uint32{0, 1, 2, 0, 2, 3}
	mdef.MaterialIndices = []uint8{0, 1}
	groundMesh, err := box3d.NewMesh(mdef)
	if err != nil {
		t.Fatalf("NewMesh: %v", err)
	}
	defer groundMesh.Destroy()

	gsDef := box3d.DefaultShapeDef()
	gsDef.EnableCustomFiltering = true
	mat0 := box3d.DefaultSurfaceMaterial()
	mat0.Friction = 0.7
	mat0.UserMaterialID = 100
	mat1 := box3d.DefaultSurfaceMaterial()
	mat1.Friction = 0.3
	mat1.UserMaterialID = 200
	gsDef.Materials = []box3d.SurfaceMaterial{mat0, mat1}
	gShape, err := ground.CreateMeshShape(gsDef, groundMesh, box3d.Vec3{X: 1, Y: 1, Z: 1})
	if err != nil {
		t.Fatalf("CreateMeshShape: %v", err)
	}
	if mc, err := gShape.MeshMaterialCount(); err != nil || mc != 2 {
		t.Fatalf("MeshMaterialCount = %d, %v, want 2", mc, err)
	}
	mat1.Friction = 0.35
	if err := gShape.SetMeshMaterial(1, mat1); err != nil {
		t.Fatalf("SetMeshMaterial: %v", err)
	}
	// Also attach a small static convex box bumper on ground so convex-vs-convex PreSolveCallback fires.
	if _, err := ground.CreateBoxShape(gsDef, box3d.Box{
		HalfExtents: box3d.Vec3{X: 1, Y: 1, Z: 0.1},
		Center:      box3d.Vec3{Z: 0.1},
		Rotation:    box3d.IdentityQuat(),
	}); err != nil {
		t.Fatalf("CreateBoxShape(bumper): %v", err)
	}
	// Static body with MeshShape must reject SetType(DynamicBody) without leaking world->locked!
	if err := ground.SetType(box3d.DynamicBody); !errors.Is(err, box3d.ErrStaticBodyRequired) {
		t.Fatalf("expected ErrStaticBodyRequired on ground.SetType(DynamicBody), got %v", err)
	}
	if _, err := gShape.ClosestPoint(box3d.Vec3{Z: 1}); !errors.Is(err, box3d.ErrShapeTypeMismatch) {
		t.Fatalf("expected ErrShapeTypeMismatch on mesh ClosestPoint, got %v", err)
	}

	// Dynamic body & shape extensions.
	dbDef := box3d.DefaultBodyDef()
	dbDef.Type = box3d.DynamicBody
	dbDef.Position = box3d.Pos{Z: 1.0}
	dbDef.Name = "crate_01"
	dbDef.UserData = 99
	body, err := w.CreateBody(dbDef)
	if err != nil {
		t.Fatalf("CreateBody(dynamic): %v", err)
	}
	if name, err := body.Name(); err != nil || name != "crate_01" {
		t.Fatalf("Body.Name = %q, %v", name, err)
	}
	dsDef := box3d.DefaultShapeDef()
	dsDef.EnableCustomFiltering = true
	dsDef.EnablePreSolveEvents = true
	dsDef.UserData = "sphere-ud"
	sphShape, err := body.CreateSphereShape(dsDef, box3d.Sphere{Radius: 0.5})
	if err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}
	if sud, err := sphShape.UserData(); err != nil || sud != "sphere-ud" {
		t.Fatalf("Shape.UserData = %v, %v", sud, err)
	}

	// Coordinate transforms, mass/inertia, damping, locks, bullet, wind, and morphing.
	wp, err := body.WorldPoint(box3d.Vec3{X: 1, Y: 2, Z: 3})
	if err != nil {
		t.Fatalf("WorldPoint: %v", err)
	}
	lp, err := body.LocalPoint(wp)
	if err != nil || lp.Sub(box3d.Vec3{X: 1, Y: 2, Z: 3}).Length() > 1e-4 {
		t.Fatalf("LocalPoint(WorldPoint) = %+v, %v", lp, err)
	}
	if _, err := body.LocalRotationalInertia(); err != nil {
		t.Fatalf("LocalRotationalInertia: %v", err)
	}
	if invM, err := body.InverseMass(); err != nil || invM <= 0 {
		t.Fatalf("InverseMass = %v, %v", invM, err)
	}
	if err := body.SetLinearDamping(0.1); err != nil {
		t.Fatalf("SetLinearDamping: %v", err)
	}
	if err := body.SetAngularDamping(0.1); err != nil {
		t.Fatalf("SetAngularDamping: %v", err)
	}
	if err := body.SetGravityScale(1.0); err != nil {
		t.Fatalf("SetGravityScale: %v", err)
	}
	if err := body.SetBullet(true); err != nil {
		t.Fatalf("SetBullet: %v", err)
	}
	if b, err := body.IsBullet(); err != nil || !b {
		t.Fatalf("IsBullet = %v, %v", b, err)
	}
	if err := body.SetMotionLocks(box3d.MotionLocks{AngularZ: true}); err != nil {
		t.Fatalf("SetMotionLocks: %v", err)
	}
	if ml, err := body.MotionLocks(); err != nil || !ml.AngularZ || ml.LinearX {
		t.Fatalf("MotionLocks = %+v, %v", ml, err)
	}
	if err := sphShape.ApplyWind(box3d.Vec3{X: 10}, 0.5, 0.1, 50, true); err != nil {
		t.Fatalf("ApplyWind: %v", err)
	}
	if cp, err := sphShape.ClosestPoint(box3d.Vec3{Z: 5}); err != nil || cp.Z <= 1.0 {
		t.Fatalf("Shape.ClosestPoint = %+v, %v", cp, err)
	}
	if rr, err := sphShape.RayCast(box3d.Pos{Z: 5}, box3d.Vec3{Z: -10}); err != nil || !rr.Hit {
		t.Fatalf("Shape.RayCast = %+v, %v", rr, err)
	}
	// Morphing SetMesh on dynamic body must fail with ErrStaticBodyRequired!
	if err := sphShape.SetMesh(groundMesh, box3d.Vec3{X: 1, Y: 1, Z: 1}); !errors.Is(err, box3d.ErrStaticBodyRequired) {
		t.Fatalf("expected ErrStaticBodyRequired on dynamic Shape.SetMesh, got %v", err)
	}

	// Step until contact engages customFilter, friction/restitution mixing, preSolve, and external task callbacks.
	for i := 0; i < 40; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step(%d): %v", i, err)
		}
	}
	if taskCount.Load() == 0 {
		t.Fatalf("expected EnqueueTask callback to be invoked")
	}
	if filterCalls.Load() == 0 || !lockedErrObserved.Load() {
		t.Fatalf("expected CustomFilterCallback to run and observe ErrWorldLocked (calls=%d locked=%v)", filterCalls.Load(), lockedErrObserved.Load())
	}
	if frictionMixCalls.Load() == 0 || restMixCalls.Load() == 0 || preSolveCalls.Load() == 0 {
		t.Fatalf("expected friction(%d), restitution(%d), and preSolve(%d) callbacks", frictionMixCalls.Load(), restMixCalls.Load(), preSolveCalls.Load())
	}

	// Explode, Counters, Profile, MaxCapacity, Bounds, RebuildStaticTree.
	exp := box3d.DefaultExplosionDef()
	exp.Position = box3d.Pos{Z: 0}
	exp.Radius = 5
	exp.Falloff = 2
	exp.ImpulsePerArea = 500
	if err := w.Explode(exp); err != nil {
		t.Fatalf("Explode: %v", err)
	}
	if _, err := w.Profile(); err != nil {
		t.Fatalf("Profile: %v", err)
	}
	if c, err := w.Counters(); err != nil || c.BodyCount < 2 {
		t.Fatalf("Counters = %+v, %v", c, err)
	}
	if _, err := w.MaxCapacity(); err != nil {
		t.Fatalf("MaxCapacity: %v", err)
	}
	if _, err := w.Bounds(); err != nil {
		t.Fatalf("Bounds: %v", err)
	}
	if err := w.RebuildStaticTree(); err != nil {
		t.Fatalf("RebuildStaticTree: %v", err)
	}

	// Destroying body cleans up shape and body UserData.
	if err := body.Destroy(); err != nil {
		t.Fatalf("body.Destroy: %v", err)
	}
	if _, err := sphShape.UserData(); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("expected ErrInvalidShape on destroyed body's shape UserData, got %v", err)
	}
}

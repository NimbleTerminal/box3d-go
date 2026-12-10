package box3d_test

import (
	"errors"
	"math"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func TestCapsuleShapePhysicsAndShortSegmentFallback(t *testing.T) {
	w := newZUpWorld(t, 1)
	addStaticGround(t, w)

	// 1. Vertical Z capsule: segment [-0.5, +0.5], radius 0.25 -> half-height 0.75 m.
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{Z: 2.0}
	// Lock X/Y rotation so upright capsule lands vertically at Z = 0.75 m without tipping.
	bdef.MotionLocks.AngularX = true
	bdef.MotionLocks.AngularY = true
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}

	shape, err := body.CreateCapsuleShape(box3d.DefaultShapeDef(), box3d.NewCapsuleZ(0.5, 0.25))
	if err != nil {
		t.Fatalf("CreateCapsuleShape: %v", err)
	}
	st, err := shape.Type()
	if err != nil || st != box3d.CapsuleShape {
		t.Fatalf("shape.Type(): got (%v, %v), want CapsuleShape", st, err)
	}

	mass, err := body.Mass()
	if err != nil {
		t.Fatalf("Mass: %v", err)
	}
	wantVol := math.Pi*0.25*0.25*1.0 + (4.0/3.0)*math.Pi*0.25*0.25*0.25
	wantMass := 1000.0 * wantVol
	if math.Abs(float64(mass)-wantMass) > 0.5 {
		t.Fatalf("capsule mass: got %f, want %f", mass, wantMass)
	}

	for range 180 {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	pos, err := body.Position()
	if err != nil {
		t.Fatalf("Position: %v", err)
	}
	if math.Abs(float64(pos.Z)-0.75) > 0.015 {
		t.Fatalf("resting vertical capsule Z: got %f, want ~0.75", pos.Z)
	}

	// 2. Short capsule (segment length 0.002 m <= B3_LINEAR_SLOP = 0.005 m)
	// degrades internally to SphereShape and retains valid mass and angular inertia.
	shortDef := box3d.DefaultBodyDef()
	shortDef.Type = box3d.DynamicBody
	shortDef.Position = box3d.Pos{X: 3, Z: 2}
	shortBody, err := w.CreateBody(shortDef)
	if err != nil {
		t.Fatalf("CreateBody(short): %v", err)
	}
	shortShape, err := shortBody.CreateCapsuleShape(
		box3d.DefaultShapeDef(),
		box3d.NewCapsule(box3d.Vec3{Z: -0.001}, box3d.Vec3{Z: 0.001}, 0.25),
	)
	if err != nil {
		t.Fatalf("CreateCapsuleShape(short): %v", err)
	}
	shortType, err := shortShape.Type()
	if err != nil || shortType != box3d.SphereShape {
		t.Fatalf("short capsule Shape.Type(): got (%v, %v), want SphereShape", shortType, err)
	}
	if err := shortBody.ApplyAngularImpulse(box3d.Vec3{X: 5, Y: 5, Z: 5}, true); err != nil {
		t.Fatalf("ApplyAngularImpulse: %v", err)
	}
	angVel, err := shortBody.AngularVelocity()
	if err != nil || !(angVel.X > 0 && angVel.Y > 0 && angVel.Z > 0) {
		t.Fatalf("short capsule angular response: got (%+v, %v)", angVel, err)
	}
}

func TestConvexHullCreationTransformedHullAndDensePointCloud(t *testing.T) {
	w := newZUpWorld(t, 1)
	addStaticGround(t, w)

	// 1. Coplanar and under-4-point clouds must return ErrInvalidGeometry.
	if _, err := box3d.NewHull([]box3d.Vec3{{}, {X: 1}, {Y: 1}}, 0); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("NewHull(3 pts): got %v, want ErrInvalidGeometry", err)
	}
	coplanar := []box3d.Vec3{{X: 0, Y: 0, Z: 0}, {X: 1, Y: 0, Z: 0}, {X: 0, Y: 1, Z: 0}, {X: 1, Y: 1, Z: 0}}
	if _, err := box3d.NewHull(coplanar, 0); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("NewHull(coplanar): got %v, want ErrInvalidGeometry", err)
	}

	// 2. Dense 256-point sphere cloud with maxVertices == 0 simplifies cleanly
	// to <= DefaultMaxHullVertices (40) without hitting Box3D's 254 half-edge cap.
	var spherePts []box3d.Vec3
	for ring := 1; ring < 16; ring++ {
		phi := math.Pi * float64(ring) / 16.0
		for seg := range 16 {
			theta := 2.0 * math.Pi * float64(seg) / 16.0
			spherePts = append(spherePts, box3d.Vec3{
				X: float32(0.5 * math.Sin(phi) * math.Cos(theta)),
				Y: float32(0.5 * math.Sin(phi) * math.Sin(theta)),
				Z: float32(0.5 * math.Cos(phi)),
			})
		}
	}
	sphereHull, err := box3d.NewHull(spherePts, 0)
	if err != nil {
		t.Fatalf("NewHull(dense sphere): %v", err)
	}
	vc, err := sphereHull.VertexCount()
	if err != nil || vc < 4 || vc > box3d.DefaultMaxHullVertices {
		t.Fatalf("sphereHull.VertexCount: got (%d, %v), want 4..%d", vc, err, box3d.DefaultMaxHullVertices)
	}
	fc, err := sphereHull.FaceCount()
	if err != nil || fc < 4 {
		t.Fatalf("sphereHull.FaceCount: got (%d, %v)", fc, err)
	}
	vol, err := sphereHull.Volume()
	if err != nil || vol < 0.35 || vol > 0.55 {
		t.Fatalf("sphereHull.Volume: got (%f, %v), want ~0.45..0.52", vol, err)
	}

	// 3. Attach both unscaled Hull and mirrored+scaled TransformedHull to dynamic bodies,
	// then destroy the Hull handle before stepping to verify world hull-db independence.
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{X: -2, Z: 2}
	b1, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(b1): %v", err)
	}
	hs1, err := b1.CreateHullShape(box3d.DefaultShapeDef(), sphereHull)
	if err != nil {
		t.Fatalf("CreateHullShape: %v", err)
	}
	if st, err := hs1.Type(); err != nil || st != box3d.HullShape {
		t.Fatalf("hs1.Type(): got (%v, %v), want HullShape", st, err)
	}

	bdef.Position = box3d.Pos{X: 2, Z: 3}
	// Lock X/Y tilt so the tall prolate ellipsoid (Z semi-axis ~1.0 m) stays upright instead of tipping onto its side.
	bdef.MotionLocks.AngularX = true
	bdef.MotionLocks.AngularY = true
	b2, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(b2): %v", err)
	}
	// Non-uniform + negative X mirror scale (|-1.5|, 1.0, 2.0) -> Z half-extent ~1.0 m.
	if _, err := b2.CreateTransformedHullShape(
		box3d.DefaultShapeDef(),
		sphereHull,
		box3d.Vec3{},
		box3d.Quat{},
		box3d.Vec3{X: -1.5, Y: 1.0, Z: 2.0},
	); err != nil {
		t.Fatalf("CreateTransformedHullShape: %v", err)
	}

	if err := sphereHull.Destroy(); err != nil {
		t.Fatalf("sphereHull.Destroy: %v", err)
	}
	if sphereHull.IsValid() {
		t.Fatalf("expected destroyed Hull.IsValid() == false")
	}
	if err := sphereHull.Destroy(); !errors.Is(err, box3d.ErrInvalidHull) {
		t.Fatalf("second Hull.Destroy: got %v, want ErrInvalidHull", err)
	}
	if _, err := b1.CreateHullShape(box3d.DefaultShapeDef(), sphereHull); !errors.Is(err, box3d.ErrInvalidHull) {
		t.Fatalf("CreateHullShape(destroyed): got %v, want ErrInvalidHull", err)
	}

	for range 180 {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	p1, _ := b1.Position()
	p2, _ := b2.Position()
	if p1.Z < 0.40 || p1.Z > 0.55 {
		t.Fatalf("b1 resting Z: got %f, want ~0.48", p1.Z)
	}
	if p2.Z < 0.80 || p2.Z > 1.10 {
		t.Fatalf("b2 scaled hull resting Z: got %f, want ~0.95", p2.Z)
	}
}

func TestTriangleMeshCollisionBoundsAndRefcountLifetimes(t *testing.T) {
	if _, err := box3d.NewMesh(box3d.MeshDef{}); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("uninitialized MeshDef: got %v, want ErrUninitializedDef", err)
	}

	// Out-of-bounds triangle index must be rejected cleanly with ErrInvalidGeometry.
	badIdx := box3d.DefaultMeshDef()
	badIdx.Vertices = []box3d.Vec3{{}, {X: 1}, {Y: 1}}
	badIdx.Indices = []uint32{0, 1, 3}
	if _, err := box3d.NewMesh(badIdx); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("NewMesh(out-of-bounds index): got %v, want ErrInvalidGeometry", err)
	}

	// All-degenerate triangles must be rejected cleanly with ErrInvalidGeometry.
	degen := box3d.DefaultMeshDef()
	degen.Vertices = []box3d.Vec3{{}, {X: 1}, {X: 2}}
	degen.Indices = []uint32{0, 1, 2}
	if _, err := box3d.NewMesh(degen); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("NewMesh(collinear triangle): got %v, want ErrInvalidGeometry", err)
	}

	// Build a V-shaped trough mesh along Y with valley at X = 0, Z = 0 and sloped walls rising to Z = 2 at X = ±4.
	mdef := box3d.DefaultMeshDef()
	mdef.Vertices = []box3d.Vec3{
		{X: -4, Y: -4, Z: 2}, // 0
		{X: -4, Y: 4, Z: 2},  // 1
		{X: 0, Y: -4, Z: 0},  // 2
		{X: 0, Y: 4, Z: 0},   // 3
		{X: 4, Y: -4, Z: 2},  // 4
		{X: 4, Y: 4, Z: 2},   // 5
	}
	mdef.Indices = []uint32{
		0, 2, 1, 1, 2, 3, // left ramp
		2, 4, 3, 3, 4, 5, // right ramp
	}
	mesh, err := box3d.NewMesh(mdef)
	if err != nil {
		t.Fatalf("NewMesh: %v", err)
	}
	vc, err := mesh.VertexCount()
	tc, err2 := mesh.TriangleCount()
	if err != nil || err2 != nil || vc != 6 || tc != 4 {
		t.Fatalf("mesh stats: vc=%d (%v), tc=%d (%v), want 6, 4", vc, err, tc, err2)
	}

	w := newZUpWorld(t, 1)
	staticBody, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody(static): %v", err)
	}
	meshShape, err := staticBody.CreateMeshShape(box3d.DefaultShapeDef(), mesh, box3d.Vec3{X: 1, Y: 1, Z: 1})
	if err != nil {
		t.Fatalf("CreateMeshShape: %v", err)
	}
	if st, err := meshShape.Type(); err != nil || st != box3d.MeshShape {
		t.Fatalf("meshShape.Type(): got (%v, %v), want MeshShape", st, err)
	}

	// Dynamic bodies must reject CreateMeshShape with ErrStaticBodyRequired.
	dynDef := box3d.DefaultBodyDef()
	dynDef.Type = box3d.DynamicBody
	dynDef.Position = box3d.Pos{X: -2, Z: 3}
	dynDef.LinearDamping = 2.0
	ball, err := w.CreateBody(dynDef)
	if err != nil {
		t.Fatalf("CreateBody(ball): %v", err)
	}
	if _, err := ball.CreateMeshShape(box3d.DefaultShapeDef(), mesh, box3d.Vec3{X: 1, Y: 1, Z: 1}); !errors.Is(err, box3d.ErrStaticBodyRequired) {
		t.Fatalf("dynamic CreateMeshShape: got %v, want ErrStaticBodyRequired", err)
	}
	if _, err := ball.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.4)); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}

	// Destroy the user Mesh handle BEFORE stepping! Refcounting must keep the underlying
	// b3MeshData alive for staticBody's meshShape while rejecting further Go handle use.
	if err := mesh.Destroy(); err != nil {
		t.Fatalf("mesh.Destroy: %v", err)
	}
	if mesh.IsValid() {
		t.Fatalf("expected mesh.IsValid() == false after Destroy")
	}
	if err := mesh.Destroy(); !errors.Is(err, box3d.ErrInvalidMesh) {
		t.Fatalf("second mesh.Destroy: got %v, want ErrInvalidMesh", err)
	}

	// Ray cast down onto left ramp at X = -2, Y = 2 (away from ball at Y = 0; ramp Z = 1.0).
	hit, err := w.CastRayClosest(box3d.Pos{X: -2, Y: 2, Z: 5}, box3d.Vec3{Z: -10}, box3d.DefaultQueryFilter())
	if err != nil || !hit.Hit {
		t.Fatalf("CastRayClosest onto mesh: hit=%+v, err=%v", hit, err)
	}
	if math.Abs(float64(hit.Point.Z)-1.0) > 1e-3 {
		t.Fatalf("ray hit Z on left ramp: got %f, want 1.0", hit.Point.Z)
	}

	// Step 240 ticks: ball dropped at X = -2 rolls down the left ramp into the X ≈ 0 trough!
	for range 240 {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step with refcounted destroyed-handle mesh: %v", err)
		}
	}
	ballPos, err := ball.Position()
	if err != nil {
		t.Fatalf("ball.Position: %v", err)
	}
	if math.Abs(float64(ballPos.X)) > 0.4 || ballPos.Z < 0.35 || ballPos.Z > 0.65 {
		t.Fatalf("ball did not settle in V-trough valley: got %+v", ballPos)
	}

	// Also exercise shape-level and body-level release paths cleanly.
	if err := meshShape.Destroy(false); err != nil {
		t.Fatalf("meshShape.Destroy: %v", err)
	}
}

func TestMeshWeldingGridBoundsAndCollapsedWeldNoLeak(t *testing.T) {
	// 1. Subnormal or minuscule positive WeldTolerance that would exceed safe grid
	// integer range must be rejected cleanly with ErrInvalidConfig (never C UB or WASM trap).
	subTol := box3d.DefaultMeshDef()
	subTol.Vertices = []box3d.Vec3{
		{X: 1000, Y: 1000, Z: 0},
		{X: 1001, Y: 1000, Z: 0},
		{X: 1000, Y: 1001, Z: 0},
	}
	subTol.Indices = []uint32{0, 1, 2}
	subTol.WeldVertices = true
	subTol.WeldTolerance = float32(math.SmallestNonzeroFloat32)
	if _, err := box3d.NewMesh(subTol); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("NewMesh(subnormal WeldTolerance): got %v, want ErrInvalidConfig", err)
	}
	subTol.WeldTolerance = 1e-20
	if _, err := box3d.NewMesh(subTol); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("NewMesh(1e-20 WeldTolerance): got %v, want ErrInvalidConfig", err)
	}

	// 2. Fine nanometer WeldTolerance (1e-8 m at 1000 m -> grid index 5e10 > INT32_MAX)
	// must succeed without overflowing 32-bit spatial-hash coordinates and weld duplicates.
	fine := box3d.DefaultMeshDef()
	fine.Vertices = []box3d.Vec3{
		{X: 1000, Y: 1000, Z: 0},
		{X: 1001, Y: 1000, Z: 0},
		{X: 1000, Y: 1001, Z: 0},
		{X: 1001, Y: 1000, Z: 0}, // exact duplicate of vertex 1
		{X: 1001, Y: 1001, Z: 0},
		{X: 1000, Y: 1001, Z: 0}, // exact duplicate of vertex 2
	}
	fine.Indices = []uint32{0, 1, 2, 3, 4, 5}
	fine.WeldVertices = true
	fine.WeldTolerance = 1e-8
	fineMesh, err := box3d.NewMesh(fine)
	if err != nil {
		t.Fatalf("NewMesh(1e-8 WeldTolerance at 1000m): %v", err)
	}
	vc, err := fineMesh.VertexCount()
	tc, err2 := fineMesh.TriangleCount()
	if err != nil || err2 != nil || vc != 4 || tc != 2 {
		t.Fatalf("welded fine mesh stats: vc=%d (%v), tc=%d (%v), want 4, 2", vc, err, tc, err2)
	}
	if err := fineMesh.Destroy(); err != nil {
		t.Fatalf("fineMesh.Destroy: %v", err)
	}

	// 3. A mesh that passes pre-weld triangle area checks but collapses all triangles
	// during welding must fail cleanly with ErrInvalidGeometry and leak 0 C bytes.
	collapse := box3d.DefaultMeshDef()
	collapse.Vertices = []box3d.Vec3{
		{X: 0, Y: 0, Z: 0},
		{X: 0.1, Y: 0, Z: 0},
		{X: 0, Y: 0.1, Z: 0},
	}
	collapse.Indices = []uint32{0, 1, 2}
	collapse.WeldVertices = true
	collapse.WeldTolerance = 0.5

	beforeBytes := box3d.AllocatedByteCount()
	for range 32 {
		if _, err := box3d.NewMesh(collapse); !errors.Is(err, box3d.ErrInvalidGeometry) {
			t.Fatalf("NewMesh(weld-collapsed): got %v, want ErrInvalidGeometry", err)
		}
	}
	afterBytes := box3d.AllocatedByteCount()
	if afterBytes != beforeBytes {
		t.Fatalf("C memory leak on weld-collapsed NewMesh: before=%d bytes, after=%d bytes (leaked %d bytes)", beforeBytes, afterBytes, afterBytes-beforeBytes)
	}
}

func TestHeightFieldCollisionHolesAndZUpRotation(t *testing.T) {
	if _, err := box3d.NewHeightField(box3d.HeightFieldDef{}); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("uninitialized HeightFieldDef: got %v, want ErrUninitializedDef", err)
	}

	// 9x9 grid (8x8 cells), 1 m spacing; flat plateau at height 1.5 except a hole at cell (col=4, row=4).
	const n = 9
	hfDef := box3d.DefaultHeightFieldDef()
	hfDef.CountX = n
	hfDef.CountZ = n
	hfDef.Scale = box3d.Vec3{X: 1, Y: 1, Z: 1}
	hfDef.Heights = make([]float32, n*n)
	for i := range hfDef.Heights {
		hfDef.Heights[i] = 1.5
	}
	cells := (n - 1) * (n - 1)
	hfDef.MaterialIndices = make([]uint8, cells)
	// Cell (col=4, row=4) covers local X in [4, 5], local Z in [4, 5].
	hfDef.MaterialIndices[4*(n-1)+4] = box3d.HeightFieldHole

	hf, err := box3d.NewHeightField(hfDef)
	if err != nil {
		t.Fatalf("NewHeightField: %v", err)
	}
	cx, cz, err := hf.Counts()
	if err != nil || cx != n || cz != n {
		t.Fatalf("hf.Counts(): got (%d, %d, %v), want (%d, %d, nil)", cx, cz, err, n, n)
	}

	w := newZUpWorld(t, 1)
	// Cyclic axis permutation quaternion (0.5, 0.5, 0.5, 0.5) maps local (X=col, Y=height, Z=row)
	// to Z-up world (X=row, Y=col, Z=height) with bit-exact unit norm and +Z surface normal.
	tbDef := box3d.DefaultBodyDef()
	tbDef.Type = box3d.StaticBody
	tbDef.Rotation = box3d.Quat{X: 0.5, Y: 0.5, Z: 0.5, W: 0.5}
	terrainBody, err := w.CreateBody(tbDef)
	if err != nil {
		t.Fatalf("CreateBody(terrain): %v", err)
	}
	hfShape, err := terrainBody.CreateHeightFieldShape(box3d.DefaultShapeDef(), hf)
	if err != nil {
		t.Fatalf("CreateHeightFieldShape: %v", err)
	}
	if st, err := hfShape.Type(); err != nil || st != box3d.HeightFieldShape {
		t.Fatalf("hfShape.Type(): got (%v, %v), want HeightFieldShape", st, err)
	}

	// Dynamic bodies must reject CreateHeightFieldShape with ErrStaticBodyRequired.
	dynDef := box3d.DefaultBodyDef()
	dynDef.Type = box3d.DynamicBody
	dynDef.Position = box3d.Pos{X: 2.5, Y: 2.5, Z: 4.0}
	crate, err := w.CreateBody(dynDef)
	if err != nil {
		t.Fatalf("CreateBody(crate): %v", err)
	}
	if _, err := crate.CreateHeightFieldShape(box3d.DefaultShapeDef(), hf); !errors.Is(err, box3d.ErrStaticBodyRequired) {
		t.Fatalf("dynamic CreateHeightFieldShape: got %v, want ErrStaticBodyRequired", err)
	}
	if _, err := crate.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5)); err != nil {
		t.Fatalf("CreateBoxShape(crate): %v", err)
	}

	// Destroy user HeightField handle early to exercise refcounted retention across World.Step & DestroyBody.
	if err := hf.Destroy(); err != nil {
		t.Fatalf("hf.Destroy: %v", err)
	}
	if hf.IsValid() {
		t.Fatalf("expected hf.IsValid() == false after Destroy")
	}

	// Ray cast onto solid cell (world X=1.5 -> row=1, world Y=1.5 -> col=1, clear of crate at 2.5,2.5): hits Z = 1.5 with +Z normal!
	solidHit, err := w.CastRayClosest(box3d.Pos{X: 1.5, Y: 1.5, Z: 5}, box3d.Vec3{Z: -10}, box3d.DefaultQueryFilter())
	if err != nil || !solidHit.Hit {
		t.Fatalf("CastRayClosest(solid cell): hit=%+v, err=%v", solidHit, err)
	}
	if math.Abs(float64(solidHit.Point.Z)-1.5) > 1e-3 || solidHit.Normal.Z < 0.99 {
		t.Fatalf("unexpected heightfield ray hit: point=%+v normal=%+v", solidHit.Point, solidHit.Normal)
	}

	// Ray cast through hole cell (world X=4.5 -> row=4, world Y=4.5 -> col=4): misses!
	holeHit, err := w.CastRayClosest(box3d.Pos{X: 4.5, Y: 4.5, Z: 5}, box3d.Vec3{Z: -10}, box3d.DefaultQueryFilter())
	if err != nil {
		t.Fatalf("CastRayClosest(hole cell): %v", err)
	}
	if holeHit.Hit {
		t.Fatalf("expected ray through HeightFieldHole cell to miss, got hit=%+v", holeHit)
	}

	// Step simulation: 1m crate settles on plateau Z = 1.5 + 0.5 = 2.0 m.
	for range 180 {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	cratePos, err := crate.Position()
	if err != nil {
		t.Fatalf("crate.Position: %v", err)
	}
	if math.Abs(float64(cratePos.Z)-2.0) > 0.015 {
		t.Fatalf("crate resting Z on heightfield: got %f, want ~2.0", cratePos.Z)
	}

	// Exercise Body.Destroy asset-release path before World.Destroy.
	if err := terrainBody.Destroy(); err != nil {
		t.Fatalf("terrainBody.Destroy: %v", err)
	}
}

package box3d_test

import (
	"encoding/binary"
	"errors"
	"math"
	"path/filepath"
	"slices"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func TestProceduralGeometryAndCompoundShapes(t *testing.T) {
	cyl, err := box3d.NewCylinderHull(1.2, 0.4, 0.0, 12)
	if err != nil {
		t.Fatalf("NewCylinderHull: %v", err)
	}
	defer cyl.Destroy()

	cone, err := box3d.NewConeHull(1.0, 0.5, 0.05, 12)
	if err != nil {
		t.Fatalf("NewConeHull: %v", err)
	}
	defer cone.Destroy()

	rock, err := box3d.NewRockHull(0.6)
	if err != nil {
		t.Fatalf("NewRockHull: %v", err)
	}
	defer rock.Destroy()

	hSnap, err := cyl.Snapshot()
	if err != nil || len(hSnap.Points) < 8 || hSnap.Volume <= 0 {
		t.Fatalf("Hull.Snapshot = %+v, %v", hSnap, err)
	}

	torus, err := box3d.NewTorusMesh(12, 8, 2.0, 0.5)
	if err != nil {
		t.Fatalf("NewTorusMesh: %v", err)
	}
	defer torus.Destroy()

	mSnap, err := torus.Snapshot()
	if err != nil || len(mSnap.Vertices) == 0 || len(mSnap.Triangles) == 0 {
		t.Fatalf("Mesh.Snapshot = %+v, %v", mSnap, err)
	}
	mHits, err := torus.AppendQueryAABB(nil, box3d.Vec3{X: 1, Y: 1, Z: 1}, box3d.AABB{
		LowerBound: box3d.Vec3{X: -3, Y: -3, Z: -3},
		UpperBound: box3d.Vec3{X: 3, Y: 3, Z: 3},
	})
	if err != nil || len(mHits) == 0 {
		t.Fatalf("Mesh.AppendQueryAABB hits=%d err=%v", len(mHits), err)
	}

	hf, err := box3d.NewWaveHeightField(8, 8, box3d.Vec3{X: 1, Y: 1, Z: 1}, 0.5, 0.5, false)
	if err != nil {
		t.Fatalf("NewWaveHeightField: %v", err)
	}
	defer hf.Destroy()

	hfSnap, err := hf.Snapshot()
	if err != nil || hfSnap.RowCount != 8 || hfSnap.ColumnCount != 8 {
		t.Fatalf("HeightField.Snapshot = %+v, %v", hfSnap, err)
	}

	hfDef := box3d.DefaultHeightFieldDef()
	hfDef.CountX = 4
	hfDef.CountZ = 4
	hfDef.Scale = box3d.Vec3{X: 1, Y: 1, Z: 1}
	hfDef.Heights = make([]float32, 16)
	for i := range hfDef.Heights {
		hfDef.Heights[i] = float32(i) * 0.1
	}
	hfPath := filepath.Join(t.TempDir(), "wave.hf")
	if err := box3d.DumpHeightData(hfDef, hfPath); err != nil {
		t.Fatalf("DumpHeightData: %v", err)
	}
	hfLoaded, err := box3d.LoadHeightFieldFromFile(hfPath)
	if err != nil {
		t.Fatalf("LoadHeightFieldFromFile: %v", err)
	}
	defer hfLoaded.Destroy()

	// Build Compound asset with sphere, capsule, hull, mesh, and custom materials; serialize & reload.
	gridMesh, err := box3d.NewGridMesh(3, 3, 4.0, 1, true)
	if err != nil {
		t.Fatalf("NewGridMesh: %v", err)
	}
	defer gridMesh.Destroy()

	matA := box3d.DefaultSurfaceMaterial()
	matA.UserMaterialID = 11
	matB := box3d.DefaultSurfaceMaterial()
	matB.UserMaterialID = 22

	// Rotate Y-up gridMesh by +90 deg around X so it lies on Z=0 in our Z-up world, or test Y-up directly!
	qGridZUp, err := box3d.QuatFromAxisAngle(box3d.Vec3{X: 1}, float32(0.5*math.Pi))
	if err != nil {
		t.Fatalf("QuatFromAxisAngle: %v", err)
	}

	cmDef := box3d.DefaultCompoundMeshDef(gridMesh)
	cmDef.Transform = box3d.LocalTransform{Q: qGridZUp}
	cmDef.Materials = []box3d.SurfaceMaterial{matB}

	cdef := box3d.CompoundDef{
		Spheres: []box3d.CompoundSphereDef{
			{Sphere: box3d.Sphere{Center: box3d.Vec3{X: -2, Z: 0.5}, Radius: 0.5}, Material: matA},
		},
		Capsules: []box3d.CompoundCapsuleDef{
			{Capsule: box3d.Capsule{Center1: box3d.Vec3{X: 2, Z: 0}, Center2: box3d.Vec3{X: 2, Z: 1}, Radius: 0.3}, Material: matB},
		},
		Hulls: []box3d.CompoundHullDef{
			{Hull: cyl, Transform: box3d.LocalTransform{P: box3d.Vec3{Y: 2}, Q: box3d.IdentityQuat()}, Material: matA},
		},
		Meshes: []box3d.CompoundMeshDef{cmDef},
	}
	comp, err := box3d.NewCompound(cdef)
	if err != nil {
		t.Fatalf("NewCompound: %v", err)
	}
	defer comp.Destroy()

	if cc, err := comp.ChildCount(); err != nil || cc != 4 {
		t.Fatalf("Compound.ChildCount = %d, %v, want 4", cc, err)
	}
	rawBytes, err := comp.Bytes()
	if err != nil || len(rawBytes) < 64 {
		t.Fatalf("Compound.Bytes len=%d err=%v", len(rawBytes), err)
	}

	// Corrupt bytes must be rejected cleanly without crashing C!
	corrupt := append([]byte(nil), rawBytes...)
	corrupt[0] ^= 0xFF
	if _, err := box3d.LoadCompoundFromBytes(corrupt); err == nil {
		t.Fatalf("expected error loading corrupted compound magic")
	}
	// A baked b3CompoundData is one relocatable blob: an 8-byte version, the byte count, the
	// root bounds (6 floats), the tree height, then the BVH node offset (byte 40) and node
	// count (byte 44). Each 32-byte tree node keeps its sibling-pair link / leaf flags at byte 24.
	if _, err := box3d.LoadCompoundFromBytes(rawBytes[:len(rawBytes)-8]); err == nil {
		t.Fatalf("expected error loading truncated compound bytes")
	}
	badNodeCount := append([]byte(nil), rawBytes...)
	binary.LittleEndian.PutUint32(badNodeCount[44:], 0x7fffffff)
	if _, err := box3d.LoadCompoundFromBytes(badNodeCount); err == nil {
		t.Fatalf("expected error loading compound with out-of-range node count")
	}
	badLink := append([]byte(nil), rawBytes...)
	nodeOffset := binary.LittleEndian.Uint32(badLink[40:])
	binary.LittleEndian.PutUint32(badLink[nodeOffset+24:], 0x3ffffffe)
	if _, err := box3d.LoadCompoundFromBytes(badLink); err == nil {
		t.Fatalf("expected error loading compound whose BVH root links past the node array")
	}
	badBounds := append([]byte(nil), rawBytes...)
	binary.LittleEndian.PutUint32(badBounds[12:], math.Float32bits(float32(math.NaN())))
	if _, err := box3d.LoadCompoundFromBytes(badBounds); err == nil {
		t.Fatalf("expected error loading compound with non-finite root bounds")
	}

	comp2, err := box3d.LoadCompoundFromBytes(rawBytes)
	if err != nil {
		t.Fatalf("LoadCompoundFromBytes: %v", err)
	}
	defer comp2.Destroy()
	if reBytes, err := comp2.Bytes(); err != nil || string(reBytes) != string(rawBytes) {
		t.Fatalf("reloaded Compound.Bytes differs from the source bytes (len=%d, want %d, err=%v)", len(reBytes), len(rawBytes), err)
	}
	srcMesh, err := comp.Mesh(0)
	if err != nil {
		t.Fatalf("Compound.Mesh(0): %v", err)
	}
	loadedMesh, err := comp2.Mesh(0)
	if err != nil || !slices.Equal(loadedMesh.MaterialIndices, srcMesh.MaterialIndices) {
		t.Fatalf("reloaded Compound.Mesh(0).MaterialIndices = %v, %v, want %v", loadedMesh.MaterialIndices, err, srcMesh.MaterialIndices)
	}
	mats, err := comp2.Materials()
	if err != nil || len(mats) != 2 || mats[loadedMesh.MaterialIndices[0]] != matB {
		t.Fatalf("reloaded Compound materials = %+v, %v (mesh material index %d)", mats, err, loadedMesh.MaterialIndices[0])
	}

	cHits, err := comp2.AppendQueryAABB(nil, box3d.AABB{
		LowerBound: box3d.Vec3{X: -20, Y: -20, Z: -20},
		UpperBound: box3d.Vec3{X: 20, Y: 20, Z: 20},
	})
	if err != nil || len(cHits) != 4 {
		t.Fatalf("Compound.AppendQueryAABB = %v, %v, want 4 children", cHits, err)
	}

	// Attach compound shape to static body and drop a sphere onto its sphere child at (-2, 0, 0.5).
	w := newZUpWorld(t, 1)
	sbDef := box3d.DefaultBodyDef()
	sbDef.Type = box3d.StaticBody
	sb, err := w.CreateBody(sbDef)
	if err != nil {
		t.Fatalf("CreateBody(static): %v", err)
	}
	cShape, err := sb.CreateBakedCompoundShape(box3d.DefaultShapeDef(), comp2)
	if err != nil {
		t.Fatalf("CreateBakedCompoundShape: %v", err)
	}
	if st, err := cShape.Type(); err != nil || st != box3d.CompoundShape {
		t.Fatalf("cShape.Type = %v, %v", st, err)
	}

	dbDef := box3d.DefaultBodyDef()
	dbDef.Type = box3d.DynamicBody
	dbDef.Position = box3d.Pos{X: -2, Z: 2.0}
	db, err := w.CreateBody(dbDef)
	if err != nil {
		t.Fatalf("CreateBody(dynamic): %v", err)
	}
	if _, err := db.CreateBakedCompoundShape(box3d.DefaultShapeDef(), comp2); !errors.Is(err, box3d.ErrStaticBodyRequired) {
		t.Fatalf("expected ErrStaticBodyRequired attaching compound to dynamic body, got %v", err)
	}
	if _, err := db.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Radius: 0.4}); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}
	for i := 0; i < 30; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	ce, err := w.Counters()
	if err != nil || ce.ContactCount == 0 {
		t.Fatalf("expected contacts against compound shape, counters=%+v err=%v", ce, err)
	}
}

func TestSpatialQueriesMoverDynamicTreeAndStandaloneCollision(t *testing.T) {
	w := newZUpWorld(t, 1)
	ground := addStaticGround(t, w)
	_ = ground

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{X: 0, Y: 0, Z: 2}
	b1, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody b1: %v", err)
	}
	s1, err := b1.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5))
	if err != nil {
		t.Fatalf("CreateBoxShape b1: %v", err)
	}

	bdef.Position = box3d.Pos{X: 0, Y: 0, Z: 5}
	b2, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody b2: %v", err)
	}
	s2, err := b2.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Radius: 0.5})
	if err != nil {
		t.Fatalf("CreateSphereShape b2: %v", err)
	}

	qf := box3d.DefaultQueryFilter()
	qf.ID = 7
	qf.Name = "probe"

	// OverlapAABB (collector + early-stop visitor).
	ovShapes, _, err := w.AppendOverlapAABB(nil, box3d.AABB{
		LowerBound: box3d.Vec3{X: -2, Y: -2, Z: 1},
		UpperBound: box3d.Vec3{X: 2, Y: 2, Z: 6},
	}, qf)
	if err != nil || len(ovShapes) != 2 {
		t.Fatalf("AppendOverlapAABB got %d shapes, err=%v, want 2", len(ovShapes), err)
	}
	visited := 0
	if _, err := w.OverlapAABB(box3d.AABB{
		LowerBound: box3d.Vec3{X: -2, Y: -2, Z: 1},
		UpperBound: box3d.Vec3{X: 2, Y: 2, Z: 6},
	}, qf, func(sh box3d.Shape) bool {
		visited++
		return false // stop after first hit
	}); err != nil || visited != 1 {
		t.Fatalf("OverlapAABB early-stop visited=%d err=%v", visited, err)
	}

	// CastRay: collector collects all hits along ray; visitor clips to closest hit (s2 at z=5).
	rayHits, _, err := w.AppendCastRay(nil, box3d.Pos{Z: 8}, box3d.Vec3{Z: -10}, qf)
	if err != nil || len(rayHits) < 2 {
		t.Fatalf("AppendCastRay hits=%d err=%v, want >=2", len(rayHits), err)
	}
	var closestShape box3d.Shape
	var bestFrac float32 = 1.0
	if _, err := w.CastRay(box3d.Pos{Z: 8}, box3d.Vec3{Z: -10}, qf, func(hit box3d.CastHit) float32 {
		if hit.Fraction < bestFrac {
			bestFrac = hit.Fraction
			closestShape = hit.Shape
		}
		return hit.Fraction // clip ray
	}); err != nil || closestShape != s2 {
		t.Fatalf("CastRay clipped closest=%v (want s2=%v), err=%v", closestShape, s2, err)
	}
	_ = s1

	// CastShape & OverlapShape.
	proxy, err := box3d.MakeSphereProxy(box3d.Sphere{Radius: 0.25})
	if err != nil {
		t.Fatalf("MakeSphereProxy: %v", err)
	}
	scHits, _, err := w.AppendCastShape(nil, box3d.Pos{Z: 8}, proxy, box3d.Vec3{Z: -10}, qf)
	if err != nil || len(scHits) < 2 {
		t.Fatalf("AppendCastShape hits=%d err=%v", len(scHits), err)
	}

	// Body-level queries.
	bxf, _ := b1.Transform()
	if bcr, err := b1.CastRay(box3d.Pos{Z: 4}, box3d.Vec3{Z: -4}, qf, 1.0, bxf); err != nil || !bcr.Hit {
		t.Fatalf("Body.CastRay = %+v, %v", bcr, err)
	}
	if ov, err := b1.OverlapShape(box3d.Pos{Z: 2}, proxy, qf, bxf); err != nil || !ov {
		t.Fatalf("Body.OverlapShape = %v, %v", ov, err)
	}

	// Character Mover (CastMover + CollideMover + SolvePlanes + ClipVector).
	mover := box3d.Capsule{Center1: box3d.Vec3{Z: 0.3}, Center2: box3d.Vec3{Z: 1.3}, Radius: 0.3}
	frac, err := w.CastMover(box3d.Pos{Z: 1.0}, mover, box3d.Vec3{Z: -2.0}, qf, nil)
	if err != nil || !(frac > 0 && frac < 1.0) {
		t.Fatalf("CastMover frac=%v err=%v", frac, err)
	}
	planes, err := w.AppendCollideMover(nil, box3d.Pos{Z: -0.05}, mover, qf)
	if err != nil || len(planes) == 0 {
		t.Fatalf("AppendCollideMover planes=%d err=%v", len(planes), err)
	}
	cPlanes := make([]box3d.CollisionPlane, len(planes))
	for i, bp := range planes {
		cPlanes[i] = box3d.CollisionPlane{
			Plane:        bp.Result.Plane,
			PushLimit:    math.MaxFloat32,
			ClipVelocity: true,
		}
	}
	psRes, err := box3d.SolvePlanes(box3d.Vec3{Z: -0.1}, cPlanes)
	if err != nil || !(psRes.Delta.Z > -0.09) {
		t.Fatalf("SolvePlanes should push mover upward against ground plane, got %+v err=%v", psRes, err)
	}
	clipped, err := box3d.ClipVector(box3d.Vec3{X: 3, Z: -2}, cPlanes)
	if err != nil || clipped.Z < -1e-4 || math.Abs(float64(clipped.X-3)) > 1e-3 {
		t.Fatalf("ClipVector = %+v err=%v, expected downward Z component clipped", clipped, err)
	}

	// Standalone DynamicTree + serialization + invalid proxy guard.
	tree, err := box3d.NewDynamicTree(16)
	if err != nil {
		t.Fatalf("NewDynamicTree: %v", err)
	}
	defer tree.Destroy()

	p1, err := tree.CreateProxy(box3d.AABB{LowerBound: box3d.Vec3{X: -1, Y: -1, Z: -1}, UpperBound: box3d.Vec3{X: 1, Y: 1, Z: 1}}, 1, 101)
	if err != nil {
		t.Fatalf("tree.CreateProxy p1: %v", err)
	}
	p2, err := tree.CreateProxy(box3d.AABB{LowerBound: box3d.Vec3{X: 3, Y: -1, Z: -1}, UpperBound: box3d.Vec3{X: 5, Y: 1, Z: 1}}, 2, 202)
	if err != nil {
		t.Fatalf("tree.CreateProxy p2: %v", err)
	}
	_ = p2
	if _, err := tree.UserData(9999); !errors.Is(err, box3d.ErrInvalidDynamicTree) {
		t.Fatalf("expected ErrInvalidDynamicTree for invalid proxy ID, got %v", err)
	}
	if err := tree.Validate(); err != nil {
		t.Fatalf("tree.Validate: %v", err)
	}
	tHits, _, err := tree.AppendQuery(nil, box3d.AABB{LowerBound: box3d.Vec3{X: -2, Y: -2, Z: -2}, UpperBound: box3d.Vec3{X: 2, Y: 2, Z: 2}}, box3d.AllMaskBits, false)
	if err != nil || len(tHits) != 1 || tHits[0].ProxyID != p1 || tHits[0].UserData != 101 {
		t.Fatalf("tree.AppendQuery = %+v, %v", tHits, err)
	}
	tBytes, err := tree.Bytes()
	if err != nil {
		t.Fatalf("tree.Bytes: %v", err)
	}
	tree2, err := box3d.LoadDynamicTreeFromBytes(tBytes, 1.0)
	if err != nil {
		t.Fatalf("LoadDynamicTreeFromBytes: %v", err)
	}
	defer tree2.Destroy()
	if pc, err := tree2.ProxyCount(); err != nil || pc != 2 {
		t.Fatalf("reloaded tree ProxyCount = %d, %v", pc, err)
	}

	// Standalone GJK, TOI, and narrow-phase Collide* (including corrupted SimplexCache / SATCache sanitization!).
	boxA, err := box3d.NewCubeHull(0.5)
	if err != nil {
		t.Fatalf("NewCubeHull A: %v", err)
	}
	defer boxA.Destroy()

	sphProxy05, err := box3d.MakeSphereProxy(box3d.Sphere{Radius: 0.5})
	if err != nil {
		t.Fatalf("MakeSphereProxy(0.5): %v", err)
	}
	badSimplexCache := box3d.SimplexCache{Count: 99, IndexA: [4]uint8{250, 251, 252, 253}, IndexB: [4]uint8{250, 251, 252, 253}}
	distOut, err := box3d.ShapeDistance(box3d.DistanceInput{
		ProxyA:    sphProxy05,
		ProxyB:    sphProxy05,
		Transform: box3d.LocalTransform{P: box3d.Vec3{X: 2.0}, Q: box3d.IdentityQuat()},
		UseRadii:  true,
	}, &badSimplexCache, nil)
	if err != nil || math.Abs(float64(distOut.Distance-1.0)) > 1e-3 {
		t.Fatalf("ShapeDistance = %+v, %v", distOut, err)
	}

	toiOut, err := box3d.TimeOfImpact(box3d.TOIInput{
		ProxyA:      sphProxy05,
		ProxyB:      sphProxy05,
		SweepA:      box3d.Sweep{Q1: box3d.IdentityQuat(), Q2: box3d.IdentityQuat()},
		SweepB:      box3d.Sweep{C1: box3d.Vec3{X: 3}, C2: box3d.Vec3{X: 0}, Q1: box3d.IdentityQuat(), Q2: box3d.IdentityQuat()},
		MaxFraction: 1.0,
	})
	if err != nil || toiOut.State != box3d.TOIStateHit || !(toiOut.Fraction > 0.5 && toiOut.Fraction < 0.8) {
		t.Fatalf("TimeOfImpact = %+v, %v", toiOut, err)
	}

	badSAT := box3d.SATCache{Type: 99, IndexA: 250, IndexB: 250}
	lm, err := box3d.CollideHulls(boxA, boxA, box3d.LocalTransform{P: box3d.Vec3{X: 0.8}, Q: box3d.IdentityQuat()}, &badSAT)
	if err != nil || len(lm.Points) == 0 {
		t.Fatalf("CollideHulls with sanitized SATCache = %+v, %v", lm, err)
	}
}

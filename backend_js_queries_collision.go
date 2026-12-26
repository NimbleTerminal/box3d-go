//go:build js && wasm

package box3d

import (
	"encoding/binary"
	"math"
	"sync"
	"syscall/js"
	"unsafe"
)

var (
	_ [unsafe.Sizeof(SimplexCache{}) - 16]byte
	_ [16 - unsafe.Sizeof(SimplexCache{})]byte
	_ [unsafe.Sizeof(SimplexVertex{}) - 48]byte
	_ [48 - unsafe.Sizeof(SimplexVertex{})]byte
	_ [unsafe.Sizeof(Simplex{}) - 196]byte
	_ [196 - unsafe.Sizeof(Simplex{})]byte
	_ [unsafe.Sizeof(Sweep{}) - 68]byte
	_ [68 - unsafe.Sizeof(Sweep{})]byte
	_ [unsafe.Sizeof(SATCache{}) - 8]byte
	_ [8 - unsafe.Sizeof(SATCache{})]byte
	_ [unsafe.Sizeof(LocalManifoldPoint{}) - 32]byte
	_ [32 - unsafe.Sizeof(LocalManifoldPoint{})]byte
)

type wasmQCExports struct {
	qcPtr uint32

	worldCastRayClosestEx js.Value
	worldOverlapAABB      js.Value
	worldOverlapShape     js.Value
	worldCastRay          js.Value
	worldCastShape        js.Value
	worldCastMover        js.Value
	worldCollideMover     js.Value
	bodyCastRay           js.Value
	bodyCastShape         js.Value
	bodyOverlapShape      js.Value
	bodyCollideMover      js.Value

	worldOverlapAABBStatic  js.Value
	worldOverlapShapeStatic js.Value
	worldCastRayStatic      js.Value
	worldCastShapeStatic    js.Value
	bodyTimeOfImpactMover   js.Value
	collideMeshAndHull      js.Value
	collideMeshAndSphere    js.Value

	treeCreateAt        js.Value
	treeFreeAt          js.Value
	treeCreateProxy     js.Value
	treeDestroyProxy    js.Value
	treeMoveProxy       js.Value
	treeEnlargeProxy    js.Value
	treeSetCategoryBits js.Value
	treeGetCategoryBits js.Value
	treeGetUserData     js.Value
	treeGetAABB         js.Value
	treeQuery           js.Value
	treeQueryClosest    js.Value
	treeRayCast         js.Value
	treeBoxCast         js.Value
	treeRebuild         js.Value
	treeGetInfo         js.Value
	treeValidate        js.Value
	treeReadBytes       js.Value
	treeLoadBytesAt     js.Value

	computeSphereMass   js.Value
	computeCapsuleMass  js.Value
	computeHullMass     js.Value
	computeSphereAABB   js.Value
	computeCapsuleAABB  js.Value
	computeHullAABB     js.Value
	computeMeshAABB     js.Value
	computeHFAABB       js.Value
	computeCompoundAABB js.Value

	isValidRay js.Value

	overlapSphere   js.Value
	overlapCapsule  js.Value
	overlapHull     js.Value
	overlapMesh     js.Value
	overlapHF       js.Value
	overlapCompound js.Value

	rayCastSphere       js.Value
	rayCastHollowSphere js.Value
	rayCastCapsule      js.Value
	rayCastHull         js.Value
	rayCastMesh         js.Value
	rayCastHF           js.Value
	rayCastCompound     js.Value

	shapeCastSphere   js.Value
	shapeCastCapsule  js.Value
	shapeCastHull     js.Value
	shapeCastMesh     js.Value
	shapeCastHF       js.Value
	shapeCastCompound js.Value

	shapeDistance     js.Value
	shapeCastPair     js.Value
	getSweepTransform js.Value
	timeOfImpact      js.Value

	collideSpheres            js.Value
	collideCapsuleAndSphere   js.Value
	collideHullAndSphere      js.Value
	collideCapsules           js.Value
	collideHullAndCapsule     js.Value
	collideHulls              js.Value
	collideTriangleAndSphere  js.Value
	collideTriangleAndCapsule js.Value
	collideTriangleAndHull    js.Value
}

var (
	wasmQCOnce sync.Once
	wxQC       wasmQCExports
	wasmQCBuf  [8192]byte
)

func b3wasmQC() (*wasmExports, *wasmQCExports) {
	e := b3wasm()
	wasmQCOnce.Do(func() {
		mod := js.Global().Get("__box3d")
		wxQC = wasmQCExports{
			qcPtr:                     uint32(mod.Get("box3d_wasm_qc_buf").Invoke().Int()),
			worldCastRayClosestEx:     mod.Get("box3d_wasm_world_cast_ray_closest_ex"),
			worldOverlapAABB:          mod.Get("box3d_wasm_world_overlap_aabb"),
			worldOverlapShape:         mod.Get("box3d_wasm_world_overlap_shape"),
			worldCastRay:              mod.Get("box3d_wasm_world_cast_ray"),
			worldCastShape:            mod.Get("box3d_wasm_world_cast_shape"),
			worldCastMover:            mod.Get("box3d_wasm_world_cast_mover"),
			worldCollideMover:         mod.Get("box3d_wasm_world_collide_mover"),
			bodyCastRay:               mod.Get("box3d_wasm_body_cast_ray"),
			bodyCastShape:             mod.Get("box3d_wasm_body_cast_shape"),
			bodyOverlapShape:          mod.Get("box3d_wasm_body_overlap_shape"),
			bodyCollideMover:          mod.Get("box3d_wasm_body_collide_mover"),
			worldOverlapAABBStatic:    mod.Get("box3d_wasm_world_overlap_aabb_static"),
			worldOverlapShapeStatic:   mod.Get("box3d_wasm_world_overlap_shape_static"),
			worldCastRayStatic:        mod.Get("box3d_wasm_world_cast_ray_static"),
			worldCastShapeStatic:      mod.Get("box3d_wasm_world_cast_shape_static"),
			bodyTimeOfImpactMover:     mod.Get("box3d_wasm_body_time_of_impact_mover"),
			collideMeshAndHull:        mod.Get("box3d_wasm_collide_mesh_and_hull"),
			collideMeshAndSphere:      mod.Get("box3d_wasm_collide_mesh_and_sphere"),
			treeCreateAt:              mod.Get("box3d_wasm_tree_create_at"),
			treeFreeAt:                mod.Get("box3d_wasm_tree_free_at"),
			treeCreateProxy:           mod.Get("box3d_wasm_tree_create_proxy"),
			treeDestroyProxy:          mod.Get("box3d_wasm_tree_destroy_proxy"),
			treeMoveProxy:             mod.Get("box3d_wasm_tree_move_proxy"),
			treeEnlargeProxy:          mod.Get("box3d_wasm_tree_enlarge_proxy"),
			treeSetCategoryBits:       mod.Get("box3d_wasm_tree_set_category_bits"),
			treeGetCategoryBits:       mod.Get("box3d_wasm_tree_get_category_bits"),
			treeGetUserData:           mod.Get("box3d_wasm_tree_get_user_data"),
			treeGetAABB:               mod.Get("box3d_wasm_tree_get_aabb"),
			treeQuery:                 mod.Get("box3d_wasm_tree_query"),
			treeQueryClosest:          mod.Get("box3d_wasm_tree_query_closest"),
			treeRayCast:               mod.Get("box3d_wasm_tree_ray_cast"),
			treeBoxCast:               mod.Get("box3d_wasm_tree_box_cast"),
			treeRebuild:               mod.Get("box3d_wasm_tree_rebuild"),
			treeGetInfo:               mod.Get("box3d_wasm_tree_get_info"),
			treeValidate:              mod.Get("box3d_wasm_tree_validate"),
			treeReadBytes:             mod.Get("box3d_wasm_tree_read_bytes"),
			treeLoadBytesAt:           mod.Get("box3d_wasm_tree_load_bytes_at"),
			computeSphereMass:         mod.Get("box3d_wasm_compute_sphere_mass"),
			computeCapsuleMass:        mod.Get("box3d_wasm_compute_capsule_mass"),
			computeHullMass:           mod.Get("box3d_wasm_compute_hull_mass"),
			computeSphereAABB:         mod.Get("box3d_wasm_compute_sphere_aabb"),
			computeCapsuleAABB:        mod.Get("box3d_wasm_compute_capsule_aabb"),
			computeHullAABB:           mod.Get("box3d_wasm_compute_hull_aabb"),
			computeMeshAABB:           mod.Get("box3d_wasm_compute_mesh_aabb"),
			computeHFAABB:             mod.Get("box3d_wasm_compute_hf_aabb"),
			computeCompoundAABB:       mod.Get("box3d_wasm_compute_compound_aabb"),
			isValidRay:                mod.Get("box3d_wasm_is_valid_ray"),
			overlapSphere:             mod.Get("box3d_wasm_overlap_sphere"),
			overlapCapsule:            mod.Get("box3d_wasm_overlap_capsule"),
			overlapHull:               mod.Get("box3d_wasm_overlap_hull"),
			overlapMesh:               mod.Get("box3d_wasm_overlap_mesh"),
			overlapHF:                 mod.Get("box3d_wasm_overlap_hf"),
			overlapCompound:           mod.Get("box3d_wasm_overlap_compound"),
			rayCastSphere:             mod.Get("box3d_wasm_ray_cast_sphere"),
			rayCastHollowSphere:       mod.Get("box3d_wasm_ray_cast_hollow_sphere"),
			rayCastCapsule:            mod.Get("box3d_wasm_ray_cast_capsule"),
			rayCastHull:               mod.Get("box3d_wasm_ray_cast_hull"),
			rayCastMesh:               mod.Get("box3d_wasm_ray_cast_mesh"),
			rayCastHF:                 mod.Get("box3d_wasm_ray_cast_hf"),
			rayCastCompound:           mod.Get("box3d_wasm_ray_cast_compound"),
			shapeCastSphere:           mod.Get("box3d_wasm_shape_cast_sphere"),
			shapeCastCapsule:          mod.Get("box3d_wasm_shape_cast_capsule"),
			shapeCastHull:             mod.Get("box3d_wasm_shape_cast_hull"),
			shapeCastMesh:             mod.Get("box3d_wasm_shape_cast_mesh"),
			shapeCastHF:               mod.Get("box3d_wasm_shape_cast_hf"),
			shapeCastCompound:         mod.Get("box3d_wasm_shape_cast_compound"),
			shapeDistance:             mod.Get("box3d_wasm_shape_distance"),
			shapeCastPair:             mod.Get("box3d_wasm_shape_cast_pair"),
			getSweepTransform:         mod.Get("box3d_wasm_get_sweep_transform"),
			timeOfImpact:              mod.Get("box3d_wasm_time_of_impact"),
			collideSpheres:            mod.Get("box3d_wasm_collide_spheres"),
			collideCapsuleAndSphere:   mod.Get("box3d_wasm_collide_capsule_and_sphere"),
			collideHullAndSphere:      mod.Get("box3d_wasm_collide_hull_and_sphere"),
			collideCapsules:           mod.Get("box3d_wasm_collide_capsules"),
			collideHullAndCapsule:     mod.Get("box3d_wasm_collide_hull_and_capsule"),
			collideHulls:              mod.Get("box3d_wasm_collide_hulls"),
			collideTriangleAndSphere:  mod.Get("box3d_wasm_collide_triangle_and_sphere"),
			collideTriangleAndCapsule: mod.Get("box3d_wasm_collide_triangle_and_capsule"),
			collideTriangleAndHull:    mod.Get("box3d_wasm_collide_triangle_and_hull"),
		}
	})
	return e, &wxQC
}

func (q *wasmQCExports) writeBuf(e *wasmExports, n int) {
	js.CopyBytesToJS(e.memView(q.qcPtr, n), wasmQCBuf[:n])
}

func (q *wasmQCExports) readBuf(e *wasmExports, n int) {
	js.CopyBytesToGo(wasmQCBuf[:n], e.memView(q.qcPtr, n))
}

func qcPutF32(off int, v float32) {
	binary.LittleEndian.PutUint32(wasmQCBuf[off:off+4], math.Float32bits(v))
}

func qcPutF64(off int, v float64) {
	binary.LittleEndian.PutUint64(wasmQCBuf[off:off+8], math.Float64bits(v))
}

func qcPutU64(off int, v uint64) {
	binary.LittleEndian.PutUint64(wasmQCBuf[off:off+8], v)
}

func qcGetF32(off int) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(wasmQCBuf[off : off+4]))
}

func qcGetF64(off int) float64 {
	return math.Float64frombits(binary.LittleEndian.Uint64(wasmQCBuf[off : off+8]))
}

func qcGetI32(off int) int32 {
	return int32(binary.LittleEndian.Uint32(wasmQCBuf[off : off+4]))
}

func qcGetU64(off int) uint64 {
	return binary.LittleEndian.Uint64(wasmQCBuf[off : off+8])
}

func qcGetVec3(off int) Vec3 {
	return Vec3{X: qcGetF32(off), Y: qcGetF32(off + 4), Z: qcGetF32(off + 8)}
}

func qcGetAABB(off int) AABB {
	return AABB{LowerBound: qcGetVec3(off), UpperBound: qcGetVec3(off + 12)}
}

func qcPutAABB(off int, b AABB) {
	qcPutF32(off+0, b.LowerBound.X)
	qcPutF32(off+4, b.LowerBound.Y)
	qcPutF32(off+8, b.LowerBound.Z)
	qcPutF32(off+12, b.UpperBound.X)
	qcPutF32(off+16, b.UpperBound.Y)
	qcPutF32(off+20, b.UpperBound.Z)
}

func qcPutPoints(off int, pts []Vec3) int {
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&pts[0])), len(pts)*12)
	copy(wasmQCBuf[off:off+len(raw)], raw)
	return off + len(raw)
}

func qcStageFilter(f QueryFilter) {
	qcPutU64(0, f.CategoryBits)
	qcPutU64(8, f.MaskBits)
	qcPutU64(16, f.ID)
	clear(wasmQCBuf[24:152])
	if f.Name != "" {
		n := len(f.Name)
		if n > 127 {
			n = 127
		}
		copy(wasmQCBuf[24:24+n], f.Name[:n])
	}
}

func qcPutWorldXf(off int, xf Transform) {
	qcPutF64(off+0, float64(xf.P.X))
	qcPutF64(off+8, float64(xf.P.Y))
	qcPutF64(off+16, float64(xf.P.Z))
	qcPutF32(off+24, xf.Q.X)
	qcPutF32(off+28, xf.Q.Y)
	qcPutF32(off+32, xf.Q.Z)
	qcPutF32(off+36, xf.Q.W)
}

func qcReadTreeStats(e *wasmExports, q *wasmQCExports) TreeStats {
	q.readBuf(e, 8)
	return TreeStats{NodeVisits: int(qcGetI32(0)), LeafVisits: int(qcGetI32(4))}
}

func qcReadCastOutput(e *wasmExports, q *wasmQCExports) CastOutput {
	q.readBuf(e, 48)
	return CastOutput{
		Normal:        qcGetVec3(0),
		Point:         qcGetVec3(12),
		Fraction:      qcGetF32(24),
		Iterations:    int(qcGetI32(28)),
		TriangleIndex: qcGetI32(32),
		ChildIndex:    qcGetI32(36),
		MaterialIndex: qcGetI32(40),
		Hit:           qcGetI32(44) != 0,
	}
}

func qcReadBodyCastResult(e *wasmExports, q *wasmQCExports, worldGen uint16) BodyCastResult {
	q.readBuf(e, 72)
	iters := int(qcGetI32(60))
	if qcGetI32(64) == 0 {
		return BodyCastResult{Iterations: iters}
	}
	return BodyCastResult{
		Hit:            true,
		Shape:          makeShape(qcGetU64(0), worldGen),
		UserMaterialID: qcGetU64(8),
		Point:          Pos{X: PosScalar(qcGetF64(16)), Y: PosScalar(qcGetF64(24)), Z: PosScalar(qcGetF64(32))},
		Normal:         qcGetVec3(40),
		Fraction:       qcGetF32(52),
		TriangleIndex:  qcGetI32(56),
		Iterations:     iters,
	}
}

// qcReadLocalManifold decodes a box3d_local_manifold at wasmQCBuf[16:]: a 40-byte header
// (normal, triangleNormal, pointCount, triangleIndex, feature, reserved) and 32-byte points.
func qcReadLocalManifold(e *wasmExports, q *wasmQCExports) LocalManifold {
	const (
		base    = 16
		hdrSize = 40
		ptSize  = 32
	)
	// Read the header first to find the exact pointCount.
	q.readBuf(e, base+hdrSize)
	cnt := int(qcGetI32(base + 24))
	if cnt < 0 {
		cnt = 0
	} else if cnt > 64 {
		cnt = 64
	}
	var pts []LocalManifoldPoint
	if cnt > 0 {
		q.readBuf(e, base+hdrSize+cnt*ptSize)
		pts = make([]LocalManifoldPoint, cnt)
		copy(unsafe.Slice((*byte)(unsafe.Pointer(&pts[0])), cnt*ptSize), wasmQCBuf[base+hdrSize:base+hdrSize+cnt*ptSize])
	}
	return LocalManifold{
		Normal:         qcGetVec3(base + 0),
		TriangleNormal: qcGetVec3(base + 12),
		Points:         pts,
		TriangleIndex:  qcGetI32(base + 28),
		Feature:        TriangleFeature(qcGetI32(base + 32)),
	}
}

// World & Body spatial queries and Mover WASM backend

func backendWorldCastRayClosestEx(w World, origin Pos, translation Vec3, filter QueryFilter) (RayResult, error) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	q.writeBuf(e, 152)
	if q.worldCastRayClosestEx.Invoke(
		int(w.Store()),
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		float64(translation.X), float64(translation.Y), float64(translation.Z),
	).Int() == 0 {
		return RayResult{}, ErrInvalidWorld
	}
	q.readBuf(e, 76)
	if qcGetI32(72) == 0 {
		return RayResult{
			Hit:        false,
			NodeVisits: qcGetI32(64),
			LeafVisits: qcGetI32(68),
		}, nil
	}
	return RayResult{
		Hit:            true,
		Shape:          makeShape(qcGetU64(0), w.generation),
		UserMaterialID: qcGetU64(8),
		Point:          Pos{X: PosScalar(qcGetF64(16)), Y: PosScalar(qcGetF64(24)), Z: PosScalar(qcGetF64(32))},
		Normal:         qcGetVec3(40),
		Fraction:       qcGetF32(52),
		TriangleIndex:  qcGetI32(56),
		ChildIndex:     qcGetI32(60),
		NodeVisits:     qcGetI32(64),
		LeafVisits:     qcGetI32(68),
	}, nil
}

func backendWorldOverlapAABB(packedWorld uint32, aabb AABB, filter QueryFilter, callSlot int32, staticOnly bool) (TreeStats, bool) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	qcPutAABB(152, aabb)
	q.writeBuf(e, 176)
	fn := q.worldOverlapAABB
	if staticOnly {
		fn = q.worldOverlapAABBStatic
	}
	if fn.Invoke(int(packedWorld), int(callSlot)).Int() == 0 {
		return TreeStats{}, false
	}
	return qcReadTreeStats(e, q), true
}

func backendWorldOverlapShape(packedWorld uint32, origin Pos, proxy ShapeProxy, filter QueryFilter, callSlot int32, staticOnly bool) (TreeStats, bool) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	end := qcPutPoints(152, proxy.Points)
	q.writeBuf(e, end)
	fn := q.worldOverlapShape
	if staticOnly {
		fn = q.worldOverlapShapeStatic
	}
	if fn.Invoke(int(packedWorld), float64(origin.X), float64(origin.Y), float64(origin.Z), len(proxy.Points), float64(proxy.Radius), int(callSlot)).Int() == 0 {
		return TreeStats{}, false
	}
	return qcReadTreeStats(e, q), true
}

func backendWorldCastRay(packedWorld uint32, origin Pos, translation Vec3, filter QueryFilter, callSlot int32, staticOnly bool) (TreeStats, bool) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	q.writeBuf(e, 152)
	fn := q.worldCastRay
	if staticOnly {
		fn = q.worldCastRayStatic
	}
	if fn.Invoke(
		int(packedWorld),
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		float64(translation.X), float64(translation.Y), float64(translation.Z),
		int(callSlot),
	).Int() == 0 {
		return TreeStats{}, false
	}
	return qcReadTreeStats(e, q), true
}

func backendWorldCastShape(packedWorld uint32, origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, callSlot int32, staticOnly bool) (TreeStats, bool) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	end := qcPutPoints(152, proxy.Points)
	q.writeBuf(e, end)
	fn := q.worldCastShape
	if staticOnly {
		fn = q.worldCastShapeStatic
	}
	if fn.Invoke(
		int(packedWorld),
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		len(proxy.Points), float64(proxy.Radius),
		float64(translation.X), float64(translation.Y), float64(translation.Z),
		int(callSlot),
	).Int() == 0 {
		return TreeStats{}, false
	}
	return qcReadTreeStats(e, q), true
}

func backendWorldCastMover(packedWorld uint32, origin Pos, mover Capsule, translation Vec3, filter QueryFilter, callSlot int32, hasFilter bool) (float32, bool) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	q.writeBuf(e, 152)
	if q.worldCastMover.Invoke(
		int(packedWorld),
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		float64(mover.Center1.X), float64(mover.Center1.Y), float64(mover.Center1.Z),
		float64(mover.Center2.X), float64(mover.Center2.Y), float64(mover.Center2.Z),
		float64(mover.Radius),
		float64(translation.X), float64(translation.Y), float64(translation.Z),
		int(callSlot), boolInt(hasFilter),
	).Int() == 0 {
		return 0, false
	}
	q.readBuf(e, 4)
	return qcGetF32(0), true
}

func backendWorldCollideMover(packedWorld uint32, origin Pos, mover Capsule, filter QueryFilter, callSlot int32) bool {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	q.writeBuf(e, 152)
	return q.worldCollideMover.Invoke(
		int(packedWorld),
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		float64(mover.Center1.X), float64(mover.Center1.Y), float64(mover.Center1.Z),
		float64(mover.Center2.X), float64(mover.Center2.Y), float64(mover.Center2.Z),
		float64(mover.Radius),
		int(callSlot),
	).Int() != 0
}

func backendBodyCastRay(b Body, origin Pos, translation Vec3, filter QueryFilter, maxFraction float32, bodyXf Transform) (BodyCastResult, error) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	qcPutWorldXf(152, bodyXf)
	q.writeBuf(e, 192)
	hi, lo := splitU64(b.packed())
	if q.bodyCastRay.Invoke(
		hi, lo,
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		float64(translation.X), float64(translation.Y), float64(translation.Z),
		float64(maxFraction),
	).Int() == 0 {
		return BodyCastResult{}, ErrInvalidBody
	}
	return qcReadBodyCastResult(e, q, b.worldGen), nil
}

func backendBodyCastShape(b Body, origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, maxFraction float32, canEncroach bool, bodyXf Transform) (BodyCastResult, error) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	qcPutWorldXf(152, bodyXf)
	end := qcPutPoints(192, proxy.Points)
	q.writeBuf(e, end)
	hi, lo := splitU64(b.packed())
	if q.bodyCastShape.Invoke(
		hi, lo,
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		len(proxy.Points), float64(proxy.Radius),
		float64(translation.X), float64(translation.Y), float64(translation.Z),
		float64(maxFraction), boolInt(canEncroach),
	).Int() == 0 {
		return BodyCastResult{}, ErrInvalidBody
	}
	return qcReadBodyCastResult(e, q, b.worldGen), nil
}

func backendBodyOverlapShape(packedBody uint64, origin Pos, proxy ShapeProxy, filter QueryFilter, bodyXf Transform) (bool, error) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	qcPutWorldXf(152, bodyXf)
	end := qcPutPoints(192, proxy.Points)
	q.writeBuf(e, end)
	hi, lo := splitU64(packedBody)
	rc := q.bodyOverlapShape.Invoke(hi, lo, float64(origin.X), float64(origin.Y), float64(origin.Z), len(proxy.Points), float64(proxy.Radius)).Int()
	if rc < 0 {
		return false, ErrInvalidBody
	}
	return rc != 0, nil
}

func backendBodyCollideMover(b Body, dst []BodyPlaneResult, origin Pos, mover Capsule, filter QueryFilter, bodyXf Transform, maxPlanes int) ([]BodyPlaneResult, error) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	qcPutWorldXf(152, bodyXf)
	q.writeBuf(e, 192)
	// box3d_body_plane_result is 48 bytes: packed shape id, plane, point, then three int32 indices.
	const planeSize = 48
	ptr := uint32(e.alloc.Invoke(maxPlanes * planeSize).Int())
	if ptr == 0 {
		return dst, ErrInvalidBody
	}
	defer e.free.Invoke(int(ptr))
	hi, lo := splitU64(b.packed())
	n := q.bodyCollideMover.Invoke(
		hi, lo,
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		float64(mover.Center1.X), float64(mover.Center1.Y), float64(mover.Center1.Z),
		float64(mover.Center2.X), float64(mover.Center2.Y), float64(mover.Center2.Z),
		float64(mover.Radius),
		int(ptr), maxPlanes,
	).Int()
	if n < 0 {
		return dst, ErrInvalidBody
	}
	if n == 0 {
		return dst, nil
	}
	raw := make([]byte, n*planeSize)
	js.CopyBytesToGo(raw, e.memView(ptr, n*planeSize))
	out := dst
	for i := 0; i < n; i++ {
		off := i * planeSize
		out = append(out, BodyPlaneResult{
			Shape: makeShape(binary.LittleEndian.Uint64(raw[off:off+8]), b.worldGen),
			Result: PlaneResult{
				Plane: Plane{
					Normal: Vec3{
						X: math.Float32frombits(binary.LittleEndian.Uint32(raw[off+8 : off+12])),
						Y: math.Float32frombits(binary.LittleEndian.Uint32(raw[off+12 : off+16])),
						Z: math.Float32frombits(binary.LittleEndian.Uint32(raw[off+16 : off+20])),
					},
					Offset: math.Float32frombits(binary.LittleEndian.Uint32(raw[off+20 : off+24])),
				},
				Point: Vec3{
					X: math.Float32frombits(binary.LittleEndian.Uint32(raw[off+24 : off+28])),
					Y: math.Float32frombits(binary.LittleEndian.Uint32(raw[off+28 : off+32])),
					Z: math.Float32frombits(binary.LittleEndian.Uint32(raw[off+32 : off+36])),
				},
				TriangleIndex: int32(binary.LittleEndian.Uint32(raw[off+36 : off+40])),
				ChildIndex:    int32(binary.LittleEndian.Uint32(raw[off+40 : off+44])),
				MaterialIndex: int32(binary.LittleEndian.Uint32(raw[off+44 : off+48])),
			},
		})
	}
	return out, nil
}

func backendBodyTimeOfImpactMover(b Body, origin Pos, mover Capsule, translation Vec3, filter QueryFilter, bodyXf1, bodyXf2 Transform) (BodyTOIResult, error) {
	e, q := b3wasmQC()
	qcStageFilter(filter)
	qcPutWorldXf(152, bodyXf1)
	qcPutWorldXf(192, bodyXf2)
	q.writeBuf(e, 232)
	hi, lo := splitU64(b.packed())
	if q.bodyTimeOfImpactMover.Invoke(
		hi, lo,
		float64(origin.X), float64(origin.Y), float64(origin.Z),
		float64(mover.Center1.X), float64(mover.Center1.Y), float64(mover.Center1.Z),
		float64(mover.Center2.X), float64(mover.Center2.Y), float64(mover.Center2.Z),
		float64(mover.Radius),
		float64(translation.X), float64(translation.Y), float64(translation.Z),
	).Int() == 0 {
		return BodyTOIResult{}, ErrInvalidBody
	}
	// box3d_body_toi_result: packed shape id (8), point (3 x f64), normal (3 x f32), fraction (f32).
	q.readBuf(e, 48)
	packed := qcGetU64(0)
	if packed == 0 {
		return BodyTOIResult{Fraction: 1}, nil
	}
	return BodyTOIResult{
		Hit:      true,
		Shape:    makeShape(packed, b.worldGen),
		Point:    Pos{X: PosScalar(qcGetF64(8)), Y: PosScalar(qcGetF64(16)), Z: PosScalar(qcGetF64(24))},
		Normal:   qcGetVec3(32),
		Fraction: qcGetF32(44),
	}, nil
}

// DynamicTree WASM backend

func backendTreeCreateAt(slot, proxyCapacity int32) bool {
	_, q := b3wasmQC()
	return q.treeCreateAt.Invoke(int(slot), int(proxyCapacity)).Int() != 0
}

func backendTreeFreeAt(slot int32) {
	_, q := b3wasmQC()
	q.treeFreeAt.Invoke(int(slot))
}

func backendTreeCreateProxy(slot int32, aabb AABB, categoryBits, userData uint64) int32 {
	e, q := b3wasmQC()
	qcPutAABB(0, aabb)
	q.writeBuf(e, 24)
	cHi, cLo := splitU64(categoryBits)
	uHi, uLo := splitU64(userData)
	return int32(q.treeCreateProxy.Invoke(int(slot), cHi, cLo, uHi, uLo).Int())
}

func backendTreeDestroyProxy(slot, proxyID int32) bool {
	_, q := b3wasmQC()
	return q.treeDestroyProxy.Invoke(int(slot), int(proxyID)).Int() != 0
}

func backendTreeMoveProxy(slot, proxyID int32, aabb AABB) bool {
	e, q := b3wasmQC()
	qcPutAABB(0, aabb)
	q.writeBuf(e, 24)
	return q.treeMoveProxy.Invoke(int(slot), int(proxyID)).Int() != 0
}

func backendTreeEnlargeProxy(slot, proxyID int32, aabb AABB) bool {
	e, q := b3wasmQC()
	qcPutAABB(0, aabb)
	q.writeBuf(e, 24)
	return q.treeEnlargeProxy.Invoke(int(slot), int(proxyID)).Int() != 0
}

func backendTreeSetCategoryBits(slot, proxyID int32, categoryBits uint64) bool {
	_, q := b3wasmQC()
	hi, lo := splitU64(categoryBits)
	return q.treeSetCategoryBits.Invoke(int(slot), int(proxyID), hi, lo).Int() != 0
}

func backendTreeGetCategoryBits(slot, proxyID int32) (uint64, bool) {
	e, q := b3wasmQC()
	if q.treeGetCategoryBits.Invoke(int(slot), int(proxyID)).Int() == 0 {
		return 0, false
	}
	q.readBuf(e, 8)
	return qcGetU64(0), true
}

func backendTreeGetUserData(slot, proxyID int32) (uint64, bool) {
	e, q := b3wasmQC()
	if q.treeGetUserData.Invoke(int(slot), int(proxyID)).Int() == 0 {
		return 0, false
	}
	q.readBuf(e, 8)
	return qcGetU64(0), true
}

func backendTreeGetAABB(slot, proxyID int32) (AABB, bool) {
	e, q := b3wasmQC()
	if q.treeGetAABB.Invoke(int(slot), int(proxyID)).Int() == 0 {
		return AABB{}, false
	}
	q.readBuf(e, 24)
	return qcGetAABB(0), true
}

func backendTreeQuery(slot int32, aabb AABB, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	e, q := b3wasmQC()
	qcPutAABB(0, aabb)
	q.writeBuf(e, 24)
	hi, lo := splitU64(maskBits)
	if q.treeQuery.Invoke(int(slot), hi, lo, boolInt(requireAllBits), int(callSlot)).Int() == 0 {
		return TreeStats{}, false
	}
	return qcReadTreeStats(e, q), true
}

func backendTreeQueryClosest(slot int32, point Vec3, maskBits uint64, requireAllBits bool, callSlot int32, minDistSqr float32) (float32, TreeStats, bool) {
	e, q := b3wasmQC()
	hi, lo := splitU64(maskBits)
	if q.treeQueryClosest.Invoke(int(slot), float64(point.X), float64(point.Y), float64(point.Z), hi, lo, boolInt(requireAllBits), int(callSlot), float64(minDistSqr)).Int() == 0 {
		return 0, TreeStats{}, false
	}
	q.readBuf(e, 12)
	return qcGetF32(0), TreeStats{NodeVisits: int(qcGetI32(4)), LeafVisits: int(qcGetI32(8))}, true
}

func backendTreeRayCast(slot int32, input RayCastInput, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	e, q := b3wasmQC()
	hi, lo := splitU64(maskBits)
	if q.treeRayCast.Invoke(
		int(slot),
		float64(input.Origin.X), float64(input.Origin.Y), float64(input.Origin.Z),
		float64(input.Translation.X), float64(input.Translation.Y), float64(input.Translation.Z),
		float64(input.MaxFraction),
		hi, lo, boolInt(requireAllBits), int(callSlot),
	).Int() == 0 {
		return TreeStats{}, false
	}
	return qcReadTreeStats(e, q), true
}

func backendTreeBoxCast(slot int32, input BoxCastInput, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	e, q := b3wasmQC()
	qcPutAABB(0, input.Box)
	q.writeBuf(e, 24)
	hi, lo := splitU64(maskBits)
	if q.treeBoxCast.Invoke(
		int(slot),
		float64(input.Translation.X), float64(input.Translation.Y), float64(input.Translation.Z),
		float64(input.MaxFraction),
		hi, lo, boolInt(requireAllBits), int(callSlot),
	).Int() == 0 {
		return TreeStats{}, false
	}
	return qcReadTreeStats(e, q), true
}

func backendTreeRebuild(slot int32, fullBuild bool) int32 {
	_, q := b3wasmQC()
	return int32(q.treeRebuild.Invoke(int(slot), boolInt(fullBuild)).Int())
}

func backendTreeGetInfo(slot int32) (treeInfo, bool) {
	e, q := b3wasmQC()
	if q.treeGetInfo.Invoke(int(slot)).Int() == 0 {
		return treeInfo{}, false
	}
	q.readBuf(e, 40)
	return treeInfo{
		rootBounds: qcGetAABB(0),
		areaRatio:  qcGetF32(24),
		height:     int(qcGetI32(28)),
		proxyCount: int(qcGetI32(32)),
		byteCount:  int(qcGetI32(36)),
	}, true
}

func backendTreeValidate(slot int32, requireNoMoved bool) bool {
	_, q := b3wasmQC()
	return q.treeValidate.Invoke(int(slot), boolInt(requireNoMoved)).Int() != 0
}

func backendTreeBytes(slot int32) ([]byte, bool) {
	e, q := b3wasmQC()
	n := q.treeReadBytes.Invoke(int(slot), 0, 0).Int()
	if n <= 0 {
		return nil, false
	}
	ptr := uint32(e.alloc.Invoke(n).Int())
	if ptr == 0 {
		return nil, false
	}
	defer e.free.Invoke(int(ptr))
	if q.treeReadBytes.Invoke(int(slot), int(ptr), n).Int() != n {
		return nil, false
	}
	out := make([]byte, n)
	js.CopyBytesToGo(out, e.memView(ptr, n))
	return out, true
}

func backendTreeLoadBytesAt(slot int32, data []byte, scale float32) bool {
	if len(data) == 0 {
		return false
	}
	e, q := b3wasmQC()
	ptr := e.mallocBytes(data)
	if ptr == 0 {
		return false
	}
	defer e.free.Invoke(int(ptr))
	return q.treeLoadBytesAt.Invoke(int(slot), int(ptr), len(data), float64(scale)).Int() != 0
}

// Standalone Geometry Mass, AABB, Overlap, RayCast, ShapeCast, GJK, TOI, Collide* WASM backend

func qcReadMassData(e *wasmExports, q *wasmQCExports) MassData {
	q.readBuf(e, 52)
	var md MassData
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&md)), 52), wasmQCBuf[:52])
	return md
}

func backendComputeSphereMass(s Sphere, density float32) MassData {
	e, q := b3wasmQC()
	q.computeSphereMass.Invoke(float64(s.Center.X), float64(s.Center.Y), float64(s.Center.Z), float64(s.Radius), float64(density))
	return qcReadMassData(e, q)
}

func backendComputeCapsuleMass(c Capsule, density float32) MassData {
	e, q := b3wasmQC()
	q.computeCapsuleMass.Invoke(float64(c.Center1.X), float64(c.Center1.Y), float64(c.Center1.Z), float64(c.Center2.X), float64(c.Center2.Y), float64(c.Center2.Z), float64(c.Radius), float64(density))
	return qcReadMassData(e, q)
}

func backendComputeHullMass(hullSlot int32, density float32) (MassData, bool) {
	e, q := b3wasmQC()
	if q.computeHullMass.Invoke(int(hullSlot), float64(density)).Int() == 0 {
		return MassData{}, false
	}
	return qcReadMassData(e, q), true
}

func backendComputeSphereAABB(s Sphere, xf LocalTransform) AABB {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	q.writeBuf(e, 28)
	q.computeSphereAABB.Invoke(float64(s.Center.X), float64(s.Center.Y), float64(s.Center.Z), float64(s.Radius))
	q.readBuf(e, 24)
	return qcGetAABB(0)
}

func backendComputeCapsuleAABB(c Capsule, xf LocalTransform) AABB {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	q.writeBuf(e, 28)
	q.computeCapsuleAABB.Invoke(float64(c.Center1.X), float64(c.Center1.Y), float64(c.Center1.Z), float64(c.Center2.X), float64(c.Center2.Y), float64(c.Center2.Z), float64(c.Radius))
	q.readBuf(e, 24)
	return qcGetAABB(0)
}

func backendComputeHullAABB(hullSlot int32, xf LocalTransform) (AABB, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	q.writeBuf(e, 28)
	if q.computeHullAABB.Invoke(int(hullSlot)).Int() == 0 {
		return AABB{}, false
	}
	q.readBuf(e, 24)
	return qcGetAABB(0), true
}

func backendComputeMeshAABB(meshSlot int32, xf LocalTransform, scale Vec3) (AABB, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	q.writeBuf(e, 28)
	if q.computeMeshAABB.Invoke(int(meshSlot), float64(scale.X), float64(scale.Y), float64(scale.Z)).Int() == 0 {
		return AABB{}, false
	}
	q.readBuf(e, 24)
	return qcGetAABB(0), true
}

func backendComputeHeightFieldAABB(hfSlot int32, xf LocalTransform) (AABB, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	q.writeBuf(e, 28)
	if q.computeHFAABB.Invoke(int(hfSlot)).Int() == 0 {
		return AABB{}, false
	}
	q.readBuf(e, 24)
	return qcGetAABB(0), true
}

func backendComputeCompoundAABB(compoundSlot int32, xf LocalTransform) (AABB, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	q.writeBuf(e, 28)
	if q.computeCompoundAABB.Invoke(int(compoundSlot)).Int() == 0 {
		return AABB{}, false
	}
	q.readBuf(e, 24)
	return qcGetAABB(0), true
}

func backendIsValidRay(in RayCastInput) bool {
	_, q := b3wasmQC()
	return q.isValidRay.Invoke(float64(in.Origin.X), float64(in.Origin.Y), float64(in.Origin.Z), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction)).Int() != 0
}

func backendOverlapSphere(s Sphere, xf LocalTransform, proxy ShapeProxy) bool {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	end := qcPutPoints(32, proxy.Points)
	q.writeBuf(e, end)
	return q.overlapSphere.Invoke(float64(s.Center.X), float64(s.Center.Y), float64(s.Center.Z), float64(s.Radius), len(proxy.Points), float64(proxy.Radius)).Int() != 0
}

func backendOverlapCapsule(c Capsule, xf LocalTransform, proxy ShapeProxy) bool {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	end := qcPutPoints(32, proxy.Points)
	q.writeBuf(e, end)
	return q.overlapCapsule.Invoke(float64(c.Center1.X), float64(c.Center1.Y), float64(c.Center1.Z), float64(c.Center2.X), float64(c.Center2.Y), float64(c.Center2.Z), float64(c.Radius), len(proxy.Points), float64(proxy.Radius)).Int() != 0
}

func backendOverlapHull(hullSlot int32, xf LocalTransform, proxy ShapeProxy) (bool, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	end := qcPutPoints(32, proxy.Points)
	q.writeBuf(e, end)
	rc := q.overlapHull.Invoke(int(hullSlot), len(proxy.Points), float64(proxy.Radius)).Int()
	return rc > 0, rc >= 0
}

func backendOverlapMesh(meshSlot int32, scale Vec3, xf LocalTransform, proxy ShapeProxy) (bool, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	end := qcPutPoints(32, proxy.Points)
	q.writeBuf(e, end)
	rc := q.overlapMesh.Invoke(int(meshSlot), float64(scale.X), float64(scale.Y), float64(scale.Z), len(proxy.Points), float64(proxy.Radius)).Int()
	return rc > 0, rc >= 0
}

func backendOverlapHeightField(hfSlot int32, xf LocalTransform, proxy ShapeProxy) (bool, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	end := qcPutPoints(32, proxy.Points)
	q.writeBuf(e, end)
	rc := q.overlapHF.Invoke(int(hfSlot), len(proxy.Points), float64(proxy.Radius)).Int()
	return rc > 0, rc >= 0
}

func backendOverlapCompound(compoundSlot int32, xf LocalTransform, proxy ShapeProxy) (bool, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	end := qcPutPoints(32, proxy.Points)
	q.writeBuf(e, end)
	rc := q.overlapCompound.Invoke(int(compoundSlot), len(proxy.Points), float64(proxy.Radius)).Int()
	return rc > 0, rc >= 0
}

func backendRayCastSphere(s Sphere, in RayCastInput) CastOutput {
	e, q := b3wasmQC()
	q.rayCastSphere.Invoke(float64(s.Center.X), float64(s.Center.Y), float64(s.Center.Z), float64(s.Radius), float64(in.Origin.X), float64(in.Origin.Y), float64(in.Origin.Z), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction))
	return qcReadCastOutput(e, q)
}

func backendRayCastHollowSphere(s Sphere, in RayCastInput) CastOutput {
	e, q := b3wasmQC()
	q.rayCastHollowSphere.Invoke(float64(s.Center.X), float64(s.Center.Y), float64(s.Center.Z), float64(s.Radius), float64(in.Origin.X), float64(in.Origin.Y), float64(in.Origin.Z), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction))
	return qcReadCastOutput(e, q)
}

func backendRayCastCapsule(c Capsule, in RayCastInput) CastOutput {
	e, q := b3wasmQC()
	q.rayCastCapsule.Invoke(float64(c.Center1.X), float64(c.Center1.Y), float64(c.Center1.Z), float64(c.Center2.X), float64(c.Center2.Y), float64(c.Center2.Z), float64(c.Radius), float64(in.Origin.X), float64(in.Origin.Y), float64(in.Origin.Z), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction))
	return qcReadCastOutput(e, q)
}

func backendRayCastHull(hullSlot int32, in RayCastInput) (CastOutput, bool) {
	e, q := b3wasmQC()
	if q.rayCastHull.Invoke(int(hullSlot), float64(in.Origin.X), float64(in.Origin.Y), float64(in.Origin.Z), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction)).Int() == 0 {
		return CastOutput{}, false
	}
	return qcReadCastOutput(e, q), true
}

func backendRayCastMesh(meshSlot int32, scale Vec3, in RayCastInput) (CastOutput, bool) {
	e, q := b3wasmQC()
	if q.rayCastMesh.Invoke(int(meshSlot), float64(scale.X), float64(scale.Y), float64(scale.Z), float64(in.Origin.X), float64(in.Origin.Y), float64(in.Origin.Z), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction)).Int() == 0 {
		return CastOutput{}, false
	}
	return qcReadCastOutput(e, q), true
}

func backendRayCastHeightField(hfSlot int32, in RayCastInput) (CastOutput, bool) {
	e, q := b3wasmQC()
	if q.rayCastHF.Invoke(int(hfSlot), float64(in.Origin.X), float64(in.Origin.Y), float64(in.Origin.Z), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction)).Int() == 0 {
		return CastOutput{}, false
	}
	return qcReadCastOutput(e, q), true
}

func backendRayCastCompound(compoundSlot int32, in RayCastInput) (CastOutput, bool) {
	e, q := b3wasmQC()
	if q.rayCastCompound.Invoke(int(compoundSlot), float64(in.Origin.X), float64(in.Origin.Y), float64(in.Origin.Z), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction)).Int() == 0 {
		return CastOutput{}, false
	}
	return qcReadCastOutput(e, q), true
}

func backendShapeCastSphere(s Sphere, in ShapeCastInput) CastOutput {
	e, q := b3wasmQC()
	end := qcPutPoints(0, in.Proxy.Points)
	q.writeBuf(e, end)
	q.shapeCastSphere.Invoke(float64(s.Center.X), float64(s.Center.Y), float64(s.Center.Z), float64(s.Radius), len(in.Proxy.Points), float64(in.Proxy.Radius), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction), boolInt(in.CanEncroach))
	return qcReadCastOutput(e, q)
}

func backendShapeCastCapsule(c Capsule, in ShapeCastInput) CastOutput {
	e, q := b3wasmQC()
	end := qcPutPoints(0, in.Proxy.Points)
	q.writeBuf(e, end)
	q.shapeCastCapsule.Invoke(float64(c.Center1.X), float64(c.Center1.Y), float64(c.Center1.Z), float64(c.Center2.X), float64(c.Center2.Y), float64(c.Center2.Z), float64(c.Radius), len(in.Proxy.Points), float64(in.Proxy.Radius), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction), boolInt(in.CanEncroach))
	return qcReadCastOutput(e, q)
}

func backendShapeCastHull(hullSlot int32, in ShapeCastInput) (CastOutput, bool) {
	e, q := b3wasmQC()
	end := qcPutPoints(0, in.Proxy.Points)
	q.writeBuf(e, end)
	if q.shapeCastHull.Invoke(int(hullSlot), len(in.Proxy.Points), float64(in.Proxy.Radius), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction), boolInt(in.CanEncroach)).Int() == 0 {
		return CastOutput{}, false
	}
	return qcReadCastOutput(e, q), true
}

func backendShapeCastMesh(meshSlot int32, scale Vec3, in ShapeCastInput) (CastOutput, bool) {
	e, q := b3wasmQC()
	end := qcPutPoints(0, in.Proxy.Points)
	q.writeBuf(e, end)
	if q.shapeCastMesh.Invoke(int(meshSlot), float64(scale.X), float64(scale.Y), float64(scale.Z), len(in.Proxy.Points), float64(in.Proxy.Radius), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction), boolInt(in.CanEncroach)).Int() == 0 {
		return CastOutput{}, false
	}
	return qcReadCastOutput(e, q), true
}

func backendShapeCastHeightField(hfSlot int32, in ShapeCastInput) (CastOutput, bool) {
	e, q := b3wasmQC()
	end := qcPutPoints(0, in.Proxy.Points)
	q.writeBuf(e, end)
	if q.shapeCastHF.Invoke(int(hfSlot), len(in.Proxy.Points), float64(in.Proxy.Radius), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction), boolInt(in.CanEncroach)).Int() == 0 {
		return CastOutput{}, false
	}
	return qcReadCastOutput(e, q), true
}

func backendShapeCastCompound(compoundSlot int32, in ShapeCastInput) (CastOutput, bool) {
	e, q := b3wasmQC()
	end := qcPutPoints(0, in.Proxy.Points)
	q.writeBuf(e, end)
	if q.shapeCastCompound.Invoke(int(compoundSlot), len(in.Proxy.Points), float64(in.Proxy.Radius), float64(in.Translation.X), float64(in.Translation.Y), float64(in.Translation.Z), float64(in.MaxFraction), boolInt(in.CanEncroach)).Int() == 0 {
		return CastOutput{}, false
	}
	return qcReadCastOutput(e, q), true
}

func backendShapeDistance(in DistanceInput, cache *SimplexCache, debugSimplexes []Simplex) DistanceOutput {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], in.Transform)
	if cache != nil {
		copy(wasmQCBuf[32:48], unsafe.Slice((*byte)(unsafe.Pointer(cache)), 16))
	} else {
		clear(wasmQCBuf[32:48])
	}
	end := qcPutPoints(48, in.ProxyA.Points)
	end = qcPutPoints(end, in.ProxyB.Points)
	q.writeBuf(e, end)

	var simpPtr uint32
	if len(debugSimplexes) > 0 {
		simpPtr = uint32(e.alloc.Invoke(len(debugSimplexes) * 196).Int())
		if simpPtr != 0 {
			defer e.free.Invoke(int(simpPtr))
		}
	}
	simpCap := 0
	if simpPtr != 0 {
		simpCap = len(debugSimplexes)
	}
	q.shapeDistance.Invoke(len(in.ProxyA.Points), float64(in.ProxyA.Radius), len(in.ProxyB.Points), float64(in.ProxyB.Radius), boolInt(in.UseRadii), int(simpPtr), simpCap)
	q.readBuf(e, 64)
	if cache != nil {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(cache)), 16), wasmQCBuf[48:64])
	}
	simpCount := int(qcGetI32(44))
	if simpPtr != 0 && simpCount > 0 {
		n := simpCount
		if n > len(debugSimplexes) {
			n = len(debugSimplexes)
		}
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&debugSimplexes[0])), n*196), e.memView(simpPtr, n*196))
	}
	return DistanceOutput{
		PointA:       qcGetVec3(0),
		PointB:       qcGetVec3(12),
		Normal:       qcGetVec3(24),
		Distance:     qcGetF32(36),
		Iterations:   int(qcGetI32(40)),
		SimplexCount: simpCount,
	}
}

func backendShapeCastPair(in ShapeCastPairInput) CastOutput {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], in.Transform)
	end := qcPutPoints(32, in.ProxyA.Points)
	end = qcPutPoints(end, in.ProxyB.Points)
	q.writeBuf(e, end)
	q.shapeCastPair.Invoke(
		len(in.ProxyA.Points), float64(in.ProxyA.Radius),
		len(in.ProxyB.Points), float64(in.ProxyB.Radius),
		float64(in.TranslationB.X), float64(in.TranslationB.Y), float64(in.TranslationB.Z),
		float64(in.MaxFraction), boolInt(in.CanEncroach),
	)
	return qcReadCastOutput(e, q)
}

func backendGetSweepTransform(sw Sweep, time float32) LocalTransform {
	e, q := b3wasmQC()
	copy(wasmQCBuf[:68], unsafe.Slice((*byte)(unsafe.Pointer(&sw)), 68))
	q.writeBuf(e, 68)
	q.getSweepTransform.Invoke(float64(time))
	q.readBuf(e, 28)
	var out LocalTransform
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 28), wasmQCBuf[:28])
	return out
}

func backendTimeOfImpact(in TOIInput) TOIOutput {
	e, q := b3wasmQC()
	copy(wasmQCBuf[0:68], unsafe.Slice((*byte)(unsafe.Pointer(&in.SweepA)), 68))
	copy(wasmQCBuf[68:136], unsafe.Slice((*byte)(unsafe.Pointer(&in.SweepB)), 68))
	end := qcPutPoints(136, in.ProxyA.Points)
	end = qcPutPoints(end, in.ProxyB.Points)
	q.writeBuf(e, end)
	q.timeOfImpact.Invoke(len(in.ProxyA.Points), float64(in.ProxyA.Radius), len(in.ProxyB.Points), float64(in.ProxyB.Radius), float64(in.MaxFraction))
	q.readBuf(e, 52)
	return TOIOutput{
		State:              TOIState(qcGetI32(0)),
		Point:              qcGetVec3(4),
		Normal:             qcGetVec3(16),
		Fraction:           qcGetF32(28),
		Distance:           qcGetF32(32),
		DistanceIterations: int(qcGetI32(36)),
		PushBackIterations: int(qcGetI32(40)),
		RootIterations:     int(qcGetI32(44)),
		UsedFallback:       qcGetI32(48) != 0,
	}
}

func backendCollideSpheres(sA, sB Sphere, xfBtoA LocalTransform) LocalManifold {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xfBtoA)
	q.writeBuf(e, 28)
	q.collideSpheres.Invoke(float64(sA.Center.X), float64(sA.Center.Y), float64(sA.Center.Z), float64(sA.Radius), float64(sB.Center.X), float64(sB.Center.Y), float64(sB.Center.Z), float64(sB.Radius))
	return qcReadLocalManifold(e, q)
}

func backendCollideCapsuleAndSphere(cA Capsule, sB Sphere, xfBtoA LocalTransform) LocalManifold {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xfBtoA)
	q.writeBuf(e, 28)
	q.collideCapsuleAndSphere.Invoke(float64(cA.Center1.X), float64(cA.Center1.Y), float64(cA.Center1.Z), float64(cA.Center2.X), float64(cA.Center2.Y), float64(cA.Center2.Z), float64(cA.Radius), float64(sB.Center.X), float64(sB.Center.Y), float64(sB.Center.Z), float64(sB.Radius))
	return qcReadLocalManifold(e, q)
}

func backendCollideHullAndSphere(hullSlotA int32, sB Sphere, xfBtoA LocalTransform, cache *SimplexCache) (LocalManifold, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xfBtoA)
	if cache != nil {
		copy(wasmQCBuf[36:52], unsafe.Slice((*byte)(unsafe.Pointer(cache)), 16))
	} else {
		clear(wasmQCBuf[36:52])
	}
	q.writeBuf(e, 52)
	if q.collideHullAndSphere.Invoke(int(hullSlotA), float64(sB.Center.X), float64(sB.Center.Y), float64(sB.Center.Z), float64(sB.Radius)).Int() == 0 {
		return LocalManifold{}, false
	}
	m := qcReadLocalManifold(e, q)
	if cache != nil {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(cache)), 16), wasmQCBuf[0:16])
	}
	return m, true
}

func backendCollideCapsules(cA, cB Capsule, xfBtoA LocalTransform) LocalManifold {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xfBtoA)
	q.writeBuf(e, 28)
	q.collideCapsules.Invoke(
		float64(cA.Center1.X), float64(cA.Center1.Y), float64(cA.Center1.Z), float64(cA.Center2.X), float64(cA.Center2.Y), float64(cA.Center2.Z), float64(cA.Radius),
		float64(cB.Center1.X), float64(cB.Center1.Y), float64(cB.Center1.Z), float64(cB.Center2.X), float64(cB.Center2.Y), float64(cB.Center2.Z), float64(cB.Radius),
	)
	return qcReadLocalManifold(e, q)
}

func backendCollideHullAndCapsule(hullSlotA int32, cB Capsule, xfBtoA LocalTransform, cache *SimplexCache) (LocalManifold, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xfBtoA)
	if cache != nil {
		copy(wasmQCBuf[36:52], unsafe.Slice((*byte)(unsafe.Pointer(cache)), 16))
	} else {
		clear(wasmQCBuf[36:52])
	}
	q.writeBuf(e, 52)
	if q.collideHullAndCapsule.Invoke(
		int(hullSlotA),
		float64(cB.Center1.X), float64(cB.Center1.Y), float64(cB.Center1.Z),
		float64(cB.Center2.X), float64(cB.Center2.Y), float64(cB.Center2.Z),
		float64(cB.Radius),
	).Int() == 0 {
		return LocalManifold{}, false
	}
	m := qcReadLocalManifold(e, q)
	if cache != nil {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(cache)), 16), wasmQCBuf[0:16])
	}
	return m, true
}

func backendCollideHulls(hullSlotA, hullSlotB int32, xfBtoA LocalTransform, cache *SATCache) (LocalManifold, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xfBtoA)
	if cache != nil {
		copy(wasmQCBuf[36:44], unsafe.Slice((*byte)(unsafe.Pointer(cache)), 8))
	} else {
		clear(wasmQCBuf[36:44])
	}
	q.writeBuf(e, 44)
	if q.collideHulls.Invoke(int(hullSlotA), int(hullSlotB)).Int() == 0 {
		return LocalManifold{}, false
	}
	m := qcReadLocalManifold(e, q)
	if cache != nil {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(cache)), 8), wasmQCBuf[0:8])
	}
	return m, true
}

func backendCollideTriangleAndSphere(triA [3]Vec3, sB Sphere) LocalManifold {
	e, q := b3wasmQC()
	copy(wasmQCBuf[:36], unsafe.Slice((*byte)(unsafe.Pointer(&triA[0])), 36))
	q.writeBuf(e, 36)
	q.collideTriangleAndSphere.Invoke(float64(sB.Center.X), float64(sB.Center.Y), float64(sB.Center.Z), float64(sB.Radius))
	return qcReadLocalManifold(e, q)
}

func backendCollideTriangleAndCapsule(triA [3]Vec3, cB Capsule, cache *SimplexCache) LocalManifold {
	e, q := b3wasmQC()
	copy(wasmQCBuf[:36], unsafe.Slice((*byte)(unsafe.Pointer(&triA[0])), 36))
	if cache != nil {
		copy(wasmQCBuf[36:52], unsafe.Slice((*byte)(unsafe.Pointer(cache)), 16))
	} else {
		clear(wasmQCBuf[36:52])
	}
	q.writeBuf(e, 52)
	q.collideTriangleAndCapsule.Invoke(
		float64(cB.Center1.X), float64(cB.Center1.Y), float64(cB.Center1.Z),
		float64(cB.Center2.X), float64(cB.Center2.Y), float64(cB.Center2.Z),
		float64(cB.Radius),
	)
	m := qcReadLocalManifold(e, q)
	if cache != nil {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(cache)), 16), wasmQCBuf[0:16])
	}
	return m
}

func backendCollideTriangleAndHull(triA [3]Vec3, hullSlotB int32, enableSpeculative bool, cache *SATCache) (LocalManifold, bool) {
	e, q := b3wasmQC()
	copy(wasmQCBuf[:36], unsafe.Slice((*byte)(unsafe.Pointer(&triA[0])), 36))
	if cache != nil {
		copy(wasmQCBuf[36:44], unsafe.Slice((*byte)(unsafe.Pointer(cache)), 8))
	} else {
		clear(wasmQCBuf[36:44])
	}
	q.writeBuf(e, 44)
	if q.collideTriangleAndHull.Invoke(int(hullSlotB), boolInt(enableSpeculative)).Int() == 0 {
		return LocalManifold{}, false
	}
	m := qcReadLocalManifold(e, q)
	if cache != nil {
		copy(unsafe.Slice((*byte)(unsafe.Pointer(cache)), 8), wasmQCBuf[0:8])
	}
	return m, true
}

// qcReadMeshManifolds copies n box3d_manifold structs (268 bytes each, byte-compatible with
// Manifold) from the start of the query buffer.
func qcReadMeshManifolds(e *wasmExports, q *wasmQCExports, n int) ([]Manifold, bool) {
	if n < 0 {
		return nil, false
	}
	if n == 0 {
		return nil, true
	}
	if n > MaxMeshManifolds {
		n = MaxMeshManifolds
	}
	const manifoldSize = int(unsafe.Sizeof(Manifold{}))
	q.readBuf(e, n*manifoldSize)
	out := make([]Manifold, n)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), n*manifoldSize), wasmQCBuf[:n*manifoldSize])
	return out, true
}

// backendCollideMeshAndHull returns up to maxManifolds manifolds, or ok == false for a bad slot.
func backendCollideMeshAndHull(meshSlotA int32, scale Vec3, hullSlotB int32, xf LocalTransform, enableSpeculative, handleGhosts bool, maxManifolds int) ([]Manifold, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	q.writeBuf(e, 28)
	n := q.collideMeshAndHull.Invoke(
		int(meshSlotA), float64(scale.X), float64(scale.Y), float64(scale.Z),
		int(hullSlotB),
		boolInt(enableSpeculative), boolInt(handleGhosts), maxManifolds,
	).Int()
	return qcReadMeshManifolds(e, q, n)
}

// backendCollideMeshAndSphere returns up to maxManifolds manifolds, or ok == false for a bad slot.
func backendCollideMeshAndSphere(meshSlotA int32, scale Vec3, sphereB Sphere, xf LocalTransform, enableSpeculative, handleGhosts bool, maxManifolds int) ([]Manifold, bool) {
	e, q := b3wasmQC()
	wasmPutLocalTransformBytes(wasmQCBuf[:28], xf)
	q.writeBuf(e, 28)
	n := q.collideMeshAndSphere.Invoke(
		int(meshSlotA), float64(scale.X), float64(scale.Y), float64(scale.Z),
		float64(sphereB.Center.X), float64(sphereB.Center.Y), float64(sphereB.Center.Z), float64(sphereB.Radius),
		boolInt(enableSpeculative), boolInt(handleGhosts), maxManifolds,
	).Int()
	return qcReadMeshManifolds(e, q, n)
}

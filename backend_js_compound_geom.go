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
	_ [unsafe.Sizeof(Plane{}) - 16]byte
	_ [16 - unsafe.Sizeof(Plane{})]byte
	_ [unsafe.Sizeof(HullHalfEdge{}) - 4]byte
	_ [4 - unsafe.Sizeof(HullHalfEdge{})]byte
	_ [unsafe.Sizeof(MeshTriangle{}) - 12]byte
	_ [12 - unsafe.Sizeof(MeshTriangle{})]byte
	_ [unsafe.Sizeof(MeshNode{}) - 32]byte
	_ [32 - unsafe.Sizeof(MeshNode{})]byte
	_ [unsafe.Sizeof(LocalTransform{}) - 28]byte
	_ [28 - unsafe.Sizeof(LocalTransform{})]byte
	_ [unsafe.Sizeof(Point2D{}) - 16]byte
	_ [16 - unsafe.Sizeof(Point2D{})]byte
)

// Geometry sources accepted by box3d_wasm_hull_source_read_edge_cosines and
// box3d_wasm_mesh_source_read_adjacency (BOX3D_GEOM_SOURCE_*).
const (
	wasmGeomSourceAsset    = 0
	wasmGeomSourceShape    = 1
	wasmGeomSourceCompound = 2
)

type wasmCGExports struct {
	compoundFreeAt js.Value

	hullGetHeader          js.Value
	hullReadArrays         js.Value
	shapeGetHullHeader     js.Value
	shapeReadHullArrays    js.Value
	hullCloneAt            js.Value
	hullCloneTransformedAt js.Value
	hullMakeBoxAt          js.Value
	hullMakeScaledBoxAt    js.Value
	hullBuildCylinderAt    js.Value
	hullBuildConeAt        js.Value
	hullBuildRockAt        js.Value
	hullBuildComplexAt     js.Value
	hullSourceEdgeCosines  js.Value
	hull2D                 js.Value
	simplifyHull2D         js.Value

	meshGetHeader              js.Value
	meshReadArrays             js.Value
	shapeGetMeshHeader         js.Value
	shapeReadMeshArrays        js.Value
	meshQueryAABB              js.Value
	meshBuildWithDegeneratesAt js.Value
	meshBuildGridAt            js.Value
	meshBuildWaveAt            js.Value
	meshBuildTorusAt           js.Value
	meshBuildBoxAt             js.Value
	meshBuildHollowBoxAt       js.Value
	meshBuildPlatformAt        js.Value
	meshSourceAdjacency        js.Value

	hfGetHeader       js.Value
	hfReadArrays      js.Value
	shapeGetHFHeader  js.Value
	shapeReadHFArrays js.Value
	hfQueryAABB       js.Value
	hfBuildGridAt     js.Value
	hfBuildWaveAt     js.Value

	compoundBuildAt        js.Value
	compoundGetStats       js.Value
	compoundReadBytes      js.Value
	compoundLoadBytesAt    js.Value
	compoundReadMaterials  js.Value
	compoundGetCapsule     js.Value
	compoundGetSphere      js.Value
	compoundGetHullInfo    js.Value
	compoundReadHullArrays js.Value
	compoundGetMeshInfo    js.Value
	compoundReadMeshArrays js.Value
	compoundQueryAABB      js.Value
	createCompoundShape    js.Value

	compoundReadMeshMaterialIndices js.Value
	shapeCheckCompoundSlot          js.Value
	compoundGetBounds               js.Value
}

var (
	wasmCGOnce sync.Once
	wxCG       wasmCGExports
)

func b3wasmCG() (*wasmExports, *wasmCGExports) {
	e := b3wasm()
	wasmCGOnce.Do(func() {
		mod := js.Global().Get("__box3d")
		wxCG = wasmCGExports{
			compoundFreeAt:             mod.Get("box3d_wasm_compound_free_at"),
			hullGetHeader:              mod.Get("box3d_wasm_hull_get_header"),
			hullReadArrays:             mod.Get("box3d_wasm_hull_read_arrays"),
			shapeGetHullHeader:         mod.Get("box3d_wasm_shape_get_hull_header"),
			shapeReadHullArrays:        mod.Get("box3d_wasm_shape_read_hull_arrays"),
			hullCloneAt:                mod.Get("box3d_wasm_hull_clone_at"),
			hullCloneTransformedAt:     mod.Get("box3d_wasm_hull_clone_transformed_at"),
			hullMakeBoxAt:              mod.Get("box3d_wasm_hull_make_box_at"),
			hullMakeScaledBoxAt:        mod.Get("box3d_wasm_hull_make_scaled_box_at"),
			hullBuildCylinderAt:        mod.Get("box3d_wasm_hull_build_cylinder_at"),
			hullBuildConeAt:            mod.Get("box3d_wasm_hull_build_cone_at"),
			hullBuildRockAt:            mod.Get("box3d_wasm_hull_build_rock_at"),
			hullBuildComplexAt:         mod.Get("box3d_wasm_hull_build_complex_at"),
			hullSourceEdgeCosines:      mod.Get("box3d_wasm_hull_source_read_edge_cosines"),
			hull2D:                     mod.Get("box3d_wasm_hull2d"),
			simplifyHull2D:             mod.Get("box3d_wasm_simplify_hull2d"),
			meshGetHeader:              mod.Get("box3d_wasm_mesh_get_header"),
			meshReadArrays:             mod.Get("box3d_wasm_mesh_read_arrays"),
			shapeGetMeshHeader:         mod.Get("box3d_wasm_shape_get_mesh_header"),
			shapeReadMeshArrays:        mod.Get("box3d_wasm_shape_read_mesh_arrays"),
			meshQueryAABB:              mod.Get("box3d_wasm_mesh_query_aabb"),
			meshBuildWithDegeneratesAt: mod.Get("box3d_wasm_mesh_build_with_degenerates_at"),
			meshBuildGridAt:            mod.Get("box3d_wasm_mesh_build_grid_at"),
			meshBuildWaveAt:            mod.Get("box3d_wasm_mesh_build_wave_at"),
			meshBuildTorusAt:           mod.Get("box3d_wasm_mesh_build_torus_at"),
			meshBuildBoxAt:             mod.Get("box3d_wasm_mesh_build_box_at"),
			meshBuildHollowBoxAt:       mod.Get("box3d_wasm_mesh_build_hollow_box_at"),
			meshBuildPlatformAt:        mod.Get("box3d_wasm_mesh_build_platform_at"),
			meshSourceAdjacency:        mod.Get("box3d_wasm_mesh_source_read_adjacency"),
			hfGetHeader:                mod.Get("box3d_wasm_height_field_get_header"),
			hfReadArrays:               mod.Get("box3d_wasm_height_field_read_arrays"),
			shapeGetHFHeader:           mod.Get("box3d_wasm_shape_get_hf_header"),
			shapeReadHFArrays:          mod.Get("box3d_wasm_shape_read_hf_arrays"),
			hfQueryAABB:                mod.Get("box3d_wasm_height_field_query_aabb"),
			hfBuildGridAt:              mod.Get("box3d_wasm_height_field_build_grid_at"),
			hfBuildWaveAt:              mod.Get("box3d_wasm_height_field_build_wave_at"),
			compoundBuildAt:            mod.Get("box3d_wasm_compound_build_at"),
			compoundGetStats:           mod.Get("box3d_wasm_compound_get_stats"),
			compoundReadBytes:          mod.Get("box3d_wasm_compound_read_bytes"),
			compoundLoadBytesAt:        mod.Get("box3d_wasm_compound_load_bytes_at"),
			compoundReadMaterials:      mod.Get("box3d_wasm_compound_read_materials"),
			compoundGetCapsule:         mod.Get("box3d_wasm_compound_get_capsule"),
			compoundGetSphere:          mod.Get("box3d_wasm_compound_get_sphere"),
			compoundGetHullInfo:        mod.Get("box3d_wasm_compound_get_hull_info"),
			compoundReadHullArrays:     mod.Get("box3d_wasm_compound_read_hull_arrays"),
			compoundGetMeshInfo:        mod.Get("box3d_wasm_compound_get_mesh_info"),
			compoundReadMeshArrays:     mod.Get("box3d_wasm_compound_read_mesh_arrays"),
			compoundQueryAABB:          mod.Get("box3d_wasm_compound_query_aabb"),
			createCompoundShape:        mod.Get("box3d_wasm_create_compound_shape"),

			compoundReadMeshMaterialIndices: mod.Get("box3d_wasm_compound_read_mesh_material_indices"),
			shapeCheckCompoundSlot:          mod.Get("box3d_wasm_shape_check_compound_slot"),
			compoundGetBounds:               mod.Get("box3d_wasm_compound_get_bounds"),
		}
	})
	return e, &wxCG
}

func backendCompoundFreeAt(slot int32) {
	_, cg := b3wasmCG()
	cg.compoundFreeAt.Invoke(int(slot))
}

func wasmReadVec3At(off int) Vec3 {
	return Vec3{X: getF32(off), Y: getF32(off + 4), Z: getF32(off + 8)}
}

func wasmReadAABBAt(off int) AABB {
	return AABB{
		LowerBound: wasmReadVec3At(off),
		UpperBound: wasmReadVec3At(off + 12),
	}
}

func wasmReadMatrix3At(off int) Matrix3 {
	return Matrix3{
		CX: wasmReadVec3At(off),
		CY: wasmReadVec3At(off + 12),
		CZ: wasmReadVec3At(off + 24),
	}
}

func wasmReadLocalTransformAt(off int) LocalTransform {
	return LocalTransform{
		P: wasmReadVec3At(off),
		Q: Quat{X: getF32(off + 12), Y: getF32(off + 16), Z: getF32(off + 20), W: getF32(off + 24)},
	}
}

func wasmPutAABBAt(off int, b AABB) {
	putF32(off+0, b.LowerBound.X)
	putF32(off+4, b.LowerBound.Y)
	putF32(off+8, b.LowerBound.Z)
	putF32(off+12, b.UpperBound.X)
	putF32(off+16, b.UpperBound.Y)
	putF32(off+20, b.UpperBound.Z)
}

func wasmPutSurfaceMaterialBytes(dst []byte, m SurfaceMaterial) {
	binary.LittleEndian.PutUint32(dst[0:4], math.Float32bits(m.Friction))
	binary.LittleEndian.PutUint32(dst[4:8], math.Float32bits(m.Restitution))
	binary.LittleEndian.PutUint32(dst[8:12], math.Float32bits(m.RollingResistance))
	binary.LittleEndian.PutUint32(dst[12:16], math.Float32bits(m.TangentVelocity.X))
	binary.LittleEndian.PutUint32(dst[16:20], math.Float32bits(m.TangentVelocity.Y))
	binary.LittleEndian.PutUint32(dst[20:24], math.Float32bits(m.TangentVelocity.Z))
	binary.LittleEndian.PutUint32(dst[24:28], m.CustomColor)
	binary.LittleEndian.PutUint32(dst[28:32], 0)
	binary.LittleEndian.PutUint64(dst[32:40], m.UserMaterialID)
}

func wasmGetSurfaceMaterialBytes(src []byte) SurfaceMaterial {
	return SurfaceMaterial{
		Friction:          math.Float32frombits(binary.LittleEndian.Uint32(src[0:4])),
		Restitution:       math.Float32frombits(binary.LittleEndian.Uint32(src[4:8])),
		RollingResistance: math.Float32frombits(binary.LittleEndian.Uint32(src[8:12])),
		TangentVelocity: Vec3{
			X: math.Float32frombits(binary.LittleEndian.Uint32(src[12:16])),
			Y: math.Float32frombits(binary.LittleEndian.Uint32(src[16:20])),
			Z: math.Float32frombits(binary.LittleEndian.Uint32(src[20:24])),
		},
		CustomColor:    binary.LittleEndian.Uint32(src[24:28]),
		UserMaterialID: binary.LittleEndian.Uint64(src[32:40]),
	}
}

func wasmDecodeHullHeaderAt(off int) (HullSnapshot, int, int, int) {
	snap := HullSnapshot{
		AABB:           wasmReadAABBAt(off + 0),
		SurfaceArea:    getF32(off + 24),
		Volume:         getF32(off + 28),
		InnerRadius:    getF32(off + 32),
		Center:         wasmReadVec3At(off + 36),
		CentralInertia: wasmReadMatrix3At(off + 48),
	}
	vc := int(getI32(off + 84))
	ec := int(getI32(off + 88))
	fc := int(getI32(off + 92))
	return snap, vc, ec, fc
}

func wasmReadHullArrays(e *wasmExports, snap *HullSnapshot, vc, ec, fc int, invoke func(pPtr, vePtr, ePtr, fePtr, plPtr uint32) bool) bool {
	pBytes := vc * 12
	veBytes := vc
	eBytes := ec * 4
	feBytes := fc
	plBytes := fc * 16
	total := pBytes + veBytes + eBytes + feBytes + plBytes
	var base uint32
	if total > 0 {
		base = uint32(e.alloc.Invoke(total).Int())
		if base == 0 {
			return false
		}
		defer e.free.Invoke(int(base))
	}
	var pPtr, vePtr, ePtr, fePtr, plPtr uint32
	cur := base
	if pBytes > 0 {
		pPtr = cur
		cur += uint32(pBytes)
	}
	if eBytes > 0 {
		ePtr = cur
		cur += uint32(eBytes)
	}
	if plBytes > 0 {
		plPtr = cur
		cur += uint32(plBytes)
	}
	if veBytes > 0 {
		vePtr = cur
		cur += uint32(veBytes)
	}
	if feBytes > 0 {
		fePtr = cur
	}
	if !invoke(pPtr, vePtr, ePtr, fePtr, plPtr) {
		return false
	}
	if vc > 0 {
		snap.Points = make([]Vec3, vc)
		snap.VertexEdges = make([]uint8, vc)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.Points[0])), pBytes), e.memView(pPtr, pBytes))
		js.CopyBytesToGo(snap.VertexEdges, e.memView(vePtr, veBytes))
	}
	if ec > 0 {
		snap.HalfEdges = make([]HullHalfEdge, ec)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.HalfEdges[0])), eBytes), e.memView(ePtr, eBytes))
	}
	if fc > 0 {
		snap.FaceEdges = make([]uint8, fc)
		snap.Planes = make([]Plane, fc)
		js.CopyBytesToGo(snap.FaceEdges, e.memView(fePtr, feBytes))
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.Planes[0])), plBytes), e.memView(plPtr, plBytes))
	}
	return true
}

// wasmReadHullEdgeCosines fills snap.EdgeCosines (one value per full edge) from the hull selected by
// (kind, id, index).
func wasmReadHullEdgeCosines(e *wasmExports, cg *wasmCGExports, snap *HullSnapshot, kind int, id uint64, index int32) bool {
	n := len(snap.HalfEdges) / 2
	if n == 0 {
		return true
	}
	ptr := uint32(e.alloc.Invoke(n * 4).Int())
	if ptr == 0 {
		return false
	}
	defer e.free.Invoke(int(ptr))
	hi, lo := splitU64(id)
	got := cg.hullSourceEdgeCosines.Invoke(kind, hi, lo, int(index), int(ptr), n).Int()
	if got < 0 {
		return false
	}
	if got == n {
		snap.EdgeCosines = make([]float32, n)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.EdgeCosines[0])), n*4), e.memView(ptr, n*4))
	}
	return true
}

func backendHullSnapshot(slot int32) (HullSnapshot, bool) {
	e, cg := b3wasmCG()
	if cg.hullGetHeader.Invoke(int(slot)).Int() == 0 {
		return HullSnapshot{}, false
	}
	e.readScratch(96)
	snap, vc, ec, fc := wasmDecodeHullHeaderAt(0)
	ok := wasmReadHullArrays(e, &snap, vc, ec, fc, func(pPtr, vePtr, ePtr, fePtr, plPtr uint32) bool {
		return cg.hullReadArrays.Invoke(int(slot), int(pPtr), int(vePtr), int(ePtr), int(fePtr), int(plPtr)).Int() != 0
	})
	if !ok {
		return HullSnapshot{}, false
	}
	if !wasmReadHullEdgeCosines(e, cg, &snap, wasmGeomSourceAsset, uint64(uint32(slot)), 0) {
		return HullSnapshot{}, false
	}
	return snap, true
}

func backendShapeHullSnapshot(packedShape uint64) (HullSnapshot, int32) {
	e, cg := b3wasmCG()
	hi, lo := splitU64(packedShape)
	st := int32(cg.shapeGetHullHeader.Invoke(hi, lo).Int())
	if st != wasmStatusOK {
		return HullSnapshot{}, st
	}
	e.readScratch(96)
	snap, vc, ec, fc := wasmDecodeHullHeaderAt(0)
	var readSt int32
	ok := wasmReadHullArrays(e, &snap, vc, ec, fc, func(pPtr, vePtr, ePtr, fePtr, plPtr uint32) bool {
		readSt = int32(cg.shapeReadHullArrays.Invoke(hi, lo, int(pPtr), int(vePtr), int(ePtr), int(fePtr), int(plPtr)).Int())
		return readSt == wasmStatusOK
	})
	if !ok {
		if readSt != wasmStatusOK {
			return HullSnapshot{}, readSt
		}
		return HullSnapshot{}, wasmStatusInvalidGeometry
	}
	if !wasmReadHullEdgeCosines(e, cg, &snap, wasmGeomSourceShape, packedShape, 0) {
		return HullSnapshot{}, wasmStatusInvalidID
	}
	return snap, wasmStatusOK
}

func backendHullCloneAt(dstSlot, srcSlot int32) bool {
	_, cg := b3wasmCG()
	return cg.hullCloneAt.Invoke(int(dstSlot), int(srcSlot)).Int() != 0
}

func backendHullCloneTransformedAt(dstSlot, srcSlot int32, xf LocalTransform, scale Vec3) bool {
	_, cg := b3wasmCG()
	return cg.hullCloneTransformedAt.Invoke(
		int(dstSlot), int(srcSlot),
		float64(xf.P.X), float64(xf.P.Y), float64(xf.P.Z),
		float64(xf.Q.X), float64(xf.Q.Y), float64(xf.Q.Z), float64(xf.Q.W),
		float64(scale.X), float64(scale.Y), float64(scale.Z),
	).Int() != 0
}

func backendHullMakeBoxAt(slot int32, halfExtents, center Vec3, rot Quat) bool {
	_, cg := b3wasmCG()
	return cg.hullMakeBoxAt.Invoke(
		int(slot),
		float64(halfExtents.X), float64(halfExtents.Y), float64(halfExtents.Z),
		float64(center.X), float64(center.Y), float64(center.Z),
		float64(rot.X), float64(rot.Y), float64(rot.Z), float64(rot.W),
	).Int() != 0
}

func backendHullMakeScaledBoxAt(slot int32, halfExtents, center Vec3, rot Quat, postScale Vec3) bool {
	_, cg := b3wasmCG()
	return cg.hullMakeScaledBoxAt.Invoke(
		int(slot),
		float64(halfExtents.X), float64(halfExtents.Y), float64(halfExtents.Z),
		float64(center.X), float64(center.Y), float64(center.Z),
		float64(rot.X), float64(rot.Y), float64(rot.Z), float64(rot.W),
		float64(postScale.X), float64(postScale.Y), float64(postScale.Z),
	).Int() != 0
}

func backendHullBuildCylinderAt(slot int32, height, radius, yOffset float32, sides int32) bool {
	_, cg := b3wasmCG()
	return cg.hullBuildCylinderAt.Invoke(int(slot), float64(height), float64(radius), float64(yOffset), int(sides)).Int() != 0
}

func backendHullBuildConeAt(slot int32, height, radius1, radius2 float32, slices int32) bool {
	_, cg := b3wasmCG()
	return cg.hullBuildConeAt.Invoke(int(slot), float64(height), float64(radius1), float64(radius2), int(slices)).Int() != 0
}

func backendHullBuildRockAt(slot int32, radius float32) bool {
	_, cg := b3wasmCG()
	return cg.hullBuildRockAt.Invoke(int(slot), float64(radius)).Int() != 0
}

func backendHullBuildComplexAt(slot int32, radius float32) bool {
	_, cg := b3wasmCG()
	return cg.hullBuildComplexAt.Invoke(int(slot), float64(radius)).Int() != 0
}

// backendHull2D returns the hull of pts. The input and the 2*len(pts) output share one transfer buffer.
func backendHull2D(pts []Point2D, flags int32) ([]Point2D, bool) {
	e, cg := b3wasmCG()
	n := len(pts)
	inBytes := n * 16
	ptr := uint32(e.alloc.Invoke(3 * inBytes).Int())
	if ptr == 0 {
		return nil, false
	}
	defer e.free.Invoke(int(ptr))
	js.CopyBytesToJS(e.memView(ptr, inBytes), unsafe.Slice((*byte)(unsafe.Pointer(&pts[0])), inBytes))
	hullPtr := ptr + uint32(inBytes)
	got := cg.hull2D.Invoke(int(ptr), n, int(hullPtr), 2*n, int(flags)).Int()
	if got < 0 || got > 2*n {
		return nil, false
	}
	out := make([]Point2D, got)
	if got > 0 {
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), got*16), e.memView(hullPtr, got*16))
	}
	return out, true
}

func backendSimplifyHull2D(hull []Point2D, target int32) ([]Point2D, bool) {
	e, cg := b3wasmCG()
	n := len(hull)
	nBytes := n * 16
	ptr := e.mallocBytes(unsafe.Slice((*byte)(unsafe.Pointer(&hull[0])), nBytes))
	if ptr == 0 {
		return nil, false
	}
	defer e.free.Invoke(int(ptr))
	got := cg.simplifyHull2D.Invoke(int(ptr), n, int(target)).Int()
	if got < 0 || got > n {
		return nil, false
	}
	out := make([]Point2D, got)
	if got > 0 {
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), got*16), e.memView(ptr, got*16))
	}
	return out, true
}

// Mesh WASM backend

func wasmDecodeMeshHeaderAt(off int, scale Vec3) (MeshSnapshot, int, int, int) {
	snap := MeshSnapshot{
		Bounds:          wasmReadAABBAt(off + 0),
		SurfaceArea:     getF32(off + 24),
		TreeHeight:      int(getI32(off + 28)),
		DegenerateCount: int(getI32(off + 32)),
		MaterialCount:   int(getI32(off + 48)),
		Scale:           scale,
	}
	nc := int(getI32(off + 36))
	vc := int(getI32(off + 40))
	tc := int(getI32(off + 44))
	return snap, nc, vc, tc
}

func wasmReadMeshArrays(e *wasmExports, snap *MeshSnapshot, nc, vc, tc int, invoke func(nPtr, vPtr, tPtr, mPtr, fPtr uint32) bool) bool {
	nBytes := nc * 32
	vBytes := vc * 12
	tBytes := tc * 12
	mBytes := tc
	fBytes := tc
	total := nBytes + vBytes + tBytes + mBytes + fBytes
	var base uint32
	if total > 0 {
		base = uint32(e.alloc.Invoke(total).Int())
		if base == 0 {
			return false
		}
		defer e.free.Invoke(int(base))
	}
	var nPtr, vPtr, tPtr, mPtr, fPtr uint32
	cur := base
	if nBytes > 0 {
		nPtr = cur
		cur += uint32(nBytes)
	}
	if vBytes > 0 {
		vPtr = cur
		cur += uint32(vBytes)
	}
	if tBytes > 0 {
		tPtr = cur
		cur += uint32(tBytes)
	}
	if mBytes > 0 {
		mPtr = cur
		cur += uint32(mBytes)
	}
	if fBytes > 0 {
		fPtr = cur
	}
	if !invoke(nPtr, vPtr, tPtr, mPtr, fPtr) {
		return false
	}
	if nc > 0 {
		snap.Nodes = make([]MeshNode, nc)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.Nodes[0])), nBytes), e.memView(nPtr, nBytes))
	}
	if vc > 0 {
		snap.Vertices = make([]Vec3, vc)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.Vertices[0])), vBytes), e.memView(vPtr, vBytes))
	}
	if tc > 0 {
		snap.Triangles = make([]MeshTriangle, tc)
		snap.MaterialIndices = make([]uint8, tc)
		snap.EdgeFlags = make([]uint8, tc)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.Triangles[0])), tBytes), e.memView(tPtr, tBytes))
		js.CopyBytesToGo(snap.MaterialIndices, e.memView(mPtr, mBytes))
		js.CopyBytesToGo(snap.EdgeFlags, e.memView(fPtr, fBytes))
	}
	return true
}

// wasmReadMeshAdjacency fills snap.EdgeAngles and snap.VertexFlags when the mesh selected by
// (kind, id, index) was built with edge identification.
func wasmReadMeshAdjacency(e *wasmExports, cg *wasmCGExports, snap *MeshSnapshot, kind int, id uint64, index int32) bool {
	aBytes := 3 * len(snap.Triangles)
	fBytes := len(snap.Vertices)
	hi, lo := splitU64(id)
	if aBytes+fBytes == 0 {
		return cg.meshSourceAdjacency.Invoke(kind, hi, lo, int(index), 0, 0, 0, 0).Int() >= 0
	}
	ptr := uint32(e.alloc.Invoke(aBytes + fBytes).Int())
	if ptr == 0 {
		return false
	}
	defer e.free.Invoke(int(ptr))
	fPtr := ptr + uint32(aBytes)
	mask := cg.meshSourceAdjacency.Invoke(kind, hi, lo, int(index), int(ptr), aBytes, int(fPtr), fBytes).Int()
	if mask < 0 {
		return false
	}
	if mask&1 != 0 && aBytes > 0 {
		snap.EdgeAngles = make([]int8, aBytes)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.EdgeAngles[0])), aBytes), e.memView(ptr, aBytes))
	}
	if mask&2 != 0 && fBytes > 0 {
		snap.VertexFlags = make([]uint8, fBytes)
		js.CopyBytesToGo(snap.VertexFlags, e.memView(fPtr, fBytes))
	}
	return true
}

func backendMeshSnapshot(slot int32) (MeshSnapshot, bool) {
	e, cg := b3wasmCG()
	if cg.meshGetHeader.Invoke(int(slot)).Int() == 0 {
		return MeshSnapshot{}, false
	}
	e.readScratch(52)
	snap, nc, vc, tc := wasmDecodeMeshHeaderAt(0, Vec3{X: 1, Y: 1, Z: 1})
	ok := wasmReadMeshArrays(e, &snap, nc, vc, tc, func(nPtr, vPtr, tPtr, mPtr, fPtr uint32) bool {
		return cg.meshReadArrays.Invoke(int(slot), int(nPtr), int(vPtr), int(tPtr), int(mPtr), int(fPtr)).Int() != 0
	})
	if !ok {
		return MeshSnapshot{}, false
	}
	if !wasmReadMeshAdjacency(e, cg, &snap, wasmGeomSourceAsset, uint64(uint32(slot)), 0) {
		return MeshSnapshot{}, false
	}
	return snap, true
}

func backendShapeMeshSnapshot(packedShape uint64) (MeshSnapshot, int32) {
	e, cg := b3wasmCG()
	hi, lo := splitU64(packedShape)
	st := int32(cg.shapeGetMeshHeader.Invoke(hi, lo).Int())
	if st != wasmStatusOK {
		return MeshSnapshot{}, st
	}
	e.readScratch(64)
	scale := wasmReadVec3At(52)
	snap, nc, vc, tc := wasmDecodeMeshHeaderAt(0, scale)
	var readSt int32
	ok := wasmReadMeshArrays(e, &snap, nc, vc, tc, func(nPtr, vPtr, tPtr, mPtr, fPtr uint32) bool {
		readSt = int32(cg.shapeReadMeshArrays.Invoke(hi, lo, int(nPtr), int(vPtr), int(tPtr), int(mPtr), int(fPtr)).Int())
		return readSt == wasmStatusOK
	})
	if !ok {
		if readSt != wasmStatusOK {
			return MeshSnapshot{}, readSt
		}
		return MeshSnapshot{}, wasmStatusInvalidGeometry
	}
	if !wasmReadMeshAdjacency(e, cg, &snap, wasmGeomSourceShape, packedShape, 0) {
		return MeshSnapshot{}, wasmStatusInvalidID
	}
	return snap, wasmStatusOK
}

func backendMeshQueryAABB(slot int32, scale Vec3, bounds AABB, callSlot int32) bool {
	e, cg := b3wasmCG()
	wasmPutAABBAt(0, bounds)
	e.writeScratch(24)
	return cg.meshQueryAABB.Invoke(int(slot), float64(scale.X), float64(scale.Y), float64(scale.Z), int(callSlot)).Int() != 0
}

func backendMeshBuildWithDegeneratesAt(slot int32, def MeshDef, outDegenerates []int32) (int32, bool) {
	e, cg := b3wasmCG()
	vBytes := unsafe.Slice((*byte)(unsafe.Pointer(&def.Vertices[0])), len(def.Vertices)*12)
	iBytes := unsafe.Slice((*byte)(unsafe.Pointer(&def.Indices[0])), len(def.Indices)*4)
	vPtr := e.mallocBytes(vBytes)
	if vPtr == 0 {
		return 0, false
	}
	defer e.free.Invoke(int(vPtr))
	iPtr := e.mallocBytes(iBytes)
	if iPtr == 0 {
		return 0, false
	}
	defer e.free.Invoke(int(iPtr))

	var mPtr uint32
	if len(def.MaterialIndices) > 0 {
		mPtr = e.mallocBytes(def.MaterialIndices)
		if mPtr == 0 {
			return 0, false
		}
		defer e.free.Invoke(int(mPtr))
	}
	var degPtr uint32
	if len(outDegenerates) > 0 {
		degPtr = uint32(e.alloc.Invoke(len(outDegenerates) * 4).Int())
		if degPtr == 0 {
			return 0, false
		}
		defer e.free.Invoke(int(degPtr))
	}
	flags := 0
	if def.WeldVertices {
		flags |= 1
	}
	if def.UseMedianSplit {
		flags |= 2
	}
	if def.IdentifyEdges {
		flags |= 4
	}
	if def.ClockWiseWinding {
		flags |= 8
	}
	degCount := int32(cg.meshBuildWithDegeneratesAt.Invoke(
		int(slot),
		int(vPtr), len(def.Vertices),
		int(iPtr), len(def.Indices)/3,
		int(mPtr),
		float64(def.WeldTolerance), flags,
		int(degPtr), len(outDegenerates),
	).Int())
	if degCount < 0 {
		return 0, false
	}
	if degPtr != 0 && degCount > 0 {
		n := int(degCount)
		if n > len(outDegenerates) {
			n = len(outDegenerates)
		}
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&outDegenerates[0])), n*4), e.memView(degPtr, n*4))
	}
	return degCount, true
}

func backendMeshBuildGridAt(slot, xCount, zCount int32, cellWidth float32, materialCount int32, identifyEdges bool) bool {
	_, cg := b3wasmCG()
	return cg.meshBuildGridAt.Invoke(int(slot), int(xCount), int(zCount), float64(cellWidth), int(materialCount), boolInt(identifyEdges)).Int() != 0
}

func backendMeshBuildWaveAt(slot, xCount, zCount int32, cellWidth, amplitude, rowFreq, colFreq float32) bool {
	_, cg := b3wasmCG()
	return cg.meshBuildWaveAt.Invoke(int(slot), int(xCount), int(zCount), float64(cellWidth), float64(amplitude), float64(rowFreq), float64(colFreq)).Int() != 0
}

func backendMeshBuildTorusAt(slot, radialRes, tubularRes int32, radius, thickness float32) bool {
	_, cg := b3wasmCG()
	return cg.meshBuildTorusAt.Invoke(int(slot), int(radialRes), int(tubularRes), float64(radius), float64(thickness)).Int() != 0
}

func backendMeshBuildBoxAt(slot int32, center, extent Vec3, identifyEdges bool) bool {
	_, cg := b3wasmCG()
	return cg.meshBuildBoxAt.Invoke(int(slot), float64(center.X), float64(center.Y), float64(center.Z), float64(extent.X), float64(extent.Y), float64(extent.Z), boolInt(identifyEdges)).Int() != 0
}

func backendMeshBuildHollowBoxAt(slot int32, center, extent Vec3) bool {
	_, cg := b3wasmCG()
	return cg.meshBuildHollowBoxAt.Invoke(int(slot), float64(center.X), float64(center.Y), float64(center.Z), float64(extent.X), float64(extent.Y), float64(extent.Z)).Int() != 0
}

func backendMeshBuildPlatformAt(slot int32, center Vec3, height, topWidth, bottomWidth float32) bool {
	_, cg := b3wasmCG()
	return cg.meshBuildPlatformAt.Invoke(int(slot), float64(center.X), float64(center.Y), float64(center.Z), float64(height), float64(topWidth), float64(bottomWidth)).Int() != 0
}

// HeightField WASM backend

func wasmDecodeHFHeaderAt(off int) HeightFieldSnapshot {
	return HeightFieldSnapshot{
		AABB:        wasmReadAABBAt(off + 0),
		MinHeight:   getF32(off + 24),
		MaxHeight:   getF32(off + 28),
		HeightScale: getF32(off + 32),
		Scale:       wasmReadVec3At(off + 36),
		ColumnCount: int(getI32(off + 48)),
		RowCount:    int(getI32(off + 52)),
		Clockwise:   getI32(off+56) != 0,
	}
}

func wasmReadHFArrays(e *wasmExports, snap *HeightFieldSnapshot, invoke func(hPtr, mPtr, fPtr uint32) bool) bool {
	pts := snap.ColumnCount * snap.RowCount
	cells := (snap.ColumnCount - 1) * (snap.RowCount - 1)
	hBytes := pts * 2
	mBytes := cells
	fBytes := 2 * cells
	total := hBytes + mBytes + fBytes
	var base uint32
	if total > 0 {
		base = uint32(e.alloc.Invoke(total).Int())
		if base == 0 {
			return false
		}
		defer e.free.Invoke(int(base))
	}
	var hPtr, mPtr, fPtr uint32
	cur := base
	if hBytes > 0 {
		hPtr = cur
		cur += uint32(hBytes)
	}
	if mBytes > 0 {
		mPtr = cur
		cur += uint32(mBytes)
	}
	if fBytes > 0 {
		fPtr = cur
	}
	if !invoke(hPtr, mPtr, fPtr) {
		return false
	}
	if pts > 0 {
		snap.CompressedHeights = make([]uint16, pts)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&snap.CompressedHeights[0])), hBytes), e.memView(hPtr, hBytes))
	}
	if cells > 0 {
		snap.MaterialIndices = make([]uint8, cells)
		snap.EdgeFlags = make([]uint8, 2*cells)
		js.CopyBytesToGo(snap.MaterialIndices, e.memView(mPtr, mBytes))
		js.CopyBytesToGo(snap.EdgeFlags, e.memView(fPtr, fBytes))
	}
	return true
}

func backendHeightFieldSnapshot(slot int32) (HeightFieldSnapshot, bool) {
	e, cg := b3wasmCG()
	if cg.hfGetHeader.Invoke(int(slot)).Int() == 0 {
		return HeightFieldSnapshot{}, false
	}
	e.readScratch(60)
	snap := wasmDecodeHFHeaderAt(0)
	ok := wasmReadHFArrays(e, &snap, func(hPtr, mPtr, fPtr uint32) bool {
		return cg.hfReadArrays.Invoke(int(slot), int(hPtr), int(mPtr), int(fPtr)).Int() != 0
	})
	if !ok {
		return HeightFieldSnapshot{}, false
	}
	return snap, true
}

func backendShapeHeightFieldSnapshot(packedShape uint64) (HeightFieldSnapshot, int32) {
	e, cg := b3wasmCG()
	hi, lo := splitU64(packedShape)
	st := int32(cg.shapeGetHFHeader.Invoke(hi, lo).Int())
	if st != wasmStatusOK {
		return HeightFieldSnapshot{}, st
	}
	e.readScratch(60)
	snap := wasmDecodeHFHeaderAt(0)
	var readSt int32
	ok := wasmReadHFArrays(e, &snap, func(hPtr, mPtr, fPtr uint32) bool {
		readSt = int32(cg.shapeReadHFArrays.Invoke(hi, lo, int(hPtr), int(mPtr), int(fPtr)).Int())
		return readSt == wasmStatusOK
	})
	if !ok {
		if readSt != wasmStatusOK {
			return HeightFieldSnapshot{}, readSt
		}
		return HeightFieldSnapshot{}, wasmStatusInvalidGeometry
	}
	return snap, wasmStatusOK
}

func backendHeightFieldQueryAABB(slot int32, bounds AABB, callSlot int32) bool {
	e, cg := b3wasmCG()
	wasmPutAABBAt(0, bounds)
	e.writeScratch(24)
	return cg.hfQueryAABB.Invoke(int(slot), int(callSlot)).Int() != 0
}

func backendHeightFieldBuildGridAt(slot, rowCount, colCount int32, scale Vec3, makeHoles bool) bool {
	_, cg := b3wasmCG()
	return cg.hfBuildGridAt.Invoke(int(slot), int(rowCount), int(colCount), float64(scale.X), float64(scale.Y), float64(scale.Z), boolInt(makeHoles)).Int() != 0
}

func backendHeightFieldBuildWaveAt(slot, rowCount, colCount int32, scale Vec3, rowFreq, colFreq float32, makeHoles bool) bool {
	_, cg := b3wasmCG()
	return cg.hfBuildWaveAt.Invoke(int(slot), int(rowCount), int(colCount), float64(scale.X), float64(scale.Y), float64(scale.Z), float64(rowFreq), float64(colFreq), boolInt(makeHoles)).Int() != 0
}

// Compound WASM backend

func wasmPutLocalTransformBytes(dst []byte, xf LocalTransform) {
	binary.LittleEndian.PutUint32(dst[0:4], math.Float32bits(xf.P.X))
	binary.LittleEndian.PutUint32(dst[4:8], math.Float32bits(xf.P.Y))
	binary.LittleEndian.PutUint32(dst[8:12], math.Float32bits(xf.P.Z))
	binary.LittleEndian.PutUint32(dst[12:16], math.Float32bits(xf.Q.X))
	binary.LittleEndian.PutUint32(dst[16:20], math.Float32bits(xf.Q.Y))
	binary.LittleEndian.PutUint32(dst[20:24], math.Float32bits(xf.Q.Z))
	binary.LittleEndian.PutUint32(dst[24:28], math.Float32bits(xf.Q.W))
}

func backendCompoundBuildAt(
	slot int32,
	caps []CompoundCapsuleDef,
	hulls []rawCompoundHullItem,
	meshes []rawCompoundMeshItem,
	spheres []CompoundSphereDef,
) int32 {
	e, cg := b3wasmCG()

	var cPtr, hPtr, mPtr, mmPtr, sPtr uint32
	meshMaterialCount := 0
	if len(caps) > 0 {
		raw := make([]byte, len(caps)*72)
		for i, c := range caps {
			off := i * 72
			binary.LittleEndian.PutUint32(raw[off+0:off+4], math.Float32bits(c.Capsule.Center1.X))
			binary.LittleEndian.PutUint32(raw[off+4:off+8], math.Float32bits(c.Capsule.Center1.Y))
			binary.LittleEndian.PutUint32(raw[off+8:off+12], math.Float32bits(c.Capsule.Center1.Z))
			binary.LittleEndian.PutUint32(raw[off+12:off+16], math.Float32bits(c.Capsule.Center2.X))
			binary.LittleEndian.PutUint32(raw[off+16:off+20], math.Float32bits(c.Capsule.Center2.Y))
			binary.LittleEndian.PutUint32(raw[off+20:off+24], math.Float32bits(c.Capsule.Center2.Z))
			binary.LittleEndian.PutUint32(raw[off+24:off+28], math.Float32bits(c.Capsule.Radius))
			wasmPutSurfaceMaterialBytes(raw[off+32:off+72], c.Material)
		}
		cPtr = e.mallocBytes(raw)
		if cPtr == 0 {
			return wasmStatusInvalidGeometry
		}
		defer e.free.Invoke(int(cPtr))
	}
	if len(hulls) > 0 {
		raw := make([]byte, len(hulls)*72)
		for i, h := range hulls {
			off := i * 72
			binary.LittleEndian.PutUint32(raw[off+0:off+4], uint32(h.hullSlot))
			wasmPutLocalTransformBytes(raw[off+4:off+32], h.xf)
			wasmPutSurfaceMaterialBytes(raw[off+32:off+72], h.mat)
		}
		hPtr = e.mallocBytes(raw)
		if hPtr == 0 {
			return wasmStatusInvalidGeometry
		}
		defer e.free.Invoke(int(hPtr))
	}
	if len(meshes) > 0 {
		// box3d_compound_mesh_def is 52 bytes; each child's materials are a run of the shared
		// 40-byte box3d_surface_material array that follows in its own allocation.
		for _, m := range meshes {
			meshMaterialCount += len(m.mats)
		}
		raw := make([]byte, len(meshes)*52)
		rawMats := make([]byte, meshMaterialCount*40)
		matStart := 0
		for i, m := range meshes {
			off := i * 52
			binary.LittleEndian.PutUint32(raw[off+0:off+4], uint32(m.meshSlot))
			binary.LittleEndian.PutUint32(raw[off+4:off+8], uint32(len(m.mats)))
			wasmPutLocalTransformBytes(raw[off+8:off+36], m.xf)
			binary.LittleEndian.PutUint32(raw[off+36:off+40], math.Float32bits(m.scale.X))
			binary.LittleEndian.PutUint32(raw[off+40:off+44], math.Float32bits(m.scale.Y))
			binary.LittleEndian.PutUint32(raw[off+44:off+48], math.Float32bits(m.scale.Z))
			binary.LittleEndian.PutUint32(raw[off+48:off+52], uint32(matStart))
			for j, mat := range m.mats {
				mOff := (matStart + j) * 40
				wasmPutSurfaceMaterialBytes(rawMats[mOff:mOff+40], mat)
			}
			matStart += len(m.mats)
		}
		mPtr = e.mallocBytes(raw)
		if mPtr == 0 {
			return wasmStatusInvalidGeometry
		}
		defer e.free.Invoke(int(mPtr))
		if meshMaterialCount > 0 {
			mmPtr = e.mallocBytes(rawMats)
			if mmPtr == 0 {
				return wasmStatusInvalidGeometry
			}
			defer e.free.Invoke(int(mmPtr))
		}
	}
	if len(spheres) > 0 {
		raw := make([]byte, len(spheres)*56)
		for i, s := range spheres {
			off := i * 56
			binary.LittleEndian.PutUint32(raw[off+0:off+4], math.Float32bits(s.Sphere.Center.X))
			binary.LittleEndian.PutUint32(raw[off+4:off+8], math.Float32bits(s.Sphere.Center.Y))
			binary.LittleEndian.PutUint32(raw[off+8:off+12], math.Float32bits(s.Sphere.Center.Z))
			binary.LittleEndian.PutUint32(raw[off+12:off+16], math.Float32bits(s.Sphere.Radius))
			wasmPutSurfaceMaterialBytes(raw[off+16:off+56], s.Material)
		}
		sPtr = e.mallocBytes(raw)
		if sPtr == 0 {
			return wasmStatusInvalidGeometry
		}
		defer e.free.Invoke(int(sPtr))
	}

	return int32(cg.compoundBuildAt.Invoke(
		int(slot),
		int(cPtr), len(caps),
		int(hPtr), len(hulls),
		int(mPtr), len(meshes),
		int(mmPtr), meshMaterialCount,
		int(sPtr), len(spheres),
	).Int())
}

func backendCompoundGetStats(slot int32) (compoundStats, bool) {
	e, cg := b3wasmCG()
	if cg.compoundGetStats.Invoke(int(slot)).Int() == 0 {
		return compoundStats{}, false
	}
	e.readScratch(32)
	return compoundStats{
		capsuleCount:    getI32(0),
		hullCount:       getI32(4),
		meshCount:       getI32(8),
		sphereCount:     getI32(12),
		sharedHullCount: getI32(16),
		sharedMeshCount: getI32(20),
		materialCount:   getI32(24),
		byteCount:       getI32(28),
	}, true
}

func backendCompoundGetBounds(slot int32) (AABB, int32, bool) {
	e, cg := b3wasmCG()
	if cg.compoundGetBounds.Invoke(int(slot)).Int() == 0 {
		return AABB{}, 0, false
	}
	e.readScratch(28)
	return wasmReadAABBAt(0), getI32(24), true
}

func backendCompoundBytes(slot int32) ([]byte, bool) {
	e, cg := b3wasmCG()
	n := cg.compoundReadBytes.Invoke(int(slot), 0, 0).Int()
	if n <= 0 {
		return nil, false
	}
	ptr := uint32(e.alloc.Invoke(n).Int())
	if ptr == 0 {
		return nil, false
	}
	defer e.free.Invoke(int(ptr))
	if cg.compoundReadBytes.Invoke(int(slot), int(ptr), n).Int() != n {
		return nil, false
	}
	out := make([]byte, n)
	js.CopyBytesToGo(out, e.memView(ptr, n))
	return out, true
}

func backendCompoundLoadBytesAt(slot int32, data []byte) bool {
	if len(data) == 0 {
		return false
	}
	e, cg := b3wasmCG()
	ptr := e.mallocBytes(data)
	if ptr == 0 {
		return false
	}
	defer e.free.Invoke(int(ptr))
	return cg.compoundLoadBytesAt.Invoke(int(slot), int(ptr), len(data)).Int() != 0
}

func backendCompoundMaterials(slot int32) ([]SurfaceMaterial, bool) {
	e, cg := b3wasmCG()
	n := cg.compoundReadMaterials.Invoke(int(slot), 0, 0).Int()
	if n < 0 {
		return nil, false
	}
	if n == 0 {
		return nil, true
	}
	nBytes := n * 40
	ptr := uint32(e.alloc.Invoke(nBytes).Int())
	if ptr == 0 {
		return nil, false
	}
	defer e.free.Invoke(int(ptr))
	if cg.compoundReadMaterials.Invoke(int(slot), int(ptr), n).Int() != n {
		return nil, false
	}
	raw := make([]byte, nBytes)
	js.CopyBytesToGo(raw, e.memView(ptr, nBytes))
	out := make([]SurfaceMaterial, n)
	for i := 0; i < n; i++ {
		out[i] = wasmGetSurfaceMaterialBytes(raw[i*40 : (i+1)*40])
	}
	return out, true
}

func backendCompoundGetCapsule(slot, index int32) (CompoundCapsule, bool) {
	e, cg := b3wasmCG()
	if cg.compoundGetCapsule.Invoke(int(slot), int(index)).Int() == 0 {
		return CompoundCapsule{}, false
	}
	e.readScratch(32)
	return CompoundCapsule{
		Capsule: Capsule{
			Center1: wasmReadVec3At(0),
			Center2: wasmReadVec3At(12),
			Radius:  getF32(24),
		},
		MaterialIndex: int(getI32(28)),
	}, true
}

func backendCompoundGetSphere(slot, index int32) (CompoundSphere, bool) {
	e, cg := b3wasmCG()
	if cg.compoundGetSphere.Invoke(int(slot), int(index)).Int() == 0 {
		return CompoundSphere{}, false
	}
	e.readScratch(20)
	return CompoundSphere{
		Sphere: Sphere{
			Center: wasmReadVec3At(0),
			Radius: getF32(12),
		},
		MaterialIndex: int(getI32(16)),
	}, true
}

func backendCompoundGetHull(slot, index int32) (CompoundHull, bool) {
	e, cg := b3wasmCG()
	if cg.compoundGetHullInfo.Invoke(int(slot), int(index)).Int() == 0 {
		return CompoundHull{}, false
	}
	e.readScratch(128)
	xf := wasmReadLocalTransformAt(0)
	mi := int(getI32(28))
	snap, vc, ec, fc := wasmDecodeHullHeaderAt(32)
	ok := wasmReadHullArrays(e, &snap, vc, ec, fc, func(pPtr, vePtr, ePtr, fePtr, plPtr uint32) bool {
		return cg.compoundReadHullArrays.Invoke(int(slot), int(index), int(pPtr), int(vePtr), int(ePtr), int(fePtr), int(plPtr)).Int() != 0
	})
	if !ok {
		return CompoundHull{}, false
	}
	if !wasmReadHullEdgeCosines(e, cg, &snap, wasmGeomSourceCompound, uint64(uint32(slot)), index) {
		return CompoundHull{}, false
	}
	return CompoundHull{
		Hull:          snap,
		Transform:     xf,
		MaterialIndex: mi,
	}, true
}

func backendCompoundGetMesh(slot, index int32) (CompoundMesh, bool) {
	e, cg := b3wasmCG()
	if cg.compoundGetMeshInfo.Invoke(int(slot), int(index)).Int() == 0 {
		return CompoundMesh{}, false
	}
	// Scratch layout: transform [0,28), scale [28,40), materialCount [40,44), mesh header [44,96).
	e.readScratch(96)
	xf := wasmReadLocalTransformAt(0)
	scale := wasmReadVec3At(28)
	matCount := int(getI32(40))
	if matCount < 0 {
		return CompoundMesh{}, false
	}
	snap, nc, vc, tc := wasmDecodeMeshHeaderAt(44, scale)
	ok := wasmReadMeshArrays(e, &snap, nc, vc, tc, func(nPtr, vPtr, tPtr, mPtr, fPtr uint32) bool {
		return cg.compoundReadMeshArrays.Invoke(int(slot), int(index), int(nPtr), int(vPtr), int(tPtr), int(mPtr), int(fPtr)).Int() != 0
	})
	if !ok {
		return CompoundMesh{}, false
	}
	if !wasmReadMeshAdjacency(e, cg, &snap, wasmGeomSourceCompound, uint64(uint32(slot)), index) {
		return CompoundMesh{}, false
	}
	var mi []int
	if matCount > 0 {
		ptr := uint32(e.alloc.Invoke(matCount * 4).Int())
		if ptr == 0 {
			return CompoundMesh{}, false
		}
		defer e.free.Invoke(int(ptr))
		if cg.compoundReadMeshMaterialIndices.Invoke(int(slot), int(index), int(ptr), matCount).Int() != matCount {
			return CompoundMesh{}, false
		}
		raw := make([]byte, matCount*4)
		js.CopyBytesToGo(raw, e.memView(ptr, matCount*4))
		mi = make([]int, matCount)
		for i := range mi {
			mi[i] = int(int32(binary.LittleEndian.Uint32(raw[i*4 : i*4+4])))
		}
	}
	return CompoundMesh{
		Mesh:            snap,
		Transform:       xf,
		Scale:           scale,
		MaterialIndices: mi,
	}, true
}

func backendCompoundQueryAABB(slot int32, bounds AABB, callSlot int32) bool {
	e, cg := b3wasmCG()
	wasmPutAABBAt(0, bounds)
	e.writeScratch(24)
	return cg.compoundQueryAABB.Invoke(int(slot), int(callSlot)).Int() != 0
}

func backendCreateCompoundShape(packedBody uint64, def ShapeDef, compoundSlot int32) (uint64, int32) {
	e, cg := b3wasmCG()
	dNoMat := def
	dNoMat.Materials = nil
	e.writeShapeDef(dNoMat)
	hi, lo := splitU64(packedBody)
	st := int32(cg.createCompoundShape.Invoke(hi, lo, int(compoundSlot)).Int())
	if st == wasmStatusOK {
		e.readScratch(8)
		return getU64(0), wasmStatusOK
	}
	return 0, st
}

func backendShapeCheckCompoundSlot(packedShape uint64, compoundSlot int32) int32 {
	_, cg := b3wasmCG()
	hi, lo := splitU64(packedShape)
	return int32(cg.shapeCheckCompoundSlot.Invoke(hi, lo, int(compoundSlot)).Int())
}

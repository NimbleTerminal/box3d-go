//go:build cgo && !js

package box3dc

/*
#include "bridge.h"
*/
import "C"
import "unsafe"

type Plane struct {
	Normal Vec3
	Offset float32
}

type HullHalfEdge struct {
	Next, Twin, Origin, Face uint8
}

type HullHeader struct {
	AABB           AABB
	SurfaceArea    float32
	Volume         float32
	InnerRadius    float32
	Center         Vec3
	CentralInertia Matrix3
	VertexCount    int32
	EdgeCount      int32
	FaceCount      int32
}

type MeshTriangle struct {
	Index1, Index2, Index3 int32
}

type MeshNode struct {
	LowerBound     Vec3
	RawData        uint32
	UpperBound     Vec3
	TriangleOffset uint32
}

type MeshHeader struct {
	Bounds          AABB
	SurfaceArea     float32
	TreeHeight      int32
	DegenerateCount int32
	NodeCount       int32
	VertexCount     int32
	TriangleCount   int32
	MaterialCount   int32
}

type HFHeader struct {
	AABB        AABB
	MinHeight   float32
	MaxHeight   float32
	HeightScale float32
	Scale       Vec3
	ColumnCount int32
	RowCount    int32
	Clockwise   int32
}

type LocalTransform struct {
	PX, PY, PZ     float32
	QX, QY, QZ, QW float32
}

type CompoundCapsuleDef struct {
	C1X, C1Y, C1Z float32
	C2X, C2Y, C2Z float32
	Radius        float32
	Pad           float32
	Material      SurfaceMaterial
}

type CompoundSphereDef struct {
	CX, CY, CZ float32
	Radius     float32
	Material   SurfaceMaterial
}

type CompoundHullDef struct {
	HullSlot  int32
	Transform LocalTransform
	Material  SurfaceMaterial
}

// CompoundMeshDef's MaterialCount materials start at MaterialStart in the meshMaterials
// slice passed to CompoundBuildAt.
type CompoundMeshDef struct {
	MeshSlot      int32
	MaterialCount int32
	Transform     LocalTransform
	SX, SY, SZ    float32
	MaterialStart int32
}

// Point2D matches C.box3d_point2d byte-for-byte (16 bytes).
type Point2D struct {
	X, Y          float32
	Separation    float32
	OriginalIndex int32
}

// Geometry sources accepted by HullSourceReadEdgeCosines and MeshSourceReadAdjacency.
const (
	GeomSourceAsset    = int32(C.BOX3D_GEOM_SOURCE_ASSET)
	GeomSourceShape    = int32(C.BOX3D_GEOM_SOURCE_SHAPE)
	GeomSourceCompound = int32(C.BOX3D_GEOM_SOURCE_COMPOUND)
)

type CompoundStats struct {
	CapsuleCount    int32
	HullCount       int32
	MeshCount       int32
	SphereCount     int32
	SharedHullCount int32
	SharedMeshCount int32
	MaterialCount   int32
	ByteCount       int32
}

var (
	_ [unsafe.Sizeof(Plane{}) - unsafe.Sizeof(C.box3d_plane{})]byte
	_ [unsafe.Sizeof(C.box3d_plane{}) - unsafe.Sizeof(Plane{})]byte
	_ [unsafe.Sizeof(HullHalfEdge{}) - unsafe.Sizeof(C.box3d_hull_half_edge{})]byte
	_ [unsafe.Sizeof(C.box3d_hull_half_edge{}) - unsafe.Sizeof(HullHalfEdge{})]byte
	_ [unsafe.Sizeof(HullHeader{}) - unsafe.Sizeof(C.box3d_hull_header{})]byte
	_ [unsafe.Sizeof(C.box3d_hull_header{}) - unsafe.Sizeof(HullHeader{})]byte
	_ [unsafe.Sizeof(MeshTriangle{}) - unsafe.Sizeof(C.box3d_mesh_triangle{})]byte
	_ [unsafe.Sizeof(C.box3d_mesh_triangle{}) - unsafe.Sizeof(MeshTriangle{})]byte
	_ [unsafe.Sizeof(MeshNode{}) - unsafe.Sizeof(C.box3d_mesh_node{})]byte
	_ [unsafe.Sizeof(C.box3d_mesh_node{}) - unsafe.Sizeof(MeshNode{})]byte
	_ [unsafe.Sizeof(MeshHeader{}) - unsafe.Sizeof(C.box3d_mesh_header{})]byte
	_ [unsafe.Sizeof(C.box3d_mesh_header{}) - unsafe.Sizeof(MeshHeader{})]byte
	_ [unsafe.Sizeof(HFHeader{}) - unsafe.Sizeof(C.box3d_hf_header{})]byte
	_ [unsafe.Sizeof(C.box3d_hf_header{}) - unsafe.Sizeof(HFHeader{})]byte
	_ [unsafe.Sizeof(LocalTransform{}) - unsafe.Sizeof(C.box3d_local_transform{})]byte
	_ [unsafe.Sizeof(C.box3d_local_transform{}) - unsafe.Sizeof(LocalTransform{})]byte
	_ [unsafe.Sizeof(CompoundCapsuleDef{}) - unsafe.Sizeof(C.box3d_compound_capsule_def{})]byte
	_ [unsafe.Sizeof(C.box3d_compound_capsule_def{}) - unsafe.Sizeof(CompoundCapsuleDef{})]byte
	_ [unsafe.Sizeof(CompoundSphereDef{}) - unsafe.Sizeof(C.box3d_compound_sphere_def{})]byte
	_ [unsafe.Sizeof(C.box3d_compound_sphere_def{}) - unsafe.Sizeof(CompoundSphereDef{})]byte
	_ [unsafe.Sizeof(CompoundHullDef{}) - unsafe.Sizeof(C.box3d_compound_hull_def{})]byte
	_ [unsafe.Sizeof(C.box3d_compound_hull_def{}) - unsafe.Sizeof(CompoundHullDef{})]byte
	_ [unsafe.Sizeof(CompoundMeshDef{}) - unsafe.Sizeof(C.box3d_compound_mesh_def{})]byte
	_ [unsafe.Sizeof(C.box3d_compound_mesh_def{}) - unsafe.Sizeof(CompoundMeshDef{})]byte
	_ [unsafe.Sizeof(CompoundStats{}) - unsafe.Sizeof(C.box3d_compound_stats{})]byte
	_ [unsafe.Sizeof(C.box3d_compound_stats{}) - unsafe.Sizeof(CompoundStats{})]byte
	_ [unsafe.Sizeof(Point2D{}) - unsafe.Sizeof(C.box3d_point2d{})]byte
	_ [unsafe.Sizeof(C.box3d_point2d{}) - unsafe.Sizeof(Point2D{})]byte
)

func CompoundFreeAt(slot int32) {
	C.box3d_compound_free_at(C.int32_t(slot))
}

func HullGetHeader(slot int32) (HullHeader, bool) {
	var out HullHeader
	ok := C.box3d_hull_get_header(C.int32_t(slot), (*C.box3d_hull_header)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func HullReadArrays(slot int32, pts []Vec3, vEdges []uint8, edges []HullHalfEdge, fEdges []uint8, planes []Plane) bool {
	var pPtr *C.box3d_vec3
	var vePtr, fePtr *C.uint8_t
	var ePtr *C.box3d_hull_half_edge
	var plPtr *C.box3d_plane
	if len(pts) > 0 {
		pPtr = (*C.box3d_vec3)(unsafe.Pointer(&pts[0]))
	}
	if len(vEdges) > 0 {
		vePtr = (*C.uint8_t)(unsafe.Pointer(&vEdges[0]))
	}
	if len(edges) > 0 {
		ePtr = (*C.box3d_hull_half_edge)(unsafe.Pointer(&edges[0]))
	}
	if len(fEdges) > 0 {
		fePtr = (*C.uint8_t)(unsafe.Pointer(&fEdges[0]))
	}
	if len(planes) > 0 {
		plPtr = (*C.box3d_plane)(unsafe.Pointer(&planes[0]))
	}
	return bool(C.box3d_hull_read_arrays(C.int32_t(slot), pPtr, vePtr, ePtr, fePtr, plPtr))
}

func ShapeGetHullHeader(packedShape uint64) (HullHeader, int32) {
	var out HullHeader
	st := C.box3d_shape_get_hull_header(C.uint64_t(packedShape), (*C.box3d_hull_header)(unsafe.Pointer(&out)))
	return out, int32(st)
}

func ShapeReadHullArrays(packedShape uint64, pts []Vec3, vEdges []uint8, edges []HullHalfEdge, fEdges []uint8, planes []Plane) int32 {
	var pPtr *C.box3d_vec3
	var vePtr, fePtr *C.uint8_t
	var ePtr *C.box3d_hull_half_edge
	var plPtr *C.box3d_plane
	if len(pts) > 0 {
		pPtr = (*C.box3d_vec3)(unsafe.Pointer(&pts[0]))
	}
	if len(vEdges) > 0 {
		vePtr = (*C.uint8_t)(unsafe.Pointer(&vEdges[0]))
	}
	if len(edges) > 0 {
		ePtr = (*C.box3d_hull_half_edge)(unsafe.Pointer(&edges[0]))
	}
	if len(fEdges) > 0 {
		fePtr = (*C.uint8_t)(unsafe.Pointer(&fEdges[0]))
	}
	if len(planes) > 0 {
		plPtr = (*C.box3d_plane)(unsafe.Pointer(&planes[0]))
	}
	return int32(C.box3d_shape_read_hull_arrays(C.uint64_t(packedShape), pPtr, vePtr, ePtr, fePtr, plPtr))
}

func HullCloneAt(dstSlot, srcSlot int32) bool {
	return bool(C.box3d_hull_clone_at(C.int32_t(dstSlot), C.int32_t(srcSlot)))
}

func HullCloneTransformedAt(dstSlot, srcSlot int32, px, py, pz, qx, qy, qz, qw, sx, sy, sz float32) bool {
	return bool(C.box3d_hull_clone_transformed_at(
		C.int32_t(dstSlot), C.int32_t(srcSlot),
		C.float(px), C.float(py), C.float(pz),
		C.float(qx), C.float(qy), C.float(qz), C.float(qw),
		C.float(sx), C.float(sy), C.float(sz),
	))
}

func HullMakeBoxAt(slot int32, hx, hy, hz, px, py, pz, qx, qy, qz, qw float32) bool {
	return bool(C.box3d_hull_make_box_at(
		C.int32_t(slot),
		C.float(hx), C.float(hy), C.float(hz),
		C.float(px), C.float(py), C.float(pz),
		C.float(qx), C.float(qy), C.float(qz), C.float(qw),
	))
}

func HullMakeScaledBoxAt(slot int32, hx, hy, hz, px, py, pz, qx, qy, qz, qw, sx, sy, sz float32) bool {
	return bool(C.box3d_hull_make_scaled_box_at(
		C.int32_t(slot),
		C.float(hx), C.float(hy), C.float(hz),
		C.float(px), C.float(py), C.float(pz),
		C.float(qx), C.float(qy), C.float(qz), C.float(qw),
		C.float(sx), C.float(sy), C.float(sz),
	))
}

func HullBuildCylinderAt(slot int32, height, radius, yOffset float32, sides int32) bool {
	return bool(C.box3d_hull_build_cylinder_at(C.int32_t(slot), C.float(height), C.float(radius), C.float(yOffset), C.int32_t(sides)))
}

func HullBuildConeAt(slot int32, height, radius1, radius2 float32, slices int32) bool {
	return bool(C.box3d_hull_build_cone_at(C.int32_t(slot), C.float(height), C.float(radius1), C.float(radius2), C.int32_t(slices)))
}

func HullBuildRockAt(slot int32, radius float32) bool {
	return bool(C.box3d_hull_build_rock_at(C.int32_t(slot), C.float(radius)))
}

func HullBuildComplexAt(slot int32, radius float32) bool {
	return bool(C.box3d_hull_build_complex_at(C.int32_t(slot), C.float(radius)))
}

// HullSourceReadEdgeCosines returns the edge-cosine count of the hull selected by (kind, id, index),
// copying into out when it is large enough, or a negated status code.
func HullSourceReadEdgeCosines(kind int32, id uint64, index int32, out []float32) int32 {
	var ptr *C.float
	if len(out) > 0 {
		ptr = (*C.float)(unsafe.Pointer(&out[0]))
	}
	return int32(C.box3d_hull_source_read_edge_cosines(C.int32_t(kind), C.uint64_t(id), C.int32_t(index), ptr, C.int32_t(len(out))))
}

// Hull2D reorders pts in place and writes the hull into outHull (len(outHull) >= 2*len(pts)).
func Hull2D(pts []Point2D, outHull []Point2D, flags int32) int32 {
	if len(pts) == 0 || len(outHull) == 0 {
		return -1
	}
	return int32(C.box3d_hull2d(
		(*C.box3d_point2d)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)),
		(*C.box3d_point2d)(unsafe.Pointer(&outHull[0])), C.int32_t(len(outHull)),
		C.int32_t(flags),
	))
}

// SimplifyHull2D simplifies hull in place and returns the new point count.
func SimplifyHull2D(hull []Point2D, target int32) int32 {
	if len(hull) == 0 {
		return -1
	}
	return int32(C.box3d_simplify_hull2d((*C.box3d_point2d)(unsafe.Pointer(&hull[0])), C.int32_t(len(hull)), C.int32_t(target)))
}

// Mesh extensions

// MeshSourceReadAdjacency returns a bit mask (1 = edge angles present, 2 = vertex flags present) for the
// mesh selected by (kind, id, index), copying each array when its slice is large enough, or a negated status code.
func MeshSourceReadAdjacency(kind int32, id uint64, index int32, outEdgeAngles []int8, outVertexFlags []uint8) int32 {
	var aPtr *C.int8_t
	var fPtr *C.uint8_t
	if len(outEdgeAngles) > 0 {
		aPtr = (*C.int8_t)(unsafe.Pointer(&outEdgeAngles[0]))
	}
	if len(outVertexFlags) > 0 {
		fPtr = (*C.uint8_t)(unsafe.Pointer(&outVertexFlags[0]))
	}
	return int32(C.box3d_mesh_source_read_adjacency(
		C.int32_t(kind), C.uint64_t(id), C.int32_t(index),
		aPtr, C.int32_t(len(outEdgeAngles)),
		fPtr, C.int32_t(len(outVertexFlags)),
	))
}

func MeshGetHeader(slot int32) (MeshHeader, bool) {
	var out MeshHeader
	ok := C.box3d_mesh_get_header(C.int32_t(slot), (*C.box3d_mesh_header)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func MeshReadArrays(slot int32, nodes []MeshNode, verts []Vec3, tris []MeshTriangle, mats []uint8, flags []uint8) bool {
	var nPtr *C.box3d_mesh_node
	var vPtr *C.box3d_vec3
	var tPtr *C.box3d_mesh_triangle
	var mPtr, fPtr *C.uint8_t
	if len(nodes) > 0 {
		nPtr = (*C.box3d_mesh_node)(unsafe.Pointer(&nodes[0]))
	}
	if len(verts) > 0 {
		vPtr = (*C.box3d_vec3)(unsafe.Pointer(&verts[0]))
	}
	if len(tris) > 0 {
		tPtr = (*C.box3d_mesh_triangle)(unsafe.Pointer(&tris[0]))
	}
	if len(mats) > 0 {
		mPtr = (*C.uint8_t)(unsafe.Pointer(&mats[0]))
	}
	if len(flags) > 0 {
		fPtr = (*C.uint8_t)(unsafe.Pointer(&flags[0]))
	}
	return bool(C.box3d_mesh_read_arrays(C.int32_t(slot), nPtr, vPtr, tPtr, mPtr, fPtr))
}

func ShapeGetMeshHeader(packedShape uint64) (MeshHeader, Vec3, int32) {
	var out MeshHeader
	var sc Vec3
	st := C.box3d_shape_get_mesh_header(
		C.uint64_t(packedShape),
		(*C.box3d_mesh_header)(unsafe.Pointer(&out)),
		(*C.box3d_vec3)(unsafe.Pointer(&sc)),
	)
	return out, sc, int32(st)
}

func ShapeReadMeshArrays(packedShape uint64, nodes []MeshNode, verts []Vec3, tris []MeshTriangle, mats []uint8, flags []uint8) int32 {
	var nPtr *C.box3d_mesh_node
	var vPtr *C.box3d_vec3
	var tPtr *C.box3d_mesh_triangle
	var mPtr, fPtr *C.uint8_t
	if len(nodes) > 0 {
		nPtr = (*C.box3d_mesh_node)(unsafe.Pointer(&nodes[0]))
	}
	if len(verts) > 0 {
		vPtr = (*C.box3d_vec3)(unsafe.Pointer(&verts[0]))
	}
	if len(tris) > 0 {
		tPtr = (*C.box3d_mesh_triangle)(unsafe.Pointer(&tris[0]))
	}
	if len(mats) > 0 {
		mPtr = (*C.uint8_t)(unsafe.Pointer(&mats[0]))
	}
	if len(flags) > 0 {
		fPtr = (*C.uint8_t)(unsafe.Pointer(&flags[0]))
	}
	return int32(C.box3d_shape_read_mesh_arrays(C.uint64_t(packedShape), nPtr, vPtr, tPtr, mPtr, fPtr))
}

func MeshQueryAABB(slot int32, sx, sy, sz float32, bounds AABB, callSlot int32) bool {
	return bool(C.box3d_mesh_query_aabb(
		C.int32_t(slot),
		C.float(sx), C.float(sy), C.float(sz),
		(*C.box3d_aabb)(unsafe.Pointer(&bounds)),
		C.int32_t(callSlot),
	))
}

func MeshBuildWithDegeneratesAt(
	slot int32,
	vertices []Vec3,
	indices []uint32,
	materialIndices []uint8,
	weldTolerance float32,
	weldVertices, useMedianSplit, identifyEdges, clockWiseWinding bool,
	outDegenerates []int32,
) (int32, bool) {
	if len(vertices) < 3 || len(indices) < 3 || len(indices)%3 != 0 {
		return 0, false
	}
	var matPtr *C.uint8_t
	if len(materialIndices) > 0 {
		matPtr = (*C.uint8_t)(unsafe.Pointer(&materialIndices[0]))
	}
	var degPtr *C.int32_t
	if len(outDegenerates) > 0 {
		degPtr = (*C.int32_t)(unsafe.Pointer(&outDegenerates[0]))
	}
	var degCount C.int32_t
	ok := C.box3d_mesh_build_with_degenerates_at(
		C.int32_t(slot),
		(*C.box3d_vec3)(unsafe.Pointer(&vertices[0])),
		C.int32_t(len(vertices)),
		(*C.int32_t)(unsafe.Pointer(&indices[0])),
		C.int32_t(len(indices)/3),
		matPtr,
		C.float(weldTolerance),
		C.bool(weldVertices),
		C.bool(useMedianSplit),
		C.bool(identifyEdges),
		C.bool(clockWiseWinding),
		degPtr,
		C.int32_t(len(outDegenerates)),
		&degCount,
	)
	return int32(degCount), bool(ok)
}

func MeshBuildGridAt(slot, xCount, zCount int32, cellWidth float32, materialCount int32, identifyEdges bool) bool {
	return bool(C.box3d_mesh_build_grid_at(C.int32_t(slot), C.int32_t(xCount), C.int32_t(zCount), C.float(cellWidth), C.int32_t(materialCount), C.bool(identifyEdges)))
}

func MeshBuildWaveAt(slot, xCount, zCount int32, cellWidth, amplitude, rowFreq, colFreq float32) bool {
	return bool(C.box3d_mesh_build_wave_at(C.int32_t(slot), C.int32_t(xCount), C.int32_t(zCount), C.float(cellWidth), C.float(amplitude), C.float(rowFreq), C.float(colFreq)))
}

func MeshBuildTorusAt(slot, radialRes, tubularRes int32, radius, thickness float32) bool {
	return bool(C.box3d_mesh_build_torus_at(C.int32_t(slot), C.int32_t(radialRes), C.int32_t(tubularRes), C.float(radius), C.float(thickness)))
}

func MeshBuildBoxAt(slot int32, cx, cy, cz, ex, ey, ez float32, identifyEdges bool) bool {
	return bool(C.box3d_mesh_build_box_at(C.int32_t(slot), C.float(cx), C.float(cy), C.float(cz), C.float(ex), C.float(ey), C.float(ez), C.bool(identifyEdges)))
}

func MeshBuildHollowBoxAt(slot int32, cx, cy, cz, ex, ey, ez float32) bool {
	return bool(C.box3d_mesh_build_hollow_box_at(C.int32_t(slot), C.float(cx), C.float(cy), C.float(cz), C.float(ex), C.float(ey), C.float(ez)))
}

func MeshBuildPlatformAt(slot int32, cx, cy, cz, height, topWidth, bottomWidth float32) bool {
	return bool(C.box3d_mesh_build_platform_at(C.int32_t(slot), C.float(cx), C.float(cy), C.float(cz), C.float(height), C.float(topWidth), C.float(bottomWidth)))
}

// HeightField extensions

func HeightFieldGetHeader(slot int32) (HFHeader, bool) {
	var out HFHeader
	ok := C.box3d_height_field_get_header(C.int32_t(slot), (*C.box3d_hf_header)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func HeightFieldReadArrays(slot int32, heights []uint16, mats []uint8, flags []uint8) bool {
	var hPtr *C.uint16_t
	var mPtr, fPtr *C.uint8_t
	if len(heights) > 0 {
		hPtr = (*C.uint16_t)(unsafe.Pointer(&heights[0]))
	}
	if len(mats) > 0 {
		mPtr = (*C.uint8_t)(unsafe.Pointer(&mats[0]))
	}
	if len(flags) > 0 {
		fPtr = (*C.uint8_t)(unsafe.Pointer(&flags[0]))
	}
	return bool(C.box3d_height_field_read_arrays(C.int32_t(slot), hPtr, mPtr, fPtr))
}

func ShapeGetHFHeader(packedShape uint64) (HFHeader, int32) {
	var out HFHeader
	st := C.box3d_shape_get_hf_header(C.uint64_t(packedShape), (*C.box3d_hf_header)(unsafe.Pointer(&out)))
	return out, int32(st)
}

func ShapeReadHFArrays(packedShape uint64, heights []uint16, mats []uint8, flags []uint8) int32 {
	var hPtr *C.uint16_t
	var mPtr, fPtr *C.uint8_t
	if len(heights) > 0 {
		hPtr = (*C.uint16_t)(unsafe.Pointer(&heights[0]))
	}
	if len(mats) > 0 {
		mPtr = (*C.uint8_t)(unsafe.Pointer(&mats[0]))
	}
	if len(flags) > 0 {
		fPtr = (*C.uint8_t)(unsafe.Pointer(&flags[0]))
	}
	return int32(C.box3d_shape_read_hf_arrays(C.uint64_t(packedShape), hPtr, mPtr, fPtr))
}

func HeightFieldQueryAABB(slot int32, bounds AABB, callSlot int32) bool {
	return bool(C.box3d_height_field_query_aabb(C.int32_t(slot), (*C.box3d_aabb)(unsafe.Pointer(&bounds)), C.int32_t(callSlot)))
}

func HeightFieldBuildGridAt(slot, rowCount, colCount int32, sx, sy, sz float32, makeHoles bool) bool {
	return bool(C.box3d_height_field_build_grid_at(C.int32_t(slot), C.int32_t(rowCount), C.int32_t(colCount), C.float(sx), C.float(sy), C.float(sz), C.bool(makeHoles)))
}

func HeightFieldBuildWaveAt(slot, rowCount, colCount int32, sx, sy, sz, rowFreq, colFreq float32, makeHoles bool) bool {
	return bool(C.box3d_height_field_build_wave_at(C.int32_t(slot), C.int32_t(rowCount), C.int32_t(colCount), C.float(sx), C.float(sy), C.float(sz), C.float(rowFreq), C.float(colFreq), C.bool(makeHoles)))
}

// Compound asset wrappers

func CompoundBuildAt(
	slot int32,
	capsules []CompoundCapsuleDef,
	hulls []CompoundHullDef,
	meshes []CompoundMeshDef,
	meshMaterials []SurfaceMaterial,
	spheres []CompoundSphereDef,
) int32 {
	var cPtr *C.box3d_compound_capsule_def
	var hPtr *C.box3d_compound_hull_def
	var mPtr *C.box3d_compound_mesh_def
	var mmPtr *C.box3d_surface_material
	var sPtr *C.box3d_compound_sphere_def
	if len(meshMaterials) > 0 {
		mmPtr = (*C.box3d_surface_material)(unsafe.Pointer(&meshMaterials[0]))
	}
	if len(capsules) > 0 {
		cPtr = (*C.box3d_compound_capsule_def)(unsafe.Pointer(&capsules[0]))
	}
	if len(hulls) > 0 {
		hPtr = (*C.box3d_compound_hull_def)(unsafe.Pointer(&hulls[0]))
	}
	if len(meshes) > 0 {
		mPtr = (*C.box3d_compound_mesh_def)(unsafe.Pointer(&meshes[0]))
	}
	if len(spheres) > 0 {
		sPtr = (*C.box3d_compound_sphere_def)(unsafe.Pointer(&spheres[0]))
	}
	return int32(C.box3d_compound_build_at(
		C.int32_t(slot),
		cPtr, C.int32_t(len(capsules)),
		hPtr, C.int32_t(len(hulls)),
		mPtr, C.int32_t(len(meshes)),
		mmPtr, C.int32_t(len(meshMaterials)),
		sPtr, C.int32_t(len(spheres)),
	))
}

func CompoundGetStats(slot int32) (CompoundStats, bool) {
	var out CompoundStats
	ok := C.box3d_compound_get_stats(C.int32_t(slot), (*C.box3d_compound_stats)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func CompoundGetBounds(slot int32) (AABB, int32, bool) {
	var out AABB
	var height C.int32_t
	ok := C.box3d_compound_get_bounds(C.int32_t(slot), (*C.box3d_aabb)(unsafe.Pointer(&out)), &height)
	return out, int32(height), bool(ok)
}

func CompoundReadBytes(slot int32, out []byte) int32 {
	var ptr *C.uint8_t
	if len(out) > 0 {
		ptr = (*C.uint8_t)(unsafe.Pointer(&out[0]))
	}
	return int32(C.box3d_compound_read_bytes(C.int32_t(slot), ptr, C.int32_t(len(out))))
}

func CompoundLoadBytesAt(slot int32, data []byte) bool {
	if len(data) == 0 {
		return false
	}
	return bool(C.box3d_compound_load_bytes_at(C.int32_t(slot), (*C.uint8_t)(unsafe.Pointer(&data[0])), C.int32_t(len(data))))
}

func CompoundReadMaterials(slot int32, out []SurfaceMaterial) int32 {
	var ptr *C.box3d_surface_material
	if len(out) > 0 {
		ptr = (*C.box3d_surface_material)(unsafe.Pointer(&out[0]))
	}
	return int32(C.box3d_compound_read_materials(C.int32_t(slot), ptr, C.int32_t(len(out))))
}

func CompoundGetCapsule(slot, index int32) (c1x, c1y, c1z, c2x, c2y, c2z, radius float32, matIdx int32, ok bool) {
	var x1, y1, z1, x2, y2, z2, r C.float
	var mi C.int32_t
	if !C.box3d_compound_get_capsule(C.int32_t(slot), C.int32_t(index), &x1, &y1, &z1, &x2, &y2, &z2, &r, &mi) {
		return 0, 0, 0, 0, 0, 0, 0, 0, false
	}
	return float32(x1), float32(y1), float32(z1), float32(x2), float32(y2), float32(z2), float32(r), int32(mi), true
}

func CompoundGetSphere(slot, index int32) (cx, cy, cz, radius float32, matIdx int32, ok bool) {
	var x, y, z, r C.float
	var mi C.int32_t
	if !C.box3d_compound_get_sphere(C.int32_t(slot), C.int32_t(index), &x, &y, &z, &r, &mi) {
		return 0, 0, 0, 0, 0, false
	}
	return float32(x), float32(y), float32(z), float32(r), int32(mi), true
}

func CompoundGetHullInfo(slot, index int32) (LocalTransform, int32, HullHeader, bool) {
	var xf LocalTransform
	var mi C.int32_t
	var hdr HullHeader
	ok := C.box3d_compound_get_hull_info(
		C.int32_t(slot), C.int32_t(index),
		(*C.box3d_local_transform)(unsafe.Pointer(&xf)),
		&mi,
		(*C.box3d_hull_header)(unsafe.Pointer(&hdr)),
	)
	return xf, int32(mi), hdr, bool(ok)
}

func CompoundReadHullArrays(slot, index int32, pts []Vec3, vEdges []uint8, edges []HullHalfEdge, fEdges []uint8, planes []Plane) bool {
	var pPtr *C.box3d_vec3
	var vePtr, fePtr *C.uint8_t
	var ePtr *C.box3d_hull_half_edge
	var plPtr *C.box3d_plane
	if len(pts) > 0 {
		pPtr = (*C.box3d_vec3)(unsafe.Pointer(&pts[0]))
	}
	if len(vEdges) > 0 {
		vePtr = (*C.uint8_t)(unsafe.Pointer(&vEdges[0]))
	}
	if len(edges) > 0 {
		ePtr = (*C.box3d_hull_half_edge)(unsafe.Pointer(&edges[0]))
	}
	if len(fEdges) > 0 {
		fePtr = (*C.uint8_t)(unsafe.Pointer(&fEdges[0]))
	}
	if len(planes) > 0 {
		plPtr = (*C.box3d_plane)(unsafe.Pointer(&planes[0]))
	}
	return bool(C.box3d_compound_read_hull_arrays(C.int32_t(slot), C.int32_t(index), pPtr, vePtr, ePtr, fePtr, plPtr))
}

func CompoundGetMeshInfo(slot, index int32) (LocalTransform, Vec3, int32, MeshHeader, bool) {
	var xf LocalTransform
	var sc Vec3
	var matCount C.int32_t
	var hdr MeshHeader
	ok := C.box3d_compound_get_mesh_info(
		C.int32_t(slot), C.int32_t(index),
		(*C.box3d_local_transform)(unsafe.Pointer(&xf)),
		(*C.box3d_vec3)(unsafe.Pointer(&sc)),
		&matCount,
		(*C.box3d_mesh_header)(unsafe.Pointer(&hdr)),
	)
	return xf, sc, int32(matCount), hdr, bool(ok)
}

// CompoundReadMeshMaterialIndices returns the material count of a compound mesh child, copying its
// remap table into out when it is large enough, or -1.
func CompoundReadMeshMaterialIndices(slot, index int32, out []int32) int32 {
	var ptr *C.int32_t
	if len(out) > 0 {
		ptr = (*C.int32_t)(unsafe.Pointer(&out[0]))
	}
	return int32(C.box3d_compound_read_mesh_material_indices(C.int32_t(slot), C.int32_t(index), ptr, C.int32_t(len(out))))
}

func CompoundReadMeshArrays(slot, index int32, nodes []MeshNode, verts []Vec3, tris []MeshTriangle, mats []uint8, flags []uint8) bool {
	var nPtr *C.box3d_mesh_node
	var vPtr *C.box3d_vec3
	var tPtr *C.box3d_mesh_triangle
	var mPtr, fPtr *C.uint8_t
	if len(nodes) > 0 {
		nPtr = (*C.box3d_mesh_node)(unsafe.Pointer(&nodes[0]))
	}
	if len(verts) > 0 {
		vPtr = (*C.box3d_vec3)(unsafe.Pointer(&verts[0]))
	}
	if len(tris) > 0 {
		tPtr = (*C.box3d_mesh_triangle)(unsafe.Pointer(&tris[0]))
	}
	if len(mats) > 0 {
		mPtr = (*C.uint8_t)(unsafe.Pointer(&mats[0]))
	}
	if len(flags) > 0 {
		fPtr = (*C.uint8_t)(unsafe.Pointer(&flags[0]))
	}
	return bool(C.box3d_compound_read_mesh_arrays(C.int32_t(slot), C.int32_t(index), nPtr, vPtr, tPtr, mPtr, fPtr))
}

func CompoundQueryAABB(slot int32, bounds AABB, callSlot int32) bool {
	return bool(C.box3d_compound_query_aabb(C.int32_t(slot), (*C.box3d_aabb)(unsafe.Pointer(&bounds)), C.int32_t(callSlot)))
}

func CreateCompoundShape(packedBody uint64, d ShapeDef, compoundSlot int32) (uint64, int32) {
	cdef, matPtr, matCount := toCShapeDef(d)
	var out C.uint64_t
	status := C.box3d_create_compound_shape(C.uint64_t(packedBody), &cdef, matPtr, matCount, C.int32_t(compoundSlot), &out)
	return uint64(out), int32(status)
}

func ShapeCheckCompoundSlot(packedShape uint64, compoundSlot int32) int32 {
	return int32(C.box3d_shape_check_compound_slot(C.uint64_t(packedShape), C.int32_t(compoundSlot)))
}

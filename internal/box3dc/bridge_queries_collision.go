//go:build cgo && !js

package box3dc

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import "unsafe"

type TreeStats struct {
	NodeVisits int32
	LeafVisits int32
}

type CastOutput struct {
	Normal        Vec3
	Point         Vec3
	Fraction      float32
	Iterations    int32
	TriangleIndex int32
	ChildIndex    int32
	MaterialIndex int32
	Hit           int32
}

type BodyCastResult struct {
	PackedShapeID  uint64
	UserMaterialID uint64
	PX, PY, PZ     float64
	Normal         Vec3
	Fraction       float32
	TriangleIndex  int32
	Iterations     int32
	Hit            int32
	Pad            int32
}

type BodyPlaneResult struct {
	PackedShapeID uint64
	Normal        Vec3
	Offset        float32
	Point         Vec3
	TriangleIndex int32
	ChildIndex    int32
	MaterialIndex int32
}

// BodyTOIResult matches C.box3d_body_toi_result byte-for-byte (48 bytes). PackedShapeID is 0 and
// Fraction is 1 on a miss.
type BodyTOIResult struct {
	PackedShapeID uint64
	PX, PY, PZ    float64
	Normal        Vec3
	Fraction      float32
}

// MaxMeshManifolds is the most manifolds CollideMeshAndHull / CollideMeshAndSphere can produce.
const MaxMeshManifolds = int(C.BOX3D_MAX_MESH_MANIFOLDS)

type SimplexCache struct {
	Metric float32
	Count  uint16
	IndexA [4]uint8
	IndexB [4]uint8
	Pad    uint16
}

type SimplexVertex struct {
	WA     Vec3
	WB     Vec3
	W      Vec3
	A      float32
	IndexA int32
	IndexB int32
}

type Simplex struct {
	Vertices [4]SimplexVertex
	Count    int32
}

type DistanceOutput struct {
	PointA       Vec3
	PointB       Vec3
	Normal       Vec3
	Distance     float32
	Iterations   int32
	SimplexCount int32
}

type Sweep struct {
	LocalCenter        Vec3
	C1                 Vec3
	C2                 Vec3
	Q1X, Q1Y, Q1Z, Q1W float32
	Q2X, Q2Y, Q2Z, Q2W float32
}

type TOIOutput struct {
	State              int32
	Point              Vec3
	Normal             Vec3
	Fraction           float32
	Distance           float32
	DistanceIterations int32
	PushBackIterations int32
	RootIterations     int32
	UsedFallback       int32
}

type SATCache struct {
	Separation float32
	Type       uint8
	IndexA     uint8
	IndexB     uint8
	Hit        uint8
}

type LocalManifoldPoint struct {
	Point         Vec3
	Separation    float32
	Owner1        uint8
	Index1        uint8
	Owner2        uint8
	Index2        uint8
	TriangleIndex int32
	// TriangleFeature is a b3TriangleFeature and MeshFlags a b3MeshContactFlags mask.
	TriangleFeature int32
	MeshFlags       uint8
	_               [3]uint8
}

type LocalManifold struct {
	Normal         Vec3
	TriangleNormal Vec3
	PointCount     int32
	TriangleIndex  int32
	Feature        int32
	_              int32
	Points         [64]LocalManifoldPoint
}

type TreeInfo struct {
	RootBounds AABB
	AreaRatio  float32
	Height     int32
	ProxyCount int32
	ByteCount  int32
}

var (
	_ [unsafe.Sizeof(TreeStats{}) - unsafe.Sizeof(C.box3d_tree_stats{})]byte
	_ [unsafe.Sizeof(C.box3d_tree_stats{}) - unsafe.Sizeof(TreeStats{})]byte
	_ [unsafe.Sizeof(CastOutput{}) - unsafe.Sizeof(C.box3d_cast_output{})]byte
	_ [unsafe.Sizeof(C.box3d_cast_output{}) - unsafe.Sizeof(CastOutput{})]byte
	_ [unsafe.Sizeof(BodyCastResult{}) - unsafe.Sizeof(C.box3d_body_cast_result{})]byte
	_ [unsafe.Sizeof(C.box3d_body_cast_result{}) - unsafe.Sizeof(BodyCastResult{})]byte
	_ [unsafe.Sizeof(BodyPlaneResult{}) - unsafe.Sizeof(C.box3d_body_plane_result{})]byte
	_ [unsafe.Sizeof(C.box3d_body_plane_result{}) - unsafe.Sizeof(BodyPlaneResult{})]byte
	_ [unsafe.Sizeof(BodyTOIResult{}) - unsafe.Sizeof(C.box3d_body_toi_result{})]byte
	_ [unsafe.Sizeof(C.box3d_body_toi_result{}) - unsafe.Sizeof(BodyTOIResult{})]byte
	_ [unsafe.Sizeof(SimplexCache{}) - unsafe.Sizeof(C.box3d_simplex_cache{})]byte
	_ [unsafe.Sizeof(C.box3d_simplex_cache{}) - unsafe.Sizeof(SimplexCache{})]byte
	_ [unsafe.Sizeof(Simplex{}) - unsafe.Sizeof(C.box3d_simplex{})]byte
	_ [unsafe.Sizeof(C.box3d_simplex{}) - unsafe.Sizeof(Simplex{})]byte
	_ [unsafe.Sizeof(DistanceOutput{}) - unsafe.Sizeof(C.box3d_distance_output{})]byte
	_ [unsafe.Sizeof(C.box3d_distance_output{}) - unsafe.Sizeof(DistanceOutput{})]byte
	_ [unsafe.Sizeof(Sweep{}) - unsafe.Sizeof(C.box3d_sweep{})]byte
	_ [unsafe.Sizeof(C.box3d_sweep{}) - unsafe.Sizeof(Sweep{})]byte
	_ [unsafe.Sizeof(TOIOutput{}) - unsafe.Sizeof(C.box3d_toi_output{})]byte
	_ [unsafe.Sizeof(C.box3d_toi_output{}) - unsafe.Sizeof(TOIOutput{})]byte
	_ [unsafe.Sizeof(SATCache{}) - unsafe.Sizeof(C.box3d_sat_cache{})]byte
	_ [unsafe.Sizeof(C.box3d_sat_cache{}) - unsafe.Sizeof(SATCache{})]byte
	_ [unsafe.Sizeof(LocalManifoldPoint{}) - unsafe.Sizeof(C.box3d_local_manifold_point{})]byte
	_ [unsafe.Sizeof(C.box3d_local_manifold_point{}) - unsafe.Sizeof(LocalManifoldPoint{})]byte
	_ [unsafe.Sizeof(LocalManifold{}) - unsafe.Sizeof(C.box3d_local_manifold{})]byte
	_ [unsafe.Sizeof(C.box3d_local_manifold{}) - unsafe.Sizeof(LocalManifold{})]byte
	_ [unsafe.Sizeof(TreeInfo{}) - unsafe.Sizeof(C.box3d_tree_info{})]byte
	_ [unsafe.Sizeof(C.box3d_tree_info{}) - unsafe.Sizeof(TreeInfo{})]byte
)

func cPos(v PosScalar) C.box3d_pos_scalar {
	return C.box3d_pos_scalar(v)
}

func withCFilterName(name string, fn func(*C.char)) {
	if name == "" {
		fn(nil)
		return
	}
	var stack [128]byte
	if len(name)+1 <= len(stack) {
		copy(stack[:], name)
		stack[len(name)] = 0
		fn((*C.char)(unsafe.Pointer(&stack[0])))
		return
	}
	cs := C.CString(name)
	defer C.free(unsafe.Pointer(cs))
	fn(cs)
}

func WorldCastRayClosestEx(
	packedWorld uint32,
	ox, oy, oz PosScalar,
	tx, ty, tz float32,
	catBits, maskBits, filterID uint64, filterName string,
) (RayResult, bool) {
	var r C.box3d_ray_result
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		ok = C.box3d_world_cast_ray_closest_ex(
			C.uint32_t(packedWorld),
			cPos(ox), cPos(oy), cPos(oz),
			C.float(tx), C.float(ty), C.float(tz),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			&r,
		)
	})
	if !ok {
		return RayResult{}, false
	}
	return RayResult{
		ShapeIndex1:     int32(r.shapeIndex1),
		ShapeWorld0:     uint16(r.shapeWorld0),
		ShapeGeneration: uint16(r.shapeGeneration),
		PointX:          PosScalar(r.pointX),
		PointY:          PosScalar(r.pointY),
		PointZ:          PosScalar(r.pointZ),
		NormalX:         float32(r.normalX),
		NormalY:         float32(r.normalY),
		NormalZ:         float32(r.normalZ),
		UserMaterialID:  uint64(r.userMaterialId),
		Fraction:        float32(r.fraction),
		TriangleIndex:   int32(r.triangleIndex),
		ChildIndex:      int32(r.childIndex),
		NodeVisits:      int32(r.nodeVisits),
		LeafVisits:      int32(r.leafVisits),
		Hit:             bool(r.hit),
	}, true
}

func WorldOverlapAABB(packedWorld uint32, aabb AABB, catBits, maskBits, filterID uint64, filterName string, callSlot int32, staticOnly bool) (TreeStats, bool) {
	var st TreeStats
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		if staticOnly {
			ok = C.box3d_world_overlap_aabb_static(
				C.uint32_t(packedWorld),
				(*C.box3d_aabb)(unsafe.Pointer(&aabb)),
				C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
				C.int32_t(callSlot),
				(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
			)
			return
		}
		ok = C.box3d_world_overlap_aabb(
			C.uint32_t(packedWorld),
			(*C.box3d_aabb)(unsafe.Pointer(&aabb)),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			C.int32_t(callSlot),
			(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
		)
	})
	return st, bool(ok)
}

func WorldOverlapShape(packedWorld uint32, ox, oy, oz PosScalar, pts []Vec3, radius float32, catBits, maskBits, filterID uint64, filterName string, callSlot int32, staticOnly bool) (TreeStats, bool) {
	if len(pts) == 0 {
		return TreeStats{}, false
	}
	var st TreeStats
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		if staticOnly {
			ok = C.box3d_world_overlap_shape_static(
				C.uint32_t(packedWorld),
				cPos(ox), cPos(oy), cPos(oz),
				(*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(radius),
				C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
				C.int32_t(callSlot),
				(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
			)
			return
		}
		ok = C.box3d_world_overlap_shape(
			C.uint32_t(packedWorld),
			cPos(ox), cPos(oy), cPos(oz),
			(*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(radius),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			C.int32_t(callSlot),
			(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
		)
	})
	return st, bool(ok)
}

func WorldCastRay(packedWorld uint32, ox, oy, oz PosScalar, tx, ty, tz float32, catBits, maskBits, filterID uint64, filterName string, callSlot int32, staticOnly bool) (TreeStats, bool) {
	var st TreeStats
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		if staticOnly {
			ok = C.box3d_world_cast_ray_static(
				C.uint32_t(packedWorld),
				cPos(ox), cPos(oy), cPos(oz),
				C.float(tx), C.float(ty), C.float(tz),
				C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
				C.int32_t(callSlot),
				(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
			)
			return
		}
		ok = C.box3d_world_cast_ray(
			C.uint32_t(packedWorld),
			cPos(ox), cPos(oy), cPos(oz),
			C.float(tx), C.float(ty), C.float(tz),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			C.int32_t(callSlot),
			(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
		)
	})
	return st, bool(ok)
}

func WorldCastShape(packedWorld uint32, ox, oy, oz PosScalar, pts []Vec3, radius, tx, ty, tz float32, catBits, maskBits, filterID uint64, filterName string, callSlot int32, staticOnly bool) (TreeStats, bool) {
	if len(pts) == 0 {
		return TreeStats{}, false
	}
	var st TreeStats
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		if staticOnly {
			ok = C.box3d_world_cast_shape_static(
				C.uint32_t(packedWorld),
				cPos(ox), cPos(oy), cPos(oz),
				(*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(radius),
				C.float(tx), C.float(ty), C.float(tz),
				C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
				C.int32_t(callSlot),
				(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
			)
			return
		}
		ok = C.box3d_world_cast_shape(
			C.uint32_t(packedWorld),
			cPos(ox), cPos(oy), cPos(oz),
			(*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(radius),
			C.float(tx), C.float(ty), C.float(tz),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			C.int32_t(callSlot),
			(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
		)
	})
	return st, bool(ok)
}

func WorldCastMover(packedWorld uint32, ox, oy, oz PosScalar, c1x, c1y, c1z, c2x, c2y, c2z, radius, tx, ty, tz float32, catBits, maskBits, filterID uint64, filterName string, callSlot int32, hasFilter bool) (float32, bool) {
	var frac C.float
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		ok = C.box3d_world_cast_mover(
			C.uint32_t(packedWorld),
			cPos(ox), cPos(oy), cPos(oz),
			C.float(c1x), C.float(c1y), C.float(c1z),
			C.float(c2x), C.float(c2y), C.float(c2z), C.float(radius),
			C.float(tx), C.float(ty), C.float(tz),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			C.int32_t(callSlot), C.bool(hasFilter),
			&frac,
		)
	})
	return float32(frac), bool(ok)
}

func WorldCollideMover(packedWorld uint32, ox, oy, oz PosScalar, c1x, c1y, c1z, c2x, c2y, c2z, radius float32, catBits, maskBits, filterID uint64, filterName string, callSlot int32) bool {
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		ok = C.box3d_world_collide_mover(
			C.uint32_t(packedWorld),
			cPos(ox), cPos(oy), cPos(oz),
			C.float(c1x), C.float(c1y), C.float(c1z),
			C.float(c2x), C.float(c2y), C.float(c2z), C.float(radius),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			C.int32_t(callSlot),
		)
	})
	return bool(ok)
}

func BodyCastRay(packedBody uint64, ox, oy, oz PosScalar, tx, ty, tz float32, catBits, maskBits, filterID uint64, filterName string, maxFraction float32, bodyXf Transform) (BodyCastResult, bool) {
	var out BodyCastResult
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		ok = C.box3d_body_cast_ray(
			C.uint64_t(packedBody),
			cPos(ox), cPos(oy), cPos(oz),
			C.float(tx), C.float(ty), C.float(tz),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			C.float(maxFraction),
			(*C.box3d_transform)(unsafe.Pointer(&bodyXf)),
			(*C.box3d_body_cast_result)(unsafe.Pointer(&out)),
		)
	})
	return out, bool(ok)
}

func BodyCastShape(packedBody uint64, ox, oy, oz PosScalar, pts []Vec3, radius, tx, ty, tz float32, catBits, maskBits, filterID uint64, filterName string, maxFraction float32, canEncroach bool, bodyXf Transform) (BodyCastResult, bool) {
	if len(pts) == 0 {
		return BodyCastResult{}, false
	}
	var out BodyCastResult
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		ok = C.box3d_body_cast_shape(
			C.uint64_t(packedBody),
			cPos(ox), cPos(oy), cPos(oz),
			(*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(radius),
			C.float(tx), C.float(ty), C.float(tz),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			C.float(maxFraction), C.bool(canEncroach),
			(*C.box3d_transform)(unsafe.Pointer(&bodyXf)),
			(*C.box3d_body_cast_result)(unsafe.Pointer(&out)),
		)
	})
	return out, bool(ok)
}

func BodyOverlapShape(packedBody uint64, ox, oy, oz PosScalar, pts []Vec3, radius float32, catBits, maskBits, filterID uint64, filterName string, bodyXf Transform) (bool, bool) {
	if len(pts) == 0 {
		return false, false
	}
	var ov C.bool
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		ok = C.box3d_body_overlap_shape(
			C.uint64_t(packedBody),
			cPos(ox), cPos(oy), cPos(oz),
			(*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(radius),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			(*C.box3d_transform)(unsafe.Pointer(&bodyXf)),
			&ov,
		)
	})
	return bool(ov), bool(ok)
}

func BodyCollideMover(packedBody uint64, ox, oy, oz PosScalar, c1x, c1y, c1z, c2x, c2y, c2z, radius float32, catBits, maskBits, filterID uint64, filterName string, bodyXf Transform, outPlanes []BodyPlaneResult) int32 {
	var ptr *C.box3d_body_plane_result
	if len(outPlanes) > 0 {
		ptr = (*C.box3d_body_plane_result)(unsafe.Pointer(&outPlanes[0]))
	}
	var n C.int32_t
	withCFilterName(filterName, func(cname *C.char) {
		n = C.box3d_body_collide_mover(
			C.uint64_t(packedBody),
			cPos(ox), cPos(oy), cPos(oz),
			C.float(c1x), C.float(c1y), C.float(c1z),
			C.float(c2x), C.float(c2y), C.float(c2z), C.float(radius),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			(*C.box3d_transform)(unsafe.Pointer(&bodyXf)),
			ptr, C.int32_t(len(outPlanes)),
		)
	})
	return int32(n)
}

func BodyTimeOfImpactMover(packedBody uint64, ox, oy, oz PosScalar, c1x, c1y, c1z, c2x, c2y, c2z, radius, tx, ty, tz float32, catBits, maskBits, filterID uint64, filterName string, bodyXf1, bodyXf2 Transform) (BodyTOIResult, bool) {
	var out BodyTOIResult
	var ok C.bool
	withCFilterName(filterName, func(cname *C.char) {
		ok = C.box3d_body_time_of_impact_mover(
			C.uint64_t(packedBody),
			cPos(ox), cPos(oy), cPos(oz),
			C.float(c1x), C.float(c1y), C.float(c1z),
			C.float(c2x), C.float(c2y), C.float(c2z), C.float(radius),
			C.float(tx), C.float(ty), C.float(tz),
			C.uint64_t(catBits), C.uint64_t(maskBits), C.uint64_t(filterID), cname,
			(*C.box3d_transform)(unsafe.Pointer(&bodyXf1)),
			(*C.box3d_transform)(unsafe.Pointer(&bodyXf2)),
			(*C.box3d_body_toi_result)(unsafe.Pointer(&out)),
		)
	})
	return out, bool(ok)
}

// DynamicTree CGo wrappers

func TreeCreateAt(slot, proxyCapacity int32) bool {
	return bool(C.box3d_tree_create_at(C.int32_t(slot), C.int32_t(proxyCapacity)))
}

func TreeFreeAt(slot int32) {
	C.box3d_tree_free_at(C.int32_t(slot))
}

func TreeCreateProxy(slot int32, aabb AABB, categoryBits, userData uint64) int32 {
	return int32(C.box3d_tree_create_proxy(C.int32_t(slot), (*C.box3d_aabb)(unsafe.Pointer(&aabb)), C.uint64_t(categoryBits), C.uint64_t(userData)))
}

func TreeDestroyProxy(slot, proxyID int32) bool {
	return bool(C.box3d_tree_destroy_proxy(C.int32_t(slot), C.int32_t(proxyID)))
}

func TreeMoveProxy(slot, proxyID int32, aabb AABB) bool {
	return bool(C.box3d_tree_move_proxy(C.int32_t(slot), C.int32_t(proxyID), (*C.box3d_aabb)(unsafe.Pointer(&aabb))))
}

func TreeEnlargeProxy(slot, proxyID int32, aabb AABB) bool {
	return bool(C.box3d_tree_enlarge_proxy(C.int32_t(slot), C.int32_t(proxyID), (*C.box3d_aabb)(unsafe.Pointer(&aabb))))
}

func TreeSetCategoryBits(slot, proxyID int32, categoryBits uint64) bool {
	return bool(C.box3d_tree_set_category_bits(C.int32_t(slot), C.int32_t(proxyID), C.uint64_t(categoryBits)))
}

func TreeGetCategoryBits(slot, proxyID int32) (uint64, bool) {
	var out C.uint64_t
	ok := C.box3d_tree_get_category_bits(C.int32_t(slot), C.int32_t(proxyID), &out)
	return uint64(out), bool(ok)
}

func TreeGetUserData(slot, proxyID int32) (uint64, bool) {
	var out C.uint64_t
	ok := C.box3d_tree_get_user_data(C.int32_t(slot), C.int32_t(proxyID), &out)
	return uint64(out), bool(ok)
}

func TreeGetAABB(slot, proxyID int32) (AABB, bool) {
	var out AABB
	ok := C.box3d_tree_get_aabb(C.int32_t(slot), C.int32_t(proxyID), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func TreeQuery(slot int32, aabb AABB, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	var st TreeStats
	ok := C.box3d_tree_query(
		C.int32_t(slot),
		(*C.box3d_aabb)(unsafe.Pointer(&aabb)),
		C.uint64_t(maskBits), C.bool(requireAllBits),
		C.int32_t(callSlot),
		(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
	)
	return st, bool(ok)
}

func TreeQueryClosest(slot int32, px, py, pz float32, maskBits uint64, requireAllBits bool, callSlot int32, minDistSqr float32) (float32, TreeStats, bool) {
	var st TreeStats
	d := C.float(minDistSqr)
	ok := C.box3d_tree_query_closest(
		C.int32_t(slot),
		C.float(px), C.float(py), C.float(pz),
		C.uint64_t(maskBits), C.bool(requireAllBits),
		C.int32_t(callSlot),
		&d,
		(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
	)
	return float32(d), st, bool(ok)
}

func TreeRayCast(slot int32, ox, oy, oz, tx, ty, tz, maxFraction float32, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	var st TreeStats
	ok := C.box3d_tree_ray_cast(
		C.int32_t(slot),
		C.float(ox), C.float(oy), C.float(oz),
		C.float(tx), C.float(ty), C.float(tz),
		C.float(maxFraction),
		C.uint64_t(maskBits), C.bool(requireAllBits),
		C.int32_t(callSlot),
		(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
	)
	return st, bool(ok)
}

func TreeBoxCast(slot int32, box AABB, tx, ty, tz, maxFraction float32, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	var st TreeStats
	ok := C.box3d_tree_box_cast(
		C.int32_t(slot),
		(*C.box3d_aabb)(unsafe.Pointer(&box)),
		C.float(tx), C.float(ty), C.float(tz),
		C.float(maxFraction),
		C.uint64_t(maskBits), C.bool(requireAllBits),
		C.int32_t(callSlot),
		(*C.box3d_tree_stats)(unsafe.Pointer(&st)),
	)
	return st, bool(ok)
}

func TreeRebuild(slot int32, fullBuild bool) int32 {
	return int32(C.box3d_tree_rebuild(C.int32_t(slot), C.bool(fullBuild)))
}

func TreeGetInfo(slot int32) (TreeInfo, bool) {
	var info TreeInfo
	ok := C.box3d_tree_get_info(C.int32_t(slot), (*C.box3d_tree_info)(unsafe.Pointer(&info)))
	return info, bool(ok)
}

func TreeValidate(slot int32, requireNoMoved bool) bool {
	return bool(C.box3d_tree_validate(C.int32_t(slot), C.bool(requireNoMoved)))
}

func TreeReadBytes(slot int32, out []byte) int32 {
	var ptr *C.uint8_t
	if len(out) > 0 {
		ptr = (*C.uint8_t)(unsafe.Pointer(&out[0]))
	}
	return int32(C.box3d_tree_read_bytes(C.int32_t(slot), ptr, C.int32_t(len(out))))
}

func TreeLoadBytesAt(slot int32, data []byte, scale float32) bool {
	if len(data) == 0 {
		return false
	}
	return bool(C.box3d_tree_load_bytes_at(C.int32_t(slot), (*C.uint8_t)(unsafe.Pointer(&data[0])), C.int32_t(len(data)), C.float(scale)))
}

// Standalone Geometry Mass & AABB CGo wrappers

func ComputeSphereMass(cx, cy, cz, radius, density float32) MassData {
	var out MassData
	C.box3d_compute_sphere_mass(C.float(cx), C.float(cy), C.float(cz), C.float(radius), C.float(density), (*C.box3d_mass_data)(unsafe.Pointer(&out)))
	return out
}

func ComputeCapsuleMass(c1x, c1y, c1z, c2x, c2y, c2z, radius, density float32) MassData {
	var out MassData
	C.box3d_compute_capsule_mass(C.float(c1x), C.float(c1y), C.float(c1z), C.float(c2x), C.float(c2y), C.float(c2z), C.float(radius), C.float(density), (*C.box3d_mass_data)(unsafe.Pointer(&out)))
	return out
}

func ComputeHullMass(hullSlot int32, density float32) (MassData, bool) {
	var out MassData
	ok := C.box3d_compute_hull_mass(C.int32_t(hullSlot), C.float(density), (*C.box3d_mass_data)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ComputeSphereAABB(cx, cy, cz, radius float32, xf LocalTransform) AABB {
	var out AABB
	C.box3d_compute_sphere_aabb(C.float(cx), C.float(cy), C.float(cz), C.float(radius), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out
}

func ComputeCapsuleAABB(c1x, c1y, c1z, c2x, c2y, c2z, radius float32, xf LocalTransform) AABB {
	var out AABB
	C.box3d_compute_capsule_aabb(C.float(c1x), C.float(c1y), C.float(c1z), C.float(c2x), C.float(c2y), C.float(c2z), C.float(radius), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out
}

func ComputeHullAABB(hullSlot int32, xf LocalTransform) (AABB, bool) {
	var out AABB
	ok := C.box3d_compute_hull_aabb(C.int32_t(hullSlot), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ComputeMeshAABB(meshSlot int32, xf LocalTransform, sx, sy, sz float32) (AABB, bool) {
	var out AABB
	ok := C.box3d_compute_mesh_aabb(C.int32_t(meshSlot), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), C.float(sx), C.float(sy), C.float(sz), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ComputeHeightFieldAABB(hfSlot int32, xf LocalTransform) (AABB, bool) {
	var out AABB
	ok := C.box3d_compute_hf_aabb(C.int32_t(hfSlot), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ComputeCompoundAABB(compoundSlot int32, xf LocalTransform) (AABB, bool) {
	var out AABB
	ok := C.box3d_compute_compound_aabb(C.int32_t(compoundSlot), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

// Standalone Local Overlap, RayCast, ShapeCast CGo wrappers

func IsValidRay(ox, oy, oz, tx, ty, tz, maxFraction float32) bool {
	return bool(C.box3d_is_valid_ray(C.float(ox), C.float(oy), C.float(oz), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction)))
}

func OverlapSphere(cx, cy, cz, r float32, xf LocalTransform, pts []Vec3, proxyRadius float32) bool {
	return bool(C.box3d_overlap_sphere(C.float(cx), C.float(cy), C.float(cz), C.float(r), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius)))
}

func OverlapCapsule(c1x, c1y, c1z, c2x, c2y, c2z, r float32, xf LocalTransform, pts []Vec3, proxyRadius float32) bool {
	return bool(C.box3d_overlap_capsule(C.float(c1x), C.float(c1y), C.float(c1z), C.float(c2x), C.float(c2y), C.float(c2z), C.float(r), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius)))
}

func OverlapHull(hullSlot int32, xf LocalTransform, pts []Vec3, proxyRadius float32) (bool, bool) {
	var ov C.bool
	ok := C.box3d_overlap_hull(C.int32_t(hullSlot), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), &ov)
	return bool(ov), bool(ok)
}

func OverlapMesh(meshSlot int32, sx, sy, sz float32, xf LocalTransform, pts []Vec3, proxyRadius float32) (bool, bool) {
	var ov C.bool
	ok := C.box3d_overlap_mesh(C.int32_t(meshSlot), C.float(sx), C.float(sy), C.float(sz), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), &ov)
	return bool(ov), bool(ok)
}

func OverlapHeightField(hfSlot int32, xf LocalTransform, pts []Vec3, proxyRadius float32) (bool, bool) {
	var ov C.bool
	ok := C.box3d_overlap_hf(C.int32_t(hfSlot), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), &ov)
	return bool(ov), bool(ok)
}

func OverlapCompound(compoundSlot int32, xf LocalTransform, pts []Vec3, proxyRadius float32) (bool, bool) {
	var ov C.bool
	ok := C.box3d_overlap_compound(C.int32_t(compoundSlot), (*C.box3d_local_transform)(unsafe.Pointer(&xf)), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), &ov)
	return bool(ov), bool(ok)
}

func RayCastSphere(cx, cy, cz, r, ox, oy, oz, tx, ty, tz, maxFraction float32) CastOutput {
	var out CastOutput
	C.box3d_ray_cast_sphere(C.float(cx), C.float(cy), C.float(cz), C.float(r), C.float(ox), C.float(oy), C.float(oz), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out
}

func RayCastHollowSphere(cx, cy, cz, r, ox, oy, oz, tx, ty, tz, maxFraction float32) CastOutput {
	var out CastOutput
	C.box3d_ray_cast_hollow_sphere(C.float(cx), C.float(cy), C.float(cz), C.float(r), C.float(ox), C.float(oy), C.float(oz), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out
}

func RayCastCapsule(c1x, c1y, c1z, c2x, c2y, c2z, r, ox, oy, oz, tx, ty, tz, maxFraction float32) CastOutput {
	var out CastOutput
	C.box3d_ray_cast_capsule(C.float(c1x), C.float(c1y), C.float(c1z), C.float(c2x), C.float(c2y), C.float(c2z), C.float(r), C.float(ox), C.float(oy), C.float(oz), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out
}

func RayCastHull(hullSlot int32, ox, oy, oz, tx, ty, tz, maxFraction float32) (CastOutput, bool) {
	var out CastOutput
	ok := C.box3d_ray_cast_hull(C.int32_t(hullSlot), C.float(ox), C.float(oy), C.float(oz), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func RayCastMesh(meshSlot int32, sx, sy, sz, ox, oy, oz, tx, ty, tz, maxFraction float32) (CastOutput, bool) {
	var out CastOutput
	ok := C.box3d_ray_cast_mesh(C.int32_t(meshSlot), C.float(sx), C.float(sy), C.float(sz), C.float(ox), C.float(oy), C.float(oz), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func RayCastHeightField(hfSlot int32, ox, oy, oz, tx, ty, tz, maxFraction float32) (CastOutput, bool) {
	var out CastOutput
	ok := C.box3d_ray_cast_hf(C.int32_t(hfSlot), C.float(ox), C.float(oy), C.float(oz), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func RayCastCompound(compoundSlot int32, ox, oy, oz, tx, ty, tz, maxFraction float32) (CastOutput, bool) {
	var out CastOutput
	ok := C.box3d_ray_cast_compound(C.int32_t(compoundSlot), C.float(ox), C.float(oy), C.float(oz), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ShapeCastSphere(cx, cy, cz, r float32, pts []Vec3, proxyRadius, tx, ty, tz, maxFraction float32, canEncroach bool) CastOutput {
	var out CastOutput
	C.box3d_shape_cast_sphere(C.float(cx), C.float(cy), C.float(cz), C.float(r), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), C.bool(canEncroach), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out
}

func ShapeCastCapsule(c1x, c1y, c1z, c2x, c2y, c2z, r float32, pts []Vec3, proxyRadius, tx, ty, tz, maxFraction float32, canEncroach bool) CastOutput {
	var out CastOutput
	C.box3d_shape_cast_capsule(C.float(c1x), C.float(c1y), C.float(c1z), C.float(c2x), C.float(c2y), C.float(c2z), C.float(r), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), C.bool(canEncroach), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out
}

func ShapeCastHull(hullSlot int32, pts []Vec3, proxyRadius, tx, ty, tz, maxFraction float32, canEncroach bool) (CastOutput, bool) {
	var out CastOutput
	ok := C.box3d_shape_cast_hull(C.int32_t(hullSlot), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), C.bool(canEncroach), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ShapeCastMesh(meshSlot int32, sx, sy, sz float32, pts []Vec3, proxyRadius, tx, ty, tz, maxFraction float32, canEncroach bool) (CastOutput, bool) {
	var out CastOutput
	ok := C.box3d_shape_cast_mesh(C.int32_t(meshSlot), C.float(sx), C.float(sy), C.float(sz), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), C.bool(canEncroach), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ShapeCastHeightField(hfSlot int32, pts []Vec3, proxyRadius, tx, ty, tz, maxFraction float32, canEncroach bool) (CastOutput, bool) {
	var out CastOutput
	ok := C.box3d_shape_cast_hf(C.int32_t(hfSlot), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), C.bool(canEncroach), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ShapeCastCompound(compoundSlot int32, pts []Vec3, proxyRadius, tx, ty, tz, maxFraction float32, canEncroach bool) (CastOutput, bool) {
	var out CastOutput
	ok := C.box3d_shape_cast_compound(C.int32_t(compoundSlot), (*C.box3d_vec3)(unsafe.Pointer(&pts[0])), C.int32_t(len(pts)), C.float(proxyRadius), C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), C.bool(canEncroach), (*C.box3d_cast_output)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

// Pairwise GJK, ShapeCast, Sweep, TOI CGo wrappers

func ShapeDistance(ptsA []Vec3, radiusA float32, ptsB []Vec3, radiusB float32, xfBtoA LocalTransform, useRadii bool, cache *SimplexCache, simplexes []Simplex) DistanceOutput {
	var cPtr *C.box3d_simplex_cache
	if cache != nil {
		cPtr = (*C.box3d_simplex_cache)(unsafe.Pointer(cache))
	}
	var sPtr *C.box3d_simplex
	if len(simplexes) > 0 {
		sPtr = (*C.box3d_simplex)(unsafe.Pointer(&simplexes[0]))
	}
	var out DistanceOutput
	C.box3d_shape_distance(
		(*C.box3d_vec3)(unsafe.Pointer(&ptsA[0])), C.int32_t(len(ptsA)), C.float(radiusA),
		(*C.box3d_vec3)(unsafe.Pointer(&ptsB[0])), C.int32_t(len(ptsB)), C.float(radiusB),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)), C.bool(useRadii),
		cPtr,
		sPtr, C.int32_t(len(simplexes)),
		(*C.box3d_distance_output)(unsafe.Pointer(&out)),
	)
	return out
}

func ShapeCastPair(ptsA []Vec3, radiusA float32, ptsB []Vec3, radiusB float32, xfBtoA LocalTransform, tx, ty, tz, maxFraction float32, canEncroach bool) CastOutput {
	var out CastOutput
	C.box3d_shape_cast_pair(
		(*C.box3d_vec3)(unsafe.Pointer(&ptsA[0])), C.int32_t(len(ptsA)), C.float(radiusA),
		(*C.box3d_vec3)(unsafe.Pointer(&ptsB[0])), C.int32_t(len(ptsB)), C.float(radiusB),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		C.float(tx), C.float(ty), C.float(tz), C.float(maxFraction), C.bool(canEncroach),
		(*C.box3d_cast_output)(unsafe.Pointer(&out)),
	)
	return out
}

func GetSweepTransform(sweep Sweep, time float32) LocalTransform {
	var out LocalTransform
	C.box3d_get_sweep_transform((*C.box3d_sweep)(unsafe.Pointer(&sweep)), C.float(time), (*C.box3d_local_transform)(unsafe.Pointer(&out)))
	return out
}

func TimeOfImpact(ptsA []Vec3, radiusA float32, sweepA Sweep, ptsB []Vec3, radiusB float32, sweepB Sweep, maxFraction float32) TOIOutput {
	var out TOIOutput
	C.box3d_time_of_impact(
		(*C.box3d_vec3)(unsafe.Pointer(&ptsA[0])), C.int32_t(len(ptsA)), C.float(radiusA), (*C.box3d_sweep)(unsafe.Pointer(&sweepA)),
		(*C.box3d_vec3)(unsafe.Pointer(&ptsB[0])), C.int32_t(len(ptsB)), C.float(radiusB), (*C.box3d_sweep)(unsafe.Pointer(&sweepB)),
		C.float(maxFraction),
		(*C.box3d_toi_output)(unsafe.Pointer(&out)),
	)
	return out
}

// Local Narrow-Phase Collide* CGo wrappers

func CollideSpheres(ax, ay, az, ar, bx, by, bz, br float32, xfBtoA LocalTransform) LocalManifold {
	var out LocalManifold
	C.box3d_collide_spheres(
		C.float(ax), C.float(ay), C.float(az), C.float(ar),
		C.float(bx), C.float(by), C.float(bz), C.float(br),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out
}

func CollideCapsuleAndSphere(a1x, a1y, a1z, a2x, a2y, a2z, ar, bx, by, bz, br float32, xfBtoA LocalTransform) LocalManifold {
	var out LocalManifold
	C.box3d_collide_capsule_and_sphere(
		C.float(a1x), C.float(a1y), C.float(a1z), C.float(a2x), C.float(a2y), C.float(a2z), C.float(ar),
		C.float(bx), C.float(by), C.float(bz), C.float(br),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out
}

func CollideHullAndSphere(hullSlotA int32, bx, by, bz, br float32, xfBtoA LocalTransform, cache *SimplexCache) (LocalManifold, bool) {
	var cPtr *C.box3d_simplex_cache
	if cache != nil {
		cPtr = (*C.box3d_simplex_cache)(unsafe.Pointer(cache))
	}
	var out LocalManifold
	ok := C.box3d_collide_hull_and_sphere(
		C.int32_t(hullSlotA),
		C.float(bx), C.float(by), C.float(bz), C.float(br),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		cPtr,
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out, bool(ok)
}

func CollideCapsules(a1x, a1y, a1z, a2x, a2y, a2z, ar, b1x, b1y, b1z, b2x, b2y, b2z, br float32, xfBtoA LocalTransform) LocalManifold {
	var out LocalManifold
	C.box3d_collide_capsules(
		C.float(a1x), C.float(a1y), C.float(a1z), C.float(a2x), C.float(a2y), C.float(a2z), C.float(ar),
		C.float(b1x), C.float(b1y), C.float(b1z), C.float(b2x), C.float(b2y), C.float(b2z), C.float(br),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out
}

func CollideHullAndCapsule(hullSlotA int32, b1x, b1y, b1z, b2x, b2y, b2z, br float32, xfBtoA LocalTransform, cache *SimplexCache) (LocalManifold, bool) {
	var cPtr *C.box3d_simplex_cache
	if cache != nil {
		cPtr = (*C.box3d_simplex_cache)(unsafe.Pointer(cache))
	}
	var out LocalManifold
	ok := C.box3d_collide_hull_and_capsule(
		C.int32_t(hullSlotA),
		C.float(b1x), C.float(b1y), C.float(b1z), C.float(b2x), C.float(b2y), C.float(b2z), C.float(br),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		cPtr,
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out, bool(ok)
}

func CollideHulls(hullSlotA, hullSlotB int32, xfBtoA LocalTransform, cache *SATCache) (LocalManifold, bool) {
	var cPtr *C.box3d_sat_cache
	if cache != nil {
		cPtr = (*C.box3d_sat_cache)(unsafe.Pointer(cache))
	}
	var out LocalManifold
	ok := C.box3d_collide_hulls(
		C.int32_t(hullSlotA), C.int32_t(hullSlotB),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		cPtr,
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out, bool(ok)
}

func CollideTriangleAndSphere(triA [3]Vec3, bx, by, bz, br float32) LocalManifold {
	var out LocalManifold
	C.box3d_collide_triangle_and_sphere(
		(*C.box3d_vec3)(unsafe.Pointer(&triA[0])),
		C.float(bx), C.float(by), C.float(bz), C.float(br),
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out
}

func CollideTriangleAndCapsule(triA [3]Vec3, b1x, b1y, b1z, b2x, b2y, b2z, br float32, cache *SimplexCache) LocalManifold {
	var cPtr *C.box3d_simplex_cache
	if cache != nil {
		cPtr = (*C.box3d_simplex_cache)(unsafe.Pointer(cache))
	}
	var out LocalManifold
	C.box3d_collide_triangle_and_capsule(
		(*C.box3d_vec3)(unsafe.Pointer(&triA[0])),
		C.float(b1x), C.float(b1y), C.float(b1z), C.float(b2x), C.float(b2y), C.float(b2z), C.float(br),
		cPtr,
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out
}

func CollideTriangleAndHull(triA [3]Vec3, hullSlotB int32, enableSpeculative bool, cache *SATCache) (LocalManifold, bool) {
	var cPtr *C.box3d_sat_cache
	if cache != nil {
		cPtr = (*C.box3d_sat_cache)(unsafe.Pointer(cache))
	}
	var out LocalManifold
	ok := C.box3d_collide_triangle_and_hull(
		(*C.box3d_vec3)(unsafe.Pointer(&triA[0])),
		C.int32_t(hullSlotB),
		C.bool(enableSpeculative),
		cPtr,
		(*C.box3d_local_manifold)(unsafe.Pointer(&out)),
	)
	return out, bool(ok)
}

// CollideMeshAndHull writes up to len(out) manifolds (at most MaxMeshManifolds) and returns the
// count, or -1 for an invalid slot.
func CollideMeshAndHull(meshSlotA int32, sx, sy, sz float32, hullSlotB int32, xfBtoA LocalTransform, enableSpeculative, handleGhosts bool, out []Manifold) int32 {
	var ptr *C.box3d_manifold
	if len(out) > 0 {
		ptr = (*C.box3d_manifold)(unsafe.Pointer(&out[0]))
	}
	return int32(C.box3d_collide_mesh_and_hull(
		C.int32_t(meshSlotA), C.float(sx), C.float(sy), C.float(sz),
		C.int32_t(hullSlotB),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		C.bool(enableSpeculative), C.bool(handleGhosts),
		ptr, C.int32_t(len(out)),
	))
}

// CollideMeshAndSphere writes up to len(out) manifolds (at most MaxMeshManifolds) and returns the
// count, or -1 for an invalid slot.
func CollideMeshAndSphere(meshSlotA int32, sx, sy, sz, bx, by, bz, br float32, xfBtoA LocalTransform, enableSpeculative, handleGhosts bool, out []Manifold) int32 {
	var ptr *C.box3d_manifold
	if len(out) > 0 {
		ptr = (*C.box3d_manifold)(unsafe.Pointer(&out[0]))
	}
	return int32(C.box3d_collide_mesh_and_sphere(
		C.int32_t(meshSlotA), C.float(sx), C.float(sy), C.float(sz),
		C.float(bx), C.float(by), C.float(bz), C.float(br),
		(*C.box3d_local_transform)(unsafe.Pointer(&xfBtoA)),
		C.bool(enableSpeculative), C.bool(handleGhosts),
		ptr, C.int32_t(len(out)),
	))
}

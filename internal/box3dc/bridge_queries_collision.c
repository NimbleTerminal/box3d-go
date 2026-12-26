// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

#include "bridge.h"

#include "core.h"
#include "dynamic_tree.h"

#include "box3d/base.h"
#include "box3d/collision.h"
#include "box3d/constants.h"

#include <float.h>
#include <math.h>
#include <stdlib.h>
#include <string.h>

static inline b3Pos qc_make_pos(box3d_pos_scalar x, box3d_pos_scalar y, box3d_pos_scalar z) {
	return (b3Pos){ x, y, z };
}

static inline b3Transform qc_to_local_xf(const box3d_local_transform* xf) {
	return (b3Transform){
		.p = { xf->px, xf->py, xf->pz },
		.q = { { xf->qx, xf->qy, xf->qz }, xf->qw },
	};
}

static inline b3WorldTransform qc_to_world_xf(const box3d_transform* xf) {
	return (b3WorldTransform){
		.p = { xf->px, xf->py, xf->pz },
		.q = { { xf->qx, xf->qy, xf->qz }, xf->qw },
	};
}

static inline b3QueryFilter qc_make_filter(uint64_t cat, uint64_t mask, uint64_t id, const char* name) {
	return (b3QueryFilter){
		.categoryBits = cat,
		.maskBits = mask,
		.id = id,
		.name = (name != NULL && name[0] != '\0') ? name : NULL,
	};
}

static inline void qc_fill_cast_output(b3CastOutput src, box3d_cast_output* dst) {
	dst->normal = (box3d_vec3){ src.normal.x, src.normal.y, src.normal.z };
	dst->point = (box3d_vec3){ src.point.x, src.point.y, src.point.z };
	dst->fraction = src.fraction;
	dst->iterations = (int32_t)src.iterations;
	dst->triangleIndex = (int32_t)src.triangleIndex;
	dst->childIndex = (int32_t)src.childIndex;
	dst->materialIndex = (int32_t)src.materialIndex;
	dst->hit = src.hit ? 1 : 0;
}

// ---------------------------------------------------------------------------
// World & Body Spatial Queries and Character Mover
// ---------------------------------------------------------------------------

static bool qc_overlap_result_cb(b3ShapeId shapeId, void* context) {
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint64_t packed = b3StoreShapeId(shapeId);
	uint8_t buf[8];
	memcpy(buf, &packed, 8);
	return box3d_invoke_host_callback(BOX3D_CB_OVERLAP_RESULT, callSlot, buf, 8) != 0;
}

static float qc_cast_result_cb(
	b3ShapeId shapeId,
	b3Pos point,
	b3Vec3 normal,
	float fraction,
	uint64_t userMaterialId,
	int triangleIndex,
	int childIndex,
	void* context
) {
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint8_t buf[64];
	uint64_t packed = b3StoreShapeId(shapeId);
	double px = (double)point.x;
	double py = (double)point.y;
	double pz = (double)point.z;
	int32_t ti = (int32_t)triangleIndex;
	int32_t ci = (int32_t)childIndex;
	memcpy(buf + 0, &packed, 8);
	memcpy(buf + 8, &userMaterialId, 8);
	memcpy(buf + 16, &px, 8);
	memcpy(buf + 24, &py, 8);
	memcpy(buf + 32, &pz, 8);
	memcpy(buf + 40, &normal, 12);
	memcpy(buf + 52, &fraction, 4);
	memcpy(buf + 56, &ti, 4);
	memcpy(buf + 60, &ci, 4);
	box3d_invoke_host_callback(BOX3D_CB_CAST_RESULT, callSlot, buf, 64);
	float outFrac = fraction;
	memcpy(&outFrac, buf + 52, 4);
	if (!isfinite(outFrac)) {
		return 1.0f;
	}
	return outFrac;
}

static bool qc_mover_filter_cb(b3ShapeId shapeId, void* context) {
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint64_t packed = b3StoreShapeId(shapeId);
	uint8_t buf[8];
	memcpy(buf, &packed, 8);
	return box3d_invoke_host_callback(BOX3D_CB_MOVER_FILTER, callSlot, buf, 8) != 0;
}

static bool qc_plane_result_cb(b3ShapeId shapeId, const b3PlaneResult* planes, int planeCount, void* context) {
	if (planeCount <= 0 || planes == NULL) {
		return true;
	}
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint64_t packed = b3StoreShapeId(shapeId);

	int offset = 0;
	while (offset < planeCount) {
		int batch = planeCount - offset;
		if (batch > 64) batch = 64;
		uint8_t buf[16 + 64 * BOX3D_PLANE_RESULT_WIRE_SIZE];
		int32_t bc = (int32_t)batch;
		int32_t pad = 0;
		memcpy(buf + 0, &packed, 8);
		memcpy(buf + 8, &bc, 4);
		memcpy(buf + 12, &pad, 4);
		for (int i = 0; i < batch; ++i) {
			uint8_t* dst = buf + 16 + i * BOX3D_PLANE_RESULT_WIRE_SIZE;
			int32_t ti = (int32_t)planes[offset + i].triangleIndex;
			int32_t ci = (int32_t)planes[offset + i].childIndex;
			int32_t mi = (int32_t)planes[offset + i].materialIndex;
			memcpy(dst + 0, &planes[offset + i].plane.normal, 12);
			memcpy(dst + 12, &planes[offset + i].plane.offset, 4);
			memcpy(dst + 16, &planes[offset + i].point, 12);
			memcpy(dst + 28, &ti, 4);
			memcpy(dst + 32, &ci, 4);
			memcpy(dst + 36, &mi, 4);
		}
		int32_t totalSize = 16 + bc * BOX3D_PLANE_RESULT_WIRE_SIZE;
		if (box3d_invoke_host_callback(BOX3D_CB_PLANE_RESULT, callSlot, buf, totalSize) == 0) {
			return false;
		}
		offset += batch;
	}
	return true;
}

bool box3d_world_cast_ray_closest_ex(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	box3d_ray_result* out
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || out == NULL) return false;
	b3RayResult r = b3World_CastRayClosest(
		wid,
		qc_make_pos(ox, oy, oz),
		(b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName)
	);
	memset(out, 0, sizeof(*out));
	if (r.hit) {
		out->shapeIndex1 = r.shapeId.index1;
		out->shapeWorld0 = r.shapeId.world0;
		out->shapeGeneration = r.shapeId.generation;
	}
	out->userMaterialId = r.userMaterialId;
	out->pointX = r.point.x;
	out->pointY = r.point.y;
	out->pointZ = r.point.z;
	out->normalX = r.normal.x;
	out->normalY = r.normal.y;
	out->normalZ = r.normal.z;
	out->fraction = r.fraction;
	out->triangleIndex = (int32_t)r.triangleIndex;
	out->childIndex = (int32_t)r.childIndex;
	out->nodeVisits = (int32_t)r.nodeVisits;
	out->leafVisits = (int32_t)r.leafVisits;
	out->hit = r.hit;
	return true;
}

bool box3d_world_overlap_aabb(
	uint32_t packedWorldId,
	const box3d_aabb* aabb,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || aabb == NULL) return false;
	b3AABB cb;
	memcpy(&cb, aabb, sizeof(cb));
	b3TreeStats st = b3World_OverlapAABB(
		wid, cb,
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_overlap_result_cb, (void*)(intptr_t)callSlot
	);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_world_overlap_shape(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || points == NULL || pointCount <= 0 || pointCount > B3_MAX_SHAPE_CAST_POINTS) return false;
	b3ShapeProxy proxy = { .points = (const b3Vec3*)points, .count = (int)pointCount, .radius = radius };
	b3TreeStats st = b3World_OverlapShape(
		wid, qc_make_pos(ox, oy, oz), &proxy,
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_overlap_result_cb, (void*)(intptr_t)callSlot
	);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_world_cast_ray(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3TreeStats st = b3World_CastRay(
		wid, qc_make_pos(ox, oy, oz), (b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_cast_result_cb, (void*)(intptr_t)callSlot
	);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_world_cast_shape(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || points == NULL || pointCount <= 0 || pointCount > B3_MAX_SHAPE_CAST_POINTS) return false;
	b3ShapeProxy proxy = { .points = (const b3Vec3*)points, .count = (int)pointCount, .radius = radius };
	b3TreeStats st = b3World_CastShape(
		wid, qc_make_pos(ox, oy, oz), &proxy, (b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_cast_result_cb, (void*)(intptr_t)callSlot
	);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

// ---------------------------------------------------------------------------
// Static-body-only world queries (b3World_*_Static)
//
// These traverse only the static broad-phase tree with relaxed (atomic) flag loads and take the
// world without the unlocked check, so upstream allows them while b3World_Step is running. They
// are not recorded.
// ---------------------------------------------------------------------------

bool box3d_world_overlap_aabb_static(
	uint32_t packedWorldId,
	const box3d_aabb* aabb,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || aabb == NULL) return false;
	b3AABB cb;
	memcpy(&cb, aabb, sizeof(cb));
	b3TreeStats st = b3World_OverlapAABB_Static(
		wid, cb,
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_overlap_result_cb, (void*)(intptr_t)callSlot
	);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_world_overlap_shape_static(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || points == NULL || pointCount <= 0 || pointCount > B3_MAX_SHAPE_CAST_POINTS) return false;
	b3ShapeProxy proxy = { .points = (const b3Vec3*)points, .count = (int)pointCount, .radius = radius };
	b3TreeStats st = b3World_OverlapShape_Static(
		wid, qc_make_pos(ox, oy, oz), &proxy,
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_overlap_result_cb, (void*)(intptr_t)callSlot
	);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_world_cast_ray_static(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3TreeStats st = b3World_CastRay_Static(
		wid, qc_make_pos(ox, oy, oz), (b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_cast_result_cb, (void*)(intptr_t)callSlot
	);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_world_cast_shape_static(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || points == NULL || pointCount <= 0 || pointCount > B3_MAX_SHAPE_CAST_POINTS) return false;
	b3ShapeProxy proxy = { .points = (const b3Vec3*)points, .count = (int)pointCount, .radius = radius };
	b3TreeStats st = b3World_CastShape_Static(
		wid, qc_make_pos(ox, oy, oz), &proxy, (b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_cast_result_cb, (void*)(intptr_t)callSlot
	);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_world_cast_mover(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot, bool hasFilter,
	float* outFraction
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || outFraction == NULL) return false;
	b3Capsule mover = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = radius };
	*outFraction = b3World_CastMover(
		wid, qc_make_pos(ox, oy, oz), &mover, (b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		hasFilter ? qc_mover_filter_cb : NULL,
		hasFilter ? (void*)(intptr_t)callSlot : NULL
	);
	return true;
}

bool box3d_world_collide_mover(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3Capsule mover = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = radius };
	b3World_CollideMover(
		wid, qc_make_pos(ox, oy, oz), &mover,
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_plane_result_cb, (void*)(intptr_t)callSlot
	);
	return true;
}

static void qc_fill_body_cast_result(b3BodyCastResult r, box3d_body_cast_result* out) {
	memset(out, 0, sizeof(*out));
	out->packedShapeId = r.hit ? b3StoreShapeId(r.shapeId) : 0;
	out->userMaterialId = r.userMaterialId;
	out->px = (double)r.point.x;
	out->py = (double)r.point.y;
	out->pz = (double)r.point.z;
	out->normal = (box3d_vec3){ r.normal.x, r.normal.y, r.normal.z };
	out->fraction = r.fraction;
	out->triangleIndex = (int32_t)r.triangleIndex;
	out->iterations = (int32_t)r.iterations;
	out->hit = r.hit ? 1 : 0;
}

bool box3d_body_cast_ray(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	float maxFraction,
	const box3d_transform* bodyTransform,
	box3d_body_cast_result* out
) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid) || bodyTransform == NULL || out == NULL) return false;
	b3BodyCastResult r = b3Body_CastRay(
		bid, qc_make_pos(ox, oy, oz), (b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		maxFraction, qc_to_world_xf(bodyTransform)
	);
	qc_fill_body_cast_result(r, out);
	return true;
}

bool box3d_body_cast_shape(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	float maxFraction, bool canEncroach,
	const box3d_transform* bodyTransform,
	box3d_body_cast_result* out
) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid) || bodyTransform == NULL || out == NULL || points == NULL || pointCount <= 0 || pointCount > B3_MAX_SHAPE_CAST_POINTS) return false;
	b3ShapeProxy proxy = { .points = (const b3Vec3*)points, .count = (int)pointCount, .radius = radius };
	b3BodyCastResult r = b3Body_CastShape(
		bid, qc_make_pos(ox, oy, oz), &proxy, (b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		maxFraction, canEncroach, qc_to_world_xf(bodyTransform)
	);
	qc_fill_body_cast_result(r, out);
	return true;
}

bool box3d_body_overlap_shape(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	const box3d_transform* bodyTransform,
	bool* outOverlaps
) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid) || bodyTransform == NULL || outOverlaps == NULL || points == NULL || pointCount <= 0 || pointCount > B3_MAX_SHAPE_CAST_POINTS) return false;
	b3ShapeProxy proxy = { .points = (const b3Vec3*)points, .count = (int)pointCount, .radius = radius };
	*outOverlaps = b3Body_OverlapShape(
		bid, qc_make_pos(ox, oy, oz), &proxy,
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_to_world_xf(bodyTransform)
	);
	return true;
}

int32_t box3d_body_collide_mover(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	const box3d_transform* bodyTransform,
	box3d_body_plane_result* outPlanes, int32_t planeCapacity
) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid) || bodyTransform == NULL || planeCapacity < 0) return -1;
	if (planeCapacity == 0 || outPlanes == NULL) return 0;

	b3BodyPlaneResult stackBuf[64];
	b3BodyPlaneResult* cBuf = stackBuf;
	if (planeCapacity > 64) {
		cBuf = (b3BodyPlaneResult*)malloc((size_t)planeCapacity * sizeof(b3BodyPlaneResult));
		if (cBuf == NULL) return -1;
	}
	b3Capsule mover = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = radius };
	int n = b3Body_CollideMover(
		bid, cBuf, (int)planeCapacity,
		qc_make_pos(ox, oy, oz), &mover,
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_to_world_xf(bodyTransform)
	);
	for (int i = 0; i < n; ++i) {
		outPlanes[i].packedShapeId = b3StoreShapeId(cBuf[i].shapeId);
		outPlanes[i].normal = (box3d_vec3){ cBuf[i].result.plane.normal.x, cBuf[i].result.plane.normal.y, cBuf[i].result.plane.normal.z };
		outPlanes[i].offset = cBuf[i].result.plane.offset;
		outPlanes[i].point = (box3d_vec3){ cBuf[i].result.point.x, cBuf[i].result.point.y, cBuf[i].result.point.z };
		outPlanes[i].triangleIndex = (int32_t)cBuf[i].result.triangleIndex;
		outPlanes[i].childIndex = (int32_t)cBuf[i].result.childIndex;
		outPlanes[i].materialIndex = (int32_t)cBuf[i].result.materialIndex;
	}
	if (cBuf != stackBuf) {
		free(cBuf);
	}
	return (int32_t)n;
}

bool box3d_body_time_of_impact_mover(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	const box3d_transform* bodyTransform1,
	const box3d_transform* bodyTransform2,
	box3d_body_toi_result* out
) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid) || bodyTransform1 == NULL || bodyTransform2 == NULL || out == NULL) return false;
	b3Capsule mover = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = radius };
	b3BodyTOIResult r = b3Body_TimeOfImpactMover(
		bid, qc_make_pos(ox, oy, oz), &mover, (b3Vec3){ tx, ty, tz },
		qc_make_filter(categoryBits, maskBits, filterId, filterName),
		qc_to_world_xf(bodyTransform1), qc_to_world_xf(bodyTransform2)
	);
	memset(out, 0, sizeof(*out));
	bool hit = B3_IS_NON_NULL(r.shapeId) && r.fraction < 1.0f;
	out->packedShapeId = hit ? b3StoreShapeId(r.shapeId) : 0;
	out->px = (double)r.point.x;
	out->py = (double)r.point.y;
	out->pz = (double)r.point.z;
	out->normal = (box3d_vec3){ r.normal.x, r.normal.y, r.normal.z };
	out->fraction = hit ? r.fraction : 1.0f;
	return true;
}

// ---------------------------------------------------------------------------
// Standalone DynamicTree (box3d/collision.h)
// ---------------------------------------------------------------------------

static b3DynamicTree** g_tree_slots = NULL;
static int32_t g_tree_cap = 0;

static bool ensure_tree_slot(int32_t slot) {
	if (slot < 0) return false;
	if (slot < g_tree_cap) return true;
	int32_t newCap = g_tree_cap > 0 ? g_tree_cap * 2 : 32;
	if (slot >= newCap) newCap = slot + 1;
	b3DynamicTree** next = (b3DynamicTree**)realloc(g_tree_slots, (size_t)newCap * sizeof(b3DynamicTree*));
	if (next == NULL) return false;
	for (int32_t i = g_tree_cap; i < newCap; ++i) {
		next[i] = NULL;
	}
	g_tree_slots = next;
	g_tree_cap = newCap;
	return true;
}

static b3DynamicTree* qc_get_tree_slot(int32_t slot) {
	if (slot < 0 || slot >= g_tree_cap) return NULL;
	return g_tree_slots[slot];
}

// A live proxy owns a leaf node that points back at it. Free proxies have node == B3_NULL_INDEX.
static bool qc_is_valid_leaf_proxy(const b3DynamicTree* t, int32_t proxyId) {
	if (t == NULL || t->nodes == NULL || t->proxies == NULL || proxyId < 0 || proxyId >= t->proxyCapacity) {
		return false;
	}
	int32_t leaf = t->proxies[proxyId].node;
	if (leaf < 0 || leaf >= t->nodeEnd) {
		return false;
	}
	uint32_t fi = t->nodes[leaf].flagIndex;
	return (fi & B3_LEAF_NODE) != 0 && (int32_t)(fi & B3_NODE_INDEX_MASK) == proxyId;
}

void box3d_tree_free_at(int32_t slot) {
	if (slot >= 0 && slot < g_tree_cap && g_tree_slots[slot] != NULL) {
		b3DynamicTree_Destroy(g_tree_slots[slot]);
		free(g_tree_slots[slot]);
		g_tree_slots[slot] = NULL;
	}
}

bool box3d_tree_create_at(int32_t slot, int32_t proxyCapacity) {
	if (proxyCapacity < 0 || proxyCapacity > (1 << 22)) return false;
	if (!ensure_tree_slot(slot)) return false;
	box3d_tree_free_at(slot);
	b3DynamicTree* t = (b3DynamicTree*)malloc(sizeof(b3DynamicTree));
	if (t == NULL) return false;
	*t = b3DynamicTree_Create((int)proxyCapacity);
	if (t->nodes == NULL || t->parents == NULL || t->proxies == NULL) {
		b3DynamicTree_Destroy(t);
		free(t);
		return false;
	}
	g_tree_slots[slot] = t;
	return true;
}

int32_t box3d_tree_create_proxy(int32_t slot, const box3d_aabb* aabb, uint64_t categoryBits, uint64_t userData) {
	b3DynamicTree* t = qc_get_tree_slot(slot);
	if (t == NULL || aabb == NULL) return -1;
	b3AABB cb;
	memcpy(&cb, aabb, sizeof(cb));
	if (!b3IsSaneAABB(cb)) return -1;
	return (int32_t)b3DynamicTree_CreateProxy(t, cb, categoryBits, userData);
}

bool box3d_tree_destroy_proxy(int32_t slot, int32_t proxyId) {
	b3DynamicTree* t = qc_get_tree_slot(slot);
	if (!qc_is_valid_leaf_proxy(t, proxyId)) return false;
	b3DynamicTree_DestroyProxy(t, (int)proxyId);
	return true;
}

bool box3d_tree_move_proxy(int32_t slot, int32_t proxyId, const box3d_aabb* aabb) {
	b3DynamicTree* t = qc_get_tree_slot(slot);
	if (!qc_is_valid_leaf_proxy(t, proxyId) || aabb == NULL) return false;
	b3AABB cb;
	memcpy(&cb, aabb, sizeof(cb));
	if (!b3IsSaneAABB(cb)) return false;
	b3DynamicTree_MoveProxy(t, (int)proxyId, cb);
	return true;
}

bool box3d_tree_enlarge_proxy(int32_t slot, int32_t proxyId, const box3d_aabb* aabb) {
	b3DynamicTree* t = qc_get_tree_slot(slot);
	if (!qc_is_valid_leaf_proxy(t, proxyId) || aabb == NULL) return false;
	b3AABB cb;
	memcpy(&cb, aabb, sizeof(cb));
	if (!b3IsSaneAABB(cb)) return false;
	// b3DynamicTree_EnlargeProxy requires that the leaf does not already contain the new box.
	int32_t leaf = t->proxies[proxyId].node;
	if (b3AABB_Contains(t->nodes[leaf].aabb, cb)) {
		t->nodes[leaf].aabb = cb;
		return true;
	}
	b3DynamicTree_EnlargeProxy(t, (int)proxyId, cb);
	return true;
}

bool box3d_tree_set_category_bits(int32_t slot, int32_t proxyId, uint64_t categoryBits) {
	b3DynamicTree* t = qc_get_tree_slot(slot);
	if (!qc_is_valid_leaf_proxy(t, proxyId)) return false;
	b3DynamicTree_SetCategoryBits(t, (int)proxyId, categoryBits);
	return true;
}

bool box3d_tree_get_category_bits(int32_t slot, int32_t proxyId, uint64_t* outBits) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (!qc_is_valid_leaf_proxy(t, proxyId) || outBits == NULL) return false;
	*outBits = t->proxies[proxyId].categoryBits;
	return true;
}

bool box3d_tree_get_user_data(int32_t slot, int32_t proxyId, uint64_t* outUserData) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (!qc_is_valid_leaf_proxy(t, proxyId) || outUserData == NULL) return false;
	*outUserData = b3DynamicTree_GetUserData(t, (int)proxyId);
	return true;
}

bool box3d_tree_get_aabb(int32_t slot, int32_t proxyId, box3d_aabb* outAABB) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (!qc_is_valid_leaf_proxy(t, proxyId) || outAABB == NULL) return false;
	b3AABB b = b3DynamicTree_GetAABB(t, (int)proxyId);
	memcpy(outAABB, &b, sizeof(*outAABB));
	return true;
}

static bool qc_tree_query_cb(int proxyId, uint64_t userData, void* context) {
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint8_t buf[16];
	int32_t pid = (int32_t)proxyId;
	int32_t pad = 0;
	memcpy(buf + 0, &userData, 8);
	memcpy(buf + 8, &pid, 4);
	memcpy(buf + 12, &pad, 4);
	return box3d_invoke_host_callback(BOX3D_CB_TREE_QUERY, callSlot, buf, 16) != 0;
}

static float qc_tree_query_closest_cb(float distanceSqrMin, int proxyId, uint64_t userData, void* context) {
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint8_t buf[16];
	int32_t pid = (int32_t)proxyId;
	memcpy(buf + 0, &userData, 8);
	memcpy(buf + 8, &pid, 4);
	memcpy(buf + 12, &distanceSqrMin, 4);
	box3d_invoke_host_callback(BOX3D_CB_TREE_QUERY_CLOSEST, callSlot, buf, 16);
	float outDist = distanceSqrMin;
	memcpy(&outDist, buf + 12, 4);
	if (!isfinite(outDist) || outDist < 0.0f) return distanceSqrMin;
	return outDist;
}

static float qc_tree_ray_cast_cb(const b3RayCastInput* input, int proxyId, uint64_t userData, void* context) {
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint8_t buf[44];
	int32_t pid = (int32_t)proxyId;
	float outFrac = input->maxFraction;
	memcpy(buf + 0, &userData, 8);
	memcpy(buf + 8, &pid, 4);
	memcpy(buf + 12, &input->origin, 12);
	memcpy(buf + 24, &input->translation, 12);
	memcpy(buf + 36, &input->maxFraction, 4);
	memcpy(buf + 40, &outFrac, 4);
	box3d_invoke_host_callback(BOX3D_CB_TREE_RAY_CAST, callSlot, buf, 44);
	memcpy(&outFrac, buf + 40, 4);
	if (!isfinite(outFrac) || outFrac < 0.0f) return input->maxFraction;
	return outFrac;
}

static float qc_tree_box_cast_cb(const b3BoxCastInput* input, int proxyId, uint64_t userData, void* context) {
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint8_t buf[56];
	int32_t pid = (int32_t)proxyId;
	float outFrac = input->maxFraction;
	memcpy(buf + 0, &userData, 8);
	memcpy(buf + 8, &pid, 4);
	memcpy(buf + 12, &input->box, 24);
	memcpy(buf + 36, &input->translation, 12);
	memcpy(buf + 48, &input->maxFraction, 4);
	memcpy(buf + 52, &outFrac, 4);
	box3d_invoke_host_callback(BOX3D_CB_TREE_BOX_CAST, callSlot, buf, 56);
	memcpy(&outFrac, buf + 52, 4);
	if (!isfinite(outFrac) || outFrac < 0.0f) return input->maxFraction;
	return outFrac;
}

bool box3d_tree_query(int32_t slot, const box3d_aabb* aabb, uint64_t maskBits, bool requireAllBits, int32_t callSlot, box3d_tree_stats* outStats) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (t == NULL || aabb == NULL) return false;
	b3AABB cb;
	memcpy(&cb, aabb, sizeof(cb));
	b3TreeStats st = b3DynamicTree_Query(t, cb, maskBits, requireAllBits, qc_tree_query_cb, (void*)(intptr_t)callSlot);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_tree_query_closest(int32_t slot, float px, float py, float pz, uint64_t maskBits, bool requireAllBits, int32_t callSlot, float* inoutMinDistSqr, box3d_tree_stats* outStats) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (t == NULL || inoutMinDistSqr == NULL) return false;
	b3TreeStats st = b3DynamicTree_QueryClosest(t, (b3Vec3){ px, py, pz }, maskBits, requireAllBits, qc_tree_query_closest_cb, (void*)(intptr_t)callSlot, inoutMinDistSqr);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_tree_ray_cast(int32_t slot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, uint64_t maskBits, bool requireAllBits, int32_t callSlot, box3d_tree_stats* outStats) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (t == NULL) return false;
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	if (!b3IsValidRay(&in)) return false;
	b3TreeStats st = b3DynamicTree_RayCast(t, &in, maskBits, requireAllBits, qc_tree_ray_cast_cb, (void*)(intptr_t)callSlot);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

bool box3d_tree_box_cast(int32_t slot, const box3d_aabb* box, float tx, float ty, float tz, float maxFraction, uint64_t maskBits, bool requireAllBits, int32_t callSlot, box3d_tree_stats* outStats) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (t == NULL || box == NULL) return false;
	b3BoxCastInput in;
	memcpy(&in.box, box, sizeof(in.box));
	in.translation = (b3Vec3){ tx, ty, tz };
	in.maxFraction = maxFraction;
	if (!b3IsValidAABB(in.box)) return false;
	b3TreeStats st = b3DynamicTree_BoxCast(t, &in, maskBits, requireAllBits, qc_tree_box_cast_cb, (void*)(intptr_t)callSlot);
	if (outStats != NULL) {
		outStats->nodeVisits = (int32_t)st.nodeVisits;
		outStats->leafVisits = (int32_t)st.leafVisits;
	}
	return true;
}

int32_t box3d_tree_rebuild(int32_t slot, bool fullBuild) {
	b3DynamicTree* t = qc_get_tree_slot(slot);
	if (t == NULL) return -1;
	return (int32_t)b3DynamicTree_Rebuild(t, fullBuild);
}

bool box3d_tree_get_info(int32_t slot, box3d_tree_info* outInfo) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (t == NULL || outInfo == NULL) return false;
	b3AABB rb = b3DynamicTree_GetRootBounds(t);
	memcpy(&outInfo->rootBounds, &rb, sizeof(rb));
	outInfo->areaRatio = b3DynamicTree_GetAreaRatio(t);
	outInfo->height = (int32_t)b3DynamicTree_GetHeight(t);
	outInfo->proxyCount = (int32_t)b3DynamicTree_GetProxyCount(t);
	outInfo->byteCount = (int32_t)b3DynamicTree_GetByteCount(t);
	return true;
}

// Deepest tree the validator accepts. Tree queries and rebuilds use a fixed B3_TREE_STACK_SIZE stack and
// assert when it runs out, so a deeper tree is rejected instead of being handed to them.
#define QC_TREE_MAX_DEPTH (B3_TREE_STACK_SIZE - 12)

// Returns the subtree height, or -1 if the subtree is malformed. Mirrors b3ValidateSubtree without asserting.
static int qc_validate_tree_node(const b3DynamicTree* t, int32_t index, uint8_t* seen, int32_t* leafCount, int depth) {
	if (depth > QC_TREE_MAX_DEPTH || index < 0 || index >= t->nodeEnd || seen[index] != 0) return -1;
	seen[index] = 1;

	const b3TreeNode* node = t->nodes + index;
	if (b3IsEmptyNode(node) || !b3IsValidAABB(node->aabb)) return -1;

	if (b3IsLeaf(node)) {
		int32_t proxyId = (int32_t)b3GetProxyId(node);
		if (proxyId < 0 || proxyId >= t->proxyCapacity) return -1;
		if (t->proxies[proxyId].node != index) return -1;
		if ((int32_t)(uint32_t)t->proxies[proxyId].userData != node->shapeIndex) return -1;
		*leafCount += 1;
		return 0;
	}

	// nodeEnd is even, so an even pair below nodeEnd keeps pair + 1 in range.
	int32_t pair = (int32_t)b3GetLeftChild(node);
	if ((pair & 1) != 0 || pair < 2 || pair >= t->nodeEnd) return -1;
	if (t->parents[pair] != index || t->parents[pair + 1] != index) return -1;
	if (t->dfsOrdered && index >= pair) return -1;

	const b3TreeNode* c1 = t->nodes + pair;
	const b3TreeNode* c2 = t->nodes + pair + 1;
	if (b3IsEmptyNode(c1) || b3IsEmptyNode(c2)) return -1;
	if (!b3AABB_Contains(node->aabb, c1->aabb)) return -1;
	if (!b3AABB_Contains(node->aabb, c2->aabb)) return -1;
	if (b3IsNodeMoved(node) != (b3IsNodeMoved(c1) || b3IsNodeMoved(c2))) return -1;

	int h1 = qc_validate_tree_node(t, pair, seen, leafCount, depth + 1);
	if (h1 < 0) return -1;
	int h2 = qc_validate_tree_node(t, pair + 1, seen, leafCount, depth + 1);
	if (h2 < 0) return -1;
	int height = 1 + (h1 > h2 ? h1 : h2);
	if ((int)node->height != height) return -1;
	return height;
}

// Mirrors b3DynamicTree_Validate (and b3DynamicTree_ValidateNoMoved) without asserting, and bounds every
// index and free-list walk so it is safe on a tree rebuilt from untrusted bytes.
static bool qc_validate_tree_struct(const b3DynamicTree* t, bool requireNoMoved) {
	if (t == NULL || t->version != B3_DYNAMIC_TREE_VERSION) return false;
	if (t->nodes == NULL || t->parents == NULL || t->proxies == NULL) return false;
	if (t->nodeCapacity < 2 || t->nodeEnd < 2 || (t->nodeEnd & 1) != 0 || t->nodeEnd > t->nodeCapacity) return false;
	if (t->proxyCapacity < 1 || t->proxyCount < 0 || t->proxyCount > t->proxyCapacity) return false;
	if (t->parents[B3_ROOT_NODE] != B3_NULL_INDEX) return false;
	if (!b3IsEmptyNode(t->nodes + B3_ROOT_NODE + 1)) return false;

	uint8_t* seen = (uint8_t*)calloc((size_t)t->nodeEnd, 1);
	uint8_t* proxySeen = (uint8_t*)calloc((size_t)t->proxyCapacity, 1);
	bool ok = seen != NULL && proxySeen != NULL;

	// Free sibling pairs are chained through the parent index of their first node.
	int64_t freePairCount = 0;
	int32_t pair = t->pairFreeList;
	while (ok && pair != B3_NULL_INDEX) {
		if ((pair & 1) != 0 || pair < 2 || pair >= t->nodeEnd || seen[pair] != 0) {
			ok = false;
			break;
		}
		if (!b3IsEmptyNode(t->nodes + pair) || !b3IsEmptyNode(t->nodes + pair + 1)) {
			ok = false;
			break;
		}
		seen[pair] = 2;
		seen[pair + 1] = 2;
		freePairCount += 1;
		pair = t->parents[pair];
	}

	int64_t freeProxyCount = 0;
	int32_t freeIdx = t->proxyFreeList;
	while (ok && freeIdx != B3_NULL_INDEX) {
		if (freeIdx < 0 || freeIdx >= t->proxyCapacity || proxySeen[freeIdx] != 0 || t->proxies[freeIdx].node != B3_NULL_INDEX) {
			ok = false;
			break;
		}
		proxySeen[freeIdx] = 1;
		freeProxyCount += 1;
		freeIdx = t->proxies[freeIdx].next;
	}

	if (ok) {
		int64_t liveCount = t->proxyCount > 1 ? t->proxyCount : 1;
		ok = (int64_t)t->proxyCount + freeProxyCount == (int64_t)t->proxyCapacity &&
		     (int64_t)t->nodeEnd == 2 * liveCount + 2 * freePairCount;
	}

	if (ok) {
		if (t->proxyCount == 0) {
			ok = b3IsEmptyNode(t->nodes + B3_ROOT_NODE);
		} else {
			int32_t leafCount = 0;
			ok = qc_validate_tree_node(t, B3_ROOT_NODE, seen, &leafCount, 0) >= 0 && leafCount == t->proxyCount;
		}
	}

	if (ok && requireNoMoved) {
		for (int32_t i = 0; i < t->nodeEnd; ++i) {
			if (b3IsNodeMoved(t->nodes + i)) {
				ok = false;
				break;
			}
		}
	}

	free(seen);
	free(proxySeen);
	return ok;
}

bool box3d_tree_validate(int32_t slot, bool requireNoMoved) {
	return qc_validate_tree_struct(qc_get_tree_slot(slot), requireNoMoved);
}

// Snapshot layout: this 32-byte header, then nodeEnd b3TreeNode (32 B each), nodeEnd int32 parent links,
// and proxyCapacity b3TreeProxy (24 B each). All three record types are pointer-free and padding-free, so
// the bytes are identical on native and wasm32 builds.
typedef struct qc_tree_file_hdr {
	uint64_t version;
	int32_t nodeEnd;
	int32_t pairFreeList;
	int32_t proxyCount;
	int32_t proxyCapacity;
	int32_t proxyFreeList;
	int32_t dfsOrdered;
} qc_tree_file_hdr;

_Static_assert(sizeof(qc_tree_file_hdr) == 32, "qc_tree_file_hdr size mismatch");
_Static_assert(sizeof(b3TreeNode) == 32, "b3TreeNode size mismatch");
_Static_assert(sizeof(b3TreeProxy) == 24, "b3TreeProxy size mismatch");

#define QC_TREE_MAX_BYTES (64u * 1024u * 1024u)
#define QC_TREE_MAX_COUNT (1 << 21)

static uint64_t qc_tree_snapshot_size(int32_t nodeEnd, int32_t proxyCapacity) {
	return (uint64_t)sizeof(qc_tree_file_hdr) +
	       (uint64_t)nodeEnd * (uint64_t)(sizeof(b3TreeNode) + sizeof(int32_t)) +
	       (uint64_t)proxyCapacity * (uint64_t)sizeof(b3TreeProxy);
}

int32_t box3d_tree_read_bytes(int32_t slot, uint8_t* outBytes, int32_t capacity) {
	const b3DynamicTree* t = qc_get_tree_slot(slot);
	if (t == NULL || t->nodes == NULL || t->parents == NULL || t->proxies == NULL) return -1;
	if (t->nodeEnd < 2 || t->nodeEnd > t->nodeCapacity || t->proxyCapacity < 1) return -1;
	uint64_t total64 = qc_tree_snapshot_size(t->nodeEnd, t->proxyCapacity);
	if (total64 > QC_TREE_MAX_BYTES) return -1;
	int32_t total = (int32_t)total64;
	if (outBytes != NULL && capacity >= total) {
		qc_tree_file_hdr hdr = {
			.version = t->version,
			.nodeEnd = t->nodeEnd,
			.pairFreeList = t->pairFreeList,
			.proxyCount = t->proxyCount,
			.proxyCapacity = t->proxyCapacity,
			.proxyFreeList = t->proxyFreeList,
			.dfsOrdered = t->dfsOrdered ? 1 : 0,
		};
		size_t nodesBytes = (size_t)t->nodeEnd * sizeof(b3TreeNode);
		size_t parentsBytes = (size_t)t->nodeEnd * sizeof(int32_t);
		size_t proxiesBytes = (size_t)t->proxyCapacity * sizeof(b3TreeProxy);
		uint8_t* dst = outBytes;
		memcpy(dst, &hdr, sizeof(hdr));
		dst += sizeof(hdr);
		memcpy(dst, t->nodes, nodesBytes);
		dst += nodesBytes;
		memcpy(dst, t->parents, parentsBytes);
		dst += parentsBytes;
		memcpy(dst, t->proxies, proxiesBytes);
	}
	return total;
}

static void qc_free_tree_arrays(b3DynamicTree* t) {
	b3Free(t->nodes, (size_t)t->nodeCapacity * sizeof(b3TreeNode));
	b3Free(t->parents, (size_t)t->nodeCapacity * sizeof(int32_t));
	b3Free(t->proxies, (size_t)t->proxyCapacity * sizeof(b3TreeProxy));
	t->nodes = NULL;
	t->parents = NULL;
	t->proxies = NULL;
}

bool box3d_tree_load_bytes_at(int32_t slot, const uint8_t* bytes, int32_t byteCount, float scale) {
	if (bytes == NULL || byteCount < (int32_t)sizeof(qc_tree_file_hdr) || (uint32_t)byteCount > QC_TREE_MAX_BYTES) return false;
	if (!isfinite(scale) || !(scale > 0.0f)) return false;

	qc_tree_file_hdr hdr;
	memcpy(&hdr, bytes, sizeof(hdr));
	if (hdr.version != B3_DYNAMIC_TREE_VERSION) return false;
	if (hdr.nodeEnd < 2 || hdr.nodeEnd > QC_TREE_MAX_COUNT || (hdr.nodeEnd & 1) != 0) return false;
	if (hdr.proxyCapacity < 1 || hdr.proxyCapacity > QC_TREE_MAX_COUNT) return false;
	if (hdr.proxyCount < 0 || hdr.proxyCount > hdr.proxyCapacity) return false;
	if (hdr.dfsOrdered != 0 && hdr.dfsOrdered != 1) return false;
	if (qc_tree_snapshot_size(hdr.nodeEnd, hdr.proxyCapacity) != (uint64_t)byteCount) return false;

	// The snapshot holds only the used node range, so the restored capacity equals nodeEnd, as in b3DynamicTree_Load.
	b3DynamicTree temp;
	memset(&temp, 0, sizeof(temp));
	temp.version = hdr.version;
	temp.nodeEnd = hdr.nodeEnd;
	temp.nodeCapacity = hdr.nodeEnd;
	temp.pairFreeList = hdr.pairFreeList;
	temp.proxyCount = hdr.proxyCount;
	temp.proxyCapacity = hdr.proxyCapacity;
	temp.proxyFreeList = hdr.proxyFreeList;
	temp.dfsOrdered = hdr.dfsOrdered != 0;

	size_t nodesBytes = (size_t)hdr.nodeEnd * sizeof(b3TreeNode);
	size_t parentsBytes = (size_t)hdr.nodeEnd * sizeof(int32_t);
	size_t proxiesBytes = (size_t)hdr.proxyCapacity * sizeof(b3TreeProxy);
	temp.nodes = (b3TreeNode*)b3Alloc(nodesBytes);
	temp.parents = (int32_t*)b3Alloc(parentsBytes);
	temp.proxies = (b3TreeProxy*)b3Alloc(proxiesBytes);
	if (temp.nodes == NULL || temp.parents == NULL || temp.proxies == NULL) {
		qc_free_tree_arrays(&temp);
		return false;
	}
	const uint8_t* src = bytes + sizeof(hdr);
	memcpy(temp.nodes, src, nodesBytes);
	src += nodesBytes;
	memcpy(temp.parents, src, parentsBytes);
	src += parentsBytes;
	memcpy(temp.proxies, src, proxiesBytes);

	// Empty nodes carry inverted infinite bounds, so the scale has to skip them.
	for (int32_t i = 0; i < hdr.nodeEnd; ++i) {
		b3TreeNode* node = temp.nodes + i;
		if (b3IsEmptyNode(node)) continue;
		node->aabb.lowerBound = b3MulSV(scale, node->aabb.lowerBound);
		node->aabb.upperBound = b3MulSV(scale, node->aabb.upperBound);
		if (!b3IsSaneAABB(node->aabb)) {
			qc_free_tree_arrays(&temp);
			return false;
		}
	}

	if (!qc_validate_tree_struct(&temp, false)) {
		qc_free_tree_arrays(&temp);
		return false;
	}

	if (!ensure_tree_slot(slot)) {
		qc_free_tree_arrays(&temp);
		return false;
	}
	b3DynamicTree* owned = (b3DynamicTree*)malloc(sizeof(b3DynamicTree));
	if (owned == NULL) {
		qc_free_tree_arrays(&temp);
		return false;
	}
	box3d_tree_free_at(slot);
	*owned = temp;
	g_tree_slots[slot] = owned;
	return true;
}

// ---------------------------------------------------------------------------
// Standalone Geometry Mass & AABB (box3d/collision.h)
// ---------------------------------------------------------------------------

void box3d_compute_sphere_mass(float cx, float cy, float cz, float radius, float density, box3d_mass_data* out) {
	b3Sphere s = { .center = { cx, cy, cz }, .radius = radius };
	b3MassData md = b3ComputeSphereMass(&s, density);
	memcpy(out, &md, sizeof(*out));
}

void box3d_compute_capsule_mass(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius, float density, box3d_mass_data* out) {
	b3Capsule c = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = radius };
	b3MassData md = b3ComputeCapsuleMass(&c, density);
	memcpy(out, &md, sizeof(*out));
}

bool box3d_compute_hull_mass(int32_t hullSlot, float density, box3d_mass_data* out) {
	const b3HullData* h = box3d_get_hull_slot(hullSlot);
	if (h == NULL || out == NULL) return false;
	b3MassData md = b3ComputeHullMass(h, density);
	memcpy(out, &md, sizeof(*out));
	return true;
}

void box3d_compute_sphere_aabb(float cx, float cy, float cz, float radius, const box3d_local_transform* xf, box3d_aabb* out) {
	b3Sphere s = { .center = { cx, cy, cz }, .radius = radius };
	b3AABB b = b3ComputeSphereAABB(&s, qc_to_local_xf(xf));
	memcpy(out, &b, sizeof(*out));
}

void box3d_compute_capsule_aabb(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius, const box3d_local_transform* xf, box3d_aabb* out) {
	b3Capsule c = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = radius };
	b3AABB b = b3ComputeCapsuleAABB(&c, qc_to_local_xf(xf));
	memcpy(out, &b, sizeof(*out));
}

bool box3d_compute_hull_aabb(int32_t hullSlot, const box3d_local_transform* xf, box3d_aabb* out) {
	const b3HullData* h = box3d_get_hull_slot(hullSlot);
	if (h == NULL || xf == NULL || out == NULL) return false;
	b3AABB b = b3ComputeHullAABB(h, qc_to_local_xf(xf));
	memcpy(out, &b, sizeof(*out));
	return true;
}

bool box3d_compute_mesh_aabb(int32_t meshSlot, const box3d_local_transform* xf, float sx, float sy, float sz, box3d_aabb* out) {
	const b3MeshData* m = box3d_get_mesh_slot(meshSlot);
	if (m == NULL || xf == NULL || out == NULL) return false;
	b3AABB b = b3ComputeMeshAABB(m, qc_to_local_xf(xf), (b3Vec3){ sx, sy, sz });
	memcpy(out, &b, sizeof(*out));
	return true;
}

bool box3d_compute_hf_aabb(int32_t hfSlot, const box3d_local_transform* xf, box3d_aabb* out) {
	const b3HeightFieldData* hf = box3d_get_hf_slot(hfSlot);
	if (hf == NULL || xf == NULL || out == NULL) return false;
	b3AABB b = b3ComputeHeightFieldAABB(hf, qc_to_local_xf(xf));
	memcpy(out, &b, sizeof(*out));
	return true;
}

bool box3d_compute_compound_aabb(int32_t compoundSlot, const box3d_local_transform* xf, box3d_aabb* out) {
	const b3CompoundData* c = box3d_get_compound_slot(compoundSlot);
	if (c == NULL || xf == NULL || out == NULL) return false;
	b3AABB b = b3ComputeCompoundAABB(c, qc_to_local_xf(xf));
	memcpy(out, &b, sizeof(*out));
	return true;
}

// ---------------------------------------------------------------------------
// Standalone Local Overlap, RayCast, & ShapeCast (box3d/collision.h)
// ---------------------------------------------------------------------------

bool box3d_is_valid_ray(float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	return b3IsValidRay(&in);
}

bool box3d_overlap_sphere(float cx, float cy, float cz, float r, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius) {
	b3Sphere s = { .center = { cx, cy, cz }, .radius = r };
	b3ShapeProxy p = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius };
	return b3OverlapSphere(&s, qc_to_local_xf(xf), &p);
}

bool box3d_overlap_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius) {
	b3Capsule c = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = r };
	b3ShapeProxy p = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius };
	return b3OverlapCapsule(&c, qc_to_local_xf(xf), &p);
}

bool box3d_overlap_hull(int32_t hullSlot, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, bool* outOverlaps) {
	const b3HullData* h = box3d_get_hull_slot(hullSlot);
	if (h == NULL || xf == NULL || outOverlaps == NULL) return false;
	b3ShapeProxy p = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius };
	*outOverlaps = b3OverlapHull(h, qc_to_local_xf(xf), &p);
	return true;
}

bool box3d_overlap_mesh(int32_t meshSlot, float sx, float sy, float sz, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, bool* outOverlaps) {
	const b3MeshData* md = box3d_get_mesh_slot(meshSlot);
	if (md == NULL || xf == NULL || outOverlaps == NULL) return false;
	b3Mesh m = { .data = md, .scale = { sx, sy, sz } };
	b3ShapeProxy p = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius };
	*outOverlaps = b3OverlapMesh(&m, qc_to_local_xf(xf), &p);
	return true;
}

bool box3d_overlap_hf(int32_t hfSlot, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, bool* outOverlaps) {
	const b3HeightFieldData* hf = box3d_get_hf_slot(hfSlot);
	if (hf == NULL || xf == NULL || outOverlaps == NULL) return false;
	b3ShapeProxy p = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius };
	*outOverlaps = b3OverlapHeightField(hf, qc_to_local_xf(xf), &p);
	return true;
}

bool box3d_overlap_compound(int32_t compoundSlot, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, bool* outOverlaps) {
	const b3CompoundData* c = box3d_get_compound_slot(compoundSlot);
	if (c == NULL || xf == NULL || outOverlaps == NULL) return false;
	b3ShapeProxy p = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius };
	*outOverlaps = b3OverlapCompound(c, qc_to_local_xf(xf), &p);
	return true;
}

void box3d_ray_cast_sphere(float cx, float cy, float cz, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out) {
	b3Sphere s = { .center = { cx, cy, cz }, .radius = r };
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	qc_fill_cast_output(b3RayCastSphere(&s, &in), out);
}

void box3d_ray_cast_hollow_sphere(float cx, float cy, float cz, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out) {
	b3Sphere s = { .center = { cx, cy, cz }, .radius = r };
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	qc_fill_cast_output(b3RayCastHollowSphere(&s, &in), out);
}

void box3d_ray_cast_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out) {
	b3Capsule c = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = r };
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	qc_fill_cast_output(b3RayCastCapsule(&c, &in), out);
}

bool box3d_ray_cast_hull(int32_t hullSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out) {
	const b3HullData* h = box3d_get_hull_slot(hullSlot);
	if (h == NULL || out == NULL) return false;
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	qc_fill_cast_output(b3RayCastHull(h, &in), out);
	return true;
}

bool box3d_ray_cast_mesh(int32_t meshSlot, float sx, float sy, float sz, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out) {
	const b3MeshData* md = box3d_get_mesh_slot(meshSlot);
	if (md == NULL || out == NULL) return false;
	b3Mesh m = { .data = md, .scale = { sx, sy, sz } };
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	qc_fill_cast_output(b3RayCastMesh(&m, &in), out);
	return true;
}

bool box3d_ray_cast_hf(int32_t hfSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out) {
	const b3HeightFieldData* hf = box3d_get_hf_slot(hfSlot);
	if (hf == NULL || out == NULL) return false;
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	qc_fill_cast_output(b3RayCastHeightField(hf, &in), out);
	return true;
}

bool box3d_ray_cast_compound(int32_t compoundSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out) {
	const b3CompoundData* c = box3d_get_compound_slot(compoundSlot);
	if (c == NULL || out == NULL) return false;
	b3RayCastInput in = { .origin = { ox, oy, oz }, .translation = { tx, ty, tz }, .maxFraction = maxFraction };
	qc_fill_cast_output(b3RayCastCompound(c, &in), out);
	return true;
}

void box3d_shape_cast_sphere(float cx, float cy, float cz, float r, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out) {
	b3Sphere s = { .center = { cx, cy, cz }, .radius = r };
	b3ShapeCastInput in = {
		.proxy = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius },
		.translation = { tx, ty, tz },
		.maxFraction = maxFraction,
		.canEncroach = canEncroach,
	};
	qc_fill_cast_output(b3ShapeCastSphere(&s, &in), out);
}

void box3d_shape_cast_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out) {
	b3Capsule c = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = r };
	b3ShapeCastInput in = {
		.proxy = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius },
		.translation = { tx, ty, tz },
		.maxFraction = maxFraction,
		.canEncroach = canEncroach,
	};
	qc_fill_cast_output(b3ShapeCastCapsule(&c, &in), out);
}

bool box3d_shape_cast_hull(int32_t hullSlot, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out) {
	const b3HullData* h = box3d_get_hull_slot(hullSlot);
	if (h == NULL || out == NULL) return false;
	b3ShapeCastInput in = {
		.proxy = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius },
		.translation = { tx, ty, tz },
		.maxFraction = maxFraction,
		.canEncroach = canEncroach,
	};
	qc_fill_cast_output(b3ShapeCastHull(h, &in), out);
	return true;
}

bool box3d_shape_cast_mesh(int32_t meshSlot, float sx, float sy, float sz, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out) {
	const b3MeshData* md = box3d_get_mesh_slot(meshSlot);
	if (md == NULL || out == NULL) return false;
	b3Mesh m = { .data = md, .scale = { sx, sy, sz } };
	b3ShapeCastInput in = {
		.proxy = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius },
		.translation = { tx, ty, tz },
		.maxFraction = maxFraction,
		.canEncroach = canEncroach,
	};
	qc_fill_cast_output(b3ShapeCastMesh(&m, &in), out);
	return true;
}

bool box3d_shape_cast_hf(int32_t hfSlot, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out) {
	const b3HeightFieldData* hf = box3d_get_hf_slot(hfSlot);
	if (hf == NULL || out == NULL) return false;
	b3ShapeCastInput in = {
		.proxy = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius },
		.translation = { tx, ty, tz },
		.maxFraction = maxFraction,
		.canEncroach = canEncroach,
	};
	qc_fill_cast_output(b3ShapeCastHeightField(hf, &in), out);
	return true;
}

bool box3d_shape_cast_compound(int32_t compoundSlot, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out) {
	const b3CompoundData* c = box3d_get_compound_slot(compoundSlot);
	if (c == NULL || out == NULL) return false;
	b3ShapeCastInput in = {
		.proxy = { .points = (const b3Vec3*)pts, .count = (int)ptCount, .radius = proxyRadius },
		.translation = { tx, ty, tz },
		.maxFraction = maxFraction,
		.canEncroach = canEncroach,
	};
	qc_fill_cast_output(b3ShapeCastCompound(c, &in), out);
	return true;
}

// ---------------------------------------------------------------------------
// Pairwise GJK Distance, ShapeCast, Sweep, & TimeOfImpact
// ---------------------------------------------------------------------------

static b3SimplexCache qc_sanitize_simplex_cache(const box3d_simplex_cache* in, int countA, int countB) {
	b3SimplexCache c = { 0 };
	if (in == NULL || !isfinite(in->metric) || in->count > 4 || countA <= 0 || countB <= 0) {
		return c;
	}
	for (uint16_t i = 0; i < in->count; ++i) {
		if ((int)in->indexA[i] >= countA || (int)in->indexB[i] >= countB) {
			return c;
		}
	}
	c.metric = in->metric;
	c.count = in->count;
	for (int i = 0; i < 4; ++i) {
		c.indexA[i] = in->indexA[i];
		c.indexB[i] = in->indexB[i];
	}
	return c;
}

static void qc_write_back_simplex_cache(b3SimplexCache src, box3d_simplex_cache* dst) {
	if (dst == NULL) return;
	dst->metric = src.metric;
	dst->count = src.count;
	for (int i = 0; i < 4; ++i) {
		dst->indexA[i] = src.indexA[i];
		dst->indexB[i] = src.indexB[i];
	}
	dst->pad = 0;
}

void box3d_shape_distance(
	const box3d_vec3* ptsA, int32_t countA, float radiusA,
	const box3d_vec3* ptsB, int32_t countB, float radiusB,
	const box3d_local_transform* xfBtoA, bool useRadii,
	box3d_simplex_cache* inoutCache,
	box3d_simplex* outSimplexes, int32_t simplexCap,
	box3d_distance_output* out
) {
	_Static_assert(sizeof(b3Simplex) == sizeof(box3d_simplex), "b3Simplex size mismatch");
	b3DistanceInput in = {
		.proxyA = { .points = (const b3Vec3*)ptsA, .count = (int)countA, .radius = radiusA },
		.proxyB = { .points = (const b3Vec3*)ptsB, .count = (int)countB, .radius = radiusB },
		.transform = qc_to_local_xf(xfBtoA),
		.useRadii = useRadii,
	};
	b3SimplexCache cache = qc_sanitize_simplex_cache(inoutCache, (int)countA, (int)countB);
	b3DistanceOutput res = b3ShapeDistance(&in, &cache, (b3Simplex*)outSimplexes, (int)simplexCap);
	qc_write_back_simplex_cache(cache, inoutCache);
	out->pointA = (box3d_vec3){ res.pointA.x, res.pointA.y, res.pointA.z };
	out->pointB = (box3d_vec3){ res.pointB.x, res.pointB.y, res.pointB.z };
	out->normal = (box3d_vec3){ res.normal.x, res.normal.y, res.normal.z };
	out->distance = res.distance;
	out->iterations = (int32_t)res.iterations;
	out->simplexCount = (int32_t)res.simplexCount;
}

void box3d_shape_cast_pair(
	const box3d_vec3* ptsA, int32_t countA, float radiusA,
	const box3d_vec3* ptsB, int32_t countB, float radiusB,
	const box3d_local_transform* xfBtoA,
	float tx, float ty, float tz, float maxFraction, bool canEncroach,
	box3d_cast_output* out
) {
	b3ShapeCastPairInput in = {
		.proxyA = { .points = (const b3Vec3*)ptsA, .count = (int)countA, .radius = radiusA },
		.proxyB = { .points = (const b3Vec3*)ptsB, .count = (int)countB, .radius = radiusB },
		.transform = qc_to_local_xf(xfBtoA),
		.translationB = { tx, ty, tz },
		.maxFraction = maxFraction,
		.canEncroach = canEncroach,
	};
	qc_fill_cast_output(b3ShapeCast(&in), out);
}

static inline b3Sweep qc_to_c_sweep(const box3d_sweep* s) {
	return (b3Sweep){
		.localCenter = { s->localCenter.x, s->localCenter.y, s->localCenter.z },
		.c1 = { s->c1.x, s->c1.y, s->c1.z },
		.c2 = { s->c2.x, s->c2.y, s->c2.z },
		.q1 = { { s->q1x, s->q1y, s->q1z }, s->q1w },
		.q2 = { { s->q2x, s->q2y, s->q2z }, s->q2w },
	};
}

void box3d_get_sweep_transform(const box3d_sweep* sweep, float time, box3d_local_transform* out) {
	b3Sweep cs = qc_to_c_sweep(sweep);
	b3Transform xf = b3GetSweepTransform(&cs, time);
	*out = (box3d_local_transform){
		.px = xf.p.x, .py = xf.p.y, .pz = xf.p.z,
		.qx = xf.q.v.x, .qy = xf.q.v.y, .qz = xf.q.v.z, .qw = xf.q.s,
	};
}

void box3d_time_of_impact(
	const box3d_vec3* ptsA, int32_t countA, float radiusA, const box3d_sweep* sweepA,
	const box3d_vec3* ptsB, int32_t countB, float radiusB, const box3d_sweep* sweepB,
	float maxFraction,
	box3d_toi_output* out
) {
	b3TOIInput in = {
		.proxyA = { .points = (const b3Vec3*)ptsA, .count = (int)countA, .radius = radiusA },
		.proxyB = { .points = (const b3Vec3*)ptsB, .count = (int)countB, .radius = radiusB },
		.sweepA = qc_to_c_sweep(sweepA),
		.sweepB = qc_to_c_sweep(sweepB),
		.maxFraction = maxFraction,
	};
	b3TOIOutput r = b3TimeOfImpact(&in);
	out->state = (int32_t)r.state;
	out->point = (box3d_vec3){ r.point.x, r.point.y, r.point.z };
	out->normal = (box3d_vec3){ r.normal.x, r.normal.y, r.normal.z };
	out->fraction = r.fraction;
	out->distance = r.distance;
	out->distanceIterations = (int32_t)r.distanceIterations;
	out->pushBackIterations = (int32_t)r.pushBackIterations;
	out->rootIterations = (int32_t)r.rootIterations;
	out->usedFallback = r.usedFallback ? 1 : 0;
}

// ---------------------------------------------------------------------------
// Local Narrow-Phase Manifold Collision (box3d/collision.h)
// ---------------------------------------------------------------------------

static b3SATCache qc_sanitize_sat_hulls(const box3d_sat_cache* in, const b3HullData* hA, const b3HullData* hB) {
	b3SATCache zero = { 0 };
	if (in == NULL || !isfinite(in->separation)) return zero;
	b3SATCache c = { .separation = in->separation, .type = in->type, .indexA = in->indexA, .indexB = in->indexB, .hit = in->hit };
	switch (c.type) {
	case 0:
		return zero;
	case 2:
	case 6:
		if ((int)c.indexA >= hA->faceCount) return zero;
		return c;
	case 3:
	case 7:
		if ((int)c.indexB >= hB->faceCount) return zero;
		return c;
	case 4:
	case 8:
		if ((c.indexA & 1) != 0 || (int)c.indexA >= hA->edgeCount - 1) return zero;
		if ((c.indexB & 1) != 0 || (int)c.indexB >= hB->edgeCount - 1) return zero;
		return c;
	default:
		return zero;
	}
}

// Shape A is the triangle (one face, three edges) and shape B is the hull in b3CollideTriangleAndHull.
static b3SATCache qc_sanitize_sat_tri_hull(const box3d_sat_cache* in, const b3HullData* hB) {
	b3SATCache zero = { 0 };
	if (in == NULL || !isfinite(in->separation)) return zero;
	b3SATCache c = { .separation = in->separation, .type = in->type, .indexA = in->indexA, .indexB = in->indexB, .hit = in->hit };
	switch (c.type) {
	case 0:
		return zero;
	case 1:
		return c;
	case 2:
	case 6:
		if (c.indexA != 0) return zero;
		return c;
	case 3:
	case 7:
		if ((int)c.indexB >= hB->faceCount) return zero;
		return c;
	case 4:
	case 8:
		if (c.indexA >= 3) return zero;
		if ((c.indexB & 1) != 0 || (int)c.indexB >= hB->edgeCount - 1) return zero;
		return c;
	default:
		return zero;
	}
}

static void qc_write_back_sat_cache(b3SATCache src, box3d_sat_cache* dst) {
	if (dst == NULL) return;
	dst->separation = src.separation;
	dst->type = src.type;
	dst->indexA = src.indexA;
	dst->indexB = src.indexB;
	dst->hit = src.hit;
}

static void qc_copy_local_manifold(const b3LocalManifold* m, const b3LocalManifoldPoint* pts, box3d_local_manifold* out) {
	memset(out, 0, sizeof(*out));
	out->normal = (box3d_vec3){ m->normal.x, m->normal.y, m->normal.z };
	out->triangleNormal = (box3d_vec3){ m->triangleNormal.x, m->triangleNormal.y, m->triangleNormal.z };
	int count = m->pointCount;
	if (count < 0) count = 0;
	if (count > 64) count = 64;
	out->pointCount = (int32_t)count;
	out->triangleIndex = (int32_t)m->triangleIndex;
	out->feature = (int32_t)m->feature;
	for (int i = 0; i < count; ++i) {
		const b3LocalManifoldPoint* src = pts + i;
		box3d_local_manifold_point* dst = out->points + i;
		dst->point = (box3d_vec3){ src->point.x, src->point.y, src->point.z };
		dst->separation = src->separation;
		dst->owner1 = src->pair.owner1;
		dst->index1 = src->pair.index1;
		dst->owner2 = src->pair.owner2;
		dst->index2 = src->pair.index2;
		dst->triangleIndex = (int32_t)src->triangleIndex;
		dst->triangleFeature = (int32_t)src->triangleFeature;
		dst->meshFlags = src->meshFlags;
	}
}

void box3d_collide_spheres(
	float ax, float ay, float az, float ar,
	float bx, float by, float bz, float br,
	const box3d_local_transform* xfBtoA,
	box3d_local_manifold* out
) {
	b3Sphere sA = { .center = { ax, ay, az }, .radius = ar };
	b3Sphere sB = { .center = { bx, by, bz }, .radius = br };
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3CollideSpheres(&m, 64, &sA, &sB, qc_to_local_xf(xfBtoA));
	qc_copy_local_manifold(&m, pts, out);
}

void box3d_collide_capsule_and_sphere(
	float a1x, float a1y, float a1z, float a2x, float a2y, float a2z, float ar,
	float bx, float by, float bz, float br,
	const box3d_local_transform* xfBtoA,
	box3d_local_manifold* out
) {
	b3Capsule cA = { .center1 = { a1x, a1y, a1z }, .center2 = { a2x, a2y, a2z }, .radius = ar };
	b3Sphere sB = { .center = { bx, by, bz }, .radius = br };
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3CollideCapsuleAndSphere(&m, 64, &cA, &sB, qc_to_local_xf(xfBtoA));
	qc_copy_local_manifold(&m, pts, out);
}

bool box3d_collide_hull_and_sphere(
	int32_t hullSlotA,
	float bx, float by, float bz, float br,
	const box3d_local_transform* xfBtoA,
	box3d_simplex_cache* inoutCache,
	box3d_local_manifold* out
) {
	const b3HullData* hA = box3d_get_hull_slot(hullSlotA);
	if (hA == NULL || xfBtoA == NULL || out == NULL) return false;
	b3Sphere sB = { .center = { bx, by, bz }, .radius = br };
	b3SimplexCache cache = qc_sanitize_simplex_cache(inoutCache, hA->vertexCount, 1);
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3CollideHullAndSphere(&m, 64, hA, &sB, qc_to_local_xf(xfBtoA), &cache);
	qc_write_back_simplex_cache(cache, inoutCache);
	qc_copy_local_manifold(&m, pts, out);
	return true;
}

void box3d_collide_capsules(
	float a1x, float a1y, float a1z, float a2x, float a2y, float a2z, float ar,
	float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br,
	const box3d_local_transform* xfBtoA,
	box3d_local_manifold* out
) {
	b3Capsule cA = { .center1 = { a1x, a1y, a1z }, .center2 = { a2x, a2y, a2z }, .radius = ar };
	b3Capsule cB = { .center1 = { b1x, b1y, b1z }, .center2 = { b2x, b2y, b2z }, .radius = br };
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3CollideCapsules(&m, 64, &cA, &cB, qc_to_local_xf(xfBtoA));
	qc_copy_local_manifold(&m, pts, out);
}

bool box3d_collide_hull_and_capsule(
	int32_t hullSlotA,
	float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br,
	const box3d_local_transform* xfBtoA,
	box3d_simplex_cache* inoutCache,
	box3d_local_manifold* out
) {
	const b3HullData* hA = box3d_get_hull_slot(hullSlotA);
	if (hA == NULL || xfBtoA == NULL || out == NULL) return false;
	b3Capsule cB = { .center1 = { b1x, b1y, b1z }, .center2 = { b2x, b2y, b2z }, .radius = br };
	b3SimplexCache cache = qc_sanitize_simplex_cache(inoutCache, hA->vertexCount, 2);
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3CollideHullAndCapsule(&m, 64, hA, &cB, qc_to_local_xf(xfBtoA), &cache);
	qc_write_back_simplex_cache(cache, inoutCache);
	qc_copy_local_manifold(&m, pts, out);
	return true;
}

bool box3d_collide_hulls(
	int32_t hullSlotA, int32_t hullSlotB,
	const box3d_local_transform* xfBtoA,
	box3d_sat_cache* inoutCache,
	box3d_local_manifold* out
) {
	const b3HullData* hA = box3d_get_hull_slot(hullSlotA);
	const b3HullData* hB = box3d_get_hull_slot(hullSlotB);
	if (hA == NULL || hB == NULL || xfBtoA == NULL || out == NULL) return false;
	b3SATCache cache = qc_sanitize_sat_hulls(inoutCache, hA, hB);
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3CollideHulls(&m, 64, hA, hB, qc_to_local_xf(xfBtoA), &cache);
	qc_write_back_sat_cache(cache, inoutCache);
	qc_copy_local_manifold(&m, pts, out);
	return true;
}

void box3d_collide_triangle_and_sphere(
	const box3d_vec3 triA[3],
	float bx, float by, float bz, float br,
	box3d_local_manifold* out
) {
	b3Sphere sB = { .center = { bx, by, bz }, .radius = br };
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3CollideTriangleAndSphere(&m, 64, (const b3Vec3*)triA, &sB);
	qc_copy_local_manifold(&m, pts, out);
}

void box3d_collide_triangle_and_capsule(
	const box3d_vec3 triA[3],
	float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br,
	box3d_simplex_cache* inoutCache,
	box3d_local_manifold* out
) {
	b3Capsule cB = { .center1 = { b1x, b1y, b1z }, .center2 = { b2x, b2y, b2z }, .radius = br };
	// GJK proxies in b3CollideTriangleAndCapsule: proxyA = triangleA (3 points), proxyB = capsuleB (2 points).
	b3SimplexCache cache = qc_sanitize_simplex_cache(inoutCache, 3, 2);
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3CollideTriangleAndCapsule(&m, 64, (const b3Vec3*)triA, &cB, &cache);
	qc_write_back_simplex_cache(cache, inoutCache);
	qc_copy_local_manifold(&m, pts, out);
}

bool box3d_collide_triangle_and_hull(
	const box3d_vec3 triA[3],
	int32_t hullSlotB,
	bool enableSpeculative,
	box3d_sat_cache* inoutCache,
	box3d_local_manifold* out
) {
	const b3HullData* hB = box3d_get_hull_slot(hullSlotB);
	if (hB == NULL || triA == NULL || out == NULL) return false;
	b3SATCache cache = qc_sanitize_sat_tri_hull(inoutCache, hB);
	b3LocalManifoldPoint pts[64] = { 0 };
	b3LocalManifold m = { .points = pts };
	b3Vec3 v1 = { triA[0].x, triA[0].y, triA[0].z };
	b3Vec3 v2 = { triA[1].x, triA[1].y, triA[1].z };
	b3Vec3 v3 = { triA[2].x, triA[2].y, triA[2].z };
	b3CollideTriangleAndHull(&m, 64, v1, v2, v3, hB, &cache, enableSpeculative);
	qc_write_back_sat_cache(cache, inoutCache);
	qc_copy_local_manifold(&m, pts, out);
	return true;
}

// ---------------------------------------------------------------------------
// Mesh-vs-convex manifolds (b3CollideMeshAndHull / b3CollideMeshAndSphere)
// ---------------------------------------------------------------------------

_Static_assert(BOX3D_MAX_MESH_MANIFOLDS == B3_MAX_MANIFOLDS, "BOX3D_MAX_MESH_MANIFOLDS must match B3_MAX_MANIFOLDS");
_Static_assert(B3_MAX_MANIFOLD_POINTS == 4, "box3d_manifold mirrors 4 manifold points");

static void qc_copy_manifold(box3d_manifold* dst, const b3Manifold* src) {
	memset(dst, 0, sizeof(*dst));
	int pc = src->pointCount;
	if (pc < 0) {
		pc = 0;
	} else if (pc > B3_MAX_MANIFOLD_POINTS) {
		pc = B3_MAX_MANIFOLD_POINTS;
	}
	for (int j = 0; j < pc; ++j) {
		const b3ManifoldPoint* sp = &src->points[j];
		box3d_manifold_point* dp = &dst->points[j];
		dp->anchorA = (box3d_vec3){ sp->anchorA.x, sp->anchorA.y, sp->anchorA.z };
		dp->anchorB = (box3d_vec3){ sp->anchorB.x, sp->anchorB.y, sp->anchorB.z };
		dp->separation = sp->separation;
		dp->baseSeparation = sp->baseSeparation;
		dp->normalImpulse = sp->normalImpulse;
		dp->totalNormalImpulse = sp->totalNormalImpulse;
		dp->normalVelocity = sp->normalVelocity;
		dp->featureId = sp->featureId;
		dp->triangleIndex = (int32_t)sp->triangleIndex;
		dp->persisted = sp->persisted ? 1u : 0u;
		dp->triangleFeature = sp->triangleFeature;
		dp->meshFlags = sp->meshFlags;
	}
	dst->normal = (box3d_vec3){ src->normal.x, src->normal.y, src->normal.z };
	dst->twistImpulse = src->twistImpulse;
	dst->frictionImpulse = (box3d_vec3){ src->frictionImpulse.x, src->frictionImpulse.y, src->frictionImpulse.z };
	dst->rollingImpulse = (box3d_vec3){ src->rollingImpulse.x, src->rollingImpulse.y, src->rollingImpulse.z };
	dst->pointCount = (int32_t)pc;
}

static int32_t qc_clamp_mesh_manifold_capacity(int32_t capacity) {
	return capacity > BOX3D_MAX_MESH_MANIFOLDS ? BOX3D_MAX_MESH_MANIFOLDS : capacity;
}

int32_t box3d_collide_mesh_and_hull(
	int32_t meshSlotA, float sx, float sy, float sz,
	int32_t hullSlotB,
	const box3d_local_transform* xfBtoA,
	bool enableSpeculative, bool handleGhosts,
	box3d_manifold* outManifolds, int32_t capacity
) {
	const b3MeshData* md = box3d_get_mesh_slot(meshSlotA);
	const b3HullData* hB = box3d_get_hull_slot(hullSlotB);
	if (md == NULL || hB == NULL || xfBtoA == NULL || capacity < 0) return -1;
	if (capacity == 0 || outManifolds == NULL) return 0;
	capacity = qc_clamp_mesh_manifold_capacity(capacity);
	b3Mesh mesh = { .data = md, .scale = { sx, sy, sz } };
	b3Manifold manifolds[BOX3D_MAX_MESH_MANIFOLDS];
	int n = b3CollideMeshAndHull(manifolds, (int)capacity, &mesh, hB, qc_to_local_xf(xfBtoA), enableSpeculative, handleGhosts);
	if (n < 0) n = 0;
	if (n > capacity) n = capacity;
	for (int i = 0; i < n; ++i) {
		qc_copy_manifold(&outManifolds[i], &manifolds[i]);
	}
	return (int32_t)n;
}

int32_t box3d_collide_mesh_and_sphere(
	int32_t meshSlotA, float sx, float sy, float sz,
	float bx, float by, float bz, float br,
	const box3d_local_transform* xfBtoA,
	bool enableSpeculative, bool handleGhosts,
	box3d_manifold* outManifolds, int32_t capacity
) {
	const b3MeshData* md = box3d_get_mesh_slot(meshSlotA);
	if (md == NULL || xfBtoA == NULL || capacity < 0) return -1;
	if (capacity == 0 || outManifolds == NULL) return 0;
	capacity = qc_clamp_mesh_manifold_capacity(capacity);
	b3Mesh mesh = { .data = md, .scale = { sx, sy, sz } };
	b3Sphere sB = { .center = { bx, by, bz }, .radius = br };
	b3Manifold manifolds[BOX3D_MAX_MESH_MANIFOLDS];
	int n = b3CollideMeshAndSphere(manifolds, (int)capacity, &mesh, &sB, qc_to_local_xf(xfBtoA), enableSpeculative, handleGhosts);
	if (n < 0) n = 0;
	if (n > capacity) n = capacity;
	for (int i = 0; i < n; ++i) {
		qc_copy_manifold(&outManifolds[i], &manifolds[i]);
	}
	return (int32_t)n;
}

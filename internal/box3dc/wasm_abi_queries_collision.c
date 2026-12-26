// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

typedef int box3d_wasm_abi_qc_nonempty_tu;

#if defined(__wasi__)

#include "bridge.h"

#include "box3d/constants.h"

#include <stdint.h>
#include <string.h>

// Most proxy points a query export copies onto its stack. Go rejects larger proxies first.
#define QC_MAX_PROXY_POINTS 128
_Static_assert(QC_MAX_PROXY_POINTS == B3_MAX_SHAPE_CAST_POINTS, "QC_MAX_PROXY_POINTS must match B3_MAX_SHAPE_CAST_POINTS");

#define BOX3D_WASM_EXPORT(name) __attribute__((export_name(name)))

// Dedicated 8 KiB transfer buffer for spatial queries, proxies, sweeps, and local manifolds.
// Re-entrant callback queries copy inputs onto the C call stack before invoking Box3D.
static uint8_t g_wasm_qc_buf[8192] __attribute__((aligned(16)));

BOX3D_WASM_EXPORT("box3d_wasm_qc_buf")
uint8_t* box3d_wasm_qc_buf(void) {
	return g_wasm_qc_buf;
}

static inline uint64_t qc_pack_u64(uint32_t hi, uint32_t lo) {
	return ((uint64_t)hi << 32) | (uint64_t)lo;
}

static inline float qc_read_f32(uint32_t off) {
	float v;
	memcpy(&v, g_wasm_qc_buf + off, sizeof(v));
	return v;
}

static inline double qc_read_f64(uint32_t off) {
	double v;
	memcpy(&v, g_wasm_qc_buf + off, sizeof(v));
	return v;
}

static inline int32_t qc_read_i32(uint32_t off) {
	int32_t v;
	memcpy(&v, g_wasm_qc_buf + off, sizeof(v));
	return v;
}

static inline uint64_t qc_read_u64(uint32_t off) {
	uint64_t v;
	memcpy(&v, g_wasm_qc_buf + off, sizeof(v));
	return v;
}

static inline void qc_write_f32(uint32_t off, float v) {
	memcpy(g_wasm_qc_buf + off, &v, sizeof(v));
}

static inline void qc_write_f64(uint32_t off, double v) {
	memcpy(g_wasm_qc_buf + off, &v, sizeof(v));
}

static inline void qc_write_i32(uint32_t off, int32_t v) {
	memcpy(g_wasm_qc_buf + off, &v, sizeof(v));
}

static inline void qc_write_u64(uint32_t off, uint64_t v) {
	memcpy(g_wasm_qc_buf + off, &v, sizeof(v));
}

// Common query-filter staging layout in g_wasm_qc_buf:
//   [0..8]   categoryBits (u64)
//   [8..16]  maskBits     (u64)
//   [16..24] filterId     (u64)
//   [24..152] filterName  (NUL-terminated char[128])
static void qc_read_staged_filter(uint64_t* cat, uint64_t* mask, uint64_t* fid, char outName[128]) {
	*cat = qc_read_u64(0);
	*mask = qc_read_u64(8);
	*fid = qc_read_u64(16);
	memcpy(outName, g_wasm_qc_buf + 24, 128);
	outName[127] = '\0';
}

static box3d_transform qc_read_world_xf(uint32_t off) {
	box3d_transform xf;
	xf.px = (box3d_pos_scalar)qc_read_f64(off + 0);
	xf.py = (box3d_pos_scalar)qc_read_f64(off + 8);
	xf.pz = (box3d_pos_scalar)qc_read_f64(off + 16);
	xf.qx = qc_read_f32(off + 24);
	xf.qy = qc_read_f32(off + 28);
	xf.qz = qc_read_f32(off + 32);
	xf.qw = qc_read_f32(off + 36);
	return xf;
}

// ---------------------------------------------------------------------------
// World & Body Spatial Queries and Mover WASM Exports
// ---------------------------------------------------------------------------

BOX3D_WASM_EXPORT("box3d_wasm_world_cast_ray_closest_ex")
int32_t box3d_wasm_world_cast_ray_closest_ex(
	uint32_t packedWorldId,
	double ox, double oy, double oz,
	float tx, float ty, float tz
) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_ray_result r;
	if (!box3d_world_cast_ray_closest_ex(
		packedWorldId,
		(box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz,
		tx, ty, tz, cat, mask, fid, name, &r
	)) {
		return 0;
	}
	uint64_t packedShape = r.hit ? (((uint64_t)(uint32_t)r.shapeIndex1 << 32) | ((uint64_t)r.shapeWorld0 << 16) | (uint64_t)r.shapeGeneration) : 0;
	qc_write_u64(0, packedShape);
	qc_write_u64(8, r.userMaterialId);
	qc_write_f64(16, (double)r.pointX);
	qc_write_f64(24, (double)r.pointY);
	qc_write_f64(32, (double)r.pointZ);
	qc_write_f32(40, r.normalX);
	qc_write_f32(44, r.normalY);
	qc_write_f32(48, r.normalZ);
	qc_write_f32(52, r.fraction);
	qc_write_i32(56, r.triangleIndex);
	qc_write_i32(60, r.childIndex);
	qc_write_i32(64, r.nodeVisits);
	qc_write_i32(68, r.leafVisits);
	qc_write_i32(72, r.hit ? 1 : 0);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_overlap_aabb")
int32_t box3d_wasm_world_overlap_aabb(uint32_t packedWorldId, int32_t callSlot) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_aabb aabb;
	memcpy(&aabb, g_wasm_qc_buf + 152, sizeof(aabb));
	box3d_tree_stats st = { 0 };
	if (!box3d_world_overlap_aabb(packedWorldId, &aabb, cat, mask, fid, name, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_overlap_shape")
int32_t box3d_wasm_world_overlap_shape(uint32_t packedWorldId, double ox, double oy, double oz, int32_t ptCount, float radius, int32_t callSlot) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf + 152, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_tree_stats st = { 0 };
	if (!box3d_world_overlap_shape(packedWorldId, (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, pts, ptCount, radius, cat, mask, fid, name, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_cast_ray")
int32_t box3d_wasm_world_cast_ray(uint32_t packedWorldId, double ox, double oy, double oz, float tx, float ty, float tz, int32_t callSlot) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_tree_stats st = { 0 };
	if (!box3d_world_cast_ray(packedWorldId, (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, tx, ty, tz, cat, mask, fid, name, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_cast_shape")
int32_t box3d_wasm_world_cast_shape(uint32_t packedWorldId, double ox, double oy, double oz, int32_t ptCount, float radius, float tx, float ty, float tz, int32_t callSlot) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf + 152, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_tree_stats st = { 0 };
	if (!box3d_world_cast_shape(packedWorldId, (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, pts, ptCount, radius, tx, ty, tz, cat, mask, fid, name, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

// Static-body-only variants. Same staging layout as their general counterparts.
BOX3D_WASM_EXPORT("box3d_wasm_world_overlap_aabb_static")
int32_t box3d_wasm_world_overlap_aabb_static(uint32_t packedWorldId, int32_t callSlot) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_aabb aabb;
	memcpy(&aabb, g_wasm_qc_buf + 152, sizeof(aabb));
	box3d_tree_stats st = { 0 };
	if (!box3d_world_overlap_aabb_static(packedWorldId, &aabb, cat, mask, fid, name, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_overlap_shape_static")
int32_t box3d_wasm_world_overlap_shape_static(uint32_t packedWorldId, double ox, double oy, double oz, int32_t ptCount, float radius, int32_t callSlot) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf + 152, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_tree_stats st = { 0 };
	if (!box3d_world_overlap_shape_static(packedWorldId, (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, pts, ptCount, radius, cat, mask, fid, name, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_cast_ray_static")
int32_t box3d_wasm_world_cast_ray_static(uint32_t packedWorldId, double ox, double oy, double oz, float tx, float ty, float tz, int32_t callSlot) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_tree_stats st = { 0 };
	if (!box3d_world_cast_ray_static(packedWorldId, (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, tx, ty, tz, cat, mask, fid, name, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_cast_shape_static")
int32_t box3d_wasm_world_cast_shape_static(uint32_t packedWorldId, double ox, double oy, double oz, int32_t ptCount, float radius, float tx, float ty, float tz, int32_t callSlot) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf + 152, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_tree_stats st = { 0 };
	if (!box3d_world_cast_shape_static(packedWorldId, (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, pts, ptCount, radius, tx, ty, tz, cat, mask, fid, name, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_cast_mover")
int32_t box3d_wasm_world_cast_mover(
	uint32_t packedWorldId,
	double ox, double oy, double oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	float tx, float ty, float tz,
	int32_t callSlot, int32_t hasFilter
) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	float frac = 0.0f;
	if (!box3d_world_cast_mover(
		packedWorldId,
		(box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz,
		c1x, c1y, c1z, c2x, c2y, c2z, radius,
		tx, ty, tz, cat, mask, fid, name,
		callSlot, hasFilter != 0, &frac
	)) {
		return 0;
	}
	qc_write_f32(0, frac);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_collide_mover")
int32_t box3d_wasm_world_collide_mover(
	uint32_t packedWorldId,
	double ox, double oy, double oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	int32_t callSlot
) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	return box3d_world_collide_mover(
		packedWorldId,
		(box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz,
		c1x, c1y, c1z, c2x, c2y, c2z, radius,
		cat, mask, fid, name, callSlot
	) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_cast_ray")
int32_t box3d_wasm_body_cast_ray(uint32_t hi, uint32_t lo, double ox, double oy, double oz, float tx, float ty, float tz, float maxFraction) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_transform bxf = qc_read_world_xf(152);
	box3d_body_cast_result res;
	if (!box3d_body_cast_ray(qc_pack_u64(hi, lo), (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, tx, ty, tz, cat, mask, fid, name, maxFraction, &bxf, &res)) return 0;
	memcpy(g_wasm_qc_buf, &res, sizeof(res));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_cast_shape")
int32_t box3d_wasm_body_cast_shape(uint32_t hi, uint32_t lo, double ox, double oy, double oz, int32_t ptCount, float radius, float tx, float ty, float tz, float maxFraction, int32_t canEncroach) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_transform bxf = qc_read_world_xf(152);
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf + 192, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_body_cast_result res;
	if (!box3d_body_cast_shape(qc_pack_u64(hi, lo), (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, pts, ptCount, radius, tx, ty, tz, cat, mask, fid, name, maxFraction, canEncroach != 0, &bxf, &res)) return 0;
	memcpy(g_wasm_qc_buf, &res, sizeof(res));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_overlap_shape")
int32_t box3d_wasm_body_overlap_shape(uint32_t hi, uint32_t lo, double ox, double oy, double oz, int32_t ptCount, float radius) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return -1;
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_transform bxf = qc_read_world_xf(152);
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf + 192, (size_t)ptCount * sizeof(box3d_vec3));
	bool ov = false;
	if (!box3d_body_overlap_shape(qc_pack_u64(hi, lo), (box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz, pts, ptCount, radius, cat, mask, fid, name, &bxf, &ov)) return -1;
	return ov ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_collide_mover")
int32_t box3d_wasm_body_collide_mover(
	uint32_t hi, uint32_t lo,
	double ox, double oy, double oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	box3d_body_plane_result* outPlanes, int32_t planeCapacity
) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_transform bxf = qc_read_world_xf(152);
	return box3d_body_collide_mover(
		qc_pack_u64(hi, lo),
		(box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz,
		c1x, c1y, c1z, c2x, c2y, c2z, radius,
		cat, mask, fid, name, &bxf, outPlanes, planeCapacity
	);
}

// Body transforms are staged at g_wasm_qc_buf[152..192] (start) and [192..232] (end); the
// box3d_body_toi_result is written to [0..48].
BOX3D_WASM_EXPORT("box3d_wasm_body_time_of_impact_mover")
int32_t box3d_wasm_body_time_of_impact_mover(
	uint32_t hi, uint32_t lo,
	double ox, double oy, double oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	float tx, float ty, float tz
) {
	uint64_t cat, mask, fid;
	char name[128];
	qc_read_staged_filter(&cat, &mask, &fid, name);
	box3d_transform bxf1 = qc_read_world_xf(152);
	box3d_transform bxf2 = qc_read_world_xf(192);
	box3d_body_toi_result res;
	if (!box3d_body_time_of_impact_mover(
		qc_pack_u64(hi, lo),
		(box3d_pos_scalar)ox, (box3d_pos_scalar)oy, (box3d_pos_scalar)oz,
		c1x, c1y, c1z, c2x, c2y, c2z, radius,
		tx, ty, tz,
		cat, mask, fid, name, &bxf1, &bxf2, &res
	)) {
		return 0;
	}
	memcpy(g_wasm_qc_buf, &res, sizeof(res));
	return 1;
}

// ---------------------------------------------------------------------------
// Standalone DynamicTree WASM Exports
// ---------------------------------------------------------------------------

BOX3D_WASM_EXPORT("box3d_wasm_tree_create_at")
int32_t box3d_wasm_tree_create_at(int32_t slot, int32_t proxyCapacity) {
	return box3d_tree_create_at(slot, proxyCapacity) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_free_at")
void box3d_wasm_tree_free_at(int32_t slot) {
	box3d_tree_free_at(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_create_proxy")
int32_t box3d_wasm_tree_create_proxy(int32_t slot, uint32_t catHi, uint32_t catLo, uint32_t udHi, uint32_t udLo) {
	box3d_aabb b;
	memcpy(&b, g_wasm_qc_buf, sizeof(b));
	return box3d_tree_create_proxy(slot, &b, qc_pack_u64(catHi, catLo), qc_pack_u64(udHi, udLo));
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_destroy_proxy")
int32_t box3d_wasm_tree_destroy_proxy(int32_t slot, int32_t proxyId) {
	return box3d_tree_destroy_proxy(slot, proxyId) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_move_proxy")
int32_t box3d_wasm_tree_move_proxy(int32_t slot, int32_t proxyId) {
	box3d_aabb b;
	memcpy(&b, g_wasm_qc_buf, sizeof(b));
	return box3d_tree_move_proxy(slot, proxyId, &b) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_enlarge_proxy")
int32_t box3d_wasm_tree_enlarge_proxy(int32_t slot, int32_t proxyId) {
	box3d_aabb b;
	memcpy(&b, g_wasm_qc_buf, sizeof(b));
	return box3d_tree_enlarge_proxy(slot, proxyId, &b) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_set_category_bits")
int32_t box3d_wasm_tree_set_category_bits(int32_t slot, int32_t proxyId, uint32_t hi, uint32_t lo) {
	return box3d_tree_set_category_bits(slot, proxyId, qc_pack_u64(hi, lo)) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_get_category_bits")
int32_t box3d_wasm_tree_get_category_bits(int32_t slot, int32_t proxyId) {
	uint64_t out = 0;
	if (!box3d_tree_get_category_bits(slot, proxyId, &out)) return 0;
	qc_write_u64(0, out);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_get_user_data")
int32_t box3d_wasm_tree_get_user_data(int32_t slot, int32_t proxyId) {
	uint64_t out = 0;
	if (!box3d_tree_get_user_data(slot, proxyId, &out)) return 0;
	qc_write_u64(0, out);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_get_aabb")
int32_t box3d_wasm_tree_get_aabb(int32_t slot, int32_t proxyId) {
	box3d_aabb out;
	if (!box3d_tree_get_aabb(slot, proxyId, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_query")
int32_t box3d_wasm_tree_query(int32_t slot, uint32_t maskHi, uint32_t maskLo, int32_t requireAll, int32_t callSlot) {
	box3d_aabb b;
	memcpy(&b, g_wasm_qc_buf, sizeof(b));
	box3d_tree_stats st = { 0 };
	if (!box3d_tree_query(slot, &b, qc_pack_u64(maskHi, maskLo), requireAll != 0, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_query_closest")
int32_t box3d_wasm_tree_query_closest(int32_t slot, float px, float py, float pz, uint32_t maskHi, uint32_t maskLo, int32_t requireAll, int32_t callSlot, float minDistSqr) {
	float d = minDistSqr;
	box3d_tree_stats st = { 0 };
	if (!box3d_tree_query_closest(slot, px, py, pz, qc_pack_u64(maskHi, maskLo), requireAll != 0, callSlot, &d, &st)) return 0;
	qc_write_f32(0, d);
	memcpy(g_wasm_qc_buf + 4, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_ray_cast")
int32_t box3d_wasm_tree_ray_cast(int32_t slot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, uint32_t maskHi, uint32_t maskLo, int32_t requireAll, int32_t callSlot) {
	box3d_tree_stats st = { 0 };
	if (!box3d_tree_ray_cast(slot, ox, oy, oz, tx, ty, tz, maxFraction, qc_pack_u64(maskHi, maskLo), requireAll != 0, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_box_cast")
int32_t box3d_wasm_tree_box_cast(int32_t slot, float tx, float ty, float tz, float maxFraction, uint32_t maskHi, uint32_t maskLo, int32_t requireAll, int32_t callSlot) {
	box3d_aabb box;
	memcpy(&box, g_wasm_qc_buf, sizeof(box));
	box3d_tree_stats st = { 0 };
	if (!box3d_tree_box_cast(slot, &box, tx, ty, tz, maxFraction, qc_pack_u64(maskHi, maskLo), requireAll != 0, callSlot, &st)) return 0;
	memcpy(g_wasm_qc_buf, &st, sizeof(st));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_rebuild")
int32_t box3d_wasm_tree_rebuild(int32_t slot, int32_t fullBuild) {
	return box3d_tree_rebuild(slot, fullBuild != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_get_info")
int32_t box3d_wasm_tree_get_info(int32_t slot) {
	box3d_tree_info info;
	if (!box3d_tree_get_info(slot, &info)) return 0;
	memcpy(g_wasm_qc_buf, &info, sizeof(info));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_validate")
int32_t box3d_wasm_tree_validate(int32_t slot, int32_t requireNoMoved) {
	return box3d_tree_validate(slot, requireNoMoved != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_read_bytes")
int32_t box3d_wasm_tree_read_bytes(int32_t slot, uint8_t* outBytes, int32_t capacity) {
	return box3d_tree_read_bytes(slot, outBytes, capacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_tree_load_bytes_at")
int32_t box3d_wasm_tree_load_bytes_at(int32_t slot, const uint8_t* bytes, int32_t byteCount, float scale) {
	return box3d_tree_load_bytes_at(slot, bytes, byteCount, scale) ? 1 : 0;
}

// ---------------------------------------------------------------------------
// Standalone Geometry Mass, AABB, Overlap, RayCast, ShapeCast, GJK, TOI, Collide*
// ---------------------------------------------------------------------------

BOX3D_WASM_EXPORT("box3d_wasm_compute_sphere_mass")
void box3d_wasm_compute_sphere_mass(float cx, float cy, float cz, float radius, float density) {
	box3d_mass_data out;
	box3d_compute_sphere_mass(cx, cy, cz, radius, density, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_compute_capsule_mass")
void box3d_wasm_compute_capsule_mass(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius, float density) {
	box3d_mass_data out;
	box3d_compute_capsule_mass(c1x, c1y, c1z, c2x, c2y, c2z, radius, density, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_compute_hull_mass")
int32_t box3d_wasm_compute_hull_mass(int32_t hullSlot, float density) {
	box3d_mass_data out;
	if (!box3d_compute_hull_mass(hullSlot, density, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compute_sphere_aabb")
void box3d_wasm_compute_sphere_aabb(float cx, float cy, float cz, float radius) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	box3d_aabb out;
	box3d_compute_sphere_aabb(cx, cy, cz, radius, &xf, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_compute_capsule_aabb")
void box3d_wasm_compute_capsule_aabb(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	box3d_aabb out;
	box3d_compute_capsule_aabb(c1x, c1y, c1z, c2x, c2y, c2z, radius, &xf, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_compute_hull_aabb")
int32_t box3d_wasm_compute_hull_aabb(int32_t hullSlot) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	box3d_aabb out;
	if (!box3d_compute_hull_aabb(hullSlot, &xf, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compute_mesh_aabb")
int32_t box3d_wasm_compute_mesh_aabb(int32_t meshSlot, float sx, float sy, float sz) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	box3d_aabb out;
	if (!box3d_compute_mesh_aabb(meshSlot, &xf, sx, sy, sz, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compute_hf_aabb")
int32_t box3d_wasm_compute_hf_aabb(int32_t hfSlot) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	box3d_aabb out;
	if (!box3d_compute_hf_aabb(hfSlot, &xf, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compute_compound_aabb")
int32_t box3d_wasm_compute_compound_aabb(int32_t compoundSlot) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	box3d_aabb out;
	if (!box3d_compute_compound_aabb(compoundSlot, &xf, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_is_valid_ray")
int32_t box3d_wasm_is_valid_ray(float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	return box3d_is_valid_ray(ox, oy, oz, tx, ty, tz, maxFraction) ? 1 : 0;
}

// For local overlaps, g_wasm_qc_buf[0..28] holds xf and g_wasm_qc_buf[32..] holds proxy points (up to 64).
BOX3D_WASM_EXPORT("box3d_wasm_overlap_sphere")
int32_t box3d_wasm_overlap_sphere(float cx, float cy, float cz, float r, int32_t ptCount, float proxyRadius) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	return box3d_overlap_sphere(cx, cy, cz, r, &xf, (const box3d_vec3*)(g_wasm_qc_buf + 32), ptCount, proxyRadius) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_overlap_capsule")
int32_t box3d_wasm_overlap_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, int32_t ptCount, float proxyRadius) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	return box3d_overlap_capsule(c1x, c1y, c1z, c2x, c2y, c2z, r, &xf, (const box3d_vec3*)(g_wasm_qc_buf + 32), ptCount, proxyRadius) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_overlap_hull")
int32_t box3d_wasm_overlap_hull(int32_t hullSlot, int32_t ptCount, float proxyRadius) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	bool ov = false;
	if (!box3d_overlap_hull(hullSlot, &xf, (const box3d_vec3*)(g_wasm_qc_buf + 32), ptCount, proxyRadius, &ov)) return -1;
	return ov ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_overlap_mesh")
int32_t box3d_wasm_overlap_mesh(int32_t meshSlot, float sx, float sy, float sz, int32_t ptCount, float proxyRadius) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	bool ov = false;
	if (!box3d_overlap_mesh(meshSlot, sx, sy, sz, &xf, (const box3d_vec3*)(g_wasm_qc_buf + 32), ptCount, proxyRadius, &ov)) return -1;
	return ov ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_overlap_hf")
int32_t box3d_wasm_overlap_hf(int32_t hfSlot, int32_t ptCount, float proxyRadius) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	bool ov = false;
	if (!box3d_overlap_hf(hfSlot, &xf, (const box3d_vec3*)(g_wasm_qc_buf + 32), ptCount, proxyRadius, &ov)) return -1;
	return ov ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_overlap_compound")
int32_t box3d_wasm_overlap_compound(int32_t compoundSlot, int32_t ptCount, float proxyRadius) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	bool ov = false;
	if (!box3d_overlap_compound(compoundSlot, &xf, (const box3d_vec3*)(g_wasm_qc_buf + 32), ptCount, proxyRadius, &ov)) return -1;
	return ov ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_ray_cast_sphere")
void box3d_wasm_ray_cast_sphere(float cx, float cy, float cz, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	box3d_cast_output out;
	box3d_ray_cast_sphere(cx, cy, cz, r, ox, oy, oz, tx, ty, tz, maxFraction, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_ray_cast_hollow_sphere")
void box3d_wasm_ray_cast_hollow_sphere(float cx, float cy, float cz, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	box3d_cast_output out;
	box3d_ray_cast_hollow_sphere(cx, cy, cz, r, ox, oy, oz, tx, ty, tz, maxFraction, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_ray_cast_capsule")
void box3d_wasm_ray_cast_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	box3d_cast_output out;
	box3d_ray_cast_capsule(c1x, c1y, c1z, c2x, c2y, c2z, r, ox, oy, oz, tx, ty, tz, maxFraction, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_ray_cast_hull")
int32_t box3d_wasm_ray_cast_hull(int32_t hullSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	box3d_cast_output out;
	if (!box3d_ray_cast_hull(hullSlot, ox, oy, oz, tx, ty, tz, maxFraction, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_ray_cast_mesh")
int32_t box3d_wasm_ray_cast_mesh(int32_t meshSlot, float sx, float sy, float sz, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	box3d_cast_output out;
	if (!box3d_ray_cast_mesh(meshSlot, sx, sy, sz, ox, oy, oz, tx, ty, tz, maxFraction, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_ray_cast_hf")
int32_t box3d_wasm_ray_cast_hf(int32_t hfSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	box3d_cast_output out;
	if (!box3d_ray_cast_hf(hfSlot, ox, oy, oz, tx, ty, tz, maxFraction, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_ray_cast_compound")
int32_t box3d_wasm_ray_cast_compound(int32_t compoundSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction) {
	box3d_cast_output out;
	if (!box3d_ray_cast_compound(compoundSlot, ox, oy, oz, tx, ty, tz, maxFraction, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

// For local shape casts, g_wasm_qc_buf[0..] holds proxy points (up to QC_MAX_PROXY_POINTS * 12 = 1536 bytes), and output overwrites [0..48].
BOX3D_WASM_EXPORT("box3d_wasm_shape_cast_sphere")
void box3d_wasm_shape_cast_sphere(float cx, float cy, float cz, float r, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, int32_t canEncroach) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) {
		memset(g_wasm_qc_buf, 0, sizeof(box3d_cast_output));
		return;
	}
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_cast_output out;
	box3d_shape_cast_sphere(cx, cy, cz, r, pts, ptCount, proxyRadius, tx, ty, tz, maxFraction, canEncroach != 0, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_cast_capsule")
void box3d_wasm_shape_cast_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, int32_t canEncroach) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) {
		memset(g_wasm_qc_buf, 0, sizeof(box3d_cast_output));
		return;
	}
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_cast_output out;
	box3d_shape_cast_capsule(c1x, c1y, c1z, c2x, c2y, c2z, r, pts, ptCount, proxyRadius, tx, ty, tz, maxFraction, canEncroach != 0, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_cast_hull")
int32_t box3d_wasm_shape_cast_hull(int32_t hullSlot, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, int32_t canEncroach) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_cast_output out;
	if (!box3d_shape_cast_hull(hullSlot, pts, ptCount, proxyRadius, tx, ty, tz, maxFraction, canEncroach != 0, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_cast_mesh")
int32_t box3d_wasm_shape_cast_mesh(int32_t meshSlot, float sx, float sy, float sz, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, int32_t canEncroach) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_cast_output out;
	if (!box3d_shape_cast_mesh(meshSlot, sx, sy, sz, pts, ptCount, proxyRadius, tx, ty, tz, maxFraction, canEncroach != 0, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_cast_hf")
int32_t box3d_wasm_shape_cast_hf(int32_t hfSlot, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, int32_t canEncroach) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_cast_output out;
	if (!box3d_shape_cast_hf(hfSlot, pts, ptCount, proxyRadius, tx, ty, tz, maxFraction, canEncroach != 0, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_cast_compound")
int32_t box3d_wasm_shape_cast_compound(int32_t compoundSlot, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, int32_t canEncroach) {
	if (ptCount <= 0 || ptCount > QC_MAX_PROXY_POINTS) return 0;
	box3d_vec3 pts[QC_MAX_PROXY_POINTS];
	memcpy(pts, g_wasm_qc_buf, (size_t)ptCount * sizeof(box3d_vec3));
	box3d_cast_output out;
	if (!box3d_shape_cast_compound(compoundSlot, pts, ptCount, proxyRadius, tx, ty, tz, maxFraction, canEncroach != 0, &out)) return 0;
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
	return 1;
}

// Pairwise GJK, ShapeCast, Sweep, TOI WASM Exports
// For shape_distance:
//   g_wasm_qc_buf[0..28]   xfBtoA
//   g_wasm_qc_buf[32..48]  inoutCache (16B)
//   g_wasm_qc_buf[48..]    ptsA (countA * 12B) followed by ptsB (countB * 12B)
// Output written to g_wasm_qc_buf[0..48] = box3d_distance_output, [48..64] = updated cache.
BOX3D_WASM_EXPORT("box3d_wasm_shape_distance")
void box3d_wasm_shape_distance(
	int32_t countA, float radiusA,
	int32_t countB, float radiusB,
	int32_t useRadii,
	box3d_simplex* outSimplexes, int32_t simplexCap
) {
	box3d_local_transform xf;
	box3d_simplex_cache cache;
	memcpy(&xf, g_wasm_qc_buf + 0, 28);
	memcpy(&cache, g_wasm_qc_buf + 32, 16);
	const box3d_vec3* ptsA = (const box3d_vec3*)(g_wasm_qc_buf + 48);
	const box3d_vec3* ptsB = ptsA + countA;
	box3d_distance_output out;
	box3d_shape_distance(ptsA, countA, radiusA, ptsB, countB, radiusB, &xf, useRadii != 0, &cache, outSimplexes, simplexCap, &out);
	memcpy(g_wasm_qc_buf + 0, &out, 48);
	memcpy(g_wasm_qc_buf + 48, &cache, 16);
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_cast_pair")
void box3d_wasm_shape_cast_pair(
	int32_t countA, float radiusA,
	int32_t countB, float radiusB,
	float tx, float ty, float tz, float maxFraction, int32_t canEncroach
) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf + 0, 28);
	const box3d_vec3* ptsA = (const box3d_vec3*)(g_wasm_qc_buf + 32);
	const box3d_vec3* ptsB = ptsA + countA;
	box3d_cast_output out;
	box3d_shape_cast_pair(ptsA, countA, radiusA, ptsB, countB, radiusB, &xf, tx, ty, tz, maxFraction, canEncroach != 0, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_get_sweep_transform")
void box3d_wasm_get_sweep_transform(float time) {
	box3d_sweep sw;
	memcpy(&sw, g_wasm_qc_buf, sizeof(sw));
	box3d_local_transform out;
	box3d_get_sweep_transform(&sw, time, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

// For time_of_impact:
//   g_wasm_qc_buf[0..68]   sweepA
//   g_wasm_qc_buf[68..136] sweepB
//   g_wasm_qc_buf[136..]   ptsA (countA * 12B) followed by ptsB (countB * 12B)
// Output written to g_wasm_qc_buf[0..52] = box3d_toi_output.
BOX3D_WASM_EXPORT("box3d_wasm_time_of_impact")
void box3d_wasm_time_of_impact(int32_t countA, float radiusA, int32_t countB, float radiusB, float maxFraction) {
	box3d_sweep swA, swB;
	memcpy(&swA, g_wasm_qc_buf + 0, 68);
	memcpy(&swB, g_wasm_qc_buf + 68, 68);
	const box3d_vec3* ptsA = (const box3d_vec3*)(g_wasm_qc_buf + 136);
	const box3d_vec3* ptsB = ptsA + countA;
	box3d_toi_output out;
	box3d_time_of_impact(ptsA, countA, radiusA, &swA, ptsB, countB, radiusB, &swB, maxFraction, &out);
	memcpy(g_wasm_qc_buf, &out, sizeof(out));
}

// Local Narrow-Phase Collide* WASM Exports
// Input in g_wasm_qc_buf:
//   xfBtoA at [0..28] (or triB[3] 36B at [0..36] for triangle collisions)
//   optional cache at [36..52] (SimplexCache 16B or SATCache 8B)
// Output:
//   updated cache at [0..16], box3d_local_manifold at [16..2104] (40B header + pointCount*32B)!

#define QC_MANIFOLD_BYTES(m) (40 + (size_t)(m).pointCount * 32)

BOX3D_WASM_EXPORT("box3d_wasm_collide_spheres")
void box3d_wasm_collide_spheres(float ax, float ay, float az, float ar, float bx, float by, float bz, float br) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, 28);
	box3d_local_manifold out;
	box3d_collide_spheres(ax, ay, az, ar, bx, by, bz, br, &xf, &out);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_capsule_and_sphere")
void box3d_wasm_collide_capsule_and_sphere(float a1x, float a1y, float a1z, float a2x, float a2y, float a2z, float ar, float bx, float by, float bz, float br) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, 28);
	box3d_local_manifold out;
	box3d_collide_capsule_and_sphere(a1x, a1y, a1z, a2x, a2y, a2z, ar, bx, by, bz, br, &xf, &out);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_hull_and_sphere")
int32_t box3d_wasm_collide_hull_and_sphere(int32_t hullSlotA, float bx, float by, float bz, float br) {
	box3d_local_transform xf;
	box3d_simplex_cache cache;
	memcpy(&xf, g_wasm_qc_buf, 28);
	memcpy(&cache, g_wasm_qc_buf + 36, 16);
	box3d_local_manifold out;
	if (!box3d_collide_hull_and_sphere(hullSlotA, bx, by, bz, br, &xf, &cache, &out)) return 0;
	memcpy(g_wasm_qc_buf + 0, &cache, 16);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_capsules")
void box3d_wasm_collide_capsules(float a1x, float a1y, float a1z, float a2x, float a2y, float a2z, float ar, float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, 28);
	box3d_local_manifold out;
	box3d_collide_capsules(a1x, a1y, a1z, a2x, a2y, a2z, ar, b1x, b1y, b1z, b2x, b2y, b2z, br, &xf, &out);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_hull_and_capsule")
int32_t box3d_wasm_collide_hull_and_capsule(int32_t hullSlotA, float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br) {
	box3d_local_transform xf;
	box3d_simplex_cache cache;
	memcpy(&xf, g_wasm_qc_buf, 28);
	memcpy(&cache, g_wasm_qc_buf + 36, 16);
	box3d_local_manifold out;
	if (!box3d_collide_hull_and_capsule(hullSlotA, b1x, b1y, b1z, b2x, b2y, b2z, br, &xf, &cache, &out)) return 0;
	memcpy(g_wasm_qc_buf + 0, &cache, 16);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_hulls")
int32_t box3d_wasm_collide_hulls(int32_t hullSlotA, int32_t hullSlotB) {
	box3d_local_transform xf;
	box3d_sat_cache cache;
	memcpy(&xf, g_wasm_qc_buf, 28);
	memcpy(&cache, g_wasm_qc_buf + 36, 8);
	box3d_local_manifold out;
	if (!box3d_collide_hulls(hullSlotA, hullSlotB, &xf, &cache, &out)) return 0;
	memcpy(g_wasm_qc_buf + 0, &cache, 8);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_triangle_and_sphere")
void box3d_wasm_collide_triangle_and_sphere(float bx, float by, float bz, float br) {
	box3d_vec3 tri[3];
	memcpy(tri, g_wasm_qc_buf, 36);
	box3d_local_manifold out;
	box3d_collide_triangle_and_sphere(tri, bx, by, bz, br, &out);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_triangle_and_capsule")
void box3d_wasm_collide_triangle_and_capsule(float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br) {
	box3d_vec3 tri[3];
	box3d_simplex_cache cache;
	memcpy(tri, g_wasm_qc_buf, 36);
	memcpy(&cache, g_wasm_qc_buf + 36, 16);
	box3d_local_manifold out;
	box3d_collide_triangle_and_capsule(tri, b1x, b1y, b1z, b2x, b2y, b2z, br, &cache, &out);
	memcpy(g_wasm_qc_buf + 0, &cache, 16);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_triangle_and_hull")
int32_t box3d_wasm_collide_triangle_and_hull(int32_t hullSlotB, int32_t enableSpeculative) {
	box3d_vec3 tri[3];
	box3d_sat_cache cache;
	memcpy(tri, g_wasm_qc_buf, 36);
	memcpy(&cache, g_wasm_qc_buf + 36, 8);
	box3d_local_manifold out;
	if (!box3d_collide_triangle_and_hull(tri, hullSlotB, enableSpeculative != 0, &cache, &out)) return 0;
	memcpy(g_wasm_qc_buf + 0, &cache, 8);
	memcpy(g_wasm_qc_buf + 16, &out, QC_MANIFOLD_BYTES(out));
	return 1;
}

// Mesh-vs-convex manifolds: the box3d_local_transform is staged at g_wasm_qc_buf[0..28] and up to
// BOX3D_MAX_MESH_MANIFOLDS box3d_manifold structs (268 bytes each) are written back from [0].
_Static_assert(BOX3D_MAX_MESH_MANIFOLDS * sizeof(box3d_manifold) <= sizeof(g_wasm_qc_buf), "mesh manifolds must fit the query buffer");

BOX3D_WASM_EXPORT("box3d_wasm_collide_mesh_and_hull")
int32_t box3d_wasm_collide_mesh_and_hull(int32_t meshSlotA, float sx, float sy, float sz, int32_t hullSlotB, int32_t enableSpeculative, int32_t handleGhosts, int32_t capacity) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	box3d_manifold out[BOX3D_MAX_MESH_MANIFOLDS];
	if (capacity > BOX3D_MAX_MESH_MANIFOLDS) capacity = BOX3D_MAX_MESH_MANIFOLDS;
	int32_t n = box3d_collide_mesh_and_hull(meshSlotA, sx, sy, sz, hullSlotB, &xf, enableSpeculative != 0, handleGhosts != 0, out, capacity);
	if (n > 0) {
		memcpy(g_wasm_qc_buf, out, (size_t)n * sizeof(box3d_manifold));
	}
	return n;
}

BOX3D_WASM_EXPORT("box3d_wasm_collide_mesh_and_sphere")
int32_t box3d_wasm_collide_mesh_and_sphere(int32_t meshSlotA, float sx, float sy, float sz, float bx, float by, float bz, float br, int32_t enableSpeculative, int32_t handleGhosts, int32_t capacity) {
	box3d_local_transform xf;
	memcpy(&xf, g_wasm_qc_buf, sizeof(xf));
	box3d_manifold out[BOX3D_MAX_MESH_MANIFOLDS];
	if (capacity > BOX3D_MAX_MESH_MANIFOLDS) capacity = BOX3D_MAX_MESH_MANIFOLDS;
	int32_t n = box3d_collide_mesh_and_sphere(meshSlotA, sx, sy, sz, bx, by, bz, br, &xf, enableSpeculative != 0, handleGhosts != 0, out, capacity);
	if (n > 0) {
		memcpy(g_wasm_qc_buf, out, (size_t)n * sizeof(box3d_manifold));
	}
	return n;
}

#endif

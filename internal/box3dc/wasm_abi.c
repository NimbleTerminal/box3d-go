// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

typedef int box3d_wasm_abi_nonempty_tu;

#if defined(__wasi__)

#include "bridge.h"

#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#define BOX3D_WASM_EXPORT(name) __attribute__((export_name(name)))

// Single-threaded scratch buffer used to exchange definitions and multi-value
// return payloads between Go (GOOS=js GOARCH=wasm) and WASM32 Box3D without
// per-call heap allocations or JS BigInt conversions.
static uint8_t g_wasm_scratch[512] __attribute__((aligned(16)));
static box3d_surface_material g_wasm_staged_mats[256];
static int32_t g_wasm_staged_mat_count = 0;

uint8_t* box3d_wasm_scratch_raw(void) {
	return g_wasm_scratch;
}

static inline int32_t box3d_take_staged_materials(const box3d_surface_material** outPtr) {
	int32_t n = g_wasm_staged_mat_count;
	g_wasm_staged_mat_count = 0;
	*outPtr = n > 0 ? g_wasm_staged_mats : NULL;
	return n;
}

static inline uint64_t box3d_pack_u64(uint32_t hi, uint32_t lo) {
	return ((uint64_t)hi << 32) | (uint64_t)lo;
}

static inline float box3d_read_f32(uint32_t off) {
	float v;
	memcpy(&v, g_wasm_scratch + off, sizeof(v));
	return v;
}

static inline double box3d_read_f64(uint32_t off) {
	double v;
	memcpy(&v, g_wasm_scratch + off, sizeof(v));
	return v;
}

static inline int32_t box3d_read_i32(uint32_t off) {
	int32_t v;
	memcpy(&v, g_wasm_scratch + off, sizeof(v));
	return v;
}

static inline uint32_t box3d_read_u32(uint32_t off) {
	uint32_t v;
	memcpy(&v, g_wasm_scratch + off, sizeof(v));
	return v;
}

static inline uint64_t box3d_read_u64(uint32_t off) {
	uint64_t v;
	memcpy(&v, g_wasm_scratch + off, sizeof(v));
	return v;
}

static inline void box3d_write_f32(uint32_t off, float v) {
	memcpy(g_wasm_scratch + off, &v, sizeof(v));
}

static inline void box3d_write_f64(uint32_t off, double v) {
	memcpy(g_wasm_scratch + off, &v, sizeof(v));
}

static inline void box3d_write_i32(uint32_t off, int32_t v) {
	memcpy(g_wasm_scratch + off, &v, sizeof(v));
}

static inline void box3d_write_u16(uint32_t off, uint16_t v) {
	memcpy(g_wasm_scratch + off, &v, sizeof(v));
}

static inline void box3d_write_u64(uint32_t off, uint64_t v) {
	memcpy(g_wasm_scratch + off, &v, sizeof(v));
}

static box3d_shape_def box3d_read_shape_def(void) {
	box3d_shape_def d;
	d.friction = box3d_read_f32(0);
	d.restitution = box3d_read_f32(4);
	d.rollingResistance = box3d_read_f32(8);
	d.tangentVelX = box3d_read_f32(12);
	d.tangentVelY = box3d_read_f32(16);
	d.tangentVelZ = box3d_read_f32(20);
	d.density = box3d_read_f32(24);
	d.groupIndex = box3d_read_i32(28);
	d.userMaterialId = box3d_read_u64(32);
	d.categoryBits = box3d_read_u64(40);
	d.maskBits = box3d_read_u64(48);
	d.isSensor = g_wasm_scratch[56] != 0;
	d.enableSensorEvents = g_wasm_scratch[57] != 0;
	d.enableContactEvents = g_wasm_scratch[58] != 0;
	d.enableHitEvents = g_wasm_scratch[59] != 0;
	d.invokeContactCreation = g_wasm_scratch[60] != 0;
	d.updateBodyMass = g_wasm_scratch[61] != 0;
	d.enableCustomFiltering = g_wasm_scratch[62] != 0;
	d.enablePreSolveEvents = g_wasm_scratch[63] != 0;
	d.customColor = box3d_read_u32(64);
	d.explosionScale = box3d_read_f32(68);
	d.enableSpeculativeContact = g_wasm_scratch[72] != 0;
	return d;
}

BOX3D_WASM_EXPORT("box3d_wasm_stage_materials")
void box3d_wasm_stage_materials(const box3d_surface_material* ptr, int32_t count) {
	if (ptr == NULL || count <= 0) {
		g_wasm_staged_mat_count = 0;
		return;
	}
	if (count > 256) {
		count = 256;
	}
	memcpy(g_wasm_staged_mats, ptr, (size_t)count * sizeof(box3d_surface_material));
	g_wasm_staged_mat_count = count;
}

BOX3D_WASM_EXPORT("box3d_wasm_scratch")
void* box3d_wasm_scratch(void) {
	return g_wasm_scratch;
}

BOX3D_WASM_EXPORT("box3d_wasm_alloc")
void* box3d_wasm_alloc(uint32_t size) {
	return malloc(size > 0 ? (size_t)size : 1u);
}

BOX3D_WASM_EXPORT("box3d_wasm_free")
void box3d_wasm_free(void* ptr) {
	free(ptr);
}

BOX3D_WASM_EXPORT("box3d_wasm_get_version")
void box3d_wasm_get_version(void) {
	int32_t maj = 0, min = 0, rev = 0;
	box3d_get_version(&maj, &min, &rev);
	box3d_write_i32(0, maj);
	box3d_write_i32(4, min);
	box3d_write_i32(8, rev);
}

BOX3D_WASM_EXPORT("box3d_wasm_is_double_precision")
int32_t box3d_wasm_is_double_precision(void) {
	return box3d_is_double_precision() ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_get_byte_count")
int32_t box3d_wasm_get_byte_count(void) {
	/* wasm32 linear memory is below 4 GiB, so the live byte count always fits in int32. */
	return (int32_t)box3d_get_byte_count();
}

BOX3D_WASM_EXPORT("box3d_wasm_create_world")
uint32_t box3d_wasm_create_world(void) {
	box3d_world_def def;
	memset(&def, 0, sizeof(def));
	def.gravityX = box3d_read_f32(0);
	def.gravityY = box3d_read_f32(4);
	def.gravityZ = box3d_read_f32(8);
	def.restitutionThreshold = box3d_read_f32(12);
	def.hitEventThreshold = box3d_read_f32(16);
	def.contactHertz = box3d_read_f32(20);
	def.contactDampingRatio = box3d_read_f32(24);
	def.contactSpeed = box3d_read_f32(28);
	def.maximumLinearSpeed = box3d_read_f32(32);
	def.workerCount = box3d_read_u32(36);
	def.enableSleep = g_wasm_scratch[40] != 0;
	def.enableContinuous = g_wasm_scratch[41] != 0;
	def.hasFrictionCallback = g_wasm_scratch[42] != 0;
	def.hasRestitutionCallback = g_wasm_scratch[43] != 0;
	def.hasTaskCallbacks = g_wasm_scratch[44] != 0;
	def.hasDebugShapeCallbacks = g_wasm_scratch[45] != 0;
	def.expectedWorld0 = box3d_read_i32(48);
	def.staticShapeCap = box3d_read_i32(52);
	def.dynamicShapeCap = box3d_read_i32(56);
	def.staticBodyCap = box3d_read_i32(60);
	def.dynamicBodyCap = box3d_read_i32(64);
	def.contactCap = box3d_read_i32(68);
	def.enableRestitutionPropagation = g_wasm_scratch[46] != 0;
	def.isotropicInertiaTolerance = box3d_read_f32(72);
	def.restitutionIterations = box3d_read_i32(76);
	return box3d_create_world(&def);
}

BOX3D_WASM_EXPORT("box3d_wasm_destroy_world")
void box3d_wasm_destroy_world(uint32_t packedWorldId) {
	box3d_destroy_world(packedWorldId);
}

BOX3D_WASM_EXPORT("box3d_wasm_world_step")
int32_t box3d_wasm_world_step(uint32_t packedWorldId, float dt, int32_t substeps) {
	return box3d_world_step(packedWorldId, dt, substeps) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_gravity")
int32_t box3d_wasm_world_get_gravity(uint32_t packedWorldId) {
	float gx = 0, gy = 0, gz = 0;
	if (!box3d_world_get_gravity(packedWorldId, &gx, &gy, &gz)) {
		return 0;
	}
	box3d_write_f32(0, gx);
	box3d_write_f32(4, gy);
	box3d_write_f32(8, gz);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_gravity")
int32_t box3d_wasm_world_set_gravity(uint32_t packedWorldId, float gx, float gy, float gz) {
	return box3d_world_set_gravity(packedWorldId, gx, gy, gz) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_awake_body_count")
int32_t box3d_wasm_world_get_awake_body_count(uint32_t packedWorldId) {
	int32_t n = 0;
	if (!box3d_world_get_awake_body_count(packedWorldId, &n)) {
		return -1;
	}
	return n;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_transforms")
int32_t box3d_wasm_world_get_transforms(uint32_t packedWorldId, const box3d_body_handle* bodies, box3d_transform* out, int32_t count) {
	return box3d_world_get_transforms(packedWorldId, bodies, out, count);
}

BOX3D_WASM_EXPORT("box3d_wasm_world_cast_ray_closest")
int32_t box3d_wasm_world_cast_ray_closest(uint32_t packedWorldId) {
	box3d_pos_scalar ox = (box3d_pos_scalar)box3d_read_f64(0);
	box3d_pos_scalar oy = (box3d_pos_scalar)box3d_read_f64(8);
	box3d_pos_scalar oz = (box3d_pos_scalar)box3d_read_f64(16);
	float tx = box3d_read_f32(24);
	float ty = box3d_read_f32(28);
	float tz = box3d_read_f32(32);
	uint64_t categoryBits = box3d_read_u64(40);
	uint64_t maskBits = box3d_read_u64(48);

	box3d_ray_result res;
	memset(&res, 0, sizeof(res));
	if (!box3d_world_cast_ray_closest(packedWorldId, ox, oy, oz, tx, ty, tz, categoryBits, maskBits, &res)) {
		return 0;
	}
	if (!res.hit) {
		box3d_write_i32(64, res.nodeVisits);
		box3d_write_i32(68, res.leafVisits);
		return 1;
	}
	box3d_write_i32(0, res.shapeIndex1);
	box3d_write_u16(4, res.shapeWorld0);
	box3d_write_u16(6, res.shapeGeneration);
	box3d_write_f64(8, (double)res.pointX);
	box3d_write_f64(16, (double)res.pointY);
	box3d_write_f64(24, (double)res.pointZ);
	box3d_write_f32(32, res.normalX);
	box3d_write_f32(36, res.normalY);
	box3d_write_f32(40, res.normalZ);
	box3d_write_f32(44, res.fraction);
	box3d_write_u64(48, res.userMaterialId);
	box3d_write_i32(56, res.triangleIndex);
	box3d_write_i32(60, res.childIndex);
	box3d_write_i32(64, res.nodeVisits);
	box3d_write_i32(68, res.leafVisits);
	return 2;
}

BOX3D_WASM_EXPORT("box3d_wasm_create_body")
int32_t box3d_wasm_create_body(uint32_t packedWorldId) {
	box3d_body_def def;
	def.type = box3d_read_i32(0);
	def.posX = (box3d_pos_scalar)box3d_read_f64(8);
	def.posY = (box3d_pos_scalar)box3d_read_f64(16);
	def.posZ = (box3d_pos_scalar)box3d_read_f64(24);
	def.rotX = box3d_read_f32(32);
	def.rotY = box3d_read_f32(36);
	def.rotZ = box3d_read_f32(40);
	def.rotW = box3d_read_f32(44);
	def.linVelX = box3d_read_f32(48);
	def.linVelY = box3d_read_f32(52);
	def.linVelZ = box3d_read_f32(56);
	def.angVelX = box3d_read_f32(60);
	def.angVelY = box3d_read_f32(64);
	def.angVelZ = box3d_read_f32(68);
	def.linearDamping = box3d_read_f32(72);
	def.angularDamping = box3d_read_f32(76);
	def.gravityScale = box3d_read_f32(80);
	def.sleepThreshold = box3d_read_f32(84);
	def.fixedRotation = g_wasm_scratch[88] != 0; /* bytes 89..93 are unused */
	def.enableSleep = g_wasm_scratch[94] != 0;
	def.isAwake = g_wasm_scratch[95] != 0;
	def.isBullet = g_wasm_scratch[96] != 0;
	def.isEnabled = g_wasm_scratch[97] != 0;
	def.allowFastRotation = g_wasm_scratch[98] != 0;
	def.enableContactRecycling = g_wasm_scratch[99] != 0;
	def.safetyFactor = box3d_read_f32(100);

	uint64_t packed = box3d_create_body(packedWorldId, &def);
	if (packed == 0) {
		return 0;
	}
	box3d_write_u64(0, packed);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_destroy_body")
int32_t box3d_wasm_destroy_body(uint32_t hi, uint32_t lo) {
	return box3d_destroy_body(box3d_pack_u64(hi, lo)) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_is_valid")
int32_t box3d_wasm_body_is_valid(uint32_t hi, uint32_t lo) {
	return box3d_body_is_valid(box3d_pack_u64(hi, lo)) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_type")
int32_t box3d_wasm_body_get_type(uint32_t hi, uint32_t lo) {
	int32_t t = 0;
	if (!box3d_body_get_type(box3d_pack_u64(hi, lo), &t)) {
		return -1;
	}
	return t;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_transform")
int32_t box3d_wasm_body_get_transform(uint32_t hi, uint32_t lo) {
	box3d_transform xf;
	if (!box3d_body_get_transform(box3d_pack_u64(hi, lo), &xf)) {
		return 0;
	}
	box3d_write_f64(0, (double)xf.px);
	box3d_write_f64(8, (double)xf.py);
	box3d_write_f64(16, (double)xf.pz);
	box3d_write_f32(24, xf.qx);
	box3d_write_f32(28, xf.qy);
	box3d_write_f32(32, xf.qz);
	box3d_write_f32(36, xf.qw);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_transform")
int32_t box3d_wasm_body_set_transform(uint32_t hi, uint32_t lo, double px, double py, double pz, float qx, float qy, float qz, float qw) {
	return box3d_body_set_transform(box3d_pack_u64(hi, lo), (box3d_pos_scalar)px, (box3d_pos_scalar)py, (box3d_pos_scalar)pz, qx, qy, qz, qw) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_target_transform")
int32_t box3d_wasm_body_set_target_transform(uint32_t hi, uint32_t lo, double px, double py, double pz, float qx, float qy, float qz, float qw, float dt, int32_t wake) {
	return box3d_body_set_target_transform(box3d_pack_u64(hi, lo), (box3d_pos_scalar)px, (box3d_pos_scalar)py, (box3d_pos_scalar)pz, qx, qy, qz, qw, dt, wake != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_world_center")
int32_t box3d_wasm_body_get_world_center(uint32_t hi, uint32_t lo) {
	box3d_pos_scalar px = 0, py = 0, pz = 0;
	if (!box3d_body_get_world_center(box3d_pack_u64(hi, lo), &px, &py, &pz)) {
		return 0;
	}
	box3d_write_f64(0, (double)px);
	box3d_write_f64(8, (double)py);
	box3d_write_f64(16, (double)pz);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_linear_velocity")
int32_t box3d_wasm_body_get_linear_velocity(uint32_t hi, uint32_t lo) {
	float vx = 0, vy = 0, vz = 0;
	if (!box3d_body_get_linear_velocity(box3d_pack_u64(hi, lo), &vx, &vy, &vz)) {
		return 0;
	}
	box3d_write_f32(0, vx);
	box3d_write_f32(4, vy);
	box3d_write_f32(8, vz);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_linear_velocity")
int32_t box3d_wasm_body_set_linear_velocity(uint32_t hi, uint32_t lo, float vx, float vy, float vz) {
	return box3d_body_set_linear_velocity(box3d_pack_u64(hi, lo), vx, vy, vz) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_angular_velocity")
int32_t box3d_wasm_body_get_angular_velocity(uint32_t hi, uint32_t lo) {
	float wx = 0, wy = 0, wz = 0;
	if (!box3d_body_get_angular_velocity(box3d_pack_u64(hi, lo), &wx, &wy, &wz)) {
		return 0;
	}
	box3d_write_f32(0, wx);
	box3d_write_f32(4, wy);
	box3d_write_f32(8, wz);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_angular_velocity")
int32_t box3d_wasm_body_set_angular_velocity(uint32_t hi, uint32_t lo, float wx, float wy, float wz) {
	return box3d_body_set_angular_velocity(box3d_pack_u64(hi, lo), wx, wy, wz);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_apply_force")
int32_t box3d_wasm_body_apply_force(uint32_t hi, uint32_t lo, float fx, float fy, float fz, double px, double py, double pz, int32_t wake) {
	return box3d_body_apply_force(box3d_pack_u64(hi, lo), fx, fy, fz, (box3d_pos_scalar)px, (box3d_pos_scalar)py, (box3d_pos_scalar)pz, wake != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_apply_force_to_center")
int32_t box3d_wasm_body_apply_force_to_center(uint32_t hi, uint32_t lo, float fx, float fy, float fz, int32_t wake) {
	return box3d_body_apply_force_to_center(box3d_pack_u64(hi, lo), fx, fy, fz, wake != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_apply_torque")
int32_t box3d_wasm_body_apply_torque(uint32_t hi, uint32_t lo, float tx, float ty, float tz, int32_t wake) {
	return box3d_body_apply_torque(box3d_pack_u64(hi, lo), tx, ty, tz, wake != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_apply_linear_impulse")
int32_t box3d_wasm_body_apply_linear_impulse(uint32_t hi, uint32_t lo, float ix, float iy, float iz, double px, double py, double pz, int32_t wake) {
	return box3d_body_apply_linear_impulse(box3d_pack_u64(hi, lo), ix, iy, iz, (box3d_pos_scalar)px, (box3d_pos_scalar)py, (box3d_pos_scalar)pz, wake != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_apply_linear_impulse_to_center")
int32_t box3d_wasm_body_apply_linear_impulse_to_center(uint32_t hi, uint32_t lo, float ix, float iy, float iz, int32_t wake) {
	return box3d_body_apply_linear_impulse_to_center(box3d_pack_u64(hi, lo), ix, iy, iz, wake != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_apply_angular_impulse")
int32_t box3d_wasm_body_apply_angular_impulse(uint32_t hi, uint32_t lo, float ix, float iy, float iz, int32_t wake) {
	return box3d_body_apply_angular_impulse(box3d_pack_u64(hi, lo), ix, iy, iz, wake != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_is_awake")
int32_t box3d_wasm_body_is_awake(uint32_t hi, uint32_t lo) {
	bool awake = false;
	if (!box3d_body_is_awake(box3d_pack_u64(hi, lo), &awake)) {
		return -1;
	}
	return awake ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_awake")
int32_t box3d_wasm_body_set_awake(uint32_t hi, uint32_t lo, int32_t awake) {
	return box3d_body_set_awake(box3d_pack_u64(hi, lo), awake != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_mass")
int32_t box3d_wasm_body_get_mass(uint32_t hi, uint32_t lo) {
	float m = 0;
	if (!box3d_body_get_mass(box3d_pack_u64(hi, lo), &m)) {
		return 0;
	}
	box3d_write_f32(0, m);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_apply_mass_from_shapes")
int32_t box3d_wasm_body_apply_mass_from_shapes(uint32_t hi, uint32_t lo) {
	return box3d_body_apply_mass_from_shapes(box3d_pack_u64(hi, lo));
}

BOX3D_WASM_EXPORT("box3d_wasm_create_box_shape")
int32_t box3d_wasm_create_box_shape(uint32_t hi, uint32_t lo, float hx, float hy, float hz, float cx, float cy, float cz, float qx, float qy, float qz, float qw) {
	box3d_shape_def def = box3d_read_shape_def();
	const box3d_surface_material* mats = NULL;
	int32_t matCount = box3d_take_staged_materials(&mats);
	uint64_t out = 0;
	int32_t status = box3d_create_box_shape(box3d_pack_u64(hi, lo), &def, mats, matCount, hx, hy, hz, cx, cy, cz, qx, qy, qz, qw, &out);
	if (status == BOX3D_STATUS_OK) {
		box3d_write_u64(0, out);
	}
	return status;
}

BOX3D_WASM_EXPORT("box3d_wasm_create_sphere_shape")
int32_t box3d_wasm_create_sphere_shape(uint32_t hi, uint32_t lo, float cx, float cy, float cz, float radius) {
	box3d_shape_def def = box3d_read_shape_def();
	const box3d_surface_material* mats = NULL;
	int32_t matCount = box3d_take_staged_materials(&mats);
	uint64_t out = 0;
	int32_t status = box3d_create_sphere_shape(box3d_pack_u64(hi, lo), &def, mats, matCount, cx, cy, cz, radius, &out);
	if (status == BOX3D_STATUS_OK) {
		box3d_write_u64(0, out);
	}
	return status;
}

BOX3D_WASM_EXPORT("box3d_wasm_create_capsule_shape")
int32_t box3d_wasm_create_capsule_shape(uint32_t hi, uint32_t lo, float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius) {
	box3d_shape_def def = box3d_read_shape_def();
	const box3d_surface_material* mats = NULL;
	int32_t matCount = box3d_take_staged_materials(&mats);
	uint64_t out = 0;
	int32_t status = box3d_create_capsule_shape(box3d_pack_u64(hi, lo), &def, mats, matCount, c1x, c1y, c1z, c2x, c2y, c2z, radius, &out);
	if (status == BOX3D_STATUS_OK) {
		box3d_write_u64(0, out);
	}
	return status;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_build_at")
int32_t box3d_wasm_hull_build_at(int32_t slot, const box3d_vec3* points, int32_t pointCount, int32_t maxVertices) {
	return box3d_hull_build_at(slot, points, pointCount, maxVertices) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_free_at")
void box3d_wasm_hull_free_at(int32_t slot) {
	box3d_hull_free_at(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_get_stats")
int32_t box3d_wasm_hull_get_stats(int32_t slot) {
	int32_t vc = 0, fc = 0;
	float vol = 0;
	if (!box3d_hull_get_stats(slot, &vc, &fc, &vol)) {
		return 0;
	}
	box3d_write_i32(0, vc);
	box3d_write_i32(4, fc);
	box3d_write_f32(8, vol);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_create_hull_shape")
int32_t box3d_wasm_create_hull_shape(uint32_t hi, uint32_t lo, int32_t hullSlot) {
	box3d_shape_def def = box3d_read_shape_def();
	const box3d_surface_material* mats = NULL;
	int32_t matCount = box3d_take_staged_materials(&mats);
	uint64_t out = 0;
	int32_t status = box3d_create_hull_shape(box3d_pack_u64(hi, lo), &def, mats, matCount, hullSlot, &out);
	if (status == BOX3D_STATUS_OK) {
		box3d_write_u64(0, out);
	}
	return status;
}

BOX3D_WASM_EXPORT("box3d_wasm_create_transformed_hull_shape")
int32_t box3d_wasm_create_transformed_hull_shape(uint32_t hi, uint32_t lo, int32_t hullSlot, float ox, float oy, float oz, float qx, float qy, float qz, float qw, float sx, float sy, float sz) {
	box3d_shape_def def = box3d_read_shape_def();
	const box3d_surface_material* mats = NULL;
	int32_t matCount = box3d_take_staged_materials(&mats);
	uint64_t out = 0;
	int32_t status = box3d_create_transformed_hull_shape(box3d_pack_u64(hi, lo), &def, mats, matCount, hullSlot, ox, oy, oz, qx, qy, qz, qw, sx, sy, sz, &out);
	if (status == BOX3D_STATUS_OK) {
		box3d_write_u64(0, out);
	}
	return status;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_build_at")
int32_t box3d_wasm_mesh_build_at(int32_t slot, const box3d_vec3* vertices, int32_t vertexCount, const int32_t* indices, int32_t triangleCount, const uint8_t* materialIndices, float weldTolerance, int32_t flags) {
	bool weldVertices = (flags & 1) != 0;
	bool useMedianSplit = (flags & 2) != 0;
	bool identifyEdges = (flags & 4) != 0;
	bool clockWiseWinding = (flags & 8) != 0;
	return box3d_mesh_build_at(slot, vertices, vertexCount, indices, triangleCount, materialIndices, weldTolerance, weldVertices, useMedianSplit, identifyEdges, clockWiseWinding) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_free_at")
void box3d_wasm_mesh_free_at(int32_t slot) {
	box3d_mesh_free_at(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_get_stats")
int32_t box3d_wasm_mesh_get_stats(int32_t slot) {
	int32_t vc = 0, tc = 0;
	if (!box3d_mesh_get_stats(slot, &vc, &tc)) {
		return 0;
	}
	box3d_write_i32(0, vc);
	box3d_write_i32(4, tc);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_create_mesh_shape")
int32_t box3d_wasm_create_mesh_shape(uint32_t hi, uint32_t lo, int32_t meshSlot, float sx, float sy, float sz) {
	box3d_shape_def def = box3d_read_shape_def();
	const box3d_surface_material* mats = NULL;
	int32_t matCount = box3d_take_staged_materials(&mats);
	uint64_t out = 0;
	int32_t status = box3d_create_mesh_shape(box3d_pack_u64(hi, lo), &def, mats, matCount, meshSlot, sx, sy, sz, &out);
	if (status == BOX3D_STATUS_OK) {
		box3d_write_u64(0, out);
	}
	return status;
}

BOX3D_WASM_EXPORT("box3d_wasm_height_field_build_at")
int32_t box3d_wasm_height_field_build_at(int32_t slot, int32_t countX, int32_t countZ, const float* heights, const uint8_t* materialIndices, float sx, float sy, float sz, float minHeight, float maxHeight, int32_t clockwiseWinding) {
	return box3d_height_field_build_at(slot, countX, countZ, heights, materialIndices, sx, sy, sz, minHeight, maxHeight, clockwiseWinding != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_height_field_free_at")
void box3d_wasm_height_field_free_at(int32_t slot) {
	box3d_height_field_free_at(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_height_field_get_counts")
int32_t box3d_wasm_height_field_get_counts(int32_t slot) {
	int32_t cx = 0, cz = 0;
	if (!box3d_height_field_get_counts(slot, &cx, &cz)) {
		return 0;
	}
	box3d_write_i32(0, cx);
	box3d_write_i32(4, cz);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_create_height_field_shape")
int32_t box3d_wasm_create_height_field_shape(uint32_t hi, uint32_t lo, int32_t hfSlot) {
	box3d_shape_def def = box3d_read_shape_def();
	const box3d_surface_material* mats = NULL;
	int32_t matCount = box3d_take_staged_materials(&mats);
	uint64_t out = 0;
	int32_t status = box3d_create_height_field_shape(box3d_pack_u64(hi, lo), &def, mats, matCount, hfSlot, &out);
	if (status == BOX3D_STATUS_OK) {
		box3d_write_u64(0, out);
	}
	return status;
}

BOX3D_WASM_EXPORT("box3d_wasm_destroy_shape")
int32_t box3d_wasm_destroy_shape(uint32_t hi, uint32_t lo, int32_t updateBodyMass) {
	return box3d_destroy_shape(box3d_pack_u64(hi, lo), updateBodyMass != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_is_valid")
int32_t box3d_wasm_shape_is_valid(uint32_t hi, uint32_t lo) {
	return box3d_shape_is_valid(box3d_pack_u64(hi, lo)) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_type")
int32_t box3d_wasm_shape_get_type(uint32_t hi, uint32_t lo) {
	int32_t t = 0;
	if (!box3d_shape_get_type(box3d_pack_u64(hi, lo), &t)) {
		return -1;
	}
	return t;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_body")
int32_t box3d_wasm_shape_get_body(uint32_t hi, uint32_t lo) {
	uint64_t out = 0;
	if (!box3d_shape_get_body(box3d_pack_u64(hi, lo), &out) || out == 0) {
		return 0;
	}
	box3d_write_u64(0, out);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_density")
int32_t box3d_wasm_shape_get_density(uint32_t hi, uint32_t lo) {
	float d = 0;
	if (!box3d_shape_get_density(box3d_pack_u64(hi, lo), &d)) {
		return 0;
	}
	box3d_write_f32(0, d);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_friction")
int32_t box3d_wasm_shape_get_friction(uint32_t hi, uint32_t lo) {
	float f = 0;
	if (!box3d_shape_get_friction(box3d_pack_u64(hi, lo), &f)) {
		return 0;
	}
	box3d_write_f32(0, f);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_friction")
int32_t box3d_wasm_shape_set_friction(uint32_t hi, uint32_t lo, float friction) {
	return box3d_shape_set_friction(box3d_pack_u64(hi, lo), friction) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_restitution")
int32_t box3d_wasm_shape_get_restitution(uint32_t hi, uint32_t lo) {
	float r = 0;
	if (!box3d_shape_get_restitution(box3d_pack_u64(hi, lo), &r)) {
		return 0;
	}
	box3d_write_f32(0, r);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_restitution")
int32_t box3d_wasm_shape_set_restitution(uint32_t hi, uint32_t lo, float restitution) {
	return box3d_shape_set_restitution(box3d_pack_u64(hi, lo), restitution) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_hit_event_threshold")
int32_t box3d_wasm_world_get_hit_event_threshold(uint32_t packedWorldId) {
	float v = 0;
	if (!box3d_world_get_hit_event_threshold(packedWorldId, &v)) {
		return 0;
	}
	box3d_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_hit_event_threshold")
int32_t box3d_wasm_world_set_hit_event_threshold(uint32_t packedWorldId, float value) {
	return box3d_world_set_hit_event_threshold(packedWorldId, value) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_read_body_events")
int32_t box3d_wasm_world_read_body_events(uint32_t packedWorldId, box3d_body_move_event* outEvents, int32_t capacity) {
	return box3d_world_read_body_events(packedWorldId, outEvents, capacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_world_read_sensor_events")
int32_t box3d_wasm_world_read_sensor_events(uint32_t packedWorldId, box3d_sensor_touch_event* outBegin, int32_t beginCap, box3d_sensor_touch_event* outEnd, int32_t endCap) {
	int64_t packed = box3d_world_read_sensor_events(packedWorldId, outBegin, beginCap, outEnd, endCap);
	if (packed < 0) {
		return 0;
	}
	box3d_write_i32(0, (int32_t)(packed >> 32));
	box3d_write_i32(4, (int32_t)(uint32_t)packed);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_read_contact_events")
int32_t box3d_wasm_world_read_contact_events(uint32_t packedWorldId, box3d_contact_touch_event* outBegin, int32_t beginCap, box3d_contact_touch_event* outEnd, int32_t endCap, box3d_contact_hit_event* outHit, int32_t hitCap) {
	box3d_contact_event_counts c = box3d_world_read_contact_events(packedWorldId, outBegin, beginCap, outEnd, endCap, outHit, hitCap);
	if (!c.ok) {
		return 0;
	}
	box3d_write_i32(0, c.beginTotal);
	box3d_write_i32(4, c.endTotal);
	box3d_write_i32(8, c.hitTotal);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_enable_hit_events")
int32_t box3d_wasm_body_enable_hit_events(uint32_t hi, uint32_t lo, int32_t enable) {
	return box3d_body_enable_hit_events(box3d_pack_u64(hi, lo), enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_shape_count")
int32_t box3d_wasm_body_get_shape_count(uint32_t hi, uint32_t lo) {
	int32_t n = 0;
	if (!box3d_body_get_shape_count(box3d_pack_u64(hi, lo), &n)) {
		return -1;
	}
	return n;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_read_shapes")
int32_t box3d_wasm_body_read_shapes(uint32_t hi, uint32_t lo, int32_t worldGen, box3d_shape_handle* outShapes, int32_t capacity) {
	return box3d_body_read_shapes(box3d_pack_u64(hi, lo), (uint16_t)worldGen, outShapes, capacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_contact_capacity")
int32_t box3d_wasm_body_get_contact_capacity(uint32_t hi, uint32_t lo) {
	int32_t n = 0;
	if (!box3d_body_get_contact_capacity(box3d_pack_u64(hi, lo), &n)) {
		return -1;
	}
	return n;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_read_contact_data")
int32_t box3d_wasm_body_read_contact_data(uint32_t hi, uint32_t lo, int32_t worldGen, box3d_contact_header* outHeaders, int32_t headerCap, box3d_manifold* outManifolds, int32_t manifoldCap) {
	int64_t packed = box3d_body_read_contact_data(box3d_pack_u64(hi, lo), (uint16_t)worldGen, outHeaders, headerCap, outManifolds, manifoldCap);
	if (packed < 0) {
		return 0;
	}
	box3d_write_i32(0, (int32_t)(packed >> 32));
	box3d_write_i32(4, (int32_t)(uint32_t)packed);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_is_sensor")
int32_t box3d_wasm_shape_is_sensor(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_shape_is_sensor(box3d_pack_u64(hi, lo), &v)) {
		return -1;
	}
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_enable_sensor_events")
int32_t box3d_wasm_shape_enable_sensor_events(uint32_t hi, uint32_t lo, int32_t enable) {
	return box3d_shape_enable_sensor_events(box3d_pack_u64(hi, lo), enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_are_sensor_events_enabled")
int32_t box3d_wasm_shape_are_sensor_events_enabled(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_shape_are_sensor_events_enabled(box3d_pack_u64(hi, lo), &v)) {
		return -1;
	}
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_enable_contact_events")
int32_t box3d_wasm_shape_enable_contact_events(uint32_t hi, uint32_t lo, int32_t enable) {
	return box3d_shape_enable_contact_events(box3d_pack_u64(hi, lo), enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_are_contact_events_enabled")
int32_t box3d_wasm_shape_are_contact_events_enabled(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_shape_are_contact_events_enabled(box3d_pack_u64(hi, lo), &v)) {
		return -1;
	}
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_enable_hit_events")
int32_t box3d_wasm_shape_enable_hit_events(uint32_t hi, uint32_t lo, int32_t enable) {
	return box3d_shape_enable_hit_events(box3d_pack_u64(hi, lo), enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_are_hit_events_enabled")
int32_t box3d_wasm_shape_are_hit_events_enabled(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_shape_are_hit_events_enabled(box3d_pack_u64(hi, lo), &v)) {
		return -1;
	}
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_sensor_capacity")
int32_t box3d_wasm_shape_get_sensor_capacity(uint32_t hi, uint32_t lo) {
	int32_t n = 0;
	if (!box3d_shape_get_sensor_capacity(box3d_pack_u64(hi, lo), &n)) {
		return -1;
	}
	return n;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_read_sensor_overlaps")
int32_t box3d_wasm_shape_read_sensor_overlaps(uint32_t hi, uint32_t lo, int32_t worldGen, box3d_shape_handle* outVisitors, int32_t capacity) {
	return box3d_shape_read_sensor_overlaps(box3d_pack_u64(hi, lo), (uint16_t)worldGen, outVisitors, capacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_contact_capacity")
int32_t box3d_wasm_shape_get_contact_capacity(uint32_t hi, uint32_t lo) {
	int32_t n = 0;
	if (!box3d_shape_get_contact_capacity(box3d_pack_u64(hi, lo), &n)) {
		return -1;
	}
	return n;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_read_contact_data")
int32_t box3d_wasm_shape_read_contact_data(uint32_t hi, uint32_t lo, int32_t worldGen, box3d_contact_header* outHeaders, int32_t headerCap, box3d_manifold* outManifolds, int32_t manifoldCap) {
	int64_t packed = box3d_shape_read_contact_data(box3d_pack_u64(hi, lo), (uint16_t)worldGen, outHeaders, headerCap, outManifolds, manifoldCap);
	if (packed < 0) {
		return 0;
	}
	box3d_write_i32(0, (int32_t)(packed >> 32));
	box3d_write_i32(4, (int32_t)(uint32_t)packed);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_contact_is_valid")
int32_t box3d_wasm_contact_is_valid(int32_t index1, int32_t world0, uint32_t generation) {
	return box3d_contact_is_valid(index1, (uint16_t)world0, generation) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_contact_read_data")
int32_t box3d_wasm_contact_read_data(int32_t index1, int32_t world0, uint32_t generation, int32_t worldGen, box3d_manifold* outManifolds, int32_t manifoldCap) {
	box3d_contact_data_result r = box3d_contact_read_data(index1, (uint16_t)world0, generation, (uint16_t)worldGen, outManifolds, manifoldCap);
	if (!r.ok) {
		return 0;
	}
	memcpy(g_wasm_scratch + 0, &r.shapeA, sizeof(r.shapeA));
	memcpy(g_wasm_scratch + 12, &r.shapeB, sizeof(r.shapeB));
	box3d_write_i32(24, r.totalManifolds);
	return 1;
}

#endif // defined(__wasi__)

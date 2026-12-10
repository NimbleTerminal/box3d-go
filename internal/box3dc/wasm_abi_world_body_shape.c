// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

typedef int box3d_wasm_abi_wbs_nonempty_tu;

#if defined(__wasi__)

#include "bridge.h"

#include <stdint.h>
#include <string.h>

#define BOX3D_WASM_EXPORT(name) __attribute__((export_name(name)))

extern uint8_t* box3d_wasm_scratch_raw(void);

static inline uint64_t wbs_pack_u64(uint32_t hi, uint32_t lo) {
	return ((uint64_t)hi << 32) | (uint64_t)lo;
}

static inline void wbs_write_f32(uint32_t off, float v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline void wbs_write_f64(uint32_t off, double v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline void wbs_write_i32(uint32_t off, int32_t v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline void wbs_write_u16(uint32_t off, uint16_t v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline void wbs_write_u64(uint32_t off, uint64_t v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline float wbs_read_f32(uint32_t off) {
	float v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

static inline double wbs_read_f64(uint32_t off) {
	double v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

static inline int32_t wbs_read_i32(uint32_t off) {
	int32_t v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

static inline uint64_t wbs_read_u64(uint32_t off) {
	uint64_t v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

// Base & Task extensions

BOX3D_WASM_EXPORT("box3d_wasm_run_task")
void box3d_wasm_run_task(uint32_t fnHi, uint32_t fnLo, uint32_t ctxHi, uint32_t ctxLo) {
	box3d_run_task(wbs_pack_u64(fnHi, fnLo), wbs_pack_u64(ctxHi, ctxLo));
}

BOX3D_WASM_EXPORT("box3d_wasm_set_length_units_per_meter")
void box3d_wasm_set_length_units_per_meter(float lu) {
	box3d_set_length_units_per_meter(lu);
}

BOX3D_WASM_EXPORT("box3d_wasm_get_length_units_per_meter")
float box3d_wasm_get_length_units_per_meter(void) {
	return box3d_get_length_units_per_meter();
}

BOX3D_WASM_EXPORT("box3d_wasm_set_stall_threshold")
void box3d_wasm_set_stall_threshold(float seconds) {
	box3d_set_stall_threshold(seconds);
}

BOX3D_WASM_EXPORT("box3d_wasm_get_stall_threshold")
float box3d_wasm_get_stall_threshold(void) {
	return box3d_get_stall_threshold();
}

BOX3D_WASM_EXPORT("box3d_wasm_get_world_count")
int32_t box3d_wasm_get_world_count(void) {
	return box3d_get_world_count();
}

BOX3D_WASM_EXPORT("box3d_wasm_get_max_world_count")
int32_t box3d_wasm_get_max_world_count(void) {
	return box3d_get_max_world_count();
}

BOX3D_WASM_EXPORT("box3d_wasm_set_assert_enabled")
void box3d_wasm_set_assert_enabled(int32_t enable) {
	box3d_set_assert_enabled(enable != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_set_log_enabled")
void box3d_wasm_set_log_enabled(int32_t enable) {
	box3d_set_log_enabled(enable != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_set_allocator_hooks_enabled")
int32_t box3d_wasm_set_allocator_hooks_enabled(int32_t enable) {
	return box3d_set_allocator_hooks_enabled(enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_get_ticks")
void box3d_wasm_get_ticks(void) {
	wbs_write_u64(0, box3d_get_ticks());
}

BOX3D_WASM_EXPORT("box3d_wasm_get_milliseconds")
float box3d_wasm_get_milliseconds(uint32_t hi, uint32_t lo) {
	return box3d_get_milliseconds(wbs_pack_u64(hi, lo));
}

BOX3D_WASM_EXPORT("box3d_wasm_get_milliseconds_and_reset")
float box3d_wasm_get_milliseconds_and_reset(uint32_t hi, uint32_t lo) {
	uint64_t t = wbs_pack_u64(hi, lo);
	float ms = box3d_get_milliseconds_and_reset(&t);
	wbs_write_u64(0, t);
	return ms;
}

BOX3D_WASM_EXPORT("box3d_wasm_yield")
void box3d_wasm_yield(void) {
	box3d_yield();
}

BOX3D_WASM_EXPORT("box3d_wasm_sleep")
void box3d_wasm_sleep(int32_t milliseconds) {
	box3d_sleep(milliseconds);
}

BOX3D_WASM_EXPORT("box3d_wasm_hash")
uint32_t box3d_wasm_hash(uint32_t seed, const uint8_t* data, int32_t count) {
	return box3d_hash(seed, data, count);
}

// World extensions

BOX3D_WASM_EXPORT("box3d_wasm_world_get_bounds")
int32_t box3d_wasm_world_get_bounds(uint32_t packedWorldId) {
	box3d_aabb out;
	if (!box3d_world_get_bounds(packedWorldId, &out)) {
		return 0;
	}
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_enable_sleeping")
int32_t box3d_wasm_world_enable_sleeping(uint32_t packedWorldId, int32_t flag) {
	return box3d_world_enable_sleeping(packedWorldId, flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_is_sleeping_enabled")
int32_t box3d_wasm_world_is_sleeping_enabled(uint32_t packedWorldId) {
	bool v = false;
	if (!box3d_world_is_sleeping_enabled(packedWorldId, &v)) return -1;
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_enable_continuous")
int32_t box3d_wasm_world_enable_continuous(uint32_t packedWorldId, int32_t flag) {
	return box3d_world_enable_continuous(packedWorldId, flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_is_continuous_enabled")
int32_t box3d_wasm_world_is_continuous_enabled(uint32_t packedWorldId) {
	bool v = false;
	if (!box3d_world_is_continuous_enabled(packedWorldId, &v)) return -1;
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_restitution_threshold")
int32_t box3d_wasm_world_set_restitution_threshold(uint32_t packedWorldId, float value) {
	return box3d_world_set_restitution_threshold(packedWorldId, value) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_restitution_threshold")
int32_t box3d_wasm_world_get_restitution_threshold(uint32_t packedWorldId) {
	float v = 0;
	if (!box3d_world_get_restitution_threshold(packedWorldId, &v)) return 0;
	wbs_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_contact_tuning")
int32_t box3d_wasm_world_set_contact_tuning(uint32_t packedWorldId, float hertz, float dampingRatio, float contactSpeed) {
	return box3d_world_set_contact_tuning(packedWorldId, hertz, dampingRatio, contactSpeed) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_contact_recycle_distance")
int32_t box3d_wasm_world_set_contact_recycle_distance(uint32_t packedWorldId, float dist) {
	return box3d_world_set_contact_recycle_distance(packedWorldId, dist) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_contact_recycle_distance")
int32_t box3d_wasm_world_get_contact_recycle_distance(uint32_t packedWorldId) {
	float v = 0;
	if (!box3d_world_get_contact_recycle_distance(packedWorldId, &v)) return 0;
	wbs_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_maximum_linear_speed")
int32_t box3d_wasm_world_set_maximum_linear_speed(uint32_t packedWorldId, float speed) {
	return box3d_world_set_maximum_linear_speed(packedWorldId, speed) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_maximum_linear_speed")
int32_t box3d_wasm_world_get_maximum_linear_speed(uint32_t packedWorldId) {
	float v = 0;
	if (!box3d_world_get_maximum_linear_speed(packedWorldId, &v)) return 0;
	wbs_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_enable_warm_starting")
int32_t box3d_wasm_world_enable_warm_starting(uint32_t packedWorldId, int32_t flag) {
	return box3d_world_enable_warm_starting(packedWorldId, flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_is_warm_starting_enabled")
int32_t box3d_wasm_world_is_warm_starting_enabled(uint32_t packedWorldId) {
	bool v = false;
	if (!box3d_world_is_warm_starting_enabled(packedWorldId, &v)) return -1;
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_enable_speculative")
int32_t box3d_wasm_world_enable_speculative(uint32_t packedWorldId, int32_t flag) {
	return box3d_world_enable_speculative(packedWorldId, flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_profile")
int32_t box3d_wasm_world_get_profile(uint32_t packedWorldId) {
	box3d_profile out;
	if (!box3d_world_get_profile(packedWorldId, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_counters")
int32_t box3d_wasm_world_get_counters(uint32_t packedWorldId) {
	box3d_counters out;
	if (!box3d_world_get_counters(packedWorldId, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_max_capacity")
int32_t box3d_wasm_world_get_max_capacity(uint32_t packedWorldId) {
	box3d_capacity out;
	if (!box3d_world_get_max_capacity(packedWorldId, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_worker_count")
int32_t box3d_wasm_world_set_worker_count(uint32_t packedWorldId, int32_t count) {
	return box3d_world_set_worker_count(packedWorldId, count) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_worker_count")
int32_t box3d_wasm_world_get_worker_count(uint32_t packedWorldId) {
	int32_t n = 0;
	if (!box3d_world_get_worker_count(packedWorldId, &n)) return -1;
	return n;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_custom_filter_enabled")
int32_t box3d_wasm_world_set_custom_filter_enabled(uint32_t packedWorldId, int32_t enable) {
	return box3d_world_set_custom_filter_enabled(packedWorldId, enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_pre_solve_enabled")
int32_t box3d_wasm_world_set_pre_solve_enabled(uint32_t packedWorldId, int32_t enable) {
	return box3d_world_set_pre_solve_enabled(packedWorldId, enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_friction_callback_enabled")
int32_t box3d_wasm_world_set_friction_callback_enabled(uint32_t packedWorldId, int32_t enable) {
	return box3d_world_set_friction_callback_enabled(packedWorldId, enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_restitution_callback_enabled")
int32_t box3d_wasm_world_set_restitution_callback_enabled(uint32_t packedWorldId, int32_t enable) {
	return box3d_world_set_restitution_callback_enabled(packedWorldId, enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_explode")
int32_t box3d_wasm_world_explode(uint32_t packedWorldId) {
	uint64_t maskBits = wbs_read_u64(0);
	box3d_pos_scalar px = (box3d_pos_scalar)wbs_read_f64(8);
	box3d_pos_scalar py = (box3d_pos_scalar)wbs_read_f64(16);
	box3d_pos_scalar pz = (box3d_pos_scalar)wbs_read_f64(24);
	float radius = wbs_read_f32(32);
	float falloff = wbs_read_f32(36);
	float impulsePerArea = wbs_read_f32(40);
	return box3d_world_explode(packedWorldId, maskBits, px, py, pz, radius, falloff, impulsePerArea) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_rebuild_static_tree")
int32_t box3d_wasm_world_rebuild_static_tree(uint32_t packedWorldId) {
	return box3d_world_rebuild_static_tree(packedWorldId) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_dump_memory_stats")
int32_t box3d_wasm_world_dump_memory_stats(uint32_t packedWorldId) {
	return box3d_world_dump_memory_stats(packedWorldId) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_dump_shape_bounds")
int32_t box3d_wasm_world_dump_shape_bounds(uint32_t packedWorldId, int32_t bodyType) {
	return box3d_world_dump_shape_bounds(packedWorldId, bodyType) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_dump_awake")
int32_t box3d_wasm_world_dump_awake(uint32_t packedWorldId) {
	return box3d_world_dump_awake(packedWorldId) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_dump")
int32_t box3d_wasm_world_dump(uint32_t packedWorldId) {
	return box3d_world_dump(packedWorldId) ? 1 : 0;
}

// Body extensions

BOX3D_WASM_EXPORT("box3d_wasm_body_set_type")
int32_t box3d_wasm_body_set_type(uint32_t hi, uint32_t lo, int32_t bodyType) {
	return box3d_body_set_type(wbs_pack_u64(hi, lo), bodyType);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_name")
int32_t box3d_wasm_body_set_name(uint32_t hi, uint32_t lo) {
	uint8_t* sc = box3d_wasm_scratch_raw();
	sc[63] = 0;
	return box3d_body_set_name(wbs_pack_u64(hi, lo), (const char*)sc) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_name")
int32_t box3d_wasm_body_get_name(uint32_t hi, uint32_t lo) {
	uint8_t* sc = box3d_wasm_scratch_raw();
	memset(sc, 0, 64);
	return box3d_body_get_name(wbs_pack_u64(hi, lo), (char*)sc, 64) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_local_point")
int32_t box3d_wasm_body_get_local_point(uint32_t hi, uint32_t lo, double wx, double wy, double wz) {
	box3d_vec3 out;
	if (!box3d_body_get_local_point(wbs_pack_u64(hi, lo), (box3d_pos_scalar)wx, (box3d_pos_scalar)wy, (box3d_pos_scalar)wz, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_world_point")
int32_t box3d_wasm_body_get_world_point(uint32_t hi, uint32_t lo, float lx, float ly, float lz) {
	box3d_pos_scalar ox = 0, oy = 0, oz = 0;
	if (!box3d_body_get_world_point(wbs_pack_u64(hi, lo), lx, ly, lz, &ox, &oy, &oz)) return 0;
	wbs_write_f64(0, (double)ox);
	wbs_write_f64(8, (double)oy);
	wbs_write_f64(16, (double)oz);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_local_vector")
int32_t box3d_wasm_body_get_local_vector(uint32_t hi, uint32_t lo, float wx, float wy, float wz) {
	box3d_vec3 out;
	if (!box3d_body_get_local_vector(wbs_pack_u64(hi, lo), wx, wy, wz, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_world_vector")
int32_t box3d_wasm_body_get_world_vector(uint32_t hi, uint32_t lo, float lx, float ly, float lz) {
	box3d_vec3 out;
	if (!box3d_body_get_world_vector(wbs_pack_u64(hi, lo), lx, ly, lz, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_local_point_velocity")
int32_t box3d_wasm_body_get_local_point_velocity(uint32_t hi, uint32_t lo, float lx, float ly, float lz) {
	box3d_vec3 out;
	if (!box3d_body_get_local_point_velocity(wbs_pack_u64(hi, lo), lx, ly, lz, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_world_point_velocity")
int32_t box3d_wasm_body_get_world_point_velocity(uint32_t hi, uint32_t lo, double wx, double wy, double wz) {
	box3d_vec3 out;
	if (!box3d_body_get_world_point_velocity(wbs_pack_u64(hi, lo), (box3d_pos_scalar)wx, (box3d_pos_scalar)wy, (box3d_pos_scalar)wz, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_local_rotational_inertia")
int32_t box3d_wasm_body_get_local_rotational_inertia(uint32_t hi, uint32_t lo) {
	box3d_matrix3 out;
	if (!box3d_body_get_local_rotational_inertia(wbs_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_inverse_mass")
int32_t box3d_wasm_body_get_inverse_mass(uint32_t hi, uint32_t lo) {
	float v = 0;
	if (!box3d_body_get_inverse_mass(wbs_pack_u64(hi, lo), &v)) return 0;
	wbs_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_world_inverse_rotational_inertia")
int32_t box3d_wasm_body_get_world_inverse_rotational_inertia(uint32_t hi, uint32_t lo) {
	box3d_matrix3 out;
	if (!box3d_body_get_world_inverse_rotational_inertia(wbs_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_local_center_of_mass")
int32_t box3d_wasm_body_get_local_center_of_mass(uint32_t hi, uint32_t lo) {
	box3d_vec3 out;
	if (!box3d_body_get_local_center_of_mass(wbs_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_mass_data")
int32_t box3d_wasm_body_get_mass_data(uint32_t hi, uint32_t lo) {
	box3d_mass_data out;
	if (!box3d_body_get_mass_data(wbs_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_mass_data")
int32_t box3d_wasm_body_set_mass_data(uint32_t hi, uint32_t lo) {
	box3d_mass_data in;
	memcpy(&in, box3d_wasm_scratch_raw(), sizeof(in));
	return box3d_body_set_mass_data(wbs_pack_u64(hi, lo), &in);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_linear_damping")
int32_t box3d_wasm_body_get_linear_damping(uint32_t hi, uint32_t lo) {
	float v = 0;
	if (!box3d_body_get_linear_damping(wbs_pack_u64(hi, lo), &v)) return 0;
	wbs_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_linear_damping")
int32_t box3d_wasm_body_set_linear_damping(uint32_t hi, uint32_t lo, float damping) {
	return box3d_body_set_linear_damping(wbs_pack_u64(hi, lo), damping) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_angular_damping")
int32_t box3d_wasm_body_get_angular_damping(uint32_t hi, uint32_t lo) {
	float v = 0;
	if (!box3d_body_get_angular_damping(wbs_pack_u64(hi, lo), &v)) return 0;
	wbs_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_angular_damping")
int32_t box3d_wasm_body_set_angular_damping(uint32_t hi, uint32_t lo, float damping) {
	return box3d_body_set_angular_damping(wbs_pack_u64(hi, lo), damping) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_gravity_scale")
int32_t box3d_wasm_body_get_gravity_scale(uint32_t hi, uint32_t lo) {
	float v = 0;
	if (!box3d_body_get_gravity_scale(wbs_pack_u64(hi, lo), &v)) return 0;
	wbs_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_gravity_scale")
int32_t box3d_wasm_body_set_gravity_scale(uint32_t hi, uint32_t lo, float scale) {
	return box3d_body_set_gravity_scale(wbs_pack_u64(hi, lo), scale) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_enable_sleep")
int32_t box3d_wasm_body_enable_sleep(uint32_t hi, uint32_t lo, int32_t enable) {
	return box3d_body_enable_sleep(wbs_pack_u64(hi, lo), enable != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_is_sleep_enabled")
int32_t box3d_wasm_body_is_sleep_enabled(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_body_is_sleep_enabled(wbs_pack_u64(hi, lo), &v)) return -1;
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_sleep_threshold")
int32_t box3d_wasm_body_get_sleep_threshold(uint32_t hi, uint32_t lo) {
	float v = 0;
	if (!box3d_body_get_sleep_threshold(wbs_pack_u64(hi, lo), &v)) return 0;
	wbs_write_f32(0, v);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_sleep_threshold")
int32_t box3d_wasm_body_set_sleep_threshold(uint32_t hi, uint32_t lo, float threshold) {
	return box3d_body_set_sleep_threshold(wbs_pack_u64(hi, lo), threshold) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_is_enabled")
int32_t box3d_wasm_body_is_enabled(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_body_is_enabled(wbs_pack_u64(hi, lo), &v)) return -1;
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_disable")
int32_t box3d_wasm_body_disable(uint32_t hi, uint32_t lo) {
	return box3d_body_disable(wbs_pack_u64(hi, lo)) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_enable")
int32_t box3d_wasm_body_enable(uint32_t hi, uint32_t lo) {
	return box3d_body_enable(wbs_pack_u64(hi, lo)) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_motion_locks")
int32_t box3d_wasm_body_get_motion_locks(uint32_t hi, uint32_t lo) {
	uint8_t mask = 0;
	if (!box3d_body_get_motion_locks(wbs_pack_u64(hi, lo), &mask)) return -1;
	return (int32_t)mask;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_motion_locks")
int32_t box3d_wasm_body_set_motion_locks(uint32_t hi, uint32_t lo, int32_t mask6) {
	return box3d_body_set_motion_locks(wbs_pack_u64(hi, lo), (uint8_t)mask6);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_is_bullet")
int32_t box3d_wasm_body_is_bullet(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_body_is_bullet(wbs_pack_u64(hi, lo), &v)) return -1;
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_bullet")
int32_t box3d_wasm_body_set_bullet(uint32_t hi, uint32_t lo, int32_t flag) {
	return box3d_body_set_bullet(wbs_pack_u64(hi, lo), flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_enable_contact_recycling")
int32_t box3d_wasm_body_enable_contact_recycling(uint32_t hi, uint32_t lo, int32_t flag) {
	return box3d_body_enable_contact_recycling(wbs_pack_u64(hi, lo), flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_is_contact_recycling_enabled")
int32_t box3d_wasm_body_is_contact_recycling_enabled(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_body_is_contact_recycling_enabled(wbs_pack_u64(hi, lo), &v)) return -1;
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_compute_aabb")
int32_t box3d_wasm_body_compute_aabb(uint32_t hi, uint32_t lo) {
	box3d_aabb out;
	if (!box3d_body_compute_aabb(wbs_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_closest_point")
int32_t box3d_wasm_body_get_closest_point(uint32_t hi, uint32_t lo, float tx, float ty, float tz) {
	box3d_vec3 pt;
	float dist = 0;
	if (!box3d_body_get_closest_point(wbs_pack_u64(hi, lo), tx, ty, tz, &pt, &dist)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &pt, sizeof(pt));
	wbs_write_f32(12, dist);
	return 1;
}

// Shape extensions

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_density")
int32_t box3d_wasm_shape_set_density(uint32_t hi, uint32_t lo, float density, int32_t updateBodyMass) {
	return box3d_shape_set_density(wbs_pack_u64(hi, lo), density, updateBodyMass != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_surface_material")
int32_t box3d_wasm_shape_get_surface_material(uint32_t hi, uint32_t lo) {
	box3d_surface_material out;
	int32_t st = box3d_shape_get_surface_material(wbs_pack_u64(hi, lo), &out);
	if (st == BOX3D_STATUS_OK) {
		memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_surface_material")
int32_t box3d_wasm_shape_set_surface_material(uint32_t hi, uint32_t lo) {
	box3d_surface_material in;
	memcpy(&in, box3d_wasm_scratch_raw(), sizeof(in));
	return box3d_shape_set_surface_material(wbs_pack_u64(hi, lo), &in);
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_mesh_material_count")
int32_t box3d_wasm_shape_get_mesh_material_count(uint32_t hi, uint32_t lo) {
	int32_t n = 0;
	if (!box3d_shape_get_mesh_material_count(wbs_pack_u64(hi, lo), &n)) return -1;
	return n;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_mesh_surface_material")
int32_t box3d_wasm_shape_get_mesh_surface_material(uint32_t hi, uint32_t lo, int32_t index) {
	box3d_surface_material out;
	int32_t st = box3d_shape_get_mesh_surface_material(wbs_pack_u64(hi, lo), index, &out);
	if (st == BOX3D_STATUS_OK) {
		memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_mesh_material")
int32_t box3d_wasm_shape_set_mesh_material(uint32_t hi, uint32_t lo, int32_t index) {
	box3d_surface_material in;
	memcpy(&in, box3d_wasm_scratch_raw(), sizeof(in));
	return box3d_shape_set_mesh_material(wbs_pack_u64(hi, lo), index, &in);
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_filter")
int32_t box3d_wasm_shape_get_filter(uint32_t hi, uint32_t lo) {
	uint64_t cat = 0, mask = 0;
	int32_t group = 0;
	if (!box3d_shape_get_filter(wbs_pack_u64(hi, lo), &cat, &mask, &group)) return 0;
	wbs_write_u64(0, cat);
	wbs_write_u64(8, mask);
	wbs_write_i32(16, group);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_filter")
int32_t box3d_wasm_shape_set_filter(uint32_t hi, uint32_t lo, int32_t invokeContacts) {
	uint64_t cat = wbs_read_u64(0);
	uint64_t mask = wbs_read_u64(8);
	int32_t group = wbs_read_i32(16);
	return box3d_shape_set_filter(wbs_pack_u64(hi, lo), cat, mask, group, invokeContacts != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_enable_pre_solve_events")
int32_t box3d_wasm_shape_enable_pre_solve_events(uint32_t hi, uint32_t lo, int32_t flag) {
	return box3d_shape_enable_pre_solve_events(wbs_pack_u64(hi, lo), flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_are_pre_solve_events_enabled")
int32_t box3d_wasm_shape_are_pre_solve_events_enabled(uint32_t hi, uint32_t lo) {
	bool v = false;
	if (!box3d_shape_are_pre_solve_events_enabled(wbs_pack_u64(hi, lo), &v)) return -1;
	return v ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_ray_cast")
int32_t box3d_wasm_shape_ray_cast(uint32_t hi, uint32_t lo) {
	box3d_pos_scalar ox = (box3d_pos_scalar)wbs_read_f64(0);
	box3d_pos_scalar oy = (box3d_pos_scalar)wbs_read_f64(8);
	box3d_pos_scalar oz = (box3d_pos_scalar)wbs_read_f64(16);
	float tx = wbs_read_f32(24);
	float ty = wbs_read_f32(28);
	float tz = wbs_read_f32(32);

	box3d_ray_result res;
	memset(&res, 0, sizeof(res));
	if (!box3d_shape_ray_cast(wbs_pack_u64(hi, lo), ox, oy, oz, tx, ty, tz, &res)) {
		return 0;
	}
	if (!res.hit) {
		return 1;
	}
	wbs_write_i32(0, res.shapeIndex1);
	wbs_write_u16(4, res.shapeWorld0);
	wbs_write_u16(6, res.shapeGeneration);
	wbs_write_f64(8, (double)res.pointX);
	wbs_write_f64(16, (double)res.pointY);
	wbs_write_f64(24, (double)res.pointZ);
	wbs_write_f32(32, res.normalX);
	wbs_write_f32(36, res.normalY);
	wbs_write_f32(40, res.normalZ);
	wbs_write_f32(44, res.fraction);
	wbs_write_u64(48, res.userMaterialId);
	wbs_write_i32(56, res.triangleIndex);
	wbs_write_i32(60, res.childIndex);
	return 2;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_sphere")
int32_t box3d_wasm_shape_get_sphere(uint32_t hi, uint32_t lo) {
	float cx = 0, cy = 0, cz = 0, r = 0;
	int32_t st = box3d_shape_get_sphere(wbs_pack_u64(hi, lo), &cx, &cy, &cz, &r);
	if (st == BOX3D_STATUS_OK) {
		wbs_write_f32(0, cx);
		wbs_write_f32(4, cy);
		wbs_write_f32(8, cz);
		wbs_write_f32(12, r);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_capsule")
int32_t box3d_wasm_shape_get_capsule(uint32_t hi, uint32_t lo) {
	float c1x = 0, c1y = 0, c1z = 0, c2x = 0, c2y = 0, c2z = 0, r = 0;
	int32_t st = box3d_shape_get_capsule(wbs_pack_u64(hi, lo), &c1x, &c1y, &c1z, &c2x, &c2y, &c2z, &r);
	if (st == BOX3D_STATUS_OK) {
		wbs_write_f32(0, c1x);
		wbs_write_f32(4, c1y);
		wbs_write_f32(8, c1z);
		wbs_write_f32(12, c2x);
		wbs_write_f32(16, c2y);
		wbs_write_f32(20, c2z);
		wbs_write_f32(24, r);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_mesh_scale")
int32_t box3d_wasm_shape_get_mesh_scale(uint32_t hi, uint32_t lo) {
	float sx = 0, sy = 0, sz = 0;
	int32_t st = box3d_shape_get_mesh_scale(wbs_pack_u64(hi, lo), &sx, &sy, &sz);
	if (st == BOX3D_STATUS_OK) {
		wbs_write_f32(0, sx);
		wbs_write_f32(4, sy);
		wbs_write_f32(8, sz);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_sphere")
int32_t box3d_wasm_shape_set_sphere(uint32_t hi, uint32_t lo, float cx, float cy, float cz, float r) {
	return box3d_shape_set_sphere(wbs_pack_u64(hi, lo), cx, cy, cz, r) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_capsule")
int32_t box3d_wasm_shape_set_capsule(uint32_t hi, uint32_t lo, float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r) {
	return box3d_shape_set_capsule(wbs_pack_u64(hi, lo), c1x, c1y, c1z, c2x, c2y, c2z, r) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_hull")
int32_t box3d_wasm_shape_set_hull(uint32_t hi, uint32_t lo, int32_t hullSlot) {
	return box3d_shape_set_hull(wbs_pack_u64(hi, lo), hullSlot);
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_mesh")
int32_t box3d_wasm_shape_set_mesh(uint32_t hi, uint32_t lo, int32_t meshSlot, float sx, float sy, float sz) {
	return box3d_shape_set_mesh(wbs_pack_u64(hi, lo), meshSlot, sx, sy, sz);
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_aabb")
int32_t box3d_wasm_shape_get_aabb(uint32_t hi, uint32_t lo) {
	box3d_aabb out;
	if (!box3d_shape_get_aabb(wbs_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_compute_mass_data")
int32_t box3d_wasm_shape_compute_mass_data(uint32_t hi, uint32_t lo) {
	box3d_mass_data out;
	if (!box3d_shape_compute_mass_data(wbs_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_closest_point")
int32_t box3d_wasm_shape_get_closest_point(uint32_t hi, uint32_t lo, float tx, float ty, float tz) {
	box3d_vec3 out;
	int32_t st = box3d_shape_get_closest_point(wbs_pack_u64(hi, lo), tx, ty, tz, &out);
	if (st == BOX3D_STATUS_OK) {
		memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_apply_wind")
int32_t box3d_wasm_shape_apply_wind(uint32_t hi, uint32_t lo, float wx, float wy, float wz, float drag, float lift, float maxSpeed, int32_t wake) {
	return box3d_shape_apply_wind(wbs_pack_u64(hi, lo), wx, wy, wz, drag, lift, maxSpeed, wake != 0) ? 1 : 0;
}

#endif

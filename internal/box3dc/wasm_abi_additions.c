// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

typedef int box3d_wasm_abi_additions_nonempty_tu;

#if defined(__wasi__)

#include "bridge.h"

#include <stdint.h>
#include <string.h>

#define BOX3D_WASM_EXPORT(name) __attribute__((export_name(name)))

// The scratch buffer is 512 bytes; a single-threaded world never returns more than a few tasks.
#define BOX3D_WASM_STEP_TASK_CAP 16

extern uint8_t* box3d_wasm_scratch_raw(void);

static inline uint64_t add_pack_u64(uint32_t hi, uint32_t lo) {
	return ((uint64_t)hi << 32) | (uint64_t)lo;
}

static inline void add_write_f32(uint32_t off, float v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline void add_write_i32(uint32_t off, int32_t v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline float add_read_f32(uint32_t off) {
	float v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

static inline double add_read_f64(uint32_t off) {
	double v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

BOX3D_WASM_EXPORT("box3d_wasm_get_max_manifold_points")
int32_t box3d_wasm_get_max_manifold_points(void) {
	return box3d_get_max_manifold_points();
}

BOX3D_WASM_EXPORT("box3d_wasm_is_avx2_available")
int32_t box3d_wasm_is_avx2_available(void) {
	return box3d_is_avx2_available() ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_restitution_iterations")
int32_t box3d_wasm_world_set_restitution_iterations(uint32_t packedWorldId, int32_t iterations) {
	return box3d_world_set_restitution_iterations(packedWorldId, iterations) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_restitution_iterations")
int32_t box3d_wasm_world_get_restitution_iterations(uint32_t packedWorldId) {
	int32_t out = 0;
	if (!box3d_world_get_restitution_iterations(packedWorldId, &out)) return -1;
	return out;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_enable_restitution_propagation")
int32_t box3d_wasm_world_enable_restitution_propagation(uint32_t packedWorldId, int32_t flag) {
	return box3d_world_enable_restitution_propagation(packedWorldId, flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_is_restitution_propagation_enabled")
int32_t box3d_wasm_world_is_restitution_propagation_enabled(uint32_t packedWorldId) {
	bool out = false;
	if (!box3d_world_is_restitution_propagation_enabled(packedWorldId, &out)) return -1;
	return out ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_set_isotropic_inertia_tolerance")
int32_t box3d_wasm_world_set_isotropic_inertia_tolerance(uint32_t packedWorldId, float tolerance) {
	return box3d_world_set_isotropic_inertia_tolerance(packedWorldId, tolerance) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_isotropic_inertia_tolerance")
int32_t box3d_wasm_world_get_isotropic_inertia_tolerance(uint32_t packedWorldId) {
	float out = 0.0f;
	if (!box3d_world_get_isotropic_inertia_tolerance(packedWorldId, &out)) return 0;
	add_write_f32(0, out);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_enable_sse2_fallback")
int32_t box3d_wasm_world_enable_sse2_fallback(uint32_t packedWorldId, int32_t flag) {
	return box3d_world_enable_sse2_fallback(packedWorldId, flag != 0) ? 1 : 0;
}

// Scratch layout on return: i32 count at 0, i32 joinCount at 4, then 24-byte box3d_step_task
// records from offset 8 as [tasks..., joinTasks...].
static int32_t add_finish_step_batch(int32_t status, const box3d_step_task* tasks, int32_t count, int32_t joinCount) {
	add_write_i32(0, count);
	add_write_i32(4, joinCount);
	if (status == BOX3D_STATUS_OK && count + joinCount > 0) {
		memcpy(box3d_wasm_scratch_raw() + 8, tasks, (size_t)(count + joinCount) * sizeof(box3d_step_task));
	}
	return status;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_begin_step")
int32_t box3d_wasm_world_begin_step(uint32_t packedWorldId, float dt, int32_t substeps) {
	box3d_step_task tasks[BOX3D_WASM_STEP_TASK_CAP];
	int32_t count = 0, joinCount = 0;
	int32_t status = box3d_world_begin_step(packedWorldId, dt, substeps, tasks, BOX3D_WASM_STEP_TASK_CAP, &count, &joinCount);
	return add_finish_step_batch(status, tasks, count, joinCount);
}

BOX3D_WASM_EXPORT("box3d_wasm_world_continue_step")
int32_t box3d_wasm_world_continue_step(uint32_t packedWorldId) {
	box3d_step_task tasks[BOX3D_WASM_STEP_TASK_CAP];
	int32_t count = 0, joinCount = 0;
	int32_t status = box3d_world_continue_step(packedWorldId, tasks, BOX3D_WASM_STEP_TASK_CAP, &count, &joinCount);
	return add_finish_step_batch(status, tasks, count, joinCount);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_set_safety_factor")
int32_t box3d_wasm_body_set_safety_factor(uint32_t hi, uint32_t lo, float safetyFactor) {
	return box3d_body_set_safety_factor(add_pack_u64(hi, lo), safetyFactor) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_safety_factor")
int32_t box3d_wasm_body_get_safety_factor(uint32_t hi, uint32_t lo) {
	float out = 0.0f;
	if (!box3d_body_get_safety_factor(add_pack_u64(hi, lo), &out)) return 0;
	add_write_f32(0, out);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_allow_fast_rotation")
int32_t box3d_wasm_body_allow_fast_rotation(uint32_t hi, uint32_t lo, int32_t flag) {
	return box3d_body_allow_fast_rotation(add_pack_u64(hi, lo), flag != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_is_fast_rotation_allowed")
int32_t box3d_wasm_body_is_fast_rotation_allowed(uint32_t hi, uint32_t lo) {
	bool out = false;
	if (!box3d_body_is_fast_rotation_allowed(add_pack_u64(hi, lo), &out)) return -1;
	return out ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_min_extent")
int32_t box3d_wasm_body_get_min_extent(uint32_t hi, uint32_t lo) {
	float out = 0.0f;
	if (!box3d_body_get_min_extent(add_pack_u64(hi, lo), &out)) return 0;
	add_write_f32(0, out);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_max_extent")
int32_t box3d_wasm_body_get_max_extent(uint32_t hi, uint32_t lo) {
	box3d_vec3 out;
	if (!box3d_body_get_max_extent(add_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_max_extent_origin")
int32_t box3d_wasm_body_get_max_extent_origin(uint32_t hi, uint32_t lo) {
	box3d_vec3 out;
	if (!box3d_body_get_max_extent_origin(add_pack_u64(hi, lo), &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_set_name")
int32_t box3d_wasm_shape_set_name(uint32_t hi, uint32_t lo) {
	uint8_t* sc = box3d_wasm_scratch_raw();
	sc[63] = 0;
	return box3d_shape_set_name(add_pack_u64(hi, lo), (const char*)sc) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_name")
int32_t box3d_wasm_shape_get_name(uint32_t hi, uint32_t lo) {
	uint8_t* sc = box3d_wasm_scratch_raw();
	memset(sc, 0, 64);
	return box3d_shape_get_name(add_pack_u64(hi, lo), (char*)sc, 64) ? 1 : 0;
}

// Scratch layout on entry: f64 water position x/y/z at 0/8/16, f32 normal x/y/z at 24/28/32,
// f32 density at 36, f32 water velocity x/y/z at 40/44/48, f32 linearDrag at 52, f32 angularDrag at 56.
BOX3D_WASM_EXPORT("box3d_wasm_shape_apply_buoyancy")
int32_t box3d_wasm_shape_apply_buoyancy(uint32_t hi, uint32_t lo, int32_t wake) {
	box3d_pos_scalar px = (box3d_pos_scalar)add_read_f64(0);
	box3d_pos_scalar py = (box3d_pos_scalar)add_read_f64(8);
	box3d_pos_scalar pz = (box3d_pos_scalar)add_read_f64(16);
	return box3d_shape_apply_buoyancy(
		add_pack_u64(hi, lo),
		add_read_f32(24), add_read_f32(28), add_read_f32(32),
		px, py, pz,
		add_read_f32(36),
		add_read_f32(40), add_read_f32(44), add_read_f32(48),
		add_read_f32(52), add_read_f32(56),
		wake != 0);
}

#endif

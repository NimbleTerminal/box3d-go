// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

typedef int box3d_wasm_abi_joints_nonempty_tu;

#if defined(__wasi__)

#include "bridge.h"

#include <stdint.h>
#include <string.h>

#define BOX3D_WASM_EXPORT(name) __attribute__((export_name(name)))

// Dedicated 512-byte aligned buffer for joint creation definitions and return values.
static uint8_t g_wasm_jnt_buf[512] __attribute__((aligned(16)));

BOX3D_WASM_EXPORT("box3d_wasm_jnt_buf")
uint8_t* box3d_wasm_jnt_buf(void) {
	return g_wasm_jnt_buf;
}

static inline uint64_t jnt_pack_u64(uint32_t hi, uint32_t lo) {
	return ((uint64_t)hi << 32) | (uint64_t)lo;
}

static inline void jnt_write_f32(uint32_t off, float v) {
	memcpy(g_wasm_jnt_buf + off, &v, sizeof(v));
}

static inline void jnt_write_u64(uint32_t off, uint64_t v) {
	memcpy(g_wasm_jnt_buf + off, &v, sizeof(v));
}

// Creation: caller writes the typed box3d_*_joint_def at offset 0 of g_wasm_jnt_buf;
// on BOX3D_STATUS_OK, packedJointId (uint64) is written at offset 256.
BOX3D_WASM_EXPORT("box3d_wasm_create_joint")
int32_t box3d_wasm_create_joint(uint32_t packedWorldId, int32_t jointType) {
	uint64_t outPacked = 0;
	int32_t st;
	switch (jointType) {
	case (int32_t)b3_parallelJoint: {
		box3d_parallel_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_parallel_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_distanceJoint: {
		box3d_distance_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_distance_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_filterJoint: {
		box3d_joint_base_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_filter_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_motorJoint: {
		box3d_motor_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_motor_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_prismaticJoint: {
		box3d_prismatic_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_prismatic_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_revoluteJoint: {
		box3d_revolute_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_revolute_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_sphericalJoint: {
		box3d_spherical_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_spherical_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_weldJoint: {
		box3d_weld_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_weld_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_wheelJoint: {
		box3d_wheel_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_wheel_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_motionLockJoint: {
		box3d_motion_lock_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_motion_lock_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_moverJoint: {
		box3d_mover_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_mover_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_pogoJoint: {
		box3d_pogo_joint_def d;
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_pogo_joint(packedWorldId, &d, &outPacked);
		break;
	}
	case (int32_t)b3_tireJoint: {
		box3d_tire_joint_def d;
		_Static_assert(sizeof(d) <= 256, "joint defs must fit below the id slot at offset 256");
		memcpy(&d, g_wasm_jnt_buf, sizeof(d));
		st = box3d_create_tire_joint(packedWorldId, &d, &outPacked);
		break;
	}
	default:
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	if (st == BOX3D_STATUS_OK) {
		jnt_write_u64(256, outPacked);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_destroy_joint")
int32_t box3d_wasm_destroy_joint(uint32_t jHi, uint32_t jLo, int32_t wakeAttached) {
	return box3d_destroy_joint(jnt_pack_u64(jHi, jLo), wakeAttached != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_is_valid")
int32_t box3d_wasm_joint_is_valid(uint32_t jHi, uint32_t jLo) {
	return box3d_joint_is_valid(jnt_pack_u64(jHi, jLo)) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_get_type")
int32_t box3d_wasm_joint_get_type(uint32_t jHi, uint32_t jLo) {
	int32_t t = 0;
	int32_t st = box3d_joint_get_type(jnt_pack_u64(jHi, jLo), &t);
	if (st == BOX3D_STATUS_OK) {
		memcpy(g_wasm_jnt_buf, &t, sizeof(t));
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_get_body")
int32_t box3d_wasm_joint_get_body(uint32_t jHi, uint32_t jLo, int32_t isB) {
	uint64_t b = 0;
	uint64_t jid = jnt_pack_u64(jHi, jLo);
	int32_t st = isB ? box3d_joint_get_body_b(jid, &b) : box3d_joint_get_body_a(jid, &b);
	if (st == BOX3D_STATUS_OK) {
		jnt_write_u64(0, b);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_get_local_frame")
int32_t box3d_wasm_joint_get_local_frame(uint32_t jHi, uint32_t jLo, int32_t isB) {
	float px = 0, py = 0, pz = 0, qx = 0, qy = 0, qz = 0, qw = 1;
	int32_t st = box3d_joint_get_local_frame(jnt_pack_u64(jHi, jLo), isB != 0, &px, &py, &pz, &qx, &qy, &qz, &qw);
	if (st == BOX3D_STATUS_OK) {
		jnt_write_f32(0, px); jnt_write_f32(4, py); jnt_write_f32(8, pz);
		jnt_write_f32(12, qx); jnt_write_f32(16, qy); jnt_write_f32(20, qz); jnt_write_f32(24, qw);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_set_local_frame")
int32_t box3d_wasm_joint_set_local_frame(uint32_t jHi, uint32_t jLo, int32_t isB, float px, float py, float pz, float qx, float qy, float qz, float qw) {
	return box3d_joint_set_local_frame(jnt_pack_u64(jHi, jLo), isB != 0, px, py, pz, qx, qy, qz, qw);
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_wake_bodies")
int32_t box3d_wasm_joint_wake_bodies(uint32_t jHi, uint32_t jLo) {
	return box3d_joint_wake_bodies(jnt_pack_u64(jHi, jLo));
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_tire_set_contact")
int32_t box3d_wasm_joint_tire_set_contact(uint32_t jHi, uint32_t jLo, float px, float py, float pz, float nx, float ny, float nz) {
	return box3d_joint_tire_set_contact(jnt_pack_u64(jHi, jLo), px, py, pz, nx, ny, nz);
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_get_bool")
int32_t box3d_wasm_joint_get_bool(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op) {
	bool v = false;
	int32_t st = box3d_joint_get_bool(jnt_pack_u64(jHi, jLo), expectedType, op, &v);
	g_wasm_jnt_buf[0] = v ? 1 : 0;
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_set_bool")
int32_t box3d_wasm_joint_set_bool(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op, int32_t val) {
	return box3d_joint_set_bool(jnt_pack_u64(jHi, jLo), expectedType, op, val != 0);
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_get_f32")
int32_t box3d_wasm_joint_get_f32(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op) {
	float v = 0;
	int32_t st = box3d_joint_get_f32(jnt_pack_u64(jHi, jLo), expectedType, op, &v);
	if (st == BOX3D_STATUS_OK) {
		jnt_write_f32(0, v);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_set_f32")
int32_t box3d_wasm_joint_set_f32(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op, float val) {
	return box3d_joint_set_f32(jnt_pack_u64(jHi, jLo), expectedType, op, val);
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_get_f32x2")
int32_t box3d_wasm_joint_get_f32x2(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op) {
	float a = 0, b = 0;
	int32_t st = box3d_joint_get_f32x2(jnt_pack_u64(jHi, jLo), expectedType, op, &a, &b);
	if (st == BOX3D_STATUS_OK) {
		jnt_write_f32(0, a);
		jnt_write_f32(4, b);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_set_f32x2")
int32_t box3d_wasm_joint_set_f32x2(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op, float a, float b) {
	return box3d_joint_set_f32x2(jnt_pack_u64(jHi, jLo), expectedType, op, a, b);
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_get_vec3")
int32_t box3d_wasm_joint_get_vec3(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op) {
	box3d_vec3 v = {0, 0, 0};
	int32_t st = box3d_joint_get_vec3(jnt_pack_u64(jHi, jLo), expectedType, op, &v);
	if (st == BOX3D_STATUS_OK) {
		jnt_write_f32(0, v.x);
		jnt_write_f32(4, v.y);
		jnt_write_f32(8, v.z);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_set_vec3")
int32_t box3d_wasm_joint_set_vec3(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op, float x, float y, float z) {
	return box3d_joint_set_vec3(jnt_pack_u64(jHi, jLo), expectedType, op, x, y, z);
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_get_quat")
int32_t box3d_wasm_joint_get_quat(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op) {
	float x = 0, y = 0, z = 0, w = 1;
	int32_t st = box3d_joint_get_quat(jnt_pack_u64(jHi, jLo), expectedType, op, &x, &y, &z, &w);
	if (st == BOX3D_STATUS_OK) {
		jnt_write_f32(0, x);
		jnt_write_f32(4, y);
		jnt_write_f32(8, z);
		jnt_write_f32(12, w);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_joint_set_quat")
int32_t box3d_wasm_joint_set_quat(uint32_t jHi, uint32_t jLo, int32_t expectedType, int32_t op, float x, float y, float z, float w) {
	return box3d_joint_set_quat(jnt_pack_u64(jHi, jLo), expectedType, op, x, y, z, w);
}

BOX3D_WASM_EXPORT("box3d_wasm_world_get_joint_event_count")
int32_t box3d_wasm_world_get_joint_event_count(uint32_t packedWorldId) {
	int32_t cnt = 0;
	if (!box3d_world_get_joint_event_count(packedWorldId, &cnt)) return -1;
	return cnt;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_read_joint_events")
int32_t box3d_wasm_world_read_joint_events(uint32_t packedWorldId, uint64_t* dstPtr, int32_t maxCount) {
	return box3d_world_read_joint_events(packedWorldId, dstPtr, maxCount);
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_joint_count")
int32_t box3d_wasm_body_get_joint_count(uint32_t bHi, uint32_t bLo) {
	int32_t cnt = 0;
	if (!box3d_body_get_joint_count(jnt_pack_u64(bHi, bLo), &cnt)) return -1;
	return cnt;
}

BOX3D_WASM_EXPORT("box3d_wasm_body_get_joints")
int32_t box3d_wasm_body_get_joints(uint32_t bHi, uint32_t bLo, uint64_t* dstPtr, int32_t maxCount) {
	return box3d_body_get_joints(jnt_pack_u64(bHi, bLo), dstPtr, maxCount);
}

#endif

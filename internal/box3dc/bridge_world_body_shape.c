// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

#include "bridge.h"

#include "box3d/base.h"
#include "box3d/collision.h"
#include "box3d/constants.h"

#include <float.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#if defined(__wasi__)
__attribute__((import_module("env"), import_name("box3d_host_callback")))
extern int32_t box3d_host_callback(int32_t kind, int32_t ctxOrWorld0, void* payload, int32_t payloadSize);

int32_t box3d_invoke_host_callback(int32_t kind, int32_t ctxOrWorld0, void* payload, int32_t payloadSize) {
	return box3d_host_callback(kind, ctxOrWorld0, payload, payloadSize);
}
#else
extern int32_t box3dcHostCallback(int32_t kind, int32_t ctxOrWorld0, void* payload, int32_t payloadSize);

int32_t box3d_invoke_host_callback(int32_t kind, int32_t ctxOrWorld0, void* payload, int32_t payloadSize) {
	return box3dcHostCallback(kind, ctxOrWorld0, payload, payloadSize);
}
#endif

static inline void box3d_put_u64_le(uint8_t* p, uint64_t v) {
	memcpy(p, &v, sizeof(v));
}

static inline uint64_t box3d_get_u64_le(const uint8_t* p) {
	uint64_t v;
	memcpy(&v, p, sizeof(v));
	return v;
}

static inline void box3d_put_f64_le(uint8_t* p, double v) {
	memcpy(p, &v, sizeof(v));
}

static inline void box3d_put_f32_le(uint8_t* p, float v) {
	memcpy(p, &v, sizeof(v));
}

static inline float box3d_get_f32_le(const uint8_t* p) {
	float v;
	memcpy(&v, p, sizeof(v));
	return v;
}

static inline void box3d_put_i32_le(uint8_t* p, int32_t v) {
	memcpy(p, &v, sizeof(v));
}

// ---------------------------------------------------------------------------
// Global callbacks: Assert, Log, Allocator hooks
// ---------------------------------------------------------------------------

static int box3d_fallback_assert_fcn(const char* condition, const char* fileName, int lineNumber) {
	printf("BOX3D ASSERTION: %s, %s, line %d\n", condition ? condition : "", fileName ? fileName : "", lineNumber);
	return 1;
}

static int box3d_bridge_assert_fcn(const char* condition, const char* fileName, int lineNumber) {
	uint8_t buf[260];
	memset(buf, 0, sizeof(buf));
	box3d_put_i32_le(buf + 0, (int32_t)lineNumber);
	if (condition != NULL) {
		strncpy((char*)(buf + 4), condition, 127);
	}
	if (fileName != NULL) {
		strncpy((char*)(buf + 132), fileName, 127);
	}
	return (int)box3d_invoke_host_callback(BOX3D_CB_ASSERT, 0, buf, (int32_t)sizeof(buf));
}

static void box3d_fallback_log_fcn(const char* message) {
	printf("Box3D: %s\n", message ? message : "");
}

static void box3d_bridge_log_fcn(const char* message) {
	uint8_t buf[256];
	memset(buf, 0, sizeof(buf));
	if (message != NULL) {
		strncpy((char*)buf, message, 255);
	}
	(void)box3d_invoke_host_callback(BOX3D_CB_LOG, 0, buf, (int32_t)sizeof(buf));
}

static void* box3d_bridge_alloc_fcn(size_t size, int32_t alignment) {
	uint8_t buf[8];
	box3d_put_i32_le(buf + 0, size > (size_t)INT32_MAX ? INT32_MAX : (int32_t)size);
	box3d_put_i32_le(buf + 4, alignment);
	(void)box3d_invoke_host_callback(BOX3D_CB_ALLOC, 0, buf, 8);

	size_t align = alignment > (int32_t)sizeof(void*) ? (size_t)alignment : sizeof(void*);
	if ((align & (align - 1)) != 0) {
		size_t p2 = sizeof(void*);
		while (p2 < align) p2 <<= 1;
		align = p2;
	}
	size_t sz = size > 0 ? size : 1u;
	size_t total = sz + align + sizeof(void*);
	uint8_t* raw = (uint8_t*)malloc(total);
	if (raw == NULL) {
		return NULL;
	}
	uintptr_t start = (uintptr_t)(raw + sizeof(void*));
	uintptr_t aligned = (start + (align - 1)) & ~(uintptr_t)(align - 1);
	((void**)aligned)[-1] = raw;
	return (void*)aligned;
}

static void box3d_bridge_free_fcn(void* mem, size_t size) {
	(void)size;
	if (mem == NULL) {
		return;
	}
	uint8_t buf[4] = { 0 };
	(void)box3d_invoke_host_callback(BOX3D_CB_FREE, 0, buf, 4);
	void* raw = ((void**)mem)[-1];
	free(raw);
}

void box3d_set_length_units_per_meter(float lengthUnits) {
	b3SetLengthUnitsPerMeter(lengthUnits);
}

float box3d_get_length_units_per_meter(void) {
	return b3GetLengthUnitsPerMeter();
}

int32_t box3d_get_max_world_count(void) {
	return (int32_t)b3GetMaxWorldCount();
}

void box3d_set_assert_enabled(bool enable) {
	b3SetAssertFcn(enable ? box3d_bridge_assert_fcn : box3d_fallback_assert_fcn);
}

void box3d_set_log_enabled(bool enable) {
	b3SetLogFcn(enable ? box3d_bridge_log_fcn : box3d_fallback_log_fcn);
}

bool box3d_set_allocator_hooks_enabled(bool enable) {
	if (b3GetByteCount() != 0) {
		return false;
	}
	if (enable) {
		b3SetAllocator(box3d_bridge_alloc_fcn, box3d_bridge_free_fcn);
	} else {
		b3SetAllocator(NULL, NULL);
	}
	return true;
}

uint64_t box3d_get_ticks(void) {
	return b3GetTicks();
}

float box3d_get_milliseconds(uint64_t ticks) {
	return b3GetMilliseconds(ticks);
}

float box3d_get_milliseconds_and_reset(uint64_t* inoutTicks) {
	return b3GetMillisecondsAndReset(inoutTicks);
}

void box3d_yield(void) {
	b3Yield();
}

void box3d_sleep(int32_t milliseconds) {
	b3Sleep((int)milliseconds);
}

uint32_t box3d_hash(uint32_t seed, const uint8_t* data, int32_t count) {
	if (count <= 0 || data == NULL) {
		return seed;
	}
	return b3Hash(seed, data, (int)count);
}

// ---------------------------------------------------------------------------
// Per-world mid-step, task, and debug-shape callbacks
// ---------------------------------------------------------------------------

static bool box3d_custom_filter_cb(b3ShapeId shapeIdA, b3ShapeId shapeIdB, void* context) {
	(void)context;
	int32_t world0 = (int32_t)shapeIdA.world0;
	uint8_t buf[16];
	box3d_put_u64_le(buf + 0, b3StoreShapeId(shapeIdA));
	box3d_put_u64_le(buf + 8, b3StoreShapeId(shapeIdB));
	return box3d_invoke_host_callback(BOX3D_CB_CUSTOM_FILTER, world0, buf, 16) != 0;
}

static bool box3d_pre_solve_cb(b3ShapeId shapeIdA, b3ShapeId shapeIdB, b3Pos point, b3Vec3 normal, void* context) {
	(void)context;
	int32_t world0 = (int32_t)shapeIdA.world0;
	uint8_t buf[56];
	memset(buf, 0, sizeof(buf));
	box3d_put_u64_le(buf + 0, b3StoreShapeId(shapeIdA));
	box3d_put_u64_le(buf + 8, b3StoreShapeId(shapeIdB));
	box3d_put_f64_le(buf + 16, (double)point.x);
	box3d_put_f64_le(buf + 24, (double)point.y);
	box3d_put_f64_le(buf + 32, (double)point.z);
	box3d_put_f32_le(buf + 40, normal.x);
	box3d_put_f32_le(buf + 44, normal.y);
	box3d_put_f32_le(buf + 48, normal.z);
	return box3d_invoke_host_callback(BOX3D_CB_PRE_SOLVE, world0, buf, 56) != 0;
}

static float box3d_dispatch_friction(int32_t world0, float frictionA, uint64_t matIdA, float frictionB, uint64_t matIdB) {
	uint8_t buf[32];
	memset(buf, 0, sizeof(buf));
	box3d_put_u64_le(buf + 0, matIdA);
	box3d_put_u64_le(buf + 8, matIdB);
	box3d_put_f32_le(buf + 16, frictionA);
	box3d_put_f32_le(buf + 20, frictionB);
	box3d_put_f32_le(buf + 24, sqrtf(frictionA * frictionB));
	(void)box3d_invoke_host_callback(BOX3D_CB_FRICTION, world0, buf, 32);
	float out = box3d_get_f32_le(buf + 24);
	if (!b3IsValidFloat(out) || out < 0.0f) {
		return 0.0f;
	}
	return out > 1.0e6f ? 1.0e6f : out;
}

static float box3d_dispatch_restitution(int32_t world0, float restA, uint64_t matIdA, float restB, uint64_t matIdB) {
	uint8_t buf[32];
	memset(buf, 0, sizeof(buf));
	box3d_put_u64_le(buf + 0, matIdA);
	box3d_put_u64_le(buf + 8, matIdB);
	box3d_put_f32_le(buf + 16, restA);
	box3d_put_f32_le(buf + 20, restB);
	box3d_put_f32_le(buf + 24, restA > restB ? restA : restB);
	(void)box3d_invoke_host_callback(BOX3D_CB_RESTITUTION, world0, buf, 32);
	float out = box3d_get_f32_le(buf + 24);
	if (!b3IsValidFloat(out) || out < 0.0f) {
		return 0.0f;
	}
	return out > 1.0f ? 1.0f : out;
}

#define BOX3D_THUNK_1(N) \
	static float box3d_fric_thunk_##N(float a, uint64_t ma, float b, uint64_t mb) { return box3d_dispatch_friction((N), a, ma, b, mb); } \
	static float box3d_rest_thunk_##N(float a, uint64_t ma, float b, uint64_t mb) { return box3d_dispatch_restitution((N), a, ma, b, mb); }
#define BOX3D_THUNK_ROW8(A,B,C,D,E,F,G,H) \
	BOX3D_THUNK_1(A) BOX3D_THUNK_1(B) BOX3D_THUNK_1(C) BOX3D_THUNK_1(D) \
	BOX3D_THUNK_1(E) BOX3D_THUNK_1(F) BOX3D_THUNK_1(G) BOX3D_THUNK_1(H)

BOX3D_THUNK_ROW8(0,1,2,3,4,5,6,7) BOX3D_THUNK_ROW8(8,9,10,11,12,13,14,15)
BOX3D_THUNK_ROW8(16,17,18,19,20,21,22,23) BOX3D_THUNK_ROW8(24,25,26,27,28,29,30,31)
BOX3D_THUNK_ROW8(32,33,34,35,36,37,38,39) BOX3D_THUNK_ROW8(40,41,42,43,44,45,46,47)
BOX3D_THUNK_ROW8(48,49,50,51,52,53,54,55) BOX3D_THUNK_ROW8(56,57,58,59,60,61,62,63)
BOX3D_THUNK_ROW8(64,65,66,67,68,69,70,71) BOX3D_THUNK_ROW8(72,73,74,75,76,77,78,79)
BOX3D_THUNK_ROW8(80,81,82,83,84,85,86,87) BOX3D_THUNK_ROW8(88,89,90,91,92,93,94,95)
BOX3D_THUNK_ROW8(96,97,98,99,100,101,102,103) BOX3D_THUNK_ROW8(104,105,106,107,108,109,110,111)
BOX3D_THUNK_ROW8(112,113,114,115,116,117,118,119) BOX3D_THUNK_ROW8(120,121,122,123,124,125,126,127)

#define BOX3D_FRIC_ROW8(A,B,C,D,E,F,G,H) \
	box3d_fric_thunk_##A, box3d_fric_thunk_##B, box3d_fric_thunk_##C, box3d_fric_thunk_##D, \
	box3d_fric_thunk_##E, box3d_fric_thunk_##F, box3d_fric_thunk_##G, box3d_fric_thunk_##H
#define BOX3D_REST_ROW8(A,B,C,D,E,F,G,H) \
	box3d_rest_thunk_##A, box3d_rest_thunk_##B, box3d_rest_thunk_##C, box3d_rest_thunk_##D, \
	box3d_rest_thunk_##E, box3d_rest_thunk_##F, box3d_rest_thunk_##G, box3d_rest_thunk_##H

static b3FrictionCallback* const g_friction_thunks[128] = {
	BOX3D_FRIC_ROW8(0,1,2,3,4,5,6,7), BOX3D_FRIC_ROW8(8,9,10,11,12,13,14,15),
	BOX3D_FRIC_ROW8(16,17,18,19,20,21,22,23), BOX3D_FRIC_ROW8(24,25,26,27,28,29,30,31),
	BOX3D_FRIC_ROW8(32,33,34,35,36,37,38,39), BOX3D_FRIC_ROW8(40,41,42,43,44,45,46,47),
	BOX3D_FRIC_ROW8(48,49,50,51,52,53,54,55), BOX3D_FRIC_ROW8(56,57,58,59,60,61,62,63),
	BOX3D_FRIC_ROW8(64,65,66,67,68,69,70,71), BOX3D_FRIC_ROW8(72,73,74,75,76,77,78,79),
	BOX3D_FRIC_ROW8(80,81,82,83,84,85,86,87), BOX3D_FRIC_ROW8(88,89,90,91,92,93,94,95),
	BOX3D_FRIC_ROW8(96,97,98,99,100,101,102,103), BOX3D_FRIC_ROW8(104,105,106,107,108,109,110,111),
	BOX3D_FRIC_ROW8(112,113,114,115,116,117,118,119), BOX3D_FRIC_ROW8(120,121,122,123,124,125,126,127),
};

static b3RestitutionCallback* const g_restitution_thunks[128] = {
	BOX3D_REST_ROW8(0,1,2,3,4,5,6,7), BOX3D_REST_ROW8(8,9,10,11,12,13,14,15),
	BOX3D_REST_ROW8(16,17,18,19,20,21,22,23), BOX3D_REST_ROW8(24,25,26,27,28,29,30,31),
	BOX3D_REST_ROW8(32,33,34,35,36,37,38,39), BOX3D_REST_ROW8(40,41,42,43,44,45,46,47),
	BOX3D_REST_ROW8(48,49,50,51,52,53,54,55), BOX3D_REST_ROW8(56,57,58,59,60,61,62,63),
	BOX3D_REST_ROW8(64,65,66,67,68,69,70,71), BOX3D_REST_ROW8(72,73,74,75,76,77,78,79),
	BOX3D_REST_ROW8(80,81,82,83,84,85,86,87), BOX3D_REST_ROW8(88,89,90,91,92,93,94,95),
	BOX3D_REST_ROW8(96,97,98,99,100,101,102,103), BOX3D_REST_ROW8(104,105,106,107,108,109,110,111),
	BOX3D_REST_ROW8(112,113,114,115,116,117,118,119), BOX3D_REST_ROW8(120,121,122,123,124,125,126,127),
};

void box3d_run_task(uint64_t taskFnPtr, uint64_t taskCtxPtr) {
	b3TaskCallback* fn = (b3TaskCallback*)(uintptr_t)taskFnPtr;
	void* ctx = (void*)(uintptr_t)taskCtxPtr;
	if (fn != NULL) {
		fn(ctx);
	}
}

static void* box3d_enqueue_task_cb(b3TaskCallback* task, void* taskContext, void* userContext, b3TaskType taskType) {
	const char* taskName = b3GetTaskTypeName(taskType);
	int32_t world0 = (int32_t)(intptr_t)userContext - 1;
	uint8_t buf[88];
	memset(buf, 0, sizeof(buf));
	box3d_put_u64_le(buf + 0, (uint64_t)(uintptr_t)task);
	box3d_put_u64_le(buf + 8, (uint64_t)(uintptr_t)taskContext);
	if (taskName != NULL) {
		strncpy((char*)(buf + 24), taskName, 63);
	}
	(void)box3d_invoke_host_callback(BOX3D_CB_ENQUEUE_TASK, world0, buf, 88);
	uint64_t handle = box3d_get_u64_le(buf + 16);
	return (void*)(uintptr_t)handle;
}

static void box3d_finish_task_cb(void* userTask, void* userContext) {
	int32_t world0 = (int32_t)(intptr_t)userContext - 1;
	uint8_t buf[8];
	box3d_put_u64_le(buf + 0, (uint64_t)(uintptr_t)userTask);
	(void)box3d_invoke_host_callback(BOX3D_CB_FINISH_TASK, world0, buf, 8);
}

static void* box3d_create_debug_shape_cb(const b3DebugShape* debugShape, void* userContext) {
	(void)userContext;
	if (debugShape == NULL) {
		return NULL;
	}
	int32_t world0 = (int32_t)debugShape->shapeId.world0;
	uint8_t buf[48];
	memset(buf, 0, sizeof(buf));
	box3d_put_u64_le(buf + 0, b3StoreShapeId(debugShape->shapeId));
	box3d_put_i32_le(buf + 16, (int32_t)debugShape->type);
	if (debugShape->type == b3_sphereShape && debugShape->sphere != NULL) {
		box3d_put_f32_le(buf + 20, debugShape->sphere->center.x);
		box3d_put_f32_le(buf + 24, debugShape->sphere->center.y);
		box3d_put_f32_le(buf + 28, debugShape->sphere->center.z);
		box3d_put_f32_le(buf + 32, debugShape->sphere->radius);
	} else if (debugShape->type == b3_capsuleShape && debugShape->capsule != NULL) {
		box3d_put_f32_le(buf + 20, debugShape->capsule->center1.x);
		box3d_put_f32_le(buf + 24, debugShape->capsule->center1.y);
		box3d_put_f32_le(buf + 28, debugShape->capsule->center1.z);
		box3d_put_f32_le(buf + 32, debugShape->capsule->center2.x);
		box3d_put_f32_le(buf + 36, debugShape->capsule->center2.y);
		box3d_put_f32_le(buf + 40, debugShape->capsule->center2.z);
		box3d_put_f32_le(buf + 44, debugShape->capsule->radius);
	} else if (debugShape->type == b3_meshShape && debugShape->mesh != NULL) {
		box3d_put_f32_le(buf + 20, debugShape->mesh->scale.x);
		box3d_put_f32_le(buf + 24, debugShape->mesh->scale.y);
		box3d_put_f32_le(buf + 28, debugShape->mesh->scale.z);
	}
	(void)box3d_invoke_host_callback(BOX3D_CB_CREATE_DEBUG_SHAPE, world0, buf, 48);
	uint64_t handle = box3d_get_u64_le(buf + 8);
	return (void*)(uintptr_t)handle;
}

static void box3d_destroy_debug_shape_cb(void* userShape, void* userContext) {
	int32_t world0 = (int32_t)(intptr_t)userContext - 1;
	uint8_t buf[8];
	box3d_put_u64_le(buf + 0, (uint64_t)(uintptr_t)userShape);
	(void)box3d_invoke_host_callback(BOX3D_CB_DESTROY_DEBUG_SHAPE, world0, buf, 8);
}

// Finds the 0-based world slot that b3CreateWorld is about to claim (called while Go holds worldMu).
static int32_t box3d_peek_free_world0(void) {
	for (int32_t i = 0; i < B3_MAX_WORLDS; ++i) {
		// Any world slot where no generation has active worldId != i or unallocated.
		// Probe via b3World_IsValid across possible generations? Better: Go passes nextWorld0 via
		// scanning liveWorlds[i] == 0, which matches b3_worlds[i].inUse == false 1:1.
		(void)i;
	}
	return 0;
}

void box3d_configure_world_def_callbacks(b3WorldDef* def, int32_t nextWorld0, bool hasFriction, bool hasRestitution, bool hasTask, bool hasDebugShape) {
	(void)box3d_peek_free_world0;
	(void)hasFriction;
	(void)hasRestitution;
	intptr_t ctxVal = (intptr_t)(nextWorld0 + 1);
	if (hasTask) {
		def->enqueueTask = box3d_enqueue_task_cb;
		def->finishTask = box3d_finish_task_cb;
		def->userTaskContext = (void*)ctxVal;
	}
	if (hasDebugShape) {
		def->createDebugShape = box3d_create_debug_shape_cb;
		def->destroyDebugShape = box3d_destroy_debug_shape_cb;
		def->userDebugShapeContext = (void*)ctxVal;
	}
}

// ---------------------------------------------------------------------------
// World extensions
// ---------------------------------------------------------------------------

bool box3d_world_get_bounds(uint32_t packedWorldId, box3d_aabb* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3AABB b = b3World_GetBounds(wid);
	memcpy(out, &b, sizeof(box3d_aabb));
	return true;
}

bool box3d_world_enable_sleeping(uint32_t packedWorldId, bool flag) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_EnableSleeping(wid, flag);
	return true;
}

bool box3d_world_is_sleeping_enabled(uint32_t packedWorldId, bool* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = b3World_IsSleepingEnabled(wid);
	return true;
}

bool box3d_world_enable_continuous(uint32_t packedWorldId, bool flag) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_EnableContinuous(wid, flag);
	return true;
}

bool box3d_world_is_continuous_enabled(uint32_t packedWorldId, bool* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = b3World_IsContinuousEnabled(wid);
	return true;
}

bool box3d_world_set_restitution_threshold(uint32_t packedWorldId, float value) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_SetRestitutionThreshold(wid, value);
	return true;
}

bool box3d_world_get_restitution_threshold(uint32_t packedWorldId, float* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = b3World_GetRestitutionThreshold(wid);
	return true;
}

bool box3d_world_set_contact_tuning(uint32_t packedWorldId, float hertz, float dampingRatio, float contactSpeed) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_SetContactTuning(wid, hertz, dampingRatio, contactSpeed);
	return true;
}

bool box3d_world_set_contact_recycle_distance(uint32_t packedWorldId, float dist) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_SetContactRecycleDistance(wid, dist);
	return true;
}

bool box3d_world_get_contact_recycle_distance(uint32_t packedWorldId, float* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = b3World_GetContactRecycleDistance(wid);
	return true;
}

bool box3d_world_set_maximum_linear_speed(uint32_t packedWorldId, float speed) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_SetMaximumLinearSpeed(wid, speed);
	return true;
}

bool box3d_world_get_maximum_linear_speed(uint32_t packedWorldId, float* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = b3World_GetMaximumLinearSpeed(wid);
	return true;
}

bool box3d_world_enable_warm_starting(uint32_t packedWorldId, bool flag) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_EnableWarmStarting(wid, flag);
	return true;
}

bool box3d_world_is_warm_starting_enabled(uint32_t packedWorldId, bool* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = b3World_IsWarmStartingEnabled(wid);
	return true;
}

bool box3d_world_enable_speculative(uint32_t packedWorldId, bool flag) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_EnableSpeculative(wid, flag);
	return true;
}

bool box3d_world_get_profile(uint32_t packedWorldId, box3d_profile* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3Profile p = b3World_GetProfile(wid);
	_Static_assert(sizeof(b3Profile) == sizeof(box3d_profile), "b3Profile size mismatch");
	_Static_assert(offsetof(b3Profile, restitution) == offsetof(box3d_profile, restitution), "b3Profile.restitution offset");
	_Static_assert(offsetof(b3Profile, sensors) == offsetof(box3d_profile, sensors), "b3Profile.sensors offset");
	memcpy(out, &p, sizeof(box3d_profile));
	return true;
}

bool box3d_world_get_counters(uint32_t packedWorldId, box3d_counters* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3Counters c = b3World_GetCounters(wid);
	_Static_assert(sizeof(b3Counters) == sizeof(box3d_counters), "b3Counters size mismatch");
	_Static_assert(offsetof(b3Counters, bodyCount) == offsetof(box3d_counters, bodyCount), "b3Counters.bodyCount offset");
	_Static_assert(offsetof(b3Counters, enqueueCount) == offsetof(box3d_counters, enqueueCount), "b3Counters.enqueueCount offset");
	_Static_assert(offsetof(b3Counters, manifoldCounts) == offsetof(box3d_counters, manifoldCounts), "b3Counters.manifoldCounts offset");
	_Static_assert(offsetof(b3Counters, rootIterations) == offsetof(box3d_counters, rootIterations), "b3Counters.rootIterations offset");
	_Static_assert(B3_MAX_MANIFOLDS == 8 && B3_GRAPH_COLOR_COUNT == 24, "b3Counters histogram sizes");
	memcpy(out, &c, sizeof(box3d_counters));
	return true;
}

bool box3d_world_get_max_capacity(uint32_t packedWorldId, box3d_capacity* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3Capacity cap = b3World_GetMaxCapacity(wid);
	_Static_assert(sizeof(b3Capacity) == sizeof(box3d_capacity), "b3Capacity size mismatch");
	memcpy(out, &cap, sizeof(box3d_capacity));
	return true;
}

bool box3d_world_set_worker_count(uint32_t packedWorldId, int32_t count) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
#if defined(__wasi__)
	count = 1;
#endif
	b3World_SetWorkerCount(wid, (int)count);
	return true;
}

bool box3d_world_get_worker_count(uint32_t packedWorldId, int32_t* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = (int32_t)b3World_GetWorkerCount(wid);
	return true;
}

bool box3d_world_set_custom_filter_enabled(uint32_t packedWorldId, bool enable) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_SetCustomFilterCallback(wid, enable ? box3d_custom_filter_cb : NULL, NULL);
	return true;
}

bool box3d_world_set_pre_solve_enabled(uint32_t packedWorldId, bool enable) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_SetPreSolveCallback(wid, enable ? box3d_pre_solve_cb : NULL, NULL);
	return true;
}

bool box3d_world_set_friction_callback_enabled(uint32_t packedWorldId, bool enable) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	int32_t w0 = (int32_t)(wid.index1 - 1);
	if (w0 < 0 || w0 >= 128) return false;
	b3World_SetFrictionCallback(wid, enable ? g_friction_thunks[w0] : NULL);
	return true;
}

bool box3d_world_set_restitution_callback_enabled(uint32_t packedWorldId, bool enable) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	int32_t w0 = (int32_t)(wid.index1 - 1);
	if (w0 < 0 || w0 >= 128) return false;
	b3World_SetRestitutionCallback(wid, enable ? g_restitution_thunks[w0] : NULL);
	return true;
}

bool box3d_world_explode(uint32_t packedWorldId, uint64_t maskBits, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, float radius, float falloff, float impulsePerArea) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3ExplosionDef def = b3DefaultExplosionDef();
	def.maskBits = maskBits;
	def.position = (b3Pos){ px, py, pz };
	def.radius = radius;
	def.falloff = falloff;
	def.impulsePerArea = impulsePerArea;
	b3World_Explode(wid, &def);
	return true;
}

bool box3d_world_dump_memory_stats(uint32_t packedWorldId) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_DumpMemoryStats(wid);
	return true;
}

// ---------------------------------------------------------------------------
// Body extensions
// ---------------------------------------------------------------------------

int32_t box3d_body_set_type(uint64_t packedBodyId, int32_t bodyType) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (bodyType < (int32_t)b3_staticBody || bodyType > (int32_t)b3_dynamicBody) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3BodyType curType = b3Body_GetType(bid);
	b3BodyType newType = (b3BodyType)bodyType;
	if (curType == newType) {
		return BOX3D_STATUS_OK;
	}

	// Pre-check 1 & 2: Upstream b3Body_SetType leaks world->locked if any shape is compound or
	// heightField, and forgets to check meshShape! Reject all static-only shapes cleanly before C.
	if (newType != b3_staticBody) {
		int shapeCount = b3Body_GetShapeCount(bid);
		if (shapeCount > 0) {
			b3ShapeId stackShapes[32];
			b3ShapeId* shapes = stackShapes;
			if (shapeCount > 32) {
				shapes = (b3ShapeId*)malloc((size_t)shapeCount * sizeof(b3ShapeId));
				if (shapes == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
			}
			int got = b3Body_GetShapes(bid, shapes, shapeCount);
			bool hasStaticOnly = false;
			for (int i = 0; i < got; ++i) {
				b3ShapeType st = b3Shape_GetType(shapes[i]);
				if (st == b3_meshShape || st == b3_heightShape || st == b3_compoundShape) {
					hasStaticOnly = true;
					break;
				}
			}
			if (shapes != stackShapes) free(shapes);
			if (hasStaticOnly) {
				return BOX3D_STATUS_STATIC_REQUIRED;
			}
		}
	}

	// Pre-check 3: Upstream prismatic_joint.c:310 & weld_joint.c:94 assert bodyB is awake if bodyA is dynamic
	// and bodyB is static! Prevent transitioning into (bodyA == Dynamic && bodyB == Static) on those joints.
	int jointCount = b3Body_GetJointCount(bid);
	if (jointCount > 0) {
		b3JointId stackJoints[32];
		b3JointId* joints = stackJoints;
		if (jointCount > 32) {
			joints = (b3JointId*)malloc((size_t)jointCount * sizeof(b3JointId));
			if (joints == NULL) return BOX3D_STATUS_INVALID_CONFIG;
		}
		int gotJ = b3Body_GetJoints(bid, joints, jointCount);
		bool badJoint = false;
		for (int i = 0; i < gotJ; ++i) {
			b3JointType jt = b3Joint_GetType(joints[i]);
			if (jt == b3_prismaticJoint || jt == b3_weldJoint) {
				b3BodyId jA = b3Joint_GetBodyA(joints[i]);
				b3BodyId jB = b3Joint_GetBodyB(joints[i]);
				b3BodyType tA = (jA.index1 == bid.index1 && jA.generation == bid.generation) ? newType : b3Body_GetType(jA);
				b3BodyType tB = (jB.index1 == bid.index1 && jB.generation == bid.generation) ? newType : b3Body_GetType(jB);
				if (tA != b3_staticBody && tB == b3_staticBody) {
					badJoint = true;
					break;
				}
			}
		}
		if (joints != stackJoints) free(joints);
		if (badJoint) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}

	// Pre-check 4: When becoming DynamicBody, validate cumulative float32 mass & rotational inertia!
	if (newType == b3_dynamicBody) {
		// Temporarily note: box3d_validate_dynamic_body_mass_public skips non-dynamic bodies unless we
		// evaluate shapes directly; let's validate mass across attached shapes directly here!
		int sc = b3Body_GetShapeCount(bid);
		if (sc > 0) {
			b3ShapeId stackS[32];
			b3ShapeId* sh = stackS;
			if (sc > 32) {
				sh = (b3ShapeId*)malloc((size_t)sc * sizeof(b3ShapeId));
				if (sh == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
			}
			int gotS = b3Body_GetShapes(bid, sh, sc);
			float totalMass = 0.0f;
			b3Vec3 weightedCenter = { 0 };
			bool hasPosDensity = false;
			for (int i = 0; i < gotS; ++i) {
				float dens = b3Shape_GetDensity(sh[i]);
				if (dens > 0.0f && !b3Shape_IsSensor(sh[i])) {
					hasPosDensity = true;
					b3MassData md = b3Shape_ComputeMassData(sh[i]);
					totalMass += md.mass;
					weightedCenter = b3MulAdd(weightedCenter, md.mass, md.center);
				}
			}
			bool okMass = true;
			if (hasPosDensity) {
				if (!b3IsValidFloat(totalMass) || !(totalMass > 1000.0f * FLT_MIN) || !b3IsValidFloat(1.0f / totalMass)) {
					okMass = false;
				} else {
					b3Vec3 com = b3MulSV(1.0f / totalMass, weightedCenter);
					b3Matrix3 I = { 0 };
					for (int i = 0; i < gotS; ++i) {
						float dens = b3Shape_GetDensity(sh[i]);
						if (dens > 0.0f && !b3Shape_IsSensor(sh[i])) {
							b3MassData md = b3Shape_ComputeMassData(sh[i]);
							b3Vec3 offset = b3Sub(md.center, com);
							b3Matrix3 partI = b3AddMM(md.inertia, b3Steiner(md.mass, offset));
							I = b3AddMM(I, partI);
						}
					}
					okMass = box3d_is_invertible_inertia_public(I, b3Body_GetRotation(bid));
				}
			}
			if (sh != stackS) free(sh);
			if (!okMass) {
				return BOX3D_STATUS_INVALID_GEOMETRY;
			}
		}
	}

	b3Body_SetType(bid, newType);
	return BOX3D_STATUS_OK;
}

bool box3d_body_set_name(uint64_t packedBodyId, const char* name) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_SetName(bid, name != NULL ? name : "");
	return true;
}

bool box3d_body_get_name(uint64_t packedBodyId, char* outBuf, int32_t bufCap) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid) || outBuf == NULL || bufCap <= 0) return false;
	const char* s = b3Body_GetName(bid);
	if (s == NULL) {
		outBuf[0] = '\0';
		return true;
	}
	strncpy(outBuf, s, (size_t)(bufCap - 1));
	outBuf[bufCap - 1] = '\0';
	return true;
}

bool box3d_body_get_local_point(uint64_t packedBodyId, box3d_pos_scalar wx, box3d_pos_scalar wy, box3d_pos_scalar wz, box3d_vec3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 v = b3Body_GetLocalPoint(bid, (b3Pos){ wx, wy, wz });
	*out = (box3d_vec3){ v.x, v.y, v.z };
	return true;
}

bool box3d_body_get_world_point(uint64_t packedBodyId, float lx, float ly, float lz, box3d_pos_scalar* ox, box3d_pos_scalar* oy, box3d_pos_scalar* oz) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Pos p = b3Body_GetWorldPoint(bid, (b3Vec3){ lx, ly, lz });
	*ox = p.x;
	*oy = p.y;
	*oz = p.z;
	return true;
}

bool box3d_body_get_local_vector(uint64_t packedBodyId, float wx, float wy, float wz, box3d_vec3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 v = b3Body_GetLocalVector(bid, (b3Vec3){ wx, wy, wz });
	*out = (box3d_vec3){ v.x, v.y, v.z };
	return true;
}

bool box3d_body_get_world_vector(uint64_t packedBodyId, float lx, float ly, float lz, box3d_vec3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 v = b3Body_GetWorldVector(bid, (b3Vec3){ lx, ly, lz });
	*out = (box3d_vec3){ v.x, v.y, v.z };
	return true;
}

bool box3d_body_get_local_point_velocity(uint64_t packedBodyId, float lx, float ly, float lz, box3d_vec3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 v = b3Body_GetLocalPointVelocity(bid, (b3Vec3){ lx, ly, lz });
	*out = (box3d_vec3){ v.x, v.y, v.z };
	return true;
}

bool box3d_body_get_world_point_velocity(uint64_t packedBodyId, box3d_pos_scalar wx, box3d_pos_scalar wy, box3d_pos_scalar wz, box3d_vec3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 v = b3Body_GetWorldPointVelocity(bid, (b3Pos){ wx, wy, wz });
	*out = (box3d_vec3){ v.x, v.y, v.z };
	return true;
}

bool box3d_body_get_local_rotational_inertia(uint64_t packedBodyId, box3d_matrix3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Matrix3 m = b3Body_GetLocalRotationalInertia(bid);
	memcpy(out, &m, sizeof(box3d_matrix3));
	return true;
}

bool box3d_body_get_inverse_mass(uint64_t packedBodyId, float* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_GetInverseMass(bid);
	return true;
}

bool box3d_body_get_world_inverse_rotational_inertia(uint64_t packedBodyId, box3d_matrix3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Matrix3 m = b3Body_GetWorldInverseRotationalInertia(bid);
	memcpy(out, &m, sizeof(box3d_matrix3));
	return true;
}

bool box3d_body_get_local_center(uint64_t packedBodyId, box3d_vec3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 v = b3Body_GetLocalCenter(bid);
	*out = (box3d_vec3){ v.x, v.y, v.z };
	return true;
}

bool box3d_body_get_mass_data(uint64_t packedBodyId, box3d_mass_data* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3MassData md = b3Body_GetMassData(bid);
	memcpy(out, &md, sizeof(box3d_mass_data));
	return true;
}

int32_t box3d_body_set_mass_data(uint64_t packedBodyId, const box3d_mass_data* in) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return BOX3D_STATUS_INVALID_ID;
	b3MassData md;
	memcpy(&md, in, sizeof(b3MassData));
	if (!b3IsValidFloat(md.mass) || md.mass < 0.0f) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	if (md.mass > 0.0f && (!(md.mass > 1000.0f * FLT_MIN) || !b3IsValidFloat(1.0f / md.mass))) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	if (b3Body_GetType(bid) == b3_dynamicBody) {
		bool allZeroI = (md.inertia.cx.x == 0.0f && md.inertia.cx.y == 0.0f && md.inertia.cx.z == 0.0f &&
		                 md.inertia.cy.x == 0.0f && md.inertia.cy.y == 0.0f && md.inertia.cy.z == 0.0f &&
		                 md.inertia.cz.x == 0.0f && md.inertia.cz.y == 0.0f && md.inertia.cz.z == 0.0f);
		if (!allZeroI && !box3d_is_invertible_inertia_public(md.inertia, b3Body_GetRotation(bid))) {
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}
	b3Body_SetMassData(bid, md);
	return BOX3D_STATUS_OK;
}

bool box3d_body_get_linear_damping(uint64_t packedBodyId, float* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_GetLinearDamping(bid);
	return true;
}

bool box3d_body_set_linear_damping(uint64_t packedBodyId, float damping) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_SetLinearDamping(bid, damping);
	return true;
}

bool box3d_body_get_angular_damping(uint64_t packedBodyId, float* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_GetAngularDamping(bid);
	return true;
}

bool box3d_body_set_angular_damping(uint64_t packedBodyId, float damping) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_SetAngularDamping(bid, damping);
	return true;
}

bool box3d_body_get_gravity_scale(uint64_t packedBodyId, float* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_GetGravityScale(bid);
	return true;
}

bool box3d_body_set_gravity_scale(uint64_t packedBodyId, float scale) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_SetGravityScale(bid, scale);
	return true;
}

bool box3d_body_enable_sleep(uint64_t packedBodyId, bool enable) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_EnableSleep(bid, enable);
	return true;
}

bool box3d_body_is_sleep_enabled(uint64_t packedBodyId, bool* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_IsSleepEnabled(bid);
	return true;
}

bool box3d_body_get_sleep_threshold(uint64_t packedBodyId, float* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_GetSleepThreshold(bid);
	return true;
}

bool box3d_body_set_sleep_threshold(uint64_t packedBodyId, float threshold) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_SetSleepThreshold(bid, threshold);
	return true;
}

bool box3d_body_is_enabled(uint64_t packedBodyId, bool* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_IsEnabled(bid);
	return true;
}

bool box3d_body_disable(uint64_t packedBodyId) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_Disable(bid);
	return true;
}

bool box3d_body_enable(uint64_t packedBodyId) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_Enable(bid);
	return true;
}

bool box3d_body_is_fixed_rotation(uint64_t packedBodyId, bool* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_IsFixedRotation(bid);
	return true;
}

// Releasing a fixed rotation makes the solver use the body's inverse inertia again, so the
// accumulated shape inertia is validated first (same guard as shape attachment).
int32_t box3d_body_set_fixed_rotation(uint64_t packedBodyId, bool flag) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Body_GetType(bid) == b3_dynamicBody && !flag) {
		if (!box3d_validate_dynamic_body_mass_public(bid, NULL, false, (b3ShapeId){ 0 })) {
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}
	b3Body_SetFixedRotation(bid, flag);
	return BOX3D_STATUS_OK;
}

bool box3d_body_is_bullet(uint64_t packedBodyId, bool* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_IsBullet(bid);
	return true;
}

bool box3d_body_set_bullet(uint64_t packedBodyId, bool flag) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_SetBullet(bid, flag);
	return true;
}

bool box3d_body_enable_contact_recycling(uint64_t packedBodyId, bool flag) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_EnableContactRecycling(bid, flag);
	return true;
}

bool box3d_body_is_contact_recycling_enabled(uint64_t packedBodyId, bool* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_IsContactRecyclingEnabled(bid);
	return true;
}

bool box3d_body_compute_aabb(uint64_t packedBodyId, box3d_aabb* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3AABB b = b3Body_ComputeAABB(bid);
	memcpy(out, &b, sizeof(box3d_aabb));
	return true;
}

bool box3d_body_get_closest_point(uint64_t packedBodyId, float tx, float ty, float tz, box3d_vec3* outPt, float* outDist) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 pt = { 0 };
	float d = b3Body_GetClosestPoint(bid, &pt, (b3Vec3){ tx, ty, tz });
	*outPt = (box3d_vec3){ pt.x, pt.y, pt.z };
	*outDist = d;
	return true;
}

// ---------------------------------------------------------------------------
// Shape extensions
// ---------------------------------------------------------------------------

static box3d_surface_material box3d_from_c_mat(b3SurfaceMaterial m) {
	return (box3d_surface_material){
		.friction = m.friction,
		.restitution = m.restitution,
		.rollingResistance = m.rollingResistance,
		.tangentVelX = m.tangentVelocity.x,
		.tangentVelY = m.tangentVelocity.y,
		.tangentVelZ = m.tangentVelocity.z,
		.customColor = m.customColor,
		.pad = 0,
		.userMaterialId = m.userMaterialId,
	};
}

static b3SurfaceMaterial box3d_to_c_mat(const box3d_surface_material* m) {
	return (b3SurfaceMaterial){
		.friction = m->friction,
		.restitution = m->restitution,
		.rollingResistance = m->rollingResistance,
		.tangentVelocity = { m->tangentVelX, m->tangentVelY, m->tangentVelZ },
		.userMaterialId = m->userMaterialId,
		.customColor = m->customColor,
	};
}

int32_t box3d_shape_set_density(uint64_t packedShapeId, float density, bool updateBodyMass) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (updateBodyMass && !b3Shape_IsSensor(sid)) {
		b3BodyId bid = b3Shape_GetBody(sid);
		if (b3Body_IsValid(bid) && b3Body_GetType(bid) == b3_dynamicBody) {
			b3MassData extra = { 0 };
			bool hasPos = density > 0.0f;
			if (hasPos) {
				b3ShapeType st = b3Shape_GetType(sid);
				if (st == b3_sphereShape) {
					b3Sphere sp = b3Shape_GetSphere(sid);
					double dr = (double)sp.radius;
					double vol = (4.0 / 3.0) * 3.14159265358979323846 * dr * dr * dr;
					double dm = (double)density * vol;
					double dI = 0.4 * dm * dr * dr;
					if (!isfinite(dm) || !isfinite(dI) || dm > (double)FLT_MAX * 0.25 || dI > (double)FLT_MAX * 0.25) {
						return BOX3D_STATUS_INVALID_GEOMETRY;
					}
					extra = b3ComputeSphereMass(&sp, density);
				} else if (st == b3_capsuleShape) {
					b3Capsule cp = b3Shape_GetCapsule(sid);
					double dr = (double)cp.radius;
					double dx = (double)cp.center2.x - (double)cp.center1.x;
					double dy = (double)cp.center2.y - (double)cp.center1.y;
					double dz = (double)cp.center2.z - (double)cp.center1.z;
					double dh = sqrt(dx * dx + dy * dy + dz * dz);
					double pi = 3.14159265358979323846;
					double vol = (4.0 / 3.0) * pi * dr * dr * dr + pi * dr * dr * dh;
					double dm = (double)density * vol;
					double span = dh + 2.0 * dr;
					double dI = dm * span * span;
					if (!isfinite(dm) || !isfinite(dI) || dm > (double)FLT_MAX * 0.25 || dI > (double)FLT_MAX * 0.25) {
						return BOX3D_STATUS_INVALID_GEOMETRY;
					}
					extra = b3ComputeCapsuleMass(&cp, density);
				} else if (st == b3_hullShape) {
					const b3HullData* h = b3Shape_GetHull(sid);
					if (h == NULL || !box3d_check_hull_mass_bounds_public(h, density)) {
						return BOX3D_STATUS_INVALID_GEOMETRY;
					}
					extra = b3ComputeHullMass(h, density);
				}
			}
			if (!box3d_validate_dynamic_body_mass_public(bid, &extra, hasPos, sid)) {
				return BOX3D_STATUS_INVALID_GEOMETRY;
			}
		}
	}
	b3Shape_SetDensity(sid, density, updateBodyMass);
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_get_surface_material(uint64_t packedShapeId, box3d_surface_material* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) == b3_compoundShape) return BOX3D_STATUS_TYPE_MISMATCH;
	*out = box3d_from_c_mat(b3Shape_GetSurfaceMaterial(sid));
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_set_surface_material(uint64_t packedShapeId, const box3d_surface_material* in) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) == b3_compoundShape) return BOX3D_STATUS_TYPE_MISMATCH;
	b3Shape_SetSurfaceMaterial(sid, box3d_to_c_mat(in));
	return BOX3D_STATUS_OK;
}

bool box3d_shape_get_mesh_material_count(uint64_t packedShapeId, int32_t* outCount) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	*outCount = (int32_t)b3Shape_GetMeshMaterialCount(sid);
	return true;
}

int32_t box3d_shape_get_mesh_surface_material(uint64_t packedShapeId, int32_t index, box3d_surface_material* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	int count = b3Shape_GetMeshMaterialCount(sid);
	if (index < 0 || index >= count) return BOX3D_STATUS_INVALID_CONFIG;
	*out = box3d_from_c_mat(b3Shape_GetMeshSurfaceMaterial(sid, (int)index));
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_set_mesh_material(uint64_t packedShapeId, int32_t index, const box3d_surface_material* in) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) == b3_compoundShape) return BOX3D_STATUS_TYPE_MISMATCH;
	int count = b3Shape_GetMeshMaterialCount(sid);
	if (index < 0 || index >= count) return BOX3D_STATUS_INVALID_CONFIG;
	b3Shape_SetMeshMaterial(sid, box3d_to_c_mat(in), (int)index);
	return BOX3D_STATUS_OK;
}

bool box3d_shape_get_filter(uint64_t packedShapeId, uint64_t* outCat, uint64_t* outMask, int32_t* outGroup) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	b3Filter f = b3Shape_GetFilter(sid);
	*outCat = f.categoryBits;
	*outMask = f.maskBits;
	*outGroup = (int32_t)f.groupIndex;
	return true;
}

bool box3d_shape_set_filter(uint64_t packedShapeId, uint64_t cat, uint64_t mask, int32_t group, bool invokeContacts) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	b3Filter f = { .categoryBits = cat, .maskBits = mask, .groupIndex = (int)group };
	b3Shape_SetFilter(sid, f, invokeContacts);
	return true;
}

bool box3d_shape_enable_pre_solve_events(uint64_t packedShapeId, bool flag) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	b3Shape_EnablePreSolveEvents(sid, flag);
	return true;
}

bool box3d_shape_are_pre_solve_events_enabled(uint64_t packedShapeId, bool* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	*out = b3Shape_ArePreSolveEventsEnabled(sid);
	return true;
}

bool box3d_shape_ray_cast(uint64_t packedShapeId, box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz, float tx, float ty, float tz, box3d_ray_result* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	b3WorldCastOutput res = b3Shape_RayCast(sid, (b3Pos){ ox, oy, oz }, (b3Vec3){ tx, ty, tz });
	memset(out, 0, sizeof(box3d_ray_result));
	out->hit = res.hit;
	if (res.hit) {
		out->shapeIndex1 = sid.index1;
		out->shapeWorld0 = sid.world0;
		out->shapeGeneration = sid.generation;
		out->pointX = res.point.x;
		out->pointY = res.point.y;
		out->pointZ = res.point.z;
		out->normalX = res.normal.x;
		out->normalY = res.normal.y;
		out->normalZ = res.normal.z;
		out->fraction = res.fraction;
		out->triangleIndex = (int32_t)res.triangleIndex;
		out->childIndex = (int32_t)res.childIndex;
		int mc = b3Shape_GetMeshMaterialCount(sid);
		if (mc > 0 && b3Shape_GetType(sid) != b3_compoundShape) {
			int mi = res.materialIndex;
			if (mi < 0) mi = 0;
			if (mi >= mc) mi = mc - 1;
			out->userMaterialId = b3Shape_GetMeshSurfaceMaterial(sid, mi).userMaterialId;
		}
	}
	return true;
}

int32_t box3d_shape_get_sphere(uint64_t packedShapeId, float* cx, float* cy, float* cz, float* r) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_sphereShape) return BOX3D_STATUS_TYPE_MISMATCH;
	b3Sphere sp = b3Shape_GetSphere(sid);
	*cx = sp.center.x;
	*cy = sp.center.y;
	*cz = sp.center.z;
	*r = sp.radius;
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_get_capsule(uint64_t packedShapeId, float* c1x, float* c1y, float* c1z, float* c2x, float* c2y, float* c2z, float* r) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_capsuleShape) return BOX3D_STATUS_TYPE_MISMATCH;
	b3Capsule cp = b3Shape_GetCapsule(sid);
	*c1x = cp.center1.x;
	*c1y = cp.center1.y;
	*c1z = cp.center1.z;
	*c2x = cp.center2.x;
	*c2y = cp.center2.y;
	*c2z = cp.center2.z;
	*r = cp.radius;
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_get_mesh_scale(uint64_t packedShapeId, float* sx, float* sy, float* sz) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_meshShape) return BOX3D_STATUS_TYPE_MISMATCH;
	b3Mesh m = b3Shape_GetMesh(sid);
	*sx = m.scale.x;
	*sy = m.scale.y;
	*sz = m.scale.z;
	return BOX3D_STATUS_OK;
}

bool box3d_shape_set_sphere(uint64_t packedShapeId, float cx, float cy, float cz, float r) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	b3Sphere sp = { .center = { cx, cy, cz }, .radius = r };
	b3Shape_SetSphere(sid, &sp);
	return true;
}

bool box3d_shape_set_capsule(uint64_t packedShapeId, float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	float dx = c2x - c1x, dy = c2y - c1y, dz = c2z - c1z;
	if (dx * dx + dy * dy + dz * dz <= B3_LINEAR_SLOP * B3_LINEAR_SLOP) {
		b3Sphere sp = { .center = { 0.5f * (c1x + c2x), 0.5f * (c1y + c2y), 0.5f * (c1z + c2z) }, .radius = r };
		b3Shape_SetSphere(sid, &sp);
		return true;
	}
	b3Capsule cp = { .center1 = { c1x, c1y, c1z }, .center2 = { c2x, c2y, c2z }, .radius = r };
	b3Shape_SetCapsule(sid, &cp);
	return true;
}

int32_t box3d_shape_set_hull(uint64_t packedShapeId, int32_t hullSlot) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	const b3HullData* h = box3d_get_hull_slot(hullSlot);
	if (h == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
	b3Shape_SetHull(sid, h);
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_set_mesh(uint64_t packedShapeId, int32_t meshSlot, float sx, float sy, float sz) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	b3BodyId bid = b3Shape_GetBody(sid);
	if (!b3Body_IsValid(bid) || b3Body_GetType(bid) != b3_staticBody) {
		return BOX3D_STATUS_STATIC_REQUIRED;
	}
	const b3MeshData* m = box3d_get_mesh_slot(meshSlot);
	if (m == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
	double localLimit = 1.0e5 * (double)b3GetLengthUnitsPerMeter();
	double lx = fabs((double)m->bounds.lowerBound.x * (double)sx);
	double ly = fabs((double)m->bounds.lowerBound.y * (double)sy);
	double lz = fabs((double)m->bounds.lowerBound.z * (double)sz);
	double ux = fabs((double)m->bounds.upperBound.x * (double)sx);
	double uy = fabs((double)m->bounds.upperBound.y * (double)sy);
	double uz = fabs((double)m->bounds.upperBound.z * (double)sz);
	if (!isfinite(lx) || !isfinite(ly) || !isfinite(lz) ||
	    !isfinite(ux) || !isfinite(uy) || !isfinite(uz) ||
	    lx > localLimit || ly > localLimit || lz > localLimit ||
	    ux > localLimit || uy > localLimit || uz > localLimit) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	b3Shape_SetMesh(sid, m, (b3Vec3){ sx, sy, sz });
	return BOX3D_STATUS_OK;
}

bool box3d_shape_get_aabb(uint64_t packedShapeId, box3d_aabb* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	b3AABB b = b3Shape_GetAABB(sid);
	memcpy(out, &b, sizeof(box3d_aabb));
	return true;
}

bool box3d_shape_compute_mass_data(uint64_t packedShapeId, box3d_mass_data* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	b3MassData md = b3Shape_ComputeMassData(sid);
	memcpy(out, &md, sizeof(box3d_mass_data));
	return true;
}

int32_t box3d_shape_get_closest_point(uint64_t packedShapeId, float tx, float ty, float tz, box3d_vec3* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	b3ShapeType st = b3Shape_GetType(sid);
	if (st != b3_sphereShape && st != b3_capsuleShape && st != b3_hullShape) {
		return BOX3D_STATUS_TYPE_MISMATCH;
	}
	b3Vec3 pt = b3Shape_GetClosestPoint(sid, (b3Vec3){ tx, ty, tz });
	*out = (box3d_vec3){ pt.x, pt.y, pt.z };
	return BOX3D_STATUS_OK;
}

bool box3d_shape_apply_wind(uint64_t packedShapeId, float wx, float wy, float wz, float drag, float lift, bool wake) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return false;
	b3Shape_ApplyWind(sid, (b3Vec3){ wx, wy, wz }, drag, lift, wake);
	return true;
}

// ---------------------------------------------------------------------------
// Additions bound after the port to Box3D main (post-v0.1.0 API)
// ---------------------------------------------------------------------------

int32_t box3d_get_max_manifold_points(void) {
	return (int32_t)b3GetMaxManifoldPoints();
}

bool box3d_is_avx2_available(void) {
	return b3IsAVX2Available();
}

bool box3d_world_set_restitution_iterations(uint32_t packedWorldId, int32_t iterations) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || iterations < 0) return false;
	b3World_SetRestitutionIterations(wid, (int)iterations);
	return true;
}

bool box3d_world_get_restitution_iterations(uint32_t packedWorldId, int32_t* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = (int32_t)b3World_GetRestitutionIterations(wid);
	return true;
}

bool box3d_world_enable_restitution_propagation(uint32_t packedWorldId, bool flag) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_EnableRestitutionPropagation(wid, flag);
	return true;
}

bool box3d_world_is_restitution_propagation_enabled(uint32_t packedWorldId, bool* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = b3World_IsRestitutionPropagationEnabled(wid);
	return true;
}

bool box3d_world_set_isotropic_inertia_tolerance(uint32_t packedWorldId, float tolerance) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid) || !b3IsValidFloat(tolerance)) return false;
	b3World_SetIsotropicInertiaTolerance(wid, tolerance);
	return true;
}

bool box3d_world_get_isotropic_inertia_tolerance(uint32_t packedWorldId, float* out) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	*out = b3World_GetIsotropicInertiaTolerance(wid);
	return true;
}

bool box3d_world_enable_sse2_fallback(uint32_t packedWorldId, bool flag) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_EnableSSE2Fallback(wid, flag);
	return true;
}

// Copies a pull-model task batch into out as [tasks..., joinTasks...]. Returns
// BOX3D_STATUS_INVALID_CONFIG when the batch does not fit in cap; the batch arrays
// are owned by the world and stay valid until the next begin/continue call.
static int32_t box3d_copy_task_batch(b3TaskBatch batch, box3d_step_task* out, int32_t cap, int32_t* outCount, int32_t* outJoinCount) {
	int32_t count = batch.count > 0 ? (int32_t)batch.count : 0;
	int32_t joinCount = batch.joinCount > 0 ? (int32_t)batch.joinCount : 0;
	*outCount = count;
	*outJoinCount = joinCount;
	if (count + joinCount > cap || (count + joinCount > 0 && out == NULL)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	for (int32_t i = 0; i < count; ++i) {
		out[i].fn = (uint64_t)(uintptr_t)batch.tasks[i].fcn;
		out[i].context = (uint64_t)(uintptr_t)batch.tasks[i].context;
		out[i].type = (int32_t)batch.tasks[i].type;
		out[i].deferred = batch.tasks[i].deferred ? 1 : 0;
	}
	for (int32_t i = 0; i < joinCount; ++i) {
		out[count + i].fn = (uint64_t)(uintptr_t)batch.joinTasks[i].fcn;
		out[count + i].context = (uint64_t)(uintptr_t)batch.joinTasks[i].context;
		out[count + i].type = (int32_t)batch.joinTasks[i].type;
		out[count + i].deferred = batch.joinTasks[i].deferred ? 1 : 0;
	}
	return BOX3D_STATUS_OK;
}

// The caller (Go) guarantees the world is not locked and no pull-model step is active.
int32_t box3d_world_begin_step(uint32_t packedWorldId, float dt, int32_t substeps, box3d_step_task* out, int32_t cap, int32_t* outCount, int32_t* outJoinCount) {
	*outCount = 0;
	*outJoinCount = 0;
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return BOX3D_STATUS_INVALID_ID;
	if (!b3IsValidFloat(dt) || substeps < 1) return BOX3D_STATUS_INVALID_CONFIG;
	b3TaskBatch batch = b3World_BeginStep(wid, dt, (int)substeps);
	return box3d_copy_task_batch(batch, out, cap, outCount, outJoinCount);
}

// The caller (Go) guarantees a pull-model step is active and every task of the previous
// batch has finished.
int32_t box3d_world_continue_step(uint32_t packedWorldId, box3d_step_task* out, int32_t cap, int32_t* outCount, int32_t* outJoinCount) {
	*outCount = 0;
	*outJoinCount = 0;
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return BOX3D_STATUS_INVALID_ID;
	b3TaskBatch batch = b3World_ContinueStep(wid);
	return box3d_copy_task_batch(batch, out, cap, outCount, outJoinCount);
}

bool box3d_body_set_safety_factor(uint64_t packedBodyId, float safetyFactor) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid) || !b3IsValidFloat(safetyFactor) || safetyFactor < 0.0f) return false;
	b3Body_SetSafetyFactor(bid, safetyFactor);
	return true;
}

bool box3d_body_get_safety_factor(uint64_t packedBodyId, float* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_GetSafetyFactor(bid);
	return true;
}

bool box3d_body_allow_fast_rotation(uint64_t packedBodyId, bool flag) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Body_AllowFastRotation(bid, flag);
	return true;
}

bool box3d_body_is_fast_rotation_allowed(uint64_t packedBodyId, bool* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_IsFastRotationAllowed(bid);
	return true;
}

bool box3d_body_get_min_extent(uint64_t packedBodyId, float* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*out = b3Body_GetMinExtent(bid);
	return true;
}

bool box3d_body_get_max_extent(uint64_t packedBodyId, box3d_vec3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 v = b3Body_GetMaxExtent(bid);
	*out = (box3d_vec3){ v.x, v.y, v.z };
	return true;
}

bool box3d_body_get_max_extent_origin(uint64_t packedBodyId, box3d_vec3* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	b3Vec3 v = b3Body_GetMaxExtentOrigin(bid);
	*out = (box3d_vec3){ v.x, v.y, v.z };
	return true;
}

bool box3d_shape_set_name(uint64_t packedShapeId, const char* name) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid) || name == NULL) return false;
	b3Shape_SetName(sid, name);
	return true;
}

bool box3d_shape_get_name(uint64_t packedShapeId, char* out, int32_t cap) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid) || out == NULL || cap <= 0) return false;
	const char* name = b3Shape_GetName(sid);
	if (name == NULL) name = "";
	size_t n = strlen(name);
	if (n > (size_t)(cap - 1)) n = (size_t)(cap - 1);
	memcpy(out, name, n);
	out[n] = '\0';
	return true;
}

// Buoyancy only acts on sphere, capsule, and hull shapes; other shape types report a type
// mismatch instead of silently doing nothing. The water normal is normalized here so it
// always satisfies upstream's unit-length input check.
int32_t box3d_shape_apply_buoyancy(uint64_t packedShapeId, float nx, float ny, float nz, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, float density, float vx, float vy, float vz, float linearDrag, float angularDrag, bool wake) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	b3ShapeType st = b3Shape_GetType(sid);
	if (st != b3_sphereShape && st != b3_capsuleShape && st != b3_hullShape) {
		return BOX3D_STATUS_TYPE_MISMATCH;
	}
	b3Vec3 normal = { nx, ny, nz };
	b3Pos position = { px, py, pz };
	b3Vec3 velocity = { vx, vy, vz };
	if (!b3IsValidVec3(normal) || !b3IsValidPosition(position) || !b3IsValidVec3(velocity) ||
	    !b3IsValidFloat(density) || density < 0.0f ||
	    !b3IsValidFloat(linearDrag) || linearDrag < 0.0f ||
	    !b3IsValidFloat(angularDrag) || angularDrag < 0.0f) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	float lengthSq = b3LengthSquared(normal);
	if (!b3IsValidFloat(lengthSq) || lengthSq < 1.0e-12f) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	normal = b3Normalize(normal);
	if (!b3IsNormalized(normal)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3Shape_ApplyBuoyancy(sid, normal, position, density, velocity, linearDrag, angularDrag, wake);
	return BOX3D_STATUS_OK;
}

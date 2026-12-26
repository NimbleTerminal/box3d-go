// SPDX-License-Identifier: MIT
#pragma once

#include <stdbool.h>
#include <stdint.h>

// Host callback discriminators (must match userdata_callbacks.go).
enum {
	BOX3D_CB_CUSTOM_FILTER       = 1,
	BOX3D_CB_PRE_SOLVE           = 2,
	BOX3D_CB_FRICTION            = 3,
	BOX3D_CB_RESTITUTION         = 4,
	BOX3D_CB_ASSERT              = 5,
	BOX3D_CB_LOG                 = 6,
	BOX3D_CB_ALLOC               = 7,
	BOX3D_CB_FREE                = 8,
	BOX3D_CB_OVERLAP_RESULT      = 10,
	BOX3D_CB_CAST_RESULT         = 11,
	BOX3D_CB_PLANE_RESULT        = 12,
	BOX3D_CB_MOVER_FILTER        = 13,
	BOX3D_CB_TREE_QUERY          = 14,
	BOX3D_CB_TREE_QUERY_CLOSEST  = 15,
	BOX3D_CB_TREE_RAY_CAST       = 16,
	BOX3D_CB_TREE_BOX_CAST       = 17,
	BOX3D_CB_COMPOUND_QUERY      = 18,
	BOX3D_CB_MESH_QUERY          = 19,
	BOX3D_CB_CREATE_DEBUG_SHAPE  = 20,
	BOX3D_CB_DESTROY_DEBUG_SHAPE = 21,
	BOX3D_CB_DRAW_SHAPE          = 22,
	BOX3D_CB_DRAW_SEGMENT        = 23,
	BOX3D_CB_DRAW_TRANSFORM      = 24,
	BOX3D_CB_DRAW_POINT          = 25,
	BOX3D_CB_DRAW_SPHERE         = 26,
	BOX3D_CB_DRAW_CAPSULE        = 27,
	BOX3D_CB_DRAW_BOUNDS         = 28,
	BOX3D_CB_DRAW_BOX            = 29,
	BOX3D_CB_DRAW_STRING         = 30,
	BOX3D_CB_ENQUEUE_TASK        = 31,
	BOX3D_CB_FINISH_TASK         = 32,
};

typedef struct box3d_joint_handle {
	int32_t index1;
	uint16_t world0;
	uint16_t generation;
	uint16_t worldGen;
	uint16_t pad;
} box3d_joint_handle;

_Static_assert(sizeof(box3d_joint_handle) == 12, "box3d_joint_handle size mismatch");

typedef struct box3d_aabb {
	box3d_vec3 lowerBound;
	box3d_vec3 upperBound;
} box3d_aabb;

_Static_assert(sizeof(box3d_aabb) == 24, "box3d_aabb size mismatch");

typedef struct box3d_matrix3 {
	box3d_vec3 cx, cy, cz;
} box3d_matrix3;

_Static_assert(sizeof(box3d_matrix3) == 36, "box3d_matrix3 size mismatch");

typedef struct box3d_mass_data {
	float mass;
	box3d_vec3 center;
	box3d_matrix3 inertia;
} box3d_mass_data;

_Static_assert(sizeof(box3d_mass_data) == 52, "box3d_mass_data size mismatch");

typedef struct box3d_profile {
	float step;
	float pairs;
	float collide;
	float solve;
	float solverSetup;
	float constraints;
	float prepareConstraints;
	float integrateVelocities;
	float warmStart;
	float solveImpulses;
	float integratePositions;
	float relaxImpulses;
	float restitution;
	float storeImpulses;
	float splitIslands;
	float transforms;
	float sensorHits;
	float jointEvents;
	float hitEvents;
	float refit;
	float bullets;
	float sleepIslands;
	float sensors;
} box3d_profile;

_Static_assert(sizeof(box3d_profile) == 92, "box3d_profile size mismatch");

typedef struct box3d_counters {
	int64_t byteCount;
	int32_t bodyCount;
	int32_t shapeCount;
	int32_t contactCount;
	int32_t jointCount;
	int32_t islandCount;
	int32_t stackUsed;
	int32_t arenaCapacity;
	int32_t staticTreeHeight;
	int32_t treeHeight;
	int32_t satCallCount;
	int32_t satCacheHitCount;
	int32_t taskCount;
	int32_t enqueueCount;
	int32_t colorCounts[24];
	int32_t manifoldCounts[8];
	int32_t awakeContactCount;
	int32_t recycledContactCount;
	int32_t distanceIterations;
	int32_t pushBackIterations;
	int32_t rootIterations;
} box3d_counters;

_Static_assert(sizeof(box3d_counters) == 208, "box3d_counters size mismatch");

typedef struct box3d_capacity {
	int32_t staticShapeCount;
	int32_t dynamicShapeCount;
	int32_t staticBodyCount;
	int32_t dynamicBodyCount;
	int32_t contactCount;
} box3d_capacity;

_Static_assert(sizeof(box3d_capacity) == 20, "box3d_capacity size mismatch");

// Host callback trampoline implemented per platform (CGo //export vs WASM env import).
int32_t box3d_invoke_host_callback(int32_t kind, int32_t ctxOrWorld0, void* payload, int32_t payloadSize);
void box3d_run_task(uint64_t taskFnPtr, uint64_t taskCtxPtr);

// Internal helpers shared across bridge_*.c translation units.
const b3HullData* box3d_get_hull_slot(int32_t slot);
bool box3d_put_hull_slot(int32_t slot, b3HullData* hull);
const b3MeshData* box3d_get_mesh_slot(int32_t slot);
bool box3d_put_mesh_slot(int32_t slot, b3MeshData* mesh);
const b3HeightFieldData* box3d_get_hf_slot(int32_t slot);
bool box3d_put_hf_slot(int32_t slot, b3HeightFieldData* hf);
bool box3d_validate_built_hull_data(const b3HullData* hull);
bool box3d_check_hull_mass_bounds_public(const b3HullData* hull, float density);
bool box3d_validate_dynamic_body_mass_public(b3BodyId bid, const b3MassData* extra, bool extraHasPosDensity, b3ShapeId excludeShape);
bool box3d_is_invertible_inertia_public(b3Matrix3 inertia, b3Quat bodyRot);
b3ShapeDef box3d_make_shape_def_full(const box3d_shape_def* in, const box3d_surface_material* mats, int32_t matCount, b3SurfaceMaterial* stackBuf256);

// Base & Constants extensions
void box3d_set_length_units_per_meter(float lengthUnits);
float box3d_get_length_units_per_meter(void);
int32_t box3d_get_max_world_count(void);
void box3d_set_assert_enabled(bool enable);
void box3d_set_log_enabled(bool enable);
bool box3d_set_allocator_hooks_enabled(bool enable);
uint64_t box3d_get_ticks(void);
float box3d_get_milliseconds(uint64_t ticks);
float box3d_get_milliseconds_and_reset(uint64_t* inoutTicks);
void box3d_yield(void);
void box3d_sleep(int32_t milliseconds);
uint32_t box3d_hash(uint32_t seed, const uint8_t* data, int32_t count);

// World extensions
void box3d_configure_world_def_callbacks(b3WorldDef* def, int32_t nextWorld0, bool hasFriction, bool hasRestitution, bool hasTask, bool hasDebugShape);
bool box3d_world_get_bounds(uint32_t packedWorldId, box3d_aabb* out);
bool box3d_world_enable_sleeping(uint32_t packedWorldId, bool flag);
bool box3d_world_is_sleeping_enabled(uint32_t packedWorldId, bool* out);
bool box3d_world_enable_continuous(uint32_t packedWorldId, bool flag);
bool box3d_world_is_continuous_enabled(uint32_t packedWorldId, bool* out);
bool box3d_world_set_restitution_threshold(uint32_t packedWorldId, float value);
bool box3d_world_get_restitution_threshold(uint32_t packedWorldId, float* out);
bool box3d_world_set_contact_tuning(uint32_t packedWorldId, float hertz, float dampingRatio, float contactSpeed);
bool box3d_world_set_contact_recycle_distance(uint32_t packedWorldId, float dist);
bool box3d_world_get_contact_recycle_distance(uint32_t packedWorldId, float* out);
bool box3d_world_set_maximum_linear_speed(uint32_t packedWorldId, float speed);
bool box3d_world_get_maximum_linear_speed(uint32_t packedWorldId, float* out);
bool box3d_world_enable_warm_starting(uint32_t packedWorldId, bool flag);
bool box3d_world_is_warm_starting_enabled(uint32_t packedWorldId, bool* out);
bool box3d_world_enable_speculative(uint32_t packedWorldId, bool flag);
bool box3d_world_get_profile(uint32_t packedWorldId, box3d_profile* out);
bool box3d_world_get_counters(uint32_t packedWorldId, box3d_counters* out);
bool box3d_world_get_max_capacity(uint32_t packedWorldId, box3d_capacity* out);
bool box3d_world_set_worker_count(uint32_t packedWorldId, int32_t count);
bool box3d_world_get_worker_count(uint32_t packedWorldId, int32_t* out);
bool box3d_world_set_custom_filter_enabled(uint32_t packedWorldId, bool enable);
bool box3d_world_set_pre_solve_enabled(uint32_t packedWorldId, bool enable);
bool box3d_world_set_friction_callback_enabled(uint32_t packedWorldId, bool enable);
bool box3d_world_set_restitution_callback_enabled(uint32_t packedWorldId, bool enable);
bool box3d_world_explode(uint32_t packedWorldId, uint64_t maskBits, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, float radius, float falloff, float impulsePerArea);
bool box3d_world_dump_memory_stats(uint32_t packedWorldId);

// Body extensions
int32_t box3d_body_set_type(uint64_t packedBodyId, int32_t bodyType);
bool box3d_body_set_name(uint64_t packedBodyId, const char* name);
bool box3d_body_get_name(uint64_t packedBodyId, char* outBuf, int32_t bufCap);
bool box3d_body_get_local_point(uint64_t packedBodyId, box3d_pos_scalar wx, box3d_pos_scalar wy, box3d_pos_scalar wz, box3d_vec3* out);
bool box3d_body_get_world_point(uint64_t packedBodyId, float lx, float ly, float lz, box3d_pos_scalar* ox, box3d_pos_scalar* oy, box3d_pos_scalar* oz);
bool box3d_body_get_local_vector(uint64_t packedBodyId, float wx, float wy, float wz, box3d_vec3* out);
bool box3d_body_get_world_vector(uint64_t packedBodyId, float lx, float ly, float lz, box3d_vec3* out);
bool box3d_body_get_local_point_velocity(uint64_t packedBodyId, float lx, float ly, float lz, box3d_vec3* out);
bool box3d_body_get_world_point_velocity(uint64_t packedBodyId, box3d_pos_scalar wx, box3d_pos_scalar wy, box3d_pos_scalar wz, box3d_vec3* out);
bool box3d_body_get_local_rotational_inertia(uint64_t packedBodyId, box3d_matrix3* out);
bool box3d_body_get_inverse_mass(uint64_t packedBodyId, float* out);
bool box3d_body_get_world_inverse_rotational_inertia(uint64_t packedBodyId, box3d_matrix3* out);
bool box3d_body_get_local_center(uint64_t packedBodyId, box3d_vec3* out);
bool box3d_body_get_mass_data(uint64_t packedBodyId, box3d_mass_data* out);
int32_t box3d_body_set_mass_data(uint64_t packedBodyId, const box3d_mass_data* in);
bool box3d_body_get_linear_damping(uint64_t packedBodyId, float* out);
bool box3d_body_set_linear_damping(uint64_t packedBodyId, float damping);
bool box3d_body_get_angular_damping(uint64_t packedBodyId, float* out);
bool box3d_body_set_angular_damping(uint64_t packedBodyId, float damping);
bool box3d_body_get_gravity_scale(uint64_t packedBodyId, float* out);
bool box3d_body_set_gravity_scale(uint64_t packedBodyId, float scale);
bool box3d_body_enable_sleep(uint64_t packedBodyId, bool enable);
bool box3d_body_is_sleep_enabled(uint64_t packedBodyId, bool* out);
bool box3d_body_get_sleep_threshold(uint64_t packedBodyId, float* out);
bool box3d_body_set_sleep_threshold(uint64_t packedBodyId, float threshold);
bool box3d_body_is_enabled(uint64_t packedBodyId, bool* out);
bool box3d_body_disable(uint64_t packedBodyId);
bool box3d_body_enable(uint64_t packedBodyId);
bool box3d_body_is_fixed_rotation(uint64_t packedBodyId, bool* out);
int32_t box3d_body_set_fixed_rotation(uint64_t packedBodyId, bool flag);
bool box3d_body_is_bullet(uint64_t packedBodyId, bool* out);
bool box3d_body_set_bullet(uint64_t packedBodyId, bool flag);
bool box3d_body_enable_contact_recycling(uint64_t packedBodyId, bool flag);
bool box3d_body_is_contact_recycling_enabled(uint64_t packedBodyId, bool* out);
bool box3d_body_compute_aabb(uint64_t packedBodyId, box3d_aabb* out);
bool box3d_body_get_closest_point(uint64_t packedBodyId, float tx, float ty, float tz, box3d_vec3* outPt, float* outDist);

// Shape extensions
int32_t box3d_shape_set_density(uint64_t packedShapeId, float density, bool updateBodyMass);
int32_t box3d_shape_get_surface_material(uint64_t packedShapeId, box3d_surface_material* out);
int32_t box3d_shape_set_surface_material(uint64_t packedShapeId, const box3d_surface_material* in);
bool box3d_shape_get_mesh_material_count(uint64_t packedShapeId, int32_t* outCount);
int32_t box3d_shape_get_mesh_surface_material(uint64_t packedShapeId, int32_t index, box3d_surface_material* out);
int32_t box3d_shape_set_mesh_material(uint64_t packedShapeId, int32_t index, const box3d_surface_material* in);
bool box3d_shape_get_filter(uint64_t packedShapeId, uint64_t* outCat, uint64_t* outMask, int32_t* outGroup);
bool box3d_shape_set_filter(uint64_t packedShapeId, uint64_t cat, uint64_t mask, int32_t group, bool invokeContacts);
bool box3d_shape_enable_pre_solve_events(uint64_t packedShapeId, bool flag);
bool box3d_shape_are_pre_solve_events_enabled(uint64_t packedShapeId, bool* out);
bool box3d_shape_ray_cast(uint64_t packedShapeId, box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz, float tx, float ty, float tz, box3d_ray_result* out);
int32_t box3d_shape_get_sphere(uint64_t packedShapeId, float* cx, float* cy, float* cz, float* r);
int32_t box3d_shape_get_capsule(uint64_t packedShapeId, float* c1x, float* c1y, float* c1z, float* c2x, float* c2y, float* c2z, float* r);
int32_t box3d_shape_get_mesh_scale(uint64_t packedShapeId, float* sx, float* sy, float* sz);
bool box3d_shape_set_sphere(uint64_t packedShapeId, float cx, float cy, float cz, float r);
bool box3d_shape_set_capsule(uint64_t packedShapeId, float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r);
int32_t box3d_shape_set_hull(uint64_t packedShapeId, int32_t hullSlot);
int32_t box3d_shape_set_mesh(uint64_t packedShapeId, int32_t meshSlot, float sx, float sy, float sz);
bool box3d_shape_get_aabb(uint64_t packedShapeId, box3d_aabb* out);
bool box3d_shape_compute_mass_data(uint64_t packedShapeId, box3d_mass_data* out);
int32_t box3d_shape_get_closest_point(uint64_t packedShapeId, float tx, float ty, float tz, box3d_vec3* out);
bool box3d_shape_apply_wind(uint64_t packedShapeId, float wx, float wy, float wz, float drag, float lift, bool wake);

// Additions bound after the port to Box3D main (post-v0.1.0 API)
typedef struct box3d_step_task {
	uint64_t fn;
	uint64_t context;
	int32_t type;
	int32_t deferred;
} box3d_step_task;

_Static_assert(sizeof(box3d_step_task) == 24, "box3d_step_task size mismatch");

#define BOX3D_MAX_STEP_TASKS 40

int32_t box3d_get_max_manifold_points(void);
bool box3d_is_avx2_available(void);
bool box3d_world_set_restitution_iterations(uint32_t packedWorldId, int32_t iterations);
bool box3d_world_get_restitution_iterations(uint32_t packedWorldId, int32_t* out);
bool box3d_world_enable_restitution_propagation(uint32_t packedWorldId, bool flag);
bool box3d_world_is_restitution_propagation_enabled(uint32_t packedWorldId, bool* out);
bool box3d_world_set_isotropic_inertia_tolerance(uint32_t packedWorldId, float tolerance);
bool box3d_world_get_isotropic_inertia_tolerance(uint32_t packedWorldId, float* out);
bool box3d_world_enable_sse2_fallback(uint32_t packedWorldId, bool flag);
int32_t box3d_world_begin_step(uint32_t packedWorldId, float dt, int32_t substeps, box3d_step_task* out, int32_t cap, int32_t* outCount, int32_t* outJoinCount);
int32_t box3d_world_continue_step(uint32_t packedWorldId, box3d_step_task* out, int32_t cap, int32_t* outCount, int32_t* outJoinCount);
bool box3d_body_set_safety_factor(uint64_t packedBodyId, float safetyFactor);
bool box3d_body_get_safety_factor(uint64_t packedBodyId, float* out);
bool box3d_body_allow_fast_rotation(uint64_t packedBodyId, bool flag);
bool box3d_body_is_fast_rotation_allowed(uint64_t packedBodyId, bool* out);
bool box3d_body_get_min_extent(uint64_t packedBodyId, float* out);
bool box3d_body_get_max_extent(uint64_t packedBodyId, box3d_vec3* out);
bool box3d_body_get_max_extent_origin(uint64_t packedBodyId, box3d_vec3* out);
bool box3d_shape_set_name(uint64_t packedShapeId, const char* name);
bool box3d_shape_get_name(uint64_t packedShapeId, char* out, int32_t cap);
int32_t box3d_shape_apply_buoyancy(uint64_t packedShapeId, float nx, float ny, float nz, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, float density, float vx, float vy, float vz, float linearDrag, float angularDrag, bool wake);

#include "bridge_compound_geom.h"
#include "bridge_queries_collision.h"
#include "bridge_joints.h"
#include "bridge_draw_recording.h"

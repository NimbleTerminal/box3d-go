// SPDX-License-Identifier: MIT
#pragma once

#include <stdbool.h>
#include <stdint.h>

#include "box3d/box3d.h"

#if defined(BOX3D_DOUBLE_PRECISION)
typedef double box3d_pos_scalar;
#else
typedef float box3d_pos_scalar;
#endif

enum {
	BOX3D_STATUS_OK = 0,
	BOX3D_STATUS_INVALID_ID = 1,
	BOX3D_STATUS_INVALID_GEOMETRY = 2,
	BOX3D_STATUS_STATIC_REQUIRED = 3,
	BOX3D_STATUS_INVALID_CONFIG = 4,
	BOX3D_STATUS_WORLD_LOCKED = 5,
	BOX3D_STATUS_TYPE_MISMATCH = 6,
};

typedef struct box3d_vec3 {
	float x, y, z;
} box3d_vec3;

_Static_assert(sizeof(box3d_vec3) == 12, "box3d_vec3 size mismatch");

// Flat handle matching Go's box3d.Body layout (12 bytes, 4-byte aligned, pointer-free).
typedef struct box3d_body_handle {
	int32_t index1;
	uint16_t world0;
	uint16_t generation;
	uint16_t worldGen;
	uint16_t pad;
} box3d_body_handle;

_Static_assert(sizeof(box3d_body_handle) == 12, "box3d_body_handle size mismatch");

// Flat handle matching Go's box3d.Shape layout (12 bytes, 4-byte aligned, pointer-free).
typedef struct box3d_shape_handle {
	int32_t index1;
	uint16_t world0;
	uint16_t generation;
	uint16_t worldGen;
	uint16_t pad;
} box3d_shape_handle;

_Static_assert(sizeof(box3d_shape_handle) == 12, "box3d_shape_handle size mismatch");

// Flat handle matching Go's box3d.Contact layout (12 bytes, 4-byte aligned, pointer-free).
typedef struct box3d_contact_handle {
	int32_t index1;
	uint16_t world0;
	uint16_t worldGen;
	uint32_t generation;
} box3d_contact_handle;

_Static_assert(sizeof(box3d_contact_handle) == 12, "box3d_contact_handle size mismatch");

// Flat world-space transform matching Go's box3d.Transform layout.
typedef struct box3d_transform {
	box3d_pos_scalar px, py, pz;
	float qx, qy, qz, qw;
} box3d_transform;

#if defined(BOX3D_DOUBLE_PRECISION)
_Static_assert(sizeof(box3d_transform) == 40, "box3d_transform float64 size mismatch");
#else
_Static_assert(sizeof(box3d_transform) == 28, "box3d_transform float32 size mismatch");
#endif

// Flat post-step event & manifold structs matching Go's box3d event/contact types byte-for-byte.
typedef struct box3d_body_move_event {
	box3d_transform transform;
	box3d_body_handle body;
	uint8_t fellAsleep;
	uint8_t pad[3];
} box3d_body_move_event;

typedef struct box3d_sensor_touch_event {
	box3d_shape_handle sensorShape;
	box3d_shape_handle visitorShape;
} box3d_sensor_touch_event;

_Static_assert(sizeof(box3d_sensor_touch_event) == 24, "box3d_sensor_touch_event size mismatch");

typedef struct box3d_contact_touch_event {
	box3d_shape_handle shapeA;
	box3d_shape_handle shapeB;
	box3d_contact_handle contact;
} box3d_contact_touch_event;

_Static_assert(sizeof(box3d_contact_touch_event) == 36, "box3d_contact_touch_event size mismatch");

typedef struct box3d_contact_hit_event {
	box3d_shape_handle shapeA;
	box3d_shape_handle shapeB;
	box3d_contact_handle contact;
	box3d_pos_scalar pointX, pointY, pointZ;
	float normalX, normalY, normalZ;
	float approachSpeed;
	float linVelAX, linVelAY, linVelAZ;
	float angVelAX, angVelAY, angVelAZ;
	float linVelBX, linVelBY, linVelBZ;
	float angVelBX, angVelBY, angVelBZ;
	uint64_t userMaterialIdA;
	uint64_t userMaterialIdB;
} box3d_contact_hit_event;

typedef struct box3d_manifold_point {
	box3d_vec3 anchorA;
	box3d_vec3 anchorB;
	float separation;
	float baseSeparation;
	float normalImpulse;
	float totalNormalImpulse;
	float normalVelocity;
	uint32_t featureId;
	int32_t triangleIndex;
	uint8_t persisted;
	uint8_t triangleFeature; // b3TriangleFeature
	uint8_t meshFlags;       // b3MeshContactFlags
	uint8_t pad;
} box3d_manifold_point;

_Static_assert(sizeof(box3d_manifold_point) == 56, "box3d_manifold_point size mismatch");

typedef struct box3d_manifold {
	box3d_manifold_point points[4];
	box3d_vec3 normal;
	float twistImpulse;
	box3d_vec3 frictionImpulse;
	box3d_vec3 rollingImpulse;
	int32_t pointCount;
} box3d_manifold;

_Static_assert(sizeof(box3d_manifold) == 268, "box3d_manifold size mismatch");

typedef struct box3d_contact_header {
	box3d_contact_handle contact;
	box3d_shape_handle shapeA;
	box3d_shape_handle shapeB;
	int32_t manifoldStart;
	int32_t manifoldCount;
} box3d_contact_header;

_Static_assert(sizeof(box3d_contact_header) == 44, "box3d_contact_header size mismatch");

#if defined(BOX3D_DOUBLE_PRECISION)
_Static_assert(sizeof(box3d_body_move_event) == 56, "box3d_body_move_event float64 size mismatch");
_Static_assert(sizeof(box3d_contact_hit_event) == 144, "box3d_contact_hit_event float64 size mismatch");
#else
_Static_assert(sizeof(box3d_body_move_event) == 44, "box3d_body_move_event float32 size mismatch");
_Static_assert(sizeof(box3d_contact_hit_event) == 128, "box3d_contact_hit_event float32 size mismatch");
#endif

typedef struct box3d_surface_material {
	float friction;
	float restitution;
	float rollingResistance;
	float tangentVelX, tangentVelY, tangentVelZ;
	uint32_t customColor;
	uint32_t pad;
	uint64_t userMaterialId;
} box3d_surface_material;

_Static_assert(sizeof(box3d_surface_material) == 40, "box3d_surface_material size mismatch");

typedef struct box3d_world_def {
	float gravityX, gravityY, gravityZ;
	float restitutionThreshold;
	float hitEventThreshold;
	float contactHertz;
	float contactDampingRatio;
	float contactSpeed;
	float maximumLinearSpeed;
	float isotropicInertiaTolerance;
	int32_t restitutionIterations;
	uint32_t workerCount;
	int32_t expectedWorld0;
	int32_t staticShapeCap;
	int32_t dynamicShapeCap;
	int32_t staticBodyCap;
	int32_t dynamicBodyCap;
	int32_t contactCap;
	bool enableSleep;
	bool enableContinuous;
	bool enableRestitutionPropagation;
	bool hasFrictionCallback;
	bool hasRestitutionCallback;
	bool hasTaskCallbacks;
	bool hasDebugShapeCallbacks;
} box3d_world_def;

typedef struct box3d_body_def {
	int32_t type;
	box3d_pos_scalar posX, posY, posZ;
	float rotX, rotY, rotZ, rotW;
	float linVelX, linVelY, linVelZ;
	float angVelX, angVelY, angVelZ;
	float linearDamping;
	float angularDamping;
	float gravityScale;
	float sleepThreshold;
	float safetyFactor;
	bool fixedRotation;
	bool enableSleep;
	bool isAwake;
	bool isBullet;
	bool isEnabled;
	bool allowFastRotation;
	bool enableContactRecycling;
} box3d_body_def;

typedef struct box3d_shape_def {
	float friction;
	float restitution;
	float rollingResistance;
	float tangentVelX, tangentVelY, tangentVelZ;
	uint64_t userMaterialId;
	uint32_t customColor;
	float density;
	float explosionScale;
	uint64_t categoryBits;
	uint64_t maskBits;
	int32_t groupIndex;
	bool isSensor;
	bool enableSensorEvents;
	bool enableContactEvents;
	bool enableHitEvents;
	bool enableCustomFiltering;
	bool enablePreSolveEvents;
	bool invokeContactCreation;
	bool updateBodyMass;
	bool enableSpeculativeContact;
} box3d_shape_def;

typedef struct box3d_ray_result {
	int32_t shapeIndex1;
	uint16_t shapeWorld0;
	uint16_t shapeGeneration;
	box3d_pos_scalar pointX, pointY, pointZ;
	float normalX, normalY, normalZ;
	uint64_t userMaterialId;
	float fraction;
	int32_t triangleIndex;
	int32_t childIndex;
	int32_t nodeVisits;
	int32_t leafVisits;
	bool hit;
} box3d_ray_result;

typedef struct box3d_contact_event_counts {
	int32_t beginTotal;
	int32_t endTotal;
	int32_t hitTotal;
	int32_t ok;
} box3d_contact_event_counts;

typedef struct box3d_contact_data_result {
	box3d_shape_handle shapeA;
	box3d_shape_handle shapeB;
	int32_t totalManifolds;
	int32_t ok;
} box3d_contact_data_result;

void box3d_get_version(int32_t* major, int32_t* minor, int32_t* revision);
bool box3d_is_double_precision(void);
int64_t box3d_get_byte_count(void);
int32_t box3d_get_world_count(void);
float box3d_min_box_half_extent(void);

uint32_t box3d_create_world(const box3d_world_def* def);
void box3d_destroy_world(uint32_t packedWorldId);
bool box3d_world_step(uint32_t packedWorldId, float dt, int32_t substeps);
bool box3d_world_get_gravity(uint32_t packedWorldId, float* gx, float* gy, float* gz);
bool box3d_world_set_gravity(uint32_t packedWorldId, float gx, float gy, float gz);
bool box3d_world_get_hit_event_threshold(uint32_t packedWorldId, float* outValue);
bool box3d_world_set_hit_event_threshold(uint32_t packedWorldId, float value);
bool box3d_world_get_awake_body_count(uint32_t packedWorldId, int32_t* outCount);
int32_t box3d_world_read_body_events(uint32_t packedWorldId, box3d_body_move_event* outEvents, int32_t capacity);
int64_t box3d_world_read_sensor_events(
	uint32_t packedWorldId,
	box3d_sensor_touch_event* outBegin, int32_t beginCap,
	box3d_sensor_touch_event* outEnd, int32_t endCap
);
box3d_contact_event_counts box3d_world_read_contact_events(
	uint32_t packedWorldId,
	box3d_contact_touch_event* outBegin, int32_t beginCap,
	box3d_contact_touch_event* outEnd, int32_t endCap,
	box3d_contact_hit_event* outHit, int32_t hitCap
);

// Batched world transform read. Returns -1 on success, or the 0-based index of the first invalid body.
int32_t box3d_world_get_transforms(uint32_t packedWorldId, const box3d_body_handle* bodies, box3d_transform* out, int32_t count);

bool box3d_world_cast_ray_closest(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits,
	box3d_ray_result* out
);

uint64_t box3d_create_body(uint32_t packedWorldId, const box3d_body_def* def);
bool box3d_destroy_body(uint64_t packedBodyId);
bool box3d_body_is_valid(uint64_t packedBodyId);
bool box3d_body_get_type(uint64_t packedBodyId, int32_t* outType);
bool box3d_body_get_transform(uint64_t packedBodyId, box3d_transform* out);
bool box3d_body_set_transform(uint64_t packedBodyId, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, float qx, float qy, float qz, float qw);
bool box3d_body_set_target_transform(uint64_t packedBodyId, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, float qx, float qy, float qz, float qw, float dt, bool wake);
bool box3d_body_get_world_center(uint64_t packedBodyId, box3d_pos_scalar* px, box3d_pos_scalar* py, box3d_pos_scalar* pz);
bool box3d_body_get_linear_velocity(uint64_t packedBodyId, float* vx, float* vy, float* vz);
bool box3d_body_set_linear_velocity(uint64_t packedBodyId, float vx, float vy, float vz);
bool box3d_body_get_angular_velocity(uint64_t packedBodyId, float* wx, float* wy, float* wz);
int32_t box3d_body_set_angular_velocity(uint64_t packedBodyId, float wx, float wy, float wz);
int32_t box3d_body_apply_force(uint64_t packedBodyId, float fx, float fy, float fz, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, bool wake);
int32_t box3d_body_apply_force_to_center(uint64_t packedBodyId, float fx, float fy, float fz, bool wake);
int32_t box3d_body_apply_torque(uint64_t packedBodyId, float tx, float ty, float tz, bool wake);
int32_t box3d_body_apply_linear_impulse(uint64_t packedBodyId, float ix, float iy, float iz, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, bool wake);
int32_t box3d_body_apply_linear_impulse_to_center(uint64_t packedBodyId, float ix, float iy, float iz, bool wake);
int32_t box3d_body_apply_angular_impulse(uint64_t packedBodyId, float ix, float iy, float iz, bool wake);
bool box3d_body_is_awake(uint64_t packedBodyId, bool* outAwake);
bool box3d_body_set_awake(uint64_t packedBodyId, bool awake);
bool box3d_body_get_mass(uint64_t packedBodyId, float* outMass);
int32_t box3d_body_apply_mass_from_shapes(uint64_t packedBodyId);
bool box3d_body_enable_hit_events(uint64_t packedBodyId, bool enable);
bool box3d_body_get_shape_count(uint64_t packedBodyId, int32_t* outCount);
int32_t box3d_body_read_shapes(uint64_t packedBodyId, uint16_t worldGen, box3d_shape_handle* outShapes, int32_t capacity);
bool box3d_body_get_contact_capacity(uint64_t packedBodyId, int32_t* outCapacity);
int64_t box3d_body_read_contact_data(
	uint64_t packedBodyId,
	uint16_t worldGen,
	box3d_contact_header* outHeaders, int32_t headerCap,
	box3d_manifold* outManifolds, int32_t manifoldCap
);

int32_t box3d_create_box_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	float hx, float hy, float hz,
	float cx, float cy, float cz,
	float qx, float qy, float qz, float qw,
	uint64_t* outPackedShapeId
);
int32_t box3d_create_sphere_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	float cx, float cy, float cz,
	float radius,
	uint64_t* outPackedShapeId
);
int32_t box3d_create_capsule_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	float c1x, float c1y, float c1z,
	float c2x, float c2y, float c2z,
	float radius,
	uint64_t* outPackedShapeId
);

// Collision asset slots (caller serializes slot table access via Go mutex).
bool box3d_hull_build_at(int32_t slot, const box3d_vec3* points, int32_t pointCount, int32_t maxVertices);
void box3d_hull_free_at(int32_t slot);
bool box3d_hull_get_stats(int32_t slot, int32_t* outVertexCount, int32_t* outFaceCount, float* outVolume);
int32_t box3d_create_hull_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t hullSlot,
	uint64_t* outPackedShapeId
);
int32_t box3d_create_transformed_hull_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t hullSlot,
	float ox, float oy, float oz,
	float qx, float qy, float qz, float qw,
	float sx, float sy, float sz,
	uint64_t* outPackedShapeId
);

bool box3d_mesh_build_at(
	int32_t slot,
	const box3d_vec3* vertices,
	int32_t vertexCount,
	const int32_t* indices,
	int32_t triangleCount,
	const uint8_t* materialIndices,
	float weldTolerance,
	bool weldVertices,
	bool useMedianSplit,
	bool identifyEdges,
	bool clockWiseWinding
);
void box3d_mesh_free_at(int32_t slot);
bool box3d_mesh_get_stats(int32_t slot, int32_t* outVertexCount, int32_t* outTriangleCount);
int32_t box3d_create_mesh_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t meshSlot,
	float sx, float sy, float sz,
	uint64_t* outPackedShapeId
);

bool box3d_height_field_build_at(
	int32_t slot,
	int32_t countX,
	int32_t countZ,
	const float* heights,
	const uint8_t* materialIndices,
	float sx, float sy, float sz,
	float minHeight,
	float maxHeight,
	bool clockwiseWinding
);
void box3d_height_field_free_at(int32_t slot);
bool box3d_height_field_get_counts(int32_t slot, int32_t* outCountX, int32_t* outCountZ);
int32_t box3d_create_height_field_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t hfSlot,
	uint64_t* outPackedShapeId
);

int32_t box3d_destroy_shape(uint64_t packedShapeId, bool updateBodyMass);
bool box3d_shape_is_valid(uint64_t packedShapeId);
bool box3d_shape_get_type(uint64_t packedShapeId, int32_t* outType);
bool box3d_shape_get_body(uint64_t packedShapeId, uint64_t* outPackedBodyId);
bool box3d_shape_get_density(uint64_t packedShapeId, float* outDensity);
bool box3d_shape_get_friction(uint64_t packedShapeId, float* outFriction);
bool box3d_shape_set_friction(uint64_t packedShapeId, float friction);
bool box3d_shape_get_restitution(uint64_t packedShapeId, float* outRestitution);
bool box3d_shape_set_restitution(uint64_t packedShapeId, float restitution);
bool box3d_shape_is_sensor(uint64_t packedShapeId, bool* outIsSensor);
bool box3d_shape_enable_sensor_events(uint64_t packedShapeId, bool enable);
bool box3d_shape_are_sensor_events_enabled(uint64_t packedShapeId, bool* outEnabled);
bool box3d_shape_enable_contact_events(uint64_t packedShapeId, bool enable);
bool box3d_shape_are_contact_events_enabled(uint64_t packedShapeId, bool* outEnabled);
bool box3d_shape_enable_hit_events(uint64_t packedShapeId, bool enable);
bool box3d_shape_are_hit_events_enabled(uint64_t packedShapeId, bool* outEnabled);
bool box3d_shape_get_sensor_capacity(uint64_t packedShapeId, int32_t* outCapacity);
int32_t box3d_shape_read_sensor_overlaps(uint64_t packedShapeId, uint16_t worldGen, box3d_shape_handle* outVisitors, int32_t capacity);
bool box3d_shape_get_contact_capacity(uint64_t packedShapeId, int32_t* outCapacity);
int64_t box3d_shape_read_contact_data(
	uint64_t packedShapeId,
	uint16_t worldGen,
	box3d_contact_header* outHeaders, int32_t headerCap,
	box3d_manifold* outManifolds, int32_t manifoldCap
);

bool box3d_contact_is_valid(int32_t index1, uint16_t world0, uint32_t generation);
box3d_contact_data_result box3d_contact_read_data(
	int32_t index1, uint16_t world0, uint32_t generation,
	uint16_t worldGen,
	box3d_manifold* outManifolds, int32_t manifoldCap
);

#include "bridge_ext.h"

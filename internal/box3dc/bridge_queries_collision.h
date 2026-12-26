// SPDX-License-Identifier: MIT
#pragma once

#include <stdbool.h>
#include <stdint.h>

typedef struct box3d_tree_stats {
	int32_t nodeVisits;
	int32_t leafVisits;
} box3d_tree_stats;

_Static_assert(sizeof(box3d_tree_stats) == 8, "box3d_tree_stats size mismatch");

typedef struct box3d_cast_output {
	box3d_vec3 normal;
	box3d_vec3 point;
	float fraction;
	int32_t iterations;
	int32_t triangleIndex;
	int32_t childIndex;
	int32_t materialIndex;
	int32_t hit;
} box3d_cast_output;

_Static_assert(sizeof(box3d_cast_output) == 48, "box3d_cast_output size mismatch");

typedef struct box3d_body_cast_result {
	uint64_t packedShapeId;
	uint64_t userMaterialId;
	double px, py, pz;
	box3d_vec3 normal;
	float fraction;
	int32_t triangleIndex;
	int32_t iterations;
	int32_t hit;
	int32_t pad;
} box3d_body_cast_result;

_Static_assert(sizeof(box3d_body_cast_result) == 72, "box3d_body_cast_result size mismatch");

typedef struct box3d_body_plane_result {
	uint64_t packedShapeId;
	box3d_vec3 normal;
	float offset;
	box3d_vec3 point;
	int32_t triangleIndex;
	int32_t childIndex;
	int32_t materialIndex;
} box3d_body_plane_result;

_Static_assert(sizeof(box3d_body_plane_result) == 48, "box3d_body_plane_result size mismatch");

// Size in bytes of one plane inside a BOX3D_CB_PLANE_RESULT payload: plane normal (12), plane
// offset (4), closest point (12), then triangleIndex, childIndex, and materialIndex (4 each).
#define BOX3D_PLANE_RESULT_WIRE_SIZE 40

typedef struct box3d_body_toi_result {
	uint64_t packedShapeId; // 0 on a miss
	double px, py, pz;
	box3d_vec3 normal;
	float fraction; // 1 on a miss
} box3d_body_toi_result;

_Static_assert(sizeof(box3d_body_toi_result) == 48, "box3d_body_toi_result size mismatch");

typedef struct box3d_simplex_cache {
	float metric;
	uint16_t count;
	uint8_t indexA[4];
	uint8_t indexB[4];
	uint16_t pad;
} box3d_simplex_cache;

_Static_assert(sizeof(box3d_simplex_cache) == 16, "box3d_simplex_cache size mismatch");

typedef struct box3d_simplex_vertex {
	box3d_vec3 wA;
	box3d_vec3 wB;
	box3d_vec3 w;
	float a;
	int32_t indexA;
	int32_t indexB;
} box3d_simplex_vertex;

_Static_assert(sizeof(box3d_simplex_vertex) == 48, "box3d_simplex_vertex size mismatch");

typedef struct box3d_simplex {
	box3d_simplex_vertex vertices[4];
	int32_t count;
} box3d_simplex;

_Static_assert(sizeof(box3d_simplex) == 196, "box3d_simplex size mismatch");

typedef struct box3d_distance_output {
	box3d_vec3 pointA;
	box3d_vec3 pointB;
	box3d_vec3 normal;
	float distance;
	int32_t iterations;
	int32_t simplexCount;
} box3d_distance_output;

_Static_assert(sizeof(box3d_distance_output) == 48, "box3d_distance_output size mismatch");

typedef struct box3d_sweep {
	box3d_vec3 localCenter;
	box3d_vec3 c1;
	box3d_vec3 c2;
	float q1x, q1y, q1z, q1w;
	float q2x, q2y, q2z, q2w;
} box3d_sweep;

_Static_assert(sizeof(box3d_sweep) == 68, "box3d_sweep size mismatch");

typedef struct box3d_toi_output {
	int32_t state;
	box3d_vec3 point;
	box3d_vec3 normal;
	float fraction;
	float distance;
	int32_t distanceIterations;
	int32_t pushBackIterations;
	int32_t rootIterations;
	int32_t usedFallback;
} box3d_toi_output;

_Static_assert(sizeof(box3d_toi_output) == 52, "box3d_toi_output size mismatch");

typedef struct box3d_sat_cache {
	float separation;
	uint8_t type;
	uint8_t indexA;
	uint8_t indexB;
	uint8_t hit;
} box3d_sat_cache;

_Static_assert(sizeof(box3d_sat_cache) == 8, "box3d_sat_cache size mismatch");

typedef struct box3d_local_manifold_point {
	box3d_vec3 point;
	float separation;
	uint8_t owner1;
	uint8_t index1;
	uint8_t owner2;
	uint8_t index2;
	int32_t triangleIndex;
	int32_t triangleFeature; // b3TriangleFeature
	uint8_t meshFlags;       // b3MeshContactFlags
	uint8_t pad[3];
} box3d_local_manifold_point;

_Static_assert(sizeof(box3d_local_manifold_point) == 32, "box3d_local_manifold_point size mismatch");

typedef struct box3d_local_manifold {
	box3d_vec3 normal;
	box3d_vec3 triangleNormal;
	int32_t pointCount;
	int32_t triangleIndex;
	int32_t feature;
	int32_t reserved;
	box3d_local_manifold_point points[64];
} box3d_local_manifold;

// 40-byte header followed by 64 points of 32 bytes each.
_Static_assert(sizeof(box3d_local_manifold) == 2088, "box3d_local_manifold size mismatch");

typedef struct box3d_tree_info {
	box3d_aabb rootBounds;
	float areaRatio;
	int32_t height;
	int32_t proxyCount;
	int32_t byteCount;
} box3d_tree_info;

_Static_assert(sizeof(box3d_tree_info) == 40, "box3d_tree_info size mismatch");

// World & Body spatial queries and Character Mover
bool box3d_world_cast_ray_closest_ex(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	box3d_ray_result* out
);

bool box3d_world_overlap_aabb(
	uint32_t packedWorldId,
	const box3d_aabb* aabb,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
);

bool box3d_world_overlap_shape(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
);

bool box3d_world_cast_ray(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
);

bool box3d_world_cast_shape(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
);

// Static-body-only variants (b3World_*_Static). They read only the static broad-phase tree, do not
// require an unlocked world, and are never written to a recording.
bool box3d_world_overlap_aabb_static(
	uint32_t packedWorldId,
	const box3d_aabb* aabb,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
);

bool box3d_world_overlap_shape_static(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
);

bool box3d_world_cast_ray_static(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
);

bool box3d_world_cast_shape_static(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot,
	box3d_tree_stats* outStats
);

bool box3d_world_cast_mover(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot, bool hasFilter,
	float* outFraction
);

bool box3d_world_collide_mover(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	int32_t callSlot
);

bool box3d_body_cast_ray(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	float maxFraction,
	const box3d_transform* bodyTransform,
	box3d_body_cast_result* out
);

bool box3d_body_cast_shape(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	float maxFraction, bool canEncroach,
	const box3d_transform* bodyTransform,
	box3d_body_cast_result* out
);

bool box3d_body_overlap_shape(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	const box3d_vec3* points, int32_t pointCount, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	const box3d_transform* bodyTransform,
	bool* outOverlaps
);

int32_t box3d_body_collide_mover(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	const box3d_transform* bodyTransform,
	box3d_body_plane_result* outPlanes, int32_t planeCapacity
);

bool box3d_body_time_of_impact_mover(
	uint64_t packedBodyId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits, uint64_t filterId, const char* filterName,
	const box3d_transform* bodyTransform1,
	const box3d_transform* bodyTransform2,
	box3d_body_toi_result* out
);

// Standalone DynamicTree (box3d/collision.h)
bool box3d_tree_create_at(int32_t slot, int32_t proxyCapacity);
void box3d_tree_free_at(int32_t slot);
int32_t box3d_tree_create_proxy(int32_t slot, const box3d_aabb* aabb, uint64_t categoryBits, uint64_t userData);
bool box3d_tree_destroy_proxy(int32_t slot, int32_t proxyId);
bool box3d_tree_move_proxy(int32_t slot, int32_t proxyId, const box3d_aabb* aabb);
bool box3d_tree_enlarge_proxy(int32_t slot, int32_t proxyId, const box3d_aabb* aabb);
bool box3d_tree_set_category_bits(int32_t slot, int32_t proxyId, uint64_t categoryBits);
bool box3d_tree_get_category_bits(int32_t slot, int32_t proxyId, uint64_t* outBits);
bool box3d_tree_get_user_data(int32_t slot, int32_t proxyId, uint64_t* outUserData);
bool box3d_tree_get_aabb(int32_t slot, int32_t proxyId, box3d_aabb* outAABB);
bool box3d_tree_query(int32_t slot, const box3d_aabb* aabb, uint64_t maskBits, bool requireAllBits, int32_t callSlot, box3d_tree_stats* outStats);
bool box3d_tree_query_closest(int32_t slot, float px, float py, float pz, uint64_t maskBits, bool requireAllBits, int32_t callSlot, float* inoutMinDistSqr, box3d_tree_stats* outStats);
bool box3d_tree_ray_cast(int32_t slot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, uint64_t maskBits, bool requireAllBits, int32_t callSlot, box3d_tree_stats* outStats);
bool box3d_tree_box_cast(int32_t slot, const box3d_aabb* box, float tx, float ty, float tz, float maxFraction, uint64_t maskBits, bool requireAllBits, int32_t callSlot, box3d_tree_stats* outStats);
int32_t box3d_tree_rebuild(int32_t slot, bool fullBuild);
bool box3d_tree_get_info(int32_t slot, box3d_tree_info* outInfo);
bool box3d_tree_validate(int32_t slot, bool requireNoMoved);
int32_t box3d_tree_read_bytes(int32_t slot, uint8_t* outBytes, int32_t capacity);
bool box3d_tree_load_bytes_at(int32_t slot, const uint8_t* bytes, int32_t byteCount, float scale);

// Standalone Geometry Mass & AABB (box3d/collision.h)
void box3d_compute_sphere_mass(float cx, float cy, float cz, float radius, float density, box3d_mass_data* out);
void box3d_compute_capsule_mass(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius, float density, box3d_mass_data* out);
bool box3d_compute_hull_mass(int32_t hullSlot, float density, box3d_mass_data* out);
void box3d_compute_sphere_aabb(float cx, float cy, float cz, float radius, const box3d_local_transform* xf, box3d_aabb* out);
void box3d_compute_capsule_aabb(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float radius, const box3d_local_transform* xf, box3d_aabb* out);
bool box3d_compute_hull_aabb(int32_t hullSlot, const box3d_local_transform* xf, box3d_aabb* out);
bool box3d_compute_mesh_aabb(int32_t meshSlot, const box3d_local_transform* xf, float sx, float sy, float sz, box3d_aabb* out);
bool box3d_compute_hf_aabb(int32_t hfSlot, const box3d_local_transform* xf, box3d_aabb* out);
bool box3d_compute_compound_aabb(int32_t compoundSlot, const box3d_local_transform* xf, box3d_aabb* out);

// Standalone Local Overlap, RayCast, ShapeCast (box3d/collision.h)
bool box3d_is_valid_ray(float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction);

bool box3d_overlap_sphere(float cx, float cy, float cz, float r, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius);
bool box3d_overlap_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius);
bool box3d_overlap_hull(int32_t hullSlot, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, bool* outOverlaps);
bool box3d_overlap_mesh(int32_t meshSlot, float sx, float sy, float sz, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, bool* outOverlaps);
bool box3d_overlap_hf(int32_t hfSlot, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, bool* outOverlaps);
bool box3d_overlap_compound(int32_t compoundSlot, const box3d_local_transform* xf, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, bool* outOverlaps);

void box3d_ray_cast_sphere(float cx, float cy, float cz, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out);
void box3d_ray_cast_hollow_sphere(float cx, float cy, float cz, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out);
void box3d_ray_cast_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out);
bool box3d_ray_cast_hull(int32_t hullSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out);
bool box3d_ray_cast_mesh(int32_t meshSlot, float sx, float sy, float sz, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out);
bool box3d_ray_cast_hf(int32_t hfSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out);
bool box3d_ray_cast_compound(int32_t compoundSlot, float ox, float oy, float oz, float tx, float ty, float tz, float maxFraction, box3d_cast_output* out);

void box3d_shape_cast_sphere(float cx, float cy, float cz, float r, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out);
void box3d_shape_cast_capsule(float c1x, float c1y, float c1z, float c2x, float c2y, float c2z, float r, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out);
bool box3d_shape_cast_hull(int32_t hullSlot, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out);
bool box3d_shape_cast_mesh(int32_t meshSlot, float sx, float sy, float sz, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out);
bool box3d_shape_cast_hf(int32_t hfSlot, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out);
bool box3d_shape_cast_compound(int32_t compoundSlot, const box3d_vec3* pts, int32_t ptCount, float proxyRadius, float tx, float ty, float tz, float maxFraction, bool canEncroach, box3d_cast_output* out);

// Pairwise GJK Distance, ShapeCast, Sweep, & TimeOfImpact (box3d/collision.h)
void box3d_shape_distance(
	const box3d_vec3* ptsA, int32_t countA, float radiusA,
	const box3d_vec3* ptsB, int32_t countB, float radiusB,
	const box3d_local_transform* xfBtoA, bool useRadii,
	box3d_simplex_cache* inoutCache,
	box3d_simplex* outSimplexes, int32_t simplexCap,
	box3d_distance_output* out
);

void box3d_shape_cast_pair(
	const box3d_vec3* ptsA, int32_t countA, float radiusA,
	const box3d_vec3* ptsB, int32_t countB, float radiusB,
	const box3d_local_transform* xfBtoA,
	float tx, float ty, float tz, float maxFraction, bool canEncroach,
	box3d_cast_output* out
);

void box3d_get_sweep_transform(const box3d_sweep* sweep, float time, box3d_local_transform* out);

void box3d_time_of_impact(
	const box3d_vec3* ptsA, int32_t countA, float radiusA, const box3d_sweep* sweepA,
	const box3d_vec3* ptsB, int32_t countB, float radiusB, const box3d_sweep* sweepB,
	float maxFraction,
	box3d_toi_output* out
);

// Local Narrow-Phase Manifold Collision (box3d/collision.h)
void box3d_collide_spheres(
	float ax, float ay, float az, float ar,
	float bx, float by, float bz, float br,
	const box3d_local_transform* xfBtoA,
	box3d_local_manifold* out
);

void box3d_collide_capsule_and_sphere(
	float a1x, float a1y, float a1z, float a2x, float a2y, float a2z, float ar,
	float bx, float by, float bz, float br,
	const box3d_local_transform* xfBtoA,
	box3d_local_manifold* out
);

bool box3d_collide_hull_and_sphere(
	int32_t hullSlotA,
	float bx, float by, float bz, float br,
	const box3d_local_transform* xfBtoA,
	box3d_simplex_cache* inoutCache,
	box3d_local_manifold* out
);

void box3d_collide_capsules(
	float a1x, float a1y, float a1z, float a2x, float a2y, float a2z, float ar,
	float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br,
	const box3d_local_transform* xfBtoA,
	box3d_local_manifold* out
);

bool box3d_collide_hull_and_capsule(
	int32_t hullSlotA,
	float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br,
	const box3d_local_transform* xfBtoA,
	box3d_simplex_cache* inoutCache,
	box3d_local_manifold* out
);

bool box3d_collide_hulls(
	int32_t hullSlotA, int32_t hullSlotB,
	const box3d_local_transform* xfBtoA,
	box3d_sat_cache* inoutCache,
	box3d_local_manifold* out
);

void box3d_collide_triangle_and_sphere(
	const box3d_vec3 triA[3],
	float bx, float by, float bz, float br,
	box3d_local_manifold* out
);

void box3d_collide_triangle_and_capsule(
	const box3d_vec3 triA[3],
	float b1x, float b1y, float b1z, float b2x, float b2y, float b2z, float br,
	box3d_simplex_cache* inoutCache,
	box3d_local_manifold* out
);

bool box3d_collide_triangle_and_hull(
	const box3d_vec3 triA[3],
	int32_t hullSlotB,
	bool enableSpeculative,
	box3d_sat_cache* inoutCache,
	box3d_local_manifold* out
);

// Mesh-vs-convex manifold builders (b3CollideMeshAndHull / b3CollideMeshAndSphere). They write up
// to min(capacity, BOX3D_MAX_MESH_MANIFOLDS) manifolds expressed in the mesh frame and return the
// count, or -1 for a bad slot or argument.
#define BOX3D_MAX_MESH_MANIFOLDS 8

int32_t box3d_collide_mesh_and_hull(
	int32_t meshSlotA, float sx, float sy, float sz,
	int32_t hullSlotB,
	const box3d_local_transform* xfBtoA,
	bool enableSpeculative, bool handleGhosts,
	box3d_manifold* outManifolds, int32_t capacity
);

int32_t box3d_collide_mesh_and_sphere(
	int32_t meshSlotA, float sx, float sy, float sz,
	float bx, float by, float bz, float br,
	const box3d_local_transform* xfBtoA,
	bool enableSpeculative, bool handleGhosts,
	box3d_manifold* outManifolds, int32_t capacity
);

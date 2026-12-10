// SPDX-License-Identifier: MIT
#pragma once

#include <stdbool.h>
#include <stdint.h>

typedef struct box3d_plane {
	box3d_vec3 normal;
	float offset;
} box3d_plane;

_Static_assert(sizeof(box3d_plane) == 16, "box3d_plane size mismatch");

typedef struct box3d_hull_half_edge {
	uint8_t next;
	uint8_t twin;
	uint8_t origin;
	uint8_t face;
} box3d_hull_half_edge;

_Static_assert(sizeof(box3d_hull_half_edge) == 4, "box3d_hull_half_edge size mismatch");

typedef struct box3d_hull_header {
	box3d_aabb aabb;
	float surfaceArea;
	float volume;
	float innerRadius;
	box3d_vec3 center;
	box3d_matrix3 centralInertia;
	int32_t vertexCount;
	int32_t edgeCount;
	int32_t faceCount;
} box3d_hull_header;

_Static_assert(sizeof(box3d_hull_header) == 96, "box3d_hull_header size mismatch");

typedef struct box3d_mesh_triangle {
	int32_t index1;
	int32_t index2;
	int32_t index3;
} box3d_mesh_triangle;

_Static_assert(sizeof(box3d_mesh_triangle) == 12, "box3d_mesh_triangle size mismatch");

typedef struct box3d_mesh_node {
	box3d_vec3 lowerBound;
	uint32_t rawData;
	box3d_vec3 upperBound;
	uint32_t triangleOffset;
} box3d_mesh_node;

_Static_assert(sizeof(box3d_mesh_node) == 32, "box3d_mesh_node size mismatch");

typedef struct box3d_mesh_header {
	box3d_aabb bounds;
	float surfaceArea;
	int32_t treeHeight;
	int32_t degenerateCount;
	int32_t nodeCount;
	int32_t vertexCount;
	int32_t triangleCount;
	int32_t materialCount;
} box3d_mesh_header;

_Static_assert(sizeof(box3d_mesh_header) == 52, "box3d_mesh_header size mismatch");

typedef struct box3d_hf_header {
	box3d_aabb aabb;
	float minHeight;
	float maxHeight;
	float heightScale;
	box3d_vec3 scale;
	int32_t columnCount;
	int32_t rowCount;
	int32_t clockwise;
} box3d_hf_header;

_Static_assert(sizeof(box3d_hf_header) == 60, "box3d_hf_header size mismatch");

typedef struct box3d_local_transform {
	float px, py, pz;
	float qx, qy, qz, qw;
} box3d_local_transform;

_Static_assert(sizeof(box3d_local_transform) == 28, "box3d_local_transform size mismatch");

typedef struct box3d_compound_capsule_def {
	float c1x, c1y, c1z;
	float c2x, c2y, c2z;
	float radius;
	float pad;
	box3d_surface_material material;
} box3d_compound_capsule_def;

_Static_assert(sizeof(box3d_compound_capsule_def) == 72, "box3d_compound_capsule_def size mismatch");

typedef struct box3d_compound_sphere_def {
	float cx, cy, cz;
	float radius;
	box3d_surface_material material;
} box3d_compound_sphere_def;

_Static_assert(sizeof(box3d_compound_sphere_def) == 56, "box3d_compound_sphere_def size mismatch");

typedef struct box3d_compound_hull_def {
	int32_t hullSlot;
	box3d_local_transform transform;
	box3d_surface_material material;
} box3d_compound_hull_def;

_Static_assert(sizeof(box3d_compound_hull_def) == 72, "box3d_compound_hull_def size mismatch");

typedef struct box3d_compound_mesh_def {
	int32_t meshSlot;
	int32_t materialCount;
	box3d_local_transform transform;
	float sx, sy, sz;
	box3d_surface_material materials[4];
} box3d_compound_mesh_def;

_Static_assert(sizeof(box3d_compound_mesh_def) == 208, "box3d_compound_mesh_def size mismatch");

typedef struct box3d_compound_stats {
	int32_t capsuleCount;
	int32_t hullCount;
	int32_t meshCount;
	int32_t sphereCount;
	int32_t sharedHullCount;
	int32_t sharedMeshCount;
	int32_t materialCount;
	int32_t byteCount;
} box3d_compound_stats;

_Static_assert(sizeof(box3d_compound_stats) == 32, "box3d_compound_stats size mismatch");

const b3CompoundData* box3d_get_compound_slot(int32_t slot);
bool box3d_put_compound_slot(int32_t slot, b3CompoundData* compound);
void box3d_compound_free_at(int32_t slot);

// Raw Hull geometry accessors & procedural builders
bool box3d_hull_get_header(int32_t slot, box3d_hull_header* out);
bool box3d_hull_read_arrays(
	int32_t slot,
	box3d_vec3* outPoints,
	uint8_t* outVertexEdges,
	box3d_hull_half_edge* outEdges,
	uint8_t* outFaceEdges,
	box3d_plane* outPlanes
);
int32_t box3d_shape_get_hull_header(uint64_t packedShapeId, box3d_hull_header* out);
int32_t box3d_shape_read_hull_arrays(
	uint64_t packedShapeId,
	box3d_vec3* outPoints,
	uint8_t* outVertexEdges,
	box3d_hull_half_edge* outEdges,
	uint8_t* outFaceEdges,
	box3d_plane* outPlanes
);
bool box3d_hull_clone_at(int32_t dstSlot, int32_t srcSlot);
bool box3d_hull_clone_transformed_at(
	int32_t dstSlot, int32_t srcSlot,
	float px, float py, float pz,
	float qx, float qy, float qz, float qw,
	float sx, float sy, float sz
);
bool box3d_hull_make_box_at(
	int32_t slot,
	float hx, float hy, float hz,
	float px, float py, float pz,
	float qx, float qy, float qz, float qw
);
bool box3d_hull_make_scaled_box_at(
	int32_t slot,
	float hx, float hy, float hz,
	float px, float py, float pz,
	float qx, float qy, float qz, float qw,
	float sx, float sy, float sz
);
bool box3d_hull_build_cylinder_at(int32_t slot, float height, float radius, float yOffset, int32_t sides);
bool box3d_hull_build_cone_at(int32_t slot, float height, float radius1, float radius2, int32_t slices);
bool box3d_hull_build_rock_at(int32_t slot, float radius);

// Raw Mesh geometry accessors, QueryAABB, & procedural builders
bool box3d_mesh_get_header(int32_t slot, box3d_mesh_header* out);
bool box3d_mesh_read_arrays(
	int32_t slot,
	box3d_mesh_node* outNodes,
	box3d_vec3* outVertices,
	box3d_mesh_triangle* outTriangles,
	uint8_t* outMatIndices,
	uint8_t* outFlags
);
int32_t box3d_shape_get_mesh_header(uint64_t packedShapeId, box3d_mesh_header* out, box3d_vec3* outScale);
int32_t box3d_shape_read_mesh_arrays(
	uint64_t packedShapeId,
	box3d_mesh_node* outNodes,
	box3d_vec3* outVertices,
	box3d_mesh_triangle* outTriangles,
	uint8_t* outMatIndices,
	uint8_t* outFlags
);
bool box3d_mesh_query_aabb(int32_t slot, float sx, float sy, float sz, const box3d_aabb* bounds, int32_t callSlot);
bool box3d_mesh_build_with_degenerates_at(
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
	int32_t* outDegenerates,
	int32_t degenerateCap,
	int32_t* outDegenerateCount
);
bool box3d_mesh_build_grid_at(int32_t slot, int32_t xCount, int32_t zCount, float cellWidth, int32_t materialCount, bool identifyEdges);
bool box3d_mesh_build_wave_at(int32_t slot, int32_t xCount, int32_t zCount, float cellWidth, float amplitude, float rowFrequency, float colFrequency);
bool box3d_mesh_build_torus_at(int32_t slot, int32_t radialRes, int32_t tubularRes, float radius, float thickness);
bool box3d_mesh_build_box_at(int32_t slot, float cx, float cy, float cz, float ex, float ey, float ez, bool identifyEdges);
bool box3d_mesh_build_hollow_box_at(int32_t slot, float cx, float cy, float cz, float ex, float ey, float ez);
bool box3d_mesh_build_platform_at(int32_t slot, float cx, float cy, float cz, float height, float topWidth, float bottomWidth);

// Raw HeightField geometry accessors, QueryAABB, & procedural builders
bool box3d_height_field_get_header(int32_t slot, box3d_hf_header* out);
bool box3d_height_field_read_arrays(
	int32_t slot,
	uint16_t* outHeights,
	uint8_t* outMatIndices,
	uint8_t* outFlags
);
int32_t box3d_shape_get_hf_header(uint64_t packedShapeId, box3d_hf_header* out);
int32_t box3d_shape_read_hf_arrays(
	uint64_t packedShapeId,
	uint16_t* outHeights,
	uint8_t* outMatIndices,
	uint8_t* outFlags
);
bool box3d_height_field_query_aabb(int32_t slot, const box3d_aabb* bounds, int32_t callSlot);
bool box3d_height_field_build_grid_at(int32_t slot, int32_t rowCount, int32_t colCount, float sx, float sy, float sz, bool makeHoles);
bool box3d_height_field_build_wave_at(int32_t slot, int32_t rowCount, int32_t colCount, float sx, float sy, float sz, float rowFreq, float colFreq, bool makeHoles);

// Compound asset builders, serialization, accessors, QueryAABB, & CreateCompoundShape
int32_t box3d_compound_build_at(
	int32_t slot,
	const box3d_compound_capsule_def* capsules, int32_t capsuleCount,
	const box3d_compound_hull_def* hulls, int32_t hullCount,
	const box3d_compound_mesh_def* meshes, int32_t meshCount,
	const box3d_compound_sphere_def* spheres, int32_t sphereCount
);
bool box3d_compound_get_stats(int32_t slot, box3d_compound_stats* out);
int32_t box3d_compound_read_bytes(int32_t slot, uint8_t* outBytes, int32_t capacity);
bool box3d_compound_load_bytes_at(int32_t slot, const uint8_t* bytes, int32_t byteCount);
int32_t box3d_compound_read_materials(int32_t slot, box3d_surface_material* outMats, int32_t capacity);
bool box3d_compound_get_capsule(int32_t slot, int32_t index, float* c1x, float* c1y, float* c1z, float* c2x, float* c2y, float* c2z, float* radius, int32_t* outMatIdx);
bool box3d_compound_get_sphere(int32_t slot, int32_t index, float* cx, float* cy, float* cz, float* radius, int32_t* outMatIdx);
bool box3d_compound_get_hull_info(int32_t slot, int32_t index, box3d_local_transform* outXf, int32_t* outMatIdx, box3d_hull_header* outHeader);
bool box3d_compound_read_hull_arrays(
	int32_t slot, int32_t index,
	box3d_vec3* outPoints,
	uint8_t* outVertexEdges,
	box3d_hull_half_edge* outEdges,
	uint8_t* outFaceEdges,
	box3d_plane* outPlanes
);
bool box3d_compound_get_mesh_info(int32_t slot, int32_t index, box3d_local_transform* outXf, box3d_vec3* outScale, int32_t outMatIndices4[4], box3d_mesh_header* outHeader);
bool box3d_compound_read_mesh_arrays(
	int32_t slot, int32_t index,
	box3d_mesh_node* outNodes,
	box3d_vec3* outVertices,
	box3d_mesh_triangle* outTriangles,
	uint8_t* outMatIndices,
	uint8_t* outFlags
);
bool box3d_compound_query_aabb(int32_t slot, const box3d_aabb* bounds, int32_t callSlot);
int32_t box3d_create_compound_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t compoundSlot,
	uint64_t* outPackedShapeId
);

// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

typedef int box3d_wasm_abi_cg_nonempty_tu;

#if defined(__wasi__)

#include "bridge.h"

#include <stdint.h>
#include <string.h>

#define BOX3D_WASM_EXPORT(name) __attribute__((export_name(name)))

extern uint8_t* box3d_wasm_scratch_raw(void);

static inline uint64_t cg_pack_u64(uint32_t hi, uint32_t lo) {
	return ((uint64_t)hi << 32) | (uint64_t)lo;
}

static inline float cg_read_f32(uint32_t off) {
	float v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

static inline int32_t cg_read_i32(uint32_t off) {
	int32_t v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

static inline uint32_t cg_read_u32(uint32_t off) {
	uint32_t v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

static inline uint64_t cg_read_u64(uint32_t off) {
	uint64_t v;
	memcpy(&v, box3d_wasm_scratch_raw() + off, sizeof(v));
	return v;
}

static inline void cg_write_f32(uint32_t off, float v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline void cg_write_i32(uint32_t off, int32_t v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static inline void cg_write_u64(uint32_t off, uint64_t v) {
	memcpy(box3d_wasm_scratch_raw() + off, &v, sizeof(v));
}

static box3d_shape_def cg_read_shape_def(void) {
	// Mirrors box3d_read_shape_def in wasm_abi.c. Zeroed first so a field added to
	// box3d_shape_def can never be read uninitialized here.
	const uint8_t* sc = box3d_wasm_scratch_raw();
	box3d_shape_def d;
	memset(&d, 0, sizeof(d));
	d.friction = cg_read_f32(0);
	d.restitution = cg_read_f32(4);
	d.rollingResistance = cg_read_f32(8);
	d.tangentVelX = cg_read_f32(12);
	d.tangentVelY = cg_read_f32(16);
	d.tangentVelZ = cg_read_f32(20);
	d.density = cg_read_f32(24);
	d.groupIndex = cg_read_i32(28);
	d.userMaterialId = cg_read_u64(32);
	d.categoryBits = cg_read_u64(40);
	d.maskBits = cg_read_u64(48);
	d.isSensor = sc[56] != 0;
	d.enableSensorEvents = sc[57] != 0;
	d.enableContactEvents = sc[58] != 0;
	d.enableHitEvents = sc[59] != 0;
	d.invokeContactCreation = sc[60] != 0;
	d.updateBodyMass = sc[61] != 0;
	d.enableCustomFiltering = sc[62] != 0;
	d.enablePreSolveEvents = sc[63] != 0;
	d.customColor = cg_read_u32(64);
	d.explosionScale = cg_read_f32(68);
	d.enableSpeculativeContact = sc[72] != 0;
	return d;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_free_at")
void box3d_wasm_compound_free_at(int32_t slot) {
	box3d_compound_free_at(slot);
}

// Hull accessors & procedural builders

BOX3D_WASM_EXPORT("box3d_wasm_hull_get_header")
int32_t box3d_wasm_hull_get_header(int32_t slot) {
	box3d_hull_header out;
	if (!box3d_hull_get_header(slot, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_read_arrays")
int32_t box3d_wasm_hull_read_arrays(int32_t slot, box3d_vec3* pts, uint8_t* vEdges, box3d_hull_half_edge* edges, uint8_t* fEdges, box3d_plane* planes) {
	return box3d_hull_read_arrays(slot, pts, vEdges, edges, fEdges, planes) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_hull_header")
int32_t box3d_wasm_shape_get_hull_header(uint32_t hi, uint32_t lo) {
	box3d_hull_header out;
	int32_t st = box3d_shape_get_hull_header(cg_pack_u64(hi, lo), &out);
	if (st == BOX3D_STATUS_OK) {
		memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_read_hull_arrays")
int32_t box3d_wasm_shape_read_hull_arrays(uint32_t hi, uint32_t lo, box3d_vec3* pts, uint8_t* vEdges, box3d_hull_half_edge* edges, uint8_t* fEdges, box3d_plane* planes) {
	return box3d_shape_read_hull_arrays(cg_pack_u64(hi, lo), pts, vEdges, edges, fEdges, planes);
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_clone_at")
int32_t box3d_wasm_hull_clone_at(int32_t dstSlot, int32_t srcSlot) {
	return box3d_hull_clone_at(dstSlot, srcSlot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_clone_transformed_at")
int32_t box3d_wasm_hull_clone_transformed_at(int32_t dstSlot, int32_t srcSlot, float px, float py, float pz, float qx, float qy, float qz, float qw, float sx, float sy, float sz) {
	return box3d_hull_clone_transformed_at(dstSlot, srcSlot, px, py, pz, qx, qy, qz, qw, sx, sy, sz) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_make_box_at")
int32_t box3d_wasm_hull_make_box_at(int32_t slot, float hx, float hy, float hz, float px, float py, float pz, float qx, float qy, float qz, float qw) {
	return box3d_hull_make_box_at(slot, hx, hy, hz, px, py, pz, qx, qy, qz, qw) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_make_scaled_box_at")
int32_t box3d_wasm_hull_make_scaled_box_at(int32_t slot, float hx, float hy, float hz, float px, float py, float pz, float qx, float qy, float qz, float qw, float sx, float sy, float sz) {
	return box3d_hull_make_scaled_box_at(slot, hx, hy, hz, px, py, pz, qx, qy, qz, qw, sx, sy, sz) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_build_cylinder_at")
int32_t box3d_wasm_hull_build_cylinder_at(int32_t slot, float height, float radius, float yOffset, int32_t sides) {
	return box3d_hull_build_cylinder_at(slot, height, radius, yOffset, sides) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_build_cone_at")
int32_t box3d_wasm_hull_build_cone_at(int32_t slot, float height, float radius1, float radius2, int32_t slices) {
	return box3d_hull_build_cone_at(slot, height, radius1, radius2, slices) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_build_rock_at")
int32_t box3d_wasm_hull_build_rock_at(int32_t slot, float radius) {
	return box3d_hull_build_rock_at(slot, radius) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_build_complex_at")
int32_t box3d_wasm_hull_build_complex_at(int32_t slot, float radius) {
	return box3d_hull_build_complex_at(slot, radius) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_hull_source_read_edge_cosines")
int32_t box3d_wasm_hull_source_read_edge_cosines(int32_t kind, uint32_t hi, uint32_t lo, int32_t index, float* out, int32_t capacity) {
	return box3d_hull_source_read_edge_cosines(kind, cg_pack_u64(hi, lo), index, out, capacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_hull2d")
int32_t box3d_wasm_hull2d(box3d_point2d* pts, int32_t count, box3d_point2d* outHull, int32_t hullCapacity, int32_t flags) {
	return box3d_hull2d(pts, count, outHull, hullCapacity, flags);
}

BOX3D_WASM_EXPORT("box3d_wasm_simplify_hull2d")
int32_t box3d_wasm_simplify_hull2d(box3d_point2d* hull, int32_t count, int32_t target) {
	return box3d_simplify_hull2d(hull, count, target);
}

// Mesh accessors, QueryAABB, & procedural builders

BOX3D_WASM_EXPORT("box3d_wasm_mesh_source_read_adjacency")
int32_t box3d_wasm_mesh_source_read_adjacency(int32_t kind, uint32_t hi, uint32_t lo, int32_t index, int8_t* outEdgeAngles, int32_t angleCapacity, uint8_t* outVertexFlags, int32_t flagCapacity) {
	return box3d_mesh_source_read_adjacency(kind, cg_pack_u64(hi, lo), index, outEdgeAngles, angleCapacity, outVertexFlags, flagCapacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_get_header")
int32_t box3d_wasm_mesh_get_header(int32_t slot) {
	box3d_mesh_header out;
	if (!box3d_mesh_get_header(slot, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_read_arrays")
int32_t box3d_wasm_mesh_read_arrays(int32_t slot, box3d_mesh_node* nodes, box3d_vec3* verts, box3d_mesh_triangle* tris, uint8_t* mats, uint8_t* flags) {
	return box3d_mesh_read_arrays(slot, nodes, verts, tris, mats, flags) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_mesh_header")
int32_t box3d_wasm_shape_get_mesh_header(uint32_t hi, uint32_t lo) {
	box3d_mesh_header out;
	box3d_vec3 sc = { 0 };
	int32_t st = box3d_shape_get_mesh_header(cg_pack_u64(hi, lo), &out, &sc);
	if (st == BOX3D_STATUS_OK) {
		memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
		memcpy(box3d_wasm_scratch_raw() + sizeof(out), &sc, sizeof(sc));
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_read_mesh_arrays")
int32_t box3d_wasm_shape_read_mesh_arrays(uint32_t hi, uint32_t lo, box3d_mesh_node* nodes, box3d_vec3* verts, box3d_mesh_triangle* tris, uint8_t* mats, uint8_t* flags) {
	return box3d_shape_read_mesh_arrays(cg_pack_u64(hi, lo), nodes, verts, tris, mats, flags);
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_query_aabb")
int32_t box3d_wasm_mesh_query_aabb(int32_t slot, float sx, float sy, float sz, int32_t callSlot) {
	box3d_aabb b;
	memcpy(&b, box3d_wasm_scratch_raw(), sizeof(b));
	return box3d_mesh_query_aabb(slot, sx, sy, sz, &b, callSlot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_build_with_degenerates_at")
int32_t box3d_wasm_mesh_build_with_degenerates_at(
	int32_t slot,
	const box3d_vec3* vertices, int32_t vertexCount,
	const int32_t* indices, int32_t triangleCount,
	const uint8_t* materialIndices,
	float weldTolerance, int32_t flags,
	int32_t* outDegenerates, int32_t degenerateCap
) {
	int32_t degCount = 0;
	bool ok = box3d_mesh_build_with_degenerates_at(
		slot, vertices, vertexCount, indices, triangleCount, materialIndices,
		weldTolerance, (flags & 1) != 0, (flags & 2) != 0, (flags & 4) != 0, (flags & 8) != 0,
		outDegenerates, degenerateCap, &degCount
	);
	if (!ok) return -1;
	return degCount;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_build_grid_at")
int32_t box3d_wasm_mesh_build_grid_at(int32_t slot, int32_t xCount, int32_t zCount, float cellWidth, int32_t materialCount, int32_t identifyEdges) {
	return box3d_mesh_build_grid_at(slot, xCount, zCount, cellWidth, materialCount, identifyEdges != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_build_wave_at")
int32_t box3d_wasm_mesh_build_wave_at(int32_t slot, int32_t xCount, int32_t zCount, float cellWidth, float amplitude, float rowFrequency, float colFrequency) {
	return box3d_mesh_build_wave_at(slot, xCount, zCount, cellWidth, amplitude, rowFrequency, colFrequency) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_build_torus_at")
int32_t box3d_wasm_mesh_build_torus_at(int32_t slot, int32_t radialRes, int32_t tubularRes, float radius, float thickness) {
	return box3d_mesh_build_torus_at(slot, radialRes, tubularRes, radius, thickness) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_build_box_at")
int32_t box3d_wasm_mesh_build_box_at(int32_t slot, float cx, float cy, float cz, float ex, float ey, float ez, int32_t identifyEdges) {
	return box3d_mesh_build_box_at(slot, cx, cy, cz, ex, ey, ez, identifyEdges != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_build_hollow_box_at")
int32_t box3d_wasm_mesh_build_hollow_box_at(int32_t slot, float cx, float cy, float cz, float ex, float ey, float ez) {
	return box3d_mesh_build_hollow_box_at(slot, cx, cy, cz, ex, ey, ez) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_mesh_build_platform_at")
int32_t box3d_wasm_mesh_build_platform_at(int32_t slot, float cx, float cy, float cz, float height, float topWidth, float bottomWidth) {
	return box3d_mesh_build_platform_at(slot, cx, cy, cz, height, topWidth, bottomWidth) ? 1 : 0;
}

// HeightField accessors, QueryAABB, & procedural builders

BOX3D_WASM_EXPORT("box3d_wasm_height_field_get_header")
int32_t box3d_wasm_height_field_get_header(int32_t slot) {
	box3d_hf_header out;
	if (!box3d_height_field_get_header(slot, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_height_field_read_arrays")
int32_t box3d_wasm_height_field_read_arrays(int32_t slot, uint16_t* heights, uint8_t* mats, uint8_t* flags) {
	return box3d_height_field_read_arrays(slot, heights, mats, flags) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_get_hf_header")
int32_t box3d_wasm_shape_get_hf_header(uint32_t hi, uint32_t lo) {
	box3d_hf_header out;
	int32_t st = box3d_shape_get_hf_header(cg_pack_u64(hi, lo), &out);
	if (st == BOX3D_STATUS_OK) {
		memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_read_hf_arrays")
int32_t box3d_wasm_shape_read_hf_arrays(uint32_t hi, uint32_t lo, uint16_t* heights, uint8_t* mats, uint8_t* flags) {
	return box3d_shape_read_hf_arrays(cg_pack_u64(hi, lo), heights, mats, flags);
}

BOX3D_WASM_EXPORT("box3d_wasm_height_field_query_aabb")
int32_t box3d_wasm_height_field_query_aabb(int32_t slot, int32_t callSlot) {
	box3d_aabb b;
	memcpy(&b, box3d_wasm_scratch_raw(), sizeof(b));
	return box3d_height_field_query_aabb(slot, &b, callSlot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_height_field_build_grid_at")
int32_t box3d_wasm_height_field_build_grid_at(int32_t slot, int32_t rowCount, int32_t colCount, float sx, float sy, float sz, int32_t makeHoles) {
	return box3d_height_field_build_grid_at(slot, rowCount, colCount, sx, sy, sz, makeHoles != 0) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_height_field_build_wave_at")
int32_t box3d_wasm_height_field_build_wave_at(int32_t slot, int32_t rowCount, int32_t colCount, float sx, float sy, float sz, float rowFreq, float colFreq, int32_t makeHoles) {
	return box3d_height_field_build_wave_at(slot, rowCount, colCount, sx, sy, sz, rowFreq, colFreq, makeHoles != 0) ? 1 : 0;
}

// Compound exports

BOX3D_WASM_EXPORT("box3d_wasm_compound_build_at")
int32_t box3d_wasm_compound_build_at(
	int32_t slot,
	const box3d_compound_capsule_def* caps, int32_t capCount,
	const box3d_compound_hull_def* hulls, int32_t hullCount,
	const box3d_compound_mesh_def* meshes, int32_t meshCount,
	const box3d_surface_material* meshMaterials, int32_t meshMaterialCount,
	const box3d_compound_sphere_def* spheres, int32_t sphereCount
) {
	return box3d_compound_build_at(slot, caps, capCount, hulls, hullCount, meshes, meshCount, meshMaterials, meshMaterialCount, spheres, sphereCount);
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_get_stats")
int32_t box3d_wasm_compound_get_stats(int32_t slot) {
	box3d_compound_stats out;
	if (!box3d_compound_get_stats(slot, &out)) return 0;
	memcpy(box3d_wasm_scratch_raw(), &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_get_bounds")
int32_t box3d_wasm_compound_get_bounds(int32_t slot) {
	box3d_aabb bounds;
	int32_t treeHeight = 0;
	if (!box3d_compound_get_bounds(slot, &bounds, &treeHeight)) return 0;
	// Scratch layout: bounds [0,24), tree height [24,28).
	memcpy(box3d_wasm_scratch_raw(), &bounds, sizeof(bounds));
	cg_write_i32(24, treeHeight);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_read_bytes")
int32_t box3d_wasm_compound_read_bytes(int32_t slot, uint8_t* outBytes, int32_t capacity) {
	return box3d_compound_read_bytes(slot, outBytes, capacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_load_bytes_at")
int32_t box3d_wasm_compound_load_bytes_at(int32_t slot, const uint8_t* bytes, int32_t byteCount) {
	return box3d_compound_load_bytes_at(slot, bytes, byteCount) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_read_materials")
int32_t box3d_wasm_compound_read_materials(int32_t slot, box3d_surface_material* outMats, int32_t capacity) {
	return box3d_compound_read_materials(slot, outMats, capacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_get_capsule")
int32_t box3d_wasm_compound_get_capsule(int32_t slot, int32_t index) {
	float c1x = 0, c1y = 0, c1z = 0, c2x = 0, c2y = 0, c2z = 0, r = 0;
	int32_t mi = 0;
	if (!box3d_compound_get_capsule(slot, index, &c1x, &c1y, &c1z, &c2x, &c2y, &c2z, &r, &mi)) return 0;
	cg_write_f32(0, c1x);
	cg_write_f32(4, c1y);
	cg_write_f32(8, c1z);
	cg_write_f32(12, c2x);
	cg_write_f32(16, c2y);
	cg_write_f32(20, c2z);
	cg_write_f32(24, r);
	cg_write_i32(28, mi);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_get_sphere")
int32_t box3d_wasm_compound_get_sphere(int32_t slot, int32_t index) {
	float cx = 0, cy = 0, cz = 0, r = 0;
	int32_t mi = 0;
	if (!box3d_compound_get_sphere(slot, index, &cx, &cy, &cz, &r, &mi)) return 0;
	cg_write_f32(0, cx);
	cg_write_f32(4, cy);
	cg_write_f32(8, cz);
	cg_write_f32(12, r);
	cg_write_i32(16, mi);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_get_hull_info")
int32_t box3d_wasm_compound_get_hull_info(int32_t slot, int32_t index) {
	box3d_local_transform xf;
	int32_t mi = 0;
	box3d_hull_header hdr;
	if (!box3d_compound_get_hull_info(slot, index, &xf, &mi, &hdr)) return 0;
	uint8_t* sc = box3d_wasm_scratch_raw();
	memcpy(sc + 0, &xf, 28);
	cg_write_i32(28, mi);
	memcpy(sc + 32, &hdr, 96);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_read_hull_arrays")
int32_t box3d_wasm_compound_read_hull_arrays(int32_t slot, int32_t index, box3d_vec3* pts, uint8_t* vEdges, box3d_hull_half_edge* edges, uint8_t* fEdges, box3d_plane* planes) {
	return box3d_compound_read_hull_arrays(slot, index, pts, vEdges, edges, fEdges, planes) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_get_mesh_info")
int32_t box3d_wasm_compound_get_mesh_info(int32_t slot, int32_t index) {
	box3d_local_transform xf;
	box3d_vec3 scale;
	int32_t materialCount = 0;
	box3d_mesh_header hdr;
	if (!box3d_compound_get_mesh_info(slot, index, &xf, &scale, &materialCount, &hdr)) return 0;
	// Scratch layout: transform [0,28), scale [28,40), materialCount [40,44), mesh header [44,96).
	uint8_t* sc = box3d_wasm_scratch_raw();
	memcpy(sc + 0, &xf, 28);
	memcpy(sc + 28, &scale, 12);
	cg_write_i32(40, materialCount);
	memcpy(sc + 44, &hdr, 52);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_read_mesh_material_indices")
int32_t box3d_wasm_compound_read_mesh_material_indices(int32_t slot, int32_t index, int32_t* out, int32_t capacity) {
	return box3d_compound_read_mesh_material_indices(slot, index, out, capacity);
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_read_mesh_arrays")
int32_t box3d_wasm_compound_read_mesh_arrays(int32_t slot, int32_t index, box3d_mesh_node* nodes, box3d_vec3* verts, box3d_mesh_triangle* tris, uint8_t* mats, uint8_t* flags) {
	return box3d_compound_read_mesh_arrays(slot, index, nodes, verts, tris, mats, flags) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_compound_query_aabb")
int32_t box3d_wasm_compound_query_aabb(int32_t slot, int32_t callSlot) {
	box3d_aabb b;
	memcpy(&b, box3d_wasm_scratch_raw(), sizeof(b));
	return box3d_compound_query_aabb(slot, &b, callSlot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_create_compound_shape")
int32_t box3d_wasm_create_compound_shape(uint32_t hi, uint32_t lo, int32_t compoundSlot) {
	box3d_shape_def def = cg_read_shape_def();
	uint64_t out = 0;
	int32_t st = box3d_create_compound_shape(cg_pack_u64(hi, lo), &def, NULL, 0, compoundSlot, &out);
	if (st == BOX3D_STATUS_OK) {
		cg_write_u64(0, out);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_shape_check_compound_slot")
int32_t box3d_wasm_shape_check_compound_slot(uint32_t hi, uint32_t lo, int32_t compoundSlot) {
	return box3d_shape_check_compound_slot(cg_pack_u64(hi, lo), compoundSlot);
}

#endif

// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

#include "bridge.h"

#include "core.h"

#include "box3d/base.h"
#include "box3d/collision.h"
#include "box3d/constants.h"

#include <float.h>
#include <math.h>
#include <stdlib.h>
#include <string.h>

// Growable slot table for reusable Compound assets (serialized by Go's assetMu).
static b3CompoundData** g_compound_slots = NULL;
static int32_t g_compound_cap = 0;

static bool ensure_compound_slot(int32_t slot) {
	if (slot < 0) return false;
	if (slot < g_compound_cap) return true;
	int32_t newCap = g_compound_cap > 0 ? g_compound_cap * 2 : 32;
	if (slot >= newCap) newCap = slot + 1;
	b3CompoundData** next = (b3CompoundData**)realloc(g_compound_slots, (size_t)newCap * sizeof(b3CompoundData*));
	if (next == NULL) return false;
	for (int32_t i = g_compound_cap; i < newCap; ++i) {
		next[i] = NULL;
	}
	g_compound_slots = next;
	g_compound_cap = newCap;
	return true;
}

const b3CompoundData* box3d_get_compound_slot(int32_t slot) {
	if (slot < 0 || slot >= g_compound_cap) return NULL;
	return g_compound_slots[slot];
}

bool box3d_put_compound_slot(int32_t slot, b3CompoundData* compound) {
	if (!ensure_compound_slot(slot)) return false;
	if (g_compound_slots[slot] != NULL) {
		b3DestroyCompound(g_compound_slots[slot]);
		g_compound_slots[slot] = NULL;
	}
	g_compound_slots[slot] = compound;
	return true;
}

void box3d_compound_free_at(int32_t slot) {
	if (slot >= 0 && slot < g_compound_cap && g_compound_slots[slot] != NULL) {
		b3DestroyCompound(g_compound_slots[slot]);
		g_compound_slots[slot] = NULL;
	}
}

static b3SurfaceMaterial cg_to_c_mat(const box3d_surface_material* m) {
	return (b3SurfaceMaterial){
		.friction = m->friction,
		.restitution = m->restitution,
		.rollingResistance = m->rollingResistance,
		.tangentVelocity = { m->tangentVelX, m->tangentVelY, m->tangentVelZ },
		.userMaterialId = m->userMaterialId,
		.customColor = m->customColor,
	};
}

static box3d_surface_material cg_from_c_mat(b3SurfaceMaterial m) {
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

// ---------------------------------------------------------------------------
// Raw Hull geometry helpers & procedural builders
// ---------------------------------------------------------------------------

static void fill_hull_header(const b3HullData* h, box3d_hull_header* out) {
	memcpy(&out->aabb, &h->aabb, sizeof(box3d_aabb));
	out->surfaceArea = h->surfaceArea;
	out->volume = h->volume;
	out->innerRadius = h->innerRadius;
	out->center = (box3d_vec3){ h->center.x, h->center.y, h->center.z };
	memcpy(&out->centralInertia, &h->centralInertia, sizeof(box3d_matrix3));
	out->vertexCount = (int32_t)h->vertexCount;
	out->edgeCount = (int32_t)h->edgeCount;
	out->faceCount = (int32_t)h->faceCount;
}

static void fill_hull_arrays(
	const b3HullData* h,
	box3d_vec3* outPoints,
	uint8_t* outVertexEdges,
	box3d_hull_half_edge* outEdges,
	uint8_t* outFaceEdges,
	box3d_plane* outPlanes
) {
	if (outPoints != NULL && h->vertexCount > 0) {
		const b3Vec3* pts = b3GetHullPoints(h);
		if (pts != NULL) memcpy(outPoints, pts, (size_t)h->vertexCount * sizeof(box3d_vec3));
	}
	if (outVertexEdges != NULL && h->vertexCount > 0) {
		const b3HullVertex* verts = b3GetHullVertices(h);
		if (verts != NULL) {
			for (int i = 0; i < h->vertexCount; ++i) outVertexEdges[i] = verts[i].edge;
		}
	}
	if (outEdges != NULL && h->edgeCount > 0) {
		const b3HullHalfEdge* edges = b3GetHullEdges(h);
		if (edges != NULL) memcpy(outEdges, edges, (size_t)h->edgeCount * sizeof(box3d_hull_half_edge));
	}
	if (outFaceEdges != NULL && h->faceCount > 0) {
		const b3HullFace* faces = b3GetHullFaces(h);
		if (faces != NULL) {
			for (int i = 0; i < h->faceCount; ++i) outFaceEdges[i] = faces[i].edge;
		}
	}
	if (outPlanes != NULL && h->faceCount > 0) {
		const b3Plane* planes = b3GetHullPlanes(h);
		if (planes != NULL) memcpy(outPlanes, planes, (size_t)h->faceCount * sizeof(box3d_plane));
	}
}

bool box3d_hull_get_header(int32_t slot, box3d_hull_header* out) {
	const b3HullData* h = box3d_get_hull_slot(slot);
	if (h == NULL || out == NULL) return false;
	fill_hull_header(h, out);
	return true;
}

bool box3d_hull_read_arrays(
	int32_t slot,
	box3d_vec3* outPoints,
	uint8_t* outVertexEdges,
	box3d_hull_half_edge* outEdges,
	uint8_t* outFaceEdges,
	box3d_plane* outPlanes
) {
	const b3HullData* h = box3d_get_hull_slot(slot);
	if (h == NULL) return false;
	fill_hull_arrays(h, outPoints, outVertexEdges, outEdges, outFaceEdges, outPlanes);
	return true;
}

int32_t box3d_shape_get_hull_header(uint64_t packedShapeId, box3d_hull_header* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_hullShape) return BOX3D_STATUS_TYPE_MISMATCH;
	const b3HullData* h = b3Shape_GetHull(sid);
	if (h == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
	fill_hull_header(h, out);
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_read_hull_arrays(
	uint64_t packedShapeId,
	box3d_vec3* outPoints,
	uint8_t* outVertexEdges,
	box3d_hull_half_edge* outEdges,
	uint8_t* outFaceEdges,
	box3d_plane* outPlanes
) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_hullShape) return BOX3D_STATUS_TYPE_MISMATCH;
	const b3HullData* h = b3Shape_GetHull(sid);
	if (h == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
	fill_hull_arrays(h, outPoints, outVertexEdges, outEdges, outFaceEdges, outPlanes);
	return BOX3D_STATUS_OK;
}

bool box3d_hull_clone_at(int32_t dstSlot, int32_t srcSlot) {
	const b3HullData* src = box3d_get_hull_slot(srcSlot);
	if (src == NULL) return false;
	b3HullData* clone = b3CloneHull(src);
	if (clone == NULL) return false;
	if (!box3d_put_hull_slot(dstSlot, clone)) {
		b3DestroyHull(clone);
		return false;
	}
	return true;
}

bool box3d_hull_clone_transformed_at(
	int32_t dstSlot, int32_t srcSlot,
	float px, float py, float pz,
	float qx, float qy, float qz, float qw,
	float sx, float sy, float sz
) {
	const b3HullData* src = box3d_get_hull_slot(srcSlot);
	if (src == NULL) return false;
	b3Transform xf = { .p = { px, py, pz }, .q = { { qx, qy, qz }, qw } };
	b3HullData* clone = b3CloneAndTransformHull(src, xf, (b3Vec3){ sx, sy, sz });
	if (clone == NULL || !box3d_validate_built_hull_data(clone)) {
		if (clone != NULL) b3DestroyHull(clone);
		return false;
	}
	if (!box3d_put_hull_slot(dstSlot, clone)) {
		b3DestroyHull(clone);
		return false;
	}
	return true;
}

bool box3d_hull_make_box_at(
	int32_t slot,
	float hx, float hy, float hz,
	float px, float py, float pz,
	float qx, float qy, float qz, float qw
) {
	b3Transform xf = { .p = { px, py, pz }, .q = { { qx, qy, qz }, qw } };
	b3BoxHull bh = b3MakeTransformedBoxHull(hx, hy, hz, xf);
	b3HullData* clone = b3CloneHull(&bh.base);
	if (clone == NULL || !box3d_validate_built_hull_data(clone)) {
		if (clone != NULL) b3DestroyHull(clone);
		return false;
	}
	if (!box3d_put_hull_slot(slot, clone)) {
		b3DestroyHull(clone);
		return false;
	}
	return true;
}

bool box3d_hull_make_scaled_box_at(
	int32_t slot,
	float hx, float hy, float hz,
	float px, float py, float pz,
	float qx, float qy, float qz, float qw,
	float sx, float sy, float sz
) {
	b3Transform xf = { .p = { px, py, pz }, .q = { { qx, qy, qz }, qw } };
	b3BoxHull bh = b3MakeScaledBoxHull((b3Vec3){ hx, hy, hz }, xf, (b3Vec3){ sx, sy, sz });
	b3HullData* clone = b3CloneHull(&bh.base);
	if (clone == NULL || !box3d_validate_built_hull_data(clone)) {
		if (clone != NULL) b3DestroyHull(clone);
		return false;
	}
	if (!box3d_put_hull_slot(slot, clone)) {
		b3DestroyHull(clone);
		return false;
	}
	return true;
}

bool box3d_hull_build_cylinder_at(int32_t slot, float height, float radius, float yOffset, int32_t sides) {
	if (sides < 3 || sides > 32 || !(height > 0.0f) || !(radius > 0.0f)) {
		return false;
	}
	int pointCount = 2 * (int)sides;
	b3Vec3 points[64];
	float alpha = 0.0f;
	float deltaAlpha = 2.0f * B3_PI / (float)sides;
	for (int i = 0; i < (int)sides; ++i) {
		b3CosSin cs = b3ComputeCosSin(alpha);
		points[2 * i + 0] = (b3Vec3){ radius * cs.cosine, yOffset, radius * cs.sine };
		points[2 * i + 1] = (b3Vec3){ radius * cs.cosine, yOffset + height, radius * cs.sine };
		alpha += deltaAlpha;
	}
	b3HullData* hull = b3CreateHull(points, pointCount, pointCount);
	if (hull == NULL || hull->vertexCount != pointCount || !box3d_validate_built_hull_data(hull)) {
		if (hull != NULL) b3DestroyHull(hull);
		return false;
	}
	if (!box3d_put_hull_slot(slot, hull)) {
		b3DestroyHull(hull);
		return false;
	}
	return true;
}

bool box3d_hull_build_cone_at(int32_t slot, float height, float radius1, float radius2, int32_t slices) {
	if (slices < 4 || slices > 32 || !(height > 0.0f) || !(radius1 > 0.0f) || !(radius2 > 0.0f)) {
		return false;
	}
	int pointCount = 2 * (int)slices;
	b3Vec3 points[64];
	float alpha = 0.0f;
	float deltaAlpha = 2.0f * B3_PI / (float)slices;
	for (int i = 0; i < (int)slices; ++i) {
		b3CosSin cs = b3ComputeCosSin(alpha);
		points[2 * i + 0] = (b3Vec3){ radius1 * cs.cosine, 0.0f, radius1 * cs.sine };
		points[2 * i + 1] = (b3Vec3){ radius2 * cs.cosine, height, radius2 * cs.sine };
		alpha += deltaAlpha;
	}
	b3HullData* hull = b3CreateHull(points, pointCount, pointCount);
	if (hull == NULL || hull->vertexCount != pointCount || !box3d_validate_built_hull_data(hull)) {
		if (hull != NULL) b3DestroyHull(hull);
		return false;
	}
	if (!box3d_put_hull_slot(slot, hull)) {
		b3DestroyHull(hull);
		return false;
	}
	return true;
}

bool box3d_hull_build_rock_at(int32_t slot, float radius) {
	if (!(radius > 0.0f)) return false;
	b3HullData* hull = b3CreateRock(radius);
	if (hull == NULL || !box3d_validate_built_hull_data(hull)) {
		if (hull != NULL) b3DestroyHull(hull);
		return false;
	}
	if (!box3d_put_hull_slot(slot, hull)) {
		b3DestroyHull(hull);
		return false;
	}
	return true;
}

bool box3d_hull_build_complex_at(int32_t slot, float radius) {
	if (!(radius > 0.0f)) return false;
	b3HullData* hull = b3CreateComplexHull(radius);
	if (hull == NULL || !box3d_validate_built_hull_data(hull)) {
		if (hull != NULL) b3DestroyHull(hull);
		return false;
	}
	if (!box3d_put_hull_slot(slot, hull)) {
		b3DestroyHull(hull);
		return false;
	}
	return true;
}

// Resolves a hull blob from an asset slot, a live hull shape, or a compound hull child.
static const b3HullData* cg_hull_source(int32_t kind, uint64_t id, int32_t index, int32_t* outStatus) {
	*outStatus = BOX3D_STATUS_INVALID_ID;
	switch (kind) {
		case BOX3D_GEOM_SOURCE_ASSET: {
			if (id > (uint64_t)INT32_MAX) return NULL;
			return box3d_get_hull_slot((int32_t)id);
		}
		case BOX3D_GEOM_SOURCE_SHAPE: {
			b3ShapeId sid = b3LoadShapeId(id);
			if (!b3Shape_IsValid(sid)) return NULL;
			if (b3Shape_GetType(sid) != b3_hullShape) {
				*outStatus = BOX3D_STATUS_TYPE_MISMATCH;
				return NULL;
			}
			const b3HullData* h = b3Shape_GetHull(sid);
			if (h == NULL) *outStatus = BOX3D_STATUS_INVALID_GEOMETRY;
			return h;
		}
		case BOX3D_GEOM_SOURCE_COMPOUND: {
			if (id > (uint64_t)INT32_MAX) return NULL;
			const b3CompoundData* c = box3d_get_compound_slot((int32_t)id);
			if (c == NULL) return NULL;
			if (index < 0 || index >= c->hullCount) {
				*outStatus = BOX3D_STATUS_INVALID_CONFIG;
				return NULL;
			}
			b3CompoundHull ch = b3GetCompoundHull(c, (int)index);
			if (ch.hull == NULL) *outStatus = BOX3D_STATUS_INVALID_GEOMETRY;
			return ch.hull;
		}
		default:
			*outStatus = BOX3D_STATUS_INVALID_CONFIG;
			return NULL;
	}
}

int32_t box3d_hull_source_read_edge_cosines(int32_t kind, uint64_t id, int32_t index, float* out, int32_t capacity) {
	int32_t st = BOX3D_STATUS_OK;
	const b3HullData* h = cg_hull_source(kind, id, index, &st);
	if (h == NULL) return -st;
	int32_t count = (int32_t)(h->edgeCount / 2);
	const float* cosines = b3GetHullEdgeCosines(h);
	// A compound loaded from bytes embeds hull blobs whose offsets are not validated by Box3D,
	// so keep the read inside the blob.
	if (cosines == NULL || count <= 0 || h->edgeCosineOffset < (int32_t)sizeof(b3HullData) ||
	    (int64_t)h->edgeCosineOffset + (int64_t)count * (int64_t)sizeof(float) > (int64_t)h->byteCount) {
		return 0;
	}
	if (out != NULL && capacity >= count) {
		memcpy(out, cosines, (size_t)count * sizeof(float));
	}
	return count;
}

int32_t box3d_hull2d(box3d_point2d* pts, int32_t count, box3d_point2d* outHull, int32_t hullCapacity, int32_t flags) {
	_Static_assert(sizeof(b3Point2D) == sizeof(box3d_point2d), "b3Point2D size mismatch");
	_Static_assert(offsetof(b3Point2D, separation) == offsetof(box3d_point2d, separation), "b3Point2D.separation offset");
	_Static_assert(offsetof(b3Point2D, originalIndex) == offsetof(box3d_point2d, originalIndex), "b3Point2D.originalIndex offset");
	// b3Hull2D's monotone chain needs room for 2 * count points in the output.
	if (pts == NULL || outHull == NULL || count <= 0 || count > (1 << 24) || hullCapacity < 2 * count) {
		return -1;
	}
	int known = b3_hull2DKeepCollinear | b3_hull2DExactMerge | b3_hull2DIndexOrder;
	if ((flags & ~known) != 0) return -1;
	return (int32_t)b3Hull2D((b3Point2D*)pts, (int)count, (b3Point2D*)outHull, (int)flags);
}

int32_t box3d_simplify_hull2d(box3d_point2d* hull, int32_t count, int32_t target) {
	// b3SimplifyHull2D asserts target >= 3.
	if (hull == NULL || count <= 0 || target < 3) return -1;
	return (int32_t)b3SimplifyHull2D((b3Point2D*)hull, (int)count, (int)target);
}

// ---------------------------------------------------------------------------
// Raw Mesh geometry helpers, QueryAABB, & procedural builders
// ---------------------------------------------------------------------------

static void fill_mesh_header(const b3MeshData* m, box3d_mesh_header* out) {
	memcpy(&out->bounds, &m->bounds, sizeof(box3d_aabb));
	out->surfaceArea = m->surfaceArea;
	out->treeHeight = (int32_t)m->treeHeight;
	out->degenerateCount = (int32_t)m->degenerateCount;
	out->nodeCount = (int32_t)m->nodeCount;
	out->vertexCount = (int32_t)m->vertexCount;
	out->triangleCount = (int32_t)m->triangleCount;
	out->materialCount = (int32_t)m->materialCount;
}

static void fill_mesh_arrays(
	const b3MeshData* m,
	box3d_mesh_node* outNodes,
	box3d_vec3* outVertices,
	box3d_mesh_triangle* outTriangles,
	uint8_t* outMatIndices,
	uint8_t* outFlags
) {
	_Static_assert(sizeof(b3MeshNode) == sizeof(box3d_mesh_node), "b3MeshNode size mismatch");
	_Static_assert(sizeof(b3MeshTriangle) == sizeof(box3d_mesh_triangle), "b3MeshTriangle size mismatch");
	if (outNodes != NULL && m->nodeCount > 0) {
		const b3MeshNode* nodes = b3GetMeshNodes(m);
		if (nodes != NULL) memcpy(outNodes, nodes, (size_t)m->nodeCount * sizeof(box3d_mesh_node));
	}
	if (outVertices != NULL && m->vertexCount > 0) {
		const b3Vec3* verts = b3GetMeshVertices(m);
		if (verts != NULL) memcpy(outVertices, verts, (size_t)m->vertexCount * sizeof(box3d_vec3));
	}
	if (outTriangles != NULL && m->triangleCount > 0) {
		const b3MeshTriangle* tris = b3GetMeshTriangles(m);
		if (tris != NULL) memcpy(outTriangles, tris, (size_t)m->triangleCount * sizeof(box3d_mesh_triangle));
	}
	if (outMatIndices != NULL && m->triangleCount > 0) {
		const uint8_t* mats = b3GetMeshMaterialIndices(m);
		if (mats != NULL) memcpy(outMatIndices, mats, (size_t)m->triangleCount);
	}
	if (outFlags != NULL && m->triangleCount > 0) {
		const uint8_t* fl = b3GetMeshFlags(m);
		if (fl != NULL) memcpy(outFlags, fl, (size_t)m->triangleCount);
	}
}

bool box3d_mesh_get_header(int32_t slot, box3d_mesh_header* out) {
	const b3MeshData* m = box3d_get_mesh_slot(slot);
	if (m == NULL || out == NULL) return false;
	fill_mesh_header(m, out);
	return true;
}

bool box3d_mesh_read_arrays(
	int32_t slot,
	box3d_mesh_node* outNodes,
	box3d_vec3* outVertices,
	box3d_mesh_triangle* outTriangles,
	uint8_t* outMatIndices,
	uint8_t* outFlags
) {
	const b3MeshData* m = box3d_get_mesh_slot(slot);
	if (m == NULL) return false;
	fill_mesh_arrays(m, outNodes, outVertices, outTriangles, outMatIndices, outFlags);
	return true;
}

int32_t box3d_shape_get_mesh_header(uint64_t packedShapeId, box3d_mesh_header* out, box3d_vec3* outScale) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_meshShape) return BOX3D_STATUS_TYPE_MISMATCH;
	b3Mesh m = b3Shape_GetMesh(sid);
	if (m.data == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
	fill_mesh_header(m.data, out);
	if (outScale != NULL) {
		*outScale = (box3d_vec3){ m.scale.x, m.scale.y, m.scale.z };
	}
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_read_mesh_arrays(
	uint64_t packedShapeId,
	box3d_mesh_node* outNodes,
	box3d_vec3* outVertices,
	box3d_mesh_triangle* outTriangles,
	uint8_t* outMatIndices,
	uint8_t* outFlags
) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_meshShape) return BOX3D_STATUS_TYPE_MISMATCH;
	b3Mesh m = b3Shape_GetMesh(sid);
	if (m.data == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
	fill_mesh_arrays(m.data, outNodes, outVertices, outTriangles, outMatIndices, outFlags);
	return BOX3D_STATUS_OK;
}

// Resolves a mesh blob from an asset slot, a live mesh shape, or a compound mesh child.
static const b3MeshData* cg_mesh_source(int32_t kind, uint64_t id, int32_t index, int32_t* outStatus) {
	*outStatus = BOX3D_STATUS_INVALID_ID;
	switch (kind) {
		case BOX3D_GEOM_SOURCE_ASSET: {
			if (id > (uint64_t)INT32_MAX) return NULL;
			return box3d_get_mesh_slot((int32_t)id);
		}
		case BOX3D_GEOM_SOURCE_SHAPE: {
			b3ShapeId sid = b3LoadShapeId(id);
			if (!b3Shape_IsValid(sid)) return NULL;
			if (b3Shape_GetType(sid) != b3_meshShape) {
				*outStatus = BOX3D_STATUS_TYPE_MISMATCH;
				return NULL;
			}
			b3Mesh m = b3Shape_GetMesh(sid);
			if (m.data == NULL) *outStatus = BOX3D_STATUS_INVALID_GEOMETRY;
			return m.data;
		}
		case BOX3D_GEOM_SOURCE_COMPOUND: {
			if (id > (uint64_t)INT32_MAX) return NULL;
			const b3CompoundData* c = box3d_get_compound_slot((int32_t)id);
			if (c == NULL) return NULL;
			if (index < 0 || index >= c->meshCount) {
				*outStatus = BOX3D_STATUS_INVALID_CONFIG;
				return NULL;
			}
			b3CompoundMesh cm = b3GetCompoundMesh(c, (int)index);
			if (cm.meshData == NULL) *outStatus = BOX3D_STATUS_INVALID_GEOMETRY;
			return cm.meshData;
		}
		default:
			*outStatus = BOX3D_STATUS_INVALID_CONFIG;
			return NULL;
	}
}

// Checks that [offset, offset + count) bytes lie inside the mesh blob after its header.
static bool cg_mesh_span_ok(const b3MeshData* m, int32_t offset, int64_t count) {
	return offset >= (int32_t)sizeof(b3MeshData) && count > 0 && (int64_t)offset + count <= (int64_t)m->byteCount;
}

int32_t box3d_mesh_source_read_adjacency(
	int32_t kind, uint64_t id, int32_t index,
	int8_t* outEdgeAngles, int32_t angleCapacity,
	uint8_t* outVertexFlags, int32_t flagCapacity
) {
	int32_t st = BOX3D_STATUS_OK;
	const b3MeshData* m = cg_mesh_source(kind, id, index, &st);
	if (m == NULL) return -st;
	int32_t mask = 0;
	int64_t angleCount = 3 * (int64_t)m->triangleCount;
	const int8_t* angles = b3GetMeshEdgeAngles(m);
	if (angles != NULL && cg_mesh_span_ok(m, m->edgeAngleOffset, angleCount)) {
		mask |= 1;
		if (outEdgeAngles != NULL && (int64_t)angleCapacity >= angleCount) {
			memcpy(outEdgeAngles, angles, (size_t)angleCount);
		}
	}
	int64_t flagCount = (int64_t)m->vertexCount;
	const uint8_t* vflags = b3GetMeshVertexFlags(m);
	if (vflags != NULL && cg_mesh_span_ok(m, m->vertexFlagOffset, flagCount)) {
		mask |= 2;
		if (outVertexFlags != NULL && (int64_t)flagCapacity >= flagCount) {
			memcpy(outVertexFlags, vflags, (size_t)flagCount);
		}
	}
	return mask;
}

static bool cg_mesh_query_cb(b3Vec3 a, b3Vec3 b, b3Vec3 c, int triangleIndex, void* context) {
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint8_t buf[40];
	memcpy(buf + 0, &a, 12);
	memcpy(buf + 12, &b, 12);
	memcpy(buf + 24, &c, 12);
	int32_t ti = (int32_t)triangleIndex;
	memcpy(buf + 36, &ti, 4);
	return box3d_invoke_host_callback(BOX3D_CB_MESH_QUERY, callSlot, buf, 40) != 0;
}

bool box3d_mesh_query_aabb(int32_t slot, float sx, float sy, float sz, const box3d_aabb* bounds, int32_t callSlot) {
	const b3MeshData* md = box3d_get_mesh_slot(slot);
	if (md == NULL || bounds == NULL) return false;
	b3Mesh mesh = { .data = md, .scale = { sx, sy, sz } };
	b3AABB cb;
	memcpy(&cb, bounds, sizeof(cb));
	b3QueryMesh(&mesh, cb, cg_mesh_query_cb, (void*)(intptr_t)callSlot);
	return true;
}

static bool cg_store_mesh(int32_t slot, b3MeshData* mesh) {
	if (mesh == NULL) return false;
	if (!box3d_put_mesh_slot(slot, mesh)) {
		b3DestroyMesh(mesh);
		return false;
	}
	return true;
}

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
	bool clockWiseWinding,
	int32_t* outDegenerates,
	int32_t degenerateCap,
	int32_t* outDegenerateCount
) {
	b3MeshDef def = { 0 };
	def.vertices = (b3Vec3*)(uintptr_t)vertices;
	def.vertexCount = (int)vertexCount;
	def.indices = (int32_t*)(uintptr_t)indices;
	def.triangleCount = (int)triangleCount;
	def.materialIndices = (uint8_t*)(uintptr_t)materialIndices;
	def.weldTolerance = weldTolerance;
	def.weldVertices = weldVertices;
	def.useMedianSplit = useMedianSplit;
	def.identifyEdges = identifyEdges;
	def.clockWiseWinding = clockWiseWinding;

	// Note: b3CreateMesh writes degenerateTriangleIndices[degenerateCount - 1] when degenerateCount < degenerateCapacity,
	// so pass degenerateCap (exact int buffer size) safely.
	_Static_assert(sizeof(int) == sizeof(int32_t), "int/int32_t size mismatch");
	b3MeshData* mesh = b3CreateMesh(&def, (int*)outDegenerates, (int)degenerateCap);
	if (mesh == NULL) return false;
	if (outDegenerateCount != NULL) {
		*outDegenerateCount = (int32_t)mesh->degenerateCount;
	}
	return cg_store_mesh(slot, mesh);
}

bool box3d_mesh_build_grid_at(int32_t slot, int32_t xCount, int32_t zCount, float cellWidth, int32_t materialCount, bool identifyEdges) {
	return cg_store_mesh(slot, b3CreateGridMesh((int)xCount, (int)zCount, cellWidth, (int)materialCount, identifyEdges));
}

bool box3d_mesh_build_wave_at(int32_t slot, int32_t xCount, int32_t zCount, float cellWidth, float amplitude, float rowFrequency, float colFrequency) {
	return cg_store_mesh(slot, b3CreateWaveMesh((int)xCount, (int)zCount, cellWidth, amplitude, rowFrequency, colFrequency));
}

bool box3d_mesh_build_torus_at(int32_t slot, int32_t radialRes, int32_t tubularRes, float radius, float thickness) {
	return cg_store_mesh(slot, b3CreateTorusMesh((int)radialRes, (int)tubularRes, radius, thickness));
}

bool box3d_mesh_build_box_at(int32_t slot, float cx, float cy, float cz, float ex, float ey, float ez, bool identifyEdges) {
	return cg_store_mesh(slot, b3CreateBoxMesh((b3Vec3){ cx, cy, cz }, (b3Vec3){ ex, ey, ez }, identifyEdges));
}

bool box3d_mesh_build_hollow_box_at(int32_t slot, float cx, float cy, float cz, float ex, float ey, float ez) {
	return cg_store_mesh(slot, b3CreateHollowBoxMesh((b3Vec3){ cx, cy, cz }, (b3Vec3){ ex, ey, ez }));
}

bool box3d_mesh_build_platform_at(int32_t slot, float cx, float cy, float cz, float height, float topWidth, float bottomWidth) {
	return cg_store_mesh(slot, b3CreatePlatformMesh((b3Vec3){ cx, cy, cz }, height, topWidth, bottomWidth));
}

// ---------------------------------------------------------------------------
// Raw HeightField geometry helpers, QueryAABB, & procedural builders
// ---------------------------------------------------------------------------

static void fill_hf_header(const b3HeightFieldData* hf, box3d_hf_header* out) {
	memcpy(&out->aabb, &hf->aabb, sizeof(box3d_aabb));
	out->minHeight = hf->minHeight;
	out->maxHeight = hf->maxHeight;
	out->heightScale = hf->heightScale;
	out->scale = (box3d_vec3){ hf->scale.x, hf->scale.y, hf->scale.z };
	out->columnCount = (int32_t)hf->columnCount;
	out->rowCount = (int32_t)hf->rowCount;
	out->clockwise = hf->clockwise ? 1 : 0;
}

static void fill_hf_arrays(
	const b3HeightFieldData* hf,
	uint16_t* outHeights,
	uint8_t* outMatIndices,
	uint8_t* outFlags
) {
	size_t ptCount = (size_t)hf->columnCount * (size_t)hf->rowCount;
	size_t cellCount = (size_t)(hf->columnCount - 1) * (size_t)(hf->rowCount - 1);
	size_t triCount = 2 * cellCount;
	if (outHeights != NULL && ptCount > 0) {
		const uint16_t* h = b3GetHeightFieldCompressedHeights(hf);
		if (h != NULL) memcpy(outHeights, h, ptCount * sizeof(uint16_t));
	}
	if (outMatIndices != NULL && cellCount > 0) {
		const uint8_t* m = b3GetHeightFieldMaterialIndices(hf);
		if (m != NULL) memcpy(outMatIndices, m, cellCount);
	}
	if (outFlags != NULL && triCount > 0) {
		const uint8_t* fl = b3GetHeightFieldFlags(hf);
		if (fl != NULL) memcpy(outFlags, fl, triCount);
	}
}

bool box3d_height_field_get_header(int32_t slot, box3d_hf_header* out) {
	const b3HeightFieldData* hf = box3d_get_hf_slot(slot);
	if (hf == NULL || out == NULL) return false;
	fill_hf_header(hf, out);
	return true;
}

bool box3d_height_field_read_arrays(int32_t slot, uint16_t* outHeights, uint8_t* outMatIndices, uint8_t* outFlags) {
	const b3HeightFieldData* hf = box3d_get_hf_slot(slot);
	if (hf == NULL) return false;
	fill_hf_arrays(hf, outHeights, outMatIndices, outFlags);
	return true;
}

int32_t box3d_shape_get_hf_header(uint64_t packedShapeId, box3d_hf_header* out) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_heightShape) return BOX3D_STATUS_TYPE_MISMATCH;
	const b3HeightFieldData* hf = b3Shape_GetHeightField(sid);
	if (hf == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
	fill_hf_header(hf, out);
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_read_hf_arrays(uint64_t packedShapeId, uint16_t* outHeights, uint8_t* outMatIndices, uint8_t* outFlags) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Shape_GetType(sid) != b3_heightShape) return BOX3D_STATUS_TYPE_MISMATCH;
	const b3HeightFieldData* hf = b3Shape_GetHeightField(sid);
	if (hf == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
	fill_hf_arrays(hf, outHeights, outMatIndices, outFlags);
	return BOX3D_STATUS_OK;
}

bool box3d_height_field_query_aabb(int32_t slot, const box3d_aabb* bounds, int32_t callSlot) {
	const b3HeightFieldData* hf = box3d_get_hf_slot(slot);
	if (hf == NULL || bounds == NULL) return false;
	b3AABB cb;
	memcpy(&cb, bounds, sizeof(cb));
	b3QueryHeightField(hf, cb, cg_mesh_query_cb, (void*)(intptr_t)callSlot);
	return true;
}

static bool cg_store_hf(int32_t slot, b3HeightFieldData* hf) {
	if (hf == NULL) return false;
	if (!box3d_put_hf_slot(slot, hf)) {
		b3DestroyHeightField(hf);
		return false;
	}
	return true;
}

bool box3d_height_field_build_grid_at(int32_t slot, int32_t rowCount, int32_t colCount, float sx, float sy, float sz, bool makeHoles) {
	return cg_store_hf(slot, b3CreateGrid((int)rowCount, (int)colCount, (b3Vec3){ sx, sy, sz }, makeHoles));
}

bool box3d_height_field_build_wave_at(int32_t slot, int32_t rowCount, int32_t colCount, float sx, float sy, float sz, float rowFreq, float colFreq, bool makeHoles) {
	return cg_store_hf(slot, b3CreateWave((int)rowCount, (int)colCount, (b3Vec3){ sx, sy, sz }, rowFreq, colFreq, makeHoles));
}

// ---------------------------------------------------------------------------
// Compound asset builders, serialization, accessors, QueryAABB, & CreateBakedCompoundShape
// ---------------------------------------------------------------------------

// A mesh stores one uint8_t material index per triangle (b3CreateMesh sets materialCount to
// the largest index + 1), so a mesh, and with it a compound mesh child, has 1..256 materials.
#define CG_MAX_MESH_MATERIALS 256

// Compound material indices are stored as uint16_t (compound.c asserts materialCount <= UINT16_MAX).
#define CG_MAX_COMPOUND_MATERIALS 65535

// Deepest embedded BVH accepted from serialized bytes. Box3D's tree traversals use a
// fixed B3_TREE_STACK_SIZE (512) entry stack; median-split rebuilds stay far below this.
#define CG_MAX_COMPOUND_TREE_DEPTH 128

// Mirror the private instance layouts in box3d_vendor/src/compound.c (b3HullInstance and
// b3MeshInstance) so serialized bytes can be bounds-checked before Box3D dereferences them.
typedef struct cg_hull_instance_layout {
	b3Transform transform;
	uint32_t hullOffset;
	uint16_t materialIndex;
	uint16_t padding;
} cg_hull_instance_layout;

typedef struct cg_mesh_instance_layout {
	b3Transform transform;
	b3Vec3 scale;
	uint32_t meshOffset;
	uint32_t materialOffset;
	uint32_t materialCount;
} cg_mesh_instance_layout;

_Static_assert(sizeof(cg_hull_instance_layout) == sizeof(b3Transform) + 8, "cg_hull_instance_layout size mismatch");
_Static_assert(sizeof(cg_mesh_instance_layout) == sizeof(b3Transform) + sizeof(b3Vec3) + 12, "cg_mesh_instance_layout size mismatch");
_Static_assert(sizeof(b3CompoundData) == sizeof(uint64_t) + sizeof(b3AABB) + 16 * sizeof(int), "b3CompoundData layout changed");
_Static_assert(sizeof(b3TreeNode) == 32, "b3TreeNode layout changed");

int32_t box3d_compound_build_at(
	int32_t slot,
	const box3d_compound_capsule_def* capsules, int32_t capsuleCount,
	const box3d_compound_hull_def* hulls, int32_t hullCount,
	const box3d_compound_mesh_def* meshes, int32_t meshCount,
	const box3d_surface_material* meshMaterials, int32_t meshMaterialCount,
	const box3d_compound_sphere_def* spheres, int32_t sphereCount
) {
	if (capsuleCount < 0 || hullCount < 0 || meshCount < 0 || sphereCount < 0 || meshMaterialCount < 0) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	if (meshMaterialCount > 0 && meshMaterials == NULL) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	int64_t total = (int64_t)capsuleCount + (int64_t)hullCount + (int64_t)meshCount + (int64_t)sphereCount;
	if (total <= 0 || total >= 65536) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	// b3CreateCompound stores material indices as uint16_t; bound the worst case (no sharing)
	// so the deduplicated material table can never overflow it.
	int64_t materialSlots = total - (int64_t)meshCount;
	int64_t meshMaterialSlots = 0;
	for (int32_t i = 0; i < meshCount; ++i) {
		int32_t n = meshes[i].materialCount;
		int32_t start = meshes[i].materialStart;
		if (n < 0 || n > CG_MAX_MESH_MATERIALS || start < 0 || (int64_t)start + (int64_t)n > (int64_t)meshMaterialCount) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
		meshMaterialSlots += (n > 1) ? (int64_t)n : 1;
	}
	materialSlots += meshMaterialSlots;
	if (materialSlots > CG_MAX_COMPOUND_MATERIALS) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}

	b3CompoundCapsuleDef* cCaps = NULL;
	b3CompoundHullDef* cHulls = NULL;
	b3CompoundMeshDef* cMeshes = NULL;
	b3SurfaceMaterial* cMeshMats = NULL;
	b3CompoundSphereDef* cSpheres = NULL;

	if (capsuleCount > 0) {
		cCaps = (b3CompoundCapsuleDef*)malloc((size_t)capsuleCount * sizeof(b3CompoundCapsuleDef));
		if (cCaps == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;
		for (int32_t i = 0; i < capsuleCount; ++i) {
			cCaps[i].capsule = (b3Capsule){
				.center1 = { capsules[i].c1x, capsules[i].c1y, capsules[i].c1z },
				.center2 = { capsules[i].c2x, capsules[i].c2y, capsules[i].c2z },
				.radius = capsules[i].radius,
			};
			cCaps[i].material = cg_to_c_mat(&capsules[i].material);
		}
	}

	if (hullCount > 0) {
		cHulls = (b3CompoundHullDef*)malloc((size_t)hullCount * sizeof(b3CompoundHullDef));
		if (cHulls == NULL) {
			free(cCaps);
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
		for (int32_t i = 0; i < hullCount; ++i) {
			const b3HullData* hd = box3d_get_hull_slot(hulls[i].hullSlot);
			if (hd == NULL) {
				free(cCaps);
				free(cHulls);
				return BOX3D_STATUS_INVALID_ID;
			}
			cHulls[i].hull = hd;
			cHulls[i].transform = (b3Transform){
				.p = { hulls[i].transform.px, hulls[i].transform.py, hulls[i].transform.pz },
				.q = { { hulls[i].transform.qx, hulls[i].transform.qy, hulls[i].transform.qz }, hulls[i].transform.qw },
			};
			cHulls[i].material = cg_to_c_mat(&hulls[i].material);
		}
	}

	if (meshCount > 0) {
		cMeshes = (b3CompoundMeshDef*)malloc((size_t)meshCount * sizeof(b3CompoundMeshDef));
		cMeshMats = (b3SurfaceMaterial*)malloc((size_t)meshMaterialSlots * sizeof(b3SurfaceMaterial));
		if (cMeshes == NULL || cMeshMats == NULL) {
			free(cCaps);
			free(cHulls);
			free(cMeshes);
			free(cMeshMats);
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
		double localLimit = 1.0e5 * (double)b3GetLengthUnitsPerMeter();
		// Each mesh child owns a contiguous run of cMeshMats starting at matCursor.
		int64_t matCursor = 0;
		for (int32_t i = 0; i < meshCount; ++i) {
			const b3MeshData* md = box3d_get_mesh_slot(meshes[i].meshSlot);
			if (md == NULL) {
				free(cCaps);
				free(cHulls);
				free(cMeshes);
				free(cMeshMats);
				return BOX3D_STATUS_INVALID_ID;
			}
			// Guard b3CreateCompound's materialCount assertions (meshDef->materialCount > 0 and
			// meshData->materialCount == meshDef->materialCount).
			int32_t reqCount = meshes[i].materialCount;
			b3SurfaceMaterial* dstMats = &cMeshMats[matCursor];
			if (md->materialCount <= 0 || md->materialCount > CG_MAX_MESH_MATERIALS) {
				free(cCaps);
				free(cHulls);
				free(cMeshes);
				free(cMeshMats);
				return BOX3D_STATUS_INVALID_CONFIG;
			}
			if (reqCount == 0 && md->materialCount == 1) {
				dstMats[0] = b3DefaultSurfaceMaterial();
				reqCount = 1;
			} else if (reqCount != md->materialCount) {
				free(cCaps);
				free(cHulls);
				free(cMeshes);
				free(cMeshMats);
				return BOX3D_STATUS_INVALID_CONFIG;
			} else {
				for (int32_t j = 0; j < reqCount; ++j) {
					dstMats[j] = cg_to_c_mat(&meshMaterials[meshes[i].materialStart + j]);
				}
			}
			matCursor += reqCount;

			b3Transform xf = {
				.p = { meshes[i].transform.px, meshes[i].transform.py, meshes[i].transform.pz },
				.q = { { meshes[i].transform.qx, meshes[i].transform.qy, meshes[i].transform.qz }, meshes[i].transform.qw },
			};
			b3Vec3 sc = { meshes[i].sx, meshes[i].sy, meshes[i].sz };
			b3AABB maabb = b3ComputeMeshAABB(md, xf, sc);
			if (!b3IsValidVec3(maabb.lowerBound) || !b3IsValidVec3(maabb.upperBound) ||
			    fabs((double)maabb.lowerBound.x) > localLimit || fabs((double)maabb.lowerBound.y) > localLimit || fabs((double)maabb.lowerBound.z) > localLimit ||
			    fabs((double)maabb.upperBound.x) > localLimit || fabs((double)maabb.upperBound.y) > localLimit || fabs((double)maabb.upperBound.z) > localLimit) {
				free(cCaps);
				free(cHulls);
				free(cMeshes);
				free(cMeshMats);
				return BOX3D_STATUS_INVALID_GEOMETRY;
			}

			cMeshes[i].meshData = md;
			cMeshes[i].transform = xf;
			cMeshes[i].scale = sc;
			cMeshes[i].materials = dstMats;
			cMeshes[i].materialCount = reqCount;
		}
	}

	if (sphereCount > 0) {
		cSpheres = (b3CompoundSphereDef*)malloc((size_t)sphereCount * sizeof(b3CompoundSphereDef));
		if (cSpheres == NULL) {
			free(cCaps);
			free(cHulls);
			free(cMeshes);
			free(cMeshMats);
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
		for (int32_t i = 0; i < sphereCount; ++i) {
			cSpheres[i].sphere = (b3Sphere){
				.center = { spheres[i].cx, spheres[i].cy, spheres[i].cz },
				.radius = spheres[i].radius,
			};
			cSpheres[i].material = cg_to_c_mat(&spheres[i].material);
		}
	}

	b3CompoundDef def = {
		.capsules = cCaps,
		.capsuleCount = (int)capsuleCount,
		.hulls = cHulls,
		.hullCount = (int)hullCount,
		.meshes = cMeshes,
		.meshCount = (int)meshCount,
		.spheres = cSpheres,
		.sphereCount = (int)sphereCount,
	};

	b3CompoundData* comp = b3CreateCompound(&def);
	free(cCaps);
	free(cHulls);
	free(cMeshes);
	free(cMeshMats);
	free(cSpheres);

	if (comp == NULL) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	if (!box3d_put_compound_slot(slot, comp)) {
		b3DestroyCompound(comp);
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	return BOX3D_STATUS_OK;
}

bool box3d_compound_get_stats(int32_t slot, box3d_compound_stats* out) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || out == NULL) return false;
	out->capsuleCount = (int32_t)c->capsuleCount;
	out->hullCount = (int32_t)c->hullCount;
	out->meshCount = (int32_t)c->meshCount;
	out->sphereCount = (int32_t)c->sphereCount;
	out->sharedHullCount = (int32_t)c->sharedHullCount;
	out->sharedMeshCount = (int32_t)c->sharedMeshCount;
	out->materialCount = (int32_t)c->materialCount;
	out->byteCount = (int32_t)c->byteCount;
	return true;
}

bool box3d_compound_get_bounds(int32_t slot, box3d_aabb* outBounds, int32_t* outTreeHeight) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || outBounds == NULL || outTreeHeight == NULL) return false;
	_Static_assert(sizeof(b3AABB) == sizeof(box3d_aabb), "b3AABB size mismatch");
	memcpy(outBounds, &c->bounds, sizeof(box3d_aabb));
	*outTreeHeight = (int32_t)c->treeHeight;
	return true;
}

int32_t box3d_compound_read_bytes(int32_t slot, uint8_t* outBytes, int32_t capacity) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || c->byteCount <= 0) return -1;
	int32_t total = (int32_t)c->byteCount;
	if (outBytes != NULL && capacity >= total) {
		// A baked compound is a single relocatable blob (offsets only, no pointers), so the
		// serialized form is a plain copy.
		memcpy(outBytes, c, (size_t)total);
	}
	return total;
}

// Checks that [offset, offset + count * elemSize) lies inside the blob after the header.
// Box3D lays out every compound section on an 8-byte boundary (b3AlignUp8).
static bool cg_check_span(int offset, int64_t count, size_t elemSize, int byteCount) {
	if (count < 0) return false;
	if (count == 0) return true;
	if (offset < (int)sizeof(b3CompoundData) || (offset & 7) != 0) return false;
	uint64_t end = (uint64_t)offset + (uint64_t)count * (uint64_t)elemSize;
	return end <= (uint64_t)byteCount;
}

#define CG_TREE_LEAF_NODE (1u << 31)
#define CG_TREE_INDEX_MASK 0x3FFFFFFFu
#define CG_TREE_EMPTY_NODE (CG_TREE_INDEX_MASK | CG_TREE_LEAF_NODE)

// Walks the embedded BVH (see box3d_vendor/src/dynamic_tree.h: the root is node 0, node 1
// is always empty, and siblings sit together at an even index) and rejects sibling pairs
// that are out of range, shared, cyclic, or too deep, and leaves whose child index is out
// of range. Every traversal in compound.c trusts these fields.
static bool cg_validate_compound_tree(const uint8_t* bytes, const b3CompoundData* hdr, int64_t totalChildren) {
	int nodeCount = hdr->nodeCount;
	if (nodeCount < 2) return false;
	const uint8_t* nodeBytes = bytes + hdr->nodeOffset;

	size_t pairCount = (size_t)nodeCount / 2 + 1;
	uint8_t* visited = (uint8_t*)calloc(pairCount, 1);
	if (visited == NULL) return false;

	int32_t pairStack[2 * (CG_MAX_COMPOUND_TREE_DEPTH + 2)];
	int32_t depthStack[2 * (CG_MAX_COMPOUND_TREE_DEPTH + 2)];
	int stackCount = 0;
	bool ok = true;
	int64_t leafCount = 0;

	b3TreeNode root;
	memcpy(&root, nodeBytes, sizeof(root));
	if (root.flagIndex == CG_TREE_EMPTY_NODE) {
		ok = false;
	} else if ((root.flagIndex & CG_TREE_LEAF_NODE) != 0) {
		// Single child: the root itself is the leaf and node 1 must be the empty node.
		b3TreeNode empty;
		memcpy(&empty, nodeBytes + sizeof(b3TreeNode), sizeof(empty));
		ok = empty.flagIndex == CG_TREE_EMPTY_NODE &&
		     root.shapeIndex >= 0 && (int64_t)root.shapeIndex < totalChildren;
		leafCount = 1;
	} else {
		pairStack[stackCount] = (int32_t)(root.flagIndex & CG_TREE_INDEX_MASK);
		depthStack[stackCount] = 1;
		stackCount += 1;
	}

	while (ok && stackCount > 0) {
		stackCount -= 1;
		int32_t pair = pairStack[stackCount];
		int32_t depth = depthStack[stackCount];
		if (pair < 2 || (pair & 1) != 0 || (int64_t)pair + 1 >= (int64_t)nodeCount || depth > CG_MAX_COMPOUND_TREE_DEPTH) {
			ok = false;
			break;
		}
		if (visited[pair / 2] != 0) {
			ok = false;
			break;
		}
		visited[pair / 2] = 1;
		for (int i = 0; i < 2 && ok; ++i) {
			b3TreeNode node;
			memcpy(&node, nodeBytes + (size_t)(pair + i) * sizeof(b3TreeNode), sizeof(node));
			if (node.flagIndex == CG_TREE_EMPTY_NODE) {
				continue;
			}
			if ((node.flagIndex & CG_TREE_LEAF_NODE) != 0) {
				if (node.shapeIndex < 0 || (int64_t)node.shapeIndex >= totalChildren) {
					ok = false;
				}
				leafCount += 1;
			} else {
				pairStack[stackCount] = (int32_t)(node.flagIndex & CG_TREE_INDEX_MASK);
				depthStack[stackCount] = depth + 1;
				stackCount += 1;
			}
		}
	}

	free(visited);
	return ok && leafCount == totalChildren;
}

bool box3d_compound_load_bytes_at(int32_t slot, const uint8_t* bytes, int32_t byteCount) {
	if (bytes == NULL || byteCount < (int32_t)sizeof(b3CompoundData) || byteCount > 64 * 1024 * 1024) {
		return false;
	}
	b3CompoundData hdr;
	memcpy(&hdr, bytes, sizeof(hdr));
	if (hdr.version != B3_COMPOUND_VERSION || hdr.byteCount != (int)byteCount) {
		return false;
	}
	if (hdr.capsuleCount < 0 || hdr.hullCount < 0 || hdr.meshCount < 0 || hdr.sphereCount < 0) {
		return false;
	}
	int64_t totalChildren = (int64_t)hdr.capsuleCount + (int64_t)hdr.hullCount + (int64_t)hdr.meshCount + (int64_t)hdr.sphereCount;
	if (totalChildren <= 0 || totalChildren >= 65536) {
		return false;
	}
	if (hdr.nodeCount < 2 || !cg_check_span(hdr.nodeOffset, hdr.nodeCount, sizeof(b3TreeNode), byteCount)) {
		return false;
	}
	if (hdr.materialCount <= 0 || hdr.materialCount > CG_MAX_COMPOUND_MATERIALS ||
	    !cg_check_span(hdr.materialOffset, hdr.materialCount, sizeof(b3SurfaceMaterial), byteCount)) {
		return false;
	}
	if (!cg_check_span(hdr.capsuleOffset, hdr.capsuleCount, sizeof(b3CompoundCapsule), byteCount)) return false;
	if (!cg_check_span(hdr.hullOffset, hdr.hullCount, sizeof(cg_hull_instance_layout), byteCount)) return false;
	if (!cg_check_span(hdr.meshOffset, hdr.meshCount, sizeof(cg_mesh_instance_layout), byteCount)) return false;
	if (!cg_check_span(hdr.sphereOffset, hdr.sphereCount, sizeof(b3CompoundSphere), byteCount)) return false;

	// The root bounds feed b3ComputeCompoundAABB and the world broad-phase directly.
	{
		double boundsLimit = 4.0e5 * (double)b3GetLengthUnitsPerMeter();
		const float bv[6] = {
			hdr.bounds.lowerBound.x, hdr.bounds.lowerBound.y, hdr.bounds.lowerBound.z,
			hdr.bounds.upperBound.x, hdr.bounds.upperBound.y, hdr.bounds.upperBound.z,
		};
		for (int i = 0; i < 6; ++i) {
			if (!b3IsValidFloat(bv[i]) || fabs((double)bv[i]) > boundsLimit) return false;
		}
		if (bv[0] > bv[3] || bv[1] > bv[4] || bv[2] > bv[5]) return false;
	}

	if (!cg_validate_compound_tree(bytes, &hdr, totalChildren)) {
		return false;
	}

	// Validate convex child material indices against the shared material table.
	for (int i = 0; i < hdr.capsuleCount; ++i) {
		b3CompoundCapsule cc;
		memcpy(&cc, bytes + hdr.capsuleOffset + (size_t)i * sizeof(cc), sizeof(cc));
		if ((int)cc.materialIndex >= hdr.materialCount) return false;
	}
	for (int i = 0; i < hdr.sphereCount; ++i) {
		b3CompoundSphere cs;
		memcpy(&cs, bytes + hdr.sphereOffset + (size_t)i * sizeof(cs), sizeof(cs));
		if ((int)cs.materialIndex >= hdr.materialCount) return false;
	}

	// Validate each hull & mesh instance offset inside the blob.
	uint64_t hullBlobStart = (uint64_t)hdr.hullOffset + (uint64_t)hdr.hullCount * sizeof(cg_hull_instance_layout);
	for (int i = 0; i < hdr.hullCount; ++i) {
		cg_hull_instance_layout inst;
		memcpy(&inst, bytes + hdr.hullOffset + (size_t)i * sizeof(inst), sizeof(inst));
		if ((int)inst.materialIndex >= hdr.materialCount) return false;
		if ((uint64_t)inst.hullOffset < hullBlobStart || (inst.hullOffset & 7u) != 0 ||
		    (uint64_t)inst.hullOffset + sizeof(b3HullData) > (uint64_t)byteCount) {
			return false;
		}
		b3HullData hh;
		memcpy(&hh, bytes + inst.hullOffset, sizeof(hh));
		if (hh.version != B3_HULL_VERSION || hh.byteCount < (int32_t)sizeof(b3HullData) ||
		    (uint64_t)inst.hullOffset + (uint64_t)hh.byteCount > (uint64_t)byteCount) {
			return false;
		}
	}
	uint64_t meshBlobStart = (uint64_t)hdr.meshOffset + (uint64_t)hdr.meshCount * sizeof(cg_mesh_instance_layout);
	for (int i = 0; i < hdr.meshCount; ++i) {
		cg_mesh_instance_layout inst;
		memcpy(&inst, bytes + hdr.meshOffset + (size_t)i * sizeof(inst), sizeof(inst));
		if ((uint64_t)inst.meshOffset < meshBlobStart || (inst.meshOffset & 7u) != 0 ||
		    (uint64_t)inst.meshOffset + sizeof(b3MeshData) > (uint64_t)byteCount) {
			return false;
		}
		b3MeshData mh;
		memcpy(&mh, bytes + inst.meshOffset, sizeof(mh));
		if (mh.version != B3_MESH_VERSION || mh.byteCount < (int32_t)sizeof(b3MeshData) ||
		    (uint64_t)inst.meshOffset + (uint64_t)mh.byteCount > (uint64_t)byteCount) {
			return false;
		}
		// Per-mesh material remap table (uint16_t indices into the shared material table).
		if (inst.materialCount == 0 || inst.materialCount > CG_MAX_MESH_MATERIALS ||
		    (int32_t)inst.materialCount != mh.materialCount) {
			return false;
		}
		if ((uint64_t)inst.materialOffset < meshBlobStart || (inst.materialOffset & 1u) != 0 ||
		    (uint64_t)inst.materialOffset + (uint64_t)inst.materialCount * sizeof(uint16_t) > (uint64_t)byteCount) {
			return false;
		}
		for (uint32_t j = 0; j < inst.materialCount; ++j) {
			uint16_t mi;
			memcpy(&mi, bytes + inst.materialOffset + (size_t)j * sizeof(mi), sizeof(mi));
			if ((int)mi >= hdr.materialCount) return false;
		}
	}

	// b3DestroyCompound releases the blob with b3Free(compound, compound->byteCount), so the
	// loaded copy must come from b3Alloc (which also provides Box3D's B3_ALIGNMENT).
	uint8_t* owned = (uint8_t*)b3Alloc((size_t)byteCount);
	if (owned == NULL) return false;
	memcpy(owned, bytes, (size_t)byteCount);

	if (b3ValidateCompound(owned, (int)byteCount) == NULL) {
		b3Free(owned, (size_t)byteCount);
		return false;
	}
	b3CompoundData* comp = (b3CompoundData*)owned;
	if (!box3d_put_compound_slot(slot, comp)) {
		b3DestroyCompound(comp);
		return false;
	}
	return true;
}

int32_t box3d_compound_read_materials(int32_t slot, box3d_surface_material* outMats, int32_t capacity) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL) return -1;
	int32_t total = (int32_t)c->materialCount;
	const b3SurfaceMaterial* src = b3GetCompoundMaterials(c);
	if (outMats != NULL && src != NULL) {
		int32_t n = total < capacity ? total : capacity;
		for (int32_t i = 0; i < n; ++i) {
			outMats[i] = cg_from_c_mat(src[i]);
		}
	}
	return total;
}

bool box3d_compound_get_capsule(int32_t slot, int32_t index, float* c1x, float* c1y, float* c1z, float* c2x, float* c2y, float* c2z, float* radius, int32_t* outMatIdx) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || index < 0 || index >= c->capsuleCount) return false;
	b3CompoundCapsule cc = b3GetCompoundCapsule(c, (int)index);
	*c1x = cc.capsule.center1.x;
	*c1y = cc.capsule.center1.y;
	*c1z = cc.capsule.center1.z;
	*c2x = cc.capsule.center2.x;
	*c2y = cc.capsule.center2.y;
	*c2z = cc.capsule.center2.z;
	*radius = cc.capsule.radius;
	*outMatIdx = (int32_t)cc.materialIndex;
	return true;
}

bool box3d_compound_get_sphere(int32_t slot, int32_t index, float* cx, float* cy, float* cz, float* radius, int32_t* outMatIdx) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || index < 0 || index >= c->sphereCount) return false;
	b3CompoundSphere cs = b3GetCompoundSphere(c, (int)index);
	*cx = cs.sphere.center.x;
	*cy = cs.sphere.center.y;
	*cz = cs.sphere.center.z;
	*radius = cs.sphere.radius;
	*outMatIdx = (int32_t)cs.materialIndex;
	return true;
}

bool box3d_compound_get_hull_info(int32_t slot, int32_t index, box3d_local_transform* outXf, int32_t* outMatIdx, box3d_hull_header* outHeader) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || index < 0 || index >= c->hullCount) return false;
	b3CompoundHull ch = b3GetCompoundHull(c, (int)index);
	if (ch.hull == NULL) return false;
	*outXf = (box3d_local_transform){
		.px = ch.transform.p.x, .py = ch.transform.p.y, .pz = ch.transform.p.z,
		.qx = ch.transform.q.v.x, .qy = ch.transform.q.v.y, .qz = ch.transform.q.v.z, .qw = ch.transform.q.s,
	};
	*outMatIdx = (int32_t)ch.materialIndex;
	fill_hull_header(ch.hull, outHeader);
	return true;
}

bool box3d_compound_read_hull_arrays(
	int32_t slot, int32_t index,
	box3d_vec3* outPoints,
	uint8_t* outVertexEdges,
	box3d_hull_half_edge* outEdges,
	uint8_t* outFaceEdges,
	box3d_plane* outPlanes
) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || index < 0 || index >= c->hullCount) return false;
	b3CompoundHull ch = b3GetCompoundHull(c, (int)index);
	if (ch.hull == NULL) return false;
	fill_hull_arrays(ch.hull, outPoints, outVertexEdges, outEdges, outFaceEdges, outPlanes);
	return true;
}

bool box3d_compound_get_mesh_info(int32_t slot, int32_t index, box3d_local_transform* outXf, box3d_vec3* outScale, int32_t* outMaterialCount, box3d_mesh_header* outHeader) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || index < 0 || index >= c->meshCount) return false;
	b3CompoundMesh cm = b3GetCompoundMesh(c, (int)index);
	if (cm.meshData == NULL) return false;
	*outXf = (box3d_local_transform){
		.px = cm.transform.p.x, .py = cm.transform.p.y, .pz = cm.transform.p.z,
		.qx = cm.transform.q.v.x, .qy = cm.transform.q.v.y, .qz = cm.transform.q.v.z, .qw = cm.transform.q.s,
	};
	*outScale = (box3d_vec3){ cm.scale.x, cm.scale.y, cm.scale.z };
	*outMaterialCount = (cm.materialIndices != NULL && cm.materialCount > 0) ? (int32_t)cm.materialCount : 0;
	fill_mesh_header(cm.meshData, outHeader);
	return true;
}

int32_t box3d_compound_read_mesh_material_indices(int32_t slot, int32_t index, int32_t* out, int32_t capacity) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || index < 0 || index >= c->meshCount) return -1;
	b3CompoundMesh cm = b3GetCompoundMesh(c, (int)index);
	if (cm.meshData == NULL || cm.materialIndices == NULL || cm.materialCount <= 0) return 0;
	int32_t count = (int32_t)cm.materialCount;
	if (out != NULL && capacity >= count) {
		for (int32_t i = 0; i < count; ++i) {
			out[i] = (int32_t)cm.materialIndices[i];
		}
	}
	return count;
}

bool box3d_compound_read_mesh_arrays(
	int32_t slot, int32_t index,
	box3d_mesh_node* outNodes,
	box3d_vec3* outVertices,
	box3d_mesh_triangle* outTriangles,
	uint8_t* outMatIndices,
	uint8_t* outFlags
) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || index < 0 || index >= c->meshCount) return false;
	b3CompoundMesh cm = b3GetCompoundMesh(c, (int)index);
	if (cm.meshData == NULL) return false;
	fill_mesh_arrays(cm.meshData, outNodes, outVertices, outTriangles, outMatIndices, outFlags);
	return true;
}

static bool cg_compound_query_cb(const b3CompoundData* compound, int childIndex, void* context) {
	(void)compound;
	int32_t callSlot = (int32_t)(intptr_t)context;
	uint8_t buf[4];
	int32_t ci = (int32_t)childIndex;
	memcpy(buf, &ci, 4);
	return box3d_invoke_host_callback(BOX3D_CB_COMPOUND_QUERY, callSlot, buf, 4) != 0;
}

bool box3d_compound_query_aabb(int32_t slot, const box3d_aabb* bounds, int32_t callSlot) {
	const b3CompoundData* c = box3d_get_compound_slot(slot);
	if (c == NULL || bounds == NULL) return false;
	b3AABB cb;
	memcpy(&cb, bounds, sizeof(cb));
	b3QueryCompound(c, cb, cg_compound_query_cb, (void*)(intptr_t)callSlot);
	return true;
}

int32_t box3d_create_compound_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* def,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t compoundSlot,
	uint64_t* outPackedShapeId
) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return BOX3D_STATUS_INVALID_ID;
	if (b3Body_GetType(bid) != b3_staticBody) return BOX3D_STATUS_STATIC_REQUIRED;
	if (def->isSensor) return BOX3D_STATUS_INVALID_CONFIG;
	const b3CompoundData* comp = box3d_get_compound_slot(compoundSlot);
	if (comp == NULL) return BOX3D_STATUS_INVALID_GEOMETRY;

	b3SurfaceMaterial stackMats[256];
	b3ShapeDef sdef = box3d_make_shape_def_full(def, mats, matCount, stackMats);
	b3ShapeId sid = b3CreateBakedCompoundShape(bid, &sdef, comp);
	if (sid.index1 == 0) return BOX3D_STATUS_INVALID_GEOMETRY;
	*outPackedShapeId = b3StoreShapeId(sid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_shape_check_compound_slot(uint64_t packedShapeId, int32_t compoundSlot) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) return BOX3D_STATUS_INVALID_ID;
	// b3Shape_GetCompound asserts the shape type.
	if (b3Shape_GetType(sid) != b3_compoundShape) return BOX3D_STATUS_TYPE_MISMATCH;
	const b3CompoundData* comp = b3Shape_GetCompound(sid);
	if (comp == NULL || comp != box3d_get_compound_slot(compoundSlot)) return BOX3D_STATUS_INVALID_GEOMETRY;
	return BOX3D_STATUS_OK;
}

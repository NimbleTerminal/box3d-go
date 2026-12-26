// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

#include "bridge.h"
#include "recording.h"

#include <math.h>
#include <stdlib.h>
#include <string.h>

static b3Recording* g_rec_slots[BOX3D_MAX_RECORDINGS];
static b3RecPlayer* g_player_slots[BOX3D_MAX_REC_PLAYERS];
static int32_t g_player_world0[BOX3D_MAX_REC_PLAYERS];

static inline void dr_put_u64(uint8_t* p, uint64_t v) { memcpy(p, &v, sizeof(v)); }
static inline uint64_t dr_get_u64(const uint8_t* p) { uint64_t v; memcpy(&v, p, sizeof(v)); return v; }
static inline void dr_put_u32(uint8_t* p, uint32_t v) { memcpy(p, &v, sizeof(v)); }
static inline void dr_put_i32(uint8_t* p, int32_t v) { memcpy(p, &v, sizeof(v)); }
static inline void dr_put_f32(uint8_t* p, float v) { memcpy(p, &v, sizeof(v)); }
static inline void dr_put_f64(uint8_t* p, double v) { memcpy(p, &v, sizeof(v)); }

// ---------------------------------------------------------------------------
// DebugDraw C -> Host Callbacks
// ---------------------------------------------------------------------------

static void dr_cb_draw_shape(void* userShape, b3WorldTransform xf, b3HexColor color, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[52];
	dr_put_u64(buf + 0, (uint64_t)(uintptr_t)userShape);
	dr_put_f64(buf + 8, (double)xf.p.x);
	dr_put_f64(buf + 16, (double)xf.p.y);
	dr_put_f64(buf + 24, (double)xf.p.z);
	dr_put_f32(buf + 32, xf.q.v.x);
	dr_put_f32(buf + 36, xf.q.v.y);
	dr_put_f32(buf + 40, xf.q.v.z);
	dr_put_f32(buf + 44, xf.q.s);
	dr_put_u32(buf + 48, (uint32_t)color);
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_SHAPE, slot, buf, 52);
}

static void dr_cb_draw_segment(b3Pos p1, b3Pos p2, b3HexColor color, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[52];
	dr_put_f64(buf + 0, (double)p1.x);
	dr_put_f64(buf + 8, (double)p1.y);
	dr_put_f64(buf + 16, (double)p1.z);
	dr_put_f64(buf + 24, (double)p2.x);
	dr_put_f64(buf + 32, (double)p2.y);
	dr_put_f64(buf + 40, (double)p2.z);
	dr_put_u32(buf + 48, (uint32_t)color);
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_SEGMENT, slot, buf, 52);
}

static void dr_cb_draw_transform(b3WorldTransform xf, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[40];
	dr_put_f64(buf + 0, (double)xf.p.x);
	dr_put_f64(buf + 8, (double)xf.p.y);
	dr_put_f64(buf + 16, (double)xf.p.z);
	dr_put_f32(buf + 24, xf.q.v.x);
	dr_put_f32(buf + 28, xf.q.v.y);
	dr_put_f32(buf + 32, xf.q.v.z);
	dr_put_f32(buf + 36, xf.q.s);
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_TRANSFORM, slot, buf, 40);
}

static void dr_cb_draw_point(b3Pos p, float size, b3HexColor color, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[32];
	dr_put_f64(buf + 0, (double)p.x);
	dr_put_f64(buf + 8, (double)p.y);
	dr_put_f64(buf + 16, (double)p.z);
	dr_put_f32(buf + 24, size);
	dr_put_u32(buf + 28, (uint32_t)color);
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_POINT, slot, buf, 32);
}

static void dr_cb_draw_sphere(b3Pos p, float radius, b3HexColor color, float alpha, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[36];
	dr_put_f64(buf + 0, (double)p.x);
	dr_put_f64(buf + 8, (double)p.y);
	dr_put_f64(buf + 16, (double)p.z);
	dr_put_f32(buf + 24, radius);
	dr_put_u32(buf + 28, (uint32_t)color);
	dr_put_f32(buf + 32, alpha);
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_SPHERE, slot, buf, 36);
}

static void dr_cb_draw_capsule(b3Pos p1, b3Pos p2, float radius, b3HexColor color, float alpha, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[60];
	dr_put_f64(buf + 0, (double)p1.x);
	dr_put_f64(buf + 8, (double)p1.y);
	dr_put_f64(buf + 16, (double)p1.z);
	dr_put_f64(buf + 24, (double)p2.x);
	dr_put_f64(buf + 32, (double)p2.y);
	dr_put_f64(buf + 40, (double)p2.z);
	dr_put_f32(buf + 48, radius);
	dr_put_u32(buf + 52, (uint32_t)color);
	dr_put_f32(buf + 56, alpha);
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_CAPSULE, slot, buf, 60);
}

static void dr_cb_draw_bounds(b3AABB aabb, b3HexColor color, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[28];
	dr_put_f32(buf + 0, aabb.lowerBound.x);
	dr_put_f32(buf + 4, aabb.lowerBound.y);
	dr_put_f32(buf + 8, aabb.lowerBound.z);
	dr_put_f32(buf + 12, aabb.upperBound.x);
	dr_put_f32(buf + 16, aabb.upperBound.y);
	dr_put_f32(buf + 20, aabb.upperBound.z);
	dr_put_u32(buf + 24, (uint32_t)color);
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_BOUNDS, slot, buf, 28);
}

static void dr_cb_draw_box(b3Vec3 extents, b3WorldTransform xf, b3HexColor color, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[56];
	dr_put_f32(buf + 0, extents.x);
	dr_put_f32(buf + 4, extents.y);
	dr_put_f32(buf + 8, extents.z);
	dr_put_u32(buf + 12, (uint32_t)color);
	dr_put_f64(buf + 16, (double)xf.p.x);
	dr_put_f64(buf + 24, (double)xf.p.y);
	dr_put_f64(buf + 32, (double)xf.p.z);
	dr_put_f32(buf + 40, xf.q.v.x);
	dr_put_f32(buf + 44, xf.q.v.y);
	dr_put_f32(buf + 48, xf.q.v.z);
	dr_put_f32(buf + 52, xf.q.s);
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_BOX, slot, buf, 56);
}

static void dr_cb_draw_string(b3Pos p, const char* s, b3HexColor color, void* context) {
	int32_t slot = (int32_t)(intptr_t)context;
	uint8_t buf[156];
	memset(buf + 28, 0, 128);
	dr_put_f64(buf + 0, (double)p.x);
	dr_put_f64(buf + 8, (double)p.y);
	dr_put_f64(buf + 16, (double)p.z);
	dr_put_u32(buf + 24, (uint32_t)color);
	if (s != NULL) {
		strncpy((char*)(buf + 28), s, 127);
	}
	(void)box3d_invoke_host_callback(BOX3D_CB_DRAW_STRING, slot, buf, 156);
}

static void dr_build_debug_draw(b3DebugDraw* d, int32_t callSlot, const box3d_debug_draw_opts* opts) {
	*d = b3DefaultDebugDraw();
	if (opts->cbMask & BOX3D_DRAW_CB_SHAPE)     d->DrawShapeFcn = dr_cb_draw_shape;
	if (opts->cbMask & BOX3D_DRAW_CB_SEGMENT)   d->DrawSegmentFcn = dr_cb_draw_segment;
	if (opts->cbMask & BOX3D_DRAW_CB_TRANSFORM) d->DrawTransformFcn = dr_cb_draw_transform;
	if (opts->cbMask & BOX3D_DRAW_CB_POINT)     d->DrawPointFcn = dr_cb_draw_point;
	if (opts->cbMask & BOX3D_DRAW_CB_SPHERE)    d->DrawSphereFcn = dr_cb_draw_sphere;
	if (opts->cbMask & BOX3D_DRAW_CB_CAPSULE)   d->DrawCapsuleFcn = dr_cb_draw_capsule;
	if (opts->cbMask & BOX3D_DRAW_CB_BOUNDS)    d->DrawBoundsFcn = dr_cb_draw_bounds;
	if (opts->cbMask & BOX3D_DRAW_CB_BOX)       d->DrawBoxFcn = dr_cb_draw_box;
	if (opts->cbMask & BOX3D_DRAW_CB_STRING)    d->DrawStringFcn = dr_cb_draw_string;

	d->drawingBounds.lowerBound = (b3Vec3){ opts->drawingBounds.lowerBound.x, opts->drawingBounds.lowerBound.y, opts->drawingBounds.lowerBound.z };
	d->drawingBounds.upperBound = (b3Vec3){ opts->drawingBounds.upperBound.x, opts->drawingBounds.upperBound.y, opts->drawingBounds.upperBound.z };
	d->forceScale = opts->forceScale;
	d->jointScale = opts->jointScale;
	d->drawShapes          = (opts->optionBits & BOX3D_DRAW_OPT_SHAPES) != 0;
	d->drawJoints          = (opts->optionBits & BOX3D_DRAW_OPT_JOINTS) != 0;
	d->drawJointExtras     = (opts->optionBits & BOX3D_DRAW_OPT_JOINT_EXTRAS) != 0;
	d->drawBounds          = (opts->optionBits & BOX3D_DRAW_OPT_BOUNDS) != 0;
	d->drawMass            = (opts->optionBits & BOX3D_DRAW_OPT_MASS) != 0;
	d->drawSleep           = (opts->optionBits & BOX3D_DRAW_OPT_SLEEP) != 0;
	d->drawBodyNames       = (opts->optionBits & BOX3D_DRAW_OPT_BODY_NAMES) != 0;
	d->drawContacts        = (opts->optionBits & BOX3D_DRAW_OPT_CONTACTS) != 0;
	d->drawAnchorA         = opts->drawAnchorA != 0;
	d->drawGraphColors     = (opts->optionBits & BOX3D_DRAW_OPT_GRAPH_COLORS) != 0;
	d->drawContactFeatures = (opts->optionBits & BOX3D_DRAW_OPT_CONTACT_FEATURES) != 0;
	d->drawContactNormals  = (opts->optionBits & BOX3D_DRAW_OPT_CONTACT_NORMALS) != 0;
	d->drawContactForces   = (opts->optionBits & BOX3D_DRAW_OPT_CONTACT_FORCES) != 0;
	d->drawIslands         = (opts->optionBits & BOX3D_DRAW_OPT_ISLANDS) != 0;
	d->context = (void*)(intptr_t)callSlot;
}

uint32_t box3d_get_graph_color(int32_t index) {
	if (index < 0 || index >= B3_GRAPH_COLOR_COUNT) {
		return 0;
	}
	return (uint32_t)b3GetGraphColor((int)index);
}

bool box3d_world_draw(uint32_t packedWorldId, int32_t callSlot, const box3d_debug_draw_opts* opts, uint64_t maskBits) {
	if (opts == NULL) return false;
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3DebugDraw draw;
	dr_build_debug_draw(&draw, callSlot, opts);
	b3World_Draw(wid, &draw, maskBits);
	return true;
}

// ---------------------------------------------------------------------------
// Recording & RecPlayer
// ---------------------------------------------------------------------------

int32_t box3d_validate_rec_header_bytes(const uint8_t* data, int32_t size) {
	if (data == NULL || size < (int32_t)sizeof(b3RecHeader)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3RecHeader hdr;
	memcpy(&hdr, data, sizeof(hdr));
	if (hdr.magic != B3_REC_MAGIC ||
		hdr.versionMajor != B3_REC_VERSION_MAJOR ||
		hdr.pointerWidth != (uint8_t)sizeof(void*) ||
		hdr.bigEndian != 0 ||
		hdr.snapshotSize == 0) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	if (isnan(hdr.lengthScale) || isinf(hdr.lengthScale) || hdr.lengthScale < 0.0f || hdr.lengthScale > 1.0e6f) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	uint64_t headerEnd64 = (uint64_t)sizeof(b3RecHeader) + hdr.snapshotSize;
	uint64_t registryEnd64 = (hdr.registryOffset != 0) ? hdr.registryOffset : (uint64_t)size;
	if (headerEnd64 < sizeof(b3RecHeader) || headerEnd64 > registryEnd64 || registryEnd64 > (uint64_t)size) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	if (hdr.registryOffset != 0) {
		uint64_t tailEnd = hdr.registryOffset + hdr.registryByteCount;
		if (tailEnd < hdr.registryOffset || tailEnd > (uint64_t)size) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}
	return BOX3D_STATUS_OK;
}

bool box3d_recording_create_at(int32_t slot, int32_t byteCapacity) {
	if (slot < 0 || slot >= BOX3D_MAX_RECORDINGS || byteCapacity < 0) return false;
	if (g_rec_slots[slot] != NULL) {
		b3DestroyRecording(g_rec_slots[slot]);
		g_rec_slots[slot] = NULL;
	}
	b3Recording* rec = b3CreateRecording((int)byteCapacity);
	if (rec == NULL) return false;
	g_rec_slots[slot] = rec;
	return true;
}

bool box3d_recording_load_bytes_at(int32_t slot, const uint8_t* data, int32_t size) {
	if (slot < 0 || slot >= BOX3D_MAX_RECORDINGS) return false;
	if (box3d_validate_rec_header_bytes(data, size) != BOX3D_STATUS_OK) {
		return false;
	}
	if (g_rec_slots[slot] != NULL) {
		b3DestroyRecording(g_rec_slots[slot]);
		g_rec_slots[slot] = NULL;
	}
	b3Recording* rec = b3CreateRecording((int)size);
	if (rec == NULL) return false;
	b3RecBufAppend(&rec->buffer, data, (int)size);
	g_rec_slots[slot] = rec;
	return true;
}

void box3d_recording_free_at(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_RECORDINGS) return;
	if (g_rec_slots[slot] != NULL) {
		b3DestroyRecording(g_rec_slots[slot]);
		g_rec_slots[slot] = NULL;
	}
}

int32_t box3d_recording_get_size(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_RECORDINGS || g_rec_slots[slot] == NULL) return -1;
	return (int32_t)b3Recording_GetSize(g_rec_slots[slot]);
}

int32_t box3d_recording_read_bytes(int32_t slot, uint8_t* dst, int32_t maxLen) {
	if (slot < 0 || slot >= BOX3D_MAX_RECORDINGS || g_rec_slots[slot] == NULL) return -1;
	int32_t sz = (int32_t)b3Recording_GetSize(g_rec_slots[slot]);
	if (sz <= 0 || maxLen <= 0 || dst == NULL) return sz;
	const uint8_t* src = b3Recording_GetData(g_rec_slots[slot]);
	int32_t n = sz < maxLen ? sz : maxLen;
	if (src != NULL && n > 0) {
		memcpy(dst, src, (size_t)n);
	}
	return n;
}

bool box3d_world_start_recording(uint32_t packedWorldId, int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_RECORDINGS || g_rec_slots[slot] == NULL) return false;
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_StartRecording(wid, g_rec_slots[slot]);
	return true;
}

bool box3d_world_stop_recording(uint32_t packedWorldId) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3World_StopRecording(wid);
	return true;
}

int32_t box3d_validate_replay(const uint8_t* data, int32_t size, int32_t workerCount, bool* outValid) {
	if (outValid == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	*outValid = false;
	int32_t hst = box3d_validate_rec_header_bytes(data, size);
	if (hst != BOX3D_STATUS_OK) return hst;

	float prevScale = b3GetLengthUnitsPerMeter();
#if defined(__wasi__)
	workerCount = 1;
#endif
	bool ok = b3ValidateReplay(data, (int)size, (int)workerCount);
	b3SetLengthUnitsPerMeter(prevScale);
	*outValid = ok;
	return BOX3D_STATUS_OK;
}

static void* dr_rec_create_debug_shape_cb(const b3DebugShape* debugShape, void* userContext) {
	(void)userContext;
	if (debugShape == NULL) return NULL;
	int32_t world0 = (int32_t)debugShape->shapeId.world0;
	uint8_t buf[48];
	memset(buf, 0, sizeof(buf));
	dr_put_u64(buf + 0, b3StoreShapeId(debugShape->shapeId));
	dr_put_i32(buf + 16, (int32_t)debugShape->type);
	if (debugShape->type == b3_sphereShape && debugShape->sphere != NULL) {
		dr_put_f32(buf + 20, debugShape->sphere->center.x);
		dr_put_f32(buf + 24, debugShape->sphere->center.y);
		dr_put_f32(buf + 28, debugShape->sphere->center.z);
		dr_put_f32(buf + 32, debugShape->sphere->radius);
	} else if (debugShape->type == b3_capsuleShape && debugShape->capsule != NULL) {
		dr_put_f32(buf + 20, debugShape->capsule->center1.x);
		dr_put_f32(buf + 24, debugShape->capsule->center1.y);
		dr_put_f32(buf + 28, debugShape->capsule->center1.z);
		dr_put_f32(buf + 32, debugShape->capsule->center2.x);
		dr_put_f32(buf + 36, debugShape->capsule->center2.y);
		dr_put_f32(buf + 40, debugShape->capsule->center2.z);
		dr_put_f32(buf + 44, debugShape->capsule->radius);
	} else if (debugShape->type == b3_meshShape && debugShape->mesh != NULL) {
		dr_put_f32(buf + 20, debugShape->mesh->scale.x);
		dr_put_f32(buf + 24, debugShape->mesh->scale.y);
		dr_put_f32(buf + 28, debugShape->mesh->scale.z);
	}
	(void)box3d_invoke_host_callback(BOX3D_CB_CREATE_DEBUG_SHAPE, world0, buf, 48);
	uint64_t handle = dr_get_u64(buf + 8);
	return (void*)(uintptr_t)handle;
}

static void dr_rec_destroy_debug_shape_cb(void* userShape, void* userContext) {
	int32_t pSlot = (int32_t)(intptr_t)userContext - 1;
	int32_t world0 = 0;
	if (pSlot >= 0 && pSlot < BOX3D_MAX_REC_PLAYERS) {
		world0 = g_player_world0[pSlot];
	}
	uint8_t buf[8];
	dr_put_u64(buf + 0, (uint64_t)(uintptr_t)userShape);
	(void)box3d_invoke_host_callback(BOX3D_CB_DESTROY_DEBUG_SHAPE, world0, buf, 8);
}

int32_t box3d_rec_player_create_at(int32_t slot, const uint8_t* data, int32_t size, int32_t workerCount, uint32_t* outPackedWorldId) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || outPackedWorldId == NULL) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	int32_t hst = box3d_validate_rec_header_bytes(data, size);
	if (hst != BOX3D_STATUS_OK) return hst;

	if (g_player_slots[slot] != NULL) {
		b3DestroyPlayer(g_player_slots[slot]);
		g_player_slots[slot] = NULL;
	}
	float prevScale = b3GetLengthUnitsPerMeter();
#if defined(__wasi__)
	workerCount = 1;
#endif
	b3RecPlayer* p = b3CreatePlayer(data, (int)size, (int)workerCount);
	if (p == NULL) {
		b3SetLengthUnitsPerMeter(prevScale);
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3WorldId wid = b3RecPlayer_GetWorldId(p);
	g_player_slots[slot] = p;
	g_player_world0[slot] = (int32_t)wid.index1 - 1;
	*outPackedWorldId = b3StoreWorldId(wid);
	return BOX3D_STATUS_OK;
}

void box3d_rec_player_free_at(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS) return;
	if (g_player_slots[slot] != NULL) {
		b3DestroyPlayer(g_player_slots[slot]);
		g_player_slots[slot] = NULL;
		g_player_world0[slot] = 0;
	}
}

bool box3d_rec_player_step_frame(int32_t slot, bool* outStepped) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL || outStepped == NULL) return false;
	*outStepped = b3RecPlayer_StepFrame(g_player_slots[slot]);
	return true;
}

bool box3d_rec_player_sub_step_frame(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return false;
	b3RecPlayer_SubStepFrame(g_player_slots[slot]);
	return true;
}

bool box3d_rec_player_restart(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return false;
	b3RecPlayer_Restart(g_player_slots[slot]);
	return true;
}

bool box3d_rec_player_seek_frame(int32_t slot, int32_t targetFrame) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return false;
	b3RecPlayer_SeekFrame(g_player_slots[slot], (int)targetFrame);
	return true;
}

uint32_t box3d_rec_player_get_world_id(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return 0;
	return b3StoreWorldId(b3RecPlayer_GetWorldId(g_player_slots[slot]));
}

int32_t box3d_rec_player_get_frame(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return -1;
	return (int32_t)b3RecPlayer_GetFrame(g_player_slots[slot]);
}

int32_t box3d_rec_player_get_frame_count(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return -1;
	return (int32_t)b3RecPlayer_GetFrameCount(g_player_slots[slot]);
}

bool box3d_rec_player_is_at_end(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return true;
	return b3RecPlayer_IsAtEnd(g_player_slots[slot]);
}

bool box3d_rec_player_is_at_pre_step(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return false;
	return b3RecPlayer_IsAtPreStep(g_player_slots[slot]);
}

bool box3d_rec_player_has_diverged(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return false;
	return b3RecPlayer_HasDiverged(g_player_slots[slot]);
}

int32_t box3d_rec_player_get_diverge_frame(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return -1;
	return (int32_t)b3RecPlayer_GetDivergeFrame(g_player_slots[slot]);
}

bool box3d_rec_player_get_info(int32_t slot, box3d_rec_player_info* out) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL || out == NULL) return false;
	b3RecPlayerInfo inf = b3RecPlayer_GetInfo(g_player_slots[slot]);
	out->frameCount = (int32_t)inf.frameCount;
	out->workerCount = (int32_t)inf.workerCount;
	out->timeStep = inf.timeStep;
	out->subStepCount = (int32_t)inf.subStepCount;
	out->lengthScale = inf.lengthScale;
	memcpy(&out->bounds, &inf.bounds, sizeof(box3d_aabb));
	return true;
}

bool box3d_rec_player_set_worker_count(int32_t slot, int32_t count) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return false;
#if defined(__wasi__)
	count = 1;
#endif
	b3RecPlayer_SetWorkerCount(g_player_slots[slot], (int)count);
	return true;
}

bool box3d_rec_player_set_keyframe_policy(int32_t slot, uint64_t budgetBytes, int32_t minIntervalFrames) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return false;
	b3RecPlayer_SetKeyframePolicy(g_player_slots[slot], (size_t)budgetBytes, (int)minIntervalFrames);
	return true;
}

uint64_t box3d_rec_player_get_keyframe_budget(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return 0;
	return (uint64_t)b3RecPlayer_GetKeyframeBudget(g_player_slots[slot]);
}

int32_t box3d_rec_player_get_keyframe_min_interval(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return -1;
	return (int32_t)b3RecPlayer_GetKeyframeMinInterval(g_player_slots[slot]);
}

int32_t box3d_rec_player_get_keyframe_interval(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return -1;
	return (int32_t)b3RecPlayer_GetKeyframeInterval(g_player_slots[slot]);
}

uint64_t box3d_rec_player_get_keyframe_bytes(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return 0;
	return (uint64_t)b3RecPlayer_GetKeyframeBytes(g_player_slots[slot]);
}

int32_t box3d_rec_player_get_body_count(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return -1;
	return (int32_t)b3RecPlayer_GetBodyCount(g_player_slots[slot]);
}

uint64_t box3d_rec_player_get_body_id(int32_t slot, int32_t index) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return 0;
	b3BodyId bid = b3RecPlayer_GetBodyId(g_player_slots[slot], (int)index);
	if (bid.index1 == 0) return 0;
	return b3StoreBodyId(bid);
}

bool box3d_rec_player_set_debug_shape_callbacks(int32_t slot, bool hasCallbacks, uint32_t* outNewPackedWorldId) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL || outNewPackedWorldId == NULL) return false;
	void* ctx = (void*)(intptr_t)(slot + 1);
	if (hasCallbacks) {
		b3RecPlayer_SetDebugShapeCallbacks(g_player_slots[slot], dr_rec_create_debug_shape_cb, dr_rec_destroy_debug_shape_cb, ctx);
	} else {
		b3RecPlayer_SetDebugShapeCallbacks(g_player_slots[slot], NULL, NULL, NULL);
	}
	b3WorldId newWid = b3RecPlayer_GetWorldId(g_player_slots[slot]);
	g_player_world0[slot] = (int32_t)newWid.index1 - 1;
	*outNewPackedWorldId = b3StoreWorldId(newWid);
	return true;
}

bool box3d_rec_player_draw_frame_queries(int32_t slot, int32_t callSlot, const box3d_debug_draw_opts* opts, int32_t queryIndex, int32_t selectedIndex) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL || opts == NULL) return false;
	b3DebugDraw draw;
	dr_build_debug_draw(&draw, callSlot, opts);
	b3RecPlayer_DrawFrameQueries(g_player_slots[slot], &draw, (int)queryIndex, (int)selectedIndex);
	return true;
}

int32_t box3d_rec_player_get_frame_query_count(int32_t slot) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL) return -1;
	return (int32_t)b3RecPlayer_GetFrameQueryCount(g_player_slots[slot]);
}

bool box3d_rec_player_get_frame_query(int32_t slot, int32_t index, box3d_rec_query_info* out) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL || out == NULL) return false;
	int32_t cnt = (int32_t)b3RecPlayer_GetFrameQueryCount(g_player_slots[slot]);
	if (index < 0 || index >= cnt) return false;
	b3RecQueryInfo q = b3RecPlayer_GetFrameQuery(g_player_slots[slot], (int)index);
	memset(out, 0, sizeof(*out));
	out->categoryBits = q.filter.categoryBits;
	out->maskBits = q.filter.maskBits;
	out->filterId = q.filter.id;
	out->key = q.key;
	out->id = q.id;
	out->originX = (double)q.origin.x;
	out->originY = (double)q.origin.y;
	out->originZ = (double)q.origin.z;
	memcpy(&out->aabb, &q.aabb, sizeof(box3d_aabb));
	out->translation = (box3d_vec3){ q.translation.x, q.translation.y, q.translation.z };
	out->type = (int32_t)q.type;
	out->hitCount = (int32_t)q.hitCount;
	if (q.name != NULL) {
		strncpy(out->name, q.name, sizeof(out->name) - 1);
	}
	return true;
}

bool box3d_rec_player_get_frame_query_hit(int32_t slot, int32_t queryIndex, int32_t hitIndex, box3d_rec_query_hit* out) {
	if (slot < 0 || slot >= BOX3D_MAX_REC_PLAYERS || g_player_slots[slot] == NULL || out == NULL) return false;
	int32_t qcnt = (int32_t)b3RecPlayer_GetFrameQueryCount(g_player_slots[slot]);
	if (queryIndex < 0 || queryIndex >= qcnt) return false;
	b3RecQueryInfo q = b3RecPlayer_GetFrameQuery(g_player_slots[slot], (int)queryIndex);
	if (hitIndex < 0 || hitIndex >= (int32_t)q.hitCount) return false;
	b3RecQueryHit h = b3RecPlayer_GetFrameQueryHit(g_player_slots[slot], (int)queryIndex, (int)hitIndex);
	out->packedShapeId = b3StoreShapeId(h.shape);
	out->pointX = (double)h.point.x;
	out->pointY = (double)h.point.y;
	out->pointZ = (double)h.point.z;
	out->normal = (box3d_vec3){ h.normal.x, h.normal.y, h.normal.z };
	out->fraction = h.fraction;
	return true;
}

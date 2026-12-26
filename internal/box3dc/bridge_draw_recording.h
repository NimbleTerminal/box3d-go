// SPDX-License-Identifier: MIT
#pragma once

#include <stdbool.h>
#include <stdint.h>

#define BOX3D_MAX_RECORDINGS  256
#define BOX3D_MAX_REC_PLAYERS 128

enum {
	BOX3D_DRAW_CB_SHAPE     = 1u << 0,
	BOX3D_DRAW_CB_SEGMENT   = 1u << 1,
	BOX3D_DRAW_CB_TRANSFORM = 1u << 2,
	BOX3D_DRAW_CB_POINT     = 1u << 3,
	BOX3D_DRAW_CB_SPHERE    = 1u << 4,
	BOX3D_DRAW_CB_CAPSULE   = 1u << 5,
	BOX3D_DRAW_CB_BOUNDS    = 1u << 6,
	BOX3D_DRAW_CB_BOX       = 1u << 7,
	BOX3D_DRAW_CB_STRING    = 1u << 8,
};

enum {
	BOX3D_DRAW_OPT_SHAPES           = 1u << 0,
	BOX3D_DRAW_OPT_JOINTS           = 1u << 1,
	BOX3D_DRAW_OPT_JOINT_EXTRAS     = 1u << 2,
	BOX3D_DRAW_OPT_BOUNDS           = 1u << 3,
	BOX3D_DRAW_OPT_MASS             = 1u << 4,
	BOX3D_DRAW_OPT_BODY_NAMES       = 1u << 5,
	BOX3D_DRAW_OPT_CONTACTS         = 1u << 6,
	BOX3D_DRAW_OPT_GRAPH_COLORS     = 1u << 7,
	BOX3D_DRAW_OPT_CONTACT_FEATURES = 1u << 8,
	BOX3D_DRAW_OPT_CONTACT_NORMALS  = 1u << 9,
	BOX3D_DRAW_OPT_CONTACT_FORCES   = 1u << 10,
	BOX3D_DRAW_OPT_SLEEP            = 1u << 11,
	BOX3D_DRAW_OPT_ISLANDS          = 1u << 12,
};

typedef struct box3d_debug_draw_opts {
	box3d_aabb drawingBounds;
	float forceScale;
	float jointScale;
	uint32_t cbMask;
	uint32_t optionBits;
	int32_t drawAnchorA; /* non-zero draws joint anchors on body A (b3DebugDraw::drawAnchorA is a bool) */
	int32_t pad;
} box3d_debug_draw_opts;

_Static_assert(sizeof(box3d_debug_draw_opts) == 48, "box3d_debug_draw_opts size mismatch");

typedef struct box3d_rec_player_info {
	int32_t frameCount;
	int32_t workerCount;
	float timeStep;
	int32_t subStepCount;
	float lengthScale;
	box3d_aabb bounds;
} box3d_rec_player_info;

_Static_assert(sizeof(box3d_rec_player_info) == 44, "box3d_rec_player_info size mismatch");

typedef struct box3d_rec_query_info {
	uint64_t categoryBits;
	uint64_t maskBits;
	uint64_t filterId;
	uint64_t key;
	uint64_t id;
	double originX, originY, originZ;
	box3d_aabb aabb;
	box3d_vec3 translation;
	int32_t type;
	int32_t hitCount;
	int32_t pad;
	char name[72];
} box3d_rec_query_info;

_Static_assert(sizeof(box3d_rec_query_info) == 184, "box3d_rec_query_info size mismatch");

typedef struct box3d_rec_query_hit {
	uint64_t packedShapeId;
	double pointX, pointY, pointZ;
	box3d_vec3 normal;
	float fraction;
} box3d_rec_query_hit;

_Static_assert(sizeof(box3d_rec_query_hit) == 48, "box3d_rec_query_hit size mismatch");

// Debug Draw
uint32_t box3d_get_graph_color(int32_t index);
bool box3d_world_draw(uint32_t packedWorldId, int32_t callSlot, const box3d_debug_draw_opts* opts, uint64_t maskBits);

// Recording header validation (checks pointerWidth == sizeof(void*), magic, version, finite lengthScale, offsets)
int32_t box3d_validate_rec_header_bytes(const uint8_t* data, int32_t size);

// Recording slot management
bool box3d_recording_create_at(int32_t slot, int32_t byteCapacity);
bool box3d_recording_load_bytes_at(int32_t slot, const uint8_t* data, int32_t size);
void box3d_recording_free_at(int32_t slot);
int32_t box3d_recording_get_size(int32_t slot);
int32_t box3d_recording_read_bytes(int32_t slot, uint8_t* dst, int32_t maxLen);
bool box3d_world_start_recording(uint32_t packedWorldId, int32_t slot);
bool box3d_world_stop_recording(uint32_t packedWorldId);
int32_t box3d_validate_replay(const uint8_t* data, int32_t size, int32_t workerCount, bool* outValid);

// RecPlayer slot management
int32_t box3d_rec_player_create_at(int32_t slot, const uint8_t* data, int32_t size, int32_t workerCount, uint32_t* outPackedWorldId);
void box3d_rec_player_free_at(int32_t slot);
bool box3d_rec_player_step_frame(int32_t slot, bool* outStepped);
bool box3d_rec_player_sub_step_frame(int32_t slot);
bool box3d_rec_player_restart(int32_t slot);
bool box3d_rec_player_seek_frame(int32_t slot, int32_t targetFrame);
uint32_t box3d_rec_player_get_world_id(int32_t slot);
int32_t box3d_rec_player_get_frame(int32_t slot);
int32_t box3d_rec_player_get_frame_count(int32_t slot);
bool box3d_rec_player_is_at_end(int32_t slot);
bool box3d_rec_player_is_at_pre_step(int32_t slot);
bool box3d_rec_player_has_diverged(int32_t slot);
int32_t box3d_rec_player_get_diverge_frame(int32_t slot);
bool box3d_rec_player_get_info(int32_t slot, box3d_rec_player_info* out);
bool box3d_rec_player_set_worker_count(int32_t slot, int32_t count);
bool box3d_rec_player_set_keyframe_policy(int32_t slot, uint64_t budgetBytes, int32_t minIntervalFrames);
uint64_t box3d_rec_player_get_keyframe_budget(int32_t slot);
int32_t box3d_rec_player_get_keyframe_min_interval(int32_t slot);
int32_t box3d_rec_player_get_keyframe_interval(int32_t slot);
uint64_t box3d_rec_player_get_keyframe_bytes(int32_t slot);
int32_t box3d_rec_player_get_body_count(int32_t slot);
uint64_t box3d_rec_player_get_body_id(int32_t slot, int32_t index);
bool box3d_rec_player_set_debug_shape_callbacks(int32_t slot, bool hasCallbacks, uint32_t* outNewPackedWorldId);
bool box3d_rec_player_draw_frame_queries(int32_t slot, int32_t callSlot, const box3d_debug_draw_opts* opts, int32_t queryIndex, int32_t selectedIndex);
int32_t box3d_rec_player_get_frame_query_count(int32_t slot);
bool box3d_rec_player_get_frame_query(int32_t slot, int32_t index, box3d_rec_query_info* out);
bool box3d_rec_player_get_frame_query_hit(int32_t slot, int32_t queryIndex, int32_t hitIndex, box3d_rec_query_hit* out);

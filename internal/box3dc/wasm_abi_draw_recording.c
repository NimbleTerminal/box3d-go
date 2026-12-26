// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

typedef int box3d_wasm_abi_dr_nonempty_tu;

#if defined(__wasi__)

#include "bridge.h"

#include <stdint.h>
#include <string.h>

#define BOX3D_WASM_EXPORT(name) __attribute__((export_name(name)))

// Dedicated 256-byte aligned buffer for DebugDraw options and RecPlayer structs.
static uint8_t g_wasm_dr_buf[256] __attribute__((aligned(16)));

BOX3D_WASM_EXPORT("box3d_wasm_dr_buf")
uint8_t* box3d_wasm_dr_buf(void) {
	return g_wasm_dr_buf;
}

static inline uint64_t dr_wasm_pack_u64(uint32_t hi, uint32_t lo) {
	return ((uint64_t)hi << 32) | (uint64_t)lo;
}

static inline void dr_wasm_write_u64(uint32_t off, uint64_t v) {
	memcpy(g_wasm_dr_buf + off, &v, sizeof(v));
}

static inline void dr_wasm_write_u32(uint32_t off, uint32_t v) {
	memcpy(g_wasm_dr_buf + off, &v, sizeof(v));
}

BOX3D_WASM_EXPORT("box3d_wasm_get_graph_color")
uint32_t box3d_wasm_get_graph_color(int32_t index) {
	return box3d_get_graph_color(index);
}

// Caller writes box3d_debug_draw_opts (48 bytes) at offset 0 of g_wasm_dr_buf.
BOX3D_WASM_EXPORT("box3d_wasm_world_draw")
int32_t box3d_wasm_world_draw(uint32_t packedWorldId, int32_t callSlot, uint32_t maskHi, uint32_t maskLo) {
	box3d_debug_draw_opts opts;
	memcpy(&opts, g_wasm_dr_buf, sizeof(opts));
	return box3d_world_draw(packedWorldId, callSlot, &opts, dr_wasm_pack_u64(maskHi, maskLo)) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_recording_create_at")
int32_t box3d_wasm_recording_create_at(int32_t slot, int32_t byteCapacity) {
	return box3d_recording_create_at(slot, byteCapacity) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_recording_load_bytes_at")
int32_t box3d_wasm_recording_load_bytes_at(int32_t slot, const uint8_t* data, int32_t size) {
	return box3d_recording_load_bytes_at(slot, data, size) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_recording_free_at")
void box3d_wasm_recording_free_at(int32_t slot) {
	box3d_recording_free_at(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_recording_get_size")
int32_t box3d_wasm_recording_get_size(int32_t slot) {
	return box3d_recording_get_size(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_recording_read_bytes")
int32_t box3d_wasm_recording_read_bytes(int32_t slot, uint8_t* dst, int32_t maxLen) {
	return box3d_recording_read_bytes(slot, dst, maxLen);
}

BOX3D_WASM_EXPORT("box3d_wasm_world_start_recording")
int32_t box3d_wasm_world_start_recording(uint32_t packedWorldId, int32_t slot) {
	return box3d_world_start_recording(packedWorldId, slot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_world_stop_recording")
int32_t box3d_wasm_world_stop_recording(uint32_t packedWorldId) {
	return box3d_world_stop_recording(packedWorldId) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_validate_replay")
int32_t box3d_wasm_validate_replay(const uint8_t* data, int32_t size, int32_t workerCount) {
	bool ok = false;
	int32_t st = box3d_validate_replay(data, size, workerCount, &ok);
	g_wasm_dr_buf[0] = ok ? 1 : 0;
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_create_at")
int32_t box3d_wasm_rec_player_create_at(int32_t slot, const uint8_t* data, int32_t size, int32_t workerCount) {
	uint32_t outWid = 0;
	int32_t st = box3d_rec_player_create_at(slot, data, size, workerCount, &outWid);
	if (st == BOX3D_STATUS_OK) {
		dr_wasm_write_u32(0, outWid);
	}
	return st;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_free_at")
void box3d_wasm_rec_player_free_at(int32_t slot) {
	box3d_rec_player_free_at(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_step_frame")
int32_t box3d_wasm_rec_player_step_frame(int32_t slot) {
	bool stepped = false;
	if (!box3d_rec_player_step_frame(slot, &stepped)) return -1;
	return stepped ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_sub_step_frame")
int32_t box3d_wasm_rec_player_sub_step_frame(int32_t slot) {
	return box3d_rec_player_sub_step_frame(slot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_restart")
int32_t box3d_wasm_rec_player_restart(int32_t slot) {
	return box3d_rec_player_restart(slot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_seek_frame")
int32_t box3d_wasm_rec_player_seek_frame(int32_t slot, int32_t targetFrame) {
	return box3d_rec_player_seek_frame(slot, targetFrame) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_world_id")
uint32_t box3d_wasm_rec_player_get_world_id(int32_t slot) {
	return box3d_rec_player_get_world_id(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_frame")
int32_t box3d_wasm_rec_player_get_frame(int32_t slot) {
	return box3d_rec_player_get_frame(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_frame_count")
int32_t box3d_wasm_rec_player_get_frame_count(int32_t slot) {
	return box3d_rec_player_get_frame_count(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_is_at_end")
int32_t box3d_wasm_rec_player_is_at_end(int32_t slot) {
	return box3d_rec_player_is_at_end(slot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_is_at_pre_step")
int32_t box3d_wasm_rec_player_is_at_pre_step(int32_t slot) {
	return box3d_rec_player_is_at_pre_step(slot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_has_diverged")
int32_t box3d_wasm_rec_player_has_diverged(int32_t slot) {
	return box3d_rec_player_has_diverged(slot) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_diverge_frame")
int32_t box3d_wasm_rec_player_get_diverge_frame(int32_t slot) {
	return box3d_rec_player_get_diverge_frame(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_info")
int32_t box3d_wasm_rec_player_get_info(int32_t slot) {
	box3d_rec_player_info inf;
	if (!box3d_rec_player_get_info(slot, &inf)) return 0;
	memcpy(g_wasm_dr_buf, &inf, sizeof(inf));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_set_worker_count")
int32_t box3d_wasm_rec_player_set_worker_count(int32_t slot, int32_t count) {
	return box3d_rec_player_set_worker_count(slot, count) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_set_keyframe_policy")
int32_t box3d_wasm_rec_player_set_keyframe_policy(int32_t slot, uint32_t budgetHi, uint32_t budgetLo, int32_t minIntervalFrames) {
	return box3d_rec_player_set_keyframe_policy(slot, dr_wasm_pack_u64(budgetHi, budgetLo), minIntervalFrames) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_keyframe_budget")
int32_t box3d_wasm_rec_player_get_keyframe_budget(int32_t slot) {
	dr_wasm_write_u64(0, box3d_rec_player_get_keyframe_budget(slot));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_keyframe_min_interval")
int32_t box3d_wasm_rec_player_get_keyframe_min_interval(int32_t slot) {
	return box3d_rec_player_get_keyframe_min_interval(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_keyframe_interval")
int32_t box3d_wasm_rec_player_get_keyframe_interval(int32_t slot) {
	return box3d_rec_player_get_keyframe_interval(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_keyframe_bytes")
int32_t box3d_wasm_rec_player_get_keyframe_bytes(int32_t slot) {
	dr_wasm_write_u64(0, box3d_rec_player_get_keyframe_bytes(slot));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_body_count")
int32_t box3d_wasm_rec_player_get_body_count(int32_t slot) {
	return box3d_rec_player_get_body_count(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_body_id")
int32_t box3d_wasm_rec_player_get_body_id(int32_t slot, int32_t index) {
	uint64_t bid = box3d_rec_player_get_body_id(slot, index);
	if (bid == 0) return 0;
	dr_wasm_write_u64(0, bid);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_set_debug_shape_callbacks")
int32_t box3d_wasm_rec_player_set_debug_shape_callbacks(int32_t slot, int32_t hasCallbacks) {
	uint32_t newWid = 0;
	if (!box3d_rec_player_set_debug_shape_callbacks(slot, hasCallbacks != 0, &newWid)) return 0;
	dr_wasm_write_u32(0, newWid);
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_draw_frame_queries")
int32_t box3d_wasm_rec_player_draw_frame_queries(int32_t slot, int32_t callSlot, int32_t queryIndex, int32_t selectedIndex) {
	box3d_debug_draw_opts opts;
	memcpy(&opts, g_wasm_dr_buf, sizeof(opts));
	return box3d_rec_player_draw_frame_queries(slot, callSlot, &opts, queryIndex, selectedIndex) ? 1 : 0;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_frame_query_count")
int32_t box3d_wasm_rec_player_get_frame_query_count(int32_t slot) {
	return box3d_rec_player_get_frame_query_count(slot);
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_frame_query")
int32_t box3d_wasm_rec_player_get_frame_query(int32_t slot, int32_t index) {
	box3d_rec_query_info out;
	if (!box3d_rec_player_get_frame_query(slot, index, &out)) return 0;
	memcpy(g_wasm_dr_buf, &out, sizeof(out));
	return 1;
}

BOX3D_WASM_EXPORT("box3d_wasm_rec_player_get_frame_query_hit")
int32_t box3d_wasm_rec_player_get_frame_query_hit(int32_t slot, int32_t queryIndex, int32_t hitIndex) {
	box3d_rec_query_hit out;
	if (!box3d_rec_player_get_frame_query_hit(slot, queryIndex, hitIndex, &out)) return 0;
	memcpy(g_wasm_dr_buf, &out, sizeof(out));
	return 1;
}

#endif

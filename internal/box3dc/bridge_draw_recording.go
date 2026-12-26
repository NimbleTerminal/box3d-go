//go:build cgo && !js

package box3dc

/*
#include "bridge.h"
*/
import "C"
import "unsafe"

type DebugDrawOpts struct {
	DrawingBounds AABB
	ForceScale    float32
	JointScale    float32
	CbMask        uint32
	OptionBits    uint32
	DrawAnchorA   int32
	Pad           int32
}

type RecPlayerInfo struct {
	FrameCount   int32
	WorkerCount  int32
	TimeStep     float32
	SubStepCount int32
	LengthScale  float32
	Bounds       AABB
}

type RecQueryInfo struct {
	CategoryBits uint64
	MaskBits     uint64
	FilterID     uint64
	Key          uint64
	ID           uint64
	OriginX      float64
	OriginY      float64
	OriginZ      float64
	AABB         AABB
	Translation  Vec3
	Type         int32
	HitCount     int32
	Pad          int32
	Name         [72]byte
}

type RecQueryHit struct {
	PackedShapeID uint64
	PointX        float64
	PointY        float64
	PointZ        float64
	Normal        Vec3
	Fraction      float32
}

var (
	_ [unsafe.Sizeof(DebugDrawOpts{}) - unsafe.Sizeof(C.box3d_debug_draw_opts{})]byte
	_ [unsafe.Sizeof(C.box3d_debug_draw_opts{}) - unsafe.Sizeof(DebugDrawOpts{})]byte
	_ [unsafe.Sizeof(RecPlayerInfo{}) - unsafe.Sizeof(C.box3d_rec_player_info{})]byte
	_ [unsafe.Sizeof(C.box3d_rec_player_info{}) - unsafe.Sizeof(RecPlayerInfo{})]byte
	_ [unsafe.Sizeof(RecQueryInfo{}) - unsafe.Sizeof(C.box3d_rec_query_info{})]byte
	_ [unsafe.Sizeof(C.box3d_rec_query_info{}) - unsafe.Sizeof(RecQueryInfo{})]byte
	_ [unsafe.Sizeof(RecQueryHit{}) - unsafe.Sizeof(C.box3d_rec_query_hit{})]byte
	_ [unsafe.Sizeof(C.box3d_rec_query_hit{}) - unsafe.Sizeof(RecQueryHit{})]byte
)

func GetGraphColor(index int32) uint32 {
	return uint32(C.box3d_get_graph_color(C.int32_t(index)))
}

func WorldDraw(packedWorld uint32, callSlot int32, opts DebugDrawOpts, maskBits uint64) bool {
	return bool(C.box3d_world_draw(
		C.uint32_t(packedWorld),
		C.int32_t(callSlot),
		(*C.box3d_debug_draw_opts)(unsafe.Pointer(&opts)),
		C.uint64_t(maskBits),
	))
}

func RecordingCreateAt(slot, byteCapacity int32) bool {
	return bool(C.box3d_recording_create_at(C.int32_t(slot), C.int32_t(byteCapacity)))
}

func RecordingLoadBytesAt(slot int32, data []byte) bool {
	if len(data) == 0 {
		return false
	}
	return bool(C.box3d_recording_load_bytes_at(C.int32_t(slot), (*C.uint8_t)(unsafe.Pointer(&data[0])), C.int32_t(len(data))))
}

func RecordingFreeAt(slot int32) {
	C.box3d_recording_free_at(C.int32_t(slot))
}

func RecordingGetSize(slot int32) int32 {
	return int32(C.box3d_recording_get_size(C.int32_t(slot)))
}

func RecordingReadBytes(slot int32, dst []byte) int32 {
	if len(dst) == 0 {
		return int32(C.box3d_recording_get_size(C.int32_t(slot)))
	}
	return int32(C.box3d_recording_read_bytes(C.int32_t(slot), (*C.uint8_t)(unsafe.Pointer(&dst[0])), C.int32_t(len(dst))))
}

func WorldStartRecording(packedWorld uint32, slot int32) bool {
	return bool(C.box3d_world_start_recording(C.uint32_t(packedWorld), C.int32_t(slot)))
}

func WorldStopRecording(packedWorld uint32) bool {
	return bool(C.box3d_world_stop_recording(C.uint32_t(packedWorld)))
}

func ValidateReplay(data []byte, workerCount int32) (bool, int32) {
	if len(data) == 0 {
		return false, StatusInvalidConfig
	}
	var out C.bool
	st := C.box3d_validate_replay((*C.uint8_t)(unsafe.Pointer(&data[0])), C.int32_t(len(data)), C.int32_t(workerCount), &out)
	return bool(out), int32(st)
}

func RecPlayerCreateAt(slot int32, data []byte, workerCount int32) (uint32, int32) {
	if len(data) == 0 {
		return 0, StatusInvalidConfig
	}
	var outWid C.uint32_t
	st := C.box3d_rec_player_create_at(
		C.int32_t(slot),
		(*C.uint8_t)(unsafe.Pointer(&data[0])),
		C.int32_t(len(data)),
		C.int32_t(workerCount),
		&outWid,
	)
	return uint32(outWid), int32(st)
}

func RecPlayerFreeAt(slot int32) {
	C.box3d_rec_player_free_at(C.int32_t(slot))
}

func RecPlayerStepFrame(slot int32) (bool, bool) {
	var stepped C.bool
	ok := bool(C.box3d_rec_player_step_frame(C.int32_t(slot), &stepped))
	return bool(stepped), ok
}

func RecPlayerSubStepFrame(slot int32) bool {
	return bool(C.box3d_rec_player_sub_step_frame(C.int32_t(slot)))
}

func RecPlayerRestart(slot int32) bool {
	return bool(C.box3d_rec_player_restart(C.int32_t(slot)))
}

func RecPlayerSeekFrame(slot, targetFrame int32) bool {
	return bool(C.box3d_rec_player_seek_frame(C.int32_t(slot), C.int32_t(targetFrame)))
}

func RecPlayerGetWorldID(slot int32) uint32 {
	return uint32(C.box3d_rec_player_get_world_id(C.int32_t(slot)))
}

func RecPlayerGetFrame(slot int32) int32 {
	return int32(C.box3d_rec_player_get_frame(C.int32_t(slot)))
}

func RecPlayerGetFrameCount(slot int32) int32 {
	return int32(C.box3d_rec_player_get_frame_count(C.int32_t(slot)))
}

func RecPlayerIsAtEnd(slot int32) bool {
	return bool(C.box3d_rec_player_is_at_end(C.int32_t(slot)))
}

func RecPlayerIsAtPreStep(slot int32) bool {
	return bool(C.box3d_rec_player_is_at_pre_step(C.int32_t(slot)))
}

func RecPlayerHasDiverged(slot int32) bool {
	return bool(C.box3d_rec_player_has_diverged(C.int32_t(slot)))
}

func RecPlayerGetDivergeFrame(slot int32) int32 {
	return int32(C.box3d_rec_player_get_diverge_frame(C.int32_t(slot)))
}

func RecPlayerGetInfo(slot int32) (RecPlayerInfo, bool) {
	var out RecPlayerInfo
	ok := bool(C.box3d_rec_player_get_info(C.int32_t(slot), (*C.box3d_rec_player_info)(unsafe.Pointer(&out))))
	return out, ok
}

func RecPlayerSetWorkerCount(slot, count int32) bool {
	return bool(C.box3d_rec_player_set_worker_count(C.int32_t(slot), C.int32_t(count)))
}

func RecPlayerSetKeyframePolicy(slot int32, budgetBytes uint64, minIntervalFrames int32) bool {
	return bool(C.box3d_rec_player_set_keyframe_policy(C.int32_t(slot), C.uint64_t(budgetBytes), C.int32_t(minIntervalFrames)))
}

func RecPlayerGetKeyframeBudget(slot int32) uint64 {
	return uint64(C.box3d_rec_player_get_keyframe_budget(C.int32_t(slot)))
}

func RecPlayerGetKeyframeMinInterval(slot int32) int32 {
	return int32(C.box3d_rec_player_get_keyframe_min_interval(C.int32_t(slot)))
}

func RecPlayerGetKeyframeInterval(slot int32) int32 {
	return int32(C.box3d_rec_player_get_keyframe_interval(C.int32_t(slot)))
}

func RecPlayerGetKeyframeBytes(slot int32) uint64 {
	return uint64(C.box3d_rec_player_get_keyframe_bytes(C.int32_t(slot)))
}

func RecPlayerGetBodyCount(slot int32) int32 {
	return int32(C.box3d_rec_player_get_body_count(C.int32_t(slot)))
}

func RecPlayerGetBodyID(slot, index int32) uint64 {
	return uint64(C.box3d_rec_player_get_body_id(C.int32_t(slot), C.int32_t(index)))
}

func RecPlayerSetDebugShapeCallbacks(slot int32, hasCallbacks bool) (uint32, bool) {
	var newWid C.uint32_t
	ok := bool(C.box3d_rec_player_set_debug_shape_callbacks(C.int32_t(slot), C.bool(hasCallbacks), &newWid))
	return uint32(newWid), ok
}

func RecPlayerDrawFrameQueries(slot, callSlot int32, opts DebugDrawOpts, queryIndex, selectedIndex int32) bool {
	return bool(C.box3d_rec_player_draw_frame_queries(
		C.int32_t(slot),
		C.int32_t(callSlot),
		(*C.box3d_debug_draw_opts)(unsafe.Pointer(&opts)),
		C.int32_t(queryIndex),
		C.int32_t(selectedIndex),
	))
}

func RecPlayerGetFrameQueryCount(slot int32) int32 {
	return int32(C.box3d_rec_player_get_frame_query_count(C.int32_t(slot)))
}

func RecPlayerGetFrameQuery(slot, index int32) (RecQueryInfo, bool) {
	var out RecQueryInfo
	ok := bool(C.box3d_rec_player_get_frame_query(C.int32_t(slot), C.int32_t(index), (*C.box3d_rec_query_info)(unsafe.Pointer(&out))))
	return out, ok
}

func RecPlayerGetFrameQueryHit(slot, queryIndex, hitIndex int32) (RecQueryHit, bool) {
	var out RecQueryHit
	ok := bool(C.box3d_rec_player_get_frame_query_hit(C.int32_t(slot), C.int32_t(queryIndex), C.int32_t(hitIndex), (*C.box3d_rec_query_hit)(unsafe.Pointer(&out))))
	return out, ok
}

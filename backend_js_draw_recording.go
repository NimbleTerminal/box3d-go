//go:build js && wasm

package box3d

import (
	"encoding/binary"
	"math"
	"sync"
	"syscall/js"
)

type wasmDRExports struct {
	drPtr uint32

	getGraphColor             js.Value
	worldDraw                 js.Value
	recCreateAt               js.Value
	recLoadBytesAt            js.Value
	recFreeAt                 js.Value
	recGetSize                js.Value
	recReadBytes              js.Value
	worldStartRec             js.Value
	worldStopRec              js.Value
	validateReplay            js.Value
	playerCreateAt            js.Value
	playerFreeAt              js.Value
	playerStepFrame           js.Value
	playerSubStepFrame        js.Value
	playerRestart             js.Value
	playerSeekFrame           js.Value
	playerGetWorldID          js.Value
	playerGetFrame            js.Value
	playerGetFrameCount       js.Value
	playerIsAtEnd             js.Value
	playerIsAtPreStep         js.Value
	playerHasDiverged         js.Value
	playerGetDivergeFrame     js.Value
	playerGetInfo             js.Value
	playerSetWorkerCount      js.Value
	playerSetKeyframePolicy   js.Value
	playerGetKeyframeBudget   js.Value
	playerGetKeyframeMinInt   js.Value
	playerGetKeyframeInterval js.Value
	playerGetKeyframeBytes    js.Value
	playerGetBodyCount        js.Value
	playerGetBodyID           js.Value
	playerSetDebugShapeCbs    js.Value
	playerDrawFrameQueries    js.Value
	playerGetFrameQueryCount  js.Value
	playerGetFrameQuery       js.Value
	playerGetFrameQueryHit    js.Value
}

var (
	wasmDROnce sync.Once
	wxDR       wasmDRExports
	wasmDRBuf  [256]byte
)

func b3wasmDR() (*wasmExports, *wasmDRExports) {
	e := b3wasm()
	wasmDROnce.Do(func() {
		mod := js.Global().Get("__box3d")
		wxDR = wasmDRExports{
			drPtr:                     uint32(mod.Get("box3d_wasm_dr_buf").Invoke().Int()),
			getGraphColor:             mod.Get("box3d_wasm_get_graph_color"),
			worldDraw:                 mod.Get("box3d_wasm_world_draw"),
			recCreateAt:               mod.Get("box3d_wasm_recording_create_at"),
			recLoadBytesAt:            mod.Get("box3d_wasm_recording_load_bytes_at"),
			recFreeAt:                 mod.Get("box3d_wasm_recording_free_at"),
			recGetSize:                mod.Get("box3d_wasm_recording_get_size"),
			recReadBytes:              mod.Get("box3d_wasm_recording_read_bytes"),
			worldStartRec:             mod.Get("box3d_wasm_world_start_recording"),
			worldStopRec:              mod.Get("box3d_wasm_world_stop_recording"),
			validateReplay:            mod.Get("box3d_wasm_validate_replay"),
			playerCreateAt:            mod.Get("box3d_wasm_rec_player_create_at"),
			playerFreeAt:              mod.Get("box3d_wasm_rec_player_free_at"),
			playerStepFrame:           mod.Get("box3d_wasm_rec_player_step_frame"),
			playerSubStepFrame:        mod.Get("box3d_wasm_rec_player_sub_step_frame"),
			playerRestart:             mod.Get("box3d_wasm_rec_player_restart"),
			playerSeekFrame:           mod.Get("box3d_wasm_rec_player_seek_frame"),
			playerGetWorldID:          mod.Get("box3d_wasm_rec_player_get_world_id"),
			playerGetFrame:            mod.Get("box3d_wasm_rec_player_get_frame"),
			playerGetFrameCount:       mod.Get("box3d_wasm_rec_player_get_frame_count"),
			playerIsAtEnd:             mod.Get("box3d_wasm_rec_player_is_at_end"),
			playerIsAtPreStep:         mod.Get("box3d_wasm_rec_player_is_at_pre_step"),
			playerHasDiverged:         mod.Get("box3d_wasm_rec_player_has_diverged"),
			playerGetDivergeFrame:     mod.Get("box3d_wasm_rec_player_get_diverge_frame"),
			playerGetInfo:             mod.Get("box3d_wasm_rec_player_get_info"),
			playerSetWorkerCount:      mod.Get("box3d_wasm_rec_player_set_worker_count"),
			playerSetKeyframePolicy:   mod.Get("box3d_wasm_rec_player_set_keyframe_policy"),
			playerGetKeyframeBudget:   mod.Get("box3d_wasm_rec_player_get_keyframe_budget"),
			playerGetKeyframeMinInt:   mod.Get("box3d_wasm_rec_player_get_keyframe_min_interval"),
			playerGetKeyframeInterval: mod.Get("box3d_wasm_rec_player_get_keyframe_interval"),
			playerGetKeyframeBytes:    mod.Get("box3d_wasm_rec_player_get_keyframe_bytes"),
			playerGetBodyCount:        mod.Get("box3d_wasm_rec_player_get_body_count"),
			playerGetBodyID:           mod.Get("box3d_wasm_rec_player_get_body_id"),
			playerSetDebugShapeCbs:    mod.Get("box3d_wasm_rec_player_set_debug_shape_callbacks"),
			playerDrawFrameQueries:    mod.Get("box3d_wasm_rec_player_draw_frame_queries"),
			playerGetFrameQueryCount:  mod.Get("box3d_wasm_rec_player_get_frame_query_count"),
			playerGetFrameQuery:       mod.Get("box3d_wasm_rec_player_get_frame_query"),
			playerGetFrameQueryHit:    mod.Get("box3d_wasm_rec_player_get_frame_query_hit"),
		}
	})
	return e, &wxDR
}

func drPutF32(off int, v float32) {
	binary.LittleEndian.PutUint32(wasmDRBuf[off:off+4], math.Float32bits(v))
}

func drPutU32(off int, v uint32) {
	binary.LittleEndian.PutUint32(wasmDRBuf[off:off+4], v)
}

func drPutI32(off int, v int32) {
	binary.LittleEndian.PutUint32(wasmDRBuf[off:off+4], uint32(v))
}

func drGetF32(off int) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(wasmDRBuf[off : off+4]))
}

func drGetF64(off int) float64 {
	return math.Float64frombits(binary.LittleEndian.Uint64(wasmDRBuf[off : off+8]))
}

func drGetI32(off int) int32 {
	return int32(binary.LittleEndian.Uint32(wasmDRBuf[off : off+4]))
}

func drGetU32(off int) uint32 {
	return binary.LittleEndian.Uint32(wasmDRBuf[off : off+4])
}

func drGetU64(off int) uint64 {
	return binary.LittleEndian.Uint64(wasmDRBuf[off : off+8])
}

func drGetAABB(off int) AABB {
	return AABB{
		LowerBound: Vec3{X: drGetF32(off + 0), Y: drGetF32(off + 4), Z: drGetF32(off + 8)},
		UpperBound: Vec3{X: drGetF32(off + 12), Y: drGetF32(off + 16), Z: drGetF32(off + 20)},
	}
}

func drStageDebugDrawOpts(e *wasmExports, dr *wasmDRExports, draw *DebugDraw) {
	cbMask, optBits := packDebugDrawMasks(draw)
	drPutF32(0, draw.DrawingBounds.LowerBound.X)
	drPutF32(4, draw.DrawingBounds.LowerBound.Y)
	drPutF32(8, draw.DrawingBounds.LowerBound.Z)
	drPutF32(12, draw.DrawingBounds.UpperBound.X)
	drPutF32(16, draw.DrawingBounds.UpperBound.Y)
	drPutF32(20, draw.DrawingBounds.UpperBound.Z)
	drPutF32(24, draw.ForceScale)
	drPutF32(28, draw.JointScale)
	drPutU32(32, cbMask)
	drPutU32(36, optBits)
	anchorA := int32(0)
	if draw.DrawAnchorA {
		anchorA = 1
	}
	drPutI32(40, anchorA)
	drPutI32(44, 0)
	js.CopyBytesToJS(e.memView(dr.drPtr, 48), wasmDRBuf[:48])
}

func backendGetGraphColor(index int32) uint32 {
	_, dr := b3wasmDR()
	return uint32(dr.getGraphColor.Invoke(int(index)).Int())
}

func backendWorldDraw(packedWorld uint32, callSlot int32, draw *DebugDraw, maskBits uint64) bool {
	e, dr := b3wasmDR()
	drStageDebugDrawOpts(e, dr, draw)
	mHi, mLo := splitU64(maskBits)
	return dr.worldDraw.Invoke(int(packedWorld), int(callSlot), mHi, mLo).Int() != 0
}

func backendRecordingCreateAt(slot, byteCapacity int32) bool {
	_, dr := b3wasmDR()
	return dr.recCreateAt.Invoke(int(slot), int(byteCapacity)).Int() != 0
}

func backendRecordingLoadBytesAt(slot int32, data []byte) bool {
	if len(data) == 0 {
		return false
	}
	e, dr := b3wasmDR()
	ptr := e.mallocBytes(data)
	if ptr == 0 {
		return false
	}
	defer e.free.Invoke(int(ptr))
	return dr.recLoadBytesAt.Invoke(int(slot), int(ptr), len(data)).Int() != 0
}

func backendRecordingFreeAt(slot int32) {
	_, dr := b3wasmDR()
	dr.recFreeAt.Invoke(int(slot))
}

func backendRecordingGetSize(slot int32) int32 {
	_, dr := b3wasmDR()
	return int32(dr.recGetSize.Invoke(int(slot)).Int())
}

func backendRecordingReadBytes(slot int32, dst []byte) int32 {
	if len(dst) == 0 {
		return backendRecordingGetSize(slot)
	}
	e, dr := b3wasmDR()
	ptr := uint32(e.alloc.Invoke(len(dst)).Int())
	if ptr == 0 {
		return -1
	}
	defer e.free.Invoke(int(ptr))
	got := int32(dr.recReadBytes.Invoke(int(slot), int(ptr), len(dst)).Int())
	if got > 0 {
		js.CopyBytesToGo(dst[:got], e.memView(ptr, int(got)))
	}
	return got
}

func backendWorldStartRecording(packedWorld uint32, slot int32) bool {
	_, dr := b3wasmDR()
	return dr.worldStartRec.Invoke(int(packedWorld), int(slot)).Int() != 0
}

func backendWorldStopRecording(packedWorld uint32) bool {
	_, dr := b3wasmDR()
	return dr.worldStopRec.Invoke(int(packedWorld)).Int() != 0
}

func backendValidateReplay(data []byte, workerCount int32) (bool, int32) {
	if len(data) == 0 {
		return false, 4
	}
	e, dr := b3wasmDR()
	ptr := e.mallocBytes(data)
	if ptr == 0 {
		return false, 4
	}
	defer e.free.Invoke(int(ptr))
	st := int32(dr.validateReplay.Invoke(int(ptr), len(data), int(workerCount)).Int())
	if st != 0 {
		return false, st
	}
	js.CopyBytesToGo(wasmDRBuf[:1], e.memView(dr.drPtr, 1))
	return wasmDRBuf[0] != 0, 0
}

func backendRecPlayerCreateAt(slot int32, data []byte, workerCount int32) (uint32, int32) {
	if len(data) == 0 {
		return 0, 4
	}
	e, dr := b3wasmDR()
	ptr := e.mallocBytes(data)
	if ptr == 0 {
		return 0, 4
	}
	defer e.free.Invoke(int(ptr))
	st := int32(dr.playerCreateAt.Invoke(int(slot), int(ptr), len(data), int(workerCount)).Int())
	if st != 0 {
		return 0, st
	}
	js.CopyBytesToGo(wasmDRBuf[:4], e.memView(dr.drPtr, 4))
	return drGetU32(0), 0
}

func backendRecPlayerFreeAt(slot int32) {
	_, dr := b3wasmDR()
	dr.playerFreeAt.Invoke(int(slot))
}

func backendRecPlayerStepFrame(slot int32) (bool, bool) {
	_, dr := b3wasmDR()
	rc := dr.playerStepFrame.Invoke(int(slot)).Int()
	if rc < 0 {
		return false, false
	}
	return rc != 0, true
}

func backendRecPlayerSubStepFrame(slot int32) bool {
	_, dr := b3wasmDR()
	return dr.playerSubStepFrame.Invoke(int(slot)).Int() != 0
}

func backendRecPlayerRestart(slot int32) bool {
	_, dr := b3wasmDR()
	return dr.playerRestart.Invoke(int(slot)).Int() != 0
}

func backendRecPlayerSeekFrame(slot, targetFrame int32) bool {
	_, dr := b3wasmDR()
	return dr.playerSeekFrame.Invoke(int(slot), int(targetFrame)).Int() != 0
}

func backendRecPlayerGetFrame(slot int32) int32 {
	_, dr := b3wasmDR()
	return int32(dr.playerGetFrame.Invoke(int(slot)).Int())
}

func backendRecPlayerGetFrameCount(slot int32) int32 {
	_, dr := b3wasmDR()
	return int32(dr.playerGetFrameCount.Invoke(int(slot)).Int())
}

func backendRecPlayerIsAtEnd(slot int32) bool {
	_, dr := b3wasmDR()
	return dr.playerIsAtEnd.Invoke(int(slot)).Int() != 0
}

func backendRecPlayerIsAtPreStep(slot int32) bool {
	_, dr := b3wasmDR()
	return dr.playerIsAtPreStep.Invoke(int(slot)).Int() != 0
}

func backendRecPlayerHasDiverged(slot int32) bool {
	_, dr := b3wasmDR()
	return dr.playerHasDiverged.Invoke(int(slot)).Int() != 0
}

func backendRecPlayerGetDivergeFrame(slot int32) int32 {
	_, dr := b3wasmDR()
	return int32(dr.playerGetDivergeFrame.Invoke(int(slot)).Int())
}

func backendRecPlayerGetInfo(slot int32) (RecPlayerInfo, bool) {
	e, dr := b3wasmDR()
	if dr.playerGetInfo.Invoke(int(slot)).Int() == 0 {
		return RecPlayerInfo{}, false
	}
	js.CopyBytesToGo(wasmDRBuf[:44], e.memView(dr.drPtr, 44))
	return RecPlayerInfo{
		FrameCount:   int(drGetI32(0)),
		WorkerCount:  int(drGetI32(4)),
		TimeStep:     drGetF32(8),
		SubStepCount: int(drGetI32(12)),
		LengthScale:  drGetF32(16),
		Bounds:       drGetAABB(20),
	}, true
}

func backendRecPlayerSetWorkerCount(slot, count int32) bool {
	_, dr := b3wasmDR()
	return dr.playerSetWorkerCount.Invoke(int(slot), int(count)).Int() != 0
}

func backendRecPlayerSetKeyframePolicy(slot int32, budgetBytes uint64, minIntervalFrames int32) bool {
	_, dr := b3wasmDR()
	hi, lo := splitU64(budgetBytes)
	return dr.playerSetKeyframePolicy.Invoke(int(slot), hi, lo, int(minIntervalFrames)).Int() != 0
}

func backendRecPlayerGetKeyframeBudget(slot int32) uint64 {
	e, dr := b3wasmDR()
	dr.playerGetKeyframeBudget.Invoke(int(slot))
	js.CopyBytesToGo(wasmDRBuf[:8], e.memView(dr.drPtr, 8))
	return drGetU64(0)
}

func backendRecPlayerGetKeyframeMinInterval(slot int32) int32 {
	_, dr := b3wasmDR()
	return int32(dr.playerGetKeyframeMinInt.Invoke(int(slot)).Int())
}

func backendRecPlayerGetKeyframeInterval(slot int32) int32 {
	_, dr := b3wasmDR()
	return int32(dr.playerGetKeyframeInterval.Invoke(int(slot)).Int())
}

func backendRecPlayerGetKeyframeBytes(slot int32) uint64 {
	e, dr := b3wasmDR()
	dr.playerGetKeyframeBytes.Invoke(int(slot))
	js.CopyBytesToGo(wasmDRBuf[:8], e.memView(dr.drPtr, 8))
	return drGetU64(0)
}

func backendRecPlayerGetBodyCount(slot int32) int32 {
	_, dr := b3wasmDR()
	return int32(dr.playerGetBodyCount.Invoke(int(slot)).Int())
}

func backendRecPlayerGetBodyID(slot, index int32) uint64 {
	e, dr := b3wasmDR()
	if dr.playerGetBodyID.Invoke(int(slot), int(index)).Int() == 0 {
		return 0
	}
	js.CopyBytesToGo(wasmDRBuf[:8], e.memView(dr.drPtr, 8))
	return drGetU64(0)
}

func backendRecPlayerSetDebugShapeCallbacks(slot int32, hasCallbacks bool) (uint32, bool) {
	e, dr := b3wasmDR()
	if dr.playerSetDebugShapeCbs.Invoke(int(slot), boolInt(hasCallbacks)).Int() == 0 {
		return 0, false
	}
	js.CopyBytesToGo(wasmDRBuf[:4], e.memView(dr.drPtr, 4))
	return drGetU32(0), true
}

func backendRecPlayerDrawFrameQueries(slot, callSlot int32, draw *DebugDraw, queryIndex, selectedIndex int32) bool {
	e, dr := b3wasmDR()
	drStageDebugDrawOpts(e, dr, draw)
	return dr.playerDrawFrameQueries.Invoke(int(slot), int(callSlot), int(queryIndex), int(selectedIndex)).Int() != 0
}

func backendRecPlayerGetFrameQueryCount(slot int32) int32 {
	_, dr := b3wasmDR()
	return int32(dr.playerGetFrameQueryCount.Invoke(int(slot)).Int())
}

func backendRecPlayerGetFrameQuery(slot, index int32) (RecQueryInfo, bool) {
	e, dr := b3wasmDR()
	if dr.playerGetFrameQuery.Invoke(int(slot), int(index)).Int() == 0 {
		return RecQueryInfo{}, false
	}
	js.CopyBytesToGo(wasmDRBuf[:184], e.memView(dr.drPtr, 184))
	name := cBytesToString(wasmDRBuf[112:184])
	return RecQueryInfo{
		Type: RecQueryType(drGetI32(100)),
		Filter: QueryFilter{
			CategoryBits: drGetU64(0),
			MaskBits:     drGetU64(8),
			ID:           drGetU64(16),
			Name:         name,
		},
		AABB:        drGetAABB(64),
		Origin:      Pos{X: PosScalar(drGetF64(40)), Y: PosScalar(drGetF64(48)), Z: PosScalar(drGetF64(56))},
		Translation: Vec3{X: drGetF32(88), Y: drGetF32(92), Z: drGetF32(96)},
		HitCount:    int(drGetI32(104)),
		Key:         drGetU64(24),
		ID:          drGetU64(32),
		Name:        name,
	}, true
}

func backendRecPlayerGetFrameQueryHit(slot, queryIndex, hitIndex int32, worldGen uint16) (RecQueryHit, bool) {
	e, dr := b3wasmDR()
	if dr.playerGetFrameQueryHit.Invoke(int(slot), int(queryIndex), int(hitIndex)).Int() == 0 {
		return RecQueryHit{}, false
	}
	js.CopyBytesToGo(wasmDRBuf[:48], e.memView(dr.drPtr, 48))
	return RecQueryHit{
		Shape:    makeShape(drGetU64(0), worldGen),
		Point:    Pos{X: PosScalar(drGetF64(8)), Y: PosScalar(drGetF64(16)), Z: PosScalar(drGetF64(24))},
		Normal:   Vec3{X: drGetF32(32), Y: drGetF32(36), Z: drGetF32(40)},
		Fraction: drGetF32(44),
	}, true
}

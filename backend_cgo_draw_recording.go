//go:build cgo && !js

package box3d

import (
	"unsafe"

	"nimbleterminal.dev/box3d-go/internal/box3dc"
)

func toCDebugDrawOpts(draw *DebugDraw) box3dc.DebugDrawOpts {
	cbMask, optBits := packDebugDrawMasks(draw)
	anchorA := int32(0)
	if draw.DrawAnchorA {
		anchorA = 1
	}
	return box3dc.DebugDrawOpts{
		DrawingBounds: *(*box3dc.AABB)(unsafe.Pointer(&draw.DrawingBounds)),
		ForceScale:    draw.ForceScale,
		JointScale:    draw.JointScale,
		CbMask:        cbMask,
		OptionBits:    optBits,
		DrawAnchorA:   anchorA,
	}
}

func backendGetGraphColor(index int32) uint32 {
	return box3dc.GetGraphColor(index)
}

func backendWorldDraw(packedWorld uint32, callSlot int32, draw *DebugDraw, maskBits uint64) bool {
	return box3dc.WorldDraw(packedWorld, callSlot, toCDebugDrawOpts(draw), maskBits)
}

func backendRecordingCreateAt(slot, byteCapacity int32) bool {
	return box3dc.RecordingCreateAt(slot, byteCapacity)
}

func backendRecordingLoadBytesAt(slot int32, data []byte) bool {
	return box3dc.RecordingLoadBytesAt(slot, data)
}

func backendRecordingFreeAt(slot int32) {
	box3dc.RecordingFreeAt(slot)
}

func backendRecordingGetSize(slot int32) int32 {
	return box3dc.RecordingGetSize(slot)
}

func backendRecordingReadBytes(slot int32, dst []byte) int32 {
	return box3dc.RecordingReadBytes(slot, dst)
}

func backendWorldStartRecording(packedWorld uint32, slot int32) bool {
	return box3dc.WorldStartRecording(packedWorld, slot)
}

func backendWorldStopRecording(packedWorld uint32) bool {
	return box3dc.WorldStopRecording(packedWorld)
}

func backendValidateReplay(data []byte, workerCount int32) (bool, int32) {
	return box3dc.ValidateReplay(data, workerCount)
}

func backendRecPlayerCreateAt(slot int32, data []byte, workerCount int32) (uint32, int32) {
	return box3dc.RecPlayerCreateAt(slot, data, workerCount)
}

func backendRecPlayerFreeAt(slot int32) {
	box3dc.RecPlayerFreeAt(slot)
}

func backendRecPlayerStepFrame(slot int32) (bool, bool) {
	return box3dc.RecPlayerStepFrame(slot)
}

func backendRecPlayerSubStepFrame(slot int32) bool {
	return box3dc.RecPlayerSubStepFrame(slot)
}

func backendRecPlayerRestart(slot int32) bool {
	return box3dc.RecPlayerRestart(slot)
}

func backendRecPlayerSeekFrame(slot, targetFrame int32) bool {
	return box3dc.RecPlayerSeekFrame(slot, targetFrame)
}

func backendRecPlayerGetFrame(slot int32) int32 {
	return box3dc.RecPlayerGetFrame(slot)
}

func backendRecPlayerGetFrameCount(slot int32) int32 {
	return box3dc.RecPlayerGetFrameCount(slot)
}

func backendRecPlayerIsAtEnd(slot int32) bool {
	return box3dc.RecPlayerIsAtEnd(slot)
}

func backendRecPlayerIsAtPreStep(slot int32) bool {
	return box3dc.RecPlayerIsAtPreStep(slot)
}

func backendRecPlayerHasDiverged(slot int32) bool {
	return box3dc.RecPlayerHasDiverged(slot)
}

func backendRecPlayerGetDivergeFrame(slot int32) int32 {
	return box3dc.RecPlayerGetDivergeFrame(slot)
}

func backendRecPlayerGetInfo(slot int32) (RecPlayerInfo, bool) {
	inf, ok := box3dc.RecPlayerGetInfo(slot)
	if !ok {
		return RecPlayerInfo{}, false
	}
	return RecPlayerInfo{
		FrameCount:   int(inf.FrameCount),
		WorkerCount:  int(inf.WorkerCount),
		TimeStep:     inf.TimeStep,
		SubStepCount: int(inf.SubStepCount),
		LengthScale:  inf.LengthScale,
		Bounds:       *(*AABB)(unsafe.Pointer(&inf.Bounds)),
	}, true
}

func backendRecPlayerSetWorkerCount(slot, count int32) bool {
	return box3dc.RecPlayerSetWorkerCount(slot, count)
}

func backendRecPlayerSetKeyframePolicy(slot int32, budgetBytes uint64, minIntervalFrames int32) bool {
	return box3dc.RecPlayerSetKeyframePolicy(slot, budgetBytes, minIntervalFrames)
}

func backendRecPlayerGetKeyframeBudget(slot int32) uint64 {
	return box3dc.RecPlayerGetKeyframeBudget(slot)
}

func backendRecPlayerGetKeyframeMinInterval(slot int32) int32 {
	return box3dc.RecPlayerGetKeyframeMinInterval(slot)
}

func backendRecPlayerGetKeyframeInterval(slot int32) int32 {
	return box3dc.RecPlayerGetKeyframeInterval(slot)
}

func backendRecPlayerGetKeyframeBytes(slot int32) uint64 {
	return box3dc.RecPlayerGetKeyframeBytes(slot)
}

func backendRecPlayerGetBodyCount(slot int32) int32 {
	return box3dc.RecPlayerGetBodyCount(slot)
}

func backendRecPlayerGetBodyID(slot, index int32) uint64 {
	return box3dc.RecPlayerGetBodyID(slot, index)
}

func backendRecPlayerSetDebugShapeCallbacks(slot int32, hasCallbacks bool) (uint32, bool) {
	return box3dc.RecPlayerSetDebugShapeCallbacks(slot, hasCallbacks)
}

func backendRecPlayerDrawFrameQueries(slot, callSlot int32, draw *DebugDraw, queryIndex, selectedIndex int32) bool {
	return box3dc.RecPlayerDrawFrameQueries(slot, callSlot, toCDebugDrawOpts(draw), queryIndex, selectedIndex)
}

func backendRecPlayerGetFrameQueryCount(slot int32) int32 {
	return box3dc.RecPlayerGetFrameQueryCount(slot)
}

func backendRecPlayerGetFrameQuery(slot, index int32) (RecQueryInfo, bool) {
	q, ok := box3dc.RecPlayerGetFrameQuery(slot, index)
	if !ok {
		return RecQueryInfo{}, false
	}
	name := cBytesToString(q.Name[:])
	return RecQueryInfo{
		Type: RecQueryType(q.Type),
		Filter: QueryFilter{
			CategoryBits: q.CategoryBits,
			MaskBits:     q.MaskBits,
			ID:           q.FilterID,
			Name:         name,
		},
		AABB:        *(*AABB)(unsafe.Pointer(&q.AABB)),
		Origin:      Pos{X: PosScalar(q.OriginX), Y: PosScalar(q.OriginY), Z: PosScalar(q.OriginZ)},
		Translation: Vec3{X: q.Translation.X, Y: q.Translation.Y, Z: q.Translation.Z},
		HitCount:    int(q.HitCount),
		Key:         q.Key,
		ID:          q.ID,
		Name:        name,
	}, true
}

func backendRecPlayerGetFrameQueryHit(slot, queryIndex, hitIndex int32, worldGen uint16) (RecQueryHit, bool) {
	h, ok := box3dc.RecPlayerGetFrameQueryHit(slot, queryIndex, hitIndex)
	if !ok {
		return RecQueryHit{}, false
	}
	return RecQueryHit{
		Shape:    makeShape(h.PackedShapeID, worldGen),
		Point:    Pos{X: PosScalar(h.PointX), Y: PosScalar(h.PointY), Z: PosScalar(h.PointZ)},
		Normal:   Vec3{X: h.Normal.X, Y: h.Normal.Y, Z: h.Normal.Z},
		Fraction: h.Fraction,
	}, true
}

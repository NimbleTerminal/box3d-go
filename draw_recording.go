package box3d

import (
	"encoding/binary"
	"math"
	"os"
	"sync"
	"sync/atomic"
)

const (
	maxRecordingSlots = 256
	maxRecPlayerSlots = MaxWorlds
)

func init() {
	registerHostCallbackDispatcher(dispatchDrawRecordingCallback)
}

func dispatchDrawRecordingCallback(kind, ctxOrWorld0 int32, buf []byte) (int32, bool) {
	switch kind {
	case cbDrawShape:
		if len(buf) < 52 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawShape == nil {
			return 0, true
		}
		userShape := loadDebugShapeObject(cbReadU64(buf, 0))
		xf := Transform{
			P: Pos{X: PosScalar(cbReadF64(buf, 8)), Y: PosScalar(cbReadF64(buf, 16)), Z: PosScalar(cbReadF64(buf, 24))},
			Q: Quat{X: cbReadF32(buf, 32), Y: cbReadF32(buf, 36), Z: cbReadF32(buf, 40), W: cbReadF32(buf, 44)},
		}
		color := HexColor(cbReadU32(buf, 48))
		d.DrawShape(userShape, xf, color)
		return 0, true

	case cbDrawSegment:
		if len(buf) < 52 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawSegment == nil {
			return 0, true
		}
		p1 := Pos{X: PosScalar(cbReadF64(buf, 0)), Y: PosScalar(cbReadF64(buf, 8)), Z: PosScalar(cbReadF64(buf, 16))}
		p2 := Pos{X: PosScalar(cbReadF64(buf, 24)), Y: PosScalar(cbReadF64(buf, 32)), Z: PosScalar(cbReadF64(buf, 40))}
		d.DrawSegment(p1, p2, HexColor(cbReadU32(buf, 48)))
		return 0, true

	case cbDrawTransform:
		if len(buf) < 40 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawTransform == nil {
			return 0, true
		}
		xf := Transform{
			P: Pos{X: PosScalar(cbReadF64(buf, 0)), Y: PosScalar(cbReadF64(buf, 8)), Z: PosScalar(cbReadF64(buf, 16))},
			Q: Quat{X: cbReadF32(buf, 24), Y: cbReadF32(buf, 28), Z: cbReadF32(buf, 32), W: cbReadF32(buf, 36)},
		}
		d.DrawTransform(xf)
		return 0, true

	case cbDrawPoint:
		if len(buf) < 32 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawPoint == nil {
			return 0, true
		}
		p := Pos{X: PosScalar(cbReadF64(buf, 0)), Y: PosScalar(cbReadF64(buf, 8)), Z: PosScalar(cbReadF64(buf, 16))}
		d.DrawPoint(p, cbReadF32(buf, 24), HexColor(cbReadU32(buf, 28)))
		return 0, true

	case cbDrawSphere:
		if len(buf) < 36 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawSphere == nil {
			return 0, true
		}
		p := Pos{X: PosScalar(cbReadF64(buf, 0)), Y: PosScalar(cbReadF64(buf, 8)), Z: PosScalar(cbReadF64(buf, 16))}
		d.DrawSphere(p, cbReadF32(buf, 24), HexColor(cbReadU32(buf, 28)), cbReadF32(buf, 32))
		return 0, true

	case cbDrawCapsule:
		if len(buf) < 60 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawCapsule == nil {
			return 0, true
		}
		p1 := Pos{X: PosScalar(cbReadF64(buf, 0)), Y: PosScalar(cbReadF64(buf, 8)), Z: PosScalar(cbReadF64(buf, 16))}
		p2 := Pos{X: PosScalar(cbReadF64(buf, 24)), Y: PosScalar(cbReadF64(buf, 32)), Z: PosScalar(cbReadF64(buf, 40))}
		d.DrawCapsule(p1, p2, cbReadF32(buf, 48), HexColor(cbReadU32(buf, 52)), cbReadF32(buf, 56))
		return 0, true

	case cbDrawBounds:
		if len(buf) < 28 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawBounds == nil {
			return 0, true
		}
		b := AABB{
			LowerBound: Vec3{X: cbReadF32(buf, 0), Y: cbReadF32(buf, 4), Z: cbReadF32(buf, 8)},
			UpperBound: Vec3{X: cbReadF32(buf, 12), Y: cbReadF32(buf, 16), Z: cbReadF32(buf, 20)},
		}
		d.DrawBounds(b, HexColor(cbReadU32(buf, 24)))
		return 0, true

	case cbDrawBox:
		if len(buf) < 56 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawBox == nil {
			return 0, true
		}
		ext := Vec3{X: cbReadF32(buf, 0), Y: cbReadF32(buf, 4), Z: cbReadF32(buf, 8)}
		color := HexColor(cbReadU32(buf, 12))
		xf := Transform{
			P: Pos{X: PosScalar(cbReadF64(buf, 16)), Y: PosScalar(cbReadF64(buf, 24)), Z: PosScalar(cbReadF64(buf, 32))},
			Q: Quat{X: cbReadF32(buf, 40), Y: cbReadF32(buf, 44), Z: cbReadF32(buf, 48), W: cbReadF32(buf, 52)},
		}
		d.DrawBox(ext, xf, color)
		return 0, true

	case cbDrawString:
		if len(buf) < 156 {
			return 0, true
		}
		d, ok := getCallSlot(ctxOrWorld0).(*DebugDraw)
		if !ok || d == nil || d.DrawString == nil {
			return 0, true
		}
		p := Pos{X: PosScalar(cbReadF64(buf, 0)), Y: PosScalar(cbReadF64(buf, 8)), Z: PosScalar(cbReadF64(buf, 16))}
		color := HexColor(cbReadU32(buf, 24))
		d.DrawString(p, cBytesToString(buf[28:156]), color)
		return 0, true
	}
	return 0, false
}

// ---------------------------------------------------------------------------
// Debug Draw API (box3d/box3d.h, box3d/types.h)
// ---------------------------------------------------------------------------

// GetGraphColor returns the visualization HexColor assigned to constraint graph color index
// in [0, GraphColorCount) (the last index is the overflow color; mirrors b3GetGraphColor).
func GetGraphColor(index int) (HexColor, error) {
	if index < 0 || index >= GraphColorCount {
		return 0, ErrInvalidConfig
	}
	return HexColor(backendGetGraphColor(int32(index))), nil
}

func validateDebugDraw(draw *DebugDraw) error {
	if draw == nil {
		return ErrInvalidConfig
	}
	b := draw.DrawingBounds
	if !isFiniteVec3(b.LowerBound) || !isFiniteVec3(b.UpperBound) ||
		!isFinite32(draw.ForceScale) || !isFinite32(draw.JointScale) {
		return ErrNonFinite
	}
	if b.LowerBound.X > b.UpperBound.X || b.LowerBound.Y > b.UpperBound.Y || b.LowerBound.Z > b.UpperBound.Z {
		return ErrInvalidConfig
	}
	return nil
}

func packDebugDrawMasks(draw *DebugDraw) (cbMask, optionBits uint32) {
	if draw.DrawShape != nil {
		cbMask |= 1 << 0
	}
	if draw.DrawSegment != nil {
		cbMask |= 1 << 1
	}
	if draw.DrawTransform != nil {
		cbMask |= 1 << 2
	}
	if draw.DrawPoint != nil {
		cbMask |= 1 << 3
	}
	if draw.DrawSphere != nil {
		cbMask |= 1 << 4
	}
	if draw.DrawCapsule != nil {
		cbMask |= 1 << 5
	}
	if draw.DrawBounds != nil {
		cbMask |= 1 << 6
	}
	if draw.DrawBox != nil {
		cbMask |= 1 << 7
	}
	if draw.DrawString != nil {
		cbMask |= 1 << 8
	}

	if draw.DrawShapes {
		optionBits |= 1 << 0
	}
	if draw.DrawJoints {
		optionBits |= 1 << 1
	}
	if draw.DrawJointExtras {
		optionBits |= 1 << 2
	}
	if draw.DrawAABBs {
		optionBits |= 1 << 3
	}
	if draw.DrawMass {
		optionBits |= 1 << 4
	}
	if draw.DrawBodyNames {
		optionBits |= 1 << 5
	}
	if draw.DrawContacts {
		optionBits |= 1 << 6
	}
	if draw.DrawGraphColors {
		optionBits |= 1 << 7
	}
	if draw.DrawContactFeatures {
		optionBits |= 1 << 8
	}
	if draw.DrawContactNormals {
		optionBits |= 1 << 9
	}
	if draw.DrawContactForces {
		optionBits |= 1 << 10
	}
	if draw.DrawSleep {
		optionBits |= 1 << 11
	}
	if draw.DrawIslands {
		optionBits |= 1 << 12
	}
	return cbMask, optionBits
}

// Draw renders a debug view of w through the callbacks and options configured on draw,
// filtering shapes by maskBits (typically AllMaskBits; mirrors b3World_Draw).
func (w World) Draw(draw *DebugDraw, maskBits uint64) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	w0 := w.index1 - 1
	if isWorldStepLocked(w0) {
		return ErrWorldLocked
	}
	if err := validateDebugDraw(draw); err != nil {
		return err
	}
	slot := allocCallSlot(draw)
	defer freeCallSlot(slot)

	beginWorldQuery(w0)
	defer endWorldQuery(w0)

	if !backendWorldDraw(w.Store(), slot, draw, maskBits) {
		return ErrInvalidWorld
	}
	return nil
}

// ---------------------------------------------------------------------------
// Deterministic Recording & Replay (box3d/box3d.h)
// ---------------------------------------------------------------------------

var playerOwnedWorlds [MaxWorlds]atomic.Bool

func isPlayerOwnedWorld(w0 uint16) bool {
	return int(w0) < MaxWorlds && playerOwnedWorlds[w0].Load()
}

// Recording is an opaque, pointer-free by-value handle to an in-memory deterministic simulation
// recording stream (mirrors b3Recording). Call Recording.Destroy when no longer needed.
type Recording struct {
	index1     uint32
	generation uint32
}

// IsZero reports whether r is the zero (null) handle.
func (r Recording) IsZero() bool { return r.index1 == 0 }

// Store packs r into a uint64 value.
func (r Recording) Store() uint64 { return (uint64(r.index1) << 32) | uint64(r.generation) }

// LoadRecording unpacks a uint64 created by Recording.Store.
func LoadRecording(v uint64) Recording {
	return Recording{index1: uint32(v >> 32), generation: uint32(v)}
}

type recSlotState struct {
	generation     uint32
	alive          bool
	attachedWorld0 int32 // -1 when not attached to an active World
}

var (
	recMu          sync.Mutex
	recSlots       [maxRecordingSlots]recSlotState
	worldActiveRec [MaxWorlds]int32 // 1-based recording index1, or 0 if not recording
)

func detachWorldRecordingOnDestroy(w0 uint16) {
	if int(w0) >= MaxWorlds {
		return
	}
	recMu.Lock()
	idx1 := worldActiveRec[w0]
	if idx1 > 0 && int(idx1) <= maxRecordingSlots {
		worldActiveRec[w0] = 0
		recSlots[idx1-1].attachedWorld0 = -1
	}
	recMu.Unlock()
}

func allocRecSlotLocked() (int32, uint32, bool) {
	for i := int32(0); i < maxRecordingSlots; i++ {
		if !recSlots[i].alive {
			recSlots[i].generation++
			if recSlots[i].generation == 0 {
				recSlots[i].generation = 1
			}
			recSlots[i].alive = true
			recSlots[i].attachedWorld0 = -1
			return i, recSlots[i].generation, true
		}
	}
	return -1, 0, false
}

func checkRecSlotLocked(r Recording) (int32, bool) {
	if r.index1 == 0 || r.index1 > maxRecordingSlots {
		return -1, false
	}
	idx0 := int32(r.index1 - 1)
	s := &recSlots[idx0]
	if !s.alive || s.generation != r.generation {
		return -1, false
	}
	return idx0, true
}

func prevalidateRecHeaderGo(data []byte) error {
	if len(data) < 48 {
		return ErrInvalidConfig
	}
	magic := binary.LittleEndian.Uint32(data[0:4])
	if magic != 0x43523342 { // 'B3RC'
		return ErrInvalidConfig
	}
	ls := math.Float32frombits(binary.LittleEndian.Uint32(data[12:16]))
	if !isFinite32(ls) {
		return ErrNonFinite
	}
	if ls < 0 || ls > 1.0e6 {
		return ErrInvalidConfig
	}
	return nil
}

// NewRecording creates an in-memory recording buffer with optional initial byteCapacity (>= 0; mirrors b3CreateRecording).
func NewRecording(byteCapacity int) (Recording, error) {
	if byteCapacity < 0 || byteCapacity > (1<<30) {
		return Recording{}, ErrInvalidConfig
	}
	recMu.Lock()
	defer recMu.Unlock()

	slot, gen, ok := allocRecSlotLocked()
	if !ok {
		return Recording{}, ErrInvalidConfig
	}
	if !backendRecordingCreateAt(slot, int32(byteCapacity)) {
		recSlots[slot].alive = false
		return Recording{}, ErrInvalidConfig
	}
	return Recording{index1: uint32(slot + 1), generation: gen}, nil
}

// LoadRecordingFromBytes loads a finalized Box3D recording blob ('B3RC') into a new Recording.
func LoadRecordingFromBytes(data []byte) (Recording, error) {
	if err := prevalidateRecHeaderGo(data); err != nil {
		return Recording{}, err
	}
	if len(data) > (1 << 30) {
		return Recording{}, ErrInvalidConfig
	}
	recMu.Lock()
	defer recMu.Unlock()

	slot, gen, ok := allocRecSlotLocked()
	if !ok {
		return Recording{}, ErrInvalidConfig
	}
	if !backendRecordingLoadBytesAt(slot, data) {
		recSlots[slot].alive = false
		return Recording{}, ErrInvalidConfig
	}
	return Recording{index1: uint32(slot + 1), generation: gen}, nil
}

// LoadRecordingFromFile reads a finalized Box3D recording file from path (mirrors b3LoadRecordingFromFile).
func LoadRecordingFromFile(path string) (Recording, error) {
	if path == "" {
		return Recording{}, ErrInvalidConfig
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Recording{}, err
	}
	return LoadRecordingFromBytes(data)
}

// IsValid reports whether r refers to a live Recording handle.
func (r Recording) IsValid() bool {
	recMu.Lock()
	_, ok := checkRecSlotLocked(r)
	recMu.Unlock()
	return ok
}

// Destroy releases r's native recording buffer (b3DestroyRecording).
// If r is currently attached to an active World via World.StartRecording, Destroy returns ErrInvalidConfig
// (call World.StopRecording first).
func (r Recording) Destroy() error {
	recMu.Lock()
	defer recMu.Unlock()

	slot, ok := checkRecSlotLocked(r)
	if !ok {
		return ErrInvalidRecording
	}
	if recSlots[slot].attachedWorld0 >= 0 {
		return ErrInvalidConfig
	}
	backendRecordingFreeAt(slot)
	recSlots[slot].alive = false
	return nil
}

// Size returns the current serialized byte length of r (b3Recording_GetSize).
func (r Recording) Size() (int, error) {
	recMu.Lock()
	defer recMu.Unlock()

	slot, ok := checkRecSlotLocked(r)
	if !ok {
		return 0, ErrInvalidRecording
	}
	sz := backendRecordingGetSize(slot)
	if sz < 0 {
		return 0, ErrInvalidRecording
	}
	return int(sz), nil
}

// Bytes returns a copy of r's recorded byte stream (b3Recording_GetData / b3Recording_GetSize).
// Call World.StopRecording before replaying or saving to ensure the trailing geometry registry is finalized.
func (r Recording) Bytes() ([]byte, error) {
	recMu.Lock()
	defer recMu.Unlock()

	slot, ok := checkRecSlotLocked(r)
	if !ok {
		return nil, ErrInvalidRecording
	}
	sz := backendRecordingGetSize(slot)
	if sz < 0 {
		return nil, ErrInvalidRecording
	}
	if sz == 0 {
		return nil, nil
	}
	out := make([]byte, sz)
	got := backendRecordingReadBytes(slot, out)
	if got < 0 {
		return nil, ErrInvalidRecording
	}
	return out[:got], nil
}

// SaveToFile writes r's recorded byte stream to path (mirrors b3SaveRecordingToFile).
func (r Recording) SaveToFile(path string) error {
	if path == "" {
		return ErrInvalidConfig
	}
	data, err := r.Bytes()
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// StartRecording begins capturing w's state snapshot and subsequent step/mutation/query operations
// into rec (mirrors b3World_StartRecording). Returns ErrInvalidConfig if w is already recording or
// rec is already attached to a world.
func (w World) StartRecording(rec Recording) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	w0 := w.index1 - 1
	if isWorldMutationLocked(w0) {
		return ErrWorldLocked
	}
	recMu.Lock()
	defer recMu.Unlock()

	slot, ok := checkRecSlotLocked(rec)
	if !ok {
		return ErrInvalidRecording
	}
	if worldActiveRec[w0] != 0 || recSlots[slot].attachedWorld0 >= 0 {
		return ErrInvalidConfig
	}
	if !backendWorldStartRecording(w.Store(), slot) {
		return ErrInvalidWorld
	}
	worldActiveRec[w0] = int32(rec.index1)
	recSlots[slot].attachedWorld0 = int32(w0)
	return nil
}

// StopRecording finalizes and detaches any active recording on w (mirrors b3World_StopRecording).
func (w World) StopRecording() error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	w0 := w.index1 - 1
	if isWorldMutationLocked(w0) {
		return ErrWorldLocked
	}
	recMu.Lock()
	defer recMu.Unlock()

	if !backendWorldStopRecording(w.Store()) {
		return ErrInvalidWorld
	}
	idx1 := worldActiveRec[w0]
	if idx1 > 0 && int(idx1) <= maxRecordingSlots {
		worldActiveRec[w0] = 0
		recSlots[idx1-1].attachedWorld0 = -1
	}
	return nil
}

// ValidateReplay replays data end-to-end in an isolated replay world using workerCount threads and
// reports whether every step reproduced its recorded FNV-1a state hash without divergence (mirrors b3ValidateReplay).
func ValidateReplay(data []byte, workerCount int) (bool, error) {
	if err := prevalidateRecHeaderGo(data); err != nil {
		return false, err
	}
	if workerCount < 0 || workerCount > MaxWorkers || len(data) > (1<<30) {
		return false, ErrInvalidConfig
	}
	wc := workerCount
	if wc == 0 {
		wc = 1
	}

	worldMu.Lock()
	defer worldMu.Unlock()

	if peekFreeWorld0Locked() < 0 {
		return false, ErrWorldLimitReached
	}
	ok, st := backendValidateReplay(data, int32(wc))
	setCurrentLengthUnits(backendGetLengthUnitsPerMeter())
	if st != 0 {
		return false, ErrInvalidConfig
	}
	return ok, nil
}

// ---------------------------------------------------------------------------
// RecPlayer Interactive Replay API (box3d/box3d.h)
// ---------------------------------------------------------------------------

// RecPlayer is an opaque, pointer-free by-value handle to an interactive deterministic replay player
// (mirrors b3RecPlayer). Call RecPlayer.Destroy when finished.
type RecPlayer struct {
	index1     uint32
	generation uint32
}

// IsZero reports whether p is the zero (null) handle.
func (p RecPlayer) IsZero() bool { return p.index1 == 0 }

// Store packs p into a uint64 value.
func (p RecPlayer) Store() uint64 { return (uint64(p.index1) << 32) | uint64(p.generation) }

// LoadRecPlayer unpacks a uint64 created by RecPlayer.Store.
func LoadRecPlayer(v uint64) RecPlayer {
	return RecPlayer{index1: uint32(v >> 32), generation: uint32(v)}
}

// RecPlayerInfo summarizes metadata scanned from a recording loaded in a RecPlayer (mirrors b3RecPlayerInfo).
type RecPlayerInfo struct {
	FrameCount   int
	WorkerCount  int
	TimeStep     float32
	SubStepCount int
	LengthScale  float32
	Bounds       AABB
}

// RecQueryType identifies the kind of spatial query recorded in a replay frame (mirrors b3RecQueryType).
type RecQueryType int32

const (
	RecQueryOverlapAABB    RecQueryType = 0
	RecQueryOverlapShape   RecQueryType = 1
	RecQueryCastRay        RecQueryType = 2
	RecQueryCastShape      RecQueryType = 3
	RecQueryCastRayClosest RecQueryType = 4
	RecQueryCastMover      RecQueryType = 5
	RecQueryCollideMover   RecQueryType = 6
)

// RecQueryInfo describes a spatial query captured during the most recently stepped replay frame (mirrors b3RecQueryInfo).
type RecQueryInfo struct {
	Type        RecQueryType
	Filter      QueryFilter
	AABB        AABB
	Origin      Pos
	Translation Vec3
	HitCount    int
	Key         uint64
	ID          uint64
	Name        string
}

// RecQueryHit describes one hit recorded for a spatial query in the current replay frame (mirrors b3RecQueryHit).
type RecQueryHit struct {
	Shape    Shape
	Point    Pos
	Normal   Vec3
	Fraction float32
}

type playerSlotState struct {
	generation uint32
	alive      bool
	world      World
}

var (
	playerMu    sync.Mutex
	playerSlots [maxRecPlayerSlots]playerSlotState
)

func allocPlayerSlotLocked() (int32, uint32, bool) {
	for i := int32(0); i < maxRecPlayerSlots; i++ {
		if !playerSlots[i].alive {
			playerSlots[i].generation++
			if playerSlots[i].generation == 0 {
				playerSlots[i].generation = 1
			}
			playerSlots[i].alive = true
			playerSlots[i].world = World{}
			return i, playerSlots[i].generation, true
		}
	}
	return -1, 0, false
}

func checkPlayerSlotLocked(p RecPlayer) (int32, *playerSlotState, bool) {
	if p.index1 == 0 || p.index1 > maxRecPlayerSlots {
		return -1, nil, false
	}
	idx0 := int32(p.index1 - 1)
	s := &playerSlots[idx0]
	if !s.alive || s.generation != p.generation {
		return -1, nil, false
	}
	return idx0, s, true
}

// NewRecPlayer creates an interactive replay player from finalized recording bytes (mirrors b3CreatePlayer).
// Note: while alive, RecPlayer applies the recording's lengthScale to Box3D's global LengthUnitsPerMeter and
// restores the previous value on RecPlayer.Destroy.
func NewRecPlayer(data []byte, workerCount int) (RecPlayer, error) {
	if err := prevalidateRecHeaderGo(data); err != nil {
		return RecPlayer{}, err
	}
	if workerCount < 0 || workerCount > MaxWorkers || len(data) > (1<<30) {
		return RecPlayer{}, ErrInvalidConfig
	}
	wc := workerCount
	if wc == 0 {
		wc = 1
	}

	worldMu.Lock()
	defer worldMu.Unlock()

	if peekFreeWorld0Locked() < 0 {
		return RecPlayer{}, ErrWorldLimitReached
	}

	playerMu.Lock()
	defer playerMu.Unlock()

	slot, gen, ok := allocPlayerSlotLocked()
	if !ok {
		return RecPlayer{}, ErrWorldLimitReached
	}
	packedWid, st := backendRecPlayerCreateAt(slot, data, int32(wc))
	setCurrentLengthUnits(backendGetLengthUnitsPerMeter())
	if st != 0 || packedWid == 0 {
		playerSlots[slot].alive = false
		return RecPlayer{}, ErrInvalidConfig
	}
	w := LoadWorld(packedWid)
	registerLiveWorld(w)
	playerOwnedWorlds[w.index1-1].Store(true)
	playerSlots[slot].world = w
	return RecPlayer{index1: uint32(slot + 1), generation: gen}, nil
}

// IsValid reports whether p refers to a live RecPlayer handle.
func (p RecPlayer) IsValid() bool {
	playerMu.Lock()
	_, _, ok := checkPlayerSlotLocked(p)
	playerMu.Unlock()
	return ok
}

// Destroy releases p and its internal replay World, restoring Box3D's previous LengthUnitsPerMeter
// (mirrors b3DestroyPlayer).
func (p RecPlayer) Destroy() error {
	worldMu.Lock()
	defer worldMu.Unlock()

	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return ErrInvalidRecPlayer
	}
	w := st.world
	if !w.IsZero() && isWorldMutationLocked(w.index1-1) {
		return ErrWorldLocked
	}
	backendRecPlayerFreeAt(slot)
	if !w.IsZero() {
		w0 := w.index1 - 1
		playerOwnedWorlds[w0].Store(false)
		unregisterLiveWorld(w)
		clearWorldStateOnDestroy(w0)
	}
	st.alive = false
	st.world = World{}
	setCurrentLengthUnits(backendGetLengthUnitsPerMeter())
	return nil
}

// StepFrame advances p by one recorded simulation frame and reports whether a frame was stepped
// (returns false when already at the end of the recording; mirrors b3RecPlayer_StepFrame).
func (p RecPlayer) StepFrame() (bool, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return false, ErrInvalidRecPlayer
	}
	if !st.world.IsZero() && isWorldMutationLocked(st.world.index1-1) {
		return false, ErrWorldLocked
	}
	stepped, callOK := backendRecPlayerStepFrame(slot)
	if !callOK {
		return false, ErrInvalidRecPlayer
	}
	return stepped, nil
}

// SubStepFrame advances p like StepFrame, but pauses before the frame's world step whenever the
// frame created a body, so the new bodies can be drawn at their creation pose. RecPlayer.IsAtPreStep
// then reports true, and the next SubStepFrame (or StepFrame) call runs the step. A frame that
// creates no body is stepped in one call (mirrors b3RecPlayer_SubStepFrame).
func (p RecPlayer) SubStepFrame() error {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return ErrInvalidRecPlayer
	}
	if !st.world.IsZero() && isWorldMutationLocked(st.world.index1-1) {
		return ErrWorldLocked
	}
	if !backendRecPlayerSubStepFrame(slot) {
		return ErrInvalidRecPlayer
	}
	return nil
}

// Restart rewinds p in-place back to frame 0 (mirrors b3RecPlayer_Restart).
func (p RecPlayer) Restart() error {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return ErrInvalidRecPlayer
	}
	if !st.world.IsZero() && isWorldMutationLocked(st.world.index1-1) {
		return ErrWorldLocked
	}
	if !backendRecPlayerRestart(slot) {
		return ErrInvalidRecPlayer
	}
	return nil
}

// SeekFrame scrubs p forward or backward (via cached keyframes or frame-0 restore) to targetFrame
// (mirrors b3RecPlayer_SeekFrame).
func (p RecPlayer) SeekFrame(targetFrame int) error {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return ErrInvalidRecPlayer
	}
	if !st.world.IsZero() && isWorldMutationLocked(st.world.index1-1) {
		return ErrWorldLocked
	}
	if !backendRecPlayerSeekFrame(slot, int32(targetFrame)) {
		return ErrInvalidRecPlayer
	}
	return nil
}

// World returns p's live replay World handle for inspection and DebugDraw rendering (mirrors b3RecPlayer_GetWorldId).
// Do not call World.Destroy on the returned handle; call RecPlayer.Destroy instead.
func (p RecPlayer) World() (World, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	_, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return World{}, ErrInvalidRecPlayer
	}
	return st.world, nil
}

// Frame returns p's current frame index (0 before the first StepFrame; mirrors b3RecPlayer_GetFrame).
func (p RecPlayer) Frame() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return 0, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetFrame(slot)), nil
}

// FrameCount returns the total number of Step frames in p's recording (mirrors b3RecPlayer_GetFrameCount).
func (p RecPlayer) FrameCount() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return 0, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetFrameCount(slot)), nil
}

// IsAtEnd reports whether p has reached the end of the recording (mirrors b3RecPlayer_IsAtEnd).
func (p RecPlayer) IsAtEnd() (bool, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return false, ErrInvalidRecPlayer
	}
	return backendRecPlayerIsAtEnd(slot), nil
}

// IsAtPreStep reports whether p is paused by SubStepFrame between a frame's body creation and its
// world step (mirrors b3RecPlayer_IsAtPreStep).
func (p RecPlayer) IsAtPreStep() (bool, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return false, ErrInvalidRecPlayer
	}
	return backendRecPlayerIsAtPreStep(slot), nil
}

// HasDiverged reports whether any stepped frame's post-step world state hash differed from the recording
// (mirrors b3RecPlayer_HasDiverged).
func (p RecPlayer) HasDiverged() (bool, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return false, ErrInvalidRecPlayer
	}
	return backendRecPlayerHasDiverged(slot), nil
}

// DivergeFrame returns the 1-based frame index where state divergence was first detected, or -1 if none
// (mirrors b3RecPlayer_GetDivergeFrame).
func (p RecPlayer) DivergeFrame() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return -1, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetDivergeFrame(slot)), nil
}

// Info returns metadata scanned from p's recording (mirrors b3RecPlayer_GetInfo).
func (p RecPlayer) Info() (RecPlayerInfo, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return RecPlayerInfo{}, ErrInvalidRecPlayer
	}
	inf, callOK := backendRecPlayerGetInfo(slot)
	if !callOK {
		return RecPlayerInfo{}, ErrInvalidRecPlayer
	}
	return inf, nil
}

// SetWorkerCount updates the worker thread count used for subsequent replay steps (clamped to [1, MaxWorkers];
// mirrors b3RecPlayer_SetWorkerCount).
func (p RecPlayer) SetWorkerCount(count int) error {
	if count < 0 || count > MaxWorkers {
		return ErrInvalidConfig
	}
	if count == 0 {
		count = 1
	}
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return ErrInvalidRecPlayer
	}
	if !st.world.IsZero() && isWorldMutationLocked(st.world.index1-1) {
		return ErrWorldLocked
	}
	if !backendRecPlayerSetWorkerCount(slot, int32(count)) {
		return ErrInvalidRecPlayer
	}
	return nil
}

// SetKeyframePolicy configures the memory budget (bytes) and minimum frame interval for seek keyframes,
// clearing previously cached keyframes (mirrors b3RecPlayer_SetKeyframePolicy).
func (p RecPlayer) SetKeyframePolicy(budgetBytes int, minIntervalFrames int) error {
	if budgetBytes < 0 || minIntervalFrames < 0 {
		return ErrInvalidConfig
	}
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return ErrInvalidRecPlayer
	}
	if !backendRecPlayerSetKeyframePolicy(slot, uint64(budgetBytes), int32(minIntervalFrames)) {
		return ErrInvalidRecPlayer
	}
	return nil
}

// KeyframeBudget returns p's keyframe ring memory budget in bytes (b3RecPlayer_GetKeyframeBudget).
func (p RecPlayer) KeyframeBudget() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return 0, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetKeyframeBudget(slot)), nil
}

// KeyframeMinInterval returns p's minimum keyframe capture interval in frames (b3RecPlayer_GetKeyframeMinInterval).
func (p RecPlayer) KeyframeMinInterval() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return 0, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetKeyframeMinInterval(slot)), nil
}

// KeyframeInterval returns p's effective adaptive keyframe interval in frames (b3RecPlayer_GetKeyframeInterval).
func (p RecPlayer) KeyframeInterval() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return 0, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetKeyframeInterval(slot)), nil
}

// KeyframeBytes returns the total bytes currently occupied by p's cached keyframes (b3RecPlayer_GetKeyframeBytes).
func (p RecPlayer) KeyframeBytes() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return 0, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetKeyframeBytes(slot)), nil
}

// BodyCount returns the number of live bodies tracked in p's replay world at the current frame (b3RecPlayer_GetBodyCount).
func (p RecPlayer) BodyCount() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return 0, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetBodyCount(slot)), nil
}

// Body returns the live Body at index in [0, BodyCount) in p's replay world (b3RecPlayer_GetBodyId).
func (p RecPlayer) Body(index int) (Body, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return Body{}, ErrInvalidRecPlayer
	}
	cnt := int(backendRecPlayerGetBodyCount(slot))
	if index < 0 || index >= cnt {
		return Body{}, ErrInvalidConfig
	}
	packed := backendRecPlayerGetBodyID(slot, int32(index))
	if packed == 0 {
		return Body{}, ErrInvalidBody
	}
	return makeBody(packed, st.world.generation), nil
}

// Bodies returns all live Body handles tracked by p at the current frame.
func (p RecPlayer) Bodies() ([]Body, error) {
	return p.AppendBodies(nil)
}

// AppendBodies appends all live Body handles tracked by p at the current frame onto dst.
func (p RecPlayer) AppendBodies(dst []Body) ([]Body, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return nil, ErrInvalidRecPlayer
	}
	cnt := int(backendRecPlayerGetBodyCount(slot))
	for i := 0; i < cnt; i++ {
		if packed := backendRecPlayerGetBodyID(slot, int32(i)); packed != 0 {
			dst = append(dst, makeBody(packed, st.world.generation))
		}
	}
	return dst, nil
}

// SetDebugShapeCallbacks installs or clears debug-shape lifecycle callbacks on p, rebuilding p's replay
// World at frame 0 so subsequent World.Draw calls invoke create/destroy (mirrors b3RecPlayer_SetDebugShapeCallbacks).
// Note: p.World() returns a new World handle generation after this call.
func (p RecPlayer) SetDebugShapeCallbacks(create CreateDebugShapeCallback, destroy DestroyDebugShapeCallback) error {
	worldMu.Lock()
	defer worldMu.Unlock()

	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return ErrInvalidRecPlayer
	}
	oldW := st.world
	if !oldW.IsZero() && isWorldMutationLocked(oldW.index1-1) {
		return ErrWorldLocked
	}
	hasCb := create != nil || destroy != nil
	newPackedWid, callOK := backendRecPlayerSetDebugShapeCallbacks(slot, hasCb)
	if !callOK || newPackedWid == 0 {
		return ErrInvalidRecPlayer
	}
	if !oldW.IsZero() {
		oldW0 := oldW.index1 - 1
		playerOwnedWorlds[oldW0].Store(false)
		unregisterLiveWorld(oldW)
		clearWorldStateOnDestroy(oldW0)
	}
	newW := LoadWorld(newPackedWid)
	registerLiveWorld(newW)
	playerOwnedWorlds[newW.index1-1].Store(true)
	if hasCb {
		updateWorldCallbacks(newW, func(cs *worldCallbackSet) {
			cs.createDebugShape = create
			cs.destroyDebugShape = destroy
		})
	}
	st.world = newW
	return nil
}

// DrawFrameQueries renders spatial queries recorded during the most recently stepped frame through draw.
// Pass queryIndex < 0 to draw all queries in the frame, and selectedIndex >= 0 to highlight and label
// one selected query (mirrors b3RecPlayer_DrawFrameQueries).
func (p RecPlayer) DrawFrameQueries(draw *DebugDraw, queryIndex, selectedIndex int) error {
	if err := validateDebugDraw(draw); err != nil {
		return err
	}
	playerMu.Lock()
	slot, st, ok := checkPlayerSlotLocked(p)
	var w World
	if ok {
		w = st.world
	}
	playerMu.Unlock()

	if !ok {
		return ErrInvalidRecPlayer
	}
	if !w.IsZero() && isWorldStepLocked(w.index1-1) {
		return ErrWorldLocked
	}

	cSlot := allocCallSlot(draw)
	defer freeCallSlot(cSlot)

	if !w.IsZero() {
		beginWorldQuery(w.index1 - 1)
		defer endWorldQuery(w.index1 - 1)
	}
	if !backendRecPlayerDrawFrameQueries(slot, cSlot, draw, int32(queryIndex), int32(selectedIndex)) {
		return ErrInvalidRecPlayer
	}
	return nil
}

// FrameQueryCount returns the number of spatial queries captured during the current replay frame
// (0 at frame 0 before stepping; mirrors b3RecPlayer_GetFrameQueryCount).
func (p RecPlayer) FrameQueryCount() (int, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return 0, ErrInvalidRecPlayer
	}
	return int(backendRecPlayerGetFrameQueryCount(slot)), nil
}

// FrameQuery returns details of recorded spatial query index in [0, FrameQueryCount) for the current frame
// (mirrors b3RecPlayer_GetFrameQuery).
func (p RecPlayer) FrameQuery(index int) (RecQueryInfo, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, _, ok := checkPlayerSlotLocked(p)
	if !ok {
		return RecQueryInfo{}, ErrInvalidRecPlayer
	}
	q, callOK := backendRecPlayerGetFrameQuery(slot, int32(index))
	if !callOK {
		return RecQueryInfo{}, ErrInvalidConfig
	}
	return q, nil
}

// FrameQueryHit returns recorded hit hitIndex in [0, FrameQuery(queryIndex).HitCount) for the current frame
// (mirrors b3RecPlayer_GetFrameQueryHit).
func (p RecPlayer) FrameQueryHit(queryIndex, hitIndex int) (RecQueryHit, error) {
	playerMu.Lock()
	defer playerMu.Unlock()

	slot, st, ok := checkPlayerSlotLocked(p)
	if !ok {
		return RecQueryHit{}, ErrInvalidRecPlayer
	}
	h, callOK := backendRecPlayerGetFrameQueryHit(slot, int32(queryIndex), int32(hitIndex), st.world.generation)
	if !callOK {
		return RecQueryHit{}, ErrInvalidConfig
	}
	return h, nil
}

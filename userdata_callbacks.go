package box3d

import (
	"encoding/binary"
	"math"
	"sync"
	"sync/atomic"
)

// Host callback kind discriminators shared with internal/box3dc/bridge.h.
const (
	cbCustomFilter      int32 = 1
	cbPreSolve          int32 = 2
	cbFriction          int32 = 3
	cbRestitution       int32 = 4
	cbAssert            int32 = 5
	cbLog               int32 = 6
	cbAlloc             int32 = 7
	cbFree              int32 = 8
	cbOverlapResult     int32 = 10
	cbCastResult        int32 = 11
	cbPlaneResult       int32 = 12
	cbMoverFilter       int32 = 13
	cbTreeQuery         int32 = 14
	cbTreeQueryClosest  int32 = 15
	cbTreeRayCast       int32 = 16
	cbTreeBoxCast       int32 = 17
	cbCompoundQuery     int32 = 18
	cbMeshQuery         int32 = 19
	cbCreateDebugShape  int32 = 20
	cbDestroyDebugShape int32 = 21
	cbDrawShape         int32 = 22
	cbDrawSegment       int32 = 23
	cbDrawTransform     int32 = 24
	cbDrawPoint         int32 = 25
	cbDrawSphere        int32 = 26
	cbDrawCapsule       int32 = 27
	cbDrawBounds        int32 = 28
	cbDrawBox           int32 = 29
	cbDrawString        int32 = 30
	cbEnqueueTask       int32 = 31
	cbFinishTask        int32 = 32
)

// CustomFilterCallback filters a candidate collision pair (both shapes have ShapeDef.EnableCustomFiltering
// when at least one has it enabled). Return true to allow collision, false to ignore (mirrors b3CustomFilterFcn).
type CustomFilterCallback func(shapeA, shapeB Shape) bool

// PreSolveCallback inspects a contact point right before solver constraint preparation (when at least one
// shape has EnablePreSolveEvents enabled). Return true to enable the contact, false to disable it for this step
// (mirrors b3PreSolveFcn). Note: invoked on worker threads during World.Step when WorkerCount > 1.
type PreSolveCallback func(shapeA, shapeB Shape, point Pos, normal Vec3) bool

// FrictionCallback mixes two surface friction values and material IDs into an effective contact friction
// coefficient (mirrors b3FrictionCallback). Note: invoked on worker threads during World.Step.
type FrictionCallback func(frictionA float32, userMaterialIDA uint64, frictionB float32, userMaterialIDB uint64) float32

// RestitutionCallback mixes two surface restitution values and material IDs into an effective bounce
// coefficient (mirrors b3RestitutionCallback). Note: invoked on worker threads during World.Step.
type RestitutionCallback func(restitutionA float32, userMaterialIDA uint64, restitutionB float32, userMaterialIDB uint64) float32

// EnqueueTaskCallback schedules a parallel Box3D step task on an external task system and returns an
// opaque handle later passed to FinishTaskCallback (mirrors b3EnqueueTaskCallback).
type EnqueueTaskCallback func(runTask func(), taskName string) any

// FinishTaskCallback waits for a task previously returned by EnqueueTaskCallback to complete
// (mirrors b3FinishTaskCallback).
type FinishTaskCallback func(userTask any)

// AssertCallback handles an internal Box3D C assertion failure; returning non-zero triggers a debug trap
// (mirrors b3AssertFcn).
type AssertCallback func(condition, fileName string, lineNumber int) int

// LogCallback receives internal Box3D diagnostic log messages (mirrors b3LogFcn).
type LogCallback func(message string)

type worldCallbackSet struct {
	worldGen          uint16
	customFilter      CustomFilterCallback
	preSolve          PreSolveCallback
	friction          FrictionCallback
	restitution       RestitutionCallback
	enqueueTask       EnqueueTaskCallback
	finishTask        FinishTaskCallback
	createDebugShape  CreateDebugShapeCallback
	destroyDebugShape DestroyDebugShapeCallback
}

var (
	worldStepDepth  [MaxWorlds]atomic.Int32
	worldQueryDepth [MaxWorlds]atomic.Int32
	// worldStaticQueryDepth counts in-flight static-only queries (World.*Static). They block
	// mutations like any query, but not World.Step, which upstream allows to run concurrently.
	worldStaticQueryDepth [MaxWorlds]atomic.Int32

	worldCallbacksMu sync.Mutex
	worldCallbacks   [MaxWorlds]atomic.Pointer[worldCallbackSet]

	globalCbMu    sync.RWMutex
	globalAssert  AssertCallback
	globalLog     LogCallback
	globalOnAlloc func(size, alignment int)
	globalOnFree  func()

	userDataMu    sync.RWMutex
	worldUserData [MaxWorlds]any
	bodyUserData  [MaxWorlds]map[uint64]any
	shapeUserData [MaxWorlds]map[uint64]any
	jointUserData [MaxWorlds]map[uint64]any

	debugShapeHandlesMu sync.RWMutex
	debugShapeNextID    atomic.Uint64
	debugShapeObjects   = make(map[uint64]any)
	taskHandlesMu       sync.Mutex
	taskNextID          atomic.Uint64
	taskHandleObjects   = make(map[uint64]any)

	callSlotsMu   sync.RWMutex
	callSlots     []any
	callSlotsFree []int32
)

func beginWorldStep(world0 uint16) {
	if int(world0) < MaxWorlds {
		worldStepDepth[world0].Add(1)
	}
}

func endWorldStep(world0 uint16) {
	if int(world0) < MaxWorlds {
		worldStepDepth[world0].Add(-1)
	}
}

func beginWorldQuery(world0 uint16) {
	if int(world0) < MaxWorlds {
		worldQueryDepth[world0].Add(1)
	}
}

func endWorldQuery(world0 uint16) {
	if int(world0) < MaxWorlds {
		worldQueryDepth[world0].Add(-1)
	}
}

func beginWorldStaticQuery(world0 uint16) {
	if int(world0) < MaxWorlds {
		worldStaticQueryDepth[world0].Add(1)
	}
}

func endWorldStaticQuery(world0 uint16) {
	if int(world0) < MaxWorlds {
		worldStaticQueryDepth[world0].Add(-1)
	}
}

func isWorldStepLocked(world0 uint16) bool {
	return int(world0) < MaxWorlds && worldStepDepth[world0].Load() > 0
}

// isWorldStepBlocked reports whether a new step may not start on the world: it is already
// stepping, or a general query is in flight. In-flight static-only queries do not block a step.
func isWorldStepBlocked(world0 uint16) bool {
	return int(world0) < MaxWorlds && (worldStepDepth[world0].Load() > 0 || worldQueryDepth[world0].Load() > 0)
}

func isWorldMutationLocked(world0 uint16) bool {
	return int(world0) < MaxWorlds &&
		(worldStepDepth[world0].Load() > 0 || worldQueryDepth[world0].Load() > 0 || worldStaticQueryDepth[world0].Load() > 0)
}

func allocCallSlot(fn any) int32 {
	callSlotsMu.Lock()
	defer callSlotsMu.Unlock()
	if n := len(callSlotsFree); n > 0 {
		id := callSlotsFree[n-1]
		callSlotsFree = callSlotsFree[:n-1]
		callSlots[id] = fn
		return id
	}
	id := int32(len(callSlots))
	callSlots = append(callSlots, fn)
	return id
}

func freeCallSlot(id int32) {
	callSlotsMu.Lock()
	if id >= 0 && int(id) < len(callSlots) {
		callSlots[id] = nil
		callSlotsFree = append(callSlotsFree, id)
	}
	callSlotsMu.Unlock()
}

func getCallSlot(id int32) any {
	callSlotsMu.RLock()
	var fn any
	if id >= 0 && int(id) < len(callSlots) {
		fn = callSlots[id]
	}
	callSlotsMu.RUnlock()
	return fn
}

func updateWorldCallbacks(w World, mutate func(cs *worldCallbackSet)) {
	w0 := int(w.index1 - 1)
	if w0 < 0 || w0 >= MaxWorlds {
		return
	}
	worldCallbacksMu.Lock()
	defer worldCallbacksMu.Unlock()
	var next worldCallbackSet
	if cur := worldCallbacks[w0].Load(); cur != nil && cur.worldGen == w.generation {
		next = *cur
	}
	next.worldGen = w.generation
	mutate(&next)
	worldCallbacks[w0].Store(&next)
}

func loadWorldCallbacks(world0 int32) (*worldCallbackSet, uint16, bool) {
	if world0 < 0 || int(world0) >= MaxWorlds {
		return nil, 0, false
	}
	lw := liveWorlds[world0].Load()
	if lw == 0 {
		return nil, 0, false
	}
	wGen := uint16(lw)
	cs := worldCallbacks[world0].Load()
	if cs == nil || cs.worldGen != wGen {
		return nil, wGen, false
	}
	return cs, wGen, true
}

func setWorldUserData(world0 uint16, v any) {
	if int(world0) >= MaxWorlds {
		return
	}
	userDataMu.Lock()
	worldUserData[world0] = v
	userDataMu.Unlock()
}

func getWorldUserData(world0 uint16) any {
	if int(world0) >= MaxWorlds {
		return nil
	}
	userDataMu.RLock()
	v := worldUserData[world0]
	userDataMu.RUnlock()
	return v
}

func setBodyUserData(world0 uint16, packed uint64, v any) {
	if int(world0) >= MaxWorlds {
		return
	}
	userDataMu.Lock()
	defer userDataMu.Unlock()
	if v == nil {
		if bodyUserData[world0] != nil {
			delete(bodyUserData[world0], packed)
		}
		return
	}
	if bodyUserData[world0] == nil {
		bodyUserData[world0] = make(map[uint64]any)
	}
	bodyUserData[world0][packed] = v
}

func getBodyUserData(world0 uint16, packed uint64) any {
	if int(world0) >= MaxWorlds {
		return nil
	}
	userDataMu.RLock()
	var v any
	if m := bodyUserData[world0]; m != nil {
		v = m[packed]
	}
	userDataMu.RUnlock()
	return v
}

func setShapeUserData(world0 uint16, packed uint64, v any) {
	if int(world0) >= MaxWorlds {
		return
	}
	userDataMu.Lock()
	defer userDataMu.Unlock()
	if v == nil {
		if shapeUserData[world0] != nil {
			delete(shapeUserData[world0], packed)
		}
		return
	}
	if shapeUserData[world0] == nil {
		shapeUserData[world0] = make(map[uint64]any)
	}
	shapeUserData[world0][packed] = v
}

func getShapeUserData(world0 uint16, packed uint64) any {
	if int(world0) >= MaxWorlds {
		return nil
	}
	userDataMu.RLock()
	var v any
	if m := shapeUserData[world0]; m != nil {
		v = m[packed]
	}
	userDataMu.RUnlock()
	return v
}

func setJointUserData(world0 uint16, packed uint64, v any) {
	if int(world0) >= MaxWorlds {
		return
	}
	userDataMu.Lock()
	defer userDataMu.Unlock()
	if v == nil {
		if jointUserData[world0] != nil {
			delete(jointUserData[world0], packed)
		}
		return
	}
	if jointUserData[world0] == nil {
		jointUserData[world0] = make(map[uint64]any)
	}
	jointUserData[world0][packed] = v
}

func getJointUserData(world0 uint16, packed uint64) any {
	if int(world0) >= MaxWorlds {
		return nil
	}
	userDataMu.RLock()
	var v any
	if m := jointUserData[world0]; m != nil {
		v = m[packed]
	}
	userDataMu.RUnlock()
	return v
}

func clearBodyStateOnDestroy(world0 uint16, bodyPacked uint64) {
	if int(world0) >= MaxWorlds {
		return
	}
	userDataMu.Lock()
	if bodyUserData[world0] != nil {
		delete(bodyUserData[world0], bodyPacked)
	}
	userDataMu.Unlock()
}

func clearShapeStateOnDestroy(world0 uint16, shapePacked uint64) {
	if int(world0) >= MaxWorlds {
		return
	}
	userDataMu.Lock()
	if shapeUserData[world0] != nil {
		delete(shapeUserData[world0], shapePacked)
	}
	userDataMu.Unlock()
}

func clearJointStateOnDestroy(world0 uint16, jointPacked uint64) {
	if int(world0) >= MaxWorlds {
		return
	}
	userDataMu.Lock()
	if jointUserData[world0] != nil {
		delete(jointUserData[world0], jointPacked)
	}
	userDataMu.Unlock()
}

func clearWorldStateOnDestroy(world0 uint16) {
	if int(world0) >= MaxWorlds {
		return
	}
	worldCallbacksMu.Lock()
	worldCallbacks[world0].Store(nil)
	worldCallbacksMu.Unlock()

	userDataMu.Lock()
	worldUserData[world0] = nil
	bodyUserData[world0] = nil
	shapeUserData[world0] = nil
	jointUserData[world0] = nil
	userDataMu.Unlock()
}

func storeDebugShapeObject(v any) uint64 {
	if v == nil {
		return 0
	}
	id := debugShapeNextID.Add(1)
	debugShapeHandlesMu.Lock()
	debugShapeObjects[id] = v
	debugShapeHandlesMu.Unlock()
	return id
}

func loadDebugShapeObject(id uint64) any {
	if id == 0 {
		return nil
	}
	debugShapeHandlesMu.RLock()
	v := debugShapeObjects[id]
	debugShapeHandlesMu.RUnlock()
	return v
}

func deleteDebugShapeObject(id uint64) any {
	if id == 0 {
		return nil
	}
	debugShapeHandlesMu.Lock()
	v := debugShapeObjects[id]
	delete(debugShapeObjects, id)
	debugShapeHandlesMu.Unlock()
	return v
}

func storeTaskObject(v any) uint64 {
	id := taskNextID.Add(1)
	taskHandlesMu.Lock()
	taskHandleObjects[id] = v
	taskHandlesMu.Unlock()
	return id
}

func deleteTaskObject(id uint64) any {
	if id == 0 {
		return nil
	}
	taskHandlesMu.Lock()
	v := taskHandleObjects[id]
	delete(taskHandleObjects, id)
	taskHandlesMu.Unlock()
	return v
}

func cbReadF32(b []byte, off int) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(b[off : off+4]))
}

func cbWriteF32(b []byte, off int, v float32) {
	binary.LittleEndian.PutUint32(b[off:off+4], math.Float32bits(v))
}

func cbReadF64(b []byte, off int) float64 {
	return math.Float64frombits(binary.LittleEndian.Uint64(b[off : off+8]))
}

func cbReadI32(b []byte, off int) int32 {
	return int32(binary.LittleEndian.Uint32(b[off : off+4]))
}

func cbReadU32(b []byte, off int) uint32 {
	return binary.LittleEndian.Uint32(b[off : off+4])
}

func cbReadU64(b []byte, off int) uint64 {
	return binary.LittleEndian.Uint64(b[off : off+8])
}

func cbWriteU64(b []byte, off int, v uint64) {
	binary.LittleEndian.PutUint64(b[off:off+8], v)
}

func cBytesToString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

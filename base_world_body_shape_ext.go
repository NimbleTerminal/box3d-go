package box3d

import "math"

// Additional upstream constants from box3d/constants.h and box3d/base.h.
const (
	// MaxShapeCastPoints is the maximum vertex count in a ShapeProxy (B3_MAX_SHAPE_CAST_POINTS).
	MaxShapeCastPoints = 64

	// MaxCompoundMeshMaterials is the maximum per-mesh material remap slots on a CompoundMeshDef (B3_MAX_COMPOUND_MESH_MATERIALS).
	MaxCompoundMeshMaterials = 4

	// DynamicTreeNull is the null proxy / node index in DynamicTree (B3_NULL_INDEX).
	DynamicTreeNull = -1

	// DefaultHashSeed is Box3D's djb2 seed for Hash (B3_DEFAULT_HASH).
	DefaultHashSeed uint32 = 5381
)

var extraHostCallbackDispatchers []func(kind, ctxOrWorld0 int32, buf []byte) (int32, bool)

func registerHostCallbackDispatcher(fn func(kind, ctxOrWorld0 int32, buf []byte) (int32, bool)) {
	extraHostCallbackDispatchers = append(extraHostCallbackDispatchers, fn)
}

func dispatchHostCallback(kind, ctxOrWorld0 int32, buf []byte) int32 {
	switch kind {
	case cbCustomFilter:
		if len(buf) < 16 {
			return 1
		}
		cs, wGen, ok := loadWorldCallbacks(ctxOrWorld0)
		if !ok || cs.customFilter == nil {
			return 1
		}
		sA := makeShape(cbReadU64(buf, 0), wGen)
		sB := makeShape(cbReadU64(buf, 8), wGen)
		if cs.customFilter(sA, sB) {
			return 1
		}
		return 0

	case cbPreSolve:
		if len(buf) < 56 {
			return 1
		}
		cs, wGen, ok := loadWorldCallbacks(ctxOrWorld0)
		if !ok || cs.preSolve == nil {
			return 1
		}
		sA := makeShape(cbReadU64(buf, 0), wGen)
		sB := makeShape(cbReadU64(buf, 8), wGen)
		pt := Pos{
			X: PosScalar(cbReadF64(buf, 16)),
			Y: PosScalar(cbReadF64(buf, 24)),
			Z: PosScalar(cbReadF64(buf, 32)),
		}
		nrm := Vec3{
			X: cbReadF32(buf, 40),
			Y: cbReadF32(buf, 44),
			Z: cbReadF32(buf, 48),
		}
		if cs.preSolve(sA, sB, pt, nrm) {
			return 1
		}
		return 0

	case cbFriction:
		if len(buf) < 32 {
			return 0
		}
		if cs, _, ok := loadWorldCallbacks(ctxOrWorld0); ok && cs.friction != nil {
			matA := cbReadU64(buf, 0)
			matB := cbReadU64(buf, 8)
			fA := cbReadF32(buf, 16)
			fB := cbReadF32(buf, 20)
			cbWriteF32(buf, 24, cs.friction(fA, matA, fB, matB))
		}
		return 0

	case cbRestitution:
		if len(buf) < 32 {
			return 0
		}
		if cs, _, ok := loadWorldCallbacks(ctxOrWorld0); ok && cs.restitution != nil {
			matA := cbReadU64(buf, 0)
			matB := cbReadU64(buf, 8)
			rA := cbReadF32(buf, 16)
			rB := cbReadF32(buf, 20)
			cbWriteF32(buf, 24, cs.restitution(rA, matA, rB, matB))
		}
		return 0

	case cbAssert:
		if len(buf) < 260 {
			return 1
		}
		line := int(cbReadI32(buf, 0))
		cond := cBytesToString(buf[4:132])
		file := cBytesToString(buf[132:260])
		globalCbMu.RLock()
		fn := globalAssert
		globalCbMu.RUnlock()
		if fn != nil {
			return int32(fn(cond, file, line))
		}
		return 1

	case cbLog:
		msg := cBytesToString(buf)
		globalCbMu.RLock()
		fn := globalLog
		globalCbMu.RUnlock()
		if fn != nil {
			fn(msg)
		}
		return 0

	case cbAlloc:
		if len(buf) < 8 {
			return 0
		}
		sz := int(cbReadI32(buf, 0))
		align := int(cbReadI32(buf, 4))
		globalCbMu.RLock()
		fn := globalOnAlloc
		globalCbMu.RUnlock()
		if fn != nil {
			fn(sz, align)
		}
		return 0

	case cbFree:
		globalCbMu.RLock()
		fn := globalOnFree
		globalCbMu.RUnlock()
		if fn != nil {
			fn()
		}
		return 0

	case cbCreateDebugShape:
		if len(buf) < 48 {
			return 0
		}
		cs, wGen, ok := loadWorldCallbacks(ctxOrWorld0)
		if !ok || cs.createDebugShape == nil {
			cbWriteU64(buf, 8, 0)
			return 0
		}
		st := ShapeType(cbReadI32(buf, 16))
		ds := DebugShape{
			Shape: makeShape(cbReadU64(buf, 0), wGen),
			Type:  st,
		}
		switch st {
		case SphereShape:
			ds.Sphere = Sphere{
				Center: Vec3{X: cbReadF32(buf, 20), Y: cbReadF32(buf, 24), Z: cbReadF32(buf, 28)},
				Radius: cbReadF32(buf, 32),
			}
		case CapsuleShape:
			ds.Capsule = Capsule{
				Center1: Vec3{X: cbReadF32(buf, 20), Y: cbReadF32(buf, 24), Z: cbReadF32(buf, 28)},
				Center2: Vec3{X: cbReadF32(buf, 32), Y: cbReadF32(buf, 36), Z: cbReadF32(buf, 40)},
				Radius:  cbReadF32(buf, 44),
			}
		case MeshShape:
			ds.MeshScale = Vec3{X: cbReadF32(buf, 20), Y: cbReadF32(buf, 24), Z: cbReadF32(buf, 28)}
		}
		obj := cs.createDebugShape(ds)
		cbWriteU64(buf, 8, storeDebugShapeObject(obj))
		return 0

	case cbDestroyDebugShape:
		if len(buf) < 8 {
			return 0
		}
		obj := deleteDebugShapeObject(cbReadU64(buf, 0))
		if cs, _, ok := loadWorldCallbacks(ctxOrWorld0); ok && cs.destroyDebugShape != nil {
			cs.destroyDebugShape(obj)
		}
		return 0

	case cbEnqueueTask:
		if len(buf) < 88 {
			return 0
		}
		fnPtr := cbReadU64(buf, 0)
		ctxPtr := cbReadU64(buf, 8)
		taskName := cBytesToString(buf[24:88])
		cs, _, ok := loadWorldCallbacks(ctxOrWorld0)
		if !ok || cs.enqueueTask == nil {
			backendRunTask(fnPtr, ctxPtr)
			cbWriteU64(buf, 16, 0)
			return 0
		}
		userTask := cs.enqueueTask(func() {
			backendRunTask(fnPtr, ctxPtr)
		}, taskName)
		var id uint64
		if userTask != nil {
			id = storeTaskObject(userTask)
		}
		cbWriteU64(buf, 16, id)
		return 0

	case cbFinishTask:
		if len(buf) < 8 {
			return 0
		}
		userTask := deleteTaskObject(cbReadU64(buf, 0))
		if cs, _, ok := loadWorldCallbacks(ctxOrWorld0); ok && cs.finishTask != nil {
			cs.finishTask(userTask)
		}
		return 0
	}

	for _, fn := range extraHostCallbackDispatchers {
		if rc, handled := fn(kind, ctxOrWorld0, buf); handled {
			return rc
		}
	}
	return 0
}

func peekFreeWorld0Locked() int32 {
	for i := 0; i < MaxWorlds; i++ {
		if liveWorlds[i].Load() == 0 {
			return int32(i)
		}
	}
	return -1
}

func initWorldStateAfterCreate(w World, def WorldDef) {
	w0 := w.index1 - 1
	if def.UserData != nil {
		setWorldUserData(w0, def.UserData)
	}
	if def.FrictionCallback != nil || def.RestitutionCallback != nil ||
		def.EnqueueTask != nil || def.FinishTask != nil ||
		def.CreateDebugShape != nil || def.DestroyDebugShape != nil {
		updateWorldCallbacks(w, func(cs *worldCallbackSet) {
			cs.friction = def.FrictionCallback
			cs.restitution = def.RestitutionCallback
			cs.enqueueTask = def.EnqueueTask
			cs.finishTask = def.FinishTask
			cs.createDebugShape = def.CreateDebugShape
			cs.destroyDebugShape = def.DestroyDebugShape
		})
	}
}

func cleanupBodyAttachedUserData(b Body) {
	if int(b.world0) >= MaxWorlds {
		return
	}
	userDataMu.RLock()
	hasShapes := len(shapeUserData[b.world0]) > 0
	hasJoints := len(jointUserData[b.world0]) > 0
	userDataMu.RUnlock()
	if hasShapes {
		var stack [16]Shape
		if shapes, err := b.AppendShapes(stack[:0]); err == nil {
			for _, s := range shapes {
				clearShapeStateOnDestroy(b.world0, s.packed())
			}
		}
	}
	if hasJoints {
		var stack [16]Joint
		if joints, err := b.AppendJoints(stack[:0]); err == nil {
			for _, j := range joints {
				clearJointStateOnDestroy(b.world0, j.packed())
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Base & Constants API (box3d/base.h)
// ---------------------------------------------------------------------------

// SetLengthUnitsPerMeter sets Box3D's global length unit scale (default 1.0 for meters;
// e.g. 100.0 for centimeters). Call once at startup before creating worlds or assets.
func SetLengthUnitsPerMeter(lengthUnits float32) error {
	if !isFinite32(lengthUnits) {
		return ErrNonFinite
	}
	if lengthUnits <= 1.0e-6 || lengthUnits > 1.0e6 {
		return ErrInvalidConfig
	}
	backendSetLengthUnitsPerMeter(lengthUnits)
	setCurrentLengthUnits(lengthUnits)
	return nil
}

// GetLengthUnitsPerMeter returns Box3D's current length units per meter (b3GetLengthUnitsPerMeter).
func GetLengthUnitsPerMeter() float32 {
	lu := backendGetLengthUnitsPerMeter()
	setCurrentLengthUnits(lu)
	return lu
}

// SetStallThreshold sets the CCD / tree diagnostic stall logging threshold in seconds (b3SetStallThreshold).
func SetStallThreshold(seconds float32) error {
	if !isFinite32(seconds) {
		return ErrNonFinite
	}
	if seconds <= 0 || seconds > 1.0e6 {
		return ErrInvalidConfig
	}
	backendSetStallThreshold(seconds)
	return nil
}

// GetStallThreshold returns the current stall threshold in seconds (b3GetStallThreshold).
func GetStallThreshold() float32 {
	return backendGetStallThreshold()
}

// WorldCount returns the number of currently active Box3D worlds (b3GetWorldCount).
func WorldCount() int {
	return backendWorldCount()
}

// MaxWorldCount returns the high-water mark of simultaneously live Box3D worlds (b3GetMaxWorldCount).
func MaxWorldCount() int {
	return backendMaxWorldCount()
}

// SetAssertFcn installs a custom handler for internal Box3D C assertions (nil restores the default).
func SetAssertFcn(fn AssertCallback) {
	globalCbMu.Lock()
	globalAssert = fn
	globalCbMu.Unlock()
	backendSetAssertEnabled(fn != nil)
}

// SetLogFcn installs a custom handler for internal Box3D diagnostic log messages (nil restores the default).
func SetLogFcn(fn LogCallback) {
	globalCbMu.Lock()
	globalLog = fn
	globalCbMu.Unlock()
	backendSetLogEnabled(fn != nil)
}

// SetAllocatorHooks installs optional allocation/free observer hooks around Box3D's C allocator
// (b3SetAllocator). Pass nil, nil to restore the default C allocator. Must be called when
// AllocatedByteCount() == 0; otherwise returns ErrInvalidConfig.
func SetAllocatorHooks(onAlloc func(size, alignment int), onFree func()) error {
	enable := onAlloc != nil || onFree != nil
	globalCbMu.Lock()
	defer globalCbMu.Unlock()
	if !backendSetAllocatorHooksEnabled(enable) {
		return ErrInvalidConfig
	}
	globalOnAlloc = onAlloc
	globalOnFree = onFree
	return nil
}

// GetTicks returns a monotonic platform timer tick value (b3GetTicks).
func GetTicks() uint64 {
	return backendGetTicks()
}

// GetMilliseconds returns the elapsed milliseconds since ticks (b3GetMilliseconds).
func GetMilliseconds(ticks uint64) float32 {
	return backendGetMilliseconds(ticks)
}

// GetMillisecondsAndReset returns elapsed milliseconds since *ticks and updates *ticks to now
// (b3GetMillisecondsAndReset).
func GetMillisecondsAndReset(ticks *uint64) float32 {
	if ticks == nil {
		return 0
	}
	return backendGetMillisecondsAndReset(ticks)
}

// Yield yields the calling OS thread time slice (b3Yield).
func Yield() {
	backendYield()
}

// Sleep pauses the calling OS thread for milliseconds (b3Sleep; no-op if <= 0).
func Sleep(milliseconds int) {
	if milliseconds <= 0 {
		return
	}
	backendSleep(milliseconds)
}

// Hash computes Box3D's djb2 byte hash starting from seed (typically DefaultHashSeed; mirrors b3Hash).
func Hash(seed uint32, data []byte) uint32 {
	return backendHash(seed, data)
}

// ---------------------------------------------------------------------------
// World Extensions (box3d/box3d.h)
// ---------------------------------------------------------------------------

// UserData returns the application user data attached to w (nil if unset).
func (w World) UserData() (any, error) {
	if !isWorldLive(w) {
		return nil, ErrInvalidWorld
	}
	return getWorldUserData(w.index1 - 1), nil
}

// SetUserData attaches arbitrary Go user data to w without crossing FFI.
func (w World) SetUserData(v any) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	setWorldUserData(w.index1-1, v)
	return nil
}

// Bounds returns the union AABB of w's static, kinematic, and dynamic broad-phase trees (b3World_GetBounds).
func (w World) Bounds() (AABB, error) {
	if !isWorldLive(w) {
		return AABB{}, ErrInvalidWorld
	}
	return backendWorldGetBounds(w.Store())
}

// EnableSleeping enables or disables island sleeping in w (b3World_EnableSleeping).
func (w World) EnableSleeping(flag bool) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldEnableSleeping(w.Store(), flag)
}

// IsSleepingEnabled reports whether island sleeping is enabled in w (b3World_IsSleepingEnabled).
func (w World) IsSleepingEnabled() (bool, error) {
	if !isWorldLive(w) {
		return false, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return false, ErrWorldLocked
	}
	return backendWorldIsSleepingEnabled(w.Store())
}

// EnableContinuous enables or disables continuous collision detection (CCD) in w (b3World_EnableContinuous).
func (w World) EnableContinuous(flag bool) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldEnableContinuous(w.Store(), flag)
}

// IsContinuousEnabled reports whether CCD is enabled in w (b3World_IsContinuousEnabled).
func (w World) IsContinuousEnabled() (bool, error) {
	if !isWorldLive(w) {
		return false, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return false, ErrWorldLocked
	}
	return backendWorldIsContinuousEnabled(w.Store())
}

// SetRestitutionThreshold sets the minimum normal speed for elastic bounce in m/s (b3World_SetRestitutionThreshold).
func (w World) SetRestitutionThreshold(value float32) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if err := validateNonNegativeSpeed(value); err != nil {
		return err
	}
	return backendWorldSetRestitutionThreshold(w.Store(), value)
}

// RestitutionThreshold returns the bounce speed threshold in m/s (b3World_GetRestitutionThreshold).
func (w World) RestitutionThreshold() (float32, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return 0, ErrWorldLocked
	}
	return backendWorldGetRestitutionThreshold(w.Store())
}

// SetContactTuning configures contact constraint softness and max pushout speed (b3World_SetContactTuning).
func (w World) SetContactTuning(hertz, dampingRatio, contactSpeed float32) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if !isFinite32(hertz) || !isFinite32(dampingRatio) || !isFinite32(contactSpeed) {
		return ErrNonFinite
	}
	maxSpd := maxSafeLinearSpeed * currentLengthUnits()
	if hertz < 0 || float64(hertz) > maxSafeHertz ||
		dampingRatio < 0 || float64(dampingRatio) > maxSafeDamping ||
		contactSpeed < 0 || float64(contactSpeed) > maxSpd {
		return ErrInvalidConfig
	}
	return backendWorldSetContactTuning(w.Store(), hertz, dampingRatio, contactSpeed)
}

// SetContactRecycleDistance sets the relative translation threshold for contact manifold recycling
// (0 disables recycling; mirrors b3World_SetContactRecycleDistance).
func (w World) SetContactRecycleDistance(distance float32) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if !isFinite32(distance) {
		return ErrNonFinite
	}
	if distance < 0 || float64(distance) > effectiveLocalHugeCoord() {
		return ErrInvalidConfig
	}
	return backendWorldSetContactRecycleDistance(w.Store(), distance)
}

// ContactRecycleDistance returns the contact manifold recycling distance threshold (b3World_GetContactRecycleDistance).
func (w World) ContactRecycleDistance() (float32, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return 0, ErrWorldLocked
	}
	return backendWorldGetContactRecycleDistance(w.Store())
}

// SetMaximumLinearSpeed sets the per-step linear speed cap in m/s (b3World_SetMaximumLinearSpeed).
func (w World) SetMaximumLinearSpeed(maximumLinearSpeed float32) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if !isFinite32(maximumLinearSpeed) {
		return ErrNonFinite
	}
	if maximumLinearSpeed <= 0 || float64(maximumLinearSpeed) > maxSafeLinearSpeed*currentLengthUnits() {
		return ErrInvalidConfig
	}
	return backendWorldSetMaximumLinearSpeed(w.Store(), maximumLinearSpeed)
}

// MaximumLinearSpeed returns the per-step linear speed cap in m/s (b3World_GetMaximumLinearSpeed).
func (w World) MaximumLinearSpeed() (float32, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	return backendWorldGetMaximumLinearSpeed(w.Store())
}

// EnableWarmStarting enables or disables constraint solver impulse warm-starting (b3World_EnableWarmStarting).
func (w World) EnableWarmStarting(flag bool) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldEnableWarmStarting(w.Store(), flag)
}

// IsWarmStartingEnabled reports whether impulse warm-starting is enabled (b3World_IsWarmStartingEnabled).
func (w World) IsWarmStartingEnabled() (bool, error) {
	if !isWorldLive(w) {
		return false, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return false, ErrWorldLocked
	}
	return backendWorldIsWarmStartingEnabled(w.Store())
}

// EnableSpeculative enables or disables speculative contact generation (b3World_EnableSpeculative).
func (w World) EnableSpeculative(flag bool) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldEnableSpeculative(w.Store(), flag)
}

// Profile returns the timing breakdown (in milliseconds) of the most recent World.Step (b3World_GetProfile).
func (w World) Profile() (Profile, error) {
	if !isWorldLive(w) {
		return Profile{}, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return Profile{}, ErrWorldLocked
	}
	return backendWorldGetProfile(w.Store())
}

// Counters returns structural and solver counters for w (b3World_GetCounters).
func (w World) Counters() (Counters, error) {
	if !isWorldLive(w) {
		return Counters{}, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return Counters{}, ErrWorldLocked
	}
	return backendWorldGetCounters(w.Store())
}

// MaxCapacity returns high-water-mark entity counts observed in w (b3World_GetMaxCapacity).
func (w World) MaxCapacity() (WorldCapacity, error) {
	if !isWorldLive(w) {
		return WorldCapacity{}, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return WorldCapacity{}, ErrWorldLocked
	}
	return backendWorldGetMaxCapacity(w.Store())
}

// SetWorkerCount resizes w's worker task contexts in [1, MaxWorkers] (clamped to 1 on single-threaded WASM;
// mirrors b3World_SetWorkerCount).
func (w World) SetWorkerCount(count int) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if count < 1 || count > MaxWorkers {
		return ErrInvalidConfig
	}
	return backendWorldSetWorkerCount(w.Store(), count)
}

// WorkerCount returns w's active worker count (b3World_GetWorkerCount).
func (w World) WorkerCount() (int, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return 0, ErrWorldLocked
	}
	return backendWorldGetWorkerCount(w.Store())
}

// SetCustomFilterCallback installs or clears (when fn == nil) a custom shape-pair filter callback on w
// (invoked for candidate pairs where at least one shape has ShapeDef.EnableCustomFiltering; mirrors b3World_SetCustomFilterCallback).
func (w World) SetCustomFilterCallback(fn CustomFilterCallback) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	updateWorldCallbacks(w, func(cs *worldCallbackSet) {
		cs.customFilter = fn
	})
	return backendWorldSetCustomFilterEnabled(w.Store(), fn != nil)
}

// SetPreSolveCallback installs or clears (when fn == nil) a pre-solve contact callback on w
// (invoked on worker threads for contacts where at least one shape has EnablePreSolveEvents; mirrors b3World_SetPreSolveCallback).
func (w World) SetPreSolveCallback(fn PreSolveCallback) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	updateWorldCallbacks(w, func(cs *worldCallbackSet) {
		cs.preSolve = fn
	})
	return backendWorldSetPreSolveEnabled(w.Store(), fn != nil)
}

// SetFrictionCallback installs or clears (when fn == nil) a custom friction mixing callback on w
// (mirrors b3World_SetFrictionCallback).
func (w World) SetFrictionCallback(fn FrictionCallback) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	updateWorldCallbacks(w, func(cs *worldCallbackSet) {
		cs.friction = fn
	})
	return backendWorldSetFrictionCallbackEnabled(w.Store(), fn != nil)
}

// SetRestitutionCallback installs or clears (when fn == nil) a custom restitution mixing callback on w
// (mirrors b3World_SetRestitutionCallback).
func (w World) SetRestitutionCallback(fn RestitutionCallback) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	updateWorldCallbacks(w, func(cs *worldCallbackSet) {
		cs.restitution = fn
	})
	return backendWorldSetRestitutionCallbackEnabled(w.Store(), fn != nil)
}

// Explode applies a radial impulse explosion to dynamic bodies in w matching def.MaskBits
// (initialized via DefaultExplosionDef; mirrors b3World_Explode).
func (w World) Explode(def ExplosionDef) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if err := validateExplosionDef(def); err != nil {
		return err
	}
	return backendWorldExplode(w.Store(), def)
}

// RebuildStaticTree rebuilds w's static broad-phase BVH for optimal query performance after
// batch-inserting static geometry (b3World_RebuildStaticTree).
func (w World) RebuildStaticTree() error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldRebuildStaticTree(w.Store())
}

// DumpMemoryStats logs a breakdown of w's internal memory usage via Box3D's log callback (b3World_DumpMemoryStats).
func (w World) DumpMemoryStats() error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldDumpMemoryStats(w.Store())
}

// DumpShapeBounds writes leaf AABBs for bodyType's broad-phase tree to "box3d_bounds.txt" (b3World_DumpShapeBounds).
func (w World) DumpShapeBounds(bodyType BodyType) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if bodyType < StaticBody || bodyType > DynamicBody {
		return ErrInvalidConfig
	}
	return backendWorldDumpShapeBounds(w.Store(), int32(bodyType))
}

// DumpAwake dumps awake bodies and touching static bodies to "box3d_dump.inl" (b3World_DumpAwake).
func (w World) DumpAwake() error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldDumpAwake(w.Store())
}

// Dump dumps awake bodies to "box3d_dump.inl" (b3World_Dump).
func (w World) Dump() error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldDump(w.Store())
}

// ---------------------------------------------------------------------------
// Body Extensions (box3d/box3d.h)
// ---------------------------------------------------------------------------

// UserData returns the Go user data attached to b (nil if unset).
func (b Body) UserData() (any, error) {
	if !b.IsValid() {
		return nil, ErrInvalidBody
	}
	return getBodyUserData(b.world0, b.packed()), nil
}

// SetUserData attaches arbitrary Go user data to b without crossing FFI.
func (b Body) SetUserData(v any) error {
	if !b.IsValid() {
		return ErrInvalidBody
	}
	setBodyUserData(b.world0, b.packed(), v)
	return nil
}

// SetType changes b's simulation BodyType (StaticBody, KinematicBody, or DynamicBody; mirrors b3Body_SetType).
// Rejects bodies carrying static-only shapes (MeshShape, HeightFieldShape, CompoundShape) with ErrStaticBodyRequired,
// invalid Prismatic/Weld joint body-type combinations with ErrInvalidConfig, and singular/overflowing dynamic mass
// with ErrInvalidGeometry.
func (b Body) SetType(bodyType BodyType) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	if bodyType < StaticBody || bodyType > DynamicBody {
		return ErrInvalidConfig
	}
	return backendBodySetType(b.packed(), int32(bodyType))
}

// SetName sets b's debug name (truncated to 63 UTF-8 bytes to fit Box3D's 64-byte inline buffer; mirrors b3Body_SetName).
func (b Body) SetName(name string) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return ErrWorldLocked
	}
	return backendBodySetName(b.packed(), name)
}

// Name returns b's debug name (b3Body_GetName).
func (b Body) Name() (string, error) {
	if !b.checkWorldLive() {
		return "", ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return "", ErrWorldLocked
	}
	return backendBodyGetName(b.packed())
}

// LocalPoint transforms worldPoint into b's body-local frame (b3Body_GetLocalPoint).
func (b Body) LocalPoint(worldPoint Pos) (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	if err := isBoundedPos(worldPoint); err != nil {
		return Vec3{}, err
	}
	return backendBodyGetLocalPoint(b.packed(), worldPoint)
}

// WorldPoint transforms body-local localPoint into world coordinates (b3Body_GetWorldPoint).
func (b Body) WorldPoint(localPoint Vec3) (Pos, error) {
	if !b.checkWorldLive() {
		return Pos{}, ErrInvalidBody
	}
	if !isFiniteVec3(localPoint) {
		return Pos{}, ErrNonFinite
	}
	return backendBodyGetWorldPoint(b.packed(), localPoint)
}

// LocalVector rotates worldVector into b's body-local frame (b3Body_GetLocalVector).
func (b Body) LocalVector(worldVector Vec3) (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	if !isFiniteVec3(worldVector) {
		return Vec3{}, ErrNonFinite
	}
	return backendBodyGetLocalVector(b.packed(), worldVector)
}

// WorldVector rotates body-local localVector into world coordinates (b3Body_GetWorldVector).
func (b Body) WorldVector(localVector Vec3) (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	if !isFiniteVec3(localVector) {
		return Vec3{}, ErrNonFinite
	}
	return backendBodyGetWorldVector(b.packed(), localVector)
}

// LocalPointVelocity returns the world-space velocity of body-local point localPoint on b (b3Body_GetLocalPointVelocity).
func (b Body) LocalPointVelocity(localPoint Vec3) (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	if !isFiniteVec3(localPoint) {
		return Vec3{}, ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(localPoint.X)) > limit ||
		math.Abs(float64(localPoint.Y)) > limit ||
		math.Abs(float64(localPoint.Z)) > limit {
		return Vec3{}, ErrInvalidConfig
	}
	return backendBodyGetLocalPointVelocity(b.packed(), localPoint)
}

// WorldPointVelocity returns the world-space velocity of worldPoint rigidly attached to b (b3Body_GetWorldPointVelocity).
func (b Body) WorldPointVelocity(worldPoint Pos) (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	if err := isBoundedPos(worldPoint); err != nil {
		return Vec3{}, err
	}
	return backendBodyGetWorldPointVelocity(b.packed(), worldPoint)
}

// LocalRotationalInertia returns b's rotational inertia tensor in body-local coordinates (b3Body_GetLocalRotationalInertia).
func (b Body) LocalRotationalInertia() (Matrix3, error) {
	if !b.checkWorldLive() {
		return Matrix3{}, ErrInvalidBody
	}
	return backendBodyGetLocalRotationalInertia(b.packed())
}

// InverseMass returns b's inverse mass 1/m in 1/kg (0 for static/kinematic bodies; b3Body_GetInverseMass).
func (b Body) InverseMass() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	return backendBodyGetInverseMass(b.packed())
}

// WorldInverseRotationalInertia returns b's inverse rotational inertia tensor in world space (b3Body_GetWorldInverseRotationalInertia).
func (b Body) WorldInverseRotationalInertia() (Matrix3, error) {
	if !b.checkWorldLive() {
		return Matrix3{}, ErrInvalidBody
	}
	return backendBodyGetWorldInverseRotationalInertia(b.packed())
}

// LocalCenterOfMass returns b's center of mass in body-local coordinates (b3Body_GetLocalCenterOfMass).
func (b Body) LocalCenterOfMass() (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	return backendBodyGetLocalCenterOfMass(b.packed())
}

// MassData returns b's mass, local center of mass, and local rotational inertia tensor (b3Body_GetMassData).
func (b Body) MassData() (MassData, error) {
	if !b.checkWorldLive() {
		return MassData{}, ErrInvalidBody
	}
	return backendBodyGetMassData(b.packed())
}

// SetMassData overrides b's mass properties directly (b3Body_SetMassData).
func (b Body) SetMassData(massData MassData) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	if err := validateMassData(massData); err != nil {
		return err
	}
	return backendBodySetMassData(b.packed(), massData)
}

// LinearDamping returns b's linear damping parameter (b3Body_GetLinearDamping).
func (b Body) LinearDamping() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	return backendBodyGetLinearDamping(b.packed())
}

// SetLinearDamping sets b's linear damping parameter (>= 0; b3Body_SetLinearDamping).
func (b Body) SetLinearDamping(linearDamping float32) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if !isFinite32(linearDamping) {
		return ErrNonFinite
	}
	if linearDamping < 0 || float64(linearDamping) > maxSafeDamping {
		return ErrInvalidConfig
	}
	return backendBodySetLinearDamping(b.packed(), linearDamping)
}

// AngularDamping returns b's angular damping parameter (b3Body_GetAngularDamping).
func (b Body) AngularDamping() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	return backendBodyGetAngularDamping(b.packed())
}

// SetAngularDamping sets b's angular damping parameter (>= 0; b3Body_SetAngularDamping).
func (b Body) SetAngularDamping(angularDamping float32) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if !isFinite32(angularDamping) {
		return ErrNonFinite
	}
	if angularDamping < 0 || float64(angularDamping) > maxSafeDamping {
		return ErrInvalidConfig
	}
	return backendBodySetAngularDamping(b.packed(), angularDamping)
}

// GravityScale returns b's gravity multiplier (b3Body_GetGravityScale).
func (b Body) GravityScale() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	return backendBodyGetGravityScale(b.packed())
}

// SetGravityScale sets b's gravity multiplier (b3Body_SetGravityScale).
func (b Body) SetGravityScale(gravityScale float32) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if !isFinite32(gravityScale) {
		return ErrNonFinite
	}
	if math.Abs(float64(gravityScale)) > maxSafeDamping {
		return ErrInvalidConfig
	}
	return backendBodySetGravityScale(b.packed(), gravityScale)
}

// EnableSleep enables or disables sleeping on b (b3Body_EnableSleep).
func (b Body) EnableSleep(enableSleep bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	return backendBodyEnableSleep(b.packed(), enableSleep)
}

// IsSleepEnabled reports whether sleeping is enabled on b (b3Body_IsSleepEnabled).
func (b Body) IsSleepEnabled() (bool, error) {
	if !b.checkWorldLive() {
		return false, ErrInvalidBody
	}
	return backendBodyIsSleepEnabled(b.packed())
}

// SleepThreshold returns b's sleep speed threshold in m/s (b3Body_GetSleepThreshold).
func (b Body) SleepThreshold() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	return backendBodyGetSleepThreshold(b.packed())
}

// SetSleepThreshold sets b's sleep speed threshold in m/s (>= 0; b3Body_SetSleepThreshold).
func (b Body) SetSleepThreshold(sleepThreshold float32) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateNonNegativeSpeed(sleepThreshold); err != nil {
		return err
	}
	return backendBodySetSleepThreshold(b.packed(), sleepThreshold)
}

// IsEnabled reports whether b is currently active in the simulation (b3Body_IsEnabled).
func (b Body) IsEnabled() (bool, error) {
	if !b.checkWorldLive() {
		return false, ErrInvalidBody
	}
	return backendBodyIsEnabled(b.packed())
}

// Disable removes b from active broad-phase collision and dynamics without destroying it (b3Body_Disable).
func (b Body) Disable() error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	return backendBodyDisable(b.packed())
}

// Enable restores a previously disabled body into active simulation (b3Body_Enable).
func (b Body) Enable() error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	return backendBodyEnable(b.packed())
}

// MotionLocks returns b's per-axis linear and angular motion locks (b3Body_GetMotionLocks).
func (b Body) MotionLocks() (MotionLocks, error) {
	if !b.checkWorldLive() {
		return MotionLocks{}, ErrInvalidBody
	}
	mask, err := backendBodyGetMotionLocks(b.packed())
	if err != nil {
		return MotionLocks{}, err
	}
	return MotionLocks{
		LinearX:  (mask & (1 << 0)) != 0,
		LinearY:  (mask & (1 << 1)) != 0,
		LinearZ:  (mask & (1 << 2)) != 0,
		AngularX: (mask & (1 << 3)) != 0,
		AngularY: (mask & (1 << 4)) != 0,
		AngularZ: (mask & (1 << 5)) != 0,
	}, nil
}

// SetMotionLocks updates b's per-axis linear and angular motion locks (b3Body_SetMotionLocks).
func (b Body) SetMotionLocks(locks MotionLocks) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	var mask uint8
	if locks.LinearX {
		mask |= 1 << 0
	}
	if locks.LinearY {
		mask |= 1 << 1
	}
	if locks.LinearZ {
		mask |= 1 << 2
	}
	if locks.AngularX {
		mask |= 1 << 3
	}
	if locks.AngularY {
		mask |= 1 << 4
	}
	if locks.AngularZ {
		mask |= 1 << 5
	}
	return backendBodySetMotionLocks(b.packed(), mask)
}

// IsBullet reports whether b uses full CCD against dynamic bodies (b3Body_IsBullet).
func (b Body) IsBullet() (bool, error) {
	if !b.checkWorldLive() {
		return false, ErrInvalidBody
	}
	return backendBodyIsBullet(b.packed())
}

// SetBullet enables or disables bullet CCD mode on b (b3Body_SetBullet).
func (b Body) SetBullet(flag bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return ErrWorldLocked
	}
	return backendBodySetBullet(b.packed(), flag)
}

// EnableContactRecycling enables or disables contact manifold recycling when b barely moves (b3Body_EnableContactRecycling).
func (b Body) EnableContactRecycling(flag bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return ErrWorldLocked
	}
	return backendBodyEnableContactRecycling(b.packed(), flag)
}

// IsContactRecyclingEnabled reports whether contact manifold recycling is enabled on b (b3Body_IsContactRecyclingEnabled).
func (b Body) IsContactRecyclingEnabled() (bool, error) {
	if !b.checkWorldLive() {
		return false, ErrInvalidBody
	}
	return backendBodyIsContactRecyclingEnabled(b.packed())
}

// ComputeAABB returns the union world-space AABB of all shapes attached to b (b3Body_ComputeAABB).
func (b Body) ComputeAABB() (AABB, error) {
	if !b.checkWorldLive() {
		return AABB{}, ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return AABB{}, ErrWorldLocked
	}
	return backendBodyComputeAABB(b.packed())
}

// ClosestPoint finds the closest point on b's convex shapes (spheres, capsules, hulls) to target
// and returns (closestPoint, distance, error) (mirrors b3Body_GetClosestPoint; note: float32 world carve-out).
func (b Body) ClosestPoint(target Vec3) (Vec3, float32, error) {
	if !b.checkWorldLive() {
		return Vec3{}, 0, ErrInvalidBody
	}
	if !isFiniteVec3(target) {
		return Vec3{}, 0, ErrNonFinite
	}
	return backendBodyGetClosestPoint(b.packed(), target)
}

// ---------------------------------------------------------------------------
// Shape Extensions (box3d/box3d.h)
// ---------------------------------------------------------------------------

// UserData returns the Go user data attached to s (nil if unset).
func (s Shape) UserData() (any, error) {
	if !s.IsValid() {
		return nil, ErrInvalidShape
	}
	return getShapeUserData(s.world0, s.packed()), nil
}

// SetUserData attaches arbitrary Go user data to s without crossing FFI.
func (s Shape) SetUserData(v any) error {
	if !s.IsValid() {
		return ErrInvalidShape
	}
	setShapeUserData(s.world0, s.packed(), v)
	return nil
}

// SetDensity updates s's density in kg/m^3 and optionally recomputes the parent body's mass
// (b3Shape_SetDensity).
func (s Shape) SetDensity(density float32, updateBodyMass bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	if !isFinite32(density) {
		return ErrNonFinite
	}
	if density < 0 || density > maxSafeDensity {
		return ErrInvalidConfig
	}
	return backendShapeSetDensity(s.packed(), density, updateBodyMass)
}

// SurfaceMaterial returns s's base surface material (returns ErrShapeTypeMismatch on CompoundShape;
// mirrors b3Shape_GetSurfaceMaterial).
func (s Shape) SurfaceMaterial() (SurfaceMaterial, error) {
	if !s.checkWorldLive() {
		return SurfaceMaterial{}, ErrInvalidShape
	}
	return backendShapeGetSurfaceMaterial(s.packed())
}

// SetSurfaceMaterial updates s's base surface material (returns ErrShapeTypeMismatch on CompoundShape;
// mirrors b3Shape_SetSurfaceMaterial).
func (s Shape) SetSurfaceMaterial(material SurfaceMaterial) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if err := validateSurfaceMaterial(material); err != nil {
		return err
	}
	return backendShapeSetSurfaceMaterial(s.packed(), material)
}

// MeshMaterialCount returns the number of surface materials stored on s (b3Shape_GetMeshMaterialCount).
func (s Shape) MeshMaterialCount() (int, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	return backendShapeGetMeshMaterialCount(s.packed())
}

// MeshSurfaceMaterial returns s's surface material at index in [0, MeshMaterialCount)
// (b3Shape_GetMeshSurfaceMaterial).
func (s Shape) MeshSurfaceMaterial(index int) (SurfaceMaterial, error) {
	if !s.checkWorldLive() {
		return SurfaceMaterial{}, ErrInvalidShape
	}
	if index < 0 {
		return SurfaceMaterial{}, ErrInvalidConfig
	}
	return backendShapeGetMeshSurfaceMaterial(s.packed(), int32(index))
}

// SetMeshMaterial updates s's surface material at index in [0, MeshMaterialCount)
// (returns ErrShapeTypeMismatch on CompoundShape; mirrors b3Shape_SetMeshMaterial).
func (s Shape) SetMeshMaterial(index int, material SurfaceMaterial) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if index < 0 {
		return ErrInvalidConfig
	}
	if err := validateSurfaceMaterial(material); err != nil {
		return err
	}
	return backendShapeSetMeshMaterial(s.packed(), int32(index), material)
}

// Filter returns s's collision category/mask/group filter (b3Shape_GetFilter).
func (s Shape) Filter() (Filter, error) {
	if !s.checkWorldLive() {
		return Filter{}, ErrInvalidShape
	}
	return backendShapeGetFilter(s.packed())
}

// SetFilter updates s's collision filter, optionally resetting contacts immediately when
// invokeContacts is true (b3Shape_SetFilter).
func (s Shape) SetFilter(filter Filter, invokeContacts bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	return backendShapeSetFilter(s.packed(), filter, invokeContacts)
}

// EnablePreSolveEvents enables or disables pre-solve callback invocation for contacts involving s
// (b3Shape_EnablePreSolveEvents).
func (s Shape) EnablePreSolveEvents(flag bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	return backendShapeEnablePreSolveEvents(s.packed(), flag)
}

// ArePreSolveEventsEnabled reports whether pre-solve events are enabled on s (b3Shape_ArePreSolveEventsEnabled).
func (s Shape) ArePreSolveEventsEnabled() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	return backendShapeArePreSolveEventsEnabled(s.packed())
}

// RayCast casts a ray directly against s in world coordinates (ignoring broad-phase filters;
// mirrors b3Shape_RayCast).
func (s Shape) RayCast(origin Pos, translation Vec3) (RayResult, error) {
	if !s.checkWorldLive() {
		return RayResult{}, ErrInvalidShape
	}
	if err := isBoundedRay(origin, translation); err != nil {
		return RayResult{}, err
	}
	return backendShapeRayCast(s, origin, translation)
}

// Sphere returns s's local Sphere geometry if s.Type() == SphereShape, or ErrShapeTypeMismatch otherwise
// (b3Shape_GetSphere).
func (s Shape) Sphere() (Sphere, error) {
	if !s.checkWorldLive() {
		return Sphere{}, ErrInvalidShape
	}
	return backendShapeGetSphere(s.packed())
}

// Capsule returns s's local Capsule geometry if s.Type() == CapsuleShape, or ErrShapeTypeMismatch otherwise
// (b3Shape_GetCapsule).
func (s Shape) Capsule() (Capsule, error) {
	if !s.checkWorldLive() {
		return Capsule{}, ErrInvalidShape
	}
	return backendShapeGetCapsule(s.packed())
}

// MeshScale returns s's per-instance scale vector if s.Type() == MeshShape, or ErrShapeTypeMismatch otherwise
// (from b3Shape_GetMesh).
func (s Shape) MeshScale() (Vec3, error) {
	if !s.checkWorldLive() {
		return Vec3{}, ErrInvalidShape
	}
	return backendShapeGetMeshScale(s.packed())
}

// SetSphere morphs s in-place into a SphereShape and resets its broad-phase proxy and contacts
// (b3Shape_SetSphere). Call Body.ApplyMassFromShapes afterward if parent body mass should update.
func (s Shape) SetSphere(sphere Sphere) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	if err := validateSphere(sphere); err != nil {
		return err
	}
	packed := s.packed()
	if err := backendShapeSetSphere(packed, sphere); err != nil {
		return err
	}
	releaseShapeAssetOnShapeDestroy(s.world0, packed)
	return nil
}

// SetCapsule morphs s in-place into a CapsuleShape (or SphereShape if endpoints coincide within LinearSlop)
// and resets its broad-phase proxy and contacts (b3Shape_SetCapsule).
func (s Shape) SetCapsule(capsule Capsule) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	if err := validateCapsule(capsule); err != nil {
		return err
	}
	packed := s.packed()
	if err := backendShapeSetCapsule(packed, capsule); err != nil {
		return err
	}
	releaseShapeAssetOnShapeDestroy(s.world0, packed)
	return nil
}

// SetHull morphs s in-place into a HullShape backed by hull and resets its broad-phase proxy and contacts
// (b3Shape_SetHull).
func (s Shape) SetHull(hull Hull) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	packed := s.packed()

	assetMu.Lock()
	defer assetMu.Unlock()

	if !hullPool.isUserValid(hull.index1, hull.generation) {
		return ErrInvalidHull
	}
	if err := backendShapeSetHullLocked(packed, int32(hull.index1-1)); err != nil {
		return err
	}
	if m := worldAssetRefs[s.world0]; m != nil {
		if prev, ok := m[packed]; ok {
			delete(m, packed)
			releaseOneAssetRefLocked(prev)
		}
	}
	return nil
}

// SetMesh morphs s in-place into a MeshShape on a StaticBody (returns ErrStaticBodyRequired on
// kinematic/dynamic bodies; mirrors b3Shape_SetMesh).
func (s Shape) SetMesh(mesh Mesh, scale Vec3) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	if err := validateMeshScale(scale); err != nil {
		return err
	}
	body, err := s.Body()
	if err != nil {
		return err
	}
	packed := s.packed()

	assetMu.Lock()
	defer assetMu.Unlock()

	if !meshPool.isUserValid(mesh.index1, mesh.generation) {
		return ErrInvalidMesh
	}
	idx0 := mesh.index1 - 1
	if err := backendShapeSetMeshLocked(packed, int32(idx0), scale); err != nil {
		return err
	}
	meshPool.retainForShape(mesh.index1, mesh.generation)
	recordShapeAssetRefLocked(s.world0, packed, body.packed(), assetMesh, idx0)
	return nil
}

// AABB returns s's current world-space speculative bounding box (relative to world origin; b3Shape_GetAABB).
func (s Shape) AABB() (AABB, error) {
	if !s.checkWorldLive() {
		return AABB{}, ErrInvalidShape
	}
	return backendShapeGetAABB(s.packed())
}

// ComputeMassData computes s's mass, local center, and local rotational inertia from its geometry and density
// (b3Shape_ComputeMassData).
func (s Shape) ComputeMassData() (MassData, error) {
	if !s.checkWorldLive() {
		return MassData{}, ErrInvalidShape
	}
	return backendShapeComputeMassData(s.packed())
}

// ClosestPoint returns the closest point on convex shape s (SphereShape, CapsuleShape, or HullShape)
// to target (returns ErrShapeTypeMismatch for non-convex shapes; mirrors b3Shape_GetClosestPoint).
func (s Shape) ClosestPoint(target Vec3) (Vec3, error) {
	if !s.checkWorldLive() {
		return Vec3{}, ErrInvalidShape
	}
	if !isFiniteVec3(target) {
		return Vec3{}, ErrNonFinite
	}
	return backendShapeGetClosestPoint(s.packed(), target)
}

// ApplyWind applies aerodynamic drag and lift forces/torques from wind onto convex shape s if attached to an
// enabled DynamicBody (b3Shape_ApplyWind).
func (s Shape) ApplyWind(wind Vec3, drag, lift, maxSpeed float32, wake bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if err := validateApplyWind(wind, drag, lift, maxSpeed); err != nil {
		return err
	}
	return backendShapeApplyWind(s.packed(), wind, drag, lift, maxSpeed, wake)
}

//go:build js && wasm

package box3d

import (
	"encoding/binary"
	"syscall/js"
	"unsafe"
)

var (
	_ [unsafe.Sizeof(Joint{}) - 12]byte
	_ [12 - unsafe.Sizeof(Joint{})]byte
	_ [unsafe.Sizeof(AABB{}) - 24]byte
	_ [24 - unsafe.Sizeof(AABB{})]byte
	_ [unsafe.Sizeof(Matrix3{}) - 36]byte
	_ [36 - unsafe.Sizeof(Matrix3{})]byte
	_ [unsafe.Sizeof(MassData{}) - 52]byte
	_ [52 - unsafe.Sizeof(MassData{})]byte
	_ [unsafe.Sizeof(Profile{}) - 92]byte
	_ [92 - unsafe.Sizeof(Profile{})]byte
)

type wasmExtExports struct {
	runTask              js.Value
	setLengthUnits       js.Value
	getLengthUnits       js.Value
	setStallThreshold    js.Value
	getStallThreshold    js.Value
	getWorldCount        js.Value
	getMaxWorldCount     js.Value
	setAssertEnabled     js.Value
	setLogEnabled        js.Value
	setAllocHooksEnabled js.Value
	getTicks             js.Value
	getMilliseconds      js.Value
	getMillisAndReset    js.Value
	yieldFn              js.Value
	sleepFn              js.Value
	hashFn               js.Value

	worldGetBounds           js.Value
	worldEnableSleeping      js.Value
	worldIsSleepingEnabled   js.Value
	worldEnableContinuous    js.Value
	worldIsContinuousEnabled js.Value
	worldSetRestThreshold    js.Value
	worldGetRestThreshold    js.Value
	worldSetContactTuning    js.Value
	worldSetRecycleDist      js.Value
	worldGetRecycleDist      js.Value
	worldSetMaxLinSpeed      js.Value
	worldGetMaxLinSpeed      js.Value
	worldEnableWarmStarting  js.Value
	worldIsWarmStarting      js.Value
	worldEnableSpeculative   js.Value
	worldGetProfile          js.Value
	worldGetCounters         js.Value
	worldGetMaxCapacity      js.Value
	worldSetWorkerCount      js.Value
	worldGetWorkerCount      js.Value
	worldSetCustomFilter     js.Value
	worldSetPreSolve         js.Value
	worldSetFrictionCb       js.Value
	worldSetRestitutionCb    js.Value
	worldExplode             js.Value
	worldRebuildStaticTree   js.Value
	worldDumpMemoryStats     js.Value
	worldDumpShapeBounds     js.Value
	worldDumpAwake           js.Value
	worldDump                js.Value

	bodySetType              js.Value
	bodySetName              js.Value
	bodyGetName              js.Value
	bodyGetLocalPoint        js.Value
	bodyGetWorldPoint        js.Value
	bodyGetLocalVector       js.Value
	bodyGetWorldVector       js.Value
	bodyGetLocalPointVel     js.Value
	bodyGetWorldPointVel     js.Value
	bodyGetLocalInertia      js.Value
	bodyGetInvMass           js.Value
	bodyGetWorldInvInertia   js.Value
	bodyGetLocalCOM          js.Value
	bodyGetMassData          js.Value
	bodySetMassData          js.Value
	bodyGetLinDamping        js.Value
	bodySetLinDamping        js.Value
	bodyGetAngDamping        js.Value
	bodySetAngDamping        js.Value
	bodyGetGravityScale      js.Value
	bodySetGravityScale      js.Value
	bodyEnableSleep          js.Value
	bodyIsSleepEnabled       js.Value
	bodyGetSleepThreshold    js.Value
	bodySetSleepThreshold    js.Value
	bodyIsEnabled            js.Value
	bodyDisable              js.Value
	bodyEnable               js.Value
	bodyGetMotionLocks       js.Value
	bodySetMotionLocks       js.Value
	bodyIsBullet             js.Value
	bodySetBullet            js.Value
	bodyEnableContactRecycle js.Value
	bodyIsContactRecycle     js.Value
	bodyComputeAABB          js.Value
	bodyGetClosestPoint      js.Value

	shapeSetDensity        js.Value
	shapeGetSurfaceMat     js.Value
	shapeSetSurfaceMat     js.Value
	shapeGetMeshMatCount   js.Value
	shapeGetMeshSurfaceMat js.Value
	shapeSetMeshMat        js.Value
	shapeGetFilter         js.Value
	shapeSetFilter         js.Value
	shapeEnablePreSolve    js.Value
	shapeArePreSolve       js.Value
	shapeRayCast           js.Value
	shapeGetSphere         js.Value
	shapeGetCapsule        js.Value
	shapeGetMeshScale      js.Value
	shapeSetSphere         js.Value
	shapeSetCapsule        js.Value
	shapeSetHull           js.Value
	shapeSetMesh           js.Value
	shapeGetAABB           js.Value
	shapeComputeMassData   js.Value
	shapeGetClosestPoint   js.Value
	shapeApplyWind         js.Value
}

var (
	wxExt      wasmExtExports
	wasmHostCb js.Func
)

func initWasmExtExports(mod js.Value) {
	wxExt = wasmExtExports{
		runTask:                  mod.Get("box3d_wasm_run_task"),
		setLengthUnits:           mod.Get("box3d_wasm_set_length_units_per_meter"),
		getLengthUnits:           mod.Get("box3d_wasm_get_length_units_per_meter"),
		setStallThreshold:        mod.Get("box3d_wasm_set_stall_threshold"),
		getStallThreshold:        mod.Get("box3d_wasm_get_stall_threshold"),
		getWorldCount:            mod.Get("box3d_wasm_get_world_count"),
		getMaxWorldCount:         mod.Get("box3d_wasm_get_max_world_count"),
		setAssertEnabled:         mod.Get("box3d_wasm_set_assert_enabled"),
		setLogEnabled:            mod.Get("box3d_wasm_set_log_enabled"),
		setAllocHooksEnabled:     mod.Get("box3d_wasm_set_allocator_hooks_enabled"),
		getTicks:                 mod.Get("box3d_wasm_get_ticks"),
		getMilliseconds:          mod.Get("box3d_wasm_get_milliseconds"),
		getMillisAndReset:        mod.Get("box3d_wasm_get_milliseconds_and_reset"),
		yieldFn:                  mod.Get("box3d_wasm_yield"),
		sleepFn:                  mod.Get("box3d_wasm_sleep"),
		hashFn:                   mod.Get("box3d_wasm_hash"),
		worldGetBounds:           mod.Get("box3d_wasm_world_get_bounds"),
		worldEnableSleeping:      mod.Get("box3d_wasm_world_enable_sleeping"),
		worldIsSleepingEnabled:   mod.Get("box3d_wasm_world_is_sleeping_enabled"),
		worldEnableContinuous:    mod.Get("box3d_wasm_world_enable_continuous"),
		worldIsContinuousEnabled: mod.Get("box3d_wasm_world_is_continuous_enabled"),
		worldSetRestThreshold:    mod.Get("box3d_wasm_world_set_restitution_threshold"),
		worldGetRestThreshold:    mod.Get("box3d_wasm_world_get_restitution_threshold"),
		worldSetContactTuning:    mod.Get("box3d_wasm_world_set_contact_tuning"),
		worldSetRecycleDist:      mod.Get("box3d_wasm_world_set_contact_recycle_distance"),
		worldGetRecycleDist:      mod.Get("box3d_wasm_world_get_contact_recycle_distance"),
		worldSetMaxLinSpeed:      mod.Get("box3d_wasm_world_set_maximum_linear_speed"),
		worldGetMaxLinSpeed:      mod.Get("box3d_wasm_world_get_maximum_linear_speed"),
		worldEnableWarmStarting:  mod.Get("box3d_wasm_world_enable_warm_starting"),
		worldIsWarmStarting:      mod.Get("box3d_wasm_world_is_warm_starting_enabled"),
		worldEnableSpeculative:   mod.Get("box3d_wasm_world_enable_speculative"),
		worldGetProfile:          mod.Get("box3d_wasm_world_get_profile"),
		worldGetCounters:         mod.Get("box3d_wasm_world_get_counters"),
		worldGetMaxCapacity:      mod.Get("box3d_wasm_world_get_max_capacity"),
		worldSetWorkerCount:      mod.Get("box3d_wasm_world_set_worker_count"),
		worldGetWorkerCount:      mod.Get("box3d_wasm_world_get_worker_count"),
		worldSetCustomFilter:     mod.Get("box3d_wasm_world_set_custom_filter_enabled"),
		worldSetPreSolve:         mod.Get("box3d_wasm_world_set_pre_solve_enabled"),
		worldSetFrictionCb:       mod.Get("box3d_wasm_world_set_friction_callback_enabled"),
		worldSetRestitutionCb:    mod.Get("box3d_wasm_world_set_restitution_callback_enabled"),
		worldExplode:             mod.Get("box3d_wasm_world_explode"),
		worldRebuildStaticTree:   mod.Get("box3d_wasm_world_rebuild_static_tree"),
		worldDumpMemoryStats:     mod.Get("box3d_wasm_world_dump_memory_stats"),
		worldDumpShapeBounds:     mod.Get("box3d_wasm_world_dump_shape_bounds"),
		worldDumpAwake:           mod.Get("box3d_wasm_world_dump_awake"),
		worldDump:                mod.Get("box3d_wasm_world_dump"),
		bodySetType:              mod.Get("box3d_wasm_body_set_type"),
		bodySetName:              mod.Get("box3d_wasm_body_set_name"),
		bodyGetName:              mod.Get("box3d_wasm_body_get_name"),
		bodyGetLocalPoint:        mod.Get("box3d_wasm_body_get_local_point"),
		bodyGetWorldPoint:        mod.Get("box3d_wasm_body_get_world_point"),
		bodyGetLocalVector:       mod.Get("box3d_wasm_body_get_local_vector"),
		bodyGetWorldVector:       mod.Get("box3d_wasm_body_get_world_vector"),
		bodyGetLocalPointVel:     mod.Get("box3d_wasm_body_get_local_point_velocity"),
		bodyGetWorldPointVel:     mod.Get("box3d_wasm_body_get_world_point_velocity"),
		bodyGetLocalInertia:      mod.Get("box3d_wasm_body_get_local_rotational_inertia"),
		bodyGetInvMass:           mod.Get("box3d_wasm_body_get_inverse_mass"),
		bodyGetWorldInvInertia:   mod.Get("box3d_wasm_body_get_world_inverse_rotational_inertia"),
		bodyGetLocalCOM:          mod.Get("box3d_wasm_body_get_local_center_of_mass"),
		bodyGetMassData:          mod.Get("box3d_wasm_body_get_mass_data"),
		bodySetMassData:          mod.Get("box3d_wasm_body_set_mass_data"),
		bodyGetLinDamping:        mod.Get("box3d_wasm_body_get_linear_damping"),
		bodySetLinDamping:        mod.Get("box3d_wasm_body_set_linear_damping"),
		bodyGetAngDamping:        mod.Get("box3d_wasm_body_get_angular_damping"),
		bodySetAngDamping:        mod.Get("box3d_wasm_body_set_angular_damping"),
		bodyGetGravityScale:      mod.Get("box3d_wasm_body_get_gravity_scale"),
		bodySetGravityScale:      mod.Get("box3d_wasm_body_set_gravity_scale"),
		bodyEnableSleep:          mod.Get("box3d_wasm_body_enable_sleep"),
		bodyIsSleepEnabled:       mod.Get("box3d_wasm_body_is_sleep_enabled"),
		bodyGetSleepThreshold:    mod.Get("box3d_wasm_body_get_sleep_threshold"),
		bodySetSleepThreshold:    mod.Get("box3d_wasm_body_set_sleep_threshold"),
		bodyIsEnabled:            mod.Get("box3d_wasm_body_is_enabled"),
		bodyDisable:              mod.Get("box3d_wasm_body_disable"),
		bodyEnable:               mod.Get("box3d_wasm_body_enable"),
		bodyGetMotionLocks:       mod.Get("box3d_wasm_body_get_motion_locks"),
		bodySetMotionLocks:       mod.Get("box3d_wasm_body_set_motion_locks"),
		bodyIsBullet:             mod.Get("box3d_wasm_body_is_bullet"),
		bodySetBullet:            mod.Get("box3d_wasm_body_set_bullet"),
		bodyEnableContactRecycle: mod.Get("box3d_wasm_body_enable_contact_recycling"),
		bodyIsContactRecycle:     mod.Get("box3d_wasm_body_is_contact_recycling_enabled"),
		bodyComputeAABB:          mod.Get("box3d_wasm_body_compute_aabb"),
		bodyGetClosestPoint:      mod.Get("box3d_wasm_body_get_closest_point"),
		shapeSetDensity:          mod.Get("box3d_wasm_shape_set_density"),
		shapeGetSurfaceMat:       mod.Get("box3d_wasm_shape_get_surface_material"),
		shapeSetSurfaceMat:       mod.Get("box3d_wasm_shape_set_surface_material"),
		shapeGetMeshMatCount:     mod.Get("box3d_wasm_shape_get_mesh_material_count"),
		shapeGetMeshSurfaceMat:   mod.Get("box3d_wasm_shape_get_mesh_surface_material"),
		shapeSetMeshMat:          mod.Get("box3d_wasm_shape_set_mesh_material"),
		shapeGetFilter:           mod.Get("box3d_wasm_shape_get_filter"),
		shapeSetFilter:           mod.Get("box3d_wasm_shape_set_filter"),
		shapeEnablePreSolve:      mod.Get("box3d_wasm_shape_enable_pre_solve_events"),
		shapeArePreSolve:         mod.Get("box3d_wasm_shape_are_pre_solve_events_enabled"),
		shapeRayCast:             mod.Get("box3d_wasm_shape_ray_cast"),
		shapeGetSphere:           mod.Get("box3d_wasm_shape_get_sphere"),
		shapeGetCapsule:          mod.Get("box3d_wasm_shape_get_capsule"),
		shapeGetMeshScale:        mod.Get("box3d_wasm_shape_get_mesh_scale"),
		shapeSetSphere:           mod.Get("box3d_wasm_shape_set_sphere"),
		shapeSetCapsule:          mod.Get("box3d_wasm_shape_set_capsule"),
		shapeSetHull:             mod.Get("box3d_wasm_shape_set_hull"),
		shapeSetMesh:             mod.Get("box3d_wasm_shape_set_mesh"),
		shapeGetAABB:             mod.Get("box3d_wasm_shape_get_aabb"),
		shapeComputeMassData:     mod.Get("box3d_wasm_shape_compute_mass_data"),
		shapeGetClosestPoint:     mod.Get("box3d_wasm_shape_get_closest_point"),
		shapeApplyWind:           mod.Get("box3d_wasm_shape_apply_wind"),
	}

	wasmHostCb = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 4 {
			return 0
		}
		kind := int32(args[0].Int())
		ctxOrWorld0 := int32(args[1].Int())
		ptr := uint32(args[2].Int())
		size := args[3].Int()

		var stack [512]byte
		var buf []byte
		if ptr != 0 && size > 0 {
			if size <= len(stack) {
				buf = stack[:size]
			} else {
				buf = make([]byte, size)
			}
			js.CopyBytesToGo(buf, wx.memView(ptr, size))
		}
		rc := dispatchHostCallback(kind, ctxOrWorld0, buf)
		if len(buf) > 0 {
			js.CopyBytesToJS(wx.memView(ptr, size), buf)
		}
		return int(rc)
	})
	js.Global().Set("__box3dHostCallback", wasmHostCb)
}

func putWasmSurfaceMaterial(m SurfaceMaterial) {
	putF32(0, m.Friction)
	putF32(4, m.Restitution)
	putF32(8, m.RollingResistance)
	putF32(12, m.TangentVelocity.X)
	putF32(16, m.TangentVelocity.Y)
	putF32(20, m.TangentVelocity.Z)
	putU32(24, uint32(m.CustomColor))
	putU32(28, 0)
	putU64(32, m.UserMaterialID)
}

func getWasmSurfaceMaterial() SurfaceMaterial {
	return SurfaceMaterial{
		Friction:          getF32(0),
		Restitution:       getF32(4),
		RollingResistance: getF32(8),
		TangentVelocity:   Vec3{X: getF32(12), Y: getF32(16), Z: getF32(20)},
		CustomColor:       binary.LittleEndian.Uint32(wasmBuf[24:28]),
		UserMaterialID:    getU64(32),
	}
}

func backendRunTask(fnPtr, ctxPtr uint64) {
	_ = b3wasm()
	fHi, fLo := splitU64(fnPtr)
	cHi, cLo := splitU64(ctxPtr)
	wxExt.runTask.Invoke(fHi, fLo, cHi, cLo)
}

func backendSetLengthUnitsPerMeter(lu float32) {
	_ = b3wasm()
	wxExt.setLengthUnits.Invoke(float64(lu))
}

func backendGetLengthUnitsPerMeter() float32 {
	_ = b3wasm()
	return float32(wxExt.getLengthUnits.Invoke().Float())
}

func backendSetStallThreshold(s float32) {
	_ = b3wasm()
	wxExt.setStallThreshold.Invoke(float64(s))
}

func backendGetStallThreshold() float32 {
	_ = b3wasm()
	return float32(wxExt.getStallThreshold.Invoke().Float())
}

func backendWorldCount() int {
	_ = b3wasm()
	return wxExt.getWorldCount.Invoke().Int()
}

func backendMaxWorldCount() int {
	_ = b3wasm()
	return wxExt.getMaxWorldCount.Invoke().Int()
}

func backendSetAssertEnabled(enable bool) {
	_ = b3wasm()
	wxExt.setAssertEnabled.Invoke(boolInt(enable))
}

func backendSetLogEnabled(enable bool) {
	_ = b3wasm()
	wxExt.setLogEnabled.Invoke(boolInt(enable))
}

func backendSetAllocatorHooksEnabled(enable bool) bool {
	_ = b3wasm()
	return wxExt.setAllocHooksEnabled.Invoke(boolInt(enable)).Int() != 0
}

func backendGetTicks() uint64 {
	e := b3wasm()
	wxExt.getTicks.Invoke()
	e.readScratch(8)
	return getU64(0)
}

func backendGetMilliseconds(ticks uint64) float32 {
	_ = b3wasm()
	hi, lo := splitU64(ticks)
	return float32(wxExt.getMilliseconds.Invoke(hi, lo).Float())
}

func backendGetMillisecondsAndReset(ticks *uint64) float32 {
	e := b3wasm()
	hi, lo := splitU64(*ticks)
	ms := float32(wxExt.getMillisAndReset.Invoke(hi, lo).Float())
	e.readScratch(8)
	*ticks = getU64(0)
	return ms
}

func backendYield() {
	_ = b3wasm()
	wxExt.yieldFn.Invoke()
}

func backendSleep(ms int) {
	_ = b3wasm()
	wxExt.sleepFn.Invoke(ms)
}

func backendHash(seed uint32, data []byte) uint32 {
	e := b3wasm()
	if len(data) == 0 {
		return uint32(wxExt.hashFn.Invoke(int(seed), 0, 0).Int())
	}
	ptr := e.ensureBulk(len(data))
	if ptr == 0 {
		return seed
	}
	js.CopyBytesToJS(e.memView(ptr, len(data)), data)
	return uint32(wxExt.hashFn.Invoke(int(seed), int(ptr), len(data)).Int())
}

// World extensions

func backendWorldGetBounds(wid uint32) (AABB, error) {
	e := b3wasm()
	if wxExt.worldGetBounds.Invoke(int(wid)).Int() == 0 {
		return AABB{}, ErrInvalidWorld
	}
	e.readScratch(24)
	var out AABB
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 24), wasmBuf[:24])
	return out, nil
}

func backendWorldEnableSleeping(wid uint32, flag bool) error {
	_ = b3wasm()
	if wxExt.worldEnableSleeping.Invoke(int(wid), boolInt(flag)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldIsSleepingEnabled(wid uint32) (bool, error) {
	_ = b3wasm()
	rc := wxExt.worldIsSleepingEnabled.Invoke(int(wid)).Int()
	if rc < 0 {
		return false, ErrInvalidWorld
	}
	return rc != 0, nil
}

func backendWorldEnableContinuous(wid uint32, flag bool) error {
	_ = b3wasm()
	if wxExt.worldEnableContinuous.Invoke(int(wid), boolInt(flag)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldIsContinuousEnabled(wid uint32) (bool, error) {
	_ = b3wasm()
	rc := wxExt.worldIsContinuousEnabled.Invoke(int(wid)).Int()
	if rc < 0 {
		return false, ErrInvalidWorld
	}
	return rc != 0, nil
}

func backendWorldSetRestitutionThreshold(wid uint32, v float32) error {
	_ = b3wasm()
	if wxExt.worldSetRestThreshold.Invoke(int(wid), float64(v)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetRestitutionThreshold(wid uint32) (float32, error) {
	e := b3wasm()
	if wxExt.worldGetRestThreshold.Invoke(int(wid)).Int() == 0 {
		return 0, ErrInvalidWorld
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendWorldSetContactTuning(wid uint32, hertz, damping, speed float32) error {
	_ = b3wasm()
	if wxExt.worldSetContactTuning.Invoke(int(wid), float64(hertz), float64(damping), float64(speed)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldSetContactRecycleDistance(wid uint32, dist float32) error {
	_ = b3wasm()
	if wxExt.worldSetRecycleDist.Invoke(int(wid), float64(dist)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetContactRecycleDistance(wid uint32) (float32, error) {
	e := b3wasm()
	if wxExt.worldGetRecycleDist.Invoke(int(wid)).Int() == 0 {
		return 0, ErrInvalidWorld
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendWorldSetMaximumLinearSpeed(wid uint32, speed float32) error {
	_ = b3wasm()
	if wxExt.worldSetMaxLinSpeed.Invoke(int(wid), float64(speed)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetMaximumLinearSpeed(wid uint32) (float32, error) {
	e := b3wasm()
	if wxExt.worldGetMaxLinSpeed.Invoke(int(wid)).Int() == 0 {
		return 0, ErrInvalidWorld
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendWorldEnableWarmStarting(wid uint32, flag bool) error {
	_ = b3wasm()
	if wxExt.worldEnableWarmStarting.Invoke(int(wid), boolInt(flag)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldIsWarmStartingEnabled(wid uint32) (bool, error) {
	_ = b3wasm()
	rc := wxExt.worldIsWarmStarting.Invoke(int(wid)).Int()
	if rc < 0 {
		return false, ErrInvalidWorld
	}
	return rc != 0, nil
}

func backendWorldEnableSpeculative(wid uint32, flag bool) error {
	_ = b3wasm()
	if wxExt.worldEnableSpeculative.Invoke(int(wid), boolInt(flag)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetProfile(wid uint32) (Profile, error) {
	e := b3wasm()
	if wxExt.worldGetProfile.Invoke(int(wid)).Int() == 0 {
		return Profile{}, ErrInvalidWorld
	}
	e.readScratch(92)
	var out Profile
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 92), wasmBuf[:92])
	return out, nil
}

func backendWorldGetCounters(wid uint32) (Counters, error) {
	e := b3wasm()
	if wxExt.worldGetCounters.Invoke(int(wid)).Int() == 0 {
		return Counters{}, ErrInvalidWorld
	}
	e.readScratch(200)
	out := Counters{
		BodyCount:            int(getI32(0)),
		ShapeCount:           int(getI32(4)),
		ContactCount:         int(getI32(8)),
		JointCount:           int(getI32(12)),
		IslandCount:          int(getI32(16)),
		StackUsed:            int(getI32(20)),
		ArenaCapacity:        int(getI32(24)),
		StaticTreeHeight:     int(getI32(28)),
		TreeHeight:           int(getI32(32)),
		SATCallCount:         int(getI32(36)),
		SATCacheHitCount:     int(getI32(40)),
		ByteCount:            int(getI32(44)),
		TaskCount:            int(getI32(48)),
		AwakeContactCount:    int(getI32(180)),
		RecycledContactCount: int(getI32(184)),
		DistanceIterations:   int(getI32(188)),
		PushBackIterations:   int(getI32(192)),
		RootIterations:       int(getI32(196)),
	}
	for i := range 24 {
		out.ColorCounts[i] = int(getI32(52 + i*4))
	}
	for i := range 8 {
		out.ManifoldCounts[i] = int(getI32(148 + i*4))
	}
	return out, nil
}

func backendWorldGetMaxCapacity(wid uint32) (WorldCapacity, error) {
	e := b3wasm()
	if wxExt.worldGetMaxCapacity.Invoke(int(wid)).Int() == 0 {
		return WorldCapacity{}, ErrInvalidWorld
	}
	e.readScratch(20)
	return WorldCapacity{
		StaticShapeCount:  int(getI32(0)),
		DynamicShapeCount: int(getI32(4)),
		StaticBodyCount:   int(getI32(8)),
		DynamicBodyCount:  int(getI32(12)),
		ContactCount:      int(getI32(16)),
	}, nil
}

func backendWorldSetWorkerCount(wid uint32, _ int) error {
	_ = b3wasm()
	// Single-threaded WASM always runs with 1 worker context.
	if wxExt.worldSetWorkerCount.Invoke(int(wid), 1).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetWorkerCount(wid uint32) (int, error) {
	_ = b3wasm()
	n := wxExt.worldGetWorkerCount.Invoke(int(wid)).Int()
	if n < 0 {
		return 0, ErrInvalidWorld
	}
	return n, nil
}

func backendWorldSetCustomFilterEnabled(wid uint32, enable bool) error {
	_ = b3wasm()
	if wxExt.worldSetCustomFilter.Invoke(int(wid), boolInt(enable)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldSetPreSolveEnabled(wid uint32, enable bool) error {
	_ = b3wasm()
	if wxExt.worldSetPreSolve.Invoke(int(wid), boolInt(enable)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldSetFrictionCallbackEnabled(wid uint32, enable bool) error {
	_ = b3wasm()
	if wxExt.worldSetFrictionCb.Invoke(int(wid), boolInt(enable)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldSetRestitutionCallbackEnabled(wid uint32, enable bool) error {
	_ = b3wasm()
	if wxExt.worldSetRestitutionCb.Invoke(int(wid), boolInt(enable)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldExplode(wid uint32, def ExplosionDef) error {
	e := b3wasm()
	putU64(0, def.MaskBits)
	putF64(8, float64(def.Position.X))
	putF64(16, float64(def.Position.Y))
	putF64(24, float64(def.Position.Z))
	putF32(32, def.Radius)
	putF32(36, def.Falloff)
	putF32(40, def.ImpulsePerArea)
	e.writeScratch(44)
	if wxExt.worldExplode.Invoke(int(wid)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldRebuildStaticTree(wid uint32) error {
	_ = b3wasm()
	if wxExt.worldRebuildStaticTree.Invoke(int(wid)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldDumpMemoryStats(wid uint32) error {
	_ = b3wasm()
	if wxExt.worldDumpMemoryStats.Invoke(int(wid)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldDumpShapeBounds(wid uint32, bodyType int32) error {
	_ = b3wasm()
	if wxExt.worldDumpShapeBounds.Invoke(int(wid), int(bodyType)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldDumpAwake(wid uint32) error {
	_ = b3wasm()
	if wxExt.worldDumpAwake.Invoke(int(wid)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldDump(wid uint32) error {
	_ = b3wasm()
	if wxExt.worldDump.Invoke(int(wid)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

// Body extensions

func backendBodySetType(packed uint64, bodyType int32) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.bodySetType.Invoke(hi, lo, int(bodyType)).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusStaticRequired:
		return ErrStaticBodyRequired
	case wasmStatusInvalidConfig:
		return ErrInvalidConfig
	case wasmStatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidBody
	}
}

func backendBodySetName(packed uint64, name string) error {
	e := b3wasm()
	clear(wasmBuf[:64])
	copy(wasmBuf[:63], name)
	e.writeScratch(64)
	hi, lo := splitU64(packed)
	if wxExt.bodySetName.Invoke(hi, lo).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetName(packed uint64) (string, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetName.Invoke(hi, lo).Int() == 0 {
		return "", ErrInvalidBody
	}
	e.readScratch(64)
	return cBytesToString(wasmBuf[:64]), nil
}

func backendBodyGetLocalPoint(packed uint64, wp Pos) (Vec3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetLocalPoint.Invoke(hi, lo, float64(wp.X), float64(wp.Y), float64(wp.Z)).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func backendBodyGetWorldPoint(packed uint64, lp Vec3) (Pos, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetWorldPoint.Invoke(hi, lo, float64(lp.X), float64(lp.Y), float64(lp.Z)).Int() == 0 {
		return Pos{}, ErrInvalidBody
	}
	e.readScratch(24)
	return Pos{X: PosScalar(getF64(0)), Y: PosScalar(getF64(8)), Z: PosScalar(getF64(16))}, nil
}

func backendBodyGetLocalVector(packed uint64, wv Vec3) (Vec3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetLocalVector.Invoke(hi, lo, float64(wv.X), float64(wv.Y), float64(wv.Z)).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func backendBodyGetWorldVector(packed uint64, lv Vec3) (Vec3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetWorldVector.Invoke(hi, lo, float64(lv.X), float64(lv.Y), float64(lv.Z)).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func backendBodyGetLocalPointVelocity(packed uint64, lp Vec3) (Vec3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetLocalPointVel.Invoke(hi, lo, float64(lp.X), float64(lp.Y), float64(lp.Z)).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func backendBodyGetWorldPointVelocity(packed uint64, wp Pos) (Vec3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetWorldPointVel.Invoke(hi, lo, float64(wp.X), float64(wp.Y), float64(wp.Z)).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func backendBodyGetLocalRotationalInertia(packed uint64) (Matrix3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetLocalInertia.Invoke(hi, lo).Int() == 0 {
		return Matrix3{}, ErrInvalidBody
	}
	e.readScratch(36)
	var out Matrix3
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 36), wasmBuf[:36])
	return out, nil
}

func backendBodyGetInverseMass(packed uint64) (float32, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetInvMass.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidBody
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendBodyGetWorldInverseRotationalInertia(packed uint64) (Matrix3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetWorldInvInertia.Invoke(hi, lo).Int() == 0 {
		return Matrix3{}, ErrInvalidBody
	}
	e.readScratch(36)
	var out Matrix3
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 36), wasmBuf[:36])
	return out, nil
}

func backendBodyGetLocalCenterOfMass(packed uint64) (Vec3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetLocalCOM.Invoke(hi, lo).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func backendBodyGetMassData(packed uint64) (MassData, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetMassData.Invoke(hi, lo).Int() == 0 {
		return MassData{}, ErrInvalidBody
	}
	e.readScratch(52)
	var out MassData
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 52), wasmBuf[:52])
	return out, nil
}

func backendBodySetMassData(packed uint64, md MassData) error {
	e := b3wasm()
	copy(wasmBuf[:52], unsafe.Slice((*byte)(unsafe.Pointer(&md)), 52))
	e.writeScratch(52)
	hi, lo := splitU64(packed)
	switch wxExt.bodySetMassData.Invoke(hi, lo).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusInvalidConfig:
		return ErrInvalidConfig
	case wasmStatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidBody
	}
}

func backendBodyGetLinearDamping(packed uint64) (float32, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetLinDamping.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidBody
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendBodySetLinearDamping(packed uint64, d float32) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodySetLinDamping.Invoke(hi, lo, float64(d)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetAngularDamping(packed uint64) (float32, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetAngDamping.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidBody
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendBodySetAngularDamping(packed uint64, d float32) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodySetAngDamping.Invoke(hi, lo, float64(d)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetGravityScale(packed uint64) (float32, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetGravityScale.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidBody
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendBodySetGravityScale(packed uint64, s float32) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodySetGravityScale.Invoke(hi, lo, float64(s)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyEnableSleep(packed uint64, enable bool) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyEnableSleep.Invoke(hi, lo, boolInt(enable)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyIsSleepEnabled(packed uint64) (bool, error) {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	rc := wxExt.bodyIsSleepEnabled.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidBody
	}
	return rc != 0, nil
}

func backendBodyGetSleepThreshold(packed uint64) (float32, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetSleepThreshold.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidBody
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendBodySetSleepThreshold(packed uint64, t float32) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodySetSleepThreshold.Invoke(hi, lo, float64(t)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyIsEnabled(packed uint64) (bool, error) {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	rc := wxExt.bodyIsEnabled.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidBody
	}
	return rc != 0, nil
}

func backendBodyDisable(packed uint64) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyDisable.Invoke(hi, lo).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyEnable(packed uint64) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyEnable.Invoke(hi, lo).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetMotionLocks(packed uint64) (uint8, error) {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	rc := wxExt.bodyGetMotionLocks.Invoke(hi, lo).Int()
	if rc < 0 {
		return 0, ErrInvalidBody
	}
	return uint8(rc), nil
}

func backendBodySetMotionLocks(packed uint64, mask uint8) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.bodySetMotionLocks.Invoke(hi, lo, int(mask)).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidBody
	}
}

func backendBodyIsBullet(packed uint64) (bool, error) {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	rc := wxExt.bodyIsBullet.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidBody
	}
	return rc != 0, nil
}

func backendBodySetBullet(packed uint64, flag bool) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodySetBullet.Invoke(hi, lo, boolInt(flag)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyEnableContactRecycling(packed uint64, flag bool) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyEnableContactRecycle.Invoke(hi, lo, boolInt(flag)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyIsContactRecyclingEnabled(packed uint64) (bool, error) {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	rc := wxExt.bodyIsContactRecycle.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidBody
	}
	return rc != 0, nil
}

func backendBodyComputeAABB(packed uint64) (AABB, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyComputeAABB.Invoke(hi, lo).Int() == 0 {
		return AABB{}, ErrInvalidBody
	}
	e.readScratch(24)
	var out AABB
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 24), wasmBuf[:24])
	return out, nil
}

func backendBodyGetClosestPoint(packed uint64, t Vec3) (Vec3, float32, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.bodyGetClosestPoint.Invoke(hi, lo, float64(t.X), float64(t.Y), float64(t.Z)).Int() == 0 {
		return Vec3{}, 0, ErrInvalidBody
	}
	e.readScratch(16)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, getF32(12), nil
}

// Shape extensions

func backendShapeSetDensity(packed uint64, density float32, updateMass bool) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeSetDensity.Invoke(hi, lo, float64(density), boolInt(updateMass)).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidShape
	}
}

func backendShapeGetSurfaceMaterial(packed uint64) (SurfaceMaterial, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeGetSurfaceMat.Invoke(hi, lo).Int() {
	case wasmStatusOK:
		e.readScratch(40)
		return getWasmSurfaceMaterial(), nil
	case wasmStatusTypeMismatch:
		return SurfaceMaterial{}, ErrShapeTypeMismatch
	default:
		return SurfaceMaterial{}, ErrInvalidShape
	}
}

func backendShapeSetSurfaceMaterial(packed uint64, mat SurfaceMaterial) error {
	e := b3wasm()
	putWasmSurfaceMaterial(mat)
	e.writeScratch(40)
	hi, lo := splitU64(packed)
	switch wxExt.shapeSetSurfaceMat.Invoke(hi, lo).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusTypeMismatch:
		return ErrShapeTypeMismatch
	default:
		return ErrInvalidShape
	}
}

func backendShapeGetMeshMaterialCount(packed uint64) (int, error) {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	n := wxExt.shapeGetMeshMatCount.Invoke(hi, lo).Int()
	if n < 0 {
		return 0, ErrInvalidShape
	}
	return n, nil
}

func backendShapeGetMeshSurfaceMaterial(packed uint64, idx int32) (SurfaceMaterial, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeGetMeshSurfaceMat.Invoke(hi, lo, int(idx)).Int() {
	case wasmStatusOK:
		e.readScratch(40)
		return getWasmSurfaceMaterial(), nil
	case wasmStatusInvalidConfig:
		return SurfaceMaterial{}, ErrInvalidConfig
	default:
		return SurfaceMaterial{}, ErrInvalidShape
	}
}

func backendShapeSetMeshMaterial(packed uint64, idx int32, mat SurfaceMaterial) error {
	e := b3wasm()
	putWasmSurfaceMaterial(mat)
	e.writeScratch(40)
	hi, lo := splitU64(packed)
	switch wxExt.shapeSetMeshMat.Invoke(hi, lo, int(idx)).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusTypeMismatch:
		return ErrShapeTypeMismatch
	case wasmStatusInvalidConfig:
		return ErrInvalidConfig
	default:
		return ErrInvalidShape
	}
}

func backendShapeGetFilter(packed uint64) (Filter, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.shapeGetFilter.Invoke(hi, lo).Int() == 0 {
		return Filter{}, ErrInvalidShape
	}
	e.readScratch(20)
	return Filter{
		CategoryBits: getU64(0),
		MaskBits:     getU64(8),
		GroupIndex:   getI32(16),
	}, nil
}

func backendShapeSetFilter(packed uint64, f Filter, invokeContacts bool) error {
	e := b3wasm()
	putU64(0, f.CategoryBits)
	putU64(8, f.MaskBits)
	putI32(16, f.GroupIndex)
	e.writeScratch(20)
	hi, lo := splitU64(packed)
	if wxExt.shapeSetFilter.Invoke(hi, lo, boolInt(invokeContacts)).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeEnablePreSolveEvents(packed uint64, flag bool) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.shapeEnablePreSolve.Invoke(hi, lo, boolInt(flag)).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeArePreSolveEventsEnabled(packed uint64) (bool, error) {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	rc := wxExt.shapeArePreSolve.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidShape
	}
	return rc != 0, nil
}

func backendShapeRayCast(s Shape, origin Pos, translation Vec3) (RayResult, error) {
	e := b3wasm()
	putF64(0, float64(origin.X))
	putF64(8, float64(origin.Y))
	putF64(16, float64(origin.Z))
	putF32(24, translation.X)
	putF32(28, translation.Y)
	putF32(32, translation.Z)
	e.writeScratch(36)
	hi, lo := splitU64(s.packed())
	rc := wxExt.shapeRayCast.Invoke(hi, lo).Int()
	if rc == 0 {
		return RayResult{}, ErrInvalidShape
	}
	if rc == 1 {
		return RayResult{Hit: false}, nil
	}
	e.readScratch(64)
	return RayResult{
		Hit:            true,
		Shape:          s,
		Point:          Pos{X: PosScalar(getF64(8)), Y: PosScalar(getF64(16)), Z: PosScalar(getF64(24))},
		Normal:         Vec3{X: getF32(32), Y: getF32(36), Z: getF32(40)},
		Fraction:       getF32(44),
		UserMaterialID: getU64(48),
		TriangleIndex:  getI32(56),
		ChildIndex:     getI32(60),
	}, nil
}

func backendShapeGetSphere(packed uint64) (Sphere, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeGetSphere.Invoke(hi, lo).Int() {
	case wasmStatusOK:
		e.readScratch(16)
		return Sphere{
			Center: Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)},
			Radius: getF32(12),
		}, nil
	case wasmStatusTypeMismatch:
		return Sphere{}, ErrShapeTypeMismatch
	default:
		return Sphere{}, ErrInvalidShape
	}
}

func backendShapeGetCapsule(packed uint64) (Capsule, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeGetCapsule.Invoke(hi, lo).Int() {
	case wasmStatusOK:
		e.readScratch(28)
		return Capsule{
			Center1: Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)},
			Center2: Vec3{X: getF32(12), Y: getF32(16), Z: getF32(20)},
			Radius:  getF32(24),
		}, nil
	case wasmStatusTypeMismatch:
		return Capsule{}, ErrShapeTypeMismatch
	default:
		return Capsule{}, ErrInvalidShape
	}
}

func backendShapeGetMeshScale(packed uint64) (Vec3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeGetMeshScale.Invoke(hi, lo).Int() {
	case wasmStatusOK:
		e.readScratch(12)
		return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
	case wasmStatusTypeMismatch:
		return Vec3{}, ErrShapeTypeMismatch
	default:
		return Vec3{}, ErrInvalidShape
	}
}

func backendShapeSetSphere(packed uint64, sp Sphere) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.shapeSetSphere.Invoke(hi, lo, float64(sp.Center.X), float64(sp.Center.Y), float64(sp.Center.Z), float64(sp.Radius)).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeSetCapsule(packed uint64, cp Capsule) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.shapeSetCapsule.Invoke(
		hi, lo,
		float64(cp.Center1.X), float64(cp.Center1.Y), float64(cp.Center1.Z),
		float64(cp.Center2.X), float64(cp.Center2.Y), float64(cp.Center2.Z),
		float64(cp.Radius),
	).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeSetHullLocked(packed uint64, hullSlot int32) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeSetHull.Invoke(hi, lo, int(hullSlot)).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidShape
	}
}

func backendShapeSetMeshLocked(packed uint64, meshSlot int32, scale Vec3) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeSetMesh.Invoke(hi, lo, int(meshSlot), float64(scale.X), float64(scale.Y), float64(scale.Z)).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusStaticRequired:
		return ErrStaticBodyRequired
	case wasmStatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidShape
	}
}

func backendShapeGetAABB(packed uint64) (AABB, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.shapeGetAABB.Invoke(hi, lo).Int() == 0 {
		return AABB{}, ErrInvalidShape
	}
	e.readScratch(24)
	var out AABB
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 24), wasmBuf[:24])
	return out, nil
}

func backendShapeComputeMassData(packed uint64) (MassData, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.shapeComputeMassData.Invoke(hi, lo).Int() == 0 {
		return MassData{}, ErrInvalidShape
	}
	e.readScratch(52)
	var out MassData
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&out)), 52), wasmBuf[:52])
	return out, nil
}

func backendShapeGetClosestPoint(packed uint64, t Vec3) (Vec3, error) {
	e := b3wasm()
	hi, lo := splitU64(packed)
	switch wxExt.shapeGetClosestPoint.Invoke(hi, lo, float64(t.X), float64(t.Y), float64(t.Z)).Int() {
	case wasmStatusOK:
		e.readScratch(12)
		return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
	case wasmStatusTypeMismatch:
		return Vec3{}, ErrShapeTypeMismatch
	default:
		return Vec3{}, ErrInvalidShape
	}
}

func backendShapeApplyWind(packed uint64, wind Vec3, drag, lift, maxSpeed float32, wake bool) error {
	_ = b3wasm()
	hi, lo := splitU64(packed)
	if wxExt.shapeApplyWind.Invoke(
		hi, lo,
		float64(wind.X), float64(wind.Y), float64(wind.Z),
		float64(drag), float64(lift), float64(maxSpeed),
		boolInt(wake),
	).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

//go:build js && wasm

package box3d

import (
	"encoding/binary"
	"math"
	"sync"
	"syscall/js"
	"unsafe"
)

// wasmContactHeader matches bridge.h's box3d_contact_header byte-for-byte (44 bytes).
type wasmContactHeader struct {
	Contact       Contact
	ShapeA        Shape
	ShapeB        Shape
	ManifoldStart int32
	ManifoldCount int32
}

// Compile-time layout assertions matching bridge.h's flat WASM32 structs.
var (
	_ [unsafe.Sizeof(Body{}) - 12]byte
	_ [12 - unsafe.Sizeof(Body{})]byte
	_ [unsafe.Sizeof(Shape{}) - 12]byte
	_ [12 - unsafe.Sizeof(Shape{})]byte
	_ [unsafe.Sizeof(Contact{}) - 12]byte
	_ [12 - unsafe.Sizeof(Contact{})]byte
	_ [unsafe.Sizeof(Transform{}) - wasmTransformSize]byte
	_ [wasmTransformSize - unsafe.Sizeof(Transform{})]byte
	_ [unsafe.Sizeof(Vec3{}) - 12]byte
	_ [12 - unsafe.Sizeof(Vec3{})]byte
	_ [unsafe.Sizeof(BodyMoveEvent{}) - wasmBodyMoveEventSize]byte
	_ [wasmBodyMoveEventSize - unsafe.Sizeof(BodyMoveEvent{})]byte
	_ [unsafe.Sizeof(SensorBeginTouchEvent{}) - 24]byte
	_ [24 - unsafe.Sizeof(SensorBeginTouchEvent{})]byte
	_ [unsafe.Sizeof(SensorEndTouchEvent{}) - 24]byte
	_ [24 - unsafe.Sizeof(SensorEndTouchEvent{})]byte
	_ [unsafe.Sizeof(ContactBeginTouchEvent{}) - 36]byte
	_ [36 - unsafe.Sizeof(ContactBeginTouchEvent{})]byte
	_ [unsafe.Sizeof(ContactEndTouchEvent{}) - 36]byte
	_ [36 - unsafe.Sizeof(ContactEndTouchEvent{})]byte
	_ [unsafe.Sizeof(ContactHitEvent{}) - wasmContactHitEventSize]byte
	_ [wasmContactHitEventSize - unsafe.Sizeof(ContactHitEvent{})]byte
	_ [unsafe.Sizeof(ManifoldPoint{}) - 56]byte
	_ [56 - unsafe.Sizeof(ManifoldPoint{})]byte
	_ [unsafe.Sizeof(Manifold{}) - 268]byte
	_ [268 - unsafe.Sizeof(Manifold{})]byte
	_ [unsafe.Sizeof(wasmContactHeader{}) - 44]byte
	_ [44 - unsafe.Sizeof(wasmContactHeader{})]byte
)

const (
	wasmStatusOK              = 0
	wasmStatusInvalidID       = 1
	wasmStatusInvalidGeometry = 2
	wasmStatusStaticRequired  = 3
	wasmStatusInvalidConfig   = 4
	wasmStatusWorldLocked     = 5
	wasmStatusTypeMismatch    = 6
)

type wasmExports struct {
	mem        js.Value
	u8Ctor     js.Value
	scratchPtr uint32

	alloc          js.Value
	free           js.Value
	stageMaterials js.Value

	getVersion        js.Value
	isDoublePrecision js.Value
	getByteCount      js.Value

	createWorld           js.Value
	destroyWorld          js.Value
	worldStep             js.Value
	worldGetGravity       js.Value
	worldSetGravity       js.Value
	worldGetAwakeCount    js.Value
	worldGetTransforms    js.Value
	worldCastRayClosest   js.Value
	createBody            js.Value
	destroyBody           js.Value
	bodyIsValid           js.Value
	bodyGetType           js.Value
	bodyGetTransform      js.Value
	bodySetTransform      js.Value
	bodySetTargetXf       js.Value
	bodyGetWorldCOM       js.Value
	bodyGetLinVel         js.Value
	bodySetLinVel         js.Value
	bodyGetAngVel         js.Value
	bodySetAngVel         js.Value
	bodyApplyForce        js.Value
	bodyApplyForceCenter  js.Value
	bodyApplyTorque       js.Value
	bodyApplyLinImp       js.Value
	bodyApplyLinImpCenter js.Value
	bodyApplyAngImp       js.Value
	bodyIsAwake           js.Value
	bodySetAwake          js.Value
	bodyGetMass           js.Value
	bodyApplyMassShapes   js.Value

	createBoxShape     js.Value
	createSphereShape  js.Value
	createCapsuleShape js.Value

	hullBuildAt                js.Value
	hullFreeAt                 js.Value
	hullGetStats               js.Value
	createHullShape            js.Value
	createTransformedHullShape js.Value

	meshBuildAt     js.Value
	meshFreeAt      js.Value
	meshGetStats    js.Value
	createMeshShape js.Value

	heightFieldBuildAt     js.Value
	heightFieldFreeAt      js.Value
	heightFieldGetCounts   js.Value
	createHeightFieldShape js.Value

	destroyShape        js.Value
	shapeIsValid        js.Value
	shapeGetType        js.Value
	shapeGetBody        js.Value
	shapeGetDensity     js.Value
	shapeGetFriction    js.Value
	shapeSetFriction    js.Value
	shapeGetRestitution js.Value
	shapeSetRestitution js.Value

	worldGetHitThreshold  js.Value
	worldSetHitThreshold  js.Value
	worldReadBodyEvents   js.Value
	worldReadSensorEvents js.Value
	worldReadContactEvs   js.Value

	bodyEnableHitEvents js.Value
	bodyGetShapeCount   js.Value
	bodyReadShapes      js.Value
	bodyGetContactCap   js.Value
	bodyReadContactData js.Value

	shapeIsSensor           js.Value
	shapeEnableSensorEvs    js.Value
	shapeAreSensorEvs       js.Value
	shapeEnableContactEvs   js.Value
	shapeAreContactEvs      js.Value
	shapeEnableHitEvs       js.Value
	shapeAreHitEvs          js.Value
	shapeGetSensorCap       js.Value
	shapeReadSensorOverlaps js.Value
	shapeGetContactCap      js.Value
	shapeReadContactData    js.Value

	contactIsValid  js.Value
	contactReadData js.Value
}

var (
	wasmOnce sync.Once
	wx       wasmExports
	wasmBuf  [512]byte

	xfBodiesPtr uint32
	xfOutPtr    uint32
	xfCap       int

	bulkPtr uint32
	bulkCap int
)

func b3wasm() *wasmExports {
	wasmOnce.Do(func() {
		mod := js.Global().Get("__box3d")
		if mod.IsUndefined() || mod.IsNull() {
			panic("box3d: globalThis.__box3d is not initialized; load box3d-shim.js before running app.wasm")
		}
		wx = wasmExports{
			mem:                        mod.Get("memory"),
			u8Ctor:                     js.Global().Get("Uint8Array"),
			alloc:                      mod.Get("box3d_wasm_alloc"),
			free:                       mod.Get("box3d_wasm_free"),
			stageMaterials:             mod.Get("box3d_wasm_stage_materials"),
			getVersion:                 mod.Get("box3d_wasm_get_version"),
			isDoublePrecision:          mod.Get("box3d_wasm_is_double_precision"),
			getByteCount:               mod.Get("box3d_wasm_get_byte_count"),
			createWorld:                mod.Get("box3d_wasm_create_world"),
			destroyWorld:               mod.Get("box3d_wasm_destroy_world"),
			worldStep:                  mod.Get("box3d_wasm_world_step"),
			worldGetGravity:            mod.Get("box3d_wasm_world_get_gravity"),
			worldSetGravity:            mod.Get("box3d_wasm_world_set_gravity"),
			worldGetAwakeCount:         mod.Get("box3d_wasm_world_get_awake_body_count"),
			worldGetTransforms:         mod.Get("box3d_wasm_world_get_transforms"),
			worldCastRayClosest:        mod.Get("box3d_wasm_world_cast_ray_closest"),
			createBody:                 mod.Get("box3d_wasm_create_body"),
			destroyBody:                mod.Get("box3d_wasm_destroy_body"),
			bodyIsValid:                mod.Get("box3d_wasm_body_is_valid"),
			bodyGetType:                mod.Get("box3d_wasm_body_get_type"),
			bodyGetTransform:           mod.Get("box3d_wasm_body_get_transform"),
			bodySetTransform:           mod.Get("box3d_wasm_body_set_transform"),
			bodySetTargetXf:            mod.Get("box3d_wasm_body_set_target_transform"),
			bodyGetWorldCOM:            mod.Get("box3d_wasm_body_get_world_center"),
			bodyGetLinVel:              mod.Get("box3d_wasm_body_get_linear_velocity"),
			bodySetLinVel:              mod.Get("box3d_wasm_body_set_linear_velocity"),
			bodyGetAngVel:              mod.Get("box3d_wasm_body_get_angular_velocity"),
			bodySetAngVel:              mod.Get("box3d_wasm_body_set_angular_velocity"),
			bodyApplyForce:             mod.Get("box3d_wasm_body_apply_force"),
			bodyApplyForceCenter:       mod.Get("box3d_wasm_body_apply_force_to_center"),
			bodyApplyTorque:            mod.Get("box3d_wasm_body_apply_torque"),
			bodyApplyLinImp:            mod.Get("box3d_wasm_body_apply_linear_impulse"),
			bodyApplyLinImpCenter:      mod.Get("box3d_wasm_body_apply_linear_impulse_to_center"),
			bodyApplyAngImp:            mod.Get("box3d_wasm_body_apply_angular_impulse"),
			bodyIsAwake:                mod.Get("box3d_wasm_body_is_awake"),
			bodySetAwake:               mod.Get("box3d_wasm_body_set_awake"),
			bodyGetMass:                mod.Get("box3d_wasm_body_get_mass"),
			bodyApplyMassShapes:        mod.Get("box3d_wasm_body_apply_mass_from_shapes"),
			createBoxShape:             mod.Get("box3d_wasm_create_box_shape"),
			createSphereShape:          mod.Get("box3d_wasm_create_sphere_shape"),
			createCapsuleShape:         mod.Get("box3d_wasm_create_capsule_shape"),
			hullBuildAt:                mod.Get("box3d_wasm_hull_build_at"),
			hullFreeAt:                 mod.Get("box3d_wasm_hull_free_at"),
			hullGetStats:               mod.Get("box3d_wasm_hull_get_stats"),
			createHullShape:            mod.Get("box3d_wasm_create_hull_shape"),
			createTransformedHullShape: mod.Get("box3d_wasm_create_transformed_hull_shape"),
			meshBuildAt:                mod.Get("box3d_wasm_mesh_build_at"),
			meshFreeAt:                 mod.Get("box3d_wasm_mesh_free_at"),
			meshGetStats:               mod.Get("box3d_wasm_mesh_get_stats"),
			createMeshShape:            mod.Get("box3d_wasm_create_mesh_shape"),
			heightFieldBuildAt:         mod.Get("box3d_wasm_height_field_build_at"),
			heightFieldFreeAt:          mod.Get("box3d_wasm_height_field_free_at"),
			heightFieldGetCounts:       mod.Get("box3d_wasm_height_field_get_counts"),
			createHeightFieldShape:     mod.Get("box3d_wasm_create_height_field_shape"),
			destroyShape:               mod.Get("box3d_wasm_destroy_shape"),
			shapeIsValid:               mod.Get("box3d_wasm_shape_is_valid"),
			shapeGetType:               mod.Get("box3d_wasm_shape_get_type"),
			shapeGetBody:               mod.Get("box3d_wasm_shape_get_body"),
			shapeGetDensity:            mod.Get("box3d_wasm_shape_get_density"),
			shapeGetFriction:           mod.Get("box3d_wasm_shape_get_friction"),
			shapeSetFriction:           mod.Get("box3d_wasm_shape_set_friction"),
			shapeGetRestitution:        mod.Get("box3d_wasm_shape_get_restitution"),
			shapeSetRestitution:        mod.Get("box3d_wasm_shape_set_restitution"),
			worldGetHitThreshold:       mod.Get("box3d_wasm_world_get_hit_event_threshold"),
			worldSetHitThreshold:       mod.Get("box3d_wasm_world_set_hit_event_threshold"),
			worldReadBodyEvents:        mod.Get("box3d_wasm_world_read_body_events"),
			worldReadSensorEvents:      mod.Get("box3d_wasm_world_read_sensor_events"),
			worldReadContactEvs:        mod.Get("box3d_wasm_world_read_contact_events"),
			bodyEnableHitEvents:        mod.Get("box3d_wasm_body_enable_hit_events"),
			bodyGetShapeCount:          mod.Get("box3d_wasm_body_get_shape_count"),
			bodyReadShapes:             mod.Get("box3d_wasm_body_read_shapes"),
			bodyGetContactCap:          mod.Get("box3d_wasm_body_get_contact_capacity"),
			bodyReadContactData:        mod.Get("box3d_wasm_body_read_contact_data"),
			shapeIsSensor:              mod.Get("box3d_wasm_shape_is_sensor"),
			shapeEnableSensorEvs:       mod.Get("box3d_wasm_shape_enable_sensor_events"),
			shapeAreSensorEvs:          mod.Get("box3d_wasm_shape_are_sensor_events_enabled"),
			shapeEnableContactEvs:      mod.Get("box3d_wasm_shape_enable_contact_events"),
			shapeAreContactEvs:         mod.Get("box3d_wasm_shape_are_contact_events_enabled"),
			shapeEnableHitEvs:          mod.Get("box3d_wasm_shape_enable_hit_events"),
			shapeAreHitEvs:             mod.Get("box3d_wasm_shape_are_hit_events_enabled"),
			shapeGetSensorCap:          mod.Get("box3d_wasm_shape_get_sensor_capacity"),
			shapeReadSensorOverlaps:    mod.Get("box3d_wasm_shape_read_sensor_overlaps"),
			shapeGetContactCap:         mod.Get("box3d_wasm_shape_get_contact_capacity"),
			shapeReadContactData:       mod.Get("box3d_wasm_shape_read_contact_data"),
			contactIsValid:             mod.Get("box3d_wasm_contact_is_valid"),
			contactReadData:            mod.Get("box3d_wasm_contact_read_data"),
		}
		wx.scratchPtr = uint32(mod.Get("box3d_wasm_scratch").Invoke().Int())
		gotDouble := wx.isDoublePrecision.Invoke().Int() != 0
		if gotDouble != expectedDoublePrecision {
			if expectedDoublePrecision {
				panic("box3d: Go binary built with -tags=box3d_double requires box3d_double.wasm on globalThis.__box3d")
			}
			panic("box3d: single-precision Go binary cannot use box3d_double.wasm (build Go with -tags=box3d_double or load box3d.wasm)")
		}
		initWasmExtExports(mod)
	})
	return &wx
}

func (e *wasmExports) memView(ptr uint32, length int) js.Value {
	return e.u8Ctor.New(e.mem.Get("buffer"), int(ptr), length)
}

func (e *wasmExports) writeScratch(n int) {
	js.CopyBytesToJS(e.memView(e.scratchPtr, n), wasmBuf[:n])
}

func (e *wasmExports) readScratch(n int) {
	js.CopyBytesToGo(wasmBuf[:n], e.memView(e.scratchPtr, n))
}

func (e *wasmExports) mallocBytes(src []byte) uint32 {
	ptr := uint32(e.alloc.Invoke(len(src)).Int())
	if ptr == 0 {
		return 0
	}
	js.CopyBytesToJS(e.memView(ptr, len(src)), src)
	return ptr
}

func putF32(off int, v float32) {
	binary.LittleEndian.PutUint32(wasmBuf[off:off+4], math.Float32bits(v))
}

func putF64(off int, v float64) {
	binary.LittleEndian.PutUint64(wasmBuf[off:off+8], math.Float64bits(v))
}

func putI32(off int, v int32) {
	binary.LittleEndian.PutUint32(wasmBuf[off:off+4], uint32(v))
}

func putU32(off int, v uint32) {
	binary.LittleEndian.PutUint32(wasmBuf[off:off+4], v)
}

func putU64(off int, v uint64) {
	binary.LittleEndian.PutUint64(wasmBuf[off:off+8], v)
}

func putBool(off int, v bool) {
	if v {
		wasmBuf[off] = 1
	} else {
		wasmBuf[off] = 0
	}
}

func getF32(off int) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(wasmBuf[off : off+4]))
}

func getF64(off int) float64 {
	return math.Float64frombits(binary.LittleEndian.Uint64(wasmBuf[off : off+8]))
}

func getI32(off int) int32 {
	return int32(binary.LittleEndian.Uint32(wasmBuf[off : off+4]))
}

func getU16(off int) uint16 {
	return binary.LittleEndian.Uint16(wasmBuf[off : off+2])
}

func getU64(off int) uint64 {
	return binary.LittleEndian.Uint64(wasmBuf[off : off+8])
}

func splitU64(v uint64) (int, int) {
	return int(uint32(v >> 32)), int(uint32(v))
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func backendHullFreeAt(slot int32)        { b3wasm().hullFreeAt.Invoke(int(slot)) }
func backendMeshFreeAt(slot int32)        { b3wasm().meshFreeAt.Invoke(int(slot)) }
func backendHeightFieldFreeAt(slot int32) { b3wasm().heightFieldFreeAt.Invoke(int(slot)) }

// GetVersion returns the semantic version of the vendored Box3D library.
func GetVersion() Version {
	e := b3wasm()
	e.getVersion.Invoke()
	e.readScratch(12)
	return Version{
		Major:    int(getI32(0)),
		Minor:    int(getI32(4)),
		Revision: int(getI32(8)),
	}
}

// IsDoublePrecision reports whether Box3D was compiled in large-world
// BOX3D_DOUBLE_PRECISION mode.
func IsDoublePrecision() bool {
	return b3wasm().isDoublePrecision.Invoke().Int() != 0
}

// AllocatedByteCount returns the current number of live heap bytes allocated by
// the underlying Box3D C engine (b3GetByteCount).
func AllocatedByteCount() int {
	return b3wasm().getByteCount.Invoke().Int()
}

// NewWorld creates a new Box3D simulation world from def (initialized via DefaultWorldDef).
func NewWorld(def WorldDef) (World, error) {
	if err := validateWorldDef(def); err != nil {
		return World{}, err
	}
	e := b3wasm()

	worldMu.Lock()
	defer worldMu.Unlock()

	expectedW0 := peekFreeWorld0Locked()
	if expectedW0 < 0 {
		return World{}, ErrWorldLimitReached
	}

	putF32(0, def.Gravity.X)
	putF32(4, def.Gravity.Y)
	putF32(8, def.Gravity.Z)
	putF32(12, def.RestitutionThreshold)
	putF32(16, def.HitEventThreshold)
	putF32(20, def.ContactHertz)
	putF32(24, def.ContactDampingRatio)
	putF32(28, def.ContactSpeed)
	putF32(32, def.MaximumLinearSpeed)
	// Single-threaded WebAssembly always executes on 1 worker thread.
	putU32(36, 1)
	putBool(40, def.EnableSleep)
	putBool(41, def.EnableContinuous)
	putBool(42, def.FrictionCallback != nil)
	putBool(43, def.RestitutionCallback != nil)
	putBool(44, def.EnqueueTask != nil)
	putBool(45, def.CreateDebugShape != nil || def.DestroyDebugShape != nil)
	putBool(46, def.EnableRestitutionPropagation)
	putBool(47, false)
	putI32(48, expectedW0)
	putI32(52, int32(def.Capacity.StaticShapeCount))
	putI32(56, int32(def.Capacity.DynamicShapeCount))
	putI32(60, int32(def.Capacity.StaticBodyCount))
	putI32(64, int32(def.Capacity.DynamicBodyCount))
	putI32(68, int32(def.Capacity.ContactCount))
	putF32(72, def.IsotropicInertiaTolerance)
	putI32(76, int32(def.RestitutionIterations))
	e.writeScratch(80)

	packed := uint32(e.createWorld.Invoke().Int())
	if packed == 0 {
		return World{}, ErrWorldLimitReached
	}
	w := LoadWorld(packed)
	registerLiveWorld(w)
	initWorldStateAfterCreate(w, def)
	return w, nil
}

// IsValid reports whether w refers to a currently allocated simulation world.
func (w World) IsValid() bool {
	return isWorldLive(w)
}

// Destroy releases the simulation world and all of its bodies, shapes, and joints.
func (w World) Destroy() error {
	worldMu.Lock()
	defer worldMu.Unlock()

	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	w0 := w.index1 - 1
	if isPlayerOwnedWorld(w0) {
		return ErrInvalidConfig
	}
	if isWorldMutationLocked(w0) {
		return ErrWorldLocked
	}
	b3wasm().destroyWorld.Invoke(int(w.Store()))
	detachWorldRecordingOnDestroy(w0)
	unregisterLiveWorld(w)
	clearWorldStateOnDestroy(w0)
	releaseShapeAssetsOnWorldDestroy(w0)
	return nil
}

// Step advances the simulation by dt seconds using substeps solver sub-iterations.
func (w World) Step(dt float32, substeps int) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	w0 := w.index1 - 1
	if isWorldStepBlocked(w0) {
		return ErrWorldLocked
	}
	if err := validateStep(dt, substeps); err != nil {
		return err
	}
	beginWorldStep(w0)
	defer endWorldStep(w0)
	if b3wasm().worldStep.Invoke(int(w.Store()), float64(dt), substeps).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

// Gravity returns the world's gravity vector in m/s^2.
func (w World) Gravity() (Vec3, error) {
	if !isWorldLive(w) {
		return Vec3{}, ErrInvalidWorld
	}
	e := b3wasm()
	if e.worldGetGravity.Invoke(int(w.Store())).Int() == 0 {
		return Vec3{}, ErrInvalidWorld
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

// SetGravity updates the world's gravity vector in m/s^2.
func (w World) SetGravity(gravity Vec3) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if err := validateGravity(gravity); err != nil {
		return err
	}
	if b3wasm().worldSetGravity.Invoke(int(w.Store()), float64(gravity.X), float64(gravity.Y), float64(gravity.Z)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

// AwakeBodyCount returns the number of currently awake bodies in w.
func (w World) AwakeBodyCount() (int, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	n := b3wasm().worldGetAwakeCount.Invoke(int(w.Store())).Int()
	if n < 0 {
		return 0, ErrInvalidWorld
	}
	return n, nil
}

// Transforms reads the world-space Transform of every body in bodies into out[:len(bodies)]
// in a single batched WASM call.
func (w World) Transforms(bodies []Body, out []Transform) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if len(out) < len(bodies) {
		return ErrBufferTooSmall
	}
	n := len(bodies)
	if n == 0 {
		return nil
	}

	e := b3wasm()
	if n > xfCap {
		if xfBodiesPtr != 0 {
			e.free.Invoke(int(xfBodiesPtr))
		}
		if xfOutPtr != 0 {
			e.free.Invoke(int(xfOutPtr))
		}
		newCap := max(n, max(64, xfCap*2))
		xfBodiesPtr = uint32(e.alloc.Invoke(newCap * 12).Int())
		xfOutPtr = uint32(e.alloc.Invoke(newCap * wasmTransformSize).Int())
		if xfBodiesPtr == 0 || xfOutPtr == 0 {
			xfCap = 0
			return ErrInvalidWorld
		}
		xfCap = newCap
	}

	rawBodies := unsafe.Slice((*byte)(unsafe.Pointer(&bodies[0])), n*12)
	js.CopyBytesToJS(e.memView(xfBodiesPtr, n*12), rawBodies)

	badIdx := e.worldGetTransforms.Invoke(int(w.Store()), int(xfBodiesPtr), int(xfOutPtr), n).Int()
	if badIdx >= 0 {
		return ErrInvalidBody
	}

	rawOut := unsafe.Slice((*byte)(unsafe.Pointer(&out[0])), n*wasmTransformSize)
	js.CopyBytesToGo(rawOut, e.memView(xfOutPtr, n*wasmTransformSize))
	return nil
}

// CastRayClosest casts a ray from origin along translation and returns the closest hit.
func (w World) CastRayClosest(origin Pos, translation Vec3, filter QueryFilter) (RayResult, error) {
	if !isWorldLive(w) {
		return RayResult{}, ErrInvalidWorld
	}
	if err := isBoundedRay(origin, translation); err != nil {
		return RayResult{}, err
	}
	if filter.ID != 0 || filter.Name != "" {
		return backendWorldCastRayClosestEx(w, origin, translation, filter)
	}
	e := b3wasm()
	putF64(0, float64(origin.X))
	putF64(8, float64(origin.Y))
	putF64(16, float64(origin.Z))
	putF32(24, translation.X)
	putF32(28, translation.Y)
	putF32(32, translation.Z)
	putU32(36, 0)
	putU64(40, filter.CategoryBits)
	putU64(48, filter.MaskBits)
	e.writeScratch(56)

	rc := e.worldCastRayClosest.Invoke(int(w.Store())).Int()
	if rc == 0 {
		return RayResult{}, ErrInvalidWorld
	}
	if rc == 1 {
		e.readScratch(72)
		return RayResult{
			Hit:        false,
			NodeVisits: getI32(64),
			LeafVisits: getI32(68),
		}, nil
	}
	e.readScratch(72)
	shapeIndex1 := getI32(0)
	shapeWorld0 := getU16(4)
	shapeGen := getU16(6)
	packedShape := (uint64(uint32(shapeIndex1)) << 32) | (uint64(shapeWorld0) << 16) | uint64(shapeGen)
	return RayResult{
		Hit:            true,
		Shape:          makeShape(packedShape, w.generation),
		Point:          Pos{X: PosScalar(getF64(8)), Y: PosScalar(getF64(16)), Z: PosScalar(getF64(24))},
		Normal:         Vec3{X: getF32(32), Y: getF32(36), Z: getF32(40)},
		Fraction:       getF32(44),
		UserMaterialID: getU64(48),
		TriangleIndex:  getI32(56),
		ChildIndex:     getI32(60),
		NodeVisits:     getI32(64),
		LeafVisits:     getI32(68),
	}, nil
}

// CreateBody creates a rigid body in w from def (initialized via DefaultBodyDef).
func (w World) CreateBody(def BodyDef) (Body, error) {
	if !isWorldLive(w) {
		return Body{}, ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return Body{}, ErrWorldLocked
	}
	if err := validateBodyDef(def); err != nil {
		return Body{}, err
	}
	e := b3wasm()
	putI32(0, int32(def.Type))
	putI32(4, 0)
	putF64(8, float64(def.Position.X))
	putF64(16, float64(def.Position.Y))
	putF64(24, float64(def.Position.Z))
	putF32(32, def.Rotation.X)
	putF32(36, def.Rotation.Y)
	putF32(40, def.Rotation.Z)
	putF32(44, def.Rotation.W)
	putF32(48, def.LinearVelocity.X)
	putF32(52, def.LinearVelocity.Y)
	putF32(56, def.LinearVelocity.Z)
	putF32(60, def.AngularVelocity.X)
	putF32(64, def.AngularVelocity.Y)
	putF32(68, def.AngularVelocity.Z)
	putF32(72, def.LinearDamping)
	putF32(76, def.AngularDamping)
	putF32(80, def.GravityScale)
	putF32(84, def.SleepThreshold)
	putBool(88, def.FixedRotation) // bytes 89..93 are unused
	putBool(94, def.EnableSleep)
	putBool(95, def.IsAwake)
	putBool(96, def.IsBullet)
	putBool(97, def.IsEnabled)
	putBool(98, def.AllowFastRotation)
	putBool(99, def.EnableContactRecycling)
	putF32(100, def.SafetyFactor)
	e.writeScratch(104)

	if e.createBody.Invoke(int(w.Store())).Int() == 0 {
		return Body{}, ErrInvalidWorld
	}
	e.readScratch(8)
	packed := getU64(0)
	if packed == 0 {
		return Body{}, ErrInvalidWorld
	}
	b := makeBody(packed, w.generation)
	if def.Name != "" {
		_ = backendBodySetName(packed, def.Name)
	}
	if def.UserData != nil {
		setBodyUserData(b.world0, packed, def.UserData)
	}
	return b, nil
}

func (b Body) checkWorldLive() bool {
	return b.index1 > 0 && isWorldLive(b.World())
}

// IsValid reports whether b refers to a live rigid body in a live World.
func (b Body) IsValid() bool {
	if !b.checkWorldLive() {
		return false
	}
	hi, lo := splitU64(b.packed())
	return b3wasm().bodyIsValid.Invoke(hi, lo).Int() != 0
}

// Destroy destroys the body and all attached shapes and joints.
func (b Body) Destroy() error {
	packed := b.packed()
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	cleanupBodyAttachedUserData(b)
	hi, lo := splitU64(packed)
	if b3wasm().destroyBody.Invoke(hi, lo).Int() == 0 {
		return ErrInvalidBody
	}
	clearBodyStateOnDestroy(b.world0, packed)
	releaseShapeAssetsOnBodyDestroy(b.world0, packed)
	return nil
}

// Type returns the body's simulation type (StaticBody, KinematicBody, or DynamicBody).
func (b Body) Type() (BodyType, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	hi, lo := splitU64(b.packed())
	t := b3wasm().bodyGetType.Invoke(hi, lo).Int()
	if t < 0 {
		return 0, ErrInvalidBody
	}
	return BodyType(t), nil
}

// Transform returns the body's world-space position and orientation.
func (b Body) Transform() (Transform, error) {
	if !b.checkWorldLive() {
		return Transform{}, ErrInvalidBody
	}
	e := b3wasm()
	hi, lo := splitU64(b.packed())
	if e.bodyGetTransform.Invoke(hi, lo).Int() == 0 {
		return Transform{}, ErrInvalidBody
	}
	e.readScratch(40)
	return Transform{
		P: Pos{X: PosScalar(getF64(0)), Y: PosScalar(getF64(8)), Z: PosScalar(getF64(16))},
		Q: Quat{X: getF32(24), Y: getF32(28), Z: getF32(32), W: getF32(36)},
	}, nil
}

// Position returns the world-space position of the body's origin.
func (b Body) Position() (Pos, error) {
	xf, err := b.Transform()
	if err != nil {
		return Pos{}, err
	}
	return xf.P, nil
}

// Rotation returns the world-space unit quaternion orientation of the body.
func (b Body) Rotation() (Quat, error) {
	xf, err := b.Transform()
	if err != nil {
		return Quat{}, err
	}
	return xf.Q, nil
}

// SetTransform teleports the body to position and unit orientation rotation.
func (b Body) SetTransform(position Pos, rotation Quat) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	if err := isBoundedPos(position); err != nil {
		return err
	}
	if err := isValidQuat(rotation); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	if b3wasm().bodySetTransform.Invoke(
		hi, lo,
		float64(position.X), float64(position.Y), float64(position.Z),
		float64(rotation.X), float64(rotation.Y), float64(rotation.Z), float64(rotation.W),
	).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

// SetTargetTransform sets a kinematic (or dynamic) body's linear and angular
// velocity so it moves toward target over dt seconds (dt >= 1e-9).
func (b Body) SetTargetTransform(target Transform, dt float32, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := isBoundedPos(target.P); err != nil {
		return err
	}
	if err := isValidQuat(target.Q); err != nil {
		return err
	}
	if !isFinite32(dt) {
		return ErrNonFinite
	}
	if dt < minSafeTargetDt || dt > maxSafeTargetDt {
		return ErrInvalidStep
	}
	hi, lo := splitU64(b.packed())
	if b3wasm().bodySetTargetXf.Invoke(
		hi, lo,
		float64(target.P.X), float64(target.P.Y), float64(target.P.Z),
		float64(target.Q.X), float64(target.Q.Y), float64(target.Q.Z), float64(target.Q.W),
		float64(dt), boolInt(wake),
	).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

// WorldCenter returns the body's center-of-mass position in world space (b3Body_GetWorldCenter).
func (b Body) WorldCenter() (Pos, error) {
	if !b.checkWorldLive() {
		return Pos{}, ErrInvalidBody
	}
	e := b3wasm()
	hi, lo := splitU64(b.packed())
	if e.bodyGetWorldCOM.Invoke(hi, lo).Int() == 0 {
		return Pos{}, ErrInvalidBody
	}
	e.readScratch(24)
	return Pos{X: PosScalar(getF64(0)), Y: PosScalar(getF64(8)), Z: PosScalar(getF64(16))}, nil
}

// LinearVelocity returns the linear velocity of the body's center of mass in m/s.
func (b Body) LinearVelocity() (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	e := b3wasm()
	hi, lo := splitU64(b.packed())
	if e.bodyGetLinVel.Invoke(hi, lo).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

// SetLinearVelocity sets the linear velocity of the body in m/s.
func (b Body) SetLinearVelocity(v Vec3) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateLinearVelocity(v); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	if b3wasm().bodySetLinVel.Invoke(hi, lo, float64(v.X), float64(v.Y), float64(v.Z)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

// AngularVelocity returns the angular velocity of the body in rad/s.
func (b Body) AngularVelocity() (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	e := b3wasm()
	hi, lo := splitU64(b.packed())
	if e.bodyGetAngVel.Invoke(hi, lo).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func mapWasmBodyStatus(status int) error {
	switch status {
	case wasmStatusOK:
		return nil
	case wasmStatusInvalidConfig:
		return ErrInvalidConfig
	default:
		return ErrInvalidBody
	}
}

// SetAngularVelocity sets the angular velocity of the body in rad/s.
func (b Body) SetAngularVelocity(w Vec3) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateAngularVelocity(w); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	return mapWasmBodyStatus(b3wasm().bodySetAngVel.Invoke(hi, lo, float64(w.X), float64(w.Y), float64(w.Z)).Int())
}

// ApplyForce applies a world-space force (in newtons) at a world-space point.
func (b Body) ApplyForce(force Vec3, point Pos, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulseAtPoint(force, point); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	return mapWasmBodyStatus(b3wasm().bodyApplyForce.Invoke(
		hi, lo,
		float64(force.X), float64(force.Y), float64(force.Z),
		float64(point.X), float64(point.Y), float64(point.Z),
		boolInt(wake),
	).Int())
}

// ApplyForceToCenter applies a world-space force (in newtons) at the body's center of mass.
func (b Body) ApplyForceToCenter(force Vec3, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulse(force); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	return mapWasmBodyStatus(b3wasm().bodyApplyForceCenter.Invoke(hi, lo, float64(force.X), float64(force.Y), float64(force.Z), boolInt(wake)).Int())
}

// ApplyTorque applies a world-space torque (in N*m) about the center of mass.
func (b Body) ApplyTorque(torque Vec3, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulse(torque); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	return mapWasmBodyStatus(b3wasm().bodyApplyTorque.Invoke(hi, lo, float64(torque.X), float64(torque.Y), float64(torque.Z), boolInt(wake)).Int())
}

// ApplyLinearImpulse applies an immediate world-space impulse (in N*s) at point.
func (b Body) ApplyLinearImpulse(impulse Vec3, point Pos, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulseAtPoint(impulse, point); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	return mapWasmBodyStatus(b3wasm().bodyApplyLinImp.Invoke(
		hi, lo,
		float64(impulse.X), float64(impulse.Y), float64(impulse.Z),
		float64(point.X), float64(point.Y), float64(point.Z),
		boolInt(wake),
	).Int())
}

// ApplyLinearImpulseToCenter applies an immediate world-space impulse (in N*s) at the center of mass.
func (b Body) ApplyLinearImpulseToCenter(impulse Vec3, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulse(impulse); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	return mapWasmBodyStatus(b3wasm().bodyApplyLinImpCenter.Invoke(hi, lo, float64(impulse.X), float64(impulse.Y), float64(impulse.Z), boolInt(wake)).Int())
}

// ApplyAngularImpulse applies an immediate world-space angular impulse (in kg*m^2/s).
func (b Body) ApplyAngularImpulse(impulse Vec3, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulse(impulse); err != nil {
		return err
	}
	hi, lo := splitU64(b.packed())
	return mapWasmBodyStatus(b3wasm().bodyApplyAngImp.Invoke(hi, lo, float64(impulse.X), float64(impulse.Y), float64(impulse.Z), boolInt(wake)).Int())
}

// IsAwake reports whether the body is currently awake.
func (b Body) IsAwake() (bool, error) {
	if !b.checkWorldLive() {
		return false, ErrInvalidBody
	}
	hi, lo := splitU64(b.packed())
	rc := b3wasm().bodyIsAwake.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidBody
	}
	return rc != 0, nil
}

// SetAwake wakes the body (and its touching island) or puts its island to sleep.
func (b Body) SetAwake(awake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	hi, lo := splitU64(b.packed())
	if b3wasm().bodySetAwake.Invoke(hi, lo, boolInt(awake)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

// Mass returns the body's total mass in kilograms (0 for static and kinematic bodies).
func (b Body) Mass() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	e := b3wasm()
	hi, lo := splitU64(b.packed())
	if e.bodyGetMass.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidBody
	}
	e.readScratch(4)
	return getF32(0), nil
}

// ApplyMassFromShapes recomputes the body's mass, center of mass, and rotational
// inertia from all currently attached shapes.
func (b Body) ApplyMassFromShapes() error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	hi, lo := splitU64(b.packed())
	switch b3wasm().bodyApplyMassShapes.Invoke(hi, lo).Int() {
	case wasmStatusOK:
		return nil
	case wasmStatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidBody
	}
}

func (e *wasmExports) writeShapeDef(d ShapeDef) {
	if len(d.Materials) > 0 {
		nBytes := len(d.Materials) * 40
		ptr := e.ensureBulk(nBytes)
		if ptr != 0 {
			var raw [256 * 40]byte
			for i, m := range d.Materials {
				off := i * 40
				binary.LittleEndian.PutUint32(raw[off:off+4], math.Float32bits(m.Friction))
				binary.LittleEndian.PutUint32(raw[off+4:off+8], math.Float32bits(m.Restitution))
				binary.LittleEndian.PutUint32(raw[off+8:off+12], math.Float32bits(m.RollingResistance))
				binary.LittleEndian.PutUint32(raw[off+12:off+16], math.Float32bits(m.TangentVelocity.X))
				binary.LittleEndian.PutUint32(raw[off+16:off+20], math.Float32bits(m.TangentVelocity.Y))
				binary.LittleEndian.PutUint32(raw[off+20:off+24], math.Float32bits(m.TangentVelocity.Z))
				binary.LittleEndian.PutUint32(raw[off+24:off+28], uint32(m.CustomColor))
				binary.LittleEndian.PutUint32(raw[off+28:off+32], 0)
				binary.LittleEndian.PutUint64(raw[off+32:off+40], m.UserMaterialID)
			}
			js.CopyBytesToJS(e.memView(ptr, nBytes), raw[:nBytes])
			e.stageMaterials.Invoke(int(ptr), len(d.Materials))
		}
	}
	putF32(0, d.Friction)
	putF32(4, d.Restitution)
	putF32(8, d.RollingResistance)
	putF32(12, d.TangentVelocity.X)
	putF32(16, d.TangentVelocity.Y)
	putF32(20, d.TangentVelocity.Z)
	putF32(24, d.Density)
	putI32(28, d.Filter.GroupIndex)
	putU64(32, d.UserMaterialID)
	putU64(40, d.Filter.CategoryBits)
	putU64(48, d.Filter.MaskBits)
	putBool(56, d.IsSensor)
	putBool(57, d.EnableSensorEvents)
	putBool(58, d.EnableContactEvents)
	putBool(59, d.EnableHitEvents)
	putBool(60, d.InvokeContactCreation)
	putBool(61, d.UpdateBodyMass)
	putBool(62, d.EnableCustomFiltering)
	putBool(63, d.EnablePreSolveEvents)
	putU32(64, uint32(d.CustomColor))
	putF32(68, d.ExplosionScale)
	putBool(72, d.EnableSpeculativeContact)
	e.writeScratch(73)
}

func (e *wasmExports) finishShapeStatus(status int, world0 uint16, worldGen uint16, def ShapeDef) (Shape, error) {
	switch status {
	case wasmStatusOK:
		e.readScratch(8)
		packed := getU64(0)
		if def.UserData != nil {
			setShapeUserData(world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, worldGen), nil
	case wasmStatusStaticRequired:
		return Shape{}, ErrStaticBodyRequired
	case wasmStatusInvalidGeometry:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
}

// CreateBoxShape attaches a solid box collision shape to b using def.
func (b Body) CreateBoxShape(def ShapeDef, box Box) (Shape, error) {
	if !b.checkWorldLive() {
		return Shape{}, ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return Shape{}, ErrWorldLocked
	}
	if err := validateShapeDef(def); err != nil {
		return Shape{}, err
	}
	rot, err := validateBox(box)
	if err != nil {
		return Shape{}, err
	}
	e := b3wasm()
	e.writeShapeDef(def)
	hi, lo := splitU64(b.packed())
	status := e.createBoxShape.Invoke(
		hi, lo,
		float64(box.HalfExtents.X), float64(box.HalfExtents.Y), float64(box.HalfExtents.Z),
		float64(box.Center.X), float64(box.Center.Y), float64(box.Center.Z),
		float64(rot.X), float64(rot.Y), float64(rot.Z), float64(rot.W),
	).Int()
	return e.finishShapeStatus(status, b.world0, b.worldGen, def)
}

// CreateSphereShape attaches a solid sphere collision shape to b using def.
func (b Body) CreateSphereShape(def ShapeDef, sphere Sphere) (Shape, error) {
	if !b.checkWorldLive() {
		return Shape{}, ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return Shape{}, ErrWorldLocked
	}
	if err := validateShapeDef(def); err != nil {
		return Shape{}, err
	}
	if err := validateSphere(sphere); err != nil {
		return Shape{}, err
	}
	e := b3wasm()
	e.writeShapeDef(def)
	hi, lo := splitU64(b.packed())
	status := e.createSphereShape.Invoke(
		hi, lo,
		float64(sphere.Center.X), float64(sphere.Center.Y), float64(sphere.Center.Z),
		float64(sphere.Radius),
	).Int()
	return e.finishShapeStatus(status, b.world0, b.worldGen, def)
}

// CreateCapsuleShape attaches a solid capsule collision shape to b using def.
func (b Body) CreateCapsuleShape(def ShapeDef, capsule Capsule) (Shape, error) {
	if !b.checkWorldLive() {
		return Shape{}, ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return Shape{}, ErrWorldLocked
	}
	if err := validateShapeDef(def); err != nil {
		return Shape{}, err
	}
	if err := validateCapsule(capsule); err != nil {
		return Shape{}, err
	}
	e := b3wasm()
	e.writeShapeDef(def)
	hi, lo := splitU64(b.packed())
	status := e.createCapsuleShape.Invoke(
		hi, lo,
		float64(capsule.Center1.X), float64(capsule.Center1.Y), float64(capsule.Center1.Z),
		float64(capsule.Center2.X), float64(capsule.Center2.Y), float64(capsule.Center2.Z),
		float64(capsule.Radius),
	).Int()
	return e.finishShapeStatus(status, b.world0, b.worldGen, def)
}

// NewHull computes a 3D convex hull collision asset from points using Quickhull.
func NewHull(points []Vec3, maxVertices int) (Hull, error) {
	cleaned, clampedMax, err := prepareHullPoints(points, maxVertices)
	if err != nil {
		return Hull{}, err
	}
	e := b3wasm()
	rawPts := unsafe.Slice((*byte)(unsafe.Pointer(&cleaned[0])), len(cleaned)*12)
	ptsPtr := e.mallocBytes(rawPts)
	if ptsPtr == 0 {
		return Hull{}, ErrInvalidGeometry
	}
	defer e.free.Invoke(int(ptsPtr))

	assetMu.Lock()
	defer assetMu.Unlock()

	idx0, gen := hullPool.alloc()
	if e.hullBuildAt.Invoke(int(idx0), int(ptsPtr), len(cleaned), clampedMax).Int() == 0 {
		hullPool.abort(idx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: idx0 + 1, generation: gen}, nil
}

// IsValid reports whether h refers to a live convex Hull asset.
func (h Hull) IsValid() bool {
	if h.index1 == 0 {
		return false
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	return hullPool.isUserValid(h.index1, h.generation)
}

// Destroy releases the convex Hull asset.
func (h Hull) Destroy() error {
	if h.index1 == 0 {
		return ErrInvalidHull
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.releaseUser(h.index1, h.generation) {
		return ErrInvalidHull
	}
	return nil
}

// VertexCount returns the number of vertices on the finalized convex hull.
func (h Hull) VertexCount() (int, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(h.index1, h.generation) {
		return 0, ErrInvalidHull
	}
	e := b3wasm()
	if e.hullGetStats.Invoke(int(h.index1-1)).Int() == 0 {
		return 0, ErrInvalidHull
	}
	e.readScratch(12)
	return int(getI32(0)), nil
}

// FaceCount returns the number of convex polygon faces on the finalized convex hull.
func (h Hull) FaceCount() (int, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(h.index1, h.generation) {
		return 0, ErrInvalidHull
	}
	e := b3wasm()
	if e.hullGetStats.Invoke(int(h.index1-1)).Int() == 0 {
		return 0, ErrInvalidHull
	}
	e.readScratch(12)
	return int(getI32(4)), nil
}

// Volume returns the volume of the convex hull in m^3.
func (h Hull) Volume() (float32, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(h.index1, h.generation) {
		return 0, ErrInvalidHull
	}
	e := b3wasm()
	if e.hullGetStats.Invoke(int(h.index1-1)).Int() == 0 {
		return 0, ErrInvalidHull
	}
	e.readScratch(12)
	return getF32(8), nil
}

// CreateHullShape attaches hull to b using def.
func (b Body) CreateHullShape(def ShapeDef, hull Hull) (Shape, error) {
	if !b.checkWorldLive() {
		return Shape{}, ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return Shape{}, ErrWorldLocked
	}
	if err := validateShapeDef(def); err != nil {
		return Shape{}, err
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	if !hullPool.isUserValid(hull.index1, hull.generation) {
		return Shape{}, ErrInvalidHull
	}
	e := b3wasm()
	e.writeShapeDef(def)
	hi, lo := splitU64(b.packed())
	status := e.createHullShape.Invoke(hi, lo, int(hull.index1-1)).Int()
	return e.finishShapeStatus(status, b.world0, b.worldGen, def)
}

// CreateTransformedHullShape clones hull, applies scale, rotates by localRotation,
// translates by localOffset in body-local space, and attaches the baked hull to b.
func (b Body) CreateTransformedHullShape(def ShapeDef, hull Hull, localOffset Vec3, localRotation Quat, scale Vec3) (Shape, error) {
	if !b.checkWorldLive() {
		return Shape{}, ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return Shape{}, ErrWorldLocked
	}
	if err := validateShapeDef(def); err != nil {
		return Shape{}, err
	}
	rot, err := validateTransformedHullParams(localOffset, localRotation, scale)
	if err != nil {
		return Shape{}, err
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	if !hullPool.isUserValid(hull.index1, hull.generation) {
		return Shape{}, ErrInvalidHull
	}
	e := b3wasm()
	e.writeShapeDef(def)
	hi, lo := splitU64(b.packed())
	status := e.createTransformedHullShape.Invoke(
		hi, lo, int(hull.index1-1),
		float64(localOffset.X), float64(localOffset.Y), float64(localOffset.Z),
		float64(rot.X), float64(rot.Y), float64(rot.Z), float64(rot.W),
		float64(scale.X), float64(scale.Y), float64(scale.Z),
	).Int()
	return e.finishShapeStatus(status, b.world0, b.worldGen, def)
}

// NewMesh builds a static triangle-mesh BVH collision asset from def (initialized via DefaultMeshDef).
func NewMesh(def MeshDef) (Mesh, error) {
	if err := validateMeshDef(def); err != nil {
		return Mesh{}, err
	}
	e := b3wasm()
	rawVerts := unsafe.Slice((*byte)(unsafe.Pointer(&def.Vertices[0])), len(def.Vertices)*12)
	vertsPtr := e.mallocBytes(rawVerts)
	if vertsPtr == 0 {
		return Mesh{}, ErrInvalidGeometry
	}
	defer e.free.Invoke(int(vertsPtr))

	rawIdx := unsafe.Slice((*byte)(unsafe.Pointer(&def.Indices[0])), len(def.Indices)*4)
	idxPtr := e.mallocBytes(rawIdx)
	if idxPtr == 0 {
		return Mesh{}, ErrInvalidGeometry
	}
	defer e.free.Invoke(int(idxPtr))

	var matPtr uint32
	if len(def.MaterialIndices) > 0 {
		matPtr = e.mallocBytes(def.MaterialIndices)
		if matPtr == 0 {
			return Mesh{}, ErrInvalidGeometry
		}
		defer e.free.Invoke(int(matPtr))
	}

	flags := 0
	if def.WeldVertices {
		flags |= 1
	}
	if def.UseMedianSplit {
		flags |= 2
	}
	if def.IdentifyEdges {
		flags |= 4
	}
	if def.ClockWiseWinding {
		flags |= 8
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	idx0, gen := meshPool.alloc()
	ok := e.meshBuildAt.Invoke(
		int(idx0),
		int(vertsPtr), len(def.Vertices),
		int(idxPtr), len(def.Indices)/3,
		int(matPtr),
		float64(def.WeldTolerance),
		flags,
	).Int() != 0
	if !ok {
		meshPool.abort(idx0)
		return Mesh{}, ErrInvalidGeometry
	}
	return Mesh{index1: idx0 + 1, generation: gen}, nil
}

// IsValid reports whether m refers to a live Mesh asset handle.
func (m Mesh) IsValid() bool {
	if m.index1 == 0 {
		return false
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	return meshPool.isUserValid(m.index1, m.generation)
}

// Destroy invalidates m and releases its native BVH memory once no live Shape references it.
func (m Mesh) Destroy() error {
	if m.index1 == 0 {
		return ErrInvalidMesh
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.releaseUser(m.index1, m.generation) {
		return ErrInvalidMesh
	}
	return nil
}

// VertexCount returns the stored vertex count of m.
func (m Mesh) VertexCount() (int, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(m.index1, m.generation) {
		return 0, ErrInvalidMesh
	}
	e := b3wasm()
	if e.meshGetStats.Invoke(int(m.index1-1)).Int() == 0 {
		return 0, ErrInvalidMesh
	}
	e.readScratch(8)
	return int(getI32(0)), nil
}

// TriangleCount returns the non-degenerate triangle count stored in m's BVH.
func (m Mesh) TriangleCount() (int, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(m.index1, m.generation) {
		return 0, ErrInvalidMesh
	}
	e := b3wasm()
	if e.meshGetStats.Invoke(int(m.index1-1)).Int() == 0 {
		return 0, ErrInvalidMesh
	}
	e.readScratch(8)
	return int(getI32(4)), nil
}

// CreateMeshShape attaches mesh to a StaticBody b with per-instance scale.
func (b Body) CreateMeshShape(def ShapeDef, mesh Mesh, scale Vec3) (Shape, error) {
	if !b.checkWorldLive() {
		return Shape{}, ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return Shape{}, ErrWorldLocked
	}
	if err := validateShapeDef(def); err != nil {
		return Shape{}, err
	}
	if err := validateMeshScale(scale); err != nil {
		return Shape{}, err
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	if !meshPool.isUserValid(mesh.index1, mesh.generation) {
		return Shape{}, ErrInvalidMesh
	}
	e := b3wasm()
	e.writeShapeDef(def)
	bodyPacked := b.packed()
	hi, lo := splitU64(bodyPacked)
	idx0 := mesh.index1 - 1
	status := e.createMeshShape.Invoke(hi, lo, int(idx0), float64(scale.X), float64(scale.Y), float64(scale.Z)).Int()
	shape, err := e.finishShapeStatus(status, b.world0, b.worldGen, def)
	if err != nil {
		return Shape{}, err
	}
	meshPool.retainForShape(mesh.index1, mesh.generation)
	recordShapeAssetRefLocked(b.world0, shape.packed(), bodyPacked, assetMesh, idx0)
	return shape, nil
}

// NewHeightField builds a compressed static terrain height-field collision asset.
func NewHeightField(def HeightFieldDef) (HeightField, error) {
	minH, maxH, err := validateHeightFieldDef(def)
	if err != nil {
		return HeightField{}, err
	}
	e := b3wasm()
	rawH := unsafe.Slice((*byte)(unsafe.Pointer(&def.Heights[0])), len(def.Heights)*4)
	hPtr := e.mallocBytes(rawH)
	if hPtr == 0 {
		return HeightField{}, ErrInvalidGeometry
	}
	defer e.free.Invoke(int(hPtr))

	var matPtr uint32
	if len(def.MaterialIndices) > 0 {
		matPtr = e.mallocBytes(def.MaterialIndices)
		if matPtr == 0 {
			return HeightField{}, ErrInvalidGeometry
		}
		defer e.free.Invoke(int(matPtr))
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	idx0, gen := heightFieldPool.alloc()
	ok := e.heightFieldBuildAt.Invoke(
		int(idx0),
		def.CountX, def.CountZ,
		int(hPtr), int(matPtr),
		float64(def.Scale.X), float64(def.Scale.Y), float64(def.Scale.Z),
		float64(minH), float64(maxH),
		boolInt(def.ClockwiseWinding),
	).Int() != 0
	if !ok {
		heightFieldPool.abort(idx0)
		return HeightField{}, ErrInvalidGeometry
	}
	return HeightField{index1: idx0 + 1, generation: gen}, nil
}

// IsValid reports whether hf refers to a live HeightField asset handle.
func (hf HeightField) IsValid() bool {
	if hf.index1 == 0 {
		return false
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	return heightFieldPool.isUserValid(hf.index1, hf.generation)
}

// Destroy invalidates hf and releases its native memory once no live Shape references it.
func (hf HeightField) Destroy() error {
	if hf.index1 == 0 {
		return ErrInvalidHeightField
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !heightFieldPool.releaseUser(hf.index1, hf.generation) {
		return ErrInvalidHeightField
	}
	return nil
}

// Counts returns the grid sample dimensions (countX, countZ) of hf.
func (hf HeightField) Counts() (countX, countZ int, err error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !heightFieldPool.isUserValid(hf.index1, hf.generation) {
		return 0, 0, ErrInvalidHeightField
	}
	e := b3wasm()
	if e.heightFieldGetCounts.Invoke(int(hf.index1-1)).Int() == 0 {
		return 0, 0, ErrInvalidHeightField
	}
	e.readScratch(8)
	return int(getI32(0)), int(getI32(4)), nil
}

// CreateHeightFieldShape attaches hf to a StaticBody b.
func (b Body) CreateHeightFieldShape(def ShapeDef, hf HeightField) (Shape, error) {
	if !b.checkWorldLive() {
		return Shape{}, ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return Shape{}, ErrWorldLocked
	}
	if err := validateShapeDef(def); err != nil {
		return Shape{}, err
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	if !heightFieldPool.isUserValid(hf.index1, hf.generation) {
		return Shape{}, ErrInvalidHeightField
	}
	e := b3wasm()
	e.writeShapeDef(def)
	bodyPacked := b.packed()
	hi, lo := splitU64(bodyPacked)
	idx0 := hf.index1 - 1
	status := e.createHeightFieldShape.Invoke(hi, lo, int(idx0)).Int()
	shape, err := e.finishShapeStatus(status, b.world0, b.worldGen, def)
	if err != nil {
		return Shape{}, err
	}
	heightFieldPool.retainForShape(hf.index1, hf.generation)
	recordShapeAssetRefLocked(b.world0, shape.packed(), bodyPacked, assetHeightField, idx0)
	return shape, nil
}

func (s Shape) checkWorldLive() bool {
	return s.index1 > 0 && isWorldLive(s.World())
}

// IsValid reports whether s refers to a live shape in a live World.
func (s Shape) IsValid() bool {
	if !s.checkWorldLive() {
		return false
	}
	hi, lo := splitU64(s.packed())
	return b3wasm().shapeIsValid.Invoke(hi, lo).Int() != 0
}

// Type returns the collision primitive kind of s.
func (s Shape) Type() (ShapeType, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	hi, lo := splitU64(s.packed())
	t := b3wasm().shapeGetType.Invoke(hi, lo).Int()
	if t < 0 {
		return 0, ErrInvalidShape
	}
	return ShapeType(t), nil
}

// Destroy detaches and destroys the shape, optionally recomputing the parent body's mass.
// If updateBodyMass is true on a DynamicBody and the remaining attached shapes would
// produce a singular or overflowing inertia tensor, Destroy leaves the shape attached
// and returns ErrInvalidGeometry.
func (s Shape) Destroy(updateBodyMass bool) error {
	packed := s.packed()
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	hi, lo := splitU64(packed)
	switch b3wasm().destroyShape.Invoke(hi, lo, boolInt(updateBodyMass)).Int() {
	case wasmStatusOK:
		clearShapeStateOnDestroy(s.world0, packed)
		releaseShapeAssetOnShapeDestroy(s.world0, packed)
		return nil
	case wasmStatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidShape
	}
}

// Body returns the parent Body to which s is attached.
func (s Shape) Body() (Body, error) {
	if !s.checkWorldLive() {
		return Body{}, ErrInvalidShape
	}
	e := b3wasm()
	hi, lo := splitU64(s.packed())
	if e.shapeGetBody.Invoke(hi, lo).Int() == 0 {
		return Body{}, ErrInvalidShape
	}
	e.readScratch(8)
	packedBody := getU64(0)
	if packedBody == 0 {
		return Body{}, ErrInvalidShape
	}
	return makeBody(packedBody, s.worldGen), nil
}

// Density returns the shape's density in kg/m^3.
func (s Shape) Density() (float32, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	e := b3wasm()
	hi, lo := splitU64(s.packed())
	if e.shapeGetDensity.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidShape
	}
	e.readScratch(4)
	return getF32(0), nil
}

// Friction returns the shape's Coulomb friction coefficient.
func (s Shape) Friction() (float32, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	e := b3wasm()
	hi, lo := splitU64(s.packed())
	if e.shapeGetFriction.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidShape
	}
	e.readScratch(4)
	return getF32(0), nil
}

// SetFriction sets the shape's Coulomb friction coefficient (>= 0).
func (s Shape) SetFriction(friction float32) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if !isFinite32(friction) {
		return ErrNonFinite
	}
	if friction < 0 || friction > maxSafeMaterialCoeff {
		return ErrInvalidConfig
	}
	st, err := s.Type()
	if err != nil {
		return err
	}
	if st == CompoundShape {
		return ErrShapeTypeMismatch
	}
	hi, lo := splitU64(s.packed())
	if b3wasm().shapeSetFriction.Invoke(hi, lo, float64(friction)).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

// Restitution returns the shape's restitution (bounciness) coefficient.
func (s Shape) Restitution() (float32, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	e := b3wasm()
	hi, lo := splitU64(s.packed())
	if e.shapeGetRestitution.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidShape
	}
	e.readScratch(4)
	return getF32(0), nil
}

// SetRestitution sets the shape's restitution (bounciness) coefficient in [0, 1].
func (s Shape) SetRestitution(restitution float32) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if !isFinite32(restitution) {
		return ErrNonFinite
	}
	if restitution < 0 || restitution > maxSafeRestitution {
		return ErrInvalidConfig
	}
	st, err := s.Type()
	if err != nil {
		return err
	}
	if st == CompoundShape {
		return ErrShapeTypeMismatch
	}
	hi, lo := splitU64(s.packed())
	if b3wasm().shapeSetRestitution.Invoke(hi, lo, float64(restitution)).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

func alignUp8(n int) int {
	return (n + 7) &^ 7
}

func (e *wasmExports) ensureBulk(needBytes int) uint32 {
	if needBytes <= 0 {
		return 0
	}
	if needBytes <= bulkCap && bulkPtr != 0 {
		return bulkPtr
	}
	if bulkPtr != 0 {
		e.free.Invoke(int(bulkPtr))
	}
	newCap := max(needBytes, max(1024, bulkCap*2))
	bulkPtr = uint32(e.alloc.Invoke(newCap).Int())
	if bulkPtr == 0 {
		bulkCap = 0
		return 0
	}
	bulkCap = newCap
	return bulkPtr
}

// HitEventThreshold returns the world's collision speed threshold (in m/s) required
// to emit a ContactHitEvent.
func (w World) HitEventThreshold() (float32, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	e := b3wasm()
	if e.worldGetHitThreshold.Invoke(int(w.Store())).Int() == 0 {
		return 0, ErrInvalidWorld
	}
	e.readScratch(4)
	return getF32(0), nil
}

// SetHitEventThreshold adjusts the collision speed threshold (in m/s, >= 0) required
// to emit a ContactHitEvent.
func (w World) SetHitEventThreshold(value float32) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if err := validateNonNegativeSpeed(value); err != nil {
		return err
	}
	if b3wasm().worldSetHitThreshold.Invoke(int(w.Store()), float64(value)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

// BodyEventsInto populates dst.Move with all body movement events buffered during the
// most recent World.Step.
func (w World) BodyEventsInto(dst *BodyEvents) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	e := b3wasm()
	total := e.worldReadBodyEvents.Invoke(int(w.Store()), 0, 0).Int()
	if total < 0 {
		return ErrInvalidWorld
	}
	dst.Move = resizeSlice(dst.Move, total)
	if total == 0 {
		return nil
	}
	nBytes := total * wasmBodyMoveEventSize
	ptr := e.ensureBulk(nBytes)
	if ptr == 0 {
		return ErrInvalidWorld
	}
	if e.worldReadBodyEvents.Invoke(int(w.Store()), int(ptr), total).Int() < 0 {
		return ErrInvalidWorld
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&dst.Move[0])), nBytes)
	js.CopyBytesToGo(raw, e.memView(ptr, nBytes))
	return nil
}

// SensorEventsInto populates dst.Begin and dst.End with all sensor overlap events
// buffered during the most recent World.Step.
func (w World) SensorEventsInto(dst *SensorEvents) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	e := b3wasm()
	if e.worldReadSensorEvents.Invoke(int(w.Store()), 0, 0, 0, 0).Int() == 0 {
		return ErrInvalidWorld
	}
	e.readScratch(8)
	bTot := int(getI32(0))
	eTot := int(getI32(4))
	dst.Begin = resizeSlice(dst.Begin, bTot)
	dst.End = resizeSlice(dst.End, eTot)
	if bTot == 0 && eTot == 0 {
		return nil
	}
	bBytes := bTot * 24
	eBytes := eTot * 24
	eOff := alignUp8(bBytes)
	basePtr := e.ensureBulk(eOff + eBytes)
	if basePtr == 0 {
		return ErrInvalidWorld
	}
	var bPtr, ePtr uint32
	if bTot > 0 {
		bPtr = basePtr
	}
	if eTot > 0 {
		ePtr = basePtr + uint32(eOff)
	}
	if e.worldReadSensorEvents.Invoke(int(w.Store()), int(bPtr), bTot, int(ePtr), eTot).Int() == 0 {
		return ErrInvalidWorld
	}
	if bTot > 0 {
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&dst.Begin[0])), bBytes), e.memView(bPtr, bBytes))
	}
	if eTot > 0 {
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&dst.End[0])), eBytes), e.memView(ePtr, eBytes))
	}
	return nil
}

// ContactEventsInto populates dst.Begin, dst.End, and dst.Hit with all contact events
// buffered during the most recent World.Step.
func (w World) ContactEventsInto(dst *ContactEvents) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	e := b3wasm()
	if e.worldReadContactEvs.Invoke(int(w.Store()), 0, 0, 0, 0, 0, 0).Int() == 0 {
		return ErrInvalidWorld
	}
	e.readScratch(12)
	bTot := int(getI32(0))
	eTot := int(getI32(4))
	hTot := int(getI32(8))
	dst.Begin = resizeSlice(dst.Begin, bTot)
	dst.End = resizeSlice(dst.End, eTot)
	dst.Hit = resizeSlice(dst.Hit, hTot)
	if bTot == 0 && eTot == 0 && hTot == 0 {
		return nil
	}
	bBytes := bTot * 36
	eBytes := eTot * 36
	hBytes := hTot * wasmContactHitEventSize
	eOff := alignUp8(bBytes)
	hOff := eOff + alignUp8(eBytes)
	basePtr := e.ensureBulk(hOff + hBytes)
	if basePtr == 0 {
		return ErrInvalidWorld
	}
	var bPtr, ePtr, hPtr uint32
	if bTot > 0 {
		bPtr = basePtr
	}
	if eTot > 0 {
		ePtr = basePtr + uint32(eOff)
	}
	if hTot > 0 {
		hPtr = basePtr + uint32(hOff)
	}
	if e.worldReadContactEvs.Invoke(int(w.Store()), int(bPtr), bTot, int(ePtr), eTot, int(hPtr), hTot).Int() == 0 {
		return ErrInvalidWorld
	}
	if bTot > 0 {
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&dst.Begin[0])), bBytes), e.memView(bPtr, bBytes))
	}
	if eTot > 0 {
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&dst.End[0])), eBytes), e.memView(ePtr, eBytes))
	}
	if hTot > 0 {
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&dst.Hit[0])), hBytes), e.memView(hPtr, hBytes))
	}
	return nil
}

// EnableHitEvents enables or disables contact hit events on all shapes currently attached to b.
func (b Body) EnableHitEvents(enable bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	hi, lo := splitU64(b.packed())
	if b3wasm().bodyEnableHitEvents.Invoke(hi, lo, boolInt(enable)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

// ShapeCount returns the number of collision shapes attached to b.
func (b Body) ShapeCount() (int, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	hi, lo := splitU64(b.packed())
	n := b3wasm().bodyGetShapeCount.Invoke(hi, lo).Int()
	if n < 0 {
		return 0, ErrInvalidBody
	}
	return n, nil
}

// AppendShapes appends all Shape handles currently attached to b onto dst.
func (b Body) AppendShapes(dst []Shape) ([]Shape, error) {
	if !b.checkWorldLive() {
		return nil, ErrInvalidBody
	}
	e := b3wasm()
	hi, lo := splitU64(b.packed())
	total := e.bodyReadShapes.Invoke(hi, lo, int(b.worldGen), 0, 0).Int()
	if total < 0 {
		return nil, ErrInvalidBody
	}
	if total == 0 {
		return dst, nil
	}
	nBytes := total * 12
	ptr := e.ensureBulk(nBytes)
	if ptr == 0 {
		return nil, ErrInvalidBody
	}
	if e.bodyReadShapes.Invoke(hi, lo, int(b.worldGen), int(ptr), total).Int() < 0 {
		return nil, ErrInvalidBody
	}
	base := len(dst)
	var out []Shape
	if cap(dst)-base >= total {
		out = dst[:base+total]
	} else {
		out = make([]Shape, base+total)
		copy(out, dst)
	}
	js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&out[base])), nBytes), e.memView(ptr, nBytes))
	return out, nil
}

// ContactCapacity returns an upper bound on the number of contacts currently attached to b.
func (b Body) ContactCapacity() (int, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return 0, ErrWorldLocked
	}
	hi, lo := splitU64(b.packed())
	n := b3wasm().bodyGetContactCap.Invoke(hi, lo).Int()
	if n < 0 {
		return 0, ErrInvalidBody
	}
	return n, nil
}

func unpackWasmContactHeaders(dst []ContactData, headers []wasmContactHeader, allManifolds []Manifold) []ContactData {
	for i := range headers {
		h := &headers[i]
		var manifolds []Manifold
		if h.ManifoldCount > 0 {
			start := int(h.ManifoldStart)
			end := start + int(h.ManifoldCount)
			if start >= 0 && end <= len(allManifolds) {
				manifolds = allManifolds[start:end:end]
			}
		}
		dst = append(dst, ContactData{
			Contact:   h.Contact,
			ShapeA:    h.ShapeA,
			ShapeB:    h.ShapeB,
			Manifolds: manifolds,
		})
	}
	return dst
}

// AppendContactData appends snapshots of all currently touching non-sensor contacts on b onto dst.
func (b Body) AppendContactData(dst []ContactData) ([]ContactData, error) {
	if !b.checkWorldLive() {
		return nil, ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return nil, ErrWorldLocked
	}
	e := b3wasm()
	hi, lo := splitU64(b.packed())
	if e.bodyReadContactData.Invoke(hi, lo, int(b.worldGen), 0, 0, 0, 0).Int() == 0 {
		return nil, ErrInvalidBody
	}
	e.readScratch(8)
	totalContacts := int(getI32(0))
	totalManifolds := int(getI32(4))
	if totalContacts == 0 {
		return dst, nil
	}
	hBytes := totalContacts * 44
	mBytes := totalManifolds * 268
	mOff := alignUp8(hBytes)
	basePtr := e.ensureBulk(mOff + mBytes)
	if basePtr == 0 {
		return nil, ErrInvalidBody
	}
	hPtr := basePtr
	var mPtr uint32
	if totalManifolds > 0 {
		mPtr = basePtr + uint32(mOff)
	}
	if e.bodyReadContactData.Invoke(hi, lo, int(b.worldGen), int(hPtr), totalContacts, int(mPtr), totalManifolds).Int() == 0 {
		return nil, ErrInvalidBody
	}
	var stackHeaders [8]wasmContactHeader
	headers := stackHeaders[:min(totalContacts, len(stackHeaders))]
	if totalContacts > len(stackHeaders) {
		headers = make([]wasmContactHeader, totalContacts)
	}
	js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&headers[0])), hBytes), e.memView(hPtr, hBytes))
	var allManifolds []Manifold
	if totalManifolds > 0 {
		allManifolds = make([]Manifold, totalManifolds)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&allManifolds[0])), mBytes), e.memView(mPtr, mBytes))
	}
	return unpackWasmContactHeaders(dst, headers, allManifolds), nil
}

// IsSensor reports whether s was created as a sensor shape.
func (s Shape) IsSensor() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	hi, lo := splitU64(s.packed())
	rc := b3wasm().shapeIsSensor.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidShape
	}
	return rc != 0, nil
}

// EnableSensorEvents enables or disables sensor overlap events on s.
func (s Shape) EnableSensorEvents(enable bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	hi, lo := splitU64(s.packed())
	if b3wasm().shapeEnableSensorEvs.Invoke(hi, lo, boolInt(enable)).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

// AreSensorEventsEnabled reports whether sensor overlap events are enabled on s.
func (s Shape) AreSensorEventsEnabled() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	hi, lo := splitU64(s.packed())
	rc := b3wasm().shapeAreSensorEvs.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidShape
	}
	return rc != 0, nil
}

// EnableContactEvents enables or disables contact begin/end events on s for contacts
// created after this call.
func (s Shape) EnableContactEvents(enable bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	hi, lo := splitU64(s.packed())
	if b3wasm().shapeEnableContactEvs.Invoke(hi, lo, boolInt(enable)).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

// AreContactEventsEnabled reports whether contact begin/end events are enabled on s.
func (s Shape) AreContactEventsEnabled() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	hi, lo := splitU64(s.packed())
	rc := b3wasm().shapeAreContactEvs.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidShape
	}
	return rc != 0, nil
}

// EnableHitEvents enables or disables high-speed contact hit events on s.
func (s Shape) EnableHitEvents(enable bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	hi, lo := splitU64(s.packed())
	if b3wasm().shapeEnableHitEvs.Invoke(hi, lo, boolInt(enable)).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

// AreHitEventsEnabled reports whether high-speed contact hit events are enabled on s.
func (s Shape) AreHitEventsEnabled() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	hi, lo := splitU64(s.packed())
	rc := b3wasm().shapeAreHitEvs.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidShape
	}
	return rc != 0, nil
}

// SensorCapacity returns the number of shapes currently overlapping sensor shape s
// (0 if s is not a sensor).
func (s Shape) SensorCapacity() (int, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return 0, ErrWorldLocked
	}
	hi, lo := splitU64(s.packed())
	n := b3wasm().shapeGetSensorCap.Invoke(hi, lo).Int()
	if n < 0 {
		return 0, ErrInvalidShape
	}
	return n, nil
}

// AppendSensorOverlaps appends all Shape handles currently overlapping sensor shape s onto dst.
func (s Shape) AppendSensorOverlaps(dst []Shape) ([]Shape, error) {
	if !s.checkWorldLive() {
		return nil, ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return nil, ErrWorldLocked
	}
	e := b3wasm()
	hi, lo := splitU64(s.packed())
	total := e.shapeReadSensorOverlaps.Invoke(hi, lo, int(s.worldGen), 0, 0).Int()
	if total < 0 {
		return nil, ErrInvalidShape
	}
	if total == 0 {
		return dst, nil
	}
	nBytes := total * 12
	ptr := e.ensureBulk(nBytes)
	if ptr == 0 {
		return nil, ErrInvalidShape
	}
	if e.shapeReadSensorOverlaps.Invoke(hi, lo, int(s.worldGen), int(ptr), total).Int() < 0 {
		return nil, ErrInvalidShape
	}
	base := len(dst)
	var out []Shape
	if cap(dst)-base >= total {
		out = dst[:base+total]
	} else {
		out = make([]Shape, base+total)
		copy(out, dst)
	}
	js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&out[base])), nBytes), e.memView(ptr, nBytes))
	return out, nil
}

// ContactCapacity returns an upper bound on the number of contacts involving non-sensor shape s
// (0 if s is a sensor).
func (s Shape) ContactCapacity() (int, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return 0, ErrWorldLocked
	}
	hi, lo := splitU64(s.packed())
	n := b3wasm().shapeGetContactCap.Invoke(hi, lo).Int()
	if n < 0 {
		return 0, ErrInvalidShape
	}
	return n, nil
}

// AppendContactData appends snapshots of all currently touching non-sensor contacts involving s onto dst.
func (s Shape) AppendContactData(dst []ContactData) ([]ContactData, error) {
	if !s.checkWorldLive() {
		return nil, ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return nil, ErrWorldLocked
	}
	e := b3wasm()
	hi, lo := splitU64(s.packed())
	if e.shapeReadContactData.Invoke(hi, lo, int(s.worldGen), 0, 0, 0, 0).Int() == 0 {
		return nil, ErrInvalidShape
	}
	e.readScratch(8)
	totalContacts := int(getI32(0))
	totalManifolds := int(getI32(4))
	if totalContacts == 0 {
		return dst, nil
	}
	hBytes := totalContacts * 44
	mBytes := totalManifolds * 268
	mOff := alignUp8(hBytes)
	basePtr := e.ensureBulk(mOff + mBytes)
	if basePtr == 0 {
		return nil, ErrInvalidShape
	}
	hPtr := basePtr
	var mPtr uint32
	if totalManifolds > 0 {
		mPtr = basePtr + uint32(mOff)
	}
	if e.shapeReadContactData.Invoke(hi, lo, int(s.worldGen), int(hPtr), totalContacts, int(mPtr), totalManifolds).Int() == 0 {
		return nil, ErrInvalidShape
	}
	var stackHeaders [8]wasmContactHeader
	headers := stackHeaders[:min(totalContacts, len(stackHeaders))]
	if totalContacts > len(stackHeaders) {
		headers = make([]wasmContactHeader, totalContacts)
	}
	js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&headers[0])), hBytes), e.memView(hPtr, hBytes))
	var allManifolds []Manifold
	if totalManifolds > 0 {
		allManifolds = make([]Manifold, totalManifolds)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&allManifolds[0])), mBytes), e.memView(mPtr, mBytes))
	}
	return unpackWasmContactHeaders(dst, headers, allManifolds), nil
}

// IsValid reports whether c refers to a currently allocated contact in a live World.
func (c Contact) IsValid() bool {
	if !c.checkWorldLive() {
		return false
	}
	return b3wasm().contactIsValid.Invoke(int(c.index1), int(c.world0), int(c.generation)).Int() != 0
}

// DataInto snapshots c's shapes and current manifolds into dst.
func (c Contact) DataInto(dst *ContactData) error {
	if !c.checkWorldLive() {
		return ErrInvalidContact
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	e := b3wasm()
	if e.contactReadData.Invoke(int(c.index1), int(c.world0), int(c.generation), int(c.worldGen), 0, 0).Int() == 0 {
		return ErrInvalidContact
	}
	e.readScratch(28)
	var shapeA, shapeB Shape
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&shapeA)), 12), wasmBuf[0:12])
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&shapeB)), 12), wasmBuf[12:24])
	totalManifolds := int(getI32(24))
	dst.Manifolds = resizeSlice(dst.Manifolds, totalManifolds)
	if totalManifolds > 0 {
		mBytes := totalManifolds * 268
		ptr := e.ensureBulk(mBytes)
		if ptr == 0 {
			return ErrInvalidContact
		}
		if e.contactReadData.Invoke(int(c.index1), int(c.world0), int(c.generation), int(c.worldGen), int(ptr), totalManifolds).Int() == 0 {
			return ErrInvalidContact
		}
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&dst.Manifolds[0])), mBytes), e.memView(ptr, mBytes))
	}
	dst.Contact = c
	dst.ShapeA = shapeA
	dst.ShapeB = shapeB
	return nil
}

//go:build js && wasm

package box3d

import (
	"sync"
	"syscall/js"
)

type wasmAddExports struct {
	getMaxManifoldPoints              js.Value
	isAVX2Available                   js.Value
	worldSetRestitutionIterations     js.Value
	worldGetRestitutionIterations     js.Value
	worldEnableRestitutionPropagation js.Value
	worldIsRestitutionPropagation     js.Value
	worldSetIsotropicInertiaTolerance js.Value
	worldGetIsotropicInertiaTolerance js.Value
	worldEnableSSE2Fallback           js.Value
	worldBeginStep                    js.Value
	worldContinueStep                 js.Value
	bodySetSafetyFactor               js.Value
	bodyGetSafetyFactor               js.Value
	bodyAllowFastRotation             js.Value
	bodyIsFastRotationAllowed         js.Value
	bodyGetMinExtent                  js.Value
	bodyGetMaxExtent                  js.Value
	bodyGetMaxExtentOrigin            js.Value
	shapeSetName                      js.Value
	shapeGetName                      js.Value
	shapeApplyBuoyancy                js.Value
}

var (
	wasmAddOnce sync.Once
	wxAdd       wasmAddExports
)

// wasmStepTaskCap matches BOX3D_WASM_STEP_TASK_CAP in wasm_abi_additions.c.
const wasmStepTaskCap = 16

func b3wasmAdd() (*wasmExports, *wasmAddExports) {
	e := b3wasm()
	wasmAddOnce.Do(func() {
		mod := js.Global().Get("__box3d")
		wxAdd = wasmAddExports{
			getMaxManifoldPoints:              mod.Get("box3d_wasm_get_max_manifold_points"),
			isAVX2Available:                   mod.Get("box3d_wasm_is_avx2_available"),
			worldSetRestitutionIterations:     mod.Get("box3d_wasm_world_set_restitution_iterations"),
			worldGetRestitutionIterations:     mod.Get("box3d_wasm_world_get_restitution_iterations"),
			worldEnableRestitutionPropagation: mod.Get("box3d_wasm_world_enable_restitution_propagation"),
			worldIsRestitutionPropagation:     mod.Get("box3d_wasm_world_is_restitution_propagation_enabled"),
			worldSetIsotropicInertiaTolerance: mod.Get("box3d_wasm_world_set_isotropic_inertia_tolerance"),
			worldGetIsotropicInertiaTolerance: mod.Get("box3d_wasm_world_get_isotropic_inertia_tolerance"),
			worldEnableSSE2Fallback:           mod.Get("box3d_wasm_world_enable_sse2_fallback"),
			worldBeginStep:                    mod.Get("box3d_wasm_world_begin_step"),
			worldContinueStep:                 mod.Get("box3d_wasm_world_continue_step"),
			bodySetSafetyFactor:               mod.Get("box3d_wasm_body_set_safety_factor"),
			bodyGetSafetyFactor:               mod.Get("box3d_wasm_body_get_safety_factor"),
			bodyAllowFastRotation:             mod.Get("box3d_wasm_body_allow_fast_rotation"),
			bodyIsFastRotationAllowed:         mod.Get("box3d_wasm_body_is_fast_rotation_allowed"),
			bodyGetMinExtent:                  mod.Get("box3d_wasm_body_get_min_extent"),
			bodyGetMaxExtent:                  mod.Get("box3d_wasm_body_get_max_extent"),
			bodyGetMaxExtentOrigin:            mod.Get("box3d_wasm_body_get_max_extent_origin"),
			shapeSetName:                      mod.Get("box3d_wasm_shape_set_name"),
			shapeGetName:                      mod.Get("box3d_wasm_shape_get_name"),
			shapeApplyBuoyancy:                mod.Get("box3d_wasm_shape_apply_buoyancy"),
		}
	})
	return e, &wxAdd
}

func backendGetMaxManifoldPoints() int {
	_, x := b3wasmAdd()
	return x.getMaxManifoldPoints.Invoke().Int()
}

func backendIsAVX2Available() bool {
	_, x := b3wasmAdd()
	return x.isAVX2Available.Invoke().Int() != 0
}

func backendWorldSetRestitutionIterations(wid uint32, iterations int) error {
	_, x := b3wasmAdd()
	if x.worldSetRestitutionIterations.Invoke(int(wid), iterations).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetRestitutionIterations(wid uint32) (int, error) {
	_, x := b3wasmAdd()
	rc := x.worldGetRestitutionIterations.Invoke(int(wid)).Int()
	if rc < 0 {
		return 0, ErrInvalidWorld
	}
	return rc, nil
}

func backendWorldEnableRestitutionPropagation(wid uint32, flag bool) error {
	_, x := b3wasmAdd()
	if x.worldEnableRestitutionPropagation.Invoke(int(wid), boolInt(flag)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldIsRestitutionPropagationEnabled(wid uint32) (bool, error) {
	_, x := b3wasmAdd()
	rc := x.worldIsRestitutionPropagation.Invoke(int(wid)).Int()
	if rc < 0 {
		return false, ErrInvalidWorld
	}
	return rc != 0, nil
}

func backendWorldSetIsotropicInertiaTolerance(wid uint32, tolerance float32) error {
	_, x := b3wasmAdd()
	if x.worldSetIsotropicInertiaTolerance.Invoke(int(wid), float64(tolerance)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetIsotropicInertiaTolerance(wid uint32) (float32, error) {
	e, x := b3wasmAdd()
	if x.worldGetIsotropicInertiaTolerance.Invoke(int(wid)).Int() == 0 {
		return 0, ErrInvalidWorld
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendWorldEnableSSE2Fallback(wid uint32, flag bool) error {
	_, x := b3wasmAdd()
	if x.worldEnableSSE2Fallback.Invoke(int(wid), boolInt(flag)).Int() == 0 {
		return ErrInvalidWorld
	}
	return nil
}

// readStepBatch decodes the scratch layout written by add_finish_step_batch: i32 count at 0,
// i32 joinCount at 4, then 24-byte task records from offset 8.
func readStepBatch(e *wasmExports, status int) (tasks, joins []rawStepTask, err error) {
	switch status {
	case wasmStatusOK:
	case wasmStatusInvalidID:
		return nil, nil, ErrInvalidWorld
	default:
		return nil, nil, ErrInvalidStep
	}
	e.readScratch(8)
	count, joinCount := int(getI32(0)), int(getI32(4))
	total := count + joinCount
	if count < 0 || joinCount < 0 || total > wasmStepTaskCap {
		return nil, nil, ErrInvalidStep
	}
	if total == 0 {
		return nil, nil, nil
	}
	e.readScratch(8 + total*24)
	all := make([]rawStepTask, total)
	for i := range all {
		off := 8 + i*24
		all[i] = rawStepTask{fn: getU64(off), ctx: getU64(off + 8), taskType: getI32(off + 16), deferred: getI32(off+20) != 0}
	}
	return all[:count:count], all[count:], nil
}

func backendWorldBeginStep(wid uint32, dt float32, substeps int) (tasks, joins []rawStepTask, err error) {
	e, x := b3wasmAdd()
	return readStepBatch(e, x.worldBeginStep.Invoke(int(wid), float64(dt), substeps).Int())
}

func backendWorldContinueStep(wid uint32) (tasks, joins []rawStepTask, err error) {
	e, x := b3wasmAdd()
	return readStepBatch(e, x.worldContinueStep.Invoke(int(wid)).Int())
}

func backendBodySetSafetyFactor(packed uint64, safetyFactor float32) error {
	_, x := b3wasmAdd()
	hi, lo := splitU64(packed)
	if x.bodySetSafetyFactor.Invoke(hi, lo, float64(safetyFactor)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetSafetyFactor(packed uint64) (float32, error) {
	e, x := b3wasmAdd()
	hi, lo := splitU64(packed)
	if x.bodyGetSafetyFactor.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidBody
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendBodyAllowFastRotation(packed uint64, flag bool) error {
	_, x := b3wasmAdd()
	hi, lo := splitU64(packed)
	if x.bodyAllowFastRotation.Invoke(hi, lo, boolInt(flag)).Int() == 0 {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyIsFastRotationAllowed(packed uint64) (bool, error) {
	_, x := b3wasmAdd()
	hi, lo := splitU64(packed)
	rc := x.bodyIsFastRotationAllowed.Invoke(hi, lo).Int()
	if rc < 0 {
		return false, ErrInvalidBody
	}
	return rc != 0, nil
}

func backendBodyGetMinExtent(packed uint64) (float32, error) {
	e, x := b3wasmAdd()
	hi, lo := splitU64(packed)
	if x.bodyGetMinExtent.Invoke(hi, lo).Int() == 0 {
		return 0, ErrInvalidBody
	}
	e.readScratch(4)
	return getF32(0), nil
}

func backendBodyGetMaxExtent(packed uint64) (Vec3, error) {
	e, x := b3wasmAdd()
	hi, lo := splitU64(packed)
	if x.bodyGetMaxExtent.Invoke(hi, lo).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func backendBodyGetMaxExtentOrigin(packed uint64) (Vec3, error) {
	e, x := b3wasmAdd()
	hi, lo := splitU64(packed)
	if x.bodyGetMaxExtentOrigin.Invoke(hi, lo).Int() == 0 {
		return Vec3{}, ErrInvalidBody
	}
	e.readScratch(12)
	return Vec3{X: getF32(0), Y: getF32(4), Z: getF32(8)}, nil
}

func backendShapeSetName(packed uint64, name string) error {
	e, x := b3wasmAdd()
	clear(wasmBuf[:64])
	copy(wasmBuf[:63], name)
	e.writeScratch(64)
	hi, lo := splitU64(packed)
	if x.shapeSetName.Invoke(hi, lo).Int() == 0 {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeGetName(packed uint64) (string, error) {
	e, x := b3wasmAdd()
	hi, lo := splitU64(packed)
	if x.shapeGetName.Invoke(hi, lo).Int() == 0 {
		return "", ErrInvalidShape
	}
	e.readScratch(64)
	return cBytesToString(wasmBuf[:64]), nil
}

func backendShapeApplyBuoyancy(packed uint64, waterNormal Vec3, waterPosition Pos, density float32, waterVelocity Vec3, linearDrag, angularDrag float32, wake bool) error {
	e, x := b3wasmAdd()
	putF64(0, float64(waterPosition.X))
	putF64(8, float64(waterPosition.Y))
	putF64(16, float64(waterPosition.Z))
	putF32(24, waterNormal.X)
	putF32(28, waterNormal.Y)
	putF32(32, waterNormal.Z)
	putF32(36, density)
	putF32(40, waterVelocity.X)
	putF32(44, waterVelocity.Y)
	putF32(48, waterVelocity.Z)
	putF32(52, linearDrag)
	putF32(56, angularDrag)
	e.writeScratch(60)
	hi, lo := splitU64(packed)
	switch x.shapeApplyBuoyancy.Invoke(hi, lo, boolInt(wake)).Int() {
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

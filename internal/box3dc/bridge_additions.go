//go:build cgo && !js

package box3dc

/*
#include "bridge.h"
*/
import "C"
import "unsafe"

// StepTask matches C.box3d_step_task byte-for-byte (24 bytes).
type StepTask struct {
	Fn       uint64
	Context  uint64
	Type     int32
	Deferred int32
}

// MaxStepTasks is the capacity of the task buffer used by WorldBeginStep / WorldContinueStep.
const MaxStepTasks = int(C.BOX3D_MAX_STEP_TASKS)

var (
	_ [unsafe.Sizeof(StepTask{}) - unsafe.Sizeof(C.box3d_step_task{})]byte
	_ [unsafe.Sizeof(C.box3d_step_task{}) - unsafe.Sizeof(StepTask{})]byte
)

func GetMaxManifoldPoints() int {
	return int(C.box3d_get_max_manifold_points())
}

func IsAVX2Available() bool {
	return bool(C.box3d_is_avx2_available())
}

func WorldSetRestitutionIterations(packedWorld uint32, iterations int32) bool {
	return bool(C.box3d_world_set_restitution_iterations(C.uint32_t(packedWorld), C.int32_t(iterations)))
}

func WorldGetRestitutionIterations(packedWorld uint32) (int32, bool) {
	var out C.int32_t
	ok := C.box3d_world_get_restitution_iterations(C.uint32_t(packedWorld), &out)
	return int32(out), bool(ok)
}

func WorldEnableRestitutionPropagation(packedWorld uint32, flag bool) bool {
	return bool(C.box3d_world_enable_restitution_propagation(C.uint32_t(packedWorld), C.bool(flag)))
}

func WorldIsRestitutionPropagationEnabled(packedWorld uint32) (bool, bool) {
	var out C.bool
	ok := C.box3d_world_is_restitution_propagation_enabled(C.uint32_t(packedWorld), &out)
	return bool(out), bool(ok)
}

func WorldSetIsotropicInertiaTolerance(packedWorld uint32, tolerance float32) bool {
	return bool(C.box3d_world_set_isotropic_inertia_tolerance(C.uint32_t(packedWorld), C.float(tolerance)))
}

func WorldGetIsotropicInertiaTolerance(packedWorld uint32) (float32, bool) {
	var out C.float
	ok := C.box3d_world_get_isotropic_inertia_tolerance(C.uint32_t(packedWorld), &out)
	return float32(out), bool(ok)
}

func WorldEnableSSE2Fallback(packedWorld uint32, flag bool) bool {
	return bool(C.box3d_world_enable_sse2_fallback(C.uint32_t(packedWorld), C.bool(flag)))
}

// WorldBeginStep starts a pull-model step and fills out with the first batch as
// [tasks..., joinTasks...]. It returns the status and both counts.
func WorldBeginStep(packedWorld uint32, dt float32, substeps int32, out *[MaxStepTasks]StepTask) (status int32, count, joinCount int) {
	var c, j C.int32_t
	st := C.box3d_world_begin_step(C.uint32_t(packedWorld), C.float(dt), C.int32_t(substeps),
		(*C.box3d_step_task)(unsafe.Pointer(&out[0])), C.int32_t(MaxStepTasks), &c, &j)
	return int32(st), int(c), int(j)
}

// WorldContinueStep advances a pull-model step and fills out with the next batch.
func WorldContinueStep(packedWorld uint32, out *[MaxStepTasks]StepTask) (status int32, count, joinCount int) {
	var c, j C.int32_t
	st := C.box3d_world_continue_step(C.uint32_t(packedWorld),
		(*C.box3d_step_task)(unsafe.Pointer(&out[0])), C.int32_t(MaxStepTasks), &c, &j)
	return int32(st), int(c), int(j)
}

func BodySetSafetyFactor(packedBody uint64, safetyFactor float32) bool {
	return bool(C.box3d_body_set_safety_factor(C.uint64_t(packedBody), C.float(safetyFactor)))
}

func BodyGetSafetyFactor(packedBody uint64) (float32, bool) {
	var out C.float
	ok := C.box3d_body_get_safety_factor(C.uint64_t(packedBody), &out)
	return float32(out), bool(ok)
}

func BodyAllowFastRotation(packedBody uint64, flag bool) bool {
	return bool(C.box3d_body_allow_fast_rotation(C.uint64_t(packedBody), C.bool(flag)))
}

func BodyIsFastRotationAllowed(packedBody uint64) (bool, bool) {
	var out C.bool
	ok := C.box3d_body_is_fast_rotation_allowed(C.uint64_t(packedBody), &out)
	return bool(out), bool(ok)
}

func BodyGetMinExtent(packedBody uint64) (float32, bool) {
	var out C.float
	ok := C.box3d_body_get_min_extent(C.uint64_t(packedBody), &out)
	return float32(out), bool(ok)
}

func BodyGetMaxExtent(packedBody uint64) (Vec3, bool) {
	var out Vec3
	ok := C.box3d_body_get_max_extent(C.uint64_t(packedBody), (*C.box3d_vec3)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodyGetMaxExtentOrigin(packedBody uint64) (Vec3, bool) {
	var out Vec3
	ok := C.box3d_body_get_max_extent_origin(C.uint64_t(packedBody), (*C.box3d_vec3)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

// ShapeNameCap is the size of the name transfer buffer, including the terminating NUL.
const ShapeNameCap = 64

func ShapeSetName(packedShape uint64, name string) bool {
	var buf [ShapeNameCap]byte
	n := copy(buf[:ShapeNameCap-1], name)
	buf[n] = 0
	return bool(C.box3d_shape_set_name(C.uint64_t(packedShape), (*C.char)(unsafe.Pointer(&buf[0]))))
}

func ShapeGetName(packedShape uint64) (string, bool) {
	var buf [ShapeNameCap]byte
	if !C.box3d_shape_get_name(C.uint64_t(packedShape), (*C.char)(unsafe.Pointer(&buf[0])), ShapeNameCap) {
		return "", false
	}
	for i, c := range buf {
		if c == 0 {
			return string(buf[:i]), true
		}
	}
	return string(buf[:]), true
}

func ShapeApplyBuoyancy(packedShape uint64, nx, ny, nz float32, px, py, pz PosScalar, density, vx, vy, vz, linearDrag, angularDrag float32, wake bool) int32 {
	return int32(C.box3d_shape_apply_buoyancy(
		C.uint64_t(packedShape),
		C.float(nx), C.float(ny), C.float(nz),
		C.box3d_pos_scalar(px), C.box3d_pos_scalar(py), C.box3d_pos_scalar(pz),
		C.float(density),
		C.float(vx), C.float(vy), C.float(vz),
		C.float(linearDrag), C.float(angularDrag),
		C.bool(wake),
	))
}

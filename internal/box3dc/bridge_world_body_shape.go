//go:build cgo && !js

package box3dc

/*
#include "bridge.h"
*/
import "C"
import "unsafe"

func RunTask(taskFnPtr, taskCtxPtr uint64) {
	C.box3d_run_task(C.uint64_t(taskFnPtr), C.uint64_t(taskCtxPtr))
}

func SetLengthUnitsPerMeter(lengthUnits float32) {
	C.box3d_set_length_units_per_meter(C.float(lengthUnits))
}

func GetLengthUnitsPerMeter() float32 {
	return float32(C.box3d_get_length_units_per_meter())
}

func SetStallThreshold(seconds float32) {
	C.box3d_set_stall_threshold(C.float(seconds))
}

func GetStallThreshold() float32 {
	return float32(C.box3d_get_stall_threshold())
}

func GetMaxWorldCount() int {
	return int(C.box3d_get_max_world_count())
}

func SetAssertEnabled(enable bool) {
	C.box3d_set_assert_enabled(C.bool(enable))
}

func SetLogEnabled(enable bool) {
	C.box3d_set_log_enabled(C.bool(enable))
}

func SetAllocatorHooksEnabled(enable bool) bool {
	return bool(C.box3d_set_allocator_hooks_enabled(C.bool(enable)))
}

func GetTicks() uint64 {
	return uint64(C.box3d_get_ticks())
}

func GetMilliseconds(ticks uint64) float32 {
	return float32(C.box3d_get_milliseconds(C.uint64_t(ticks)))
}

func GetMillisecondsAndReset(ticks *uint64) float32 {
	var ct C.uint64_t
	if ticks != nil {
		ct = C.uint64_t(*ticks)
	}
	ms := float32(C.box3d_get_milliseconds_and_reset(&ct))
	if ticks != nil {
		*ticks = uint64(ct)
	}
	return ms
}

func Yield() {
	C.box3d_yield()
}

func Sleep(milliseconds int) {
	C.box3d_sleep(C.int32_t(milliseconds))
}

func Hash(seed uint32, data []byte) uint32 {
	if len(data) == 0 {
		return uint32(C.box3d_hash(C.uint32_t(seed), nil, 0))
	}
	return uint32(C.box3d_hash(C.uint32_t(seed), (*C.uint8_t)(unsafe.Pointer(&data[0])), C.int32_t(len(data))))
}

// World extensions

func WorldGetBounds(packedWorld uint32) (AABB, bool) {
	var out AABB
	ok := C.box3d_world_get_bounds(C.uint32_t(packedWorld), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func WorldEnableSleeping(packedWorld uint32, flag bool) bool {
	return bool(C.box3d_world_enable_sleeping(C.uint32_t(packedWorld), C.bool(flag)))
}

func WorldIsSleepingEnabled(packedWorld uint32) (bool, bool) {
	var v C.bool
	if !C.box3d_world_is_sleeping_enabled(C.uint32_t(packedWorld), &v) {
		return false, false
	}
	return bool(v), true
}

func WorldEnableContinuous(packedWorld uint32, flag bool) bool {
	return bool(C.box3d_world_enable_continuous(C.uint32_t(packedWorld), C.bool(flag)))
}

func WorldIsContinuousEnabled(packedWorld uint32) (bool, bool) {
	var v C.bool
	if !C.box3d_world_is_continuous_enabled(C.uint32_t(packedWorld), &v) {
		return false, false
	}
	return bool(v), true
}

func WorldSetRestitutionThreshold(packedWorld uint32, value float32) bool {
	return bool(C.box3d_world_set_restitution_threshold(C.uint32_t(packedWorld), C.float(value)))
}

func WorldGetRestitutionThreshold(packedWorld uint32) (float32, bool) {
	var v C.float
	if !C.box3d_world_get_restitution_threshold(C.uint32_t(packedWorld), &v) {
		return 0, false
	}
	return float32(v), true
}

func WorldSetContactTuning(packedWorld uint32, hertz, dampingRatio, contactSpeed float32) bool {
	return bool(C.box3d_world_set_contact_tuning(C.uint32_t(packedWorld), C.float(hertz), C.float(dampingRatio), C.float(contactSpeed)))
}

func WorldSetContactRecycleDistance(packedWorld uint32, dist float32) bool {
	return bool(C.box3d_world_set_contact_recycle_distance(C.uint32_t(packedWorld), C.float(dist)))
}

func WorldGetContactRecycleDistance(packedWorld uint32) (float32, bool) {
	var v C.float
	if !C.box3d_world_get_contact_recycle_distance(C.uint32_t(packedWorld), &v) {
		return 0, false
	}
	return float32(v), true
}

func WorldSetMaximumLinearSpeed(packedWorld uint32, speed float32) bool {
	return bool(C.box3d_world_set_maximum_linear_speed(C.uint32_t(packedWorld), C.float(speed)))
}

func WorldGetMaximumLinearSpeed(packedWorld uint32) (float32, bool) {
	var v C.float
	if !C.box3d_world_get_maximum_linear_speed(C.uint32_t(packedWorld), &v) {
		return 0, false
	}
	return float32(v), true
}

func WorldEnableWarmStarting(packedWorld uint32, flag bool) bool {
	return bool(C.box3d_world_enable_warm_starting(C.uint32_t(packedWorld), C.bool(flag)))
}

func WorldIsWarmStartingEnabled(packedWorld uint32) (bool, bool) {
	var v C.bool
	if !C.box3d_world_is_warm_starting_enabled(C.uint32_t(packedWorld), &v) {
		return false, false
	}
	return bool(v), true
}

func WorldEnableSpeculative(packedWorld uint32, flag bool) bool {
	return bool(C.box3d_world_enable_speculative(C.uint32_t(packedWorld), C.bool(flag)))
}

func WorldGetProfile(packedWorld uint32) (Profile, bool) {
	var out Profile
	ok := C.box3d_world_get_profile(C.uint32_t(packedWorld), (*C.box3d_profile)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func WorldGetCounters(packedWorld uint32) (Counters, bool) {
	var out Counters
	ok := C.box3d_world_get_counters(C.uint32_t(packedWorld), (*C.box3d_counters)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func WorldGetMaxCapacity(packedWorld uint32) (Capacity, bool) {
	var out Capacity
	ok := C.box3d_world_get_max_capacity(C.uint32_t(packedWorld), (*C.box3d_capacity)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func WorldSetWorkerCount(packedWorld uint32, count int32) bool {
	return bool(C.box3d_world_set_worker_count(C.uint32_t(packedWorld), C.int32_t(count)))
}

func WorldGetWorkerCount(packedWorld uint32) (int, bool) {
	var n C.int32_t
	if !C.box3d_world_get_worker_count(C.uint32_t(packedWorld), &n) {
		return 0, false
	}
	return int(n), true
}

func WorldSetCustomFilterEnabled(packedWorld uint32, enable bool) bool {
	return bool(C.box3d_world_set_custom_filter_enabled(C.uint32_t(packedWorld), C.bool(enable)))
}

func WorldSetPreSolveEnabled(packedWorld uint32, enable bool) bool {
	return bool(C.box3d_world_set_pre_solve_enabled(C.uint32_t(packedWorld), C.bool(enable)))
}

func WorldSetFrictionCallbackEnabled(packedWorld uint32, enable bool) bool {
	return bool(C.box3d_world_set_friction_callback_enabled(C.uint32_t(packedWorld), C.bool(enable)))
}

func WorldSetRestitutionCallbackEnabled(packedWorld uint32, enable bool) bool {
	return bool(C.box3d_world_set_restitution_callback_enabled(C.uint32_t(packedWorld), C.bool(enable)))
}

func WorldExplode(packedWorld uint32, maskBits uint64, px, py, pz PosScalar, radius, falloff, impulsePerArea float32) bool {
	return bool(C.box3d_world_explode(
		C.uint32_t(packedWorld),
		C.uint64_t(maskBits),
		C.box3d_pos_scalar(px), C.box3d_pos_scalar(py), C.box3d_pos_scalar(pz),
		C.float(radius), C.float(falloff), C.float(impulsePerArea),
	))
}

func WorldRebuildStaticTree(packedWorld uint32) bool {
	return bool(C.box3d_world_rebuild_static_tree(C.uint32_t(packedWorld)))
}

func WorldDumpMemoryStats(packedWorld uint32) bool {
	return bool(C.box3d_world_dump_memory_stats(C.uint32_t(packedWorld)))
}

func WorldDumpShapeBounds(packedWorld uint32, bodyType int32) bool {
	return bool(C.box3d_world_dump_shape_bounds(C.uint32_t(packedWorld), C.int32_t(bodyType)))
}

func WorldDumpAwake(packedWorld uint32) bool {
	return bool(C.box3d_world_dump_awake(C.uint32_t(packedWorld)))
}

func WorldDump(packedWorld uint32) bool {
	return bool(C.box3d_world_dump(C.uint32_t(packedWorld)))
}

// Body extensions

func BodySetType(packedBody uint64, bodyType int32) int32 {
	return int32(C.box3d_body_set_type(C.uint64_t(packedBody), C.int32_t(bodyType)))
}

func BodySetName(packedBody uint64, name string) bool {
	var buf [64]byte
	n := copy(buf[:63], name)
	buf[n] = 0
	return bool(C.box3d_body_set_name(C.uint64_t(packedBody), (*C.char)(unsafe.Pointer(&buf[0]))))
}

func BodyGetName(packedBody uint64) (string, bool) {
	var buf [64]byte
	if !C.box3d_body_get_name(C.uint64_t(packedBody), (*C.char)(unsafe.Pointer(&buf[0])), 64) {
		return "", false
	}
	for i, c := range buf {
		if c == 0 {
			return string(buf[:i]), true
		}
	}
	return string(buf[:]), true
}

func BodyGetLocalPoint(packedBody uint64, wx, wy, wz PosScalar) (Vec3, bool) {
	var out Vec3
	ok := C.box3d_body_get_local_point(
		C.uint64_t(packedBody),
		C.box3d_pos_scalar(wx), C.box3d_pos_scalar(wy), C.box3d_pos_scalar(wz),
		(*C.box3d_vec3)(unsafe.Pointer(&out)),
	)
	return out, bool(ok)
}

func BodyGetWorldPoint(packedBody uint64, lx, ly, lz float32) (ox, oy, oz PosScalar, ok bool) {
	var x, y, z C.box3d_pos_scalar
	if !C.box3d_body_get_world_point(C.uint64_t(packedBody), C.float(lx), C.float(ly), C.float(lz), &x, &y, &z) {
		return 0, 0, 0, false
	}
	return PosScalar(x), PosScalar(y), PosScalar(z), true
}

func BodyGetLocalVector(packedBody uint64, wx, wy, wz float32) (Vec3, bool) {
	var out Vec3
	ok := C.box3d_body_get_local_vector(C.uint64_t(packedBody), C.float(wx), C.float(wy), C.float(wz), (*C.box3d_vec3)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodyGetWorldVector(packedBody uint64, lx, ly, lz float32) (Vec3, bool) {
	var out Vec3
	ok := C.box3d_body_get_world_vector(C.uint64_t(packedBody), C.float(lx), C.float(ly), C.float(lz), (*C.box3d_vec3)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodyGetLocalPointVelocity(packedBody uint64, lx, ly, lz float32) (Vec3, bool) {
	var out Vec3
	ok := C.box3d_body_get_local_point_velocity(C.uint64_t(packedBody), C.float(lx), C.float(ly), C.float(lz), (*C.box3d_vec3)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodyGetWorldPointVelocity(packedBody uint64, wx, wy, wz PosScalar) (Vec3, bool) {
	var out Vec3
	ok := C.box3d_body_get_world_point_velocity(
		C.uint64_t(packedBody),
		C.box3d_pos_scalar(wx), C.box3d_pos_scalar(wy), C.box3d_pos_scalar(wz),
		(*C.box3d_vec3)(unsafe.Pointer(&out)),
	)
	return out, bool(ok)
}

func BodyGetLocalRotationalInertia(packedBody uint64) (Matrix3, bool) {
	var out Matrix3
	ok := C.box3d_body_get_local_rotational_inertia(C.uint64_t(packedBody), (*C.box3d_matrix3)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodyGetInverseMass(packedBody uint64) (float32, bool) {
	var v C.float
	if !C.box3d_body_get_inverse_mass(C.uint64_t(packedBody), &v) {
		return 0, false
	}
	return float32(v), true
}

func BodyGetWorldInverseRotationalInertia(packedBody uint64) (Matrix3, bool) {
	var out Matrix3
	ok := C.box3d_body_get_world_inverse_rotational_inertia(C.uint64_t(packedBody), (*C.box3d_matrix3)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodyGetLocalCenterOfMass(packedBody uint64) (Vec3, bool) {
	var out Vec3
	ok := C.box3d_body_get_local_center_of_mass(C.uint64_t(packedBody), (*C.box3d_vec3)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodyGetMassData(packedBody uint64) (MassData, bool) {
	var out MassData
	ok := C.box3d_body_get_mass_data(C.uint64_t(packedBody), (*C.box3d_mass_data)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodySetMassData(packedBody uint64, md MassData) int32 {
	return int32(C.box3d_body_set_mass_data(C.uint64_t(packedBody), (*C.box3d_mass_data)(unsafe.Pointer(&md))))
}

func BodyGetLinearDamping(packedBody uint64) (float32, bool) {
	var v C.float
	if !C.box3d_body_get_linear_damping(C.uint64_t(packedBody), &v) {
		return 0, false
	}
	return float32(v), true
}

func BodySetLinearDamping(packedBody uint64, damping float32) bool {
	return bool(C.box3d_body_set_linear_damping(C.uint64_t(packedBody), C.float(damping)))
}

func BodyGetAngularDamping(packedBody uint64) (float32, bool) {
	var v C.float
	if !C.box3d_body_get_angular_damping(C.uint64_t(packedBody), &v) {
		return 0, false
	}
	return float32(v), true
}

func BodySetAngularDamping(packedBody uint64, damping float32) bool {
	return bool(C.box3d_body_set_angular_damping(C.uint64_t(packedBody), C.float(damping)))
}

func BodyGetGravityScale(packedBody uint64) (float32, bool) {
	var v C.float
	if !C.box3d_body_get_gravity_scale(C.uint64_t(packedBody), &v) {
		return 0, false
	}
	return float32(v), true
}

func BodySetGravityScale(packedBody uint64, scale float32) bool {
	return bool(C.box3d_body_set_gravity_scale(C.uint64_t(packedBody), C.float(scale)))
}

func BodyEnableSleep(packedBody uint64, enable bool) bool {
	return bool(C.box3d_body_enable_sleep(C.uint64_t(packedBody), C.bool(enable)))
}

func BodyIsSleepEnabled(packedBody uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_body_is_sleep_enabled(C.uint64_t(packedBody), &v) {
		return false, false
	}
	return bool(v), true
}

func BodyGetSleepThreshold(packedBody uint64) (float32, bool) {
	var v C.float
	if !C.box3d_body_get_sleep_threshold(C.uint64_t(packedBody), &v) {
		return 0, false
	}
	return float32(v), true
}

func BodySetSleepThreshold(packedBody uint64, threshold float32) bool {
	return bool(C.box3d_body_set_sleep_threshold(C.uint64_t(packedBody), C.float(threshold)))
}

func BodyIsEnabled(packedBody uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_body_is_enabled(C.uint64_t(packedBody), &v) {
		return false, false
	}
	return bool(v), true
}

func BodyDisable(packedBody uint64) bool {
	return bool(C.box3d_body_disable(C.uint64_t(packedBody)))
}

func BodyEnable(packedBody uint64) bool {
	return bool(C.box3d_body_enable(C.uint64_t(packedBody)))
}

func BodyGetMotionLocks(packedBody uint64) (uint8, bool) {
	var mask C.uint8_t
	if !C.box3d_body_get_motion_locks(C.uint64_t(packedBody), &mask) {
		return 0, false
	}
	return uint8(mask), true
}

func BodySetMotionLocks(packedBody uint64, mask6 uint8) int32 {
	return int32(C.box3d_body_set_motion_locks(C.uint64_t(packedBody), C.uint8_t(mask6)))
}

func BodyIsBullet(packedBody uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_body_is_bullet(C.uint64_t(packedBody), &v) {
		return false, false
	}
	return bool(v), true
}

func BodySetBullet(packedBody uint64, flag bool) bool {
	return bool(C.box3d_body_set_bullet(C.uint64_t(packedBody), C.bool(flag)))
}

func BodyEnableContactRecycling(packedBody uint64, flag bool) bool {
	return bool(C.box3d_body_enable_contact_recycling(C.uint64_t(packedBody), C.bool(flag)))
}

func BodyIsContactRecyclingEnabled(packedBody uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_body_is_contact_recycling_enabled(C.uint64_t(packedBody), &v) {
		return false, false
	}
	return bool(v), true
}

func BodyComputeAABB(packedBody uint64) (AABB, bool) {
	var out AABB
	ok := C.box3d_body_compute_aabb(C.uint64_t(packedBody), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodyGetClosestPoint(packedBody uint64, tx, ty, tz float32) (Vec3, float32, bool) {
	var pt Vec3
	var dist C.float
	ok := C.box3d_body_get_closest_point(
		C.uint64_t(packedBody),
		C.float(tx), C.float(ty), C.float(tz),
		(*C.box3d_vec3)(unsafe.Pointer(&pt)),
		&dist,
	)
	return pt, float32(dist), bool(ok)
}

// Shape extensions

func ShapeSetDensity(packedShape uint64, density float32, updateBodyMass bool) int32 {
	return int32(C.box3d_shape_set_density(C.uint64_t(packedShape), C.float(density), C.bool(updateBodyMass)))
}

func ShapeGetSurfaceMaterial(packedShape uint64) (SurfaceMaterial, int32) {
	var out SurfaceMaterial
	st := C.box3d_shape_get_surface_material(C.uint64_t(packedShape), (*C.box3d_surface_material)(unsafe.Pointer(&out)))
	return out, int32(st)
}

func ShapeSetSurfaceMaterial(packedShape uint64, mat SurfaceMaterial) int32 {
	return int32(C.box3d_shape_set_surface_material(C.uint64_t(packedShape), (*C.box3d_surface_material)(unsafe.Pointer(&mat))))
}

func ShapeGetMeshMaterialCount(packedShape uint64) (int, bool) {
	var n C.int32_t
	if !C.box3d_shape_get_mesh_material_count(C.uint64_t(packedShape), &n) {
		return 0, false
	}
	return int(n), true
}

func ShapeGetMeshSurfaceMaterial(packedShape uint64, index int32) (SurfaceMaterial, int32) {
	var out SurfaceMaterial
	st := C.box3d_shape_get_mesh_surface_material(C.uint64_t(packedShape), C.int32_t(index), (*C.box3d_surface_material)(unsafe.Pointer(&out)))
	return out, int32(st)
}

func ShapeSetMeshMaterial(packedShape uint64, index int32, mat SurfaceMaterial) int32 {
	return int32(C.box3d_shape_set_mesh_material(C.uint64_t(packedShape), C.int32_t(index), (*C.box3d_surface_material)(unsafe.Pointer(&mat))))
}

func ShapeGetFilter(packedShape uint64) (cat, mask uint64, group int32, ok bool) {
	var c, m C.uint64_t
	var g C.int32_t
	if !C.box3d_shape_get_filter(C.uint64_t(packedShape), &c, &m, &g) {
		return 0, 0, 0, false
	}
	return uint64(c), uint64(m), int32(g), true
}

func ShapeSetFilter(packedShape uint64, cat, mask uint64, group int32, invokeContacts bool) bool {
	return bool(C.box3d_shape_set_filter(C.uint64_t(packedShape), C.uint64_t(cat), C.uint64_t(mask), C.int32_t(group), C.bool(invokeContacts)))
}

func ShapeEnablePreSolveEvents(packedShape uint64, flag bool) bool {
	return bool(C.box3d_shape_enable_pre_solve_events(C.uint64_t(packedShape), C.bool(flag)))
}

func ShapeArePreSolveEventsEnabled(packedShape uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_shape_are_pre_solve_events_enabled(C.uint64_t(packedShape), &v) {
		return false, false
	}
	return bool(v), true
}

func ShapeRayCast(packedShape uint64, ox, oy, oz PosScalar, tx, ty, tz float32) (RayResult, bool) {
	var cres C.box3d_ray_result
	ok := C.box3d_shape_ray_cast(
		C.uint64_t(packedShape),
		C.box3d_pos_scalar(ox), C.box3d_pos_scalar(oy), C.box3d_pos_scalar(oz),
		C.float(tx), C.float(ty), C.float(tz),
		&cres,
	)
	if !ok {
		return RayResult{}, false
	}
	return RayResult{
		ShapeIndex1:     int32(cres.shapeIndex1),
		ShapeWorld0:     uint16(cres.shapeWorld0),
		ShapeGeneration: uint16(cres.shapeGeneration),
		PointX:          PosScalar(cres.pointX),
		PointY:          PosScalar(cres.pointY),
		PointZ:          PosScalar(cres.pointZ),
		NormalX:         float32(cres.normalX),
		NormalY:         float32(cres.normalY),
		NormalZ:         float32(cres.normalZ),
		UserMaterialID:  uint64(cres.userMaterialId),
		Fraction:        float32(cres.fraction),
		TriangleIndex:   int32(cres.triangleIndex),
		ChildIndex:      int32(cres.childIndex),
		Hit:             bool(cres.hit),
	}, true
}

func ShapeGetSphere(packedShape uint64) (cx, cy, cz, r float32, status int32) {
	var x, y, z, rad C.float
	st := C.box3d_shape_get_sphere(C.uint64_t(packedShape), &x, &y, &z, &rad)
	return float32(x), float32(y), float32(z), float32(rad), int32(st)
}

func ShapeGetCapsule(packedShape uint64) (c1x, c1y, c1z, c2x, c2y, c2z, r float32, status int32) {
	var x1, y1, z1, x2, y2, z2, rad C.float
	st := C.box3d_shape_get_capsule(C.uint64_t(packedShape), &x1, &y1, &z1, &x2, &y2, &z2, &rad)
	return float32(x1), float32(y1), float32(z1), float32(x2), float32(y2), float32(z2), float32(rad), int32(st)
}

func ShapeGetMeshScale(packedShape uint64) (sx, sy, sz float32, status int32) {
	var x, y, z C.float
	st := C.box3d_shape_get_mesh_scale(C.uint64_t(packedShape), &x, &y, &z)
	return float32(x), float32(y), float32(z), int32(st)
}

func ShapeSetSphere(packedShape uint64, cx, cy, cz, r float32) bool {
	return bool(C.box3d_shape_set_sphere(C.uint64_t(packedShape), C.float(cx), C.float(cy), C.float(cz), C.float(r)))
}

func ShapeSetCapsule(packedShape uint64, c1x, c1y, c1z, c2x, c2y, c2z, r float32) bool {
	return bool(C.box3d_shape_set_capsule(
		C.uint64_t(packedShape),
		C.float(c1x), C.float(c1y), C.float(c1z),
		C.float(c2x), C.float(c2y), C.float(c2z),
		C.float(r),
	))
}

func ShapeSetHull(packedShape uint64, hullSlot int32) int32 {
	return int32(C.box3d_shape_set_hull(C.uint64_t(packedShape), C.int32_t(hullSlot)))
}

func ShapeSetMesh(packedShape uint64, meshSlot int32, sx, sy, sz float32) int32 {
	return int32(C.box3d_shape_set_mesh(C.uint64_t(packedShape), C.int32_t(meshSlot), C.float(sx), C.float(sy), C.float(sz)))
}

func ShapeGetAABB(packedShape uint64) (AABB, bool) {
	var out AABB
	ok := C.box3d_shape_get_aabb(C.uint64_t(packedShape), (*C.box3d_aabb)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ShapeComputeMassData(packedShape uint64) (MassData, bool) {
	var out MassData
	ok := C.box3d_shape_compute_mass_data(C.uint64_t(packedShape), (*C.box3d_mass_data)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func ShapeGetClosestPoint(packedShape uint64, tx, ty, tz float32) (Vec3, int32) {
	var out Vec3
	st := C.box3d_shape_get_closest_point(C.uint64_t(packedShape), C.float(tx), C.float(ty), C.float(tz), (*C.box3d_vec3)(unsafe.Pointer(&out)))
	return out, int32(st)
}

func ShapeApplyWind(packedShape uint64, wx, wy, wz, drag, lift, maxSpeed float32, wake bool) bool {
	return bool(C.box3d_shape_apply_wind(
		C.uint64_t(packedShape),
		C.float(wx), C.float(wy), C.float(wz),
		C.float(drag), C.float(lift), C.float(maxSpeed),
		C.bool(wake),
	))
}

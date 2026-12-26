//go:build cgo && !js

package box3dc

/*
#include "bridge.h"
*/
import "C"
import "unsafe"

type JointBaseDef struct {
	PackedBodyA            uint64
	PackedBodyB            uint64
	FrameAPX, FrameAPY     float32
	FrameAPZ, FrameAQX     float32
	FrameAQY, FrameAQZ     float32
	FrameAQW, FrameBPX     float32
	FrameBPY, FrameBPZ     float32
	FrameBQX, FrameBQY     float32
	FrameBQZ, FrameBQW     float32
	ForceThreshold         float32
	TorqueThreshold        float32
	ConstraintHertz        float32
	ConstraintDampingRatio float32
	DrawScale              float32
	CollideConnected       int32
}

type ParallelJointDef struct {
	Base         JointBaseDef
	Hertz        float32
	DampingRatio float32
	MaxTorque    float32
	Pad          float32
}

type DistanceJointDef struct {
	Base             JointBaseDef
	Length           float32
	LowerSpringForce float32
	UpperSpringForce float32
	Hertz            float32
	DampingRatio     float32
	MinLength        float32
	MaxLength        float32
	MaxMotorForce    float32
	MotorSpeed       float32
	EnableSpring     int32
	EnableLimit      int32
	EnableMotor      int32
}

type MotorJointDef struct {
	Base                JointBaseDef
	LinVelX, LinVelY    float32
	LinVelZ             float32
	MaxVelocityForce    float32
	AngVelX, AngVelY    float32
	AngVelZ             float32
	MaxVelocityTorque   float32
	LinearHertz         float32
	LinearDampingRatio  float32
	MaxSpringForce      float32
	AngularHertz        float32
	AngularDampingRatio float32
	MaxSpringTorque     float32
}

type PrismaticJointDef struct {
	Base              JointBaseDef
	Hertz             float32
	DampingRatio      float32
	TargetTranslation float32
	LowerTranslation  float32
	UpperTranslation  float32
	MaxMotorForce     float32
	MotorSpeed        float32
	EnableSpring      int32
	EnableLimit       int32
	EnableMotor       int32
}

type RevoluteJointDef struct {
	Base            JointBaseDef
	TargetAngle     float32
	Hertz           float32
	DampingRatio    float32
	LowerAngle      float32
	UpperAngle      float32
	MaxMotorTorque  float32
	MotorSpeed      float32
	EnableSpring    int32
	EnableLimit     int32
	EnableMotor     int32
	MaxSpringTorque float32
	Pad             int32
}

type SphericalJointDef struct {
	Base             JointBaseDef
	Hertz            float32
	DampingRatio     float32
	TargetRotX       float32
	TargetRotY       float32
	TargetRotZ       float32
	TargetRotW       float32
	ConeAngle        float32
	LowerTwistAngle  float32
	UpperTwistAngle  float32
	MaxMotorTorque   float32
	MotorVelX        float32
	MotorVelY        float32
	MotorVelZ        float32
	EnableSpring     int32
	EnableConeLimit  int32
	EnableTwistLimit int32
	EnableMotor      int32
	Pad              int32
}

type WeldJointDef struct {
	Base                JointBaseDef
	LinearHertz         float32
	AngularHertz        float32
	LinearDampingRatio  float32
	AngularDampingRatio float32
}

type WheelJointDef struct {
	Base                   JointBaseDef
	SuspensionHertz        float32
	SuspensionDampingRatio float32
	LowerSuspensionLimit   float32
	UpperSuspensionLimit   float32
	MaxSpinTorque          float32
	SpinSpeed              float32
	SteeringHertz          float32
	SteeringDampingRatio   float32
	TargetSteeringAngle    float32
	MaxSteeringTorque      float32
	LowerSteeringLimit     float32
	UpperSteeringLimit     float32
	EnableSuspensionSpring int32
	EnableSuspensionLimit  int32
	EnableSpinMotor        int32
	EnableSteering         int32
	EnableSteeringLimit    int32
	Pad                    int32
}

type MotionLockJointDef struct {
	Base          JointBaseDef
	LockLinearX   int32
	LockLinearY   int32
	LockLinearZ   int32
	LockAngularXY int32
}

type MoverJointDef struct {
	Base             JointBaseDef
	LinVelX, LinVelY float32
	LinVelZ          float32
	MaxForce         float32
}

type PogoJointDef struct {
	Base                JointBaseDef
	NormalX, NormalY    float32
	NormalZ             float32
	Hertz               float32
	DampingRatio        float32
	RestLength          float32
	MaxTensionForce     float32
	MaxCompressionForce float32
	Impulse             float32
	Velocity            float32
}

type TireJointDef struct {
	Base                   JointBaseDef
	NormalX, NormalY       float32
	NormalZ                float32
	Radius                 float32
	HalfWidth              float32
	MaxSuspensionLength    float32
	RestLength             float32
	SuspensionHertz        float32
	SuspensionDampingRatio float32
	BumpDampingRatio       float32
	MaxSuspensionForce     float32
	BumpStopHertz          float32
	BumpStopDampingRatio   float32
	LateralFriction        float32
	RollingFriction        float32
	RollingResistance      float32
	BrakeForce             float32
	TireForceHeight        float32
	SuspensionImpulse      float32
	StopImpulse            float32
	LateralImpulse         float32
	RollingImpulse         float32
}

var (
	_ [unsafe.Sizeof(JointBaseDef{}) - unsafe.Sizeof(C.box3d_joint_base_def{})]byte
	_ [unsafe.Sizeof(C.box3d_joint_base_def{}) - unsafe.Sizeof(JointBaseDef{})]byte
	_ [unsafe.Sizeof(ParallelJointDef{}) - unsafe.Sizeof(C.box3d_parallel_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_parallel_joint_def{}) - unsafe.Sizeof(ParallelJointDef{})]byte
	_ [unsafe.Sizeof(DistanceJointDef{}) - unsafe.Sizeof(C.box3d_distance_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_distance_joint_def{}) - unsafe.Sizeof(DistanceJointDef{})]byte
	_ [unsafe.Sizeof(MotorJointDef{}) - unsafe.Sizeof(C.box3d_motor_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_motor_joint_def{}) - unsafe.Sizeof(MotorJointDef{})]byte
	_ [unsafe.Sizeof(PrismaticJointDef{}) - unsafe.Sizeof(C.box3d_prismatic_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_prismatic_joint_def{}) - unsafe.Sizeof(PrismaticJointDef{})]byte
	_ [unsafe.Sizeof(RevoluteJointDef{}) - unsafe.Sizeof(C.box3d_revolute_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_revolute_joint_def{}) - unsafe.Sizeof(RevoluteJointDef{})]byte
	_ [unsafe.Sizeof(SphericalJointDef{}) - unsafe.Sizeof(C.box3d_spherical_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_spherical_joint_def{}) - unsafe.Sizeof(SphericalJointDef{})]byte
	_ [unsafe.Sizeof(WeldJointDef{}) - unsafe.Sizeof(C.box3d_weld_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_weld_joint_def{}) - unsafe.Sizeof(WeldJointDef{})]byte
	_ [unsafe.Sizeof(WheelJointDef{}) - unsafe.Sizeof(C.box3d_wheel_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_wheel_joint_def{}) - unsafe.Sizeof(WheelJointDef{})]byte
	_ [unsafe.Sizeof(MotionLockJointDef{}) - unsafe.Sizeof(C.box3d_motion_lock_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_motion_lock_joint_def{}) - unsafe.Sizeof(MotionLockJointDef{})]byte
	_ [unsafe.Sizeof(MoverJointDef{}) - unsafe.Sizeof(C.box3d_mover_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_mover_joint_def{}) - unsafe.Sizeof(MoverJointDef{})]byte
	_ [unsafe.Sizeof(PogoJointDef{}) - unsafe.Sizeof(C.box3d_pogo_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_pogo_joint_def{}) - unsafe.Sizeof(PogoJointDef{})]byte
	_ [unsafe.Sizeof(TireJointDef{}) - unsafe.Sizeof(C.box3d_tire_joint_def{})]byte
	_ [unsafe.Sizeof(C.box3d_tire_joint_def{}) - unsafe.Sizeof(TireJointDef{})]byte
)

func CreateParallelJoint(packedWorld uint32, def ParallelJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_parallel_joint(C.uint32_t(packedWorld), (*C.box3d_parallel_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateDistanceJoint(packedWorld uint32, def DistanceJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_distance_joint(C.uint32_t(packedWorld), (*C.box3d_distance_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateFilterJoint(packedWorld uint32, def JointBaseDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_filter_joint(C.uint32_t(packedWorld), (*C.box3d_joint_base_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateMotorJoint(packedWorld uint32, def MotorJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_motor_joint(C.uint32_t(packedWorld), (*C.box3d_motor_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreatePrismaticJoint(packedWorld uint32, def PrismaticJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_prismatic_joint(C.uint32_t(packedWorld), (*C.box3d_prismatic_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateRevoluteJoint(packedWorld uint32, def RevoluteJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_revolute_joint(C.uint32_t(packedWorld), (*C.box3d_revolute_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateSphericalJoint(packedWorld uint32, def SphericalJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_spherical_joint(C.uint32_t(packedWorld), (*C.box3d_spherical_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateWeldJoint(packedWorld uint32, def WeldJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_weld_joint(C.uint32_t(packedWorld), (*C.box3d_weld_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateWheelJoint(packedWorld uint32, def WheelJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_wheel_joint(C.uint32_t(packedWorld), (*C.box3d_wheel_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateMotionLockJoint(packedWorld uint32, def MotionLockJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_motion_lock_joint(C.uint32_t(packedWorld), (*C.box3d_motion_lock_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateMoverJoint(packedWorld uint32, def MoverJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_mover_joint(C.uint32_t(packedWorld), (*C.box3d_mover_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreatePogoJoint(packedWorld uint32, def PogoJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_pogo_joint(C.uint32_t(packedWorld), (*C.box3d_pogo_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func CreateTireJoint(packedWorld uint32, def TireJointDef) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_create_tire_joint(C.uint32_t(packedWorld), (*C.box3d_tire_joint_def)(unsafe.Pointer(&def)), &out)
	return uint64(out), int32(st)
}

func JointTireSetContact(packedJoint uint64, px, py, pz, nx, ny, nz float32) int32 {
	return int32(C.box3d_joint_tire_set_contact(
		C.uint64_t(packedJoint),
		C.float(px), C.float(py), C.float(pz),
		C.float(nx), C.float(ny), C.float(nz),
	))
}

func DestroyJoint(packedJoint uint64, wakeAttached bool) bool {
	return bool(C.box3d_destroy_joint(C.uint64_t(packedJoint), C.bool(wakeAttached)))
}

func JointIsValid(packedJoint uint64) bool {
	return bool(C.box3d_joint_is_valid(C.uint64_t(packedJoint)))
}

func JointGetType(packedJoint uint64) (int32, int32) {
	var out C.int32_t
	st := C.box3d_joint_get_type(C.uint64_t(packedJoint), &out)
	return int32(out), int32(st)
}

func JointGetBodyA(packedJoint uint64) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_joint_get_body_a(C.uint64_t(packedJoint), &out)
	return uint64(out), int32(st)
}

func JointGetBodyB(packedJoint uint64) (uint64, int32) {
	var out C.uint64_t
	st := C.box3d_joint_get_body_b(C.uint64_t(packedJoint), &out)
	return uint64(out), int32(st)
}

func JointGetLocalFrame(packedJoint uint64, isB bool) (px, py, pz, qx, qy, qz, qw float32, st int32) {
	var cpx, cpy, cpz, cqx, cqy, cqz, cqw C.float
	cst := C.box3d_joint_get_local_frame(C.uint64_t(packedJoint), C.bool(isB), &cpx, &cpy, &cpz, &cqx, &cqy, &cqz, &cqw)
	return float32(cpx), float32(cpy), float32(cpz), float32(cqx), float32(cqy), float32(cqz), float32(cqw), int32(cst)
}

func JointSetLocalFrame(packedJoint uint64, isB bool, px, py, pz, qx, qy, qz, qw float32) int32 {
	return int32(C.box3d_joint_set_local_frame(
		C.uint64_t(packedJoint), C.bool(isB),
		C.float(px), C.float(py), C.float(pz),
		C.float(qx), C.float(qy), C.float(qz), C.float(qw),
	))
}

func JointWakeBodies(packedJoint uint64) int32 {
	return int32(C.box3d_joint_wake_bodies(C.uint64_t(packedJoint)))
}

func JointGetBool(packedJoint uint64, expectedType, op int32) (bool, int32) {
	var out C.bool
	st := C.box3d_joint_get_bool(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), &out)
	return bool(out), int32(st)
}

func JointSetBool(packedJoint uint64, expectedType, op int32, val bool) int32 {
	return int32(C.box3d_joint_set_bool(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), C.bool(val)))
}

func JointGetF32(packedJoint uint64, expectedType, op int32) (float32, int32) {
	var out C.float
	st := C.box3d_joint_get_f32(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), &out)
	return float32(out), int32(st)
}

func JointSetF32(packedJoint uint64, expectedType, op int32, val float32) int32 {
	return int32(C.box3d_joint_set_f32(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), C.float(val)))
}

func JointGetF32x2(packedJoint uint64, expectedType, op int32) (float32, float32, int32) {
	var a, b C.float
	st := C.box3d_joint_get_f32x2(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), &a, &b)
	return float32(a), float32(b), int32(st)
}

func JointSetF32x2(packedJoint uint64, expectedType, op int32, a, b float32) int32 {
	return int32(C.box3d_joint_set_f32x2(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), C.float(a), C.float(b)))
}

func JointGetVec3(packedJoint uint64, expectedType, op int32) (Vec3, int32) {
	var v C.box3d_vec3
	st := C.box3d_joint_get_vec3(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), &v)
	return Vec3{X: float32(v.x), Y: float32(v.y), Z: float32(v.z)}, int32(st)
}

func JointSetVec3(packedJoint uint64, expectedType, op int32, x, y, z float32) int32 {
	return int32(C.box3d_joint_set_vec3(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), C.float(x), C.float(y), C.float(z)))
}

func JointGetQuat(packedJoint uint64, expectedType, op int32) (x, y, z, w float32, st int32) {
	var cx, cy, cz, cw C.float
	cst := C.box3d_joint_get_quat(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), &cx, &cy, &cz, &cw)
	return float32(cx), float32(cy), float32(cz), float32(cw), int32(cst)
}

func JointSetQuat(packedJoint uint64, expectedType, op int32, x, y, z, w float32) int32 {
	return int32(C.box3d_joint_set_quat(C.uint64_t(packedJoint), C.int32_t(expectedType), C.int32_t(op), C.float(x), C.float(y), C.float(z), C.float(w)))
}

func WorldGetJointEventCount(packedWorld uint32) (int32, bool) {
	var cnt C.int32_t
	ok := bool(C.box3d_world_get_joint_event_count(C.uint32_t(packedWorld), &cnt))
	return int32(cnt), ok
}

func WorldReadJointEvents(packedWorld uint32, dst []uint64) int32 {
	if len(dst) == 0 {
		return 0
	}
	return int32(C.box3d_world_read_joint_events(C.uint32_t(packedWorld), (*C.uint64_t)(unsafe.Pointer(&dst[0])), C.int32_t(len(dst))))
}

func BodyGetJointCount(packedBody uint64) (int32, bool) {
	var cnt C.int32_t
	ok := bool(C.box3d_body_get_joint_count(C.uint64_t(packedBody), &cnt))
	return int32(cnt), ok
}

func BodyGetJoints(packedBody uint64, dst []uint64) int32 {
	if len(dst) == 0 {
		return 0
	}
	return int32(C.box3d_body_get_joints(C.uint64_t(packedBody), (*C.uint64_t)(unsafe.Pointer(&dst[0])), C.int32_t(len(dst))))
}

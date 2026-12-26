//go:build js && wasm

package box3d

import (
	"encoding/binary"
	"math"
	"sync"
	"syscall/js"
)

type wasmJointExports struct {
	jntPtr uint32

	createJoint         js.Value
	destroyJoint        js.Value
	jointIsValid        js.Value
	jointGetType        js.Value
	jointGetBody        js.Value
	jointGetLocalFrame  js.Value
	jointSetLocalFrame  js.Value
	jointWakeBodies     js.Value
	jointTireSetContact js.Value
	jointGetBool        js.Value
	jointSetBool        js.Value
	jointGetF32         js.Value
	jointSetF32         js.Value
	jointGetF32x2       js.Value
	jointSetF32x2       js.Value
	jointGetVec3        js.Value
	jointSetVec3        js.Value
	jointGetQuat        js.Value
	jointSetQuat        js.Value
	worldJointEventCnt  js.Value
	worldReadJointEvts  js.Value
	bodyGetJointCnt     js.Value
	bodyGetJoints       js.Value
}

var (
	wasmJntOnce sync.Once
	wxJnt       wasmJointExports
	wasmJntBuf  [512]byte
)

func b3wasmJnt() (*wasmExports, *wasmJointExports) {
	e := b3wasm()
	wasmJntOnce.Do(func() {
		mod := js.Global().Get("__box3d")
		wxJnt = wasmJointExports{
			jntPtr:              uint32(mod.Get("box3d_wasm_jnt_buf").Invoke().Int()),
			createJoint:         mod.Get("box3d_wasm_create_joint"),
			destroyJoint:        mod.Get("box3d_wasm_destroy_joint"),
			jointIsValid:        mod.Get("box3d_wasm_joint_is_valid"),
			jointGetType:        mod.Get("box3d_wasm_joint_get_type"),
			jointGetBody:        mod.Get("box3d_wasm_joint_get_body"),
			jointGetLocalFrame:  mod.Get("box3d_wasm_joint_get_local_frame"),
			jointSetLocalFrame:  mod.Get("box3d_wasm_joint_set_local_frame"),
			jointWakeBodies:     mod.Get("box3d_wasm_joint_wake_bodies"),
			jointTireSetContact: mod.Get("box3d_wasm_joint_tire_set_contact"),
			jointGetBool:        mod.Get("box3d_wasm_joint_get_bool"),
			jointSetBool:        mod.Get("box3d_wasm_joint_set_bool"),
			jointGetF32:         mod.Get("box3d_wasm_joint_get_f32"),
			jointSetF32:         mod.Get("box3d_wasm_joint_set_f32"),
			jointGetF32x2:       mod.Get("box3d_wasm_joint_get_f32x2"),
			jointSetF32x2:       mod.Get("box3d_wasm_joint_set_f32x2"),
			jointGetVec3:        mod.Get("box3d_wasm_joint_get_vec3"),
			jointSetVec3:        mod.Get("box3d_wasm_joint_set_vec3"),
			jointGetQuat:        mod.Get("box3d_wasm_joint_get_quat"),
			jointSetQuat:        mod.Get("box3d_wasm_joint_set_quat"),
			worldJointEventCnt:  mod.Get("box3d_wasm_world_get_joint_event_count"),
			worldReadJointEvts:  mod.Get("box3d_wasm_world_read_joint_events"),
			bodyGetJointCnt:     mod.Get("box3d_wasm_body_get_joint_count"),
			bodyGetJoints:       mod.Get("box3d_wasm_body_get_joints"),
		}
	})
	return e, &wxJnt
}

func jntPutF32(off int, v float32) {
	binary.LittleEndian.PutUint32(wasmJntBuf[off:off+4], math.Float32bits(v))
}

func jntPutI32(off int, v int32) {
	binary.LittleEndian.PutUint32(wasmJntBuf[off:off+4], uint32(v))
}

func jntPutBoolI32(off int, v bool) {
	if v {
		jntPutI32(off, 1)
	} else {
		jntPutI32(off, 0)
	}
}

func jntPutU64(off int, v uint64) {
	binary.LittleEndian.PutUint64(wasmJntBuf[off:off+8], v)
}

func jntGetF32(off int) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(wasmJntBuf[off : off+4]))
}

func jntGetI32(off int) int32 {
	return int32(binary.LittleEndian.Uint32(wasmJntBuf[off : off+4]))
}

func jntGetU64(off int) uint64 {
	return binary.LittleEndian.Uint64(wasmJntBuf[off : off+8])
}

func jntWriteBaseDef(b JointDef) {
	jntPutU64(0, b.BodyA.packed())
	jntPutU64(8, b.BodyB.packed())
	jntPutF32(16, b.LocalFrameA.P.X)
	jntPutF32(20, b.LocalFrameA.P.Y)
	jntPutF32(24, b.LocalFrameA.P.Z)
	jntPutF32(28, b.LocalFrameA.Q.X)
	jntPutF32(32, b.LocalFrameA.Q.Y)
	jntPutF32(36, b.LocalFrameA.Q.Z)
	jntPutF32(40, b.LocalFrameA.Q.W)
	jntPutF32(44, b.LocalFrameB.P.X)
	jntPutF32(48, b.LocalFrameB.P.Y)
	jntPutF32(52, b.LocalFrameB.P.Z)
	jntPutF32(56, b.LocalFrameB.Q.X)
	jntPutF32(60, b.LocalFrameB.Q.Y)
	jntPutF32(64, b.LocalFrameB.Q.Z)
	jntPutF32(68, b.LocalFrameB.Q.W)
	jntPutF32(72, b.ForceThreshold)
	jntPutF32(76, b.TorqueThreshold)
	jntPutF32(80, b.ConstraintHertz)
	jntPutF32(84, b.ConstraintDampingRatio)
	jntPutF32(88, b.DrawScale)
	jntPutBoolI32(92, b.CollideConnected)
}

func jntInvokeCreate(e *wasmExports, j *wasmJointExports, packedWorld uint32, jt JointType, defSize int) (uint64, int32) {
	js.CopyBytesToJS(e.memView(j.jntPtr, defSize), wasmJntBuf[:defSize])
	st := int32(j.createJoint.Invoke(int(packedWorld), int(jt)).Int())
	if st != 0 {
		return 0, st
	}
	js.CopyBytesToGo(wasmJntBuf[256:264], e.memView(j.jntPtr+256, 8))
	return jntGetU64(256), 0
}

func backendCreateParallelJoint(packedWorld uint32, def ParallelJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.Hertz)
	jntPutF32(100, def.DampingRatio)
	jntPutF32(104, def.MaxTorque)
	jntPutF32(108, 0)
	return jntInvokeCreate(e, j, packedWorld, ParallelJoint, 112)
}

func backendCreateDistanceJoint(packedWorld uint32, def DistanceJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.Length)
	jntPutF32(100, def.LowerSpringForce)
	jntPutF32(104, def.UpperSpringForce)
	jntPutF32(108, def.Hertz)
	jntPutF32(112, def.DampingRatio)
	jntPutF32(116, def.MinLength)
	jntPutF32(120, def.MaxLength)
	jntPutF32(124, def.MaxMotorForce)
	jntPutF32(128, def.MotorSpeed)
	jntPutBoolI32(132, def.EnableSpring)
	jntPutBoolI32(136, def.EnableLimit)
	jntPutBoolI32(140, def.EnableMotor)
	return jntInvokeCreate(e, j, packedWorld, DistanceJoint, 144)
}

func backendCreateFilterJoint(packedWorld uint32, base JointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(base)
	return jntInvokeCreate(e, j, packedWorld, FilterJoint, 96)
}

func backendCreateMotorJoint(packedWorld uint32, def MotorJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.LinearVelocity.X)
	jntPutF32(100, def.LinearVelocity.Y)
	jntPutF32(104, def.LinearVelocity.Z)
	jntPutF32(108, def.MaxVelocityForce)
	jntPutF32(112, def.AngularVelocity.X)
	jntPutF32(116, def.AngularVelocity.Y)
	jntPutF32(120, def.AngularVelocity.Z)
	jntPutF32(124, def.MaxVelocityTorque)
	jntPutF32(128, def.LinearHertz)
	jntPutF32(132, def.LinearDampingRatio)
	jntPutF32(136, def.MaxSpringForce)
	jntPutF32(140, def.AngularHertz)
	jntPutF32(144, def.AngularDampingRatio)
	jntPutF32(148, def.MaxSpringTorque)
	return jntInvokeCreate(e, j, packedWorld, MotorJoint, 152)
}

func backendCreatePrismaticJoint(packedWorld uint32, def PrismaticJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.Hertz)
	jntPutF32(100, def.DampingRatio)
	jntPutF32(104, def.TargetTranslation)
	jntPutF32(108, def.LowerTranslation)
	jntPutF32(112, def.UpperTranslation)
	jntPutF32(116, def.MaxMotorForce)
	jntPutF32(120, def.MotorSpeed)
	jntPutBoolI32(124, def.EnableSpring)
	jntPutBoolI32(128, def.EnableLimit)
	jntPutBoolI32(132, def.EnableMotor)
	return jntInvokeCreate(e, j, packedWorld, PrismaticJoint, 136)
}

func backendCreateRevoluteJoint(packedWorld uint32, def RevoluteJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.TargetAngle)
	jntPutF32(100, def.Hertz)
	jntPutF32(104, def.DampingRatio)
	jntPutF32(108, def.LowerAngle)
	jntPutF32(112, def.UpperAngle)
	jntPutF32(116, def.MaxMotorTorque)
	jntPutF32(120, def.MotorSpeed)
	jntPutBoolI32(124, def.EnableSpring)
	jntPutBoolI32(128, def.EnableLimit)
	jntPutBoolI32(132, def.EnableMotor)
	jntPutF32(136, def.MaxSpringTorque)
	jntPutI32(140, 0)
	return jntInvokeCreate(e, j, packedWorld, RevoluteJoint, 144)
}

func backendCreateSphericalJoint(packedWorld uint32, def SphericalJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.Hertz)
	jntPutF32(100, def.DampingRatio)
	jntPutF32(104, def.TargetRotation.X)
	jntPutF32(108, def.TargetRotation.Y)
	jntPutF32(112, def.TargetRotation.Z)
	jntPutF32(116, def.TargetRotation.W)
	jntPutF32(120, def.ConeAngle)
	jntPutF32(124, def.LowerTwistAngle)
	jntPutF32(128, def.UpperTwistAngle)
	jntPutF32(132, def.MaxMotorTorque)
	jntPutF32(136, def.MotorVelocity.X)
	jntPutF32(140, def.MotorVelocity.Y)
	jntPutF32(144, def.MotorVelocity.Z)
	jntPutBoolI32(148, def.EnableSpring)
	jntPutBoolI32(152, def.EnableConeLimit)
	jntPutBoolI32(156, def.EnableTwistLimit)
	jntPutBoolI32(160, def.EnableMotor)
	jntPutI32(164, 0)
	return jntInvokeCreate(e, j, packedWorld, SphericalJoint, 168)
}

func backendCreateWeldJoint(packedWorld uint32, def WeldJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.LinearHertz)
	jntPutF32(100, def.AngularHertz)
	jntPutF32(104, def.LinearDampingRatio)
	jntPutF32(108, def.AngularDampingRatio)
	return jntInvokeCreate(e, j, packedWorld, WeldJoint, 112)
}

func backendCreateWheelJoint(packedWorld uint32, def WheelJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.SuspensionHertz)
	jntPutF32(100, def.SuspensionDampingRatio)
	jntPutF32(104, def.LowerSuspensionLimit)
	jntPutF32(108, def.UpperSuspensionLimit)
	jntPutF32(112, def.MaxSpinTorque)
	jntPutF32(116, def.SpinSpeed)
	jntPutF32(120, def.SteeringHertz)
	jntPutF32(124, def.SteeringDampingRatio)
	jntPutF32(128, def.TargetSteeringAngle)
	jntPutF32(132, def.MaxSteeringTorque)
	jntPutF32(136, def.LowerSteeringLimit)
	jntPutF32(140, def.UpperSteeringLimit)
	jntPutBoolI32(144, def.EnableSuspensionSpring)
	jntPutBoolI32(148, def.EnableSuspensionLimit)
	jntPutBoolI32(152, def.EnableSpinMotor)
	jntPutBoolI32(156, def.EnableSteering)
	jntPutBoolI32(160, def.EnableSteeringLimit)
	jntPutI32(164, 0)
	return jntInvokeCreate(e, j, packedWorld, WheelJoint, 168)
}

func backendCreateMotionLockJoint(packedWorld uint32, def MotionLockJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutBoolI32(96, def.LockLinearX)
	jntPutBoolI32(100, def.LockLinearY)
	jntPutBoolI32(104, def.LockLinearZ)
	jntPutBoolI32(108, def.LockAngularXY)
	return jntInvokeCreate(e, j, packedWorld, MotionLockJoint, 112)
}

func backendCreateMoverJoint(packedWorld uint32, def MoverJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.LinearVelocity.X)
	jntPutF32(100, def.LinearVelocity.Y)
	jntPutF32(104, def.LinearVelocity.Z)
	jntPutF32(108, def.MaxForce)
	return jntInvokeCreate(e, j, packedWorld, MoverJoint, 112)
}

func backendCreatePogoJoint(packedWorld uint32, def PogoJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.Normal.X)
	jntPutF32(100, def.Normal.Y)
	jntPutF32(104, def.Normal.Z)
	jntPutF32(108, def.Hertz)
	jntPutF32(112, def.DampingRatio)
	jntPutF32(116, def.RestLength)
	jntPutF32(120, def.MaxTensionForce)
	jntPutF32(124, def.MaxCompressionForce)
	jntPutF32(128, def.Impulse)
	jntPutF32(132, def.Velocity)
	return jntInvokeCreate(e, j, packedWorld, PogoJoint, 136)
}

func backendCreateTireJoint(packedWorld uint32, def TireJointDef) (uint64, int32) {
	e, j := b3wasmJnt()
	jntWriteBaseDef(def.Base)
	jntPutF32(96, def.Normal.X)
	jntPutF32(100, def.Normal.Y)
	jntPutF32(104, def.Normal.Z)
	jntPutF32(108, def.Radius)
	jntPutF32(112, def.HalfWidth)
	jntPutF32(116, def.MaxSuspensionLength)
	jntPutF32(120, def.RestLength)
	jntPutF32(124, def.SuspensionHertz)
	jntPutF32(128, def.SuspensionDampingRatio)
	jntPutF32(132, def.BumpDampingRatio)
	jntPutF32(136, def.MaxSuspensionForce)
	jntPutF32(140, def.BumpStopHertz)
	jntPutF32(144, def.BumpStopDampingRatio)
	jntPutF32(148, def.LateralFriction)
	jntPutF32(152, def.RollingFriction)
	jntPutF32(156, def.RollingResistance)
	jntPutF32(160, def.BrakeForce)
	jntPutF32(164, def.TireForceHeight)
	jntPutF32(168, def.SuspensionImpulse)
	jntPutF32(172, def.StopImpulse)
	jntPutF32(176, def.LateralImpulse)
	jntPutF32(180, def.RollingImpulse)
	return jntInvokeCreate(e, j, packedWorld, TireJoint, 184)
}

func backendJointTireSetContact(packedJoint uint64, localPointA, normal Vec3) int32 {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return int32(j.jointTireSetContact.Invoke(
		hi, lo,
		float64(localPointA.X), float64(localPointA.Y), float64(localPointA.Z),
		float64(normal.X), float64(normal.Y), float64(normal.Z),
	).Int())
}

func backendDestroyJoint(packedJoint uint64, wakeAttached bool) bool {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return j.destroyJoint.Invoke(hi, lo, boolInt(wakeAttached)).Int() != 0
}

func backendJointIsValid(packedJoint uint64) bool {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return j.jointIsValid.Invoke(hi, lo).Int() != 0
}

func backendJointGetType(packedJoint uint64) (int32, int32) {
	e, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	st := int32(j.jointGetType.Invoke(hi, lo).Int())
	if st != 0 {
		return 0, st
	}
	js.CopyBytesToGo(wasmJntBuf[:4], e.memView(j.jntPtr, 4))
	return jntGetI32(0), 0
}

func backendJointGetBody(packedJoint uint64, isB bool) (uint64, int32) {
	e, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	st := int32(j.jointGetBody.Invoke(hi, lo, boolInt(isB)).Int())
	if st != 0 {
		return 0, st
	}
	js.CopyBytesToGo(wasmJntBuf[:8], e.memView(j.jntPtr, 8))
	return jntGetU64(0), 0
}

func backendJointGetLocalFrame(packedJoint uint64, isB bool) (LocalTransform, int32) {
	e, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	st := int32(j.jointGetLocalFrame.Invoke(hi, lo, boolInt(isB)).Int())
	if st != 0 {
		return LocalTransform{}, st
	}
	js.CopyBytesToGo(wasmJntBuf[:28], e.memView(j.jntPtr, 28))
	return LocalTransform{
		P: Vec3{X: jntGetF32(0), Y: jntGetF32(4), Z: jntGetF32(8)},
		Q: Quat{X: jntGetF32(12), Y: jntGetF32(16), Z: jntGetF32(20), W: jntGetF32(24)},
	}, 0
}

func backendJointSetLocalFrame(packedJoint uint64, isB bool, xf LocalTransform) int32 {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return int32(j.jointSetLocalFrame.Invoke(
		hi, lo, boolInt(isB),
		float64(xf.P.X), float64(xf.P.Y), float64(xf.P.Z),
		float64(xf.Q.X), float64(xf.Q.Y), float64(xf.Q.Z), float64(xf.Q.W),
	).Int())
}

func backendJointWakeBodies(packedJoint uint64) int32 {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return int32(j.jointWakeBodies.Invoke(hi, lo).Int())
}

func backendJointGetBool(packedJoint uint64, expectedType, op int32) (bool, int32) {
	e, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	st := int32(j.jointGetBool.Invoke(hi, lo, int(expectedType), int(op)).Int())
	if st != 0 {
		return false, st
	}
	js.CopyBytesToGo(wasmJntBuf[:1], e.memView(j.jntPtr, 1))
	return wasmJntBuf[0] != 0, 0
}

func backendJointSetBool(packedJoint uint64, expectedType, op int32, val bool) int32 {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return int32(j.jointSetBool.Invoke(hi, lo, int(expectedType), int(op), boolInt(val)).Int())
}

func backendJointGetF32(packedJoint uint64, expectedType, op int32) (float32, int32) {
	e, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	st := int32(j.jointGetF32.Invoke(hi, lo, int(expectedType), int(op)).Int())
	if st != 0 {
		return 0, st
	}
	js.CopyBytesToGo(wasmJntBuf[:4], e.memView(j.jntPtr, 4))
	return jntGetF32(0), 0
}

func backendJointSetF32(packedJoint uint64, expectedType, op int32, val float32) int32 {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return int32(j.jointSetF32.Invoke(hi, lo, int(expectedType), int(op), float64(val)).Int())
}

func backendJointGetF32x2(packedJoint uint64, expectedType, op int32) (float32, float32, int32) {
	e, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	st := int32(j.jointGetF32x2.Invoke(hi, lo, int(expectedType), int(op)).Int())
	if st != 0 {
		return 0, 0, st
	}
	js.CopyBytesToGo(wasmJntBuf[:8], e.memView(j.jntPtr, 8))
	return jntGetF32(0), jntGetF32(4), 0
}

func backendJointSetF32x2(packedJoint uint64, expectedType, op int32, a, b float32) int32 {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return int32(j.jointSetF32x2.Invoke(hi, lo, int(expectedType), int(op), float64(a), float64(b)).Int())
}

func backendJointGetVec3(packedJoint uint64, expectedType, op int32) (Vec3, int32) {
	e, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	st := int32(j.jointGetVec3.Invoke(hi, lo, int(expectedType), int(op)).Int())
	if st != 0 {
		return Vec3{}, st
	}
	js.CopyBytesToGo(wasmJntBuf[:12], e.memView(j.jntPtr, 12))
	return Vec3{X: jntGetF32(0), Y: jntGetF32(4), Z: jntGetF32(8)}, 0
}

func backendJointSetVec3(packedJoint uint64, expectedType, op int32, v Vec3) int32 {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return int32(j.jointSetVec3.Invoke(hi, lo, int(expectedType), int(op), float64(v.X), float64(v.Y), float64(v.Z)).Int())
}

func backendJointGetQuat(packedJoint uint64, expectedType, op int32) (Quat, int32) {
	e, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	st := int32(j.jointGetQuat.Invoke(hi, lo, int(expectedType), int(op)).Int())
	if st != 0 {
		return Quat{}, st
	}
	js.CopyBytesToGo(wasmJntBuf[:16], e.memView(j.jntPtr, 16))
	return Quat{X: jntGetF32(0), Y: jntGetF32(4), Z: jntGetF32(8), W: jntGetF32(12)}, 0
}

func backendJointSetQuat(packedJoint uint64, expectedType, op int32, q Quat) int32 {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedJoint)
	return int32(j.jointSetQuat.Invoke(hi, lo, int(expectedType), int(op), float64(q.X), float64(q.Y), float64(q.Z), float64(q.W)).Int())
}

func backendWorldGetJointEventCount(packedWorld uint32) (int32, bool) {
	_, j := b3wasmJnt()
	n := int32(j.worldJointEventCnt.Invoke(int(packedWorld)).Int())
	if n < 0 {
		return 0, false
	}
	return n, true
}

func backendWorldReadJointEvents(packedWorld uint32, dst []uint64) int32 {
	if len(dst) == 0 {
		return 0
	}
	e, j := b3wasmJnt()
	byteLen := len(dst) * 8
	ptr := uint32(e.alloc.Invoke(byteLen).Int())
	if ptr == 0 {
		return -1
	}
	defer e.free.Invoke(int(ptr))
	got := int32(j.worldReadJointEvts.Invoke(int(packedWorld), int(ptr), len(dst)).Int())
	if got <= 0 {
		return got
	}
	raw := make([]byte, int(got)*8)
	js.CopyBytesToGo(raw, e.memView(ptr, len(raw)))
	for i := int32(0); i < got; i++ {
		dst[i] = binary.LittleEndian.Uint64(raw[i*8 : i*8+8])
	}
	return got
}

func backendBodyGetJointCount(packedBody uint64) (int32, bool) {
	_, j := b3wasmJnt()
	hi, lo := splitU64(packedBody)
	n := int32(j.bodyGetJointCnt.Invoke(hi, lo).Int())
	if n < 0 {
		return 0, false
	}
	return n, true
}

func backendBodyGetJoints(packedBody uint64, dst []uint64) int32 {
	if len(dst) == 0 {
		return 0
	}
	e, j := b3wasmJnt()
	byteLen := len(dst) * 8
	ptr := uint32(e.alloc.Invoke(byteLen).Int())
	if ptr == 0 {
		return -1
	}
	defer e.free.Invoke(int(ptr))
	hi, lo := splitU64(packedBody)
	got := int32(j.bodyGetJoints.Invoke(hi, lo, int(ptr), len(dst)).Int())
	if got <= 0 {
		return got
	}
	raw := make([]byte, int(got)*8)
	js.CopyBytesToGo(raw, e.memView(ptr, len(raw)))
	for i := int32(0); i < got; i++ {
		dst[i] = binary.LittleEndian.Uint64(raw[i*8 : i*8+8])
	}
	return got
}

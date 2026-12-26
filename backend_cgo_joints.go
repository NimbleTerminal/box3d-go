//go:build cgo && !js

package box3d

import "nimbleterminal.dev/box3d-go/internal/box3dc"

func toCJointBaseDef(b JointDef) box3dc.JointBaseDef {
	var cc int32
	if b.CollideConnected {
		cc = 1
	}
	return box3dc.JointBaseDef{
		PackedBodyA:            b.BodyA.packed(),
		PackedBodyB:            b.BodyB.packed(),
		FrameAPX:               b.LocalFrameA.P.X,
		FrameAPY:               b.LocalFrameA.P.Y,
		FrameAPZ:               b.LocalFrameA.P.Z,
		FrameAQX:               b.LocalFrameA.Q.X,
		FrameAQY:               b.LocalFrameA.Q.Y,
		FrameAQZ:               b.LocalFrameA.Q.Z,
		FrameAQW:               b.LocalFrameA.Q.W,
		FrameBPX:               b.LocalFrameB.P.X,
		FrameBPY:               b.LocalFrameB.P.Y,
		FrameBPZ:               b.LocalFrameB.P.Z,
		FrameBQX:               b.LocalFrameB.Q.X,
		FrameBQY:               b.LocalFrameB.Q.Y,
		FrameBQZ:               b.LocalFrameB.Q.Z,
		FrameBQW:               b.LocalFrameB.Q.W,
		ForceThreshold:         b.ForceThreshold,
		TorqueThreshold:        b.TorqueThreshold,
		ConstraintHertz:        b.ConstraintHertz,
		ConstraintDampingRatio: b.ConstraintDampingRatio,
		DrawScale:              b.DrawScale,
		CollideConnected:       cc,
	}
}

func boolI32(v bool) int32 {
	if v {
		return 1
	}
	return 0
}

func backendCreateParallelJoint(packedWorld uint32, def ParallelJointDef) (uint64, int32) {
	return box3dc.CreateParallelJoint(packedWorld, box3dc.ParallelJointDef{
		Base:         toCJointBaseDef(def.Base),
		Hertz:        def.Hertz,
		DampingRatio: def.DampingRatio,
		MaxTorque:    def.MaxTorque,
	})
}

func backendCreateDistanceJoint(packedWorld uint32, def DistanceJointDef) (uint64, int32) {
	return box3dc.CreateDistanceJoint(packedWorld, box3dc.DistanceJointDef{
		Base:             toCJointBaseDef(def.Base),
		Length:           def.Length,
		LowerSpringForce: def.LowerSpringForce,
		UpperSpringForce: def.UpperSpringForce,
		Hertz:            def.Hertz,
		DampingRatio:     def.DampingRatio,
		MinLength:        def.MinLength,
		MaxLength:        def.MaxLength,
		MaxMotorForce:    def.MaxMotorForce,
		MotorSpeed:       def.MotorSpeed,
		EnableSpring:     boolI32(def.EnableSpring),
		EnableLimit:      boolI32(def.EnableLimit),
		EnableMotor:      boolI32(def.EnableMotor),
	})
}

func backendCreateFilterJoint(packedWorld uint32, base JointDef) (uint64, int32) {
	return box3dc.CreateFilterJoint(packedWorld, toCJointBaseDef(base))
}

func backendCreateMotorJoint(packedWorld uint32, def MotorJointDef) (uint64, int32) {
	return box3dc.CreateMotorJoint(packedWorld, box3dc.MotorJointDef{
		Base:                toCJointBaseDef(def.Base),
		LinVelX:             def.LinearVelocity.X,
		LinVelY:             def.LinearVelocity.Y,
		LinVelZ:             def.LinearVelocity.Z,
		MaxVelocityForce:    def.MaxVelocityForce,
		AngVelX:             def.AngularVelocity.X,
		AngVelY:             def.AngularVelocity.Y,
		AngVelZ:             def.AngularVelocity.Z,
		MaxVelocityTorque:   def.MaxVelocityTorque,
		LinearHertz:         def.LinearHertz,
		LinearDampingRatio:  def.LinearDampingRatio,
		MaxSpringForce:      def.MaxSpringForce,
		AngularHertz:        def.AngularHertz,
		AngularDampingRatio: def.AngularDampingRatio,
		MaxSpringTorque:     def.MaxSpringTorque,
	})
}

func backendCreatePrismaticJoint(packedWorld uint32, def PrismaticJointDef) (uint64, int32) {
	return box3dc.CreatePrismaticJoint(packedWorld, box3dc.PrismaticJointDef{
		Base:              toCJointBaseDef(def.Base),
		Hertz:             def.Hertz,
		DampingRatio:      def.DampingRatio,
		TargetTranslation: def.TargetTranslation,
		LowerTranslation:  def.LowerTranslation,
		UpperTranslation:  def.UpperTranslation,
		MaxMotorForce:     def.MaxMotorForce,
		MotorSpeed:        def.MotorSpeed,
		EnableSpring:      boolI32(def.EnableSpring),
		EnableLimit:       boolI32(def.EnableLimit),
		EnableMotor:       boolI32(def.EnableMotor),
	})
}

func backendCreateRevoluteJoint(packedWorld uint32, def RevoluteJointDef) (uint64, int32) {
	return box3dc.CreateRevoluteJoint(packedWorld, box3dc.RevoluteJointDef{
		Base:            toCJointBaseDef(def.Base),
		TargetAngle:     def.TargetAngle,
		Hertz:           def.Hertz,
		DampingRatio:    def.DampingRatio,
		LowerAngle:      def.LowerAngle,
		UpperAngle:      def.UpperAngle,
		MaxMotorTorque:  def.MaxMotorTorque,
		MotorSpeed:      def.MotorSpeed,
		EnableSpring:    boolI32(def.EnableSpring),
		EnableLimit:     boolI32(def.EnableLimit),
		EnableMotor:     boolI32(def.EnableMotor),
		MaxSpringTorque: def.MaxSpringTorque,
	})
}

func backendCreateSphericalJoint(packedWorld uint32, def SphericalJointDef) (uint64, int32) {
	return box3dc.CreateSphericalJoint(packedWorld, box3dc.SphericalJointDef{
		Base:             toCJointBaseDef(def.Base),
		Hertz:            def.Hertz,
		DampingRatio:     def.DampingRatio,
		TargetRotX:       def.TargetRotation.X,
		TargetRotY:       def.TargetRotation.Y,
		TargetRotZ:       def.TargetRotation.Z,
		TargetRotW:       def.TargetRotation.W,
		ConeAngle:        def.ConeAngle,
		LowerTwistAngle:  def.LowerTwistAngle,
		UpperTwistAngle:  def.UpperTwistAngle,
		MaxMotorTorque:   def.MaxMotorTorque,
		MotorVelX:        def.MotorVelocity.X,
		MotorVelY:        def.MotorVelocity.Y,
		MotorVelZ:        def.MotorVelocity.Z,
		EnableSpring:     boolI32(def.EnableSpring),
		EnableConeLimit:  boolI32(def.EnableConeLimit),
		EnableTwistLimit: boolI32(def.EnableTwistLimit),
		EnableMotor:      boolI32(def.EnableMotor),
	})
}

func backendCreateWeldJoint(packedWorld uint32, def WeldJointDef) (uint64, int32) {
	return box3dc.CreateWeldJoint(packedWorld, box3dc.WeldJointDef{
		Base:                toCJointBaseDef(def.Base),
		LinearHertz:         def.LinearHertz,
		AngularHertz:        def.AngularHertz,
		LinearDampingRatio:  def.LinearDampingRatio,
		AngularDampingRatio: def.AngularDampingRatio,
	})
}

func backendCreateWheelJoint(packedWorld uint32, def WheelJointDef) (uint64, int32) {
	return box3dc.CreateWheelJoint(packedWorld, box3dc.WheelJointDef{
		Base:                   toCJointBaseDef(def.Base),
		SuspensionHertz:        def.SuspensionHertz,
		SuspensionDampingRatio: def.SuspensionDampingRatio,
		LowerSuspensionLimit:   def.LowerSuspensionLimit,
		UpperSuspensionLimit:   def.UpperSuspensionLimit,
		MaxSpinTorque:          def.MaxSpinTorque,
		SpinSpeed:              def.SpinSpeed,
		SteeringHertz:          def.SteeringHertz,
		SteeringDampingRatio:   def.SteeringDampingRatio,
		TargetSteeringAngle:    def.TargetSteeringAngle,
		MaxSteeringTorque:      def.MaxSteeringTorque,
		LowerSteeringLimit:     def.LowerSteeringLimit,
		UpperSteeringLimit:     def.UpperSteeringLimit,
		EnableSuspensionSpring: boolI32(def.EnableSuspensionSpring),
		EnableSuspensionLimit:  boolI32(def.EnableSuspensionLimit),
		EnableSpinMotor:        boolI32(def.EnableSpinMotor),
		EnableSteering:         boolI32(def.EnableSteering),
		EnableSteeringLimit:    boolI32(def.EnableSteeringLimit),
	})
}

func backendCreateMotionLockJoint(packedWorld uint32, def MotionLockJointDef) (uint64, int32) {
	return box3dc.CreateMotionLockJoint(packedWorld, box3dc.MotionLockJointDef{
		Base:          toCJointBaseDef(def.Base),
		LockLinearX:   boolI32(def.LockLinearX),
		LockLinearY:   boolI32(def.LockLinearY),
		LockLinearZ:   boolI32(def.LockLinearZ),
		LockAngularXY: boolI32(def.LockAngularXY),
	})
}

func backendCreateMoverJoint(packedWorld uint32, def MoverJointDef) (uint64, int32) {
	return box3dc.CreateMoverJoint(packedWorld, box3dc.MoverJointDef{
		Base:     toCJointBaseDef(def.Base),
		LinVelX:  def.LinearVelocity.X,
		LinVelY:  def.LinearVelocity.Y,
		LinVelZ:  def.LinearVelocity.Z,
		MaxForce: def.MaxForce,
	})
}

func backendCreatePogoJoint(packedWorld uint32, def PogoJointDef) (uint64, int32) {
	return box3dc.CreatePogoJoint(packedWorld, box3dc.PogoJointDef{
		Base:                toCJointBaseDef(def.Base),
		NormalX:             def.Normal.X,
		NormalY:             def.Normal.Y,
		NormalZ:             def.Normal.Z,
		Hertz:               def.Hertz,
		DampingRatio:        def.DampingRatio,
		RestLength:          def.RestLength,
		MaxTensionForce:     def.MaxTensionForce,
		MaxCompressionForce: def.MaxCompressionForce,
		Impulse:             def.Impulse,
		Velocity:            def.Velocity,
	})
}

func backendCreateTireJoint(packedWorld uint32, def TireJointDef) (uint64, int32) {
	return box3dc.CreateTireJoint(packedWorld, box3dc.TireJointDef{
		Base:                   toCJointBaseDef(def.Base),
		NormalX:                def.Normal.X,
		NormalY:                def.Normal.Y,
		NormalZ:                def.Normal.Z,
		Radius:                 def.Radius,
		HalfWidth:              def.HalfWidth,
		MaxSuspensionLength:    def.MaxSuspensionLength,
		RestLength:             def.RestLength,
		SuspensionHertz:        def.SuspensionHertz,
		SuspensionDampingRatio: def.SuspensionDampingRatio,
		BumpDampingRatio:       def.BumpDampingRatio,
		MaxSuspensionForce:     def.MaxSuspensionForce,
		BumpStopHertz:          def.BumpStopHertz,
		BumpStopDampingRatio:   def.BumpStopDampingRatio,
		LateralFriction:        def.LateralFriction,
		RollingFriction:        def.RollingFriction,
		RollingResistance:      def.RollingResistance,
		BrakeForce:             def.BrakeForce,
		TireForceHeight:        def.TireForceHeight,
		SuspensionImpulse:      def.SuspensionImpulse,
		StopImpulse:            def.StopImpulse,
		LateralImpulse:         def.LateralImpulse,
		RollingImpulse:         def.RollingImpulse,
	})
}

func backendJointTireSetContact(packedJoint uint64, localPointA, normal Vec3) int32 {
	return box3dc.JointTireSetContact(packedJoint, localPointA.X, localPointA.Y, localPointA.Z, normal.X, normal.Y, normal.Z)
}

func backendDestroyJoint(packedJoint uint64, wakeAttached bool) bool {
	return box3dc.DestroyJoint(packedJoint, wakeAttached)
}

func backendJointIsValid(packedJoint uint64) bool {
	return box3dc.JointIsValid(packedJoint)
}

func backendJointGetType(packedJoint uint64) (int32, int32) {
	return box3dc.JointGetType(packedJoint)
}

func backendJointGetBody(packedJoint uint64, isB bool) (uint64, int32) {
	if isB {
		return box3dc.JointGetBodyB(packedJoint)
	}
	return box3dc.JointGetBodyA(packedJoint)
}

func backendJointGetLocalFrame(packedJoint uint64, isB bool) (LocalTransform, int32) {
	px, py, pz, qx, qy, qz, qw, st := box3dc.JointGetLocalFrame(packedJoint, isB)
	return LocalTransform{
		P: Vec3{X: px, Y: py, Z: pz},
		Q: Quat{X: qx, Y: qy, Z: qz, W: qw},
	}, st
}

func backendJointSetLocalFrame(packedJoint uint64, isB bool, xf LocalTransform) int32 {
	return box3dc.JointSetLocalFrame(packedJoint, isB, xf.P.X, xf.P.Y, xf.P.Z, xf.Q.X, xf.Q.Y, xf.Q.Z, xf.Q.W)
}

func backendJointWakeBodies(packedJoint uint64) int32 {
	return box3dc.JointWakeBodies(packedJoint)
}

func backendJointGetBool(packedJoint uint64, expectedType, op int32) (bool, int32) {
	return box3dc.JointGetBool(packedJoint, expectedType, op)
}

func backendJointSetBool(packedJoint uint64, expectedType, op int32, val bool) int32 {
	return box3dc.JointSetBool(packedJoint, expectedType, op, val)
}

func backendJointGetF32(packedJoint uint64, expectedType, op int32) (float32, int32) {
	return box3dc.JointGetF32(packedJoint, expectedType, op)
}

func backendJointSetF32(packedJoint uint64, expectedType, op int32, val float32) int32 {
	return box3dc.JointSetF32(packedJoint, expectedType, op, val)
}

func backendJointGetF32x2(packedJoint uint64, expectedType, op int32) (float32, float32, int32) {
	return box3dc.JointGetF32x2(packedJoint, expectedType, op)
}

func backendJointSetF32x2(packedJoint uint64, expectedType, op int32, a, b float32) int32 {
	return box3dc.JointSetF32x2(packedJoint, expectedType, op, a, b)
}

func backendJointGetVec3(packedJoint uint64, expectedType, op int32) (Vec3, int32) {
	v, st := box3dc.JointGetVec3(packedJoint, expectedType, op)
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, st
}

func backendJointSetVec3(packedJoint uint64, expectedType, op int32, v Vec3) int32 {
	return box3dc.JointSetVec3(packedJoint, expectedType, op, v.X, v.Y, v.Z)
}

func backendJointGetQuat(packedJoint uint64, expectedType, op int32) (Quat, int32) {
	x, y, z, w, st := box3dc.JointGetQuat(packedJoint, expectedType, op)
	return Quat{X: x, Y: y, Z: z, W: w}, st
}

func backendJointSetQuat(packedJoint uint64, expectedType, op int32, q Quat) int32 {
	return box3dc.JointSetQuat(packedJoint, expectedType, op, q.X, q.Y, q.Z, q.W)
}

func backendWorldGetJointEventCount(packedWorld uint32) (int32, bool) {
	return box3dc.WorldGetJointEventCount(packedWorld)
}

func backendWorldReadJointEvents(packedWorld uint32, dst []uint64) int32 {
	return box3dc.WorldReadJointEvents(packedWorld, dst)
}

func backendBodyGetJointCount(packedBody uint64) (int32, bool) {
	return box3dc.BodyGetJointCount(packedBody)
}

func backendBodyGetJoints(packedBody uint64, dst []uint64) int32 {
	return box3dc.BodyGetJoints(packedBody, dst)
}

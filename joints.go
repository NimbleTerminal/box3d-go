package box3d

import "math"

// JointType identifies the constraint kind of a Joint (mirrors b3JointType).
type JointType int32

const (
	ParallelJoint   JointType = 0
	DistanceJoint   JointType = 1
	FilterJoint     JointType = 2
	MotorJoint      JointType = 3
	PrismaticJoint  JointType = 4
	RevoluteJoint   JointType = 5
	SphericalJoint  JointType = 6
	WeldJoint       JointType = 7
	WheelJoint      JointType = 8
	MoverJoint      JointType = 9
	PogoJoint       JointType = 10
	MotionLockJoint JointType = 11
	TireJoint       JointType = 12
)

// Property operation codes matching internal/box3dc/bridge_joints.h.
const (
	jopBoolCollideConnected     int32 = 1
	jopBoolIsAwake              int32 = 2
	jopBoolDistSpring           int32 = 10
	jopBoolDistLimit            int32 = 11
	jopBoolDistMotor            int32 = 12
	jopBoolPrisSpring           int32 = 20
	jopBoolPrisLimit            int32 = 21
	jopBoolPrisMotor            int32 = 22
	jopBoolRevSpring            int32 = 30
	jopBoolRevLimit             int32 = 31
	jopBoolRevMotor             int32 = 32
	jopBoolSphConeLimit         int32 = 40
	jopBoolSphTwistLimit        int32 = 41
	jopBoolSphSpring            int32 = 42
	jopBoolSphMotor             int32 = 43
	jopBoolWheelSuspension      int32 = 50
	jopBoolWheelSuspensionLimit int32 = 51
	jopBoolWheelSpinMotor       int32 = 52
	jopBoolWheelSteering        int32 = 53
	jopBoolWheelSteeringLimit   int32 = 54
	jopBoolMotionLockLinearX    int32 = 60
	jopBoolMotionLockLinearY    int32 = 61
	jopBoolMotionLockLinearZ    int32 = 62
	jopBoolMotionLockAngularXY  int32 = 63
	jopBoolTireSaturated        int32 = 70

	jopF32LinearSeparation     int32 = 1
	jopF32AngularSeparation    int32 = 2
	jopF32ForceThreshold       int32 = 3
	jopF32TorqueThreshold      int32 = 4
	jopF32ParallelHertz        int32 = 10
	jopF32ParallelDamping      int32 = 11
	jopF32ParallelMaxTorque    int32 = 12
	jopF32DistLength           int32 = 20
	jopF32DistHertz            int32 = 21
	jopF32DistDamping          int32 = 22
	jopF32DistMinLength        int32 = 23
	jopF32DistMaxLength        int32 = 24
	jopF32DistCurrentLength    int32 = 25
	jopF32DistMotorSpeed       int32 = 26
	jopF32DistMaxMotorForce    int32 = 27
	jopF32DistMotorForce       int32 = 28
	jopF32MotorMaxVelForce     int32 = 30
	jopF32MotorMaxVelTorque    int32 = 31
	jopF32MotorLinHertz        int32 = 32
	jopF32MotorLinDamping      int32 = 33
	jopF32MotorAngHertz        int32 = 34
	jopF32MotorAngDamping      int32 = 35
	jopF32MotorMaxSpringForce  int32 = 36
	jopF32MotorMaxSpringTorque int32 = 37
	jopF32PrisHertz            int32 = 40
	jopF32PrisDamping          int32 = 41
	jopF32PrisTargetTrans      int32 = 42
	jopF32PrisLowerLimit       int32 = 43
	jopF32PrisUpperLimit       int32 = 44
	jopF32PrisMotorSpeed       int32 = 45
	jopF32PrisMaxMotorForce    int32 = 46
	jopF32PrisMotorForce       int32 = 47
	jopF32PrisTranslation      int32 = 48
	jopF32PrisSpeed            int32 = 49
	jopF32RevHertz             int32 = 50
	jopF32RevDamping           int32 = 51
	jopF32RevTargetAngle       int32 = 52
	jopF32RevAngle             int32 = 53
	jopF32RevLowerLimit        int32 = 54
	jopF32RevUpperLimit        int32 = 55
	jopF32RevMotorSpeed        int32 = 56
	jopF32RevMotorTorque       int32 = 57
	jopF32RevMaxMotorTorque    int32 = 58
	jopF32RevMaxSpringTorque   int32 = 59
	jopF32SphConeLimit         int32 = 60
	jopF32SphConeAngle         int32 = 61
	jopF32SphLowerTwist        int32 = 62
	jopF32SphUpperTwist        int32 = 63
	jopF32SphTwistAngle        int32 = 64
	jopF32SphHertz             int32 = 65
	jopF32SphDamping           int32 = 66
	jopF32SphMaxMotorTorque    int32 = 67
	jopF32WeldLinHertz         int32 = 70
	jopF32WeldLinDamping       int32 = 71
	jopF32WeldAngHertz         int32 = 72
	jopF32WeldAngDamping       int32 = 73
	jopF32WheelSuspHertz       int32 = 80
	jopF32WheelSuspDamping     int32 = 81
	jopF32WheelLowerSusp       int32 = 82
	jopF32WheelUpperSusp       int32 = 83
	jopF32WheelSpinMotorSpeed  int32 = 84
	jopF32WheelMaxSpinTorque   int32 = 85
	jopF32WheelSpinSpeed       int32 = 86
	jopF32WheelSpinTorque      int32 = 87
	jopF32WheelSteerHertz      int32 = 88
	jopF32WheelSteerDamping    int32 = 89
	jopF32WheelMaxSteerTorque  int32 = 90
	jopF32WheelLowerSteer      int32 = 91
	jopF32WheelUpperSteer      int32 = 92
	jopF32WheelTargetSteer     int32 = 93
	jopF32WheelSteerAngle      int32 = 94
	jopF32WheelSteerTorque     int32 = 95
	jopF32MoverMaxVelForce     int32 = 100
	jopF32PogoRestLength       int32 = 110
	jopF32PogoHertz            int32 = 111
	jopF32PogoDamping          int32 = 112
	jopF32PogoMaxTension       int32 = 113
	jopF32PogoMaxCompression   int32 = 114
	jopF32PogoCurrentLength    int32 = 115
	jopF32PogoCurrentSpeed     int32 = 116
	jopF32PogoImpulse          int32 = 117
	jopF32TireBrakeForce       int32 = 120
	jopF32TireSuspLength       int32 = 121
	jopF32TireNormalForce      int32 = 122
	jopF32TireLateralForce     int32 = 123
	jopF32TireRollingForce     int32 = 124
	jopF32TireSuspImpulse      int32 = 125
	jopF32TireStopImpulse      int32 = 126
	jopF32TireLateralImpulse   int32 = 127
	jopF32TireRollingImpulse   int32 = 128

	jopF32x2ConstraintTuning     int32 = 1
	jopF32x2DistSpringForceRange int32 = 10
	jopF32x2DistLengthRange      int32 = 11
	jopF32x2PrisLimits           int32 = 20
	jopF32x2RevLimits            int32 = 30
	jopF32x2SphTwistLimits       int32 = 40
	jopF32x2WheelSuspLimits      int32 = 50
	jopF32x2WheelSteerLimits     int32 = 51

	jopVec3ConstraintForce  int32 = 1
	jopVec3ConstraintTorque int32 = 2
	jopVec3MotorLinVel      int32 = 10
	jopVec3MotorAngVel      int32 = 11
	jopVec3SphMotorVel      int32 = 20
	jopVec3SphMotorTorque   int32 = 21
	jopVec3MoverLinVel      int32 = 30
	jopVec3PogoNormal       int32 = 40
	jopVec3TireNormal       int32 = 50

	jopQuatSphTargetRot int32 = 1
)

func mapJointStatus(st int32) error {
	switch st {
	case 0:
		return nil
	case 1:
		return ErrInvalidJoint
	case 4:
		return ErrInvalidConfig
	case 5:
		return ErrWorldLocked
	case 6:
		return ErrJointTypeMismatch
	default:
		return ErrInvalidJoint
	}
}

func mapJointCreateStatus(st int32) error {
	switch st {
	case 0:
		return nil
	case 1:
		return ErrInvalidBody
	case 4:
		return ErrInvalidConfig
	case 5:
		return ErrWorldLocked
	default:
		return ErrInvalidConfig
	}
}

// JointEvent reports a joint whose constraint force or torque exceeded its ForceThreshold or TorqueThreshold
// during the most recent World.Step (mirrors b3JointEvent).
type JointEvent struct {
	Joint    Joint
	UserData any
}

// JointEvents holds the joint threshold-exceedance events buffered during the most recent World.Step
// (mirrors b3JointEvents).
type JointEvents struct {
	Events []JointEvent
}

// JointEvents returns a copy of the joint threshold events from the most recent World.Step (b3World_GetJointEvents).
// To reuse slice capacity across frames with zero allocations, use World.JointEventsInto.
func (w World) JointEvents() (JointEvents, error) {
	var out JointEvents
	err := w.JointEventsInto(&out)
	return out, err
}

// JointEventsInto populates dst.Events with the joint threshold events from the most recent World.Step,
// reusing slice capacity when sufficient.
func (w World) JointEventsInto(dst *JointEvents) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	w0 := w.index1 - 1
	if isWorldStepLocked(w0) {
		return ErrWorldLocked
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	packedWorld := w.Store()
	cnt, ok := backendWorldGetJointEventCount(packedWorld)
	if !ok {
		return ErrInvalidWorld
	}
	dst.Events = resizeSlice(dst.Events, int(cnt))
	if cnt <= 0 {
		return nil
	}
	var stackIds [32]uint64
	ids := stackIds[:min(int(cnt), len(stackIds))]
	if int(cnt) > len(stackIds) {
		ids = make([]uint64, cnt)
	}
	got := backendWorldReadJointEvents(packedWorld, ids)
	if got < 0 {
		return ErrInvalidWorld
	}
	dst.Events = dst.Events[:got]
	for i := int32(0); i < got; i++ {
		pid := ids[i]
		dst.Events[i] = JointEvent{
			Joint:    makeJoint(pid, w.generation),
			UserData: getJointUserData(w0, pid),
		}
	}
	return nil
}

// JointCount returns the number of joints currently attached to b (b3Body_GetJointCount).
func (b Body) JointCount() (int, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	n, ok := backendBodyGetJointCount(b.packed())
	if !ok {
		return 0, ErrInvalidBody
	}
	return int(n), nil
}

// Joints returns all Joint handles currently attached to b (b3Body_GetJoints).
// To reuse slice capacity with zero allocations, use Body.AppendJoints.
func (b Body) Joints() ([]Joint, error) {
	return b.AppendJoints(nil)
}

// AppendJoints appends all Joint handles currently attached to b onto dst (b3Body_GetJoints).
func (b Body) AppendJoints(dst []Joint) ([]Joint, error) {
	if !b.checkWorldLive() {
		return nil, ErrInvalidBody
	}
	packedBody := b.packed()
	total, ok := backendBodyGetJointCount(packedBody)
	if !ok {
		return nil, ErrInvalidBody
	}
	if total <= 0 {
		return dst, nil
	}
	var stackIds [32]uint64
	ids := stackIds[:min(int(total), len(stackIds))]
	if int(total) > len(stackIds) {
		ids = make([]uint64, total)
	}
	got := backendBodyGetJoints(packedBody, ids)
	if got < 0 {
		return nil, ErrInvalidBody
	}
	for i := int32(0); i < got; i++ {
		dst = append(dst, makeJoint(ids[i], b.worldGen))
	}
	return dst, nil
}

// ---------------------------------------------------------------------------
// Joint Definitions & Defaults (box3d/types.h)
// ---------------------------------------------------------------------------

// JointDef holds common configuration shared by every joint definition (mirrors b3JointDef).
// Always initialize via DefaultJointDef() or Default*JointDef().
type JointDef struct {
	UserData               any
	BodyA                  Body
	BodyB                  Body
	LocalFrameA            LocalTransform
	LocalFrameB            LocalTransform
	ForceThreshold         float32
	TorqueThreshold        float32
	ConstraintHertz        float32
	ConstraintDampingRatio float32
	DrawScale              float32
	CollideConnected       bool
	initialized            bool
}

// DefaultJointDef returns a JointDef populated with Box3D's default base joint parameters.
func DefaultJointDef() JointDef {
	return JointDef{
		LocalFrameA:            IdentityLocalTransform(),
		LocalFrameB:            IdentityLocalTransform(),
		ForceThreshold:         math.MaxFloat32,
		TorqueThreshold:        math.MaxFloat32,
		ConstraintHertz:        60.0,
		ConstraintDampingRatio: 2.0,
		DrawScale:              float32(currentLengthUnits()),
		CollideConnected:       false,
		initialized:            true,
	}
}

// ParallelJointDef configures a soft or hard angular-alignment joint constraining two bodies'
// orientations without restricting translation (mirrors b3ParallelJointDef).
type ParallelJointDef struct {
	Base         JointDef
	Hertz        float32
	DampingRatio float32
	MaxTorque    float32
	initialized  bool
}

// DefaultParallelJointDef returns Box3D's default ParallelJointDef (b3DefaultParallelJointDef).
func DefaultParallelJointDef() ParallelJointDef {
	return ParallelJointDef{
		Base:         DefaultJointDef(),
		Hertz:        1.0,
		DampingRatio: 1.0,
		MaxTorque:    math.MaxFloat32,
		initialized:  true,
	}
}

// DistanceJointDef configures a point-to-point distance constraint with optional spring, length limits,
// and linear motor (mirrors b3DistanceJointDef).
type DistanceJointDef struct {
	Base             JointDef
	Length           float32
	EnableSpring     bool
	LowerSpringForce float32
	UpperSpringForce float32
	Hertz            float32
	DampingRatio     float32
	EnableLimit      bool
	MinLength        float32
	MaxLength        float32
	EnableMotor      bool
	MaxMotorForce    float32
	MotorSpeed       float32
	initialized      bool
}

// DefaultDistanceJointDef returns Box3D's default DistanceJointDef (b3DefaultDistanceJointDef).
func DefaultDistanceJointDef() DistanceJointDef {
	return DistanceJointDef{
		Base:             DefaultJointDef(),
		Length:           1.0,
		LowerSpringForce: -math.MaxFloat32,
		UpperSpringForce: math.MaxFloat32,
		MaxLength:        float32(effectiveHugeCoord()),
		initialized:      true,
	}
}

// FilterJointDef configures a non-physical joint used solely to disable collision between two bodies
// (mirrors b3FilterJointDef).
type FilterJointDef struct {
	Base        JointDef
	initialized bool
}

// DefaultFilterJointDef returns Box3D's default FilterJointDef (b3DefaultFilterJointDef).
func DefaultFilterJointDef() FilterJointDef {
	return FilterJointDef{
		Base:        DefaultJointDef(),
		initialized: true,
	}
}

// MotorJointDef configures a 6-DOF relative velocity and spring-pose drive between two bodies
// (mirrors b3MotorJointDef).
type MotorJointDef struct {
	Base                JointDef
	LinearVelocity      Vec3
	MaxVelocityForce    float32
	AngularVelocity     Vec3
	MaxVelocityTorque   float32
	LinearHertz         float32
	LinearDampingRatio  float32
	MaxSpringForce      float32
	AngularHertz        float32
	AngularDampingRatio float32
	MaxSpringTorque     float32
	initialized         bool
}

// DefaultMotorJointDef returns Box3D's default MotorJointDef (b3DefaultMotorJointDef).
func DefaultMotorJointDef() MotorJointDef {
	return MotorJointDef{
		Base:        DefaultJointDef(),
		initialized: true,
	}
}

// PrismaticJointDef configures a 1-DOF linear slider joint along the local X-axis with optional spring,
// translation limits, and motor (mirrors b3PrismaticJointDef).
type PrismaticJointDef struct {
	Base              JointDef
	EnableSpring      bool
	Hertz             float32
	DampingRatio      float32
	TargetTranslation float32
	EnableLimit       bool
	LowerTranslation  float32
	UpperTranslation  float32
	EnableMotor       bool
	MaxMotorForce     float32
	MotorSpeed        float32
	initialized       bool
}

// DefaultPrismaticJointDef returns Box3D's default PrismaticJointDef (b3DefaultPrismaticJointDef).
func DefaultPrismaticJointDef() PrismaticJointDef {
	return PrismaticJointDef{
		Base:        DefaultJointDef(),
		initialized: true,
	}
}

// RevoluteJointDef configures a 1-DOF hinge joint rotating around the local Z-axis with optional spring,
// angle limits, and angular motor (mirrors b3RevoluteJointDef).
type RevoluteJointDef struct {
	Base         JointDef
	TargetAngle  float32
	EnableSpring bool
	Hertz        float32
	DampingRatio float32
	// MaxSpringTorque caps the spring torque, usually in newton-meters. The default is unlimited.
	MaxSpringTorque float32
	EnableLimit     bool
	LowerAngle      float32
	UpperAngle      float32
	EnableMotor     bool
	MaxMotorTorque  float32
	MotorSpeed      float32
	initialized     bool
}

// DefaultRevoluteJointDef returns Box3D's default RevoluteJointDef (b3DefaultRevoluteJointDef).
func DefaultRevoluteJointDef() RevoluteJointDef {
	return RevoluteJointDef{
		Base:            DefaultJointDef(),
		MaxSpringTorque: math.MaxFloat32,
		initialized:     true,
	}
}

// SphericalJointDef configures a 3-DOF ball-and-socket joint with optional swing-cone limit, X-axis twist
// limits, 3D rotational spring, and 3D angular motor (mirrors b3SphericalJointDef).
type SphericalJointDef struct {
	Base             JointDef
	EnableSpring     bool
	Hertz            float32
	DampingRatio     float32
	TargetRotation   Quat
	EnableConeLimit  bool
	ConeAngle        float32
	EnableTwistLimit bool
	LowerTwistAngle  float32
	UpperTwistAngle  float32
	EnableMotor      bool
	MaxMotorTorque   float32
	MotorVelocity    Vec3
	initialized      bool
}

// DefaultSphericalJointDef returns Box3D's default SphericalJointDef (b3DefaultSphericalJointDef).
func DefaultSphericalJointDef() SphericalJointDef {
	return SphericalJointDef{
		Base:           DefaultJointDef(),
		TargetRotation: IdentityQuat(),
		initialized:    true,
	}
}

// WeldJointDef configures a rigid or soft 6-DOF weld joint locking two bodies together (mirrors b3WeldJointDef).
type WeldJointDef struct {
	Base                JointDef
	LinearHertz         float32
	AngularHertz        float32
	LinearDampingRatio  float32
	AngularDampingRatio float32
	initialized         bool
}

// DefaultWeldJointDef returns Box3D's default WeldJointDef (b3DefaultWeldJointDef).
func DefaultWeldJointDef() WeldJointDef {
	return WeldJointDef{
		Base:        DefaultJointDef(),
		initialized: true,
	}
}

// WheelJointDef configures a vehicle suspension/steering/spin wheel joint between chassis BodyA and wheel BodyB
// (mirrors b3WheelJointDef).
type WheelJointDef struct {
	Base                   JointDef
	EnableSuspensionSpring bool
	SuspensionHertz        float32
	SuspensionDampingRatio float32
	EnableSuspensionLimit  bool
	LowerSuspensionLimit   float32
	UpperSuspensionLimit   float32
	EnableSpinMotor        bool
	MaxSpinTorque          float32
	SpinSpeed              float32
	EnableSteering         bool
	SteeringHertz          float32
	SteeringDampingRatio   float32
	TargetSteeringAngle    float32
	MaxSteeringTorque      float32
	EnableSteeringLimit    bool
	LowerSteeringLimit     float32
	UpperSteeringLimit     float32
	initialized            bool
}

// DefaultWheelJointDef returns Box3D's default WheelJointDef (b3DefaultWheelJointDef).
func DefaultWheelJointDef() WheelJointDef {
	return WheelJointDef{
		Base:                   DefaultJointDef(),
		EnableSuspensionSpring: true,
		SuspensionHertz:        1.0,
		SuspensionDampingRatio: 0.7,
		SteeringHertz:          1.0,
		SteeringDampingRatio:   0.7,
		initialized:            true,
	}
}

// MotionLockJointDef configures a joint that restricts BodyB's motion relative to BodyA to a point,
// line, or plane, and can also be used to simulate 2D planar motion (mirrors b3MotionLockJointDef).
// Every lock is expressed in the joint frame on BodyA (Base.LocalFrameA): the linear locks stop
// relative translation along that frame's X, Y, and Z axes, and LockAngularXY leaves rotation about
// that frame's Z axis as the only relative rotation. It replaces the per-body MotionLocks of Box3D
// v0.1.0; to stop a body from rotating at all, use BodyDef.FixedRotation instead.
type MotionLockJointDef struct {
	Base          JointDef
	LockLinearX   bool
	LockLinearY   bool
	LockLinearZ   bool
	LockAngularXY bool
	initialized   bool
}

// DefaultMotionLockJointDef returns Box3D's default MotionLockJointDef, with every lock disabled
// (b3DefaultMotionLockJointDef).
func DefaultMotionLockJointDef() MotionLockJointDef {
	return MotionLockJointDef{
		Base:        DefaultJointDef(),
		initialized: true,
	}
}

// MoverJointDef configures a joint that drives BodyB's linear velocity relative to BodyA toward a
// commanded velocity in a plane, using at most MaxForce (mirrors b3MoverJointDef). It is the ground
// drive of a dynamic character: BodyA is the surface the character stands on and BodyB is the
// character. Only the velocity components along the X and Z axes of the joint frame on BodyB
// (Base.LocalFrameB) are driven, so that frame's Y axis is the free "up" direction; in a Z-up world
// rotate LocalFrameB so its Y axis points along world Z. The joint applies no torque and does not
// constrain position, so pair it with a PogoJoint or contacts to hold the character up.
type MoverJointDef struct {
	Base JointDef
	// LinearVelocity is the desired velocity of BodyB relative to BodyA, in world space.
	LinearVelocity Vec3
	// MaxForce is the largest force, in newtons, the joint may use to reach LinearVelocity.
	MaxForce    float32
	initialized bool
}

// DefaultMoverJointDef returns Box3D's default MoverJointDef, with zero velocity and zero force
// (b3DefaultMoverJointDef).
func DefaultMoverJointDef() MoverJointDef {
	return MoverJointDef{
		Base:        DefaultJointDef(),
		initialized: true,
	}
}

// PogoJointDef configures a soft, one-sided-clamped spring that holds BodyB a rest length above a
// ground contact on BodyA (mirrors b3PogoJointDef). It is the "pogo stick" of a dynamic character:
// BodyA is the surface under the character and BodyB is the character. The joint does no collision
// itself. The caller casts a ray or shape down from the character each step and gives the joint the
// hit: Base.LocalFrameA.P is the hit point in BodyA's local space and Normal is the hit normal in
// world space. Base.LocalFrameB.P is the point on the character the spring attaches to, and the Y
// axis of Base.LocalFrameB is the pogo axis along which length is measured; in a Z-up world rotate
// LocalFrameB so its Y axis points along world Z. Upstream recreates the joint whenever the ground
// body changes, carrying Joint.PogoImpulse and Joint.PogoCurrentSpeed into Impulse and Velocity so
// the spring does not restart from rest.
type PogoJointDef struct {
	Base JointDef
	// Normal is the unit contact normal in world space; the spring force acts along it.
	Normal Vec3
	// Hertz is the spring stiffness in cycles per second. Zero disables the spring.
	Hertz float32
	// DampingRatio is the non-dimensional spring damping ratio.
	DampingRatio float32
	// RestLength is the spring length, measured along the pogo axis, that the joint settles at.
	RestLength float32
	// MaxTensionForce caps how hard the pogo may pull BodyB toward the ground, in newtons.
	MaxTensionForce float32
	// MaxCompressionForce caps how hard the pogo may push BodyB away from the ground, in newtons.
	MaxCompressionForce float32
	// Impulse seeds the joint's accumulated impulse, usually from the joint it replaces.
	Impulse float32
	// Velocity seeds the spring's internal velocity, usually from the joint it replaces.
	Velocity    float32
	initialized bool
}

// DefaultPogoJointDef returns Box3D's default PogoJointDef: a +Y normal and everything else zero,
// so the spring is disabled until Hertz and the force limits are set (b3DefaultPogoJointDef).
func DefaultPogoJointDef() PogoJointDef {
	return PogoJointDef{
		Base:        DefaultJointDef(),
		Normal:      Vec3{Y: 1},
		initialized: true,
	}
}

// TireJointDef configures a joint that holds a vehicle chassis on the ground under one wheel without
// a wheel body (mirrors b3TireJointDef). BodyA is the ground under the wheel (static, kinematic, or
// dynamic) and BodyB is the chassis. The joint does no collision itself. The caller casts the wheel
// against the world each step and gives the joint the hit: Base.LocalFrameA.P is the contact point
// in BodyA's local space and Normal is the contact normal in world space. Base.LocalFrameB is the
// wheel mount on the chassis: its origin is where the hub sits at full compression, its X axis is the
// suspension axis pointing up into the chassis, and its Z axis is the axle. Steer by rotating
// LocalFrameB about its X axis with Joint.SetLocalFrameB.
//
// Keep Base.CollideConnected true so the chassis still collides with the ground under it. While the
// wheel stays on the same ground body, update the joint in place with Joint.TireSetContact and
// Joint.TireSetBrakeForce. When the ground body changes, destroy the joint and create a new one,
// carrying Joint.TireSuspensionImpulse, TireStopImpulse, TireLateralImpulse, and TireRollingImpulse
// into the matching def fields so the wheel does not drop. When the cast finds nothing, destroy the
// joint.
type TireJointDef struct {
	Base JointDef
	// Normal is the unit contact normal in world space.
	Normal Vec3
	// Radius is the wheel radius.
	Radius float32
	// HalfWidth is the wheel half width, in [0, Radius]. Zero is a thin disc.
	HalfWidth float32
	// MaxSuspensionLength is the suspension travel below the mount; the spring lets go past it.
	MaxSuspensionLength float32
	// RestLength is the spring rest length. It may exceed MaxSuspensionLength to preload the spring.
	RestLength float32
	// SuspensionHertz is the suspension stiffness in cycles per second. Zero disables the spring.
	SuspensionHertz float32
	// SuspensionDampingRatio is the damping ratio while the suspension extends (1 is critical).
	SuspensionDampingRatio float32
	// BumpDampingRatio is the damping ratio while the suspension compresses.
	BumpDampingRatio float32
	// MaxSuspensionForce caps the suspension spring force, in newtons.
	MaxSuspensionForce float32
	// BumpStopHertz is the bottom-out stiffness. Zero makes the bump stop a rigid contact.
	BumpStopHertz float32
	// BumpStopDampingRatio is the bottom-out damping ratio.
	BumpStopDampingRatio float32
	// LateralFriction is the friction coefficient along the axle.
	LateralFriction float32
	// RollingFriction is the friction coefficient along the rolling direction (the tire grip).
	RollingFriction float32
	// RollingResistance scales the normal force into a force that resists rolling.
	RollingResistance float32
	// BrakeForce is the current brake force, in newtons.
	BrakeForce float32
	// TireForceHeight lifts the point where friction acts on the chassis from the contact toward the
	// hub. Zero is physical; raising it reduces the roll moment of the tire forces.
	TireForceHeight float32
	// SuspensionImpulse, StopImpulse, LateralImpulse, and RollingImpulse seed the joint's accumulated
	// impulses, usually from the tire joint it replaces.
	SuspensionImpulse float32
	StopImpulse       float32
	LateralImpulse    float32
	RollingImpulse    float32
	initialized       bool
}

// DefaultTireJointDef returns Box3D's default TireJointDef (b3DefaultTireJointDef).
func DefaultTireJointDef() TireJointDef {
	lu := float32(currentLengthUnits())
	return TireJointDef{
		Base:                   DefaultJointDef(),
		Normal:                 Vec3{Y: 1},
		Radius:                 0.5 * lu,
		MaxSuspensionLength:    0.1 * lu,
		RestLength:             0.1 * lu,
		SuspensionHertz:        2.0,
		SuspensionDampingRatio: 0.5,
		BumpDampingRatio:       0.5,
		MaxSuspensionForce:     math.MaxFloat32,
		BumpStopDampingRatio:   1.0,
		LateralFriction:        0.8,
		RollingFriction:        0.8,
		RollingResistance:      0.02,
		initialized:            true,
	}
}

// ---------------------------------------------------------------------------
// Joint Validation Helpers
// ---------------------------------------------------------------------------

func validateJointLocalFrame(xf LocalTransform) (LocalTransform, error) {
	out, err := validateLocalTransform(xf)
	if err == ErrInvalidGeometry {
		return LocalTransform{}, ErrInvalidConfig
	}
	return out, err
}

func validateNonNegThreshold(v float32) error {
	if !isFinite32(v) {
		return ErrNonFinite
	}
	if v < 0 {
		return ErrInvalidConfig
	}
	return nil
}

func validateJointHertz(h float32) error {
	if !isFinite32(h) {
		return ErrNonFinite
	}
	if h < 0 || float64(h) > maxSafeHertz {
		return ErrInvalidConfig
	}
	return nil
}

func validateJointDamping(d float32) error {
	if !isFinite32(d) {
		return ErrNonFinite
	}
	if d < 0 || float64(d) > maxSafeDamping {
		return ErrInvalidConfig
	}
	return nil
}

// validateJointUnitVector accepts only finite unit vectors (Box3D's b3IsNormalized tolerance).
func validateJointUnitVector(v Vec3) error {
	if !isFiniteVec3(v) {
		return ErrNonFinite
	}
	if !v.IsNormalized() {
		return ErrInvalidConfig
	}
	return nil
}

// validateJointLength accepts a finite, non-negative length no larger than Box3D's local coordinate limit.
func validateJointLength(v float32) error {
	if !isFinite32(v) {
		return ErrNonFinite
	}
	if v < 0 || float64(v) > effectiveLocalHugeCoord() {
		return ErrInvalidConfig
	}
	return nil
}

// validateJointCoefficient accepts a finite, non-negative friction-like coefficient.
func validateJointCoefficient(v float32) error {
	if !isFinite32(v) {
		return ErrNonFinite
	}
	if v < 0 || float64(v) > maxSafeMaterialCoeff {
		return ErrInvalidConfig
	}
	return nil
}

// validateJointSeedImpulse accepts a finite warm-start impulse within the safe force/impulse range.
// The bridge additionally checks it against the connected bodies' mass and inertia.
func validateJointSeedImpulse(v float32) error {
	if !isFinite32(v) {
		return ErrNonFinite
	}
	if math.Abs(float64(v)) > maxSafeForceImpulse {
		return ErrInvalidConfig
	}
	return nil
}

func firstJointError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func validateBaseJointDef(w World, base *JointDef, outerInit bool) error {
	if !outerInit || !base.initialized {
		return ErrUninitializedDef
	}
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if base.BodyA.IsZero() || base.BodyB.IsZero() || base.BodyA.World() != w || base.BodyB.World() != w {
		return ErrInvalidBody
	}
	if !base.BodyA.IsValid() || !base.BodyB.IsValid() {
		return ErrInvalidBody
	}
	if base.BodyA.index1 == base.BodyB.index1 {
		return ErrInvalidConfig
	}
	xfA, err := validateJointLocalFrame(base.LocalFrameA)
	if err != nil {
		return err
	}
	xfB, err := validateJointLocalFrame(base.LocalFrameB)
	if err != nil {
		return err
	}
	if err := validateNonNegThreshold(base.ForceThreshold); err != nil {
		return err
	}
	if err := validateNonNegThreshold(base.TorqueThreshold); err != nil {
		return err
	}
	if err := validateJointHertz(base.ConstraintHertz); err != nil {
		return err
	}
	if err := validateJointDamping(base.ConstraintDampingRatio); err != nil {
		return err
	}
	if !isFinite32(base.DrawScale) {
		return ErrNonFinite
	}
	if base.DrawScale < 0 || float64(base.DrawScale) > effectiveLocalHugeCoord() {
		return ErrInvalidConfig
	}
	base.LocalFrameA = xfA
	base.LocalFrameB = xfB
	return nil
}

// ---------------------------------------------------------------------------
// World Joint Creation (box3d/box3d.h)
// ---------------------------------------------------------------------------

func finishJointCreate(w World, packed uint64, st int32, userData any) (Joint, error) {
	if err := mapJointCreateStatus(st); err != nil {
		return Joint{}, err
	}
	j := makeJoint(packed, w.generation)
	if userData != nil {
		setJointUserData(j.world0, packed, userData)
	}
	return j, nil
}

// CreateParallelJoint creates a ParallelJoint in w from def (initialized via DefaultParallelJointDef; mirrors b3CreateParallelJoint).
func (w World) CreateParallelJoint(def ParallelJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if err := validateJointHertz(def.Hertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.DampingRatio); err != nil {
		return Joint{}, err
	}
	if err := validateNonNegThreshold(def.MaxTorque); err != nil {
		return Joint{}, err
	}
	packed, st := backendCreateParallelJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateDistanceJoint creates a DistanceJoint in w from def (initialized via DefaultDistanceJointDef; mirrors b3CreateDistanceJoint).
func (w World) CreateDistanceJoint(def DistanceJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if !isFinite32(def.Length) || !isFinite32(def.LowerSpringForce) || !isFinite32(def.UpperSpringForce) ||
		!isFinite32(def.MinLength) || !isFinite32(def.MaxLength) || !isFinite32(def.MaxMotorForce) || !isFinite32(def.MotorSpeed) {
		return Joint{}, ErrNonFinite
	}
	if err := validateJointHertz(def.Hertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.DampingRatio); err != nil {
		return Joint{}, err
	}
	maxLen := effectiveHugeCoord()
	if def.Length <= 0 || float64(def.Length) > maxLen ||
		def.LowerSpringForce > def.UpperSpringForce ||
		def.MinLength < 0 || def.MinLength > def.MaxLength || float64(def.MaxLength) > maxLen ||
		def.MaxMotorForce < 0 || math.Abs(float64(def.MotorSpeed)) > maxSafeLinearVelocity {
		return Joint{}, ErrInvalidConfig
	}
	packed, st := backendCreateDistanceJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateFilterJoint creates a FilterJoint in w from def (initialized via DefaultFilterJointDef; mirrors b3CreateFilterJoint).
func (w World) CreateFilterJoint(def FilterJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	packed, st := backendCreateFilterJoint(w.Store(), def.Base)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateMotorJoint creates a MotorJoint in w from def (initialized via DefaultMotorJointDef; mirrors b3CreateMotorJoint).
func (w World) CreateMotorJoint(def MotorJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if err := validateLinearVelocity(def.LinearVelocity); err != nil {
		return Joint{}, err
	}
	if err := validateAngularVelocity(def.AngularVelocity); err != nil {
		return Joint{}, err
	}
	if err := validateNonNegThreshold(def.MaxVelocityForce); err != nil {
		return Joint{}, err
	}
	if err := validateNonNegThreshold(def.MaxVelocityTorque); err != nil {
		return Joint{}, err
	}
	if err := validateJointHertz(def.LinearHertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.LinearDampingRatio); err != nil {
		return Joint{}, err
	}
	if err := validateNonNegThreshold(def.MaxSpringForce); err != nil {
		return Joint{}, err
	}
	if err := validateJointHertz(def.AngularHertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.AngularDampingRatio); err != nil {
		return Joint{}, err
	}
	if err := validateNonNegThreshold(def.MaxSpringTorque); err != nil {
		return Joint{}, err
	}
	packed, st := backendCreateMotorJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreatePrismaticJoint creates a PrismaticJoint in w from def (initialized via DefaultPrismaticJointDef; mirrors b3CreatePrismaticJoint).
func (w World) CreatePrismaticJoint(def PrismaticJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if !isFinite32(def.TargetTranslation) || !isFinite32(def.LowerTranslation) || !isFinite32(def.UpperTranslation) ||
		!isFinite32(def.MaxMotorForce) || !isFinite32(def.MotorSpeed) {
		return Joint{}, ErrNonFinite
	}
	if err := validateJointHertz(def.Hertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.DampingRatio); err != nil {
		return Joint{}, err
	}
	lim := effectiveHugeCoord()
	if def.LowerTranslation > def.UpperTranslation ||
		math.Abs(float64(def.TargetTranslation)) > lim ||
		math.Abs(float64(def.LowerTranslation)) > lim ||
		math.Abs(float64(def.UpperTranslation)) > lim ||
		def.MaxMotorForce < 0 || math.Abs(float64(def.MotorSpeed)) > maxSafeLinearVelocity {
		return Joint{}, ErrInvalidConfig
	}
	packed, st := backendCreatePrismaticJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateRevoluteJoint creates a RevoluteJoint in w from def (initialized via DefaultRevoluteJointDef; mirrors b3CreateRevoluteJoint).
func (w World) CreateRevoluteJoint(def RevoluteJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if !isFinite32(def.TargetAngle) || !isFinite32(def.LowerAngle) || !isFinite32(def.UpperAngle) ||
		!isFinite32(def.MaxMotorTorque) || !isFinite32(def.MotorSpeed) {
		return Joint{}, ErrNonFinite
	}
	if err := validateJointHertz(def.Hertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.DampingRatio); err != nil {
		return Joint{}, err
	}
	if err := validateNonNegThreshold(def.MaxSpringTorque); err != nil {
		return Joint{}, err
	}
	const pi32 = float32(math.Pi)
	if def.TargetAngle < -pi32 || def.TargetAngle > pi32 ||
		def.LowerAngle > def.UpperAngle ||
		def.MaxMotorTorque < 0 || math.Abs(float64(def.MotorSpeed)) > maxSafeAngularSpeed {
		return Joint{}, ErrInvalidConfig
	}
	packed, st := backendCreateRevoluteJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateSphericalJoint creates a SphericalJoint in w from def (initialized via DefaultSphericalJointDef; mirrors b3CreateSphericalJoint).
func (w World) CreateSphericalJoint(def SphericalJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if !isFinite32(def.ConeAngle) || !isFinite32(def.LowerTwistAngle) || !isFinite32(def.UpperTwistAngle) ||
		!isFinite32(def.MaxMotorTorque) {
		return Joint{}, ErrNonFinite
	}
	if err := validateJointHertz(def.Hertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.DampingRatio); err != nil {
		return Joint{}, err
	}
	if err := isValidQuat(def.TargetRotation); err != nil {
		return Joint{}, err
	}
	if err := validateAngularVelocity(def.MotorVelocity); err != nil {
		return Joint{}, err
	}
	const maxConeCreate = float32(0.99 * math.Pi)
	if def.ConeAngle < 0 || def.ConeAngle > maxConeCreate ||
		def.LowerTwistAngle > def.UpperTwistAngle || def.MaxMotorTorque < 0 {
		return Joint{}, ErrInvalidConfig
	}
	packed, st := backendCreateSphericalJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateWeldJoint creates a WeldJoint in w from def (initialized via DefaultWeldJointDef; mirrors b3CreateWeldJoint).
func (w World) CreateWeldJoint(def WeldJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if err := validateJointHertz(def.LinearHertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointHertz(def.AngularHertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.LinearDampingRatio); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.AngularDampingRatio); err != nil {
		return Joint{}, err
	}
	packed, st := backendCreateWeldJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateWheelJoint creates a WheelJoint in w from def (initialized via DefaultWheelJointDef; mirrors b3CreateWheelJoint).
func (w World) CreateWheelJoint(def WheelJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if !isFinite32(def.LowerSuspensionLimit) || !isFinite32(def.UpperSuspensionLimit) ||
		!isFinite32(def.MaxSpinTorque) || !isFinite32(def.SpinSpeed) ||
		!isFinite32(def.TargetSteeringAngle) || !isFinite32(def.MaxSteeringTorque) ||
		!isFinite32(def.LowerSteeringLimit) || !isFinite32(def.UpperSteeringLimit) {
		return Joint{}, ErrNonFinite
	}
	if err := validateJointHertz(def.SuspensionHertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.SuspensionDampingRatio); err != nil {
		return Joint{}, err
	}
	if err := validateJointHertz(def.SteeringHertz); err != nil {
		return Joint{}, err
	}
	if err := validateJointDamping(def.SteeringDampingRatio); err != nil {
		return Joint{}, err
	}
	lim := effectiveHugeCoord()
	if def.LowerSuspensionLimit > def.UpperSuspensionLimit ||
		math.Abs(float64(def.LowerSuspensionLimit)) > lim ||
		math.Abs(float64(def.UpperSuspensionLimit)) > lim ||
		def.LowerSteeringLimit > def.UpperSteeringLimit ||
		def.MaxSpinTorque < 0 || def.MaxSteeringTorque < 0 ||
		math.Abs(float64(def.SpinSpeed)) > maxSafeAngularSpeed ||
		math.Abs(float64(def.TargetSteeringAngle)) > 1.0e6 {
		return Joint{}, ErrInvalidConfig
	}
	packed, st := backendCreateWheelJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateMotionLockJoint creates a MotionLockJoint in w from def (initialized via DefaultMotionLockJointDef; mirrors b3CreateMotionLockJoint).
func (w World) CreateMotionLockJoint(def MotionLockJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	packed, st := backendCreateMotionLockJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateMoverJoint creates a MoverJoint in w from def (initialized via DefaultMoverJointDef; mirrors b3CreateMoverJoint).
func (w World) CreateMoverJoint(def MoverJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if err := validateLinearVelocity(def.LinearVelocity); err != nil {
		return Joint{}, err
	}
	if err := validateNonNegThreshold(def.MaxForce); err != nil {
		return Joint{}, err
	}
	packed, st := backendCreateMoverJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreatePogoJoint creates a PogoJoint in w from def (initialized via DefaultPogoJointDef; mirrors b3CreatePogoJoint).
// It returns ErrInvalidConfig if def.Normal is not unit length, or if def.Impulse is too large for the
// connected bodies' mass and inertia.
func (w World) CreatePogoJoint(def PogoJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if err := firstJointError(
		validateJointUnitVector(def.Normal),
		validateJointHertz(def.Hertz),
		validateJointDamping(def.DampingRatio),
		validateJointLength(def.RestLength),
		validateNonNegThreshold(def.MaxTensionForce),
		validateNonNegThreshold(def.MaxCompressionForce),
		validateJointSeedImpulse(def.Impulse),
	); err != nil {
		return Joint{}, err
	}
	if !isFinite32(def.Velocity) {
		return Joint{}, ErrNonFinite
	}
	if math.Abs(float64(def.Velocity)) > maxSafeLinearVelocity {
		return Joint{}, ErrInvalidConfig
	}
	packed, st := backendCreatePogoJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// CreateTireJoint creates a TireJoint in w from def (initialized via DefaultTireJointDef; mirrors b3CreateTireJoint).
// It returns ErrInvalidConfig if def.Normal is not unit length, if def.HalfWidth exceeds def.Radius, or
// if the seeded impulses are too large for the connected bodies' mass and inertia.
func (w World) CreateTireJoint(def TireJointDef) (Joint, error) {
	if err := validateBaseJointDef(w, &def.Base, def.initialized); err != nil {
		return Joint{}, err
	}
	if err := firstJointError(
		validateJointUnitVector(def.Normal),
		validateJointLength(def.Radius),
		validateJointLength(def.HalfWidth),
		validateJointLength(def.MaxSuspensionLength),
		validateJointLength(def.RestLength),
		validateJointHertz(def.SuspensionHertz),
		validateJointDamping(def.SuspensionDampingRatio),
		validateJointDamping(def.BumpDampingRatio),
		validateNonNegThreshold(def.MaxSuspensionForce),
		validateJointHertz(def.BumpStopHertz),
		validateJointDamping(def.BumpStopDampingRatio),
		validateJointCoefficient(def.LateralFriction),
		validateJointCoefficient(def.RollingFriction),
		validateJointCoefficient(def.RollingResistance),
		validateNonNegThreshold(def.BrakeForce),
		validateJointSeedImpulse(def.SuspensionImpulse),
		validateJointSeedImpulse(def.StopImpulse),
		validateJointSeedImpulse(def.LateralImpulse),
		validateJointSeedImpulse(def.RollingImpulse),
	); err != nil {
		return Joint{}, err
	}
	if !isFinite32(def.TireForceHeight) {
		return Joint{}, ErrNonFinite
	}
	if def.HalfWidth > def.Radius || math.Abs(float64(def.TireForceHeight)) > effectiveLocalHugeCoord() {
		return Joint{}, ErrInvalidConfig
	}
	packed, st := backendCreateTireJoint(w.Store(), def)
	return finishJointCreate(w, packed, st, def.Base.UserData)
}

// ---------------------------------------------------------------------------
// Common Joint Methods (box3d/box3d.h)
// ---------------------------------------------------------------------------

// IsValid reports whether j refers to a live joint in a live World (b3Joint_IsValid).
func (j Joint) IsValid() bool {
	return j.checkWorldLive() && backendJointIsValid(j.packed())
}

// Destroy destroys joint j, optionally waking attached bodies (b3DestroyJoint).
func (j Joint) Destroy(wakeAttached bool) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	packed := j.packed()
	if !backendDestroyJoint(packed, wakeAttached) {
		return ErrInvalidJoint
	}
	clearJointStateOnDestroy(j.world0, packed)
	return nil
}

// Type returns j's constraint kind (ParallelJoint, DistanceJoint, RevoluteJoint, etc.; mirrors b3Joint_GetType).
func (j Joint) Type() (JointType, error) {
	if !j.checkWorldLive() {
		return 0, ErrInvalidJoint
	}
	t, st := backendJointGetType(j.packed())
	if err := mapJointStatus(st); err != nil {
		return 0, err
	}
	return JointType(t), nil
}

// BodyA returns the first body connected by j (b3Joint_GetBodyA).
func (j Joint) BodyA() (Body, error) {
	if !j.checkWorldLive() {
		return Body{}, ErrInvalidJoint
	}
	b, st := backendJointGetBody(j.packed(), false)
	if err := mapJointStatus(st); err != nil {
		return Body{}, err
	}
	return makeBody(b, j.worldGen), nil
}

// BodyB returns the second body connected by j (b3Joint_GetBodyB).
func (j Joint) BodyB() (Body, error) {
	if !j.checkWorldLive() {
		return Body{}, ErrInvalidJoint
	}
	b, st := backendJointGetBody(j.packed(), true)
	if err := mapJointStatus(st); err != nil {
		return Body{}, err
	}
	return makeBody(b, j.worldGen), nil
}

// LocalFrameA returns j's local anchor frame on BodyA (b3Joint_GetLocalFrameA).
func (j Joint) LocalFrameA() (LocalTransform, error) {
	if !j.checkWorldLive() {
		return LocalTransform{}, ErrInvalidJoint
	}
	xf, st := backendJointGetLocalFrame(j.packed(), false)
	return xf, mapJointStatus(st)
}

// SetLocalFrameA updates j's local anchor frame on BodyA (b3Joint_SetLocalFrameA).
func (j Joint) SetLocalFrameA(localFrame LocalTransform) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	xf, err := validateJointLocalFrame(localFrame)
	if err != nil {
		return err
	}
	return mapJointStatus(backendJointSetLocalFrame(j.packed(), false, xf))
}

// LocalFrameB returns j's local anchor frame on BodyB (b3Joint_GetLocalFrameB).
func (j Joint) LocalFrameB() (LocalTransform, error) {
	if !j.checkWorldLive() {
		return LocalTransform{}, ErrInvalidJoint
	}
	xf, st := backendJointGetLocalFrame(j.packed(), true)
	return xf, mapJointStatus(st)
}

// SetLocalFrameB updates j's local anchor frame on BodyB (b3Joint_SetLocalFrameB).
func (j Joint) SetLocalFrameB(localFrame LocalTransform) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	xf, err := validateJointLocalFrame(localFrame)
	if err != nil {
		return err
	}
	return mapJointStatus(backendJointSetLocalFrame(j.packed(), true, xf))
}

// CollideConnected reports whether j allows its two connected bodies to collide with each other (b3Joint_GetCollideConnected).
func (j Joint) CollideConnected() (bool, error) {
	return j.getBool(-1, jopBoolCollideConnected, false)
}

// SetCollideConnected enables or disables collision between j's two connected bodies (b3Joint_SetCollideConnected).
func (j Joint) SetCollideConnected(shouldCollide bool) error {
	return j.setBool(-1, jopBoolCollideConnected, shouldCollide)
}

// UserData returns the Go user data attached to j (nil if unset).
func (j Joint) UserData() (any, error) {
	if !j.IsValid() {
		return nil, ErrInvalidJoint
	}
	return getJointUserData(j.world0, j.packed()), nil
}

// SetUserData attaches arbitrary Go user data to j without crossing FFI.
func (j Joint) SetUserData(v any) error {
	if !j.IsValid() {
		return ErrInvalidJoint
	}
	setJointUserData(j.world0, j.packed(), v)
	return nil
}

// IsAwake reports whether j is in the awake solver set, which is the case while at least one of its
// bodies is awake and the joint is being simulated (mirrors b3Joint_IsAwake).
func (j Joint) IsAwake() (bool, error) {
	return j.getBool(-1, jopBoolIsAwake, true)
}

// WakeBodies wakes both bodies connected by j (b3Joint_WakeBodies).
func (j Joint) WakeBodies() error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	return mapJointStatus(backendJointWakeBodies(j.packed()))
}

// ConstraintForce returns j's current world-space constraint reaction force in Newtons (b3Joint_GetConstraintForce).
func (j Joint) ConstraintForce() (Vec3, error) {
	return j.getVec3(-1, jopVec3ConstraintForce)
}

// ConstraintTorque returns j's current world-space constraint reaction torque in N*m (b3Joint_GetConstraintTorque).
func (j Joint) ConstraintTorque() (Vec3, error) {
	return j.getVec3(-1, jopVec3ConstraintTorque)
}

// LinearSeparation returns j's current linear constraint separation error in meters (b3Joint_GetLinearSeparation).
func (j Joint) LinearSeparation() (float32, error) {
	return j.getF32(-1, jopF32LinearSeparation, true)
}

// AngularSeparation returns j's current angular constraint separation error in radians (b3Joint_GetAngularSeparation).
// Note: upstream Box3D does not implement angular separation for WheelJoint (returns ErrJointTypeMismatch).
func (j Joint) AngularSeparation() (float32, error) {
	return j.getF32(-1, jopF32AngularSeparation, true)
}

// ConstraintTuning returns j's base constraint frequency (Hz) and damping ratio (b3Joint_GetConstraintTuning).
func (j Joint) ConstraintTuning() (hertz, dampingRatio float32, err error) {
	if !j.checkWorldLive() {
		return 0, 0, ErrInvalidJoint
	}
	a, b, st := backendJointGetF32x2(j.packed(), -1, jopF32x2ConstraintTuning)
	return a, b, mapJointStatus(st)
}

// SetConstraintTuning configures j's base constraint frequency (Hz) and damping ratio (b3Joint_SetConstraintTuning).
func (j Joint) SetConstraintTuning(hertz, dampingRatio float32) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	if err := validateJointHertz(hertz); err != nil {
		return err
	}
	if err := validateJointDamping(dampingRatio); err != nil {
		return err
	}
	return mapJointStatus(backendJointSetF32x2(j.packed(), -1, jopF32x2ConstraintTuning, hertz, dampingRatio))
}

// ForceThreshold returns j's JointEvent force threshold in Newtons (b3Joint_GetForceThreshold).
func (j Joint) ForceThreshold() (float32, error) {
	return j.getF32(-1, jopF32ForceThreshold, false)
}

// SetForceThreshold sets j's JointEvent force threshold in Newtons (b3Joint_SetForceThreshold).
func (j Joint) SetForceThreshold(threshold float32) error {
	return j.setF32(-1, jopF32ForceThreshold, threshold, validateNonNegThreshold)
}

// TorqueThreshold returns j's JointEvent torque threshold in N*m (b3Joint_GetTorqueThreshold).
func (j Joint) TorqueThreshold() (float32, error) {
	return j.getF32(-1, jopF32TorqueThreshold, false)
}

// SetTorqueThreshold sets j's JointEvent torque threshold in N*m (b3Joint_SetTorqueThreshold).
func (j Joint) SetTorqueThreshold(threshold float32) error {
	return j.setF32(-1, jopF32TorqueThreshold, threshold, validateNonNegThreshold)
}

// Internal typed dispatch helpers on Joint.

func (j Joint) getBool(expected JointType, op int32, requireUnlocked bool) (bool, error) {
	if !j.checkWorldLive() {
		return false, ErrInvalidJoint
	}
	if requireUnlocked && isWorldStepLocked(j.world0) {
		return false, ErrWorldLocked
	}
	v, st := backendJointGetBool(j.packed(), int32(expected), op)
	return v, mapJointStatus(st)
}

func (j Joint) setBool(expected JointType, op int32, val bool) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	return mapJointStatus(backendJointSetBool(j.packed(), int32(expected), op, val))
}

func (j Joint) getF32(expected JointType, op int32, requireUnlocked bool) (float32, error) {
	if !j.checkWorldLive() {
		return 0, ErrInvalidJoint
	}
	if requireUnlocked && isWorldStepLocked(j.world0) {
		return 0, ErrWorldLocked
	}
	v, st := backendJointGetF32(j.packed(), int32(expected), op)
	return v, mapJointStatus(st)
}

func (j Joint) setF32(expected JointType, op int32, val float32, check func(float32) error) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	if check != nil {
		if err := check(val); err != nil {
			return err
		}
	} else if !isFinite32(val) {
		return ErrNonFinite
	}
	return mapJointStatus(backendJointSetF32(j.packed(), int32(expected), op, val))
}

func (j Joint) getVec3(expected JointType, op int32) (Vec3, error) {
	if !j.checkWorldLive() {
		return Vec3{}, ErrInvalidJoint
	}
	v, st := backendJointGetVec3(j.packed(), int32(expected), op)
	return v, mapJointStatus(st)
}

func (j Joint) setVec3(expected JointType, op int32, v Vec3, check func(Vec3) error) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	if err := check(v); err != nil {
		return err
	}
	return mapJointStatus(backendJointSetVec3(j.packed(), int32(expected), op, v))
}

func (j Joint) setLimits(expected JointType, op int32, lower, upper float32, maxAbs float64) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	if !isFinite32(lower) || !isFinite32(upper) {
		return ErrNonFinite
	}
	if lower > upper {
		return ErrInvalidConfig
	}
	if maxAbs > 0 && (math.Abs(float64(lower)) > maxAbs || math.Abs(float64(upper)) > maxAbs) {
		return ErrInvalidConfig
	}
	return mapJointStatus(backendJointSetF32x2(j.packed(), int32(expected), op, lower, upper))
}

// ---------------------------------------------------------------------------
// 1. ParallelJoint Type-Specific Methods (b3ParallelJoint_*)
// ---------------------------------------------------------------------------

func (j Joint) ParallelSpringHertz() (float32, error) {
	return j.getF32(ParallelJoint, jopF32ParallelHertz, false)
}

func (j Joint) ParallelSetSpringHertz(hertz float32) error {
	return j.setF32(ParallelJoint, jopF32ParallelHertz, hertz, validateJointHertz)
}

func (j Joint) ParallelSpringDampingRatio() (float32, error) {
	return j.getF32(ParallelJoint, jopF32ParallelDamping, false)
}

func (j Joint) ParallelSetSpringDampingRatio(dampingRatio float32) error {
	return j.setF32(ParallelJoint, jopF32ParallelDamping, dampingRatio, validateJointDamping)
}

func (j Joint) ParallelMaxTorque() (float32, error) {
	return j.getF32(ParallelJoint, jopF32ParallelMaxTorque, false)
}

func (j Joint) ParallelSetMaxTorque(maxTorque float32) error {
	return j.setF32(ParallelJoint, jopF32ParallelMaxTorque, maxTorque, validateNonNegThreshold)
}

// ---------------------------------------------------------------------------
// 2. DistanceJoint Type-Specific Methods (b3DistanceJoint_*)
// ---------------------------------------------------------------------------

func (j Joint) DistanceLength() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistLength, false)
}

func (j Joint) DistanceSetLength(length float32) error {
	return j.setF32(DistanceJoint, jopF32DistLength, length, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		if v <= 0 || float64(v) > effectiveHugeCoord() {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) DistanceEnableSpring(enableSpring bool) error {
	return j.setBool(DistanceJoint, jopBoolDistSpring, enableSpring)
}

func (j Joint) DistanceIsSpringEnabled() (bool, error) {
	return j.getBool(DistanceJoint, jopBoolDistSpring, false)
}

func (j Joint) DistanceSpringForceRange() (lowerForce, upperForce float32, err error) {
	if !j.checkWorldLive() {
		return 0, 0, ErrInvalidJoint
	}
	lo, hi, st := backendJointGetF32x2(j.packed(), int32(DistanceJoint), jopF32x2DistSpringForceRange)
	return lo, hi, mapJointStatus(st)
}

func (j Joint) DistanceSetSpringForceRange(lowerForce, upperForce float32) error {
	return j.setLimits(DistanceJoint, jopF32x2DistSpringForceRange, lowerForce, upperForce, 0)
}

func (j Joint) DistanceSpringHertz() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistHertz, false)
}

func (j Joint) DistanceSetSpringHertz(hertz float32) error {
	return j.setF32(DistanceJoint, jopF32DistHertz, hertz, validateJointHertz)
}

func (j Joint) DistanceSpringDampingRatio() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistDamping, false)
}

func (j Joint) DistanceSetSpringDampingRatio(dampingRatio float32) error {
	return j.setF32(DistanceJoint, jopF32DistDamping, dampingRatio, validateJointDamping)
}

func (j Joint) DistanceEnableLimit(enableLimit bool) error {
	return j.setBool(DistanceJoint, jopBoolDistLimit, enableLimit)
}

func (j Joint) DistanceIsLimitEnabled() (bool, error) {
	return j.getBool(DistanceJoint, jopBoolDistLimit, false)
}

func (j Joint) DistanceSetLengthRange(minLength, maxLength float32) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	if !isFinite32(minLength) || !isFinite32(maxLength) {
		return ErrNonFinite
	}
	if minLength < 0 || minLength > maxLength || float64(maxLength) > effectiveHugeCoord() {
		return ErrInvalidConfig
	}
	return mapJointStatus(backendJointSetF32x2(j.packed(), int32(DistanceJoint), jopF32x2DistLengthRange, minLength, maxLength))
}

func (j Joint) DistanceMinLength() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistMinLength, false)
}

func (j Joint) DistanceMaxLength() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistMaxLength, false)
}

func (j Joint) DistanceCurrentLength() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistCurrentLength, true)
}

func (j Joint) DistanceEnableMotor(enableMotor bool) error {
	return j.setBool(DistanceJoint, jopBoolDistMotor, enableMotor)
}

func (j Joint) DistanceIsMotorEnabled() (bool, error) {
	return j.getBool(DistanceJoint, jopBoolDistMotor, false)
}

func (j Joint) DistanceMotorSpeed() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistMotorSpeed, false)
}

func (j Joint) DistanceSetMotorSpeed(motorSpeed float32) error {
	return j.setF32(DistanceJoint, jopF32DistMotorSpeed, motorSpeed, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		if math.Abs(float64(v)) > maxSafeLinearVelocity {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) DistanceMaxMotorForce() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistMaxMotorForce, false)
}

func (j Joint) DistanceSetMaxMotorForce(force float32) error {
	return j.setF32(DistanceJoint, jopF32DistMaxMotorForce, force, validateNonNegThreshold)
}

func (j Joint) DistanceMotorForce() (float32, error) {
	return j.getF32(DistanceJoint, jopF32DistMotorForce, false)
}

// ---------------------------------------------------------------------------
// 3. MotorJoint Type-Specific Methods (b3MotorJoint_*)
// ---------------------------------------------------------------------------

func (j Joint) MotorLinearVelocity() (Vec3, error) {
	return j.getVec3(MotorJoint, jopVec3MotorLinVel)
}

func (j Joint) MotorSetLinearVelocity(velocity Vec3) error {
	return j.setVec3(MotorJoint, jopVec3MotorLinVel, velocity, validateLinearVelocity)
}

func (j Joint) MotorAngularVelocity() (Vec3, error) {
	return j.getVec3(MotorJoint, jopVec3MotorAngVel)
}

func (j Joint) MotorSetAngularVelocity(velocity Vec3) error {
	return j.setVec3(MotorJoint, jopVec3MotorAngVel, velocity, validateAngularVelocity)
}

func (j Joint) MotorMaxVelocityForce() (float32, error) {
	return j.getF32(MotorJoint, jopF32MotorMaxVelForce, false)
}

func (j Joint) MotorSetMaxVelocityForce(maxForce float32) error {
	return j.setF32(MotorJoint, jopF32MotorMaxVelForce, maxForce, validateNonNegThreshold)
}

func (j Joint) MotorMaxVelocityTorque() (float32, error) {
	return j.getF32(MotorJoint, jopF32MotorMaxVelTorque, false)
}

func (j Joint) MotorSetMaxVelocityTorque(maxTorque float32) error {
	return j.setF32(MotorJoint, jopF32MotorMaxVelTorque, maxTorque, validateNonNegThreshold)
}

func (j Joint) MotorLinearHertz() (float32, error) {
	return j.getF32(MotorJoint, jopF32MotorLinHertz, false)
}

func (j Joint) MotorSetLinearHertz(hertz float32) error {
	return j.setF32(MotorJoint, jopF32MotorLinHertz, hertz, validateJointHertz)
}

func (j Joint) MotorLinearDampingRatio() (float32, error) {
	return j.getF32(MotorJoint, jopF32MotorLinDamping, false)
}

func (j Joint) MotorSetLinearDampingRatio(damping float32) error {
	return j.setF32(MotorJoint, jopF32MotorLinDamping, damping, validateJointDamping)
}

func (j Joint) MotorAngularHertz() (float32, error) {
	return j.getF32(MotorJoint, jopF32MotorAngHertz, false)
}

func (j Joint) MotorSetAngularHertz(hertz float32) error {
	return j.setF32(MotorJoint, jopF32MotorAngHertz, hertz, validateJointHertz)
}

func (j Joint) MotorAngularDampingRatio() (float32, error) {
	return j.getF32(MotorJoint, jopF32MotorAngDamping, false)
}

func (j Joint) MotorSetAngularDampingRatio(damping float32) error {
	return j.setF32(MotorJoint, jopF32MotorAngDamping, damping, validateJointDamping)
}

func (j Joint) MotorMaxSpringForce() (float32, error) {
	return j.getF32(MotorJoint, jopF32MotorMaxSpringForce, false)
}

func (j Joint) MotorSetMaxSpringForce(maxForce float32) error {
	return j.setF32(MotorJoint, jopF32MotorMaxSpringForce, maxForce, validateNonNegThreshold)
}

func (j Joint) MotorMaxSpringTorque() (float32, error) {
	return j.getF32(MotorJoint, jopF32MotorMaxSpringTorque, false)
}

func (j Joint) MotorSetMaxSpringTorque(maxTorque float32) error {
	return j.setF32(MotorJoint, jopF32MotorMaxSpringTorque, maxTorque, validateNonNegThreshold)
}

// ---------------------------------------------------------------------------
// 4. PrismaticJoint Type-Specific Methods (b3PrismaticJoint_*)
// ---------------------------------------------------------------------------

func (j Joint) PrismaticEnableSpring(enableSpring bool) error {
	return j.setBool(PrismaticJoint, jopBoolPrisSpring, enableSpring)
}

func (j Joint) PrismaticIsSpringEnabled() (bool, error) {
	return j.getBool(PrismaticJoint, jopBoolPrisSpring, false)
}

func (j Joint) PrismaticSpringHertz() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisHertz, false)
}

func (j Joint) PrismaticSetSpringHertz(hertz float32) error {
	return j.setF32(PrismaticJoint, jopF32PrisHertz, hertz, validateJointHertz)
}

func (j Joint) PrismaticSpringDampingRatio() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisDamping, false)
}

func (j Joint) PrismaticSetSpringDampingRatio(dampingRatio float32) error {
	return j.setF32(PrismaticJoint, jopF32PrisDamping, dampingRatio, validateJointDamping)
}

func (j Joint) PrismaticTargetTranslation() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisTargetTrans, false)
}

func (j Joint) PrismaticSetTargetTranslation(targetTranslation float32) error {
	return j.setF32(PrismaticJoint, jopF32PrisTargetTrans, targetTranslation, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		if math.Abs(float64(v)) > effectiveHugeCoord() {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) PrismaticEnableLimit(enableLimit bool) error {
	return j.setBool(PrismaticJoint, jopBoolPrisLimit, enableLimit)
}

func (j Joint) PrismaticIsLimitEnabled() (bool, error) {
	return j.getBool(PrismaticJoint, jopBoolPrisLimit, false)
}

func (j Joint) PrismaticLowerLimit() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisLowerLimit, false)
}

func (j Joint) PrismaticUpperLimit() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisUpperLimit, false)
}

func (j Joint) PrismaticSetLimits(lower, upper float32) error {
	return j.setLimits(PrismaticJoint, jopF32x2PrisLimits, lower, upper, effectiveHugeCoord())
}

func (j Joint) PrismaticEnableMotor(enableMotor bool) error {
	return j.setBool(PrismaticJoint, jopBoolPrisMotor, enableMotor)
}

func (j Joint) PrismaticIsMotorEnabled() (bool, error) {
	return j.getBool(PrismaticJoint, jopBoolPrisMotor, false)
}

func (j Joint) PrismaticMotorSpeed() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisMotorSpeed, false)
}

func (j Joint) PrismaticSetMotorSpeed(motorSpeed float32) error {
	return j.setF32(PrismaticJoint, jopF32PrisMotorSpeed, motorSpeed, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		if math.Abs(float64(v)) > maxSafeLinearVelocity {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) PrismaticMaxMotorForce() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisMaxMotorForce, false)
}

func (j Joint) PrismaticSetMaxMotorForce(force float32) error {
	return j.setF32(PrismaticJoint, jopF32PrisMaxMotorForce, force, validateNonNegThreshold)
}

func (j Joint) PrismaticMotorForce() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisMotorForce, false)
}

func (j Joint) PrismaticTranslation() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisTranslation, false)
}

func (j Joint) PrismaticSpeed() (float32, error) {
	return j.getF32(PrismaticJoint, jopF32PrisSpeed, false)
}

// ---------------------------------------------------------------------------
// 5. RevoluteJoint Type-Specific Methods (b3RevoluteJoint_*)
// ---------------------------------------------------------------------------

func (j Joint) RevoluteEnableSpring(enableSpring bool) error {
	return j.setBool(RevoluteJoint, jopBoolRevSpring, enableSpring)
}

func (j Joint) RevoluteIsSpringEnabled() (bool, error) {
	return j.getBool(RevoluteJoint, jopBoolRevSpring, false)
}

func (j Joint) RevoluteSpringHertz() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevHertz, false)
}

func (j Joint) RevoluteSetSpringHertz(hertz float32) error {
	return j.setF32(RevoluteJoint, jopF32RevHertz, hertz, validateJointHertz)
}

func (j Joint) RevoluteSpringDampingRatio() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevDamping, false)
}

func (j Joint) RevoluteSetSpringDampingRatio(dampingRatio float32) error {
	return j.setF32(RevoluteJoint, jopF32RevDamping, dampingRatio, validateJointDamping)
}

// RevoluteMaxSpringTorque returns the cap on j's spring torque, usually in newton-meters
// (mirrors b3RevoluteJoint_GetMaxSpringTorque).
func (j Joint) RevoluteMaxSpringTorque() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevMaxSpringTorque, false)
}

// RevoluteSetMaxSpringTorque sets the cap on j's spring torque, usually in newton-meters
// (mirrors b3RevoluteJoint_SetMaxSpringTorque).
func (j Joint) RevoluteSetMaxSpringTorque(torque float32) error {
	return j.setF32(RevoluteJoint, jopF32RevMaxSpringTorque, torque, validateNonNegThreshold)
}

func (j Joint) RevoluteTargetAngle() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevTargetAngle, false)
}

func (j Joint) RevoluteSetTargetAngle(targetRadians float32) error {
	return j.setF32(RevoluteJoint, jopF32RevTargetAngle, targetRadians, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		const pi32 = float32(math.Pi)
		if v < -pi32 || v > pi32 {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) RevoluteAngle() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevAngle, false)
}

func (j Joint) RevoluteEnableLimit(enableLimit bool) error {
	return j.setBool(RevoluteJoint, jopBoolRevLimit, enableLimit)
}

func (j Joint) RevoluteIsLimitEnabled() (bool, error) {
	return j.getBool(RevoluteJoint, jopBoolRevLimit, false)
}

func (j Joint) RevoluteLowerLimit() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevLowerLimit, false)
}

func (j Joint) RevoluteUpperLimit() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevUpperLimit, false)
}

func (j Joint) RevoluteSetLimits(lowerLimitRadians, upperLimitRadians float32) error {
	return j.setLimits(RevoluteJoint, jopF32x2RevLimits, lowerLimitRadians, upperLimitRadians, 0)
}

func (j Joint) RevoluteEnableMotor(enableMotor bool) error {
	return j.setBool(RevoluteJoint, jopBoolRevMotor, enableMotor)
}

func (j Joint) RevoluteIsMotorEnabled() (bool, error) {
	return j.getBool(RevoluteJoint, jopBoolRevMotor, false)
}

func (j Joint) RevoluteMotorSpeed() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevMotorSpeed, false)
}

func (j Joint) RevoluteSetMotorSpeed(motorSpeed float32) error {
	return j.setF32(RevoluteJoint, jopF32RevMotorSpeed, motorSpeed, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		if math.Abs(float64(v)) > maxSafeAngularSpeed {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) RevoluteMotorTorque() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevMotorTorque, false)
}

func (j Joint) RevoluteMaxMotorTorque() (float32, error) {
	return j.getF32(RevoluteJoint, jopF32RevMaxMotorTorque, false)
}

func (j Joint) RevoluteSetMaxMotorTorque(torque float32) error {
	return j.setF32(RevoluteJoint, jopF32RevMaxMotorTorque, torque, validateNonNegThreshold)
}

// ---------------------------------------------------------------------------
// 6. SphericalJoint Type-Specific Methods (b3SphericalJoint_*)
// ---------------------------------------------------------------------------

func (j Joint) SphericalEnableConeLimit(enableLimit bool) error {
	return j.setBool(SphericalJoint, jopBoolSphConeLimit, enableLimit)
}

func (j Joint) SphericalIsConeLimitEnabled() (bool, error) {
	return j.getBool(SphericalJoint, jopBoolSphConeLimit, false)
}

func (j Joint) SphericalConeLimit() (float32, error) {
	return j.getF32(SphericalJoint, jopF32SphConeLimit, false)
}

func (j Joint) SphericalSetConeLimit(angleRadians float32) error {
	return j.setF32(SphericalJoint, jopF32SphConeLimit, angleRadians, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		const halfPi32 = float32(0.5 * math.Pi)
		if v < 0 || v > halfPi32 {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) SphericalConeAngle() (float32, error) {
	return j.getF32(SphericalJoint, jopF32SphConeAngle, false)
}

func (j Joint) SphericalEnableTwistLimit(enableLimit bool) error {
	return j.setBool(SphericalJoint, jopBoolSphTwistLimit, enableLimit)
}

func (j Joint) SphericalIsTwistLimitEnabled() (bool, error) {
	return j.getBool(SphericalJoint, jopBoolSphTwistLimit, false)
}

func (j Joint) SphericalLowerTwistLimit() (float32, error) {
	return j.getF32(SphericalJoint, jopF32SphLowerTwist, false)
}

func (j Joint) SphericalUpperTwistLimit() (float32, error) {
	return j.getF32(SphericalJoint, jopF32SphUpperTwist, false)
}

func (j Joint) SphericalSetTwistLimits(lowerLimitRadians, upperLimitRadians float32) error {
	return j.setLimits(SphericalJoint, jopF32x2SphTwistLimits, lowerLimitRadians, upperLimitRadians, 0)
}

func (j Joint) SphericalTwistAngle() (float32, error) {
	return j.getF32(SphericalJoint, jopF32SphTwistAngle, false)
}

func (j Joint) SphericalEnableSpring(enableSpring bool) error {
	return j.setBool(SphericalJoint, jopBoolSphSpring, enableSpring)
}

func (j Joint) SphericalIsSpringEnabled() (bool, error) {
	return j.getBool(SphericalJoint, jopBoolSphSpring, false)
}

func (j Joint) SphericalSpringHertz() (float32, error) {
	return j.getF32(SphericalJoint, jopF32SphHertz, false)
}

func (j Joint) SphericalSetSpringHertz(hertz float32) error {
	return j.setF32(SphericalJoint, jopF32SphHertz, hertz, validateJointHertz)
}

func (j Joint) SphericalSpringDampingRatio() (float32, error) {
	return j.getF32(SphericalJoint, jopF32SphDamping, false)
}

func (j Joint) SphericalSetSpringDampingRatio(dampingRatio float32) error {
	return j.setF32(SphericalJoint, jopF32SphDamping, dampingRatio, validateJointDamping)
}

func (j Joint) SphericalTargetRotation() (Quat, error) {
	if !j.checkWorldLive() {
		return Quat{}, ErrInvalidJoint
	}
	q, st := backendJointGetQuat(j.packed(), int32(SphericalJoint), jopQuatSphTargetRot)
	return q, mapJointStatus(st)
}

func (j Joint) SphericalSetTargetRotation(targetRotation Quat) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	if err := isValidQuat(targetRotation); err != nil {
		return err
	}
	return mapJointStatus(backendJointSetQuat(j.packed(), int32(SphericalJoint), jopQuatSphTargetRot, targetRotation))
}

func (j Joint) SphericalEnableMotor(enableMotor bool) error {
	return j.setBool(SphericalJoint, jopBoolSphMotor, enableMotor)
}

func (j Joint) SphericalIsMotorEnabled() (bool, error) {
	return j.getBool(SphericalJoint, jopBoolSphMotor, false)
}

func (j Joint) SphericalMotorVelocity() (Vec3, error) {
	return j.getVec3(SphericalJoint, jopVec3SphMotorVel)
}

func (j Joint) SphericalSetMotorVelocity(motorVelocity Vec3) error {
	return j.setVec3(SphericalJoint, jopVec3SphMotorVel, motorVelocity, validateAngularVelocity)
}

func (j Joint) SphericalMotorTorque() (Vec3, error) {
	return j.getVec3(SphericalJoint, jopVec3SphMotorTorque)
}

func (j Joint) SphericalMaxMotorTorque() (float32, error) {
	return j.getF32(SphericalJoint, jopF32SphMaxMotorTorque, false)
}

func (j Joint) SphericalSetMaxMotorTorque(torque float32) error {
	return j.setF32(SphericalJoint, jopF32SphMaxMotorTorque, torque, validateNonNegThreshold)
}

// ---------------------------------------------------------------------------
// 7. WeldJoint Type-Specific Methods (b3WeldJoint_*)
// ---------------------------------------------------------------------------

func (j Joint) WeldLinearHertz() (float32, error) {
	return j.getF32(WeldJoint, jopF32WeldLinHertz, false)
}

func (j Joint) WeldSetLinearHertz(hertz float32) error {
	return j.setF32(WeldJoint, jopF32WeldLinHertz, hertz, validateJointHertz)
}

func (j Joint) WeldLinearDampingRatio() (float32, error) {
	return j.getF32(WeldJoint, jopF32WeldLinDamping, false)
}

func (j Joint) WeldSetLinearDampingRatio(dampingRatio float32) error {
	return j.setF32(WeldJoint, jopF32WeldLinDamping, dampingRatio, validateJointDamping)
}

func (j Joint) WeldAngularHertz() (float32, error) {
	return j.getF32(WeldJoint, jopF32WeldAngHertz, false)
}

func (j Joint) WeldSetAngularHertz(hertz float32) error {
	return j.setF32(WeldJoint, jopF32WeldAngHertz, hertz, validateJointHertz)
}

func (j Joint) WeldAngularDampingRatio() (float32, error) {
	return j.getF32(WeldJoint, jopF32WeldAngDamping, false)
}

func (j Joint) WeldSetAngularDampingRatio(dampingRatio float32) error {
	return j.setF32(WeldJoint, jopF32WeldAngDamping, dampingRatio, validateJointDamping)
}

// ---------------------------------------------------------------------------
// 8. WheelJoint Type-Specific Methods (b3WheelJoint_*)
// ---------------------------------------------------------------------------

func (j Joint) WheelEnableSuspension(flag bool) error {
	return j.setBool(WheelJoint, jopBoolWheelSuspension, flag)
}

func (j Joint) WheelIsSuspensionEnabled() (bool, error) {
	return j.getBool(WheelJoint, jopBoolWheelSuspension, false)
}

func (j Joint) WheelSuspensionHertz() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSuspHertz, false)
}

func (j Joint) WheelSetSuspensionHertz(hertz float32) error {
	return j.setF32(WheelJoint, jopF32WheelSuspHertz, hertz, validateJointHertz)
}

func (j Joint) WheelSuspensionDampingRatio() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSuspDamping, false)
}

func (j Joint) WheelSetSuspensionDampingRatio(dampingRatio float32) error {
	return j.setF32(WheelJoint, jopF32WheelSuspDamping, dampingRatio, validateJointDamping)
}

func (j Joint) WheelEnableSuspensionLimit(flag bool) error {
	return j.setBool(WheelJoint, jopBoolWheelSuspensionLimit, flag)
}

func (j Joint) WheelIsSuspensionLimitEnabled() (bool, error) {
	return j.getBool(WheelJoint, jopBoolWheelSuspensionLimit, false)
}

func (j Joint) WheelLowerSuspensionLimit() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelLowerSusp, false)
}

func (j Joint) WheelUpperSuspensionLimit() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelUpperSusp, false)
}

func (j Joint) WheelSetSuspensionLimits(lower, upper float32) error {
	return j.setLimits(WheelJoint, jopF32x2WheelSuspLimits, lower, upper, effectiveHugeCoord())
}

func (j Joint) WheelEnableSpinMotor(flag bool) error {
	return j.setBool(WheelJoint, jopBoolWheelSpinMotor, flag)
}

func (j Joint) WheelIsSpinMotorEnabled() (bool, error) {
	return j.getBool(WheelJoint, jopBoolWheelSpinMotor, false)
}

func (j Joint) WheelSpinMotorSpeed() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSpinMotorSpeed, false)
}

func (j Joint) WheelSetSpinMotorSpeed(speed float32) error {
	return j.setF32(WheelJoint, jopF32WheelSpinMotorSpeed, speed, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		if math.Abs(float64(v)) > maxSafeAngularSpeed {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) WheelMaxSpinTorque() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelMaxSpinTorque, false)
}

func (j Joint) WheelSetMaxSpinTorque(torque float32) error {
	return j.setF32(WheelJoint, jopF32WheelMaxSpinTorque, torque, validateNonNegThreshold)
}

func (j Joint) WheelSpinSpeed() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSpinSpeed, false)
}

func (j Joint) WheelSpinTorque() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSpinTorque, false)
}

func (j Joint) WheelEnableSteering(flag bool) error {
	return j.setBool(WheelJoint, jopBoolWheelSteering, flag)
}

func (j Joint) WheelIsSteeringEnabled() (bool, error) {
	return j.getBool(WheelJoint, jopBoolWheelSteering, false)
}

func (j Joint) WheelSteeringHertz() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSteerHertz, false)
}

func (j Joint) WheelSetSteeringHertz(hertz float32) error {
	return j.setF32(WheelJoint, jopF32WheelSteerHertz, hertz, validateJointHertz)
}

func (j Joint) WheelSteeringDampingRatio() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSteerDamping, false)
}

func (j Joint) WheelSetSteeringDampingRatio(dampingRatio float32) error {
	return j.setF32(WheelJoint, jopF32WheelSteerDamping, dampingRatio, validateJointDamping)
}

func (j Joint) WheelMaxSteeringTorque() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelMaxSteerTorque, false)
}

func (j Joint) WheelSetMaxSteeringTorque(torque float32) error {
	return j.setF32(WheelJoint, jopF32WheelMaxSteerTorque, torque, validateNonNegThreshold)
}

func (j Joint) WheelEnableSteeringLimit(flag bool) error {
	return j.setBool(WheelJoint, jopBoolWheelSteeringLimit, flag)
}

func (j Joint) WheelIsSteeringLimitEnabled() (bool, error) {
	return j.getBool(WheelJoint, jopBoolWheelSteeringLimit, false)
}

func (j Joint) WheelLowerSteeringLimit() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelLowerSteer, false)
}

func (j Joint) WheelUpperSteeringLimit() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelUpperSteer, false)
}

func (j Joint) WheelSetSteeringLimits(lowerRadians, upperRadians float32) error {
	return j.setLimits(WheelJoint, jopF32x2WheelSteerLimits, lowerRadians, upperRadians, 1.0e6)
}

func (j Joint) WheelTargetSteeringAngle() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelTargetSteer, false)
}

func (j Joint) WheelSetTargetSteeringAngle(radians float32) error {
	return j.setF32(WheelJoint, jopF32WheelTargetSteer, radians, func(v float32) error {
		if !isFinite32(v) {
			return ErrNonFinite
		}
		if math.Abs(float64(v)) > 1.0e6 {
			return ErrInvalidConfig
		}
		return nil
	})
}

func (j Joint) WheelSteeringAngle() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSteerAngle, false)
}

func (j Joint) WheelSteeringTorque() (float32, error) {
	return j.getF32(WheelJoint, jopF32WheelSteerTorque, false)
}

// ---------------------------------------------------------------------------
// 9. MotionLockJoint Type-Specific Methods (b3MotionLockJoint_*)
// ---------------------------------------------------------------------------

// motionLockLinearOp maps a joint frame A axis (0 = X, 1 = Y, 2 = Z) to its bridge property code.
func motionLockLinearOp(axis int) (int32, bool) {
	switch axis {
	case 0:
		return jopBoolMotionLockLinearX, true
	case 1:
		return jopBoolMotionLockLinearY, true
	case 2:
		return jopBoolMotionLockLinearZ, true
	default:
		return 0, false
	}
}

// MotionLockEnableLinearLock locks or releases relative translation along one axis of the joint
// frame on BodyA (axis 0 = X, 1 = Y, 2 = Z; mirrors b3MotionLockJoint_EnableLinearLock).
// An axis outside [0, 2] returns ErrInvalidConfig.
func (j Joint) MotionLockEnableLinearLock(axis int, flag bool) error {
	op, ok := motionLockLinearOp(axis)
	if !ok {
		return ErrInvalidConfig
	}
	return j.setBool(MotionLockJoint, op, flag)
}

// MotionLockIsLinearLockEnabled reports whether relative translation along one axis of the joint
// frame on BodyA is locked (axis 0 = X, 1 = Y, 2 = Z; mirrors b3MotionLockJoint_IsLinearLockEnabled).
// An axis outside [0, 2] returns ErrInvalidConfig.
func (j Joint) MotionLockIsLinearLockEnabled(axis int) (bool, error) {
	op, ok := motionLockLinearOp(axis)
	if !ok {
		return false, ErrInvalidConfig
	}
	return j.getBool(MotionLockJoint, op, false)
}

// MotionLockEnableAngularLock locks or releases relative rotation about the X and Y axes of the
// joint frame on BodyA, leaving rotation about its Z axis free (mirrors b3MotionLockJoint_EnableAngularLock).
func (j Joint) MotionLockEnableAngularLock(flag bool) error {
	return j.setBool(MotionLockJoint, jopBoolMotionLockAngularXY, flag)
}

// MotionLockIsAngularLockEnabled reports whether relative rotation about the X and Y axes of the
// joint frame on BodyA is locked (mirrors b3MotionLockJoint_IsAngularLockEnabled).
func (j Joint) MotionLockIsAngularLockEnabled() (bool, error) {
	return j.getBool(MotionLockJoint, jopBoolMotionLockAngularXY, false)
}

// ---------------------------------------------------------------------------
// 10. MoverJoint Type-Specific Methods (b3MoverJoint_*)
// ---------------------------------------------------------------------------

// MoverLinearVelocity returns the world-space velocity of BodyB relative to BodyA that j drives
// toward (mirrors b3MoverJoint_GetLinearVelocity).
func (j Joint) MoverLinearVelocity() (Vec3, error) {
	return j.getVec3(MoverJoint, jopVec3MoverLinVel)
}

// MoverSetLinearVelocity sets the world-space velocity of BodyB relative to BodyA that j drives
// toward. Only its components along the X and Z axes of the joint frame on BodyB are driven
// (mirrors b3MoverJoint_SetLinearVelocity). It does not wake the bodies; call Joint.WakeBodies if needed.
func (j Joint) MoverSetLinearVelocity(velocity Vec3) error {
	return j.setVec3(MoverJoint, jopVec3MoverLinVel, velocity, validateLinearVelocity)
}

// MoverMaxVelocityForce returns the largest force, in newtons, j may use to reach its velocity
// (mirrors b3MoverJoint_GetMaxVelocityForce).
func (j Joint) MoverMaxVelocityForce() (float32, error) {
	return j.getF32(MoverJoint, jopF32MoverMaxVelForce, false)
}

// MoverSetMaxVelocityForce sets the largest force, in newtons, j may use to reach its velocity
// (mirrors b3MoverJoint_SetMaxVelocityForce).
func (j Joint) MoverSetMaxVelocityForce(maxForce float32) error {
	return j.setF32(MoverJoint, jopF32MoverMaxVelForce, maxForce, validateNonNegThreshold)
}

// ---------------------------------------------------------------------------
// 11. PogoJoint Type-Specific Methods (b3PogoJoint_*)
// ---------------------------------------------------------------------------

// PogoRestLength returns j's spring rest length (mirrors b3PogoJoint_GetRestLength).
func (j Joint) PogoRestLength() (float32, error) {
	return j.getF32(PogoJoint, jopF32PogoRestLength, false)
}

// PogoSetRestLength sets j's spring rest length (mirrors b3PogoJoint_SetRestLength).
func (j Joint) PogoSetRestLength(length float32) error {
	return j.setF32(PogoJoint, jopF32PogoRestLength, length, validateJointLength)
}

// PogoSpringHertz returns j's spring stiffness in cycles per second (mirrors b3PogoJoint_GetSpringHertz).
func (j Joint) PogoSpringHertz() (float32, error) {
	return j.getF32(PogoJoint, jopF32PogoHertz, false)
}

// PogoSetSpringHertz sets j's spring stiffness in cycles per second; zero disables the spring
// (mirrors b3PogoJoint_SetSpringHertz).
func (j Joint) PogoSetSpringHertz(hertz float32) error {
	return j.setF32(PogoJoint, jopF32PogoHertz, hertz, validateJointHertz)
}

// PogoSpringDampingRatio returns j's spring damping ratio (mirrors b3PogoJoint_GetSpringDampingRatio).
func (j Joint) PogoSpringDampingRatio() (float32, error) {
	return j.getF32(PogoJoint, jopF32PogoDamping, false)
}

// PogoSetSpringDampingRatio sets j's spring damping ratio (mirrors b3PogoJoint_SetSpringDampingRatio).
func (j Joint) PogoSetSpringDampingRatio(dampingRatio float32) error {
	return j.setF32(PogoJoint, jopF32PogoDamping, dampingRatio, validateJointDamping)
}

// PogoMaxTensionForce returns the largest force, in newtons, with which j may pull BodyB toward the
// ground (mirrors b3PogoJoint_GetMaxTensionForce).
func (j Joint) PogoMaxTensionForce() (float32, error) {
	return j.getF32(PogoJoint, jopF32PogoMaxTension, false)
}

// PogoSetMaxTensionForce sets the largest force, in newtons, with which j may pull BodyB toward the
// ground. Zero stops the pogo from pulling down, for example while jumping
// (mirrors b3PogoJoint_SetMaxTensionForce).
func (j Joint) PogoSetMaxTensionForce(force float32) error {
	return j.setF32(PogoJoint, jopF32PogoMaxTension, force, validateNonNegThreshold)
}

// PogoMaxCompressionForce returns the largest force, in newtons, with which j may push BodyB away
// from the ground (mirrors b3PogoJoint_GetMaxCompressionForce).
func (j Joint) PogoMaxCompressionForce() (float32, error) {
	return j.getF32(PogoJoint, jopF32PogoMaxCompression, false)
}

// PogoSetMaxCompressionForce sets the largest force, in newtons, with which j may push BodyB away
// from the ground (mirrors b3PogoJoint_SetMaxCompressionForce).
func (j Joint) PogoSetMaxCompressionForce(force float32) error {
	return j.setF32(PogoJoint, jopF32PogoMaxCompression, force, validateNonNegThreshold)
}

// PogoNormal returns j's contact normal in world space (mirrors b3PogoJoint_GetNormal).
func (j Joint) PogoNormal() (Vec3, error) {
	return j.getVec3(PogoJoint, jopVec3PogoNormal)
}

// PogoSetNormal sets j's contact normal in world space. normal must be unit length, otherwise
// ErrInvalidConfig is returned (mirrors b3PogoJoint_SetNormal). To move the contact point as well,
// use Joint.SetLocalFrameA.
func (j Joint) PogoSetNormal(normal Vec3) error {
	return j.setVec3(PogoJoint, jopVec3PogoNormal, normal, validateJointUnitVector)
}

// PogoCurrentLength returns the current distance from the contact point on BodyA to the attachment
// point on BodyB, measured along the pogo axis (mirrors b3PogoJoint_GetCurrentLength).
func (j Joint) PogoCurrentLength() (float32, error) {
	return j.getF32(PogoJoint, jopF32PogoCurrentLength, true)
}

// PogoCurrentSpeed returns the spring's internal velocity from the most recent World.Step. Feed it
// into PogoJointDef.Velocity when recreating the joint (mirrors b3PogoJoint_GetCurrentSpeed).
func (j Joint) PogoCurrentSpeed() (float32, error) {
	return j.getF32(PogoJoint, jopF32PogoCurrentSpeed, false)
}

// PogoImpulse returns j's accumulated impulse along its normal from the most recent World.Step;
// positive pushes BodyB away from the ground. Feed it into PogoJointDef.Impulse when recreating the
// joint (mirrors b3PogoJoint_GetImpulse).
func (j Joint) PogoImpulse() (float32, error) {
	return j.getF32(PogoJoint, jopF32PogoImpulse, false)
}

// ---------------------------------------------------------------------------
// 12. TireJoint Type-Specific Methods (b3TireJoint_*)
// ---------------------------------------------------------------------------

// TireSetContact updates the ground contact under the wheel: localPointA is the contact point in
// BodyA's local space and normal is the unit contact normal in world space. Call it each step with
// the result of the wheel cast while the wheel stays on the same ground body
// (mirrors b3TireJoint_SetContact). A normal that is not unit length returns ErrInvalidConfig.
func (j Joint) TireSetContact(localPointA, normal Vec3) error {
	if !j.checkWorldLive() {
		return ErrInvalidJoint
	}
	if isWorldMutationLocked(j.world0) {
		return ErrWorldLocked
	}
	if !isFiniteVec3(localPointA) {
		return ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(localPointA.X)) > limit || math.Abs(float64(localPointA.Y)) > limit || math.Abs(float64(localPointA.Z)) > limit {
		return ErrInvalidConfig
	}
	if err := validateJointUnitVector(normal); err != nil {
		return err
	}
	return mapJointStatus(backendJointTireSetContact(j.packed(), localPointA, normal))
}

// TireNormal returns j's contact normal in world space (mirrors b3TireJoint_GetNormal). The normal
// is stored relative to BodyA, so it turns with that body.
func (j Joint) TireNormal() (Vec3, error) {
	if !j.checkWorldLive() {
		return Vec3{}, ErrInvalidJoint
	}
	if isWorldStepLocked(j.world0) {
		return Vec3{}, ErrWorldLocked
	}
	return j.getVec3(TireJoint, jopVec3TireNormal)
}

// TireSetBrakeForce sets j's brake force in newtons (mirrors b3TireJoint_SetBrakeForce).
func (j Joint) TireSetBrakeForce(force float32) error {
	return j.setF32(TireJoint, jopF32TireBrakeForce, force, validateNonNegThreshold)
}

// TireBrakeForce returns j's brake force in newtons (mirrors b3TireJoint_GetBrakeForce).
func (j Joint) TireBrakeForce() (float32, error) {
	return j.getF32(TireJoint, jopF32TireBrakeForce, false)
}

// TireSuspensionLength returns how far the hub currently hangs below the wheel mount along the
// suspension axis: zero at full compression and larger as the suspension extends. It is computed
// from the current body transforms and is not clamped to MaxSuspensionLength
// (mirrors b3TireJoint_GetSuspensionLength).
func (j Joint) TireSuspensionLength() (float32, error) {
	return j.getF32(TireJoint, jopF32TireSuspLength, true)
}

// TireNormalForce returns the suspension plus bump-stop force along the contact normal from the most
// recent World.Step, in newtons (mirrors b3TireJoint_GetNormalForce).
func (j Joint) TireNormalForce() (float32, error) {
	return j.getF32(TireJoint, jopF32TireNormalForce, false)
}

// TireLateralForce returns the friction force along the axle from the most recent World.Step, in
// newtons (mirrors b3TireJoint_GetLateralForce).
func (j Joint) TireLateralForce() (float32, error) {
	return j.getF32(TireJoint, jopF32TireLateralForce, false)
}

// TireRollingForce returns the friction force along the rolling direction from the most recent
// World.Step, in newtons (mirrors b3TireJoint_GetRollingForce).
func (j Joint) TireRollingForce() (float32, error) {
	return j.getF32(TireJoint, jopF32TireRollingForce, false)
}

// TireIsSaturated reports whether the tire's friction reached the edge of its friction ellipse in
// the most recent World.Step, which means the tire is sliding (mirrors b3TireJoint_IsSaturated).
func (j Joint) TireIsSaturated() (bool, error) {
	return j.getBool(TireJoint, jopBoolTireSaturated, false)
}

// TireSuspensionImpulse returns the accumulated suspension impulse. Feed it into
// TireJointDef.SuspensionImpulse when recreating the joint (mirrors b3TireJoint_GetSuspensionImpulse).
func (j Joint) TireSuspensionImpulse() (float32, error) {
	return j.getF32(TireJoint, jopF32TireSuspImpulse, false)
}

// TireStopImpulse returns the accumulated bump-stop impulse. Feed it into TireJointDef.StopImpulse
// when recreating the joint (mirrors b3TireJoint_GetStopImpulse).
func (j Joint) TireStopImpulse() (float32, error) {
	return j.getF32(TireJoint, jopF32TireStopImpulse, false)
}

// TireLateralImpulse returns the accumulated lateral friction impulse. Feed it into
// TireJointDef.LateralImpulse when recreating the joint (mirrors b3TireJoint_GetLateralImpulse).
func (j Joint) TireLateralImpulse() (float32, error) {
	return j.getF32(TireJoint, jopF32TireLateralImpulse, false)
}

// TireRollingImpulse returns the accumulated rolling friction impulse. Feed it into
// TireJointDef.RollingImpulse when recreating the joint (mirrors b3TireJoint_GetRollingImpulse).
func (j Joint) TireRollingImpulse() (float32, error) {
	return j.getF32(TireJoint, jopF32TireRollingImpulse, false)
}

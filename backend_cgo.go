//go:build cgo && !js

package box3d

import (
	"unsafe"

	"nimbleterminal.dev/box3d-go/internal/box3dc"
)

// Compile-time assertions that Body and Transform match box3dc's flat C ABI structs
// field-for-field so batched reads require zero copies and zero allocations.
var (
	_ [unsafe.Sizeof(Body{}) - unsafe.Sizeof(box3dc.BodyHandle{})]byte
	_ [unsafe.Sizeof(box3dc.BodyHandle{}) - unsafe.Sizeof(Body{})]byte
	_ [unsafe.Offsetof(Body{}.index1) - unsafe.Offsetof(box3dc.BodyHandle{}.Index1)]byte
	_ [unsafe.Offsetof(Body{}.world0) - unsafe.Offsetof(box3dc.BodyHandle{}.World0)]byte
	_ [unsafe.Offsetof(Body{}.generation) - unsafe.Offsetof(box3dc.BodyHandle{}.Generation)]byte
	_ [unsafe.Offsetof(Body{}.worldGen) - unsafe.Offsetof(box3dc.BodyHandle{}.WorldGen)]byte
	_ [unsafe.Offsetof(Body{}.pad) - unsafe.Offsetof(box3dc.BodyHandle{}.Pad)]byte

	_ [unsafe.Sizeof(Transform{}) - unsafe.Sizeof(box3dc.Transform{})]byte
	_ [unsafe.Sizeof(box3dc.Transform{}) - unsafe.Sizeof(Transform{})]byte
	_ [unsafe.Offsetof(Transform{}.P) - unsafe.Offsetof(box3dc.Transform{}.PX)]byte
	_ [unsafe.Offsetof(Transform{}.Q) - unsafe.Offsetof(box3dc.Transform{}.QX)]byte

	_ [unsafe.Sizeof(Vec3{}) - unsafe.Sizeof(box3dc.Vec3{})]byte
	_ [unsafe.Sizeof(box3dc.Vec3{}) - unsafe.Sizeof(Vec3{})]byte
	_ [unsafe.Offsetof(Vec3{}.X) - unsafe.Offsetof(box3dc.Vec3{}.X)]byte
	_ [unsafe.Offsetof(Vec3{}.Y) - unsafe.Offsetof(box3dc.Vec3{}.Y)]byte
	_ [unsafe.Offsetof(Vec3{}.Z) - unsafe.Offsetof(box3dc.Vec3{}.Z)]byte

	_ [unsafe.Sizeof(Shape{}) - unsafe.Sizeof(box3dc.ShapeHandle{})]byte
	_ [unsafe.Sizeof(box3dc.ShapeHandle{}) - unsafe.Sizeof(Shape{})]byte
	_ [unsafe.Offsetof(Shape{}.index1) - unsafe.Offsetof(box3dc.ShapeHandle{}.Index1)]byte
	_ [unsafe.Offsetof(Shape{}.world0) - unsafe.Offsetof(box3dc.ShapeHandle{}.World0)]byte
	_ [unsafe.Offsetof(Shape{}.generation) - unsafe.Offsetof(box3dc.ShapeHandle{}.Generation)]byte
	_ [unsafe.Offsetof(Shape{}.worldGen) - unsafe.Offsetof(box3dc.ShapeHandle{}.WorldGen)]byte

	_ [unsafe.Sizeof(Contact{}) - unsafe.Sizeof(box3dc.ContactHandle{})]byte
	_ [unsafe.Sizeof(box3dc.ContactHandle{}) - unsafe.Sizeof(Contact{})]byte
	_ [unsafe.Offsetof(Contact{}.index1) - unsafe.Offsetof(box3dc.ContactHandle{}.Index1)]byte
	_ [unsafe.Offsetof(Contact{}.world0) - unsafe.Offsetof(box3dc.ContactHandle{}.World0)]byte
	_ [unsafe.Offsetof(Contact{}.worldGen) - unsafe.Offsetof(box3dc.ContactHandle{}.WorldGen)]byte
	_ [unsafe.Offsetof(Contact{}.generation) - unsafe.Offsetof(box3dc.ContactHandle{}.Generation)]byte

	_ [unsafe.Sizeof(BodyMoveEvent{}) - unsafe.Sizeof(box3dc.BodyMoveEvent{})]byte
	_ [unsafe.Sizeof(box3dc.BodyMoveEvent{}) - unsafe.Sizeof(BodyMoveEvent{})]byte
	_ [unsafe.Offsetof(BodyMoveEvent{}.Transform) - unsafe.Offsetof(box3dc.BodyMoveEvent{}.Transform)]byte
	_ [unsafe.Offsetof(BodyMoveEvent{}.Body) - unsafe.Offsetof(box3dc.BodyMoveEvent{}.Body)]byte
	_ [unsafe.Offsetof(BodyMoveEvent{}.FellAsleep) - unsafe.Offsetof(box3dc.BodyMoveEvent{}.FellAsleep)]byte

	_ [unsafe.Sizeof(SensorBeginTouchEvent{}) - unsafe.Sizeof(box3dc.SensorTouchEvent{})]byte
	_ [unsafe.Sizeof(box3dc.SensorTouchEvent{}) - unsafe.Sizeof(SensorBeginTouchEvent{})]byte
	_ [unsafe.Offsetof(SensorBeginTouchEvent{}.VisitorShape) - unsafe.Offsetof(box3dc.SensorTouchEvent{}.VisitorShape)]byte

	_ [unsafe.Sizeof(SensorEndTouchEvent{}) - unsafe.Sizeof(box3dc.SensorTouchEvent{})]byte
	_ [unsafe.Sizeof(box3dc.SensorTouchEvent{}) - unsafe.Sizeof(SensorEndTouchEvent{})]byte

	_ [unsafe.Sizeof(ContactBeginTouchEvent{}) - unsafe.Sizeof(box3dc.ContactTouchEvent{})]byte
	_ [unsafe.Sizeof(box3dc.ContactTouchEvent{}) - unsafe.Sizeof(ContactBeginTouchEvent{})]byte
	_ [unsafe.Offsetof(ContactBeginTouchEvent{}.Contact) - unsafe.Offsetof(box3dc.ContactTouchEvent{}.Contact)]byte

	_ [unsafe.Sizeof(ContactEndTouchEvent{}) - unsafe.Sizeof(box3dc.ContactTouchEvent{})]byte
	_ [unsafe.Sizeof(box3dc.ContactTouchEvent{}) - unsafe.Sizeof(ContactEndTouchEvent{})]byte

	_ [unsafe.Sizeof(ContactHitEvent{}) - unsafe.Sizeof(box3dc.ContactHitEvent{})]byte
	_ [unsafe.Sizeof(box3dc.ContactHitEvent{}) - unsafe.Sizeof(ContactHitEvent{})]byte
	_ [unsafe.Offsetof(ContactHitEvent{}.Contact) - unsafe.Offsetof(box3dc.ContactHitEvent{}.Contact)]byte
	_ [unsafe.Offsetof(ContactHitEvent{}.Point) - unsafe.Offsetof(box3dc.ContactHitEvent{}.PointX)]byte
	_ [unsafe.Offsetof(ContactHitEvent{}.Normal) - unsafe.Offsetof(box3dc.ContactHitEvent{}.NormalX)]byte
	_ [unsafe.Offsetof(ContactHitEvent{}.ApproachSpeed) - unsafe.Offsetof(box3dc.ContactHitEvent{}.ApproachSpeed)]byte
	_ [unsafe.Offsetof(ContactHitEvent{}.LinearVelocityA) - unsafe.Offsetof(box3dc.ContactHitEvent{}.LinVelAX)]byte
	_ [unsafe.Offsetof(ContactHitEvent{}.AngularVelocityB) - unsafe.Offsetof(box3dc.ContactHitEvent{}.AngVelBX)]byte
	_ [unsafe.Offsetof(ContactHitEvent{}.UserMaterialIDA) - unsafe.Offsetof(box3dc.ContactHitEvent{}.UserMaterialIDA)]byte
	_ [unsafe.Offsetof(ContactHitEvent{}.UserMaterialIDB) - unsafe.Offsetof(box3dc.ContactHitEvent{}.UserMaterialIDB)]byte

	_ [unsafe.Sizeof(ManifoldPoint{}) - unsafe.Sizeof(box3dc.ManifoldPoint{})]byte
	_ [unsafe.Sizeof(box3dc.ManifoldPoint{}) - unsafe.Sizeof(ManifoldPoint{})]byte
	_ [unsafe.Offsetof(ManifoldPoint{}.Persisted) - unsafe.Offsetof(box3dc.ManifoldPoint{}.Persisted)]byte

	_ [unsafe.Sizeof(Manifold{}) - unsafe.Sizeof(box3dc.Manifold{})]byte
	_ [unsafe.Sizeof(box3dc.Manifold{}) - unsafe.Sizeof(Manifold{})]byte
	_ [unsafe.Offsetof(Manifold{}.Normal) - unsafe.Offsetof(box3dc.Manifold{}.Normal)]byte
	_ [unsafe.Offsetof(Manifold{}.PointCount) - unsafe.Offsetof(box3dc.Manifold{}.PointCount)]byte
)

func backendHullFreeAt(slot int32)        { box3dc.HullFreeAt(slot) }
func backendMeshFreeAt(slot int32)        { box3dc.MeshFreeAt(slot) }
func backendHeightFieldFreeAt(slot int32) { box3dc.HeightFieldFreeAt(slot) }

// GetVersion returns the semantic version of the vendored Box3D library.
func GetVersion() Version {
	maj, min, rev := box3dc.Version()
	return Version{Major: maj, Minor: min, Revision: rev}
}

// IsDoublePrecision reports whether Box3D was compiled in large-world
// BOX3D_DOUBLE_PRECISION mode.
func IsDoublePrecision() bool {
	return box3dc.IsDoublePrecision()
}

// AllocatedByteCount returns the current number of live heap bytes allocated by
// the underlying Box3D C engine (b3GetByteCount).
func AllocatedByteCount() int {
	return box3dc.ByteCount()
}

// NewWorld creates a new Box3D simulation world from def (initialized via DefaultWorldDef).
func NewWorld(def WorldDef) (World, error) {
	if err := validateWorldDef(def); err != nil {
		return World{}, err
	}
	workers := uint32(1)
	if def.WorkerCount > 1 {
		workers = uint32(def.WorkerCount)
	}
	worldMu.Lock()
	defer worldMu.Unlock()

	expectedW0 := peekFreeWorld0Locked()
	if expectedW0 < 0 {
		return World{}, ErrWorldLimitReached
	}
	cdef := box3dc.WorldDef{
		GravityX:                     def.Gravity.X,
		GravityY:                     def.Gravity.Y,
		GravityZ:                     def.Gravity.Z,
		RestitutionThreshold:         def.RestitutionThreshold,
		HitEventThreshold:            def.HitEventThreshold,
		ContactHertz:                 def.ContactHertz,
		ContactDampingRatio:          def.ContactDampingRatio,
		ContactSpeed:                 def.ContactSpeed,
		MaximumLinearSpeed:           def.MaximumLinearSpeed,
		IsotropicInertiaTolerance:    def.IsotropicInertiaTolerance,
		RestitutionIterations:        int32(def.RestitutionIterations),
		EnableRestitutionPropagation: def.EnableRestitutionPropagation,
		WorkerCount:                  workers,
		ExpectedWorld0:               expectedW0,
		StaticShapeCap:               int32(def.Capacity.StaticShapeCount),
		DynamicShapeCap:              int32(def.Capacity.DynamicShapeCount),
		StaticBodyCap:                int32(def.Capacity.StaticBodyCount),
		DynamicBodyCap:               int32(def.Capacity.DynamicBodyCount),
		ContactCap:                   int32(def.Capacity.ContactCount),
		EnableSleep:                  def.EnableSleep,
		EnableContinuous:             def.EnableContinuous,
		HasFrictionCallback:          def.FrictionCallback != nil,
		HasRestitutionCallback:       def.RestitutionCallback != nil,
		HasTaskCallbacks:             def.EnqueueTask != nil,
		HasDebugShapeCallbacks:       def.CreateDebugShape != nil || def.DestroyDebugShape != nil,
	}

	packed := box3dc.CreateWorld(cdef)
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
// Calling Destroy on a zero, invalid, or already-destroyed World returns ErrInvalidWorld.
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
	box3dc.DestroyWorld(w.Store())
	detachWorldRecordingOnDestroy(w0)
	unregisterLiveWorld(w)
	clearWorldStateOnDestroy(w0)
	releaseShapeAssetsOnWorldDestroy(w0)
	return nil
}

// Step advances the simulation by dt seconds using substeps solver sub-iterations
// (typically dt = 1.0/60.0, substeps = 4).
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
	if !box3dc.WorldStep(w.Store(), dt, int32(substeps)) {
		return ErrInvalidWorld
	}
	return nil
}

// Gravity returns the world's gravity vector in m/s^2.
func (w World) Gravity() (Vec3, error) {
	if !isWorldLive(w) {
		return Vec3{}, ErrInvalidWorld
	}
	gx, gy, gz, ok := box3dc.WorldGetGravity(w.Store())
	if !ok {
		return Vec3{}, ErrInvalidWorld
	}
	return Vec3{X: gx, Y: gy, Z: gz}, nil
}

// SetGravity updates the world's gravity vector in m/s^2.
func (w World) SetGravity(gravity Vec3) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if err := validateGravity(gravity); err != nil {
		return err
	}
	if !box3dc.WorldSetGravity(w.Store(), gravity.X, gravity.Y, gravity.Z) {
		return ErrInvalidWorld
	}
	return nil
}

// AwakeBodyCount returns the number of currently awake bodies in w.
func (w World) AwakeBodyCount() (int, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	n, ok := box3dc.WorldGetAwakeBodyCount(w.Store())
	if !ok {
		return 0, ErrInvalidWorld
	}
	return n, nil
}

// Transforms reads the world-space Transform of every body in bodies into
// out[:len(bodies)] using a single CGo call and zero heap allocations.
//
// Every handle in bodies must be a valid Body belonging to w; if any handle is
// invalid, destroyed, or from another world, Transforms returns ErrInvalidBody
// without modifying out.
func (w World) Transforms(bodies []Body, out []Transform) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if len(out) < len(bodies) {
		return ErrBufferTooSmall
	}
	if len(bodies) == 0 {
		return nil
	}
	rawBodies := unsafe.Slice((*box3dc.BodyHandle)(unsafe.Pointer(&bodies[0])), len(bodies))
	rawOut := unsafe.Slice((*box3dc.Transform)(unsafe.Pointer(&out[0])), len(bodies))
	if badIdx := box3dc.WorldGetTransforms(w.Store(), rawBodies, rawOut); badIdx >= 0 {
		return ErrInvalidBody
	}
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
	res, ok := box3dc.WorldCastRayClosest(
		w.Store(),
		origin.X, origin.Y, origin.Z,
		translation.X, translation.Y, translation.Z,
		filter.CategoryBits, filter.MaskBits,
	)
	if !ok {
		return RayResult{}, ErrInvalidWorld
	}
	if !res.Hit {
		return RayResult{
			Hit:        false,
			NodeVisits: res.NodeVisits,
			LeafVisits: res.LeafVisits,
		}, nil
	}
	packedShape := (uint64(uint32(res.ShapeIndex1)) << 32) | (uint64(res.ShapeWorld0) << 16) | uint64(res.ShapeGeneration)
	return RayResult{
		Hit:            true,
		Shape:          makeShape(packedShape, w.generation),
		Point:          Pos{X: res.PointX, Y: res.PointY, Z: res.PointZ},
		Normal:         Vec3{X: res.NormalX, Y: res.NormalY, Z: res.NormalZ},
		Fraction:       res.Fraction,
		UserMaterialID: res.UserMaterialID,
		TriangleIndex:  res.TriangleIndex,
		ChildIndex:     res.ChildIndex,
		NodeVisits:     res.NodeVisits,
		LeafVisits:     res.LeafVisits,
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
	packed := box3dc.CreateBody(w.Store(), box3dc.BodyDef{
		Type:                   int32(def.Type),
		PosX:                   def.Position.X,
		PosY:                   def.Position.Y,
		PosZ:                   def.Position.Z,
		RotX:                   def.Rotation.X,
		RotY:                   def.Rotation.Y,
		RotZ:                   def.Rotation.Z,
		RotW:                   def.Rotation.W,
		LinVelX:                def.LinearVelocity.X,
		LinVelY:                def.LinearVelocity.Y,
		LinVelZ:                def.LinearVelocity.Z,
		AngVelX:                def.AngularVelocity.X,
		AngVelY:                def.AngularVelocity.Y,
		AngVelZ:                def.AngularVelocity.Z,
		LinearDamping:          def.LinearDamping,
		AngularDamping:         def.AngularDamping,
		GravityScale:           def.GravityScale,
		SleepThreshold:         def.SleepThreshold,
		SafetyFactor:           def.SafetyFactor,
		FixedRotation:          def.FixedRotation,
		EnableSleep:            def.EnableSleep,
		IsAwake:                def.IsAwake,
		IsBullet:               def.IsBullet,
		IsEnabled:              def.IsEnabled,
		AllowFastRotation:      def.AllowFastRotation,
		EnableContactRecycling: def.EnableContactRecycling,
	})
	if packed == 0 {
		return Body{}, ErrInvalidWorld
	}
	b := makeBody(packed, w.generation)
	if def.Name != "" {
		_ = box3dc.BodySetName(packed, def.Name)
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
	return b.checkWorldLive() && box3dc.BodyIsValid(b.packed())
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
	if !box3dc.DestroyBody(packed) {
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
	t, ok := box3dc.BodyGetType(b.packed())
	if !ok {
		return 0, ErrInvalidBody
	}
	return BodyType(t), nil
}

// Transform returns the body's world-space position and orientation.
func (b Body) Transform() (Transform, error) {
	if !b.checkWorldLive() {
		return Transform{}, ErrInvalidBody
	}
	xf, ok := box3dc.BodyGetTransform(b.packed())
	if !ok {
		return Transform{}, ErrInvalidBody
	}
	return Transform{
		P: Pos{X: xf.PX, Y: xf.PY, Z: xf.PZ},
		Q: Quat{X: xf.QX, Y: xf.QY, Z: xf.QZ, W: xf.QW},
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
	if !box3dc.BodySetTransform(b.packed(), position.X, position.Y, position.Z, rotation.X, rotation.Y, rotation.Z, rotation.W) {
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
	if !box3dc.BodySetTargetTransform(
		b.packed(),
		target.P.X, target.P.Y, target.P.Z,
		target.Q.X, target.Q.Y, target.Q.Z, target.Q.W,
		dt, wake,
	) {
		return ErrInvalidBody
	}
	return nil
}

// WorldCenter returns the body's center-of-mass position in world space (b3Body_GetWorldCenter).
func (b Body) WorldCenter() (Pos, error) {
	if !b.checkWorldLive() {
		return Pos{}, ErrInvalidBody
	}
	x, y, z, ok := box3dc.BodyGetWorldCenter(b.packed())
	if !ok {
		return Pos{}, ErrInvalidBody
	}
	return Pos{X: x, Y: y, Z: z}, nil
}

// LinearVelocity returns the linear velocity of the body's center of mass in m/s.
func (b Body) LinearVelocity() (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	vx, vy, vz, ok := box3dc.BodyGetLinearVelocity(b.packed())
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: vx, Y: vy, Z: vz}, nil
}

// SetLinearVelocity sets the linear velocity of the body in m/s.
func (b Body) SetLinearVelocity(v Vec3) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateLinearVelocity(v); err != nil {
		return err
	}
	if !box3dc.BodySetLinearVelocity(b.packed(), v.X, v.Y, v.Z) {
		return ErrInvalidBody
	}
	return nil
}

// AngularVelocity returns the angular velocity of the body in rad/s.
func (b Body) AngularVelocity() (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	wx, wy, wz, ok := box3dc.BodyGetAngularVelocity(b.packed())
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: wx, Y: wy, Z: wz}, nil
}

func mapBodyStatus(status int32) error {
	switch status {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusInvalidConfig:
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
	return mapBodyStatus(box3dc.BodySetAngularVelocity(b.packed(), w.X, w.Y, w.Z))
}

// ApplyForce applies a world-space force (in newtons) at a world-space point.
// If point is not the center of mass, this also generates torque.
func (b Body) ApplyForce(force Vec3, point Pos, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulseAtPoint(force, point); err != nil {
		return err
	}
	return mapBodyStatus(box3dc.BodyApplyForce(b.packed(), force.X, force.Y, force.Z, point.X, point.Y, point.Z, wake))
}

// ApplyForceToCenter applies a world-space force (in newtons) at the body's center of mass.
func (b Body) ApplyForceToCenter(force Vec3, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulse(force); err != nil {
		return err
	}
	return mapBodyStatus(box3dc.BodyApplyForceToCenter(b.packed(), force.X, force.Y, force.Z, wake))
}

// ApplyTorque applies a world-space torque (in N*m) about the center of mass.
func (b Body) ApplyTorque(torque Vec3, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulse(torque); err != nil {
		return err
	}
	return mapBodyStatus(box3dc.BodyApplyTorque(b.packed(), torque.X, torque.Y, torque.Z, wake))
}

// ApplyLinearImpulse applies an immediate world-space impulse (in N*s) at point.
func (b Body) ApplyLinearImpulse(impulse Vec3, point Pos, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulseAtPoint(impulse, point); err != nil {
		return err
	}
	return mapBodyStatus(box3dc.BodyApplyLinearImpulse(b.packed(), impulse.X, impulse.Y, impulse.Z, point.X, point.Y, point.Z, wake))
}

// ApplyLinearImpulseToCenter applies an immediate world-space impulse (in N*s) at the center of mass.
func (b Body) ApplyLinearImpulseToCenter(impulse Vec3, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulse(impulse); err != nil {
		return err
	}
	return mapBodyStatus(box3dc.BodyApplyLinearImpulseToCenter(b.packed(), impulse.X, impulse.Y, impulse.Z, wake))
}

// ApplyAngularImpulse applies an immediate world-space angular impulse (in kg*m^2/s).
func (b Body) ApplyAngularImpulse(impulse Vec3, wake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if err := validateForceOrImpulse(impulse); err != nil {
		return err
	}
	return mapBodyStatus(box3dc.BodyApplyAngularImpulse(b.packed(), impulse.X, impulse.Y, impulse.Z, wake))
}

// IsAwake reports whether the body is currently awake.
func (b Body) IsAwake() (bool, error) {
	if !b.checkWorldLive() {
		return false, ErrInvalidBody
	}
	awake, ok := box3dc.BodyIsAwake(b.packed())
	if !ok {
		return false, ErrInvalidBody
	}
	return awake, nil
}

// SetAwake wakes the body (and its touching island) or puts its island to sleep.
func (b Body) SetAwake(awake bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	if !box3dc.BodySetAwake(b.packed(), awake) {
		return ErrInvalidBody
	}
	return nil
}

// Mass returns the body's total mass in kilograms (0 for static and kinematic bodies).
func (b Body) Mass() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	m, ok := box3dc.BodyGetMass(b.packed())
	if !ok {
		return 0, ErrInvalidBody
	}
	return m, nil
}

// ApplyMassFromShapes recomputes the body's mass, center of mass, and rotational
// inertia from all currently attached shapes (useful after batch-attaching shapes
// with ShapeDef.UpdateBodyMass = false).
func (b Body) ApplyMassFromShapes() error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	switch box3dc.BodyApplyMassFromShapes(b.packed()) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidBody
	}
}

func toCSurfaceMaterial(m SurfaceMaterial) box3dc.SurfaceMaterial {
	return box3dc.SurfaceMaterial{
		Friction:          m.Friction,
		Restitution:       m.Restitution,
		RollingResistance: m.RollingResistance,
		TangentVelX:       m.TangentVelocity.X,
		TangentVelY:       m.TangentVelocity.Y,
		TangentVelZ:       m.TangentVelocity.Z,
		CustomColor:       uint32(m.CustomColor),
		UserMaterialID:    m.UserMaterialID,
	}
}

func toCShapeDef(d ShapeDef) box3dc.ShapeDef {
	var mats []box3dc.SurfaceMaterial
	if len(d.Materials) > 0 {
		mats = make([]box3dc.SurfaceMaterial, len(d.Materials))
		for i, m := range d.Materials {
			mats[i] = toCSurfaceMaterial(m)
		}
	}
	return box3dc.ShapeDef{
		Friction:                 d.Friction,
		Restitution:              d.Restitution,
		RollingResistance:        d.RollingResistance,
		TangentVelX:              d.TangentVelocity.X,
		TangentVelY:              d.TangentVelocity.Y,
		TangentVelZ:              d.TangentVelocity.Z,
		UserMaterialID:           d.UserMaterialID,
		CustomColor:              uint32(d.CustomColor),
		Density:                  d.Density,
		ExplosionScale:           d.ExplosionScale,
		CategoryBits:             d.Filter.CategoryBits,
		MaskBits:                 d.Filter.MaskBits,
		GroupIndex:               d.Filter.GroupIndex,
		IsSensor:                 d.IsSensor,
		EnableSensorEvents:       d.EnableSensorEvents,
		EnableContactEvents:      d.EnableContactEvents,
		EnableHitEvents:          d.EnableHitEvents,
		EnableCustomFiltering:    d.EnableCustomFiltering,
		EnablePreSolveEvents:     d.EnablePreSolveEvents,
		InvokeContactCreation:    d.InvokeContactCreation,
		UpdateBodyMass:           d.UpdateBodyMass,
		EnableSpeculativeContact: d.EnableSpeculativeContact,
		Materials:                mats,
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
	packed, status := box3dc.CreateBoxShape(
		b.packed(),
		toCShapeDef(def),
		box.HalfExtents.X, box.HalfExtents.Y, box.HalfExtents.Z,
		box.Center.X, box.Center.Y, box.Center.Z,
		rot.X, rot.Y, rot.Z, rot.W,
	)
	switch status {
	case box3dc.StatusOK:
		if def.UserData != nil {
			setShapeUserData(b.world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, b.worldGen), nil
	case box3dc.StatusInvalidGeometry:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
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
	packed, status := box3dc.CreateSphereShape(
		b.packed(),
		toCShapeDef(def),
		sphere.Center.X, sphere.Center.Y, sphere.Center.Z,
		sphere.Radius,
	)
	switch status {
	case box3dc.StatusOK:
		if def.UserData != nil {
			setShapeUserData(b.world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, b.worldGen), nil
	case box3dc.StatusInvalidGeometry:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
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
	packed, status := box3dc.CreateCapsuleShape(
		b.packed(),
		toCShapeDef(def),
		capsule.Center1.X, capsule.Center1.Y, capsule.Center1.Z,
		capsule.Center2.X, capsule.Center2.Y, capsule.Center2.Z,
		capsule.Radius,
	)
	switch status {
	case box3dc.StatusOK:
		if def.UserData != nil {
			setShapeUserData(b.world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, b.worldGen), nil
	case box3dc.StatusInvalidGeometry:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
}

// NewHull computes a 3D convex hull collision asset from points using Quickhull.
// Pass maxVertices == 0 to use DefaultMaxHullVertices (40); explicit values must
// be in [4, MaxHullVertices]. Degenerate (coplanar, collinear, or zero-volume)
// point clouds return ErrInvalidGeometry.
func NewHull(points []Vec3, maxVertices int) (Hull, error) {
	cleaned, clampedMax, err := prepareHullPoints(points, maxVertices)
	if err != nil {
		return Hull{}, err
	}
	rawPts := unsafe.Slice((*box3dc.Vec3)(unsafe.Pointer(&cleaned[0])), len(cleaned))

	assetMu.Lock()
	defer assetMu.Unlock()

	idx0, gen := hullPool.alloc()
	if !box3dc.HullBuildAt(int32(idx0), rawPts, int32(clampedMax)) {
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

// Destroy releases the convex Hull asset. Any shapes already attached to worlds
// retain their own world-interned copies and continue functioning normally.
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
	vc, _, _, ok := box3dc.HullGetStats(int32(h.index1 - 1))
	if !ok {
		return 0, ErrInvalidHull
	}
	return vc, nil
}

// FaceCount returns the number of convex polygon faces on the finalized convex hull.
func (h Hull) FaceCount() (int, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(h.index1, h.generation) {
		return 0, ErrInvalidHull
	}
	_, fc, _, ok := box3dc.HullGetStats(int32(h.index1 - 1))
	if !ok {
		return 0, ErrInvalidHull
	}
	return fc, nil
}

// Volume returns the volume of the convex hull in m^3.
func (h Hull) Volume() (float32, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(h.index1, h.generation) {
		return 0, ErrInvalidHull
	}
	_, _, vol, ok := box3dc.HullGetStats(int32(h.index1 - 1))
	if !ok {
		return 0, ErrInvalidHull
	}
	return vol, nil
}

// CreateHullShape attaches hull to b using def. The hull geometry is cloned into
// b's World hull database.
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
	packed, status := box3dc.CreateHullShape(b.packed(), toCShapeDef(def), int32(hull.index1-1))
	switch status {
	case box3dc.StatusOK:
		if def.UserData != nil {
			setShapeUserData(b.world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, b.worldGen), nil
	case box3dc.StatusInvalidGeometry:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
}

// CreateTransformedHullShape clones hull, applies scale first, then rotates by
// localRotation (zero Quat defaults to IdentityQuat()) and translates by localOffset
// in body-local space, and attaches the baked hull to b. Scale components may be
// non-uniform or negative (mirroring), each with |s| >= MinShapeScale (0.01).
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
	packed, status := box3dc.CreateTransformedHullShape(
		b.packed(),
		toCShapeDef(def),
		int32(hull.index1-1),
		localOffset.X, localOffset.Y, localOffset.Z,
		rot.X, rot.Y, rot.Z, rot.W,
		scale.X, scale.Y, scale.Z,
	)
	switch status {
	case box3dc.StatusOK:
		if def.UserData != nil {
			setShapeUserData(b.world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, b.worldGen), nil
	case box3dc.StatusInvalidGeometry:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
}

// NewMesh builds a static triangle-mesh BVH collision asset from def (initialized via DefaultMeshDef).
func NewMesh(def MeshDef) (Mesh, error) {
	if err := validateMeshDef(def); err != nil {
		return Mesh{}, err
	}
	rawVerts := unsafe.Slice((*box3dc.Vec3)(unsafe.Pointer(&def.Vertices[0])), len(def.Vertices))

	assetMu.Lock()
	defer assetMu.Unlock()

	idx0, gen := meshPool.alloc()
	ok := box3dc.MeshBuildAt(
		int32(idx0),
		rawVerts,
		def.Indices,
		def.MaterialIndices,
		def.WeldTolerance,
		def.WeldVertices,
		def.UseMedianSplit,
		def.IdentifyEdges,
		def.ClockWiseWinding,
	)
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

// VertexCount returns the stored vertex count of m (after optional vertex welding).
func (m Mesh) VertexCount() (int, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(m.index1, m.generation) {
		return 0, ErrInvalidMesh
	}
	vc, _, ok := box3dc.MeshGetStats(int32(m.index1 - 1))
	if !ok {
		return 0, ErrInvalidMesh
	}
	return vc, nil
}

// TriangleCount returns the non-degenerate triangle count stored in m's BVH.
func (m Mesh) TriangleCount() (int, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(m.index1, m.generation) {
		return 0, ErrInvalidMesh
	}
	_, tc, ok := box3dc.MeshGetStats(int32(m.index1 - 1))
	if !ok {
		return 0, ErrInvalidMesh
	}
	return tc, nil
}

// CreateMeshShape attaches mesh to a StaticBody b with per-instance scale (components
// may be non-uniform or negative, each with |s| >= MinShapeScale = 0.01). Attaching a
// mesh to a DynamicBody or KinematicBody returns ErrStaticBodyRequired.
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
	bodyPacked := b.packed()
	idx0 := mesh.index1 - 1
	packed, status := box3dc.CreateMeshShape(
		bodyPacked,
		toCShapeDef(def),
		int32(idx0),
		scale.X, scale.Y, scale.Z,
	)
	switch status {
	case box3dc.StatusOK:
		meshPool.retainForShape(mesh.index1, mesh.generation)
		recordShapeAssetRefLocked(b.world0, packed, bodyPacked, assetMesh, idx0)
		if def.UserData != nil {
			setShapeUserData(b.world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, b.worldGen), nil
	case box3dc.StatusStaticRequired:
		return Shape{}, ErrStaticBodyRequired
	case box3dc.StatusInvalidGeometry:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
}

// NewHeightField builds a compressed static terrain height-field collision asset
// from def (initialized via DefaultHeightFieldDef).
func NewHeightField(def HeightFieldDef) (HeightField, error) {
	minH, maxH, err := validateHeightFieldDef(def)
	if err != nil {
		return HeightField{}, err
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	idx0, gen := heightFieldPool.alloc()
	ok := box3dc.HeightFieldBuildAt(
		int32(idx0),
		int32(def.CountX),
		int32(def.CountZ),
		def.Heights,
		def.MaterialIndices,
		def.Scale.X, def.Scale.Y, def.Scale.Z,
		minH, maxH,
		def.ClockwiseWinding,
	)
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
	cx, cz, ok := box3dc.HeightFieldGetCounts(int32(hf.index1 - 1))
	if !ok {
		return 0, 0, ErrInvalidHeightField
	}
	return cx, cz, nil
}

// CreateHeightFieldShape attaches hf to a StaticBody b. Attaching a height field
// to a DynamicBody or KinematicBody returns ErrStaticBodyRequired.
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
	bodyPacked := b.packed()
	idx0 := hf.index1 - 1
	packed, status := box3dc.CreateHeightFieldShape(
		bodyPacked,
		toCShapeDef(def),
		int32(idx0),
	)
	switch status {
	case box3dc.StatusOK:
		heightFieldPool.retainForShape(hf.index1, hf.generation)
		recordShapeAssetRefLocked(b.world0, packed, bodyPacked, assetHeightField, idx0)
		if def.UserData != nil {
			setShapeUserData(b.world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, b.worldGen), nil
	case box3dc.StatusStaticRequired:
		return Shape{}, ErrStaticBodyRequired
	case box3dc.StatusInvalidGeometry:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
}

func (s Shape) checkWorldLive() bool {
	return s.index1 > 0 && isWorldLive(s.World())
}

// IsValid reports whether s refers to a live shape in a live World.
func (s Shape) IsValid() bool {
	return s.checkWorldLive() && box3dc.ShapeIsValid(s.packed())
}

// Type returns the collision primitive kind of s (CapsuleShape, HullShape, MeshShape, etc.).
func (s Shape) Type() (ShapeType, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	t, ok := box3dc.ShapeGetType(s.packed())
	if !ok {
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
	switch box3dc.DestroyShape(packed, updateBodyMass) {
	case box3dc.StatusOK:
		clearShapeStateOnDestroy(s.world0, packed)
		releaseShapeAssetOnShapeDestroy(s.world0, packed)
		return nil
	case box3dc.StatusInvalidGeometry:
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
	packedBody, ok := box3dc.ShapeGetBody(s.packed())
	if !ok || packedBody == 0 {
		return Body{}, ErrInvalidShape
	}
	return makeBody(packedBody, s.worldGen), nil
}

// Density returns the shape's density in kg/m^3.
func (s Shape) Density() (float32, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	d, ok := box3dc.ShapeGetDensity(s.packed())
	if !ok {
		return 0, ErrInvalidShape
	}
	return d, nil
}

// Friction returns the shape's Coulomb friction coefficient.
func (s Shape) Friction() (float32, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	f, ok := box3dc.ShapeGetFriction(s.packed())
	if !ok {
		return 0, ErrInvalidShape
	}
	return f, nil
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
	if !box3dc.ShapeSetFriction(s.packed(), friction) {
		return ErrInvalidShape
	}
	return nil
}

// Restitution returns the shape's restitution (bounciness) coefficient.
func (s Shape) Restitution() (float32, error) {
	if !s.checkWorldLive() {
		return 0, ErrInvalidShape
	}
	r, ok := box3dc.ShapeGetRestitution(s.packed())
	if !ok {
		return 0, ErrInvalidShape
	}
	return r, nil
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
	if !box3dc.ShapeSetRestitution(s.packed(), restitution) {
		return ErrInvalidShape
	}
	return nil
}

// HitEventThreshold returns the world's collision speed threshold (in m/s) required
// to emit a ContactHitEvent.
func (w World) HitEventThreshold() (float32, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	v, ok := box3dc.WorldGetHitEventThreshold(w.Store())
	if !ok {
		return 0, ErrInvalidWorld
	}
	return v, nil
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
	if !box3dc.WorldSetHitEventThreshold(w.Store(), value) {
		return ErrInvalidWorld
	}
	return nil
}

// BodyEventsInto populates dst.Move with all body movement events buffered during the
// most recent World.Step, reusing dst.Move's backing array with zero allocations when
// cap(dst.Move) is sufficient.
func (w World) BodyEventsInto(dst *BodyEvents) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	var raw []box3dc.BodyMoveEvent
	if c := cap(dst.Move); c > 0 {
		buf := dst.Move[:c]
		raw = unsafe.Slice((*box3dc.BodyMoveEvent)(unsafe.Pointer(&buf[0])), c)
	}
	total, ok := box3dc.WorldReadBodyEvents(w.Store(), raw)
	if !ok {
		return ErrInvalidWorld
	}
	if total <= cap(dst.Move) {
		dst.Move = resizeSlice(dst.Move, total)
		return nil
	}
	dst.Move = make([]BodyMoveEvent, total)
	raw = unsafe.Slice((*box3dc.BodyMoveEvent)(unsafe.Pointer(&dst.Move[0])), total)
	if _, ok := box3dc.WorldReadBodyEvents(w.Store(), raw); !ok {
		return ErrInvalidWorld
	}
	return nil
}

// SensorEventsInto populates dst.Begin and dst.End with all sensor overlap events
// buffered during the most recent World.Step, reusing existing slice capacity with
// zero allocations when sufficient.
func (w World) SensorEventsInto(dst *SensorEvents) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	var rawBegin, rawEnd []box3dc.SensorTouchEvent
	if c := cap(dst.Begin); c > 0 {
		buf := dst.Begin[:c]
		rawBegin = unsafe.Slice((*box3dc.SensorTouchEvent)(unsafe.Pointer(&buf[0])), c)
	}
	if c := cap(dst.End); c > 0 {
		buf := dst.End[:c]
		rawEnd = unsafe.Slice((*box3dc.SensorTouchEvent)(unsafe.Pointer(&buf[0])), c)
	}
	bTot, eTot, ok := box3dc.WorldReadSensorEvents(w.Store(), rawBegin, rawEnd)
	if !ok {
		return ErrInvalidWorld
	}
	needRefetch := bTot > cap(dst.Begin) || eTot > cap(dst.End)
	dst.Begin = resizeSlice(dst.Begin, bTot)
	dst.End = resizeSlice(dst.End, eTot)
	if !needRefetch {
		return nil
	}
	rawBegin, rawEnd = nil, nil
	if bTot > 0 {
		rawBegin = unsafe.Slice((*box3dc.SensorTouchEvent)(unsafe.Pointer(&dst.Begin[0])), bTot)
	}
	if eTot > 0 {
		rawEnd = unsafe.Slice((*box3dc.SensorTouchEvent)(unsafe.Pointer(&dst.End[0])), eTot)
	}
	if _, _, ok := box3dc.WorldReadSensorEvents(w.Store(), rawBegin, rawEnd); !ok {
		return ErrInvalidWorld
	}
	return nil
}

// ContactEventsInto populates dst.Begin, dst.End, and dst.Hit with all contact events
// buffered during the most recent World.Step, reusing existing slice capacity with
// zero allocations when sufficient.
func (w World) ContactEventsInto(dst *ContactEvents) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	var rawBegin, rawEnd []box3dc.ContactTouchEvent
	var rawHit []box3dc.ContactHitEvent
	if c := cap(dst.Begin); c > 0 {
		buf := dst.Begin[:c]
		rawBegin = unsafe.Slice((*box3dc.ContactTouchEvent)(unsafe.Pointer(&buf[0])), c)
	}
	if c := cap(dst.End); c > 0 {
		buf := dst.End[:c]
		rawEnd = unsafe.Slice((*box3dc.ContactTouchEvent)(unsafe.Pointer(&buf[0])), c)
	}
	if c := cap(dst.Hit); c > 0 {
		buf := dst.Hit[:c]
		rawHit = unsafe.Slice((*box3dc.ContactHitEvent)(unsafe.Pointer(&buf[0])), c)
	}
	bTot, eTot, hTot, ok := box3dc.WorldReadContactEvents(w.Store(), rawBegin, rawEnd, rawHit)
	if !ok {
		return ErrInvalidWorld
	}
	needRefetch := bTot > cap(dst.Begin) || eTot > cap(dst.End) || hTot > cap(dst.Hit)
	dst.Begin = resizeSlice(dst.Begin, bTot)
	dst.End = resizeSlice(dst.End, eTot)
	dst.Hit = resizeSlice(dst.Hit, hTot)
	if !needRefetch {
		return nil
	}
	rawBegin, rawEnd, rawHit = nil, nil, nil
	if bTot > 0 {
		rawBegin = unsafe.Slice((*box3dc.ContactTouchEvent)(unsafe.Pointer(&dst.Begin[0])), bTot)
	}
	if eTot > 0 {
		rawEnd = unsafe.Slice((*box3dc.ContactTouchEvent)(unsafe.Pointer(&dst.End[0])), eTot)
	}
	if hTot > 0 {
		rawHit = unsafe.Slice((*box3dc.ContactHitEvent)(unsafe.Pointer(&dst.Hit[0])), hTot)
	}
	if _, _, _, ok := box3dc.WorldReadContactEvents(w.Store(), rawBegin, rawEnd, rawHit); !ok {
		return ErrInvalidWorld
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
	if !box3dc.BodyEnableHitEvents(b.packed(), enable) {
		return ErrInvalidBody
	}
	return nil
}

// ShapeCount returns the number of collision shapes attached to b.
func (b Body) ShapeCount() (int, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	n, ok := box3dc.BodyGetShapeCount(b.packed())
	if !ok {
		return 0, ErrInvalidBody
	}
	return n, nil
}

// AppendShapes appends all Shape handles currently attached to b onto dst (zero
// allocations when cap(dst)-len(dst) >= ShapeCount).
func (b Body) AppendShapes(dst []Shape) ([]Shape, error) {
	if !b.checkWorldLive() {
		return nil, ErrInvalidBody
	}
	base := len(dst)
	avail := cap(dst) - base
	var raw []box3dc.ShapeHandle
	if avail > 0 {
		tmp := dst[:base+avail]
		raw = unsafe.Slice((*box3dc.ShapeHandle)(unsafe.Pointer(&tmp[base])), avail)
	}
	total, ok := box3dc.BodyReadShapes(b.packed(), b.worldGen, raw)
	if !ok {
		return nil, ErrInvalidBody
	}
	if total == 0 {
		return dst, nil
	}
	if total <= avail {
		return dst[:base+total], nil
	}
	out := make([]Shape, base+total)
	copy(out, dst)
	raw = unsafe.Slice((*box3dc.ShapeHandle)(unsafe.Pointer(&out[base])), total)
	if _, ok := box3dc.BodyReadShapes(b.packed(), b.worldGen, raw); !ok {
		return nil, ErrInvalidBody
	}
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
	n, ok := box3dc.BodyGetContactCapacity(b.packed())
	if !ok {
		return 0, ErrInvalidBody
	}
	return n, nil
}

func unpackContactHeaders(dst []ContactData, headers []box3dc.ContactHeader, allManifolds []Manifold) []ContactData {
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
			Contact:   *(*Contact)(unsafe.Pointer(&h.Contact)),
			ShapeA:    *(*Shape)(unsafe.Pointer(&h.ShapeA)),
			ShapeB:    *(*Shape)(unsafe.Pointer(&h.ShapeB)),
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
	totalContacts, totalManifolds, ok := box3dc.BodyReadContactData(b.packed(), b.worldGen, nil, nil)
	if !ok {
		return nil, ErrInvalidBody
	}
	if totalContacts == 0 {
		return dst, nil
	}
	var stackHeaders [8]box3dc.ContactHeader
	headers := stackHeaders[:min(totalContacts, len(stackHeaders))]
	if totalContacts > len(stackHeaders) {
		headers = make([]box3dc.ContactHeader, totalContacts)
	}
	var allManifolds []Manifold
	var rawManifolds []box3dc.Manifold
	if totalManifolds > 0 {
		allManifolds = make([]Manifold, totalManifolds)
		rawManifolds = unsafe.Slice((*box3dc.Manifold)(unsafe.Pointer(&allManifolds[0])), totalManifolds)
	}
	gotContacts, _, ok := box3dc.BodyReadContactData(b.packed(), b.worldGen, headers, rawManifolds)
	if !ok {
		return nil, ErrInvalidBody
	}
	return unpackContactHeaders(dst, headers[:min(gotContacts, len(headers))], allManifolds), nil
}

// IsSensor reports whether s was created as a sensor shape.
func (s Shape) IsSensor() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	v, ok := box3dc.ShapeIsSensor(s.packed())
	if !ok {
		return false, ErrInvalidShape
	}
	return v, nil
}

// EnableSensorEvents enables or disables sensor overlap events on s (applies to both
// sensor shapes and visitor shapes).
func (s Shape) EnableSensorEvents(enable bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	if !box3dc.ShapeEnableSensorEvents(s.packed(), enable) {
		return ErrInvalidShape
	}
	return nil
}

// AreSensorEventsEnabled reports whether sensor overlap events are enabled on s.
func (s Shape) AreSensorEventsEnabled() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	v, ok := box3dc.ShapeAreSensorEventsEnabled(s.packed())
	if !ok {
		return false, ErrInvalidShape
	}
	return v, nil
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
	if !box3dc.ShapeEnableContactEvents(s.packed(), enable) {
		return ErrInvalidShape
	}
	return nil
}

// AreContactEventsEnabled reports whether contact begin/end events are enabled on s.
func (s Shape) AreContactEventsEnabled() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	v, ok := box3dc.ShapeAreContactEventsEnabled(s.packed())
	if !ok {
		return false, ErrInvalidShape
	}
	return v, nil
}

// EnableHitEvents enables or disables high-speed contact hit events on s.
func (s Shape) EnableHitEvents(enable bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldMutationLocked(s.world0) {
		return ErrWorldLocked
	}
	if !box3dc.ShapeEnableHitEvents(s.packed(), enable) {
		return ErrInvalidShape
	}
	return nil
}

// AreHitEventsEnabled reports whether high-speed contact hit events are enabled on s.
func (s Shape) AreHitEventsEnabled() (bool, error) {
	if !s.checkWorldLive() {
		return false, ErrInvalidShape
	}
	v, ok := box3dc.ShapeAreHitEventsEnabled(s.packed())
	if !ok {
		return false, ErrInvalidShape
	}
	return v, nil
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
	n, ok := box3dc.ShapeGetSensorCapacity(s.packed())
	if !ok {
		return 0, ErrInvalidShape
	}
	return n, nil
}

// AppendSensorOverlaps appends all Shape handles currently overlapping sensor shape s
// onto dst (zero allocations when cap(dst)-len(dst) >= SensorCapacity).
// Overlapped visitor shapes may have been destroyed since the last step; call
// Shape.IsValid to confirm each returned handle is live.
func (s Shape) AppendSensorOverlaps(dst []Shape) ([]Shape, error) {
	if !s.checkWorldLive() {
		return nil, ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return nil, ErrWorldLocked
	}
	base := len(dst)
	avail := cap(dst) - base
	var raw []box3dc.ShapeHandle
	if avail > 0 {
		tmp := dst[:base+avail]
		raw = unsafe.Slice((*box3dc.ShapeHandle)(unsafe.Pointer(&tmp[base])), avail)
	}
	total, ok := box3dc.ShapeReadSensorOverlaps(s.packed(), s.worldGen, raw)
	if !ok {
		return nil, ErrInvalidShape
	}
	if total == 0 {
		return dst, nil
	}
	if total <= avail {
		return dst[:base+total], nil
	}
	out := make([]Shape, base+total)
	copy(out, dst)
	raw = unsafe.Slice((*box3dc.ShapeHandle)(unsafe.Pointer(&out[base])), total)
	if _, ok := box3dc.ShapeReadSensorOverlaps(s.packed(), s.worldGen, raw); !ok {
		return nil, ErrInvalidShape
	}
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
	n, ok := box3dc.ShapeGetContactCapacity(s.packed())
	if !ok {
		return 0, ErrInvalidShape
	}
	return n, nil
}

// AppendContactData appends snapshots of all currently touching non-sensor contacts
// involving s onto dst.
func (s Shape) AppendContactData(dst []ContactData) ([]ContactData, error) {
	if !s.checkWorldLive() {
		return nil, ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return nil, ErrWorldLocked
	}
	totalContacts, totalManifolds, ok := box3dc.ShapeReadContactData(s.packed(), s.worldGen, nil, nil)
	if !ok {
		return nil, ErrInvalidShape
	}
	if totalContacts == 0 {
		return dst, nil
	}
	var stackHeaders [8]box3dc.ContactHeader
	headers := stackHeaders[:min(totalContacts, len(stackHeaders))]
	if totalContacts > len(stackHeaders) {
		headers = make([]box3dc.ContactHeader, totalContacts)
	}
	var allManifolds []Manifold
	var rawManifolds []box3dc.Manifold
	if totalManifolds > 0 {
		allManifolds = make([]Manifold, totalManifolds)
		rawManifolds = unsafe.Slice((*box3dc.Manifold)(unsafe.Pointer(&allManifolds[0])), totalManifolds)
	}
	gotContacts, _, ok := box3dc.ShapeReadContactData(s.packed(), s.worldGen, headers, rawManifolds)
	if !ok {
		return nil, ErrInvalidShape
	}
	return unpackContactHeaders(dst, headers[:min(gotContacts, len(headers))], allManifolds), nil
}

// IsValid reports whether c refers to a currently allocated contact in a live World.
func (c Contact) IsValid() bool {
	return c.checkWorldLive() && box3dc.ContactIsValid(c.index1, c.world0, c.generation)
}

// DataInto snapshots c's shapes and current manifolds into dst, reusing dst.Manifolds
// capacity with zero allocations when sufficient.
func (c Contact) DataInto(dst *ContactData) error {
	if !c.checkWorldLive() {
		return ErrInvalidContact
	}
	if dst == nil {
		return ErrInvalidConfig
	}
	var rawManifolds []box3dc.Manifold
	if mCap := cap(dst.Manifolds); mCap > 0 {
		buf := dst.Manifolds[:mCap]
		rawManifolds = unsafe.Slice((*box3dc.Manifold)(unsafe.Pointer(&buf[0])), mCap)
	}
	shapeA, shapeB, totalManifolds, ok := box3dc.ContactReadData(c.index1, c.world0, c.generation, c.worldGen, rawManifolds)
	if !ok {
		return ErrInvalidContact
	}
	if totalManifolds > cap(dst.Manifolds) {
		dst.Manifolds = make([]Manifold, totalManifolds)
		rawManifolds = unsafe.Slice((*box3dc.Manifold)(unsafe.Pointer(&dst.Manifolds[0])), totalManifolds)
		shapeA, shapeB, _, ok = box3dc.ContactReadData(c.index1, c.world0, c.generation, c.worldGen, rawManifolds)
		if !ok {
			return ErrInvalidContact
		}
	} else {
		dst.Manifolds = resizeSlice(dst.Manifolds, totalManifolds)
	}
	dst.Contact = c
	dst.ShapeA = *(*Shape)(unsafe.Pointer(&shapeA))
	dst.ShapeB = *(*Shape)(unsafe.Pointer(&shapeB))
	return nil
}

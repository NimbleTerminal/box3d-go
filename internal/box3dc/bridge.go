//go:build cgo && !js

// Package box3dc compiles the vendored C17 Box3D engine and exposes flat,
// pointer-free bridge calls to the parent box3d package.
package box3dc

/*
#cgo CFLAGS: -std=gnu17 -Wno-unused-value -I${SRCDIR}/box3d_vendor/include -I${SRCDIR}/box3d_vendor/src
#cgo linux LDFLAGS: -lm -lpthread

#include "bridge.h"
*/
import "C"
import (
	"embed"
	"unsafe"
)

// vendoredBox3D embeds the vendored Box3D C headers and sources so that:
//  1. `go mod vendor` in downstream modules copies box3d_vendor/ automatically.
//  2. Any edit to a vendored .c, .h, or .inl file invalidates cmd/go's package
//     build action ID and forces CGo recompilation.
//
// Because vendoredBox3D is unreferenced at runtime, the Go linker eliminates
// its data from compiled binaries (zero binary size overhead).
//
//go:embed box3d_vendor
var vendoredBox3D embed.FS
var _ = vendoredBox3D

const (
	MaxWorlds  = int(C.B3_MAX_WORLDS)
	MaxWorkers = int(C.B3_MAX_WORKERS)

	StatusOK              = int32(C.BOX3D_STATUS_OK)
	StatusInvalidID       = int32(C.BOX3D_STATUS_INVALID_ID)
	StatusInvalidGeometry = int32(C.BOX3D_STATUS_INVALID_GEOMETRY)
	StatusStaticRequired  = int32(C.BOX3D_STATUS_STATIC_REQUIRED)
	StatusInvalidConfig   = int32(C.BOX3D_STATUS_INVALID_CONFIG)
	StatusWorldLocked     = int32(C.BOX3D_STATUS_WORLD_LOCKED)
	StatusTypeMismatch    = int32(C.BOX3D_STATUS_TYPE_MISMATCH)
)

// Vec3 matches C.box3d_vec3 byte-for-byte (12 bytes).
type Vec3 struct {
	X, Y, Z float32
}

// BodyHandle matches C.box3d_body_handle byte-for-byte (12 bytes, 4-byte aligned).
type BodyHandle struct {
	Index1     int32
	World0     uint16
	Generation uint16
	WorldGen   uint16
	Pad        uint16
}

// ShapeHandle matches C.box3d_shape_handle byte-for-byte (12 bytes, 4-byte aligned).
type ShapeHandle struct {
	Index1     int32
	World0     uint16
	Generation uint16
	WorldGen   uint16
	Pad        uint16
}

// ContactHandle matches C.box3d_contact_handle byte-for-byte (12 bytes, 4-byte aligned).
type ContactHandle struct {
	Index1     int32
	World0     uint16
	WorldGen   uint16
	Generation uint32
}

// Transform matches C.box3d_transform byte-for-byte (28 bytes in float32 mode).
type Transform struct {
	PX, PY, PZ     PosScalar
	QX, QY, QZ, QW float32
}

// BodyMoveEvent matches C.box3d_body_move_event byte-for-byte (44 bytes in float32 mode).
type BodyMoveEvent struct {
	Transform  Transform
	Body       BodyHandle
	FellAsleep bool
	Pad        [3]byte
}

// SensorTouchEvent matches C.box3d_sensor_touch_event byte-for-byte (24 bytes).
type SensorTouchEvent struct {
	SensorShape  ShapeHandle
	VisitorShape ShapeHandle
}

// ContactTouchEvent matches C.box3d_contact_touch_event byte-for-byte (36 bytes).
type ContactTouchEvent struct {
	ShapeA  ShapeHandle
	ShapeB  ShapeHandle
	Contact ContactHandle
}

// ContactHitEvent matches C.box3d_contact_hit_event byte-for-byte (128 bytes in float32 mode).
type ContactHitEvent struct {
	ShapeA                       ShapeHandle
	ShapeB                       ShapeHandle
	Contact                      ContactHandle
	PointX, PointY, PointZ       PosScalar
	NormalX, NormalY             float32
	NormalZ                      float32
	ApproachSpeed                float32
	LinVelAX, LinVelAY, LinVelAZ float32
	AngVelAX, AngVelAY, AngVelAZ float32
	LinVelBX, LinVelBY, LinVelBZ float32
	AngVelBX, AngVelBY, AngVelBZ float32
	UserMaterialIDA              uint64
	UserMaterialIDB              uint64
}

// ManifoldPoint matches C.box3d_manifold_point byte-for-byte (56 bytes).
type ManifoldPoint struct {
	AnchorA            Vec3
	AnchorB            Vec3
	Separation         float32
	BaseSeparation     float32
	NormalImpulse      float32
	TotalNormalImpulse float32
	NormalVelocity     float32
	FeatureID          uint32
	TriangleIndex      int32
	Persisted          bool
	TriangleFeature    uint8
	MeshFlags          uint8
	Pad                uint8
}

// Manifold matches C.box3d_manifold byte-for-byte (268 bytes).
type Manifold struct {
	Points          [4]ManifoldPoint
	Normal          Vec3
	TwistImpulse    float32
	FrictionImpulse Vec3
	RollingImpulse  Vec3
	PointCount      int32
}

// ContactHeader matches C.box3d_contact_header byte-for-byte (44 bytes).
type ContactHeader struct {
	Contact       ContactHandle
	ShapeA        ShapeHandle
	ShapeB        ShapeHandle
	ManifoldStart int32
	ManifoldCount int32
}

// Compile-time layout assertions guaranteeing flat structs match C structs.
var (
	_ [unsafe.Sizeof(Vec3{}) - unsafe.Sizeof(C.box3d_vec3{})]byte
	_ [unsafe.Sizeof(C.box3d_vec3{}) - unsafe.Sizeof(Vec3{})]byte
	_ [unsafe.Sizeof(BodyHandle{}) - unsafe.Sizeof(C.box3d_body_handle{})]byte
	_ [unsafe.Sizeof(C.box3d_body_handle{}) - unsafe.Sizeof(BodyHandle{})]byte
	_ [unsafe.Sizeof(ShapeHandle{}) - unsafe.Sizeof(C.box3d_shape_handle{})]byte
	_ [unsafe.Sizeof(C.box3d_shape_handle{}) - unsafe.Sizeof(ShapeHandle{})]byte
	_ [unsafe.Sizeof(ContactHandle{}) - unsafe.Sizeof(C.box3d_contact_handle{})]byte
	_ [unsafe.Sizeof(C.box3d_contact_handle{}) - unsafe.Sizeof(ContactHandle{})]byte
	_ [unsafe.Sizeof(Transform{}) - unsafe.Sizeof(C.box3d_transform{})]byte
	_ [unsafe.Sizeof(C.box3d_transform{}) - unsafe.Sizeof(Transform{})]byte
	_ [unsafe.Sizeof(BodyMoveEvent{}) - unsafe.Sizeof(C.box3d_body_move_event{})]byte
	_ [unsafe.Sizeof(C.box3d_body_move_event{}) - unsafe.Sizeof(BodyMoveEvent{})]byte
	_ [unsafe.Sizeof(SensorTouchEvent{}) - unsafe.Sizeof(C.box3d_sensor_touch_event{})]byte
	_ [unsafe.Sizeof(C.box3d_sensor_touch_event{}) - unsafe.Sizeof(SensorTouchEvent{})]byte
	_ [unsafe.Sizeof(ContactTouchEvent{}) - unsafe.Sizeof(C.box3d_contact_touch_event{})]byte
	_ [unsafe.Sizeof(C.box3d_contact_touch_event{}) - unsafe.Sizeof(ContactTouchEvent{})]byte
	_ [unsafe.Sizeof(ContactHitEvent{}) - unsafe.Sizeof(C.box3d_contact_hit_event{})]byte
	_ [unsafe.Sizeof(C.box3d_contact_hit_event{}) - unsafe.Sizeof(ContactHitEvent{})]byte
	_ [unsafe.Sizeof(ManifoldPoint{}) - unsafe.Sizeof(C.box3d_manifold_point{})]byte
	_ [unsafe.Sizeof(C.box3d_manifold_point{}) - unsafe.Sizeof(ManifoldPoint{})]byte
	_ [unsafe.Sizeof(Manifold{}) - unsafe.Sizeof(C.box3d_manifold{})]byte
	_ [unsafe.Sizeof(C.box3d_manifold{}) - unsafe.Sizeof(Manifold{})]byte
	_ [unsafe.Sizeof(ContactHeader{}) - unsafe.Sizeof(C.box3d_contact_header{})]byte
	_ [unsafe.Sizeof(C.box3d_contact_header{}) - unsafe.Sizeof(ContactHeader{})]byte
	_ [unsafe.Sizeof(SurfaceMaterial{}) - unsafe.Sizeof(C.box3d_surface_material{})]byte
	_ [unsafe.Sizeof(C.box3d_surface_material{}) - unsafe.Sizeof(SurfaceMaterial{})]byte
	_ [unsafe.Sizeof(JointHandle{}) - unsafe.Sizeof(C.box3d_joint_handle{})]byte
	_ [unsafe.Sizeof(C.box3d_joint_handle{}) - unsafe.Sizeof(JointHandle{})]byte
	_ [unsafe.Sizeof(AABB{}) - unsafe.Sizeof(C.box3d_aabb{})]byte
	_ [unsafe.Sizeof(C.box3d_aabb{}) - unsafe.Sizeof(AABB{})]byte
	_ [unsafe.Sizeof(Matrix3{}) - unsafe.Sizeof(C.box3d_matrix3{})]byte
	_ [unsafe.Sizeof(C.box3d_matrix3{}) - unsafe.Sizeof(Matrix3{})]byte
	_ [unsafe.Sizeof(MassData{}) - unsafe.Sizeof(C.box3d_mass_data{})]byte
	_ [unsafe.Sizeof(C.box3d_mass_data{}) - unsafe.Sizeof(MassData{})]byte
	_ [unsafe.Sizeof(Profile{}) - unsafe.Sizeof(C.box3d_profile{})]byte
	_ [unsafe.Sizeof(C.box3d_profile{}) - unsafe.Sizeof(Profile{})]byte
	_ [unsafe.Sizeof(Counters{}) - unsafe.Sizeof(C.box3d_counters{})]byte
	_ [unsafe.Sizeof(C.box3d_counters{}) - unsafe.Sizeof(Counters{})]byte
	_ [unsafe.Sizeof(Capacity{}) - unsafe.Sizeof(C.box3d_capacity{})]byte
	_ [unsafe.Sizeof(C.box3d_capacity{}) - unsafe.Sizeof(Capacity{})]byte
)

// SurfaceMaterial matches C.box3d_surface_material byte-for-byte (40 bytes).
type SurfaceMaterial struct {
	Friction          float32
	Restitution       float32
	RollingResistance float32
	TangentVelX       float32
	TangentVelY       float32
	TangentVelZ       float32
	CustomColor       uint32
	Pad               uint32
	UserMaterialID    uint64
}

// JointHandle matches C.box3d_joint_handle byte-for-byte (12 bytes).
type JointHandle struct {
	Index1     int32
	World0     uint16
	Generation uint16
	WorldGen   uint16
	Pad        uint16
}

// AABB matches C.box3d_aabb byte-for-byte (24 bytes).
type AABB struct {
	LowerBound Vec3
	UpperBound Vec3
}

// Matrix3 matches C.box3d_matrix3 byte-for-byte (36 bytes).
type Matrix3 struct {
	CX, CY, CZ Vec3
}

// MassData matches C.box3d_mass_data byte-for-byte (52 bytes).
type MassData struct {
	Mass    float32
	Center  Vec3
	Inertia Matrix3
}

// Profile matches C.box3d_profile byte-for-byte (92 bytes).
type Profile struct {
	Step                float32
	Pairs               float32
	Collide             float32
	Solve               float32
	SolverSetup         float32
	Constraints         float32
	PrepareConstraints  float32
	IntegrateVelocities float32
	WarmStart           float32
	SolveImpulses       float32
	IntegratePositions  float32
	RelaxImpulses       float32
	Restitution         float32
	StoreImpulses       float32
	SplitIslands        float32
	Transforms          float32
	SensorHits          float32
	JointEvents         float32
	HitEvents           float32
	Refit               float32
	Bullets             float32
	SleepIslands        float32
	Sensors             float32
}

// Counters matches C.box3d_counters byte-for-byte (208 bytes).
type Counters struct {
	ByteCount            int64
	BodyCount            int32
	ShapeCount           int32
	ContactCount         int32
	JointCount           int32
	IslandCount          int32
	StackUsed            int32
	ArenaCapacity        int32
	StaticTreeHeight     int32
	TreeHeight           int32
	SATCallCount         int32
	SATCacheHitCount     int32
	TaskCount            int32
	EnqueueCount         int32
	ColorCounts          [24]int32
	ManifoldCounts       [8]int32
	AwakeContactCount    int32
	RecycledContactCount int32
	DistanceIterations   int32
	PushBackIterations   int32
	RootIterations       int32
}

// Capacity matches C.box3d_capacity byte-for-byte (20 bytes).
type Capacity struct {
	StaticShapeCount  int32
	DynamicShapeCount int32
	StaticBodyCount   int32
	DynamicBodyCount  int32
	ContactCount      int32
}

type WorldDef struct {
	GravityX, GravityY, GravityZ float32
	RestitutionThreshold         float32
	HitEventThreshold            float32
	ContactHertz                 float32
	ContactDampingRatio          float32
	ContactSpeed                 float32
	MaximumLinearSpeed           float32
	IsotropicInertiaTolerance    float32
	RestitutionIterations        int32
	WorkerCount                  uint32
	ExpectedWorld0               int32
	StaticShapeCap               int32
	DynamicShapeCap              int32
	StaticBodyCap                int32
	DynamicBodyCap               int32
	ContactCap                   int32
	EnableSleep                  bool
	EnableContinuous             bool
	EnableRestitutionPropagation bool
	HasFrictionCallback          bool
	HasRestitutionCallback       bool
	HasTaskCallbacks             bool
	HasDebugShapeCallbacks       bool
}

type BodyDef struct {
	Type                      int32
	PosX, PosY, PosZ          PosScalar
	RotX, RotY, RotZ, RotW    float32
	LinVelX, LinVelY, LinVelZ float32
	AngVelX, AngVelY, AngVelZ float32
	LinearDamping             float32
	AngularDamping            float32
	GravityScale              float32
	SleepThreshold            float32
	SafetyFactor              float32
	FixedRotation             bool
	EnableSleep               bool
	IsAwake                   bool
	IsBullet                  bool
	IsEnabled                 bool
	AllowFastRotation         bool
	EnableContactRecycling    bool
}

type ShapeDef struct {
	Friction                              float32
	Restitution                           float32
	RollingResistance                     float32
	TangentVelX, TangentVelY, TangentVelZ float32
	UserMaterialID                        uint64
	CustomColor                           uint32
	Density                               float32
	ExplosionScale                        float32
	CategoryBits                          uint64
	MaskBits                              uint64
	GroupIndex                            int32
	IsSensor                              bool
	EnableSensorEvents                    bool
	EnableContactEvents                   bool
	EnableHitEvents                       bool
	EnableCustomFiltering                 bool
	EnablePreSolveEvents                  bool
	InvokeContactCreation                 bool
	UpdateBodyMass                        bool
	EnableSpeculativeContact              bool
	Materials                             []SurfaceMaterial
}

type RayResult struct {
	ShapeIndex1               int32
	ShapeWorld0               uint16
	ShapeGeneration           uint16
	PointX, PointY, PointZ    PosScalar
	NormalX, NormalY, NormalZ float32
	UserMaterialID            uint64
	Fraction                  float32
	TriangleIndex             int32
	ChildIndex                int32
	NodeVisits                int32
	LeafVisits                int32
	Hit                       bool
}

func Version() (major, minor, revision int) {
	var maj, min, rev C.int32_t
	C.box3d_get_version(&maj, &min, &rev)
	return int(maj), int(min), int(rev)
}

func IsDoublePrecision() bool {
	return bool(C.box3d_is_double_precision())
}

func ByteCount() int {
	return int(C.box3d_get_byte_count())
}

func WorldCount() int {
	return int(C.box3d_get_world_count())
}

func MinBoxHalfExtent() float32 {
	return float32(C.box3d_min_box_half_extent())
}

func CreateWorld(d WorldDef) uint32 {
	cdef := C.box3d_world_def{
		gravityX:                     C.float(d.GravityX),
		gravityY:                     C.float(d.GravityY),
		gravityZ:                     C.float(d.GravityZ),
		restitutionThreshold:         C.float(d.RestitutionThreshold),
		hitEventThreshold:            C.float(d.HitEventThreshold),
		contactHertz:                 C.float(d.ContactHertz),
		contactDampingRatio:          C.float(d.ContactDampingRatio),
		contactSpeed:                 C.float(d.ContactSpeed),
		maximumLinearSpeed:           C.float(d.MaximumLinearSpeed),
		isotropicInertiaTolerance:    C.float(d.IsotropicInertiaTolerance),
		restitutionIterations:        C.int32_t(d.RestitutionIterations),
		workerCount:                  C.uint32_t(d.WorkerCount),
		expectedWorld0:               C.int32_t(d.ExpectedWorld0),
		staticShapeCap:               C.int32_t(d.StaticShapeCap),
		dynamicShapeCap:              C.int32_t(d.DynamicShapeCap),
		staticBodyCap:                C.int32_t(d.StaticBodyCap),
		dynamicBodyCap:               C.int32_t(d.DynamicBodyCap),
		contactCap:                   C.int32_t(d.ContactCap),
		enableSleep:                  C.bool(d.EnableSleep),
		enableContinuous:             C.bool(d.EnableContinuous),
		enableRestitutionPropagation: C.bool(d.EnableRestitutionPropagation),
		hasFrictionCallback:          C.bool(d.HasFrictionCallback),
		hasRestitutionCallback:       C.bool(d.HasRestitutionCallback),
		hasTaskCallbacks:             C.bool(d.HasTaskCallbacks),
		hasDebugShapeCallbacks:       C.bool(d.HasDebugShapeCallbacks),
	}
	return uint32(C.box3d_create_world(&cdef))
}

func DestroyWorld(packedWorld uint32) {
	C.box3d_destroy_world(C.uint32_t(packedWorld))
}

func WorldStep(packedWorld uint32, dt float32, substeps int32) bool {
	return bool(C.box3d_world_step(C.uint32_t(packedWorld), C.float(dt), C.int32_t(substeps)))
}

func WorldGetGravity(packedWorld uint32) (gx, gy, gz float32, ok bool) {
	var x, y, z C.float
	if !C.box3d_world_get_gravity(C.uint32_t(packedWorld), &x, &y, &z) {
		return 0, 0, 0, false
	}
	return float32(x), float32(y), float32(z), true
}

func WorldSetGravity(packedWorld uint32, gx, gy, gz float32) bool {
	return bool(C.box3d_world_set_gravity(C.uint32_t(packedWorld), C.float(gx), C.float(gy), C.float(gz)))
}

func WorldGetAwakeBodyCount(packedWorld uint32) (int, bool) {
	var n C.int32_t
	if !C.box3d_world_get_awake_body_count(C.uint32_t(packedWorld), &n) {
		return 0, false
	}
	return int(n), true
}

// WorldGetTransforms reads len(bodies) world transforms into out[:len(bodies)] in one CGo call.
// Returns -1 on success, or the 0-based index of the first invalid body.
func WorldGetTransforms(packedWorld uint32, bodies []BodyHandle, out []Transform) int {
	n := len(bodies)
	if n == 0 {
		return -1
	}
	res := C.box3d_world_get_transforms(
		C.uint32_t(packedWorld),
		(*C.box3d_body_handle)(unsafe.Pointer(&bodies[0])),
		(*C.box3d_transform)(unsafe.Pointer(&out[0])),
		C.int32_t(n),
	)
	return int(res)
}

func WorldCastRayClosest(
	packedWorld uint32,
	ox, oy, oz PosScalar,
	tx, ty, tz float32,
	categoryBits, maskBits uint64,
) (RayResult, bool) {
	var cres C.box3d_ray_result
	ok := C.box3d_world_cast_ray_closest(
		C.uint32_t(packedWorld),
		C.box3d_pos_scalar(ox), C.box3d_pos_scalar(oy), C.box3d_pos_scalar(oz),
		C.float(tx), C.float(ty), C.float(tz),
		C.uint64_t(categoryBits), C.uint64_t(maskBits),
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
		NodeVisits:      int32(cres.nodeVisits),
		LeafVisits:      int32(cres.leafVisits),
		Hit:             bool(cres.hit),
	}, true
}

func CreateBody(packedWorld uint32, d BodyDef) uint64 {
	cdef := C.box3d_body_def{
		_type:                  C.int32_t(d.Type),
		posX:                   C.box3d_pos_scalar(d.PosX),
		posY:                   C.box3d_pos_scalar(d.PosY),
		posZ:                   C.box3d_pos_scalar(d.PosZ),
		rotX:                   C.float(d.RotX),
		rotY:                   C.float(d.RotY),
		rotZ:                   C.float(d.RotZ),
		rotW:                   C.float(d.RotW),
		linVelX:                C.float(d.LinVelX),
		linVelY:                C.float(d.LinVelY),
		linVelZ:                C.float(d.LinVelZ),
		angVelX:                C.float(d.AngVelX),
		angVelY:                C.float(d.AngVelY),
		angVelZ:                C.float(d.AngVelZ),
		linearDamping:          C.float(d.LinearDamping),
		angularDamping:         C.float(d.AngularDamping),
		gravityScale:           C.float(d.GravityScale),
		sleepThreshold:         C.float(d.SleepThreshold),
		safetyFactor:           C.float(d.SafetyFactor),
		fixedRotation:          C.bool(d.FixedRotation),
		enableSleep:            C.bool(d.EnableSleep),
		isAwake:                C.bool(d.IsAwake),
		isBullet:               C.bool(d.IsBullet),
		isEnabled:              C.bool(d.IsEnabled),
		allowFastRotation:      C.bool(d.AllowFastRotation),
		enableContactRecycling: C.bool(d.EnableContactRecycling),
	}
	return uint64(C.box3d_create_body(C.uint32_t(packedWorld), &cdef))
}

func DestroyBody(packedBody uint64) bool {
	return bool(C.box3d_destroy_body(C.uint64_t(packedBody)))
}

func BodyIsValid(packedBody uint64) bool {
	return bool(C.box3d_body_is_valid(C.uint64_t(packedBody)))
}

func BodyGetType(packedBody uint64) (int32, bool) {
	var t C.int32_t
	if !C.box3d_body_get_type(C.uint64_t(packedBody), &t) {
		return 0, false
	}
	return int32(t), true
}

func BodyGetTransform(packedBody uint64) (Transform, bool) {
	var out Transform
	ok := C.box3d_body_get_transform(C.uint64_t(packedBody), (*C.box3d_transform)(unsafe.Pointer(&out)))
	return out, bool(ok)
}

func BodySetTransform(packedBody uint64, px, py, pz PosScalar, qx, qy, qz, qw float32) bool {
	return bool(C.box3d_body_set_transform(
		C.uint64_t(packedBody),
		C.box3d_pos_scalar(px), C.box3d_pos_scalar(py), C.box3d_pos_scalar(pz),
		C.float(qx), C.float(qy), C.float(qz), C.float(qw),
	))
}

func BodySetTargetTransform(packedBody uint64, px, py, pz PosScalar, qx, qy, qz, qw, dt float32, wake bool) bool {
	return bool(C.box3d_body_set_target_transform(
		C.uint64_t(packedBody),
		C.box3d_pos_scalar(px), C.box3d_pos_scalar(py), C.box3d_pos_scalar(pz),
		C.float(qx), C.float(qy), C.float(qz), C.float(qw),
		C.float(dt), C.bool(wake),
	))
}

func BodyGetWorldCenter(packedBody uint64) (px, py, pz PosScalar, ok bool) {
	var x, y, z C.box3d_pos_scalar
	if !C.box3d_body_get_world_center(C.uint64_t(packedBody), &x, &y, &z) {
		return 0, 0, 0, false
	}
	return PosScalar(x), PosScalar(y), PosScalar(z), true
}

func BodyGetLinearVelocity(packedBody uint64) (vx, vy, vz float32, ok bool) {
	var x, y, z C.float
	if !C.box3d_body_get_linear_velocity(C.uint64_t(packedBody), &x, &y, &z) {
		return 0, 0, 0, false
	}
	return float32(x), float32(y), float32(z), true
}

func BodySetLinearVelocity(packedBody uint64, vx, vy, vz float32) bool {
	return bool(C.box3d_body_set_linear_velocity(C.uint64_t(packedBody), C.float(vx), C.float(vy), C.float(vz)))
}

func BodyGetAngularVelocity(packedBody uint64) (wx, wy, wz float32, ok bool) {
	var x, y, z C.float
	if !C.box3d_body_get_angular_velocity(C.uint64_t(packedBody), &x, &y, &z) {
		return 0, 0, 0, false
	}
	return float32(x), float32(y), float32(z), true
}

func BodySetAngularVelocity(packedBody uint64, wx, wy, wz float32) int32 {
	return int32(C.box3d_body_set_angular_velocity(C.uint64_t(packedBody), C.float(wx), C.float(wy), C.float(wz)))
}

func BodyApplyForce(packedBody uint64, fx, fy, fz float32, px, py, pz PosScalar, wake bool) int32 {
	return int32(C.box3d_body_apply_force(
		C.uint64_t(packedBody),
		C.float(fx), C.float(fy), C.float(fz),
		C.box3d_pos_scalar(px), C.box3d_pos_scalar(py), C.box3d_pos_scalar(pz),
		C.bool(wake),
	))
}

func BodyApplyForceToCenter(packedBody uint64, fx, fy, fz float32, wake bool) int32 {
	return int32(C.box3d_body_apply_force_to_center(
		C.uint64_t(packedBody),
		C.float(fx), C.float(fy), C.float(fz),
		C.bool(wake),
	))
}

func BodyApplyTorque(packedBody uint64, tx, ty, tz float32, wake bool) int32 {
	return int32(C.box3d_body_apply_torque(
		C.uint64_t(packedBody),
		C.float(tx), C.float(ty), C.float(tz),
		C.bool(wake),
	))
}

func BodyApplyLinearImpulse(packedBody uint64, ix, iy, iz float32, px, py, pz PosScalar, wake bool) int32 {
	return int32(C.box3d_body_apply_linear_impulse(
		C.uint64_t(packedBody),
		C.float(ix), C.float(iy), C.float(iz),
		C.box3d_pos_scalar(px), C.box3d_pos_scalar(py), C.box3d_pos_scalar(pz),
		C.bool(wake),
	))
}

func BodyApplyLinearImpulseToCenter(packedBody uint64, ix, iy, iz float32, wake bool) int32 {
	return int32(C.box3d_body_apply_linear_impulse_to_center(
		C.uint64_t(packedBody),
		C.float(ix), C.float(iy), C.float(iz),
		C.bool(wake),
	))
}

func BodyApplyAngularImpulse(packedBody uint64, ix, iy, iz float32, wake bool) int32 {
	return int32(C.box3d_body_apply_angular_impulse(
		C.uint64_t(packedBody),
		C.float(ix), C.float(iy), C.float(iz),
		C.bool(wake),
	))
}

func BodyIsAwake(packedBody uint64) (bool, bool) {
	var awake C.bool
	if !C.box3d_body_is_awake(C.uint64_t(packedBody), &awake) {
		return false, false
	}
	return bool(awake), true
}

func BodySetAwake(packedBody uint64, awake bool) bool {
	return bool(C.box3d_body_set_awake(C.uint64_t(packedBody), C.bool(awake)))
}

func BodyGetMass(packedBody uint64) (float32, bool) {
	var m C.float
	if !C.box3d_body_get_mass(C.uint64_t(packedBody), &m) {
		return 0, false
	}
	return float32(m), true
}

func BodyApplyMassFromShapes(packedBody uint64) int32 {
	return int32(C.box3d_body_apply_mass_from_shapes(C.uint64_t(packedBody)))
}

func toCShapeDef(d ShapeDef) (C.box3d_shape_def, *C.box3d_surface_material, C.int32_t) {
	var matPtr *C.box3d_surface_material
	if len(d.Materials) > 0 {
		matPtr = (*C.box3d_surface_material)(unsafe.Pointer(&d.Materials[0]))
	}
	return C.box3d_shape_def{
		friction:                 C.float(d.Friction),
		restitution:              C.float(d.Restitution),
		rollingResistance:        C.float(d.RollingResistance),
		tangentVelX:              C.float(d.TangentVelX),
		tangentVelY:              C.float(d.TangentVelY),
		tangentVelZ:              C.float(d.TangentVelZ),
		userMaterialId:           C.uint64_t(d.UserMaterialID),
		customColor:              C.uint32_t(d.CustomColor),
		density:                  C.float(d.Density),
		explosionScale:           C.float(d.ExplosionScale),
		categoryBits:             C.uint64_t(d.CategoryBits),
		maskBits:                 C.uint64_t(d.MaskBits),
		groupIndex:               C.int32_t(d.GroupIndex),
		isSensor:                 C.bool(d.IsSensor),
		enableSensorEvents:       C.bool(d.EnableSensorEvents),
		enableContactEvents:      C.bool(d.EnableContactEvents),
		enableHitEvents:          C.bool(d.EnableHitEvents),
		enableCustomFiltering:    C.bool(d.EnableCustomFiltering),
		enablePreSolveEvents:     C.bool(d.EnablePreSolveEvents),
		invokeContactCreation:    C.bool(d.InvokeContactCreation),
		updateBodyMass:           C.bool(d.UpdateBodyMass),
		enableSpeculativeContact: C.bool(d.EnableSpeculativeContact),
	}, matPtr, C.int32_t(len(d.Materials))
}

func CreateBoxShape(
	packedBody uint64,
	d ShapeDef,
	hx, hy, hz float32,
	cx, cy, cz float32,
	qx, qy, qz, qw float32,
) (uint64, int32) {
	cdef, matPtr, matCount := toCShapeDef(d)
	var out C.uint64_t
	status := C.box3d_create_box_shape(
		C.uint64_t(packedBody),
		&cdef,
		matPtr, matCount,
		C.float(hx), C.float(hy), C.float(hz),
		C.float(cx), C.float(cy), C.float(cz),
		C.float(qx), C.float(qy), C.float(qz), C.float(qw),
		&out,
	)
	return uint64(out), int32(status)
}

func CreateSphereShape(
	packedBody uint64,
	d ShapeDef,
	cx, cy, cz float32,
	radius float32,
) (uint64, int32) {
	cdef, matPtr, matCount := toCShapeDef(d)
	var out C.uint64_t
	status := C.box3d_create_sphere_shape(
		C.uint64_t(packedBody),
		&cdef,
		matPtr, matCount,
		C.float(cx), C.float(cy), C.float(cz),
		C.float(radius),
		&out,
	)
	return uint64(out), int32(status)
}

func DestroyShape(packedShape uint64, updateBodyMass bool) int32 {
	return int32(C.box3d_destroy_shape(C.uint64_t(packedShape), C.bool(updateBodyMass)))
}

func ShapeIsValid(packedShape uint64) bool {
	return bool(C.box3d_shape_is_valid(C.uint64_t(packedShape)))
}

func ShapeGetType(packedShape uint64) (int32, bool) {
	var t C.int32_t
	if !C.box3d_shape_get_type(C.uint64_t(packedShape), &t) {
		return 0, false
	}
	return int32(t), true
}

func CreateCapsuleShape(
	packedBody uint64,
	d ShapeDef,
	c1x, c1y, c1z float32,
	c2x, c2y, c2z float32,
	radius float32,
) (uint64, int32) {
	cdef, matPtr, matCount := toCShapeDef(d)
	var out C.uint64_t
	status := C.box3d_create_capsule_shape(
		C.uint64_t(packedBody),
		&cdef,
		matPtr, matCount,
		C.float(c1x), C.float(c1y), C.float(c1z),
		C.float(c2x), C.float(c2y), C.float(c2z),
		C.float(radius),
		&out,
	)
	return uint64(out), int32(status)
}

func HullBuildAt(slot int32, points []Vec3, maxVertices int32) bool {
	if len(points) < 4 {
		return false
	}
	return bool(C.box3d_hull_build_at(
		C.int32_t(slot),
		(*C.box3d_vec3)(unsafe.Pointer(&points[0])),
		C.int32_t(len(points)),
		C.int32_t(maxVertices),
	))
}

func HullFreeAt(slot int32) {
	C.box3d_hull_free_at(C.int32_t(slot))
}

func HullGetStats(slot int32) (vertexCount, faceCount int, volume float32, ok bool) {
	var vc, fc C.int32_t
	var vol C.float
	if !C.box3d_hull_get_stats(C.int32_t(slot), &vc, &fc, &vol) {
		return 0, 0, 0, false
	}
	return int(vc), int(fc), float32(vol), true
}

func CreateHullShape(packedBody uint64, d ShapeDef, hullSlot int32) (uint64, int32) {
	cdef, matPtr, matCount := toCShapeDef(d)
	var out C.uint64_t
	status := C.box3d_create_hull_shape(
		C.uint64_t(packedBody),
		&cdef,
		matPtr, matCount,
		C.int32_t(hullSlot),
		&out,
	)
	return uint64(out), int32(status)
}

func CreateTransformedHullShape(
	packedBody uint64,
	d ShapeDef,
	hullSlot int32,
	ox, oy, oz float32,
	qx, qy, qz, qw float32,
	sx, sy, sz float32,
) (uint64, int32) {
	cdef, matPtr, matCount := toCShapeDef(d)
	var out C.uint64_t
	status := C.box3d_create_transformed_hull_shape(
		C.uint64_t(packedBody),
		&cdef,
		matPtr, matCount,
		C.int32_t(hullSlot),
		C.float(ox), C.float(oy), C.float(oz),
		C.float(qx), C.float(qy), C.float(qz), C.float(qw),
		C.float(sx), C.float(sy), C.float(sz),
		&out,
	)
	return uint64(out), int32(status)
}

func MeshBuildAt(
	slot int32,
	vertices []Vec3,
	indices []uint32,
	materialIndices []uint8,
	weldTolerance float32,
	weldVertices bool,
	useMedianSplit bool,
	identifyEdges bool,
	clockWiseWinding bool,
) bool {
	if len(vertices) < 3 || len(indices) < 3 || len(indices)%3 != 0 {
		return false
	}
	var matPtr *C.uint8_t
	if len(materialIndices) > 0 {
		matPtr = (*C.uint8_t)(unsafe.Pointer(&materialIndices[0]))
	}
	return bool(C.box3d_mesh_build_at(
		C.int32_t(slot),
		(*C.box3d_vec3)(unsafe.Pointer(&vertices[0])),
		C.int32_t(len(vertices)),
		(*C.int32_t)(unsafe.Pointer(&indices[0])),
		C.int32_t(len(indices)/3),
		matPtr,
		C.float(weldTolerance),
		C.bool(weldVertices),
		C.bool(useMedianSplit),
		C.bool(identifyEdges),
		C.bool(clockWiseWinding),
	))
}

func MeshFreeAt(slot int32) {
	C.box3d_mesh_free_at(C.int32_t(slot))
}

func MeshGetStats(slot int32) (vertexCount, triangleCount int, ok bool) {
	var vc, tc C.int32_t
	if !C.box3d_mesh_get_stats(C.int32_t(slot), &vc, &tc) {
		return 0, 0, false
	}
	return int(vc), int(tc), true
}

func CreateMeshShape(
	packedBody uint64,
	d ShapeDef,
	meshSlot int32,
	sx, sy, sz float32,
) (uint64, int32) {
	cdef, matPtr, matCount := toCShapeDef(d)
	var out C.uint64_t
	status := C.box3d_create_mesh_shape(
		C.uint64_t(packedBody),
		&cdef,
		matPtr, matCount,
		C.int32_t(meshSlot),
		C.float(sx), C.float(sy), C.float(sz),
		&out,
	)
	return uint64(out), int32(status)
}

func HeightFieldBuildAt(
	slot int32,
	countX, countZ int32,
	heights []float32,
	materialIndices []uint8,
	sx, sy, sz float32,
	minHeight, maxHeight float32,
	clockwiseWinding bool,
) bool {
	if len(heights) < 4 {
		return false
	}
	var matPtr *C.uint8_t
	if len(materialIndices) > 0 {
		matPtr = (*C.uint8_t)(unsafe.Pointer(&materialIndices[0]))
	}
	return bool(C.box3d_height_field_build_at(
		C.int32_t(slot),
		C.int32_t(countX),
		C.int32_t(countZ),
		(*C.float)(unsafe.Pointer(&heights[0])),
		matPtr,
		C.float(sx), C.float(sy), C.float(sz),
		C.float(minHeight),
		C.float(maxHeight),
		C.bool(clockwiseWinding),
	))
}

func HeightFieldFreeAt(slot int32) {
	C.box3d_height_field_free_at(C.int32_t(slot))
}

func HeightFieldGetCounts(slot int32) (countX, countZ int, ok bool) {
	var cx, cz C.int32_t
	if !C.box3d_height_field_get_counts(C.int32_t(slot), &cx, &cz) {
		return 0, 0, false
	}
	return int(cx), int(cz), true
}

func CreateHeightFieldShape(packedBody uint64, d ShapeDef, hfSlot int32) (uint64, int32) {
	cdef, matPtr, matCount := toCShapeDef(d)
	var out C.uint64_t
	status := C.box3d_create_height_field_shape(
		C.uint64_t(packedBody),
		&cdef,
		matPtr, matCount,
		C.int32_t(hfSlot),
		&out,
	)
	return uint64(out), int32(status)
}

func ShapeGetBody(packedShape uint64) (uint64, bool) {
	var out C.uint64_t
	if !C.box3d_shape_get_body(C.uint64_t(packedShape), &out) {
		return 0, false
	}
	return uint64(out), true
}

func ShapeGetDensity(packedShape uint64) (float32, bool) {
	var d C.float
	if !C.box3d_shape_get_density(C.uint64_t(packedShape), &d) {
		return 0, false
	}
	return float32(d), true
}

func ShapeGetFriction(packedShape uint64) (float32, bool) {
	var f C.float
	if !C.box3d_shape_get_friction(C.uint64_t(packedShape), &f) {
		return 0, false
	}
	return float32(f), true
}

func ShapeSetFriction(packedShape uint64, friction float32) bool {
	return bool(C.box3d_shape_set_friction(C.uint64_t(packedShape), C.float(friction)))
}

func ShapeGetRestitution(packedShape uint64) (float32, bool) {
	var r C.float
	if !C.box3d_shape_get_restitution(C.uint64_t(packedShape), &r) {
		return 0, false
	}
	return float32(r), true
}

func ShapeSetRestitution(packedShape uint64, restitution float32) bool {
	return bool(C.box3d_shape_set_restitution(C.uint64_t(packedShape), C.float(restitution)))
}

func WorldGetHitEventThreshold(packedWorld uint32) (float32, bool) {
	var v C.float
	if !C.box3d_world_get_hit_event_threshold(C.uint32_t(packedWorld), &v) {
		return 0, false
	}
	return float32(v), true
}

func WorldSetHitEventThreshold(packedWorld uint32, value float32) bool {
	return bool(C.box3d_world_set_hit_event_threshold(C.uint32_t(packedWorld), C.float(value)))
}

func WorldReadBodyEvents(packedWorld uint32, out []BodyMoveEvent) (int, bool) {
	var ptr *C.box3d_body_move_event
	if len(out) > 0 {
		ptr = (*C.box3d_body_move_event)(unsafe.Pointer(&out[0]))
	}
	total := int32(C.box3d_world_read_body_events(C.uint32_t(packedWorld), ptr, C.int32_t(len(out))))
	if total < 0 {
		return 0, false
	}
	return int(total), true
}

func WorldReadSensorEvents(packedWorld uint32, outBegin, outEnd []SensorTouchEvent) (beginTotal, endTotal int, ok bool) {
	var bPtr, ePtr *C.box3d_sensor_touch_event
	if len(outBegin) > 0 {
		bPtr = (*C.box3d_sensor_touch_event)(unsafe.Pointer(&outBegin[0]))
	}
	if len(outEnd) > 0 {
		ePtr = (*C.box3d_sensor_touch_event)(unsafe.Pointer(&outEnd[0]))
	}
	packed := int64(C.box3d_world_read_sensor_events(
		C.uint32_t(packedWorld),
		bPtr, C.int32_t(len(outBegin)),
		ePtr, C.int32_t(len(outEnd)),
	))
	if packed < 0 {
		return 0, 0, false
	}
	return int(int32(packed >> 32)), int(int32(uint32(packed))), true
}

func WorldReadContactEvents(
	packedWorld uint32,
	outBegin, outEnd []ContactTouchEvent,
	outHit []ContactHitEvent,
) (beginTotal, endTotal, hitTotal int, ok bool) {
	var bPtr, ePtr *C.box3d_contact_touch_event
	var hPtr *C.box3d_contact_hit_event
	if len(outBegin) > 0 {
		bPtr = (*C.box3d_contact_touch_event)(unsafe.Pointer(&outBegin[0]))
	}
	if len(outEnd) > 0 {
		ePtr = (*C.box3d_contact_touch_event)(unsafe.Pointer(&outEnd[0]))
	}
	if len(outHit) > 0 {
		hPtr = (*C.box3d_contact_hit_event)(unsafe.Pointer(&outHit[0]))
	}
	res := C.box3d_world_read_contact_events(
		C.uint32_t(packedWorld),
		bPtr, C.int32_t(len(outBegin)),
		ePtr, C.int32_t(len(outEnd)),
		hPtr, C.int32_t(len(outHit)),
	)
	if res.ok == 0 {
		return 0, 0, 0, false
	}
	return int(res.beginTotal), int(res.endTotal), int(res.hitTotal), true
}

func BodyEnableHitEvents(packedBody uint64, enable bool) bool {
	return bool(C.box3d_body_enable_hit_events(C.uint64_t(packedBody), C.bool(enable)))
}

func BodyGetShapeCount(packedBody uint64) (int, bool) {
	var n C.int32_t
	if !C.box3d_body_get_shape_count(C.uint64_t(packedBody), &n) {
		return 0, false
	}
	return int(n), true
}

func BodyReadShapes(packedBody uint64, worldGen uint16, out []ShapeHandle) (int, bool) {
	var ptr *C.box3d_shape_handle
	if len(out) > 0 {
		ptr = (*C.box3d_shape_handle)(unsafe.Pointer(&out[0]))
	}
	total := int32(C.box3d_body_read_shapes(C.uint64_t(packedBody), C.uint16_t(worldGen), ptr, C.int32_t(len(out))))
	if total < 0 {
		return 0, false
	}
	return int(total), true
}

func BodyGetContactCapacity(packedBody uint64) (int, bool) {
	var n C.int32_t
	if !C.box3d_body_get_contact_capacity(C.uint64_t(packedBody), &n) {
		return 0, false
	}
	return int(n), true
}

func BodyReadContactData(
	packedBody uint64,
	worldGen uint16,
	outHeaders []ContactHeader,
	outManifolds []Manifold,
) (totalContacts, totalManifolds int, ok bool) {
	var hPtr *C.box3d_contact_header
	var mPtr *C.box3d_manifold
	if len(outHeaders) > 0 {
		hPtr = (*C.box3d_contact_header)(unsafe.Pointer(&outHeaders[0]))
	}
	if len(outManifolds) > 0 {
		mPtr = (*C.box3d_manifold)(unsafe.Pointer(&outManifolds[0]))
	}
	packed := int64(C.box3d_body_read_contact_data(
		C.uint64_t(packedBody),
		C.uint16_t(worldGen),
		hPtr, C.int32_t(len(outHeaders)),
		mPtr, C.int32_t(len(outManifolds)),
	))
	if packed < 0 {
		return 0, 0, false
	}
	return int(int32(packed >> 32)), int(int32(uint32(packed))), true
}

func ShapeIsSensor(packedShape uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_shape_is_sensor(C.uint64_t(packedShape), &v) {
		return false, false
	}
	return bool(v), true
}

func ShapeEnableSensorEvents(packedShape uint64, enable bool) bool {
	return bool(C.box3d_shape_enable_sensor_events(C.uint64_t(packedShape), C.bool(enable)))
}

func ShapeAreSensorEventsEnabled(packedShape uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_shape_are_sensor_events_enabled(C.uint64_t(packedShape), &v) {
		return false, false
	}
	return bool(v), true
}

func ShapeEnableContactEvents(packedShape uint64, enable bool) bool {
	return bool(C.box3d_shape_enable_contact_events(C.uint64_t(packedShape), C.bool(enable)))
}

func ShapeAreContactEventsEnabled(packedShape uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_shape_are_contact_events_enabled(C.uint64_t(packedShape), &v) {
		return false, false
	}
	return bool(v), true
}

func ShapeEnableHitEvents(packedShape uint64, enable bool) bool {
	return bool(C.box3d_shape_enable_hit_events(C.uint64_t(packedShape), C.bool(enable)))
}

func ShapeAreHitEventsEnabled(packedShape uint64) (bool, bool) {
	var v C.bool
	if !C.box3d_shape_are_hit_events_enabled(C.uint64_t(packedShape), &v) {
		return false, false
	}
	return bool(v), true
}

func ShapeGetSensorCapacity(packedShape uint64) (int, bool) {
	var n C.int32_t
	if !C.box3d_shape_get_sensor_capacity(C.uint64_t(packedShape), &n) {
		return 0, false
	}
	return int(n), true
}

func ShapeReadSensorOverlaps(packedShape uint64, worldGen uint16, out []ShapeHandle) (int, bool) {
	var ptr *C.box3d_shape_handle
	if len(out) > 0 {
		ptr = (*C.box3d_shape_handle)(unsafe.Pointer(&out[0]))
	}
	total := int32(C.box3d_shape_read_sensor_overlaps(C.uint64_t(packedShape), C.uint16_t(worldGen), ptr, C.int32_t(len(out))))
	if total < 0 {
		return 0, false
	}
	return int(total), true
}

func ShapeGetContactCapacity(packedShape uint64) (int, bool) {
	var n C.int32_t
	if !C.box3d_shape_get_contact_capacity(C.uint64_t(packedShape), &n) {
		return 0, false
	}
	return int(n), true
}

func ShapeReadContactData(
	packedShape uint64,
	worldGen uint16,
	outHeaders []ContactHeader,
	outManifolds []Manifold,
) (totalContacts, totalManifolds int, ok bool) {
	var hPtr *C.box3d_contact_header
	var mPtr *C.box3d_manifold
	if len(outHeaders) > 0 {
		hPtr = (*C.box3d_contact_header)(unsafe.Pointer(&outHeaders[0]))
	}
	if len(outManifolds) > 0 {
		mPtr = (*C.box3d_manifold)(unsafe.Pointer(&outManifolds[0]))
	}
	packed := int64(C.box3d_shape_read_contact_data(
		C.uint64_t(packedShape),
		C.uint16_t(worldGen),
		hPtr, C.int32_t(len(outHeaders)),
		mPtr, C.int32_t(len(outManifolds)),
	))
	if packed < 0 {
		return 0, 0, false
	}
	return int(int32(packed >> 32)), int(int32(uint32(packed))), true
}

func ContactIsValid(index1 int32, world0 uint16, generation uint32) bool {
	return bool(C.box3d_contact_is_valid(C.int32_t(index1), C.uint16_t(world0), C.uint32_t(generation)))
}

func fromCShapeHandle(h C.box3d_shape_handle) ShapeHandle {
	return ShapeHandle{
		Index1:     int32(h.index1),
		World0:     uint16(h.world0),
		Generation: uint16(h.generation),
		WorldGen:   uint16(h.worldGen),
		Pad:        uint16(h.pad),
	}
}

func ContactReadData(
	index1 int32,
	world0 uint16,
	generation uint32,
	worldGen uint16,
	outManifolds []Manifold,
) (shapeA, shapeB ShapeHandle, totalManifolds int, ok bool) {
	var mPtr *C.box3d_manifold
	if len(outManifolds) > 0 {
		mPtr = (*C.box3d_manifold)(unsafe.Pointer(&outManifolds[0]))
	}
	res := C.box3d_contact_read_data(
		C.int32_t(index1),
		C.uint16_t(world0),
		C.uint32_t(generation),
		C.uint16_t(worldGen),
		mPtr, C.int32_t(len(outManifolds)),
	)
	if res.ok == 0 {
		return ShapeHandle{}, ShapeHandle{}, 0, false
	}
	return fromCShapeHandle(res.shapeA), fromCShapeHandle(res.shapeB), int(res.totalManifolds), true
}

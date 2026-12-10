//go:build cgo && !js

package box3d

import (
	"unsafe"

	"nimbleterminal.dev/box3d-go/internal/box3dc"
)

var (
	_ [unsafe.Sizeof(Joint{}) - unsafe.Sizeof(box3dc.JointHandle{})]byte
	_ [unsafe.Sizeof(box3dc.JointHandle{}) - unsafe.Sizeof(Joint{})]byte
	_ [unsafe.Sizeof(AABB{}) - unsafe.Sizeof(box3dc.AABB{})]byte
	_ [unsafe.Sizeof(box3dc.AABB{}) - unsafe.Sizeof(AABB{})]byte
	_ [unsafe.Sizeof(Matrix3{}) - unsafe.Sizeof(box3dc.Matrix3{})]byte
	_ [unsafe.Sizeof(box3dc.Matrix3{}) - unsafe.Sizeof(Matrix3{})]byte
	_ [unsafe.Sizeof(MassData{}) - unsafe.Sizeof(box3dc.MassData{})]byte
	_ [unsafe.Sizeof(box3dc.MassData{}) - unsafe.Sizeof(MassData{})]byte
	_ [unsafe.Sizeof(Profile{}) - unsafe.Sizeof(box3dc.Profile{})]byte
	_ [unsafe.Sizeof(box3dc.Profile{}) - unsafe.Sizeof(Profile{})]byte
)

func init() {
	box3dc.RegisterHostCallback(func(kind, ctxOrWorld0 int32, payload unsafe.Pointer, payloadSize int32) int32 {
		var buf []byte
		if payload != nil && payloadSize > 0 {
			buf = unsafe.Slice((*byte)(payload), int(payloadSize))
		}
		return dispatchHostCallback(kind, ctxOrWorld0, buf)
	})
}

func fromCSurfaceMaterial(m box3dc.SurfaceMaterial) SurfaceMaterial {
	return SurfaceMaterial{
		Friction:          m.Friction,
		Restitution:       m.Restitution,
		RollingResistance: m.RollingResistance,
		TangentVelocity:   Vec3{X: m.TangentVelX, Y: m.TangentVelY, Z: m.TangentVelZ},
		UserMaterialID:    m.UserMaterialID,
		CustomColor:       m.CustomColor,
	}
}

func backendRunTask(fnPtr, ctxPtr uint64)              { box3dc.RunTask(fnPtr, ctxPtr) }
func backendSetLengthUnitsPerMeter(lu float32)         { box3dc.SetLengthUnitsPerMeter(lu) }
func backendGetLengthUnitsPerMeter() float32           { return box3dc.GetLengthUnitsPerMeter() }
func backendSetStallThreshold(s float32)               { box3dc.SetStallThreshold(s) }
func backendGetStallThreshold() float32                { return box3dc.GetStallThreshold() }
func backendWorldCount() int                           { return box3dc.WorldCount() }
func backendMaxWorldCount() int                        { return box3dc.GetMaxWorldCount() }
func backendSetAssertEnabled(enable bool)              { box3dc.SetAssertEnabled(enable) }
func backendSetLogEnabled(enable bool)                 { box3dc.SetLogEnabled(enable) }
func backendSetAllocatorHooksEnabled(e bool) bool      { return box3dc.SetAllocatorHooksEnabled(e) }
func backendGetTicks() uint64                          { return box3dc.GetTicks() }
func backendGetMilliseconds(ticks uint64) float32      { return box3dc.GetMilliseconds(ticks) }
func backendGetMillisecondsAndReset(t *uint64) float32 { return box3dc.GetMillisecondsAndReset(t) }
func backendYield()                                    { box3dc.Yield() }
func backendSleep(ms int)                              { box3dc.Sleep(ms) }
func backendHash(seed uint32, data []byte) uint32      { return box3dc.Hash(seed, data) }

func backendWorldGetBounds(wid uint32) (AABB, error) {
	b, ok := box3dc.WorldGetBounds(wid)
	if !ok {
		return AABB{}, ErrInvalidWorld
	}
	return *(*AABB)(unsafe.Pointer(&b)), nil
}

func backendWorldEnableSleeping(wid uint32, flag bool) error {
	if !box3dc.WorldEnableSleeping(wid, flag) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldIsSleepingEnabled(wid uint32) (bool, error) {
	v, ok := box3dc.WorldIsSleepingEnabled(wid)
	if !ok {
		return false, ErrInvalidWorld
	}
	return v, nil
}

func backendWorldEnableContinuous(wid uint32, flag bool) error {
	if !box3dc.WorldEnableContinuous(wid, flag) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldIsContinuousEnabled(wid uint32) (bool, error) {
	v, ok := box3dc.WorldIsContinuousEnabled(wid)
	if !ok {
		return false, ErrInvalidWorld
	}
	return v, nil
}

func backendWorldSetRestitutionThreshold(wid uint32, v float32) error {
	if !box3dc.WorldSetRestitutionThreshold(wid, v) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetRestitutionThreshold(wid uint32) (float32, error) {
	v, ok := box3dc.WorldGetRestitutionThreshold(wid)
	if !ok {
		return 0, ErrInvalidWorld
	}
	return v, nil
}

func backendWorldSetContactTuning(wid uint32, hertz, damping, speed float32) error {
	if !box3dc.WorldSetContactTuning(wid, hertz, damping, speed) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldSetContactRecycleDistance(wid uint32, dist float32) error {
	if !box3dc.WorldSetContactRecycleDistance(wid, dist) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetContactRecycleDistance(wid uint32) (float32, error) {
	v, ok := box3dc.WorldGetContactRecycleDistance(wid)
	if !ok {
		return 0, ErrInvalidWorld
	}
	return v, nil
}

func backendWorldSetMaximumLinearSpeed(wid uint32, speed float32) error {
	if !box3dc.WorldSetMaximumLinearSpeed(wid, speed) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetMaximumLinearSpeed(wid uint32) (float32, error) {
	v, ok := box3dc.WorldGetMaximumLinearSpeed(wid)
	if !ok {
		return 0, ErrInvalidWorld
	}
	return v, nil
}

func backendWorldEnableWarmStarting(wid uint32, flag bool) error {
	if !box3dc.WorldEnableWarmStarting(wid, flag) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldIsWarmStartingEnabled(wid uint32) (bool, error) {
	v, ok := box3dc.WorldIsWarmStartingEnabled(wid)
	if !ok {
		return false, ErrInvalidWorld
	}
	return v, nil
}

func backendWorldEnableSpeculative(wid uint32, flag bool) error {
	if !box3dc.WorldEnableSpeculative(wid, flag) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetProfile(wid uint32) (Profile, error) {
	p, ok := box3dc.WorldGetProfile(wid)
	if !ok {
		return Profile{}, ErrInvalidWorld
	}
	return *(*Profile)(unsafe.Pointer(&p)), nil
}

func backendWorldGetCounters(wid uint32) (Counters, error) {
	c, ok := box3dc.WorldGetCounters(wid)
	if !ok {
		return Counters{}, ErrInvalidWorld
	}
	out := Counters{
		BodyCount:            int(c.BodyCount),
		ShapeCount:           int(c.ShapeCount),
		ContactCount:         int(c.ContactCount),
		JointCount:           int(c.JointCount),
		IslandCount:          int(c.IslandCount),
		StackUsed:            int(c.StackUsed),
		ArenaCapacity:        int(c.ArenaCapacity),
		StaticTreeHeight:     int(c.StaticTreeHeight),
		TreeHeight:           int(c.TreeHeight),
		SATCallCount:         int(c.SATCallCount),
		SATCacheHitCount:     int(c.SATCacheHitCount),
		ByteCount:            int(c.ByteCount),
		TaskCount:            int(c.TaskCount),
		AwakeContactCount:    int(c.AwakeContactCount),
		RecycledContactCount: int(c.RecycledContactCount),
		DistanceIterations:   int(c.DistanceIterations),
		PushBackIterations:   int(c.PushBackIterations),
		RootIterations:       int(c.RootIterations),
	}
	for i, v := range c.ColorCounts {
		out.ColorCounts[i] = int(v)
	}
	for i, v := range c.ManifoldCounts {
		out.ManifoldCounts[i] = int(v)
	}
	return out, nil
}

func backendWorldGetMaxCapacity(wid uint32) (WorldCapacity, error) {
	c, ok := box3dc.WorldGetMaxCapacity(wid)
	if !ok {
		return WorldCapacity{}, ErrInvalidWorld
	}
	return WorldCapacity{
		StaticShapeCount:  int(c.StaticShapeCount),
		DynamicShapeCount: int(c.DynamicShapeCount),
		StaticBodyCount:   int(c.StaticBodyCount),
		DynamicBodyCount:  int(c.DynamicBodyCount),
		ContactCount:      int(c.ContactCount),
	}, nil
}

func backendWorldSetWorkerCount(wid uint32, count int) error {
	if !box3dc.WorldSetWorkerCount(wid, int32(count)) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetWorkerCount(wid uint32) (int, error) {
	n, ok := box3dc.WorldGetWorkerCount(wid)
	if !ok {
		return 0, ErrInvalidWorld
	}
	return n, nil
}

func backendWorldSetCustomFilterEnabled(wid uint32, enable bool) error {
	if !box3dc.WorldSetCustomFilterEnabled(wid, enable) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldSetPreSolveEnabled(wid uint32, enable bool) error {
	if !box3dc.WorldSetPreSolveEnabled(wid, enable) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldSetFrictionCallbackEnabled(wid uint32, enable bool) error {
	if !box3dc.WorldSetFrictionCallbackEnabled(wid, enable) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldSetRestitutionCallbackEnabled(wid uint32, enable bool) error {
	if !box3dc.WorldSetRestitutionCallbackEnabled(wid, enable) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldExplode(wid uint32, def ExplosionDef) error {
	if !box3dc.WorldExplode(wid, def.MaskBits, def.Position.X, def.Position.Y, def.Position.Z, def.Radius, def.Falloff, def.ImpulsePerArea) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldRebuildStaticTree(wid uint32) error {
	if !box3dc.WorldRebuildStaticTree(wid) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldDumpMemoryStats(wid uint32) error {
	if !box3dc.WorldDumpMemoryStats(wid) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldDumpShapeBounds(wid uint32, bodyType int32) error {
	if !box3dc.WorldDumpShapeBounds(wid, bodyType) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldDumpAwake(wid uint32) error {
	if !box3dc.WorldDumpAwake(wid) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldDump(wid uint32) error {
	if !box3dc.WorldDump(wid) {
		return ErrInvalidWorld
	}
	return nil
}

// Body extensions

func backendBodySetType(packed uint64, bodyType int32) error {
	switch box3dc.BodySetType(packed, bodyType) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusStaticRequired:
		return ErrStaticBodyRequired
	case box3dc.StatusInvalidConfig:
		return ErrInvalidConfig
	case box3dc.StatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidBody
	}
}

func backendBodySetName(packed uint64, name string) error {
	if !box3dc.BodySetName(packed, name) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetName(packed uint64) (string, error) {
	s, ok := box3dc.BodyGetName(packed)
	if !ok {
		return "", ErrInvalidBody
	}
	return s, nil
}

func backendBodyGetLocalPoint(packed uint64, wp Pos) (Vec3, error) {
	v, ok := box3dc.BodyGetLocalPoint(packed, wp.X, wp.Y, wp.Z)
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, nil
}

func backendBodyGetWorldPoint(packed uint64, lp Vec3) (Pos, error) {
	x, y, z, ok := box3dc.BodyGetWorldPoint(packed, lp.X, lp.Y, lp.Z)
	if !ok {
		return Pos{}, ErrInvalidBody
	}
	return Pos{X: x, Y: y, Z: z}, nil
}

func backendBodyGetLocalVector(packed uint64, wv Vec3) (Vec3, error) {
	v, ok := box3dc.BodyGetLocalVector(packed, wv.X, wv.Y, wv.Z)
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, nil
}

func backendBodyGetWorldVector(packed uint64, lv Vec3) (Vec3, error) {
	v, ok := box3dc.BodyGetWorldVector(packed, lv.X, lv.Y, lv.Z)
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, nil
}

func backendBodyGetLocalPointVelocity(packed uint64, lp Vec3) (Vec3, error) {
	v, ok := box3dc.BodyGetLocalPointVelocity(packed, lp.X, lp.Y, lp.Z)
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, nil
}

func backendBodyGetWorldPointVelocity(packed uint64, wp Pos) (Vec3, error) {
	v, ok := box3dc.BodyGetWorldPointVelocity(packed, wp.X, wp.Y, wp.Z)
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, nil
}

func backendBodyGetLocalRotationalInertia(packed uint64) (Matrix3, error) {
	m, ok := box3dc.BodyGetLocalRotationalInertia(packed)
	if !ok {
		return Matrix3{}, ErrInvalidBody
	}
	return *(*Matrix3)(unsafe.Pointer(&m)), nil
}

func backendBodyGetInverseMass(packed uint64) (float32, error) {
	v, ok := box3dc.BodyGetInverseMass(packed)
	if !ok {
		return 0, ErrInvalidBody
	}
	return v, nil
}

func backendBodyGetWorldInverseRotationalInertia(packed uint64) (Matrix3, error) {
	m, ok := box3dc.BodyGetWorldInverseRotationalInertia(packed)
	if !ok {
		return Matrix3{}, ErrInvalidBody
	}
	return *(*Matrix3)(unsafe.Pointer(&m)), nil
}

func backendBodyGetLocalCenterOfMass(packed uint64) (Vec3, error) {
	v, ok := box3dc.BodyGetLocalCenterOfMass(packed)
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, nil
}

func backendBodyGetMassData(packed uint64) (MassData, error) {
	md, ok := box3dc.BodyGetMassData(packed)
	if !ok {
		return MassData{}, ErrInvalidBody
	}
	return *(*MassData)(unsafe.Pointer(&md)), nil
}

func backendBodySetMassData(packed uint64, md MassData) error {
	switch box3dc.BodySetMassData(packed, *(*box3dc.MassData)(unsafe.Pointer(&md))) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusInvalidConfig:
		return ErrInvalidConfig
	case box3dc.StatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidBody
	}
}

func backendBodyGetLinearDamping(packed uint64) (float32, error) {
	v, ok := box3dc.BodyGetLinearDamping(packed)
	if !ok {
		return 0, ErrInvalidBody
	}
	return v, nil
}

func backendBodySetLinearDamping(packed uint64, d float32) error {
	if !box3dc.BodySetLinearDamping(packed, d) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetAngularDamping(packed uint64) (float32, error) {
	v, ok := box3dc.BodyGetAngularDamping(packed)
	if !ok {
		return 0, ErrInvalidBody
	}
	return v, nil
}

func backendBodySetAngularDamping(packed uint64, d float32) error {
	if !box3dc.BodySetAngularDamping(packed, d) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetGravityScale(packed uint64) (float32, error) {
	v, ok := box3dc.BodyGetGravityScale(packed)
	if !ok {
		return 0, ErrInvalidBody
	}
	return v, nil
}

func backendBodySetGravityScale(packed uint64, s float32) error {
	if !box3dc.BodySetGravityScale(packed, s) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyEnableSleep(packed uint64, e bool) error {
	if !box3dc.BodyEnableSleep(packed, e) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyIsSleepEnabled(packed uint64) (bool, error) {
	v, ok := box3dc.BodyIsSleepEnabled(packed)
	if !ok {
		return false, ErrInvalidBody
	}
	return v, nil
}

func backendBodyGetSleepThreshold(packed uint64) (float32, error) {
	v, ok := box3dc.BodyGetSleepThreshold(packed)
	if !ok {
		return 0, ErrInvalidBody
	}
	return v, nil
}

func backendBodySetSleepThreshold(packed uint64, t float32) error {
	if !box3dc.BodySetSleepThreshold(packed, t) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyIsEnabled(packed uint64) (bool, error) {
	v, ok := box3dc.BodyIsEnabled(packed)
	if !ok {
		return false, ErrInvalidBody
	}
	return v, nil
}

func backendBodyDisable(packed uint64) error {
	if !box3dc.BodyDisable(packed) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyEnable(packed uint64) error {
	if !box3dc.BodyEnable(packed) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetMotionLocks(packed uint64) (uint8, error) {
	m, ok := box3dc.BodyGetMotionLocks(packed)
	if !ok {
		return 0, ErrInvalidBody
	}
	return m, nil
}

func backendBodySetMotionLocks(packed uint64, mask uint8) error {
	switch box3dc.BodySetMotionLocks(packed, mask) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidBody
	}
}

func backendBodyIsBullet(packed uint64) (bool, error) {
	v, ok := box3dc.BodyIsBullet(packed)
	if !ok {
		return false, ErrInvalidBody
	}
	return v, nil
}

func backendBodySetBullet(packed uint64, flag bool) error {
	if !box3dc.BodySetBullet(packed, flag) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyEnableContactRecycling(packed uint64, flag bool) error {
	if !box3dc.BodyEnableContactRecycling(packed, flag) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyIsContactRecyclingEnabled(packed uint64) (bool, error) {
	v, ok := box3dc.BodyIsContactRecyclingEnabled(packed)
	if !ok {
		return false, ErrInvalidBody
	}
	return v, nil
}

func backendBodyComputeAABB(packed uint64) (AABB, error) {
	b, ok := box3dc.BodyComputeAABB(packed)
	if !ok {
		return AABB{}, ErrInvalidBody
	}
	return *(*AABB)(unsafe.Pointer(&b)), nil
}

func backendBodyGetClosestPoint(packed uint64, t Vec3) (Vec3, float32, error) {
	pt, dist, ok := box3dc.BodyGetClosestPoint(packed, t.X, t.Y, t.Z)
	if !ok {
		return Vec3{}, 0, ErrInvalidBody
	}
	return Vec3{X: pt.X, Y: pt.Y, Z: pt.Z}, dist, nil
}

// Shape extensions

func backendShapeSetDensity(packed uint64, density float32, updateMass bool) error {
	switch box3dc.ShapeSetDensity(packed, density, updateMass) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidShape
	}
}

func backendShapeGetSurfaceMaterial(packed uint64) (SurfaceMaterial, error) {
	m, st := box3dc.ShapeGetSurfaceMaterial(packed)
	switch st {
	case box3dc.StatusOK:
		return fromCSurfaceMaterial(m), nil
	case box3dc.StatusTypeMismatch:
		return SurfaceMaterial{}, ErrShapeTypeMismatch
	default:
		return SurfaceMaterial{}, ErrInvalidShape
	}
}

func backendShapeSetSurfaceMaterial(packed uint64, mat SurfaceMaterial) error {
	switch box3dc.ShapeSetSurfaceMaterial(packed, toCSurfaceMaterial(mat)) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusTypeMismatch:
		return ErrShapeTypeMismatch
	default:
		return ErrInvalidShape
	}
}

func backendShapeGetMeshMaterialCount(packed uint64) (int, error) {
	n, ok := box3dc.ShapeGetMeshMaterialCount(packed)
	if !ok {
		return 0, ErrInvalidShape
	}
	return n, nil
}

func backendShapeGetMeshSurfaceMaterial(packed uint64, idx int32) (SurfaceMaterial, error) {
	m, st := box3dc.ShapeGetMeshSurfaceMaterial(packed, idx)
	switch st {
	case box3dc.StatusOK:
		return fromCSurfaceMaterial(m), nil
	case box3dc.StatusInvalidConfig:
		return SurfaceMaterial{}, ErrInvalidConfig
	default:
		return SurfaceMaterial{}, ErrInvalidShape
	}
}

func backendShapeSetMeshMaterial(packed uint64, idx int32, mat SurfaceMaterial) error {
	switch box3dc.ShapeSetMeshMaterial(packed, idx, toCSurfaceMaterial(mat)) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusTypeMismatch:
		return ErrShapeTypeMismatch
	case box3dc.StatusInvalidConfig:
		return ErrInvalidConfig
	default:
		return ErrInvalidShape
	}
}

func backendShapeGetFilter(packed uint64) (Filter, error) {
	cat, mask, group, ok := box3dc.ShapeGetFilter(packed)
	if !ok {
		return Filter{}, ErrInvalidShape
	}
	return Filter{CategoryBits: cat, MaskBits: mask, GroupIndex: group}, nil
}

func backendShapeSetFilter(packed uint64, f Filter, invokeContacts bool) error {
	if !box3dc.ShapeSetFilter(packed, f.CategoryBits, f.MaskBits, f.GroupIndex, invokeContacts) {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeEnablePreSolveEvents(packed uint64, flag bool) error {
	if !box3dc.ShapeEnablePreSolveEvents(packed, flag) {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeArePreSolveEventsEnabled(packed uint64) (bool, error) {
	v, ok := box3dc.ShapeArePreSolveEventsEnabled(packed)
	if !ok {
		return false, ErrInvalidShape
	}
	return v, nil
}

func backendShapeRayCast(s Shape, origin Pos, translation Vec3) (RayResult, error) {
	res, ok := box3dc.ShapeRayCast(s.packed(), origin.X, origin.Y, origin.Z, translation.X, translation.Y, translation.Z)
	if !ok {
		return RayResult{}, ErrInvalidShape
	}
	if !res.Hit {
		return RayResult{Hit: false}, nil
	}
	return RayResult{
		Hit:            true,
		Shape:          s,
		Point:          Pos{X: res.PointX, Y: res.PointY, Z: res.PointZ},
		Normal:         Vec3{X: res.NormalX, Y: res.NormalY, Z: res.NormalZ},
		Fraction:       res.Fraction,
		UserMaterialID: res.UserMaterialID,
		TriangleIndex:  res.TriangleIndex,
		ChildIndex:     res.ChildIndex,
	}, nil
}

func backendShapeGetSphere(packed uint64) (Sphere, error) {
	cx, cy, cz, r, st := box3dc.ShapeGetSphere(packed)
	switch st {
	case box3dc.StatusOK:
		return Sphere{Center: Vec3{X: cx, Y: cy, Z: cz}, Radius: r}, nil
	case box3dc.StatusTypeMismatch:
		return Sphere{}, ErrShapeTypeMismatch
	default:
		return Sphere{}, ErrInvalidShape
	}
}

func backendShapeGetCapsule(packed uint64) (Capsule, error) {
	c1x, c1y, c1z, c2x, c2y, c2z, r, st := box3dc.ShapeGetCapsule(packed)
	switch st {
	case box3dc.StatusOK:
		return Capsule{
			Center1: Vec3{X: c1x, Y: c1y, Z: c1z},
			Center2: Vec3{X: c2x, Y: c2y, Z: c2z},
			Radius:  r,
		}, nil
	case box3dc.StatusTypeMismatch:
		return Capsule{}, ErrShapeTypeMismatch
	default:
		return Capsule{}, ErrInvalidShape
	}
}

func backendShapeGetMeshScale(packed uint64) (Vec3, error) {
	sx, sy, sz, st := box3dc.ShapeGetMeshScale(packed)
	switch st {
	case box3dc.StatusOK:
		return Vec3{X: sx, Y: sy, Z: sz}, nil
	case box3dc.StatusTypeMismatch:
		return Vec3{}, ErrShapeTypeMismatch
	default:
		return Vec3{}, ErrInvalidShape
	}
}

func backendShapeSetSphere(packed uint64, sp Sphere) error {
	if !box3dc.ShapeSetSphere(packed, sp.Center.X, sp.Center.Y, sp.Center.Z, sp.Radius) {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeSetCapsule(packed uint64, cp Capsule) error {
	if !box3dc.ShapeSetCapsule(packed, cp.Center1.X, cp.Center1.Y, cp.Center1.Z, cp.Center2.X, cp.Center2.Y, cp.Center2.Z, cp.Radius) {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeSetHullLocked(packed uint64, hullSlot int32) error {
	switch box3dc.ShapeSetHull(packed, hullSlot) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidShape
	}
}

func backendShapeSetMeshLocked(packed uint64, meshSlot int32, scale Vec3) error {
	switch box3dc.ShapeSetMesh(packed, meshSlot, scale.X, scale.Y, scale.Z) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusStaticRequired:
		return ErrStaticBodyRequired
	case box3dc.StatusInvalidGeometry:
		return ErrInvalidGeometry
	default:
		return ErrInvalidShape
	}
}

func backendShapeGetAABB(packed uint64) (AABB, error) {
	b, ok := box3dc.ShapeGetAABB(packed)
	if !ok {
		return AABB{}, ErrInvalidShape
	}
	return *(*AABB)(unsafe.Pointer(&b)), nil
}

func backendShapeComputeMassData(packed uint64) (MassData, error) {
	md, ok := box3dc.ShapeComputeMassData(packed)
	if !ok {
		return MassData{}, ErrInvalidShape
	}
	return *(*MassData)(unsafe.Pointer(&md)), nil
}

func backendShapeGetClosestPoint(packed uint64, t Vec3) (Vec3, error) {
	pt, st := box3dc.ShapeGetClosestPoint(packed, t.X, t.Y, t.Z)
	switch st {
	case box3dc.StatusOK:
		return Vec3{X: pt.X, Y: pt.Y, Z: pt.Z}, nil
	case box3dc.StatusTypeMismatch:
		return Vec3{}, ErrShapeTypeMismatch
	default:
		return Vec3{}, ErrInvalidShape
	}
}

func backendShapeApplyWind(packed uint64, wind Vec3, drag, lift, maxSpeed float32, wake bool) error {
	if !box3dc.ShapeApplyWind(packed, wind.X, wind.Y, wind.Z, drag, lift, maxSpeed, wake) {
		return ErrInvalidShape
	}
	return nil
}

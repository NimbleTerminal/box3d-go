package box3d

import (
	"math"
	"sync/atomic"
)

// float32Epsilon matches C's FLT_EPSILON (2^-23).
const float32Epsilon = 1.1920929e-7

// quatNormTolerance stays strictly inside Box3D's b3IsNormalizedQuat tolerance
// (20 * FLT_EPSILON) so any quaternion accepted here passes C assertions.
const quatNormTolerance = 16.0 * float32Epsilon

// Material, geometry, dynamic, and step bounds preventing float32 overflow/underflow at the C boundary.
const (
	minSafeSphereRadius   = 1.0e-4 // 0.1 mm at 1 m/unit
	minSafeTargetDt       = 1.0e-9 // 1 ns (prevents 1/dt float32 overflow in b3Body_SetTargetTransform)
	maxSafeTargetDt       = 1.0e6  // prevents 1/dt subnormal underflow
	minSafeStepDt         = 1.0e-6 // 1 us (prevents inv_dt^2 overflow in b3IntegratePositionsTask)
	minSafeSubstepDt      = 1.0e-9 // 1 ns (prevents h = dt/substeps underflow & inv_h overflow)
	maxSafeSubstepDt      = 1.0    // 1 s per solver substep
	maxSafeStepDt         = 60.0   // 60 s per World.Step (up to MaxSubsteps = 1024)
	maxSafeGravity        = 1.0e6  // m/s^2 at 1 m/unit
	maxSafeLinearSpeed    = 1.0e6  // m/s at 1 m/unit (keeps maxSpeed^2 << FLT_MAX)
	maxSafeLinearVelocity = 1.0e12 // m/s (keeps v.v <= 3e24 << FLT_MAX before speed clamping)
	maxSafeAngularSpeed   = 1.0e18 // rad/s (keeps w.w <= 3e36 < FLT_MAX; inertia-coupled gyro bounds checked in C)
	maxSafeHertz          = 1.0e6  // cycles/sec
	maxSafeDamping        = 1.0e6  // non-dimensional / 1/s
	maxSafeForceImpulse   = 1.0e18 // N, N*m, N*s, or kg*m^2/s (also checked against body invMass/invI in C)
	maxSafeMaterialCoeff  = 1.0e6
	maxSafeRestitution    = 1.0
	maxSafeDensity        = 1.0e12
)

var lengthUnitsBits atomic.Uint32

func init() {
	lengthUnitsBits.Store(math.Float32bits(1.0))
}

func currentLengthUnits() float64 {
	lu := float64(math.Float32frombits(lengthUnitsBits.Load()))
	if !(lu > 0) || math.IsNaN(lu) || math.IsInf(lu, 0) {
		return 1.0
	}
	return lu
}

func setCurrentLengthUnits(lu float32) {
	lengthUnitsBits.Store(math.Float32bits(lu))
}

func effectiveHugeCoord() float64 {
	return float64(HugeCoord) * currentLengthUnits()
}

func effectiveLocalHugeCoord() float64 {
	return float64(LocalHugeCoord) * currentLengthUnits()
}

func effectiveMinBoxHalfExtent() float64 {
	return float64(MinBoxHalfExtent) * currentLengthUnits()
}

func effectiveMinSphereRadius() float64 {
	return minSafeSphereRadius * currentLengthUnits()
}

func effectiveMinHeightFieldCellScale() float64 {
	return float64(MinHeightFieldCellScale) * currentLengthUnits()
}

func isFinite32(x float32) bool {
	f := float64(x)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFinitePosScalar(x PosScalar) bool {
	f := float64(x)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFiniteVec3(v Vec3) bool {
	return isFinite32(v.X) && isFinite32(v.Y) && isFinite32(v.Z)
}

func isFinitePos(p Pos) bool {
	return isFinitePosScalar(p.X) && isFinitePosScalar(p.Y) && isFinitePosScalar(p.Z)
}

func isBoundedPos(p Pos) error {
	if !isFinitePos(p) {
		return ErrNonFinite
	}
	limit := effectiveHugeCoord()
	if math.Abs(float64(p.X)) > limit || math.Abs(float64(p.Y)) > limit || math.Abs(float64(p.Z)) > limit {
		return ErrInvalidConfig
	}
	return nil
}

func isBoundedRay(origin Pos, translation Vec3) error {
	if !isFinitePos(origin) || !isFiniteVec3(translation) {
		return ErrNonFinite
	}
	if err := isBoundedPos(origin); err != nil {
		return err
	}
	// Ray displacement is a float32 Vec3 whose squared length and endpoint must remain finite and bounded.
	maxDisp := 2.0 * math.Max(effectiveHugeCoord(), effectiveLocalHugeCoord())
	if math.Abs(float64(translation.X)) > maxDisp ||
		math.Abs(float64(translation.Y)) > maxDisp ||
		math.Abs(float64(translation.Z)) > maxDisp {
		return ErrInvalidConfig
	}
	return nil
}

func isValidQuat(q Quat) error {
	if !isFinite32(q.X) || !isFinite32(q.Y) || !isFinite32(q.Z) || !isFinite32(q.W) {
		return ErrNonFinite
	}
	qq := float64(q.X)*float64(q.X) + float64(q.Y)*float64(q.Y) + float64(q.Z)*float64(q.Z) + float64(q.W)*float64(q.W)
	if math.Abs(1.0-qq) >= quatNormTolerance {
		return ErrInvalidRotation
	}
	return nil
}

func validateGravity(g Vec3) error {
	if !isFiniteVec3(g) {
		return ErrNonFinite
	}
	maxG := maxSafeGravity * currentLengthUnits()
	if math.Abs(float64(g.X)) > maxG || math.Abs(float64(g.Y)) > maxG || math.Abs(float64(g.Z)) > maxG {
		return ErrInvalidConfig
	}
	return nil
}

func validateNonNegativeSpeed(v float32) error {
	if !isFinite32(v) {
		return ErrNonFinite
	}
	if v < 0 || float64(v) > maxSafeLinearSpeed*currentLengthUnits() {
		return ErrInvalidConfig
	}
	return nil
}

func validateLinearVelocity(v Vec3) error {
	if !isFiniteVec3(v) {
		return ErrNonFinite
	}
	if math.Abs(float64(v.X)) > maxSafeLinearVelocity ||
		math.Abs(float64(v.Y)) > maxSafeLinearVelocity ||
		math.Abs(float64(v.Z)) > maxSafeLinearVelocity {
		return ErrInvalidConfig
	}
	return nil
}

func validateAngularVelocity(w Vec3) error {
	if !isFiniteVec3(w) {
		return ErrNonFinite
	}
	if math.Abs(float64(w.X)) > maxSafeAngularSpeed ||
		math.Abs(float64(w.Y)) > maxSafeAngularSpeed ||
		math.Abs(float64(w.Z)) > maxSafeAngularSpeed {
		return ErrInvalidConfig
	}
	return nil
}

func validateForceOrImpulse(v Vec3) error {
	if !isFiniteVec3(v) {
		return ErrNonFinite
	}
	if math.Abs(float64(v.X)) > maxSafeForceImpulse ||
		math.Abs(float64(v.Y)) > maxSafeForceImpulse ||
		math.Abs(float64(v.Z)) > maxSafeForceImpulse {
		return ErrInvalidConfig
	}
	return nil
}

func validateForceOrImpulseAtPoint(v Vec3, point Pos) error {
	if !isFiniteVec3(v) || !isFinitePos(point) {
		return ErrNonFinite
	}
	if err := validateForceOrImpulse(v); err != nil {
		return err
	}
	return isBoundedPos(point)
}

func validateWorldDef(d WorldDef) error {
	if !d.initialized {
		return ErrUninitializedDef
	}
	if !isFiniteVec3(d.Gravity) ||
		!isFinite32(d.RestitutionThreshold) ||
		!isFinite32(d.HitEventThreshold) ||
		!isFinite32(d.ContactHertz) ||
		!isFinite32(d.ContactDampingRatio) ||
		!isFinite32(d.ContactSpeed) ||
		!isFinite32(d.MaximumLinearSpeed) ||
		!isFinite32(d.IsotropicInertiaTolerance) {
		return ErrNonFinite
	}
	if err := validateGravity(d.Gravity); err != nil {
		return err
	}
	maxSpeed := maxSafeLinearSpeed * currentLengthUnits()
	if d.RestitutionThreshold < 0 || float64(d.RestitutionThreshold) > maxSpeed ||
		d.HitEventThreshold < 0 || float64(d.HitEventThreshold) > maxSpeed ||
		d.ContactHertz < 0 || float64(d.ContactHertz) > maxSafeHertz ||
		d.ContactDampingRatio < 0 || float64(d.ContactDampingRatio) > maxSafeDamping ||
		d.ContactSpeed < 0 || float64(d.ContactSpeed) > maxSpeed ||
		d.MaximumLinearSpeed <= 0 || float64(d.MaximumLinearSpeed) > maxSpeed {
		return ErrInvalidConfig
	}
	if d.RestitutionIterations < 0 || d.RestitutionIterations > MaxRestitutionIterations ||
		d.IsotropicInertiaTolerance < 0 || d.IsotropicInertiaTolerance > 1 {
		return ErrInvalidConfig
	}
	if d.WorkerCount < 0 || d.WorkerCount > MaxWorkers {
		return ErrInvalidConfig
	}
	const maxCapacityHint = 1 << 22
	if d.Capacity.StaticShapeCount < 0 || d.Capacity.StaticShapeCount > maxCapacityHint ||
		d.Capacity.DynamicShapeCount < 0 || d.Capacity.DynamicShapeCount > maxCapacityHint ||
		d.Capacity.StaticBodyCount < 0 || d.Capacity.StaticBodyCount > maxCapacityHint ||
		d.Capacity.DynamicBodyCount < 0 || d.Capacity.DynamicBodyCount > maxCapacityHint ||
		d.Capacity.ContactCount < 0 || d.Capacity.ContactCount > maxCapacityHint {
		return ErrInvalidConfig
	}
	if (d.EnqueueTask != nil) != (d.FinishTask != nil) {
		return ErrInvalidConfig
	}
	return nil
}

func validateStep(dt float32, substeps int) error {
	if !isFinite32(dt) {
		return ErrNonFinite
	}
	if dt < 0 || float64(dt) > maxSafeStepDt || substeps < 1 || substeps > MaxSubsteps {
		return ErrInvalidStep
	}
	if dt > 0 {
		h := float64(dt) / float64(substeps)
		if float64(dt) < minSafeStepDt || h < minSafeSubstepDt || h > maxSafeSubstepDt {
			return ErrInvalidStep
		}
	}
	return nil
}

func validateBodyDef(d BodyDef) error {
	if !d.initialized {
		return ErrUninitializedDef
	}
	if d.Type < StaticBody || d.Type > DynamicBody {
		return ErrInvalidConfig
	}
	if !isFinitePos(d.Position) ||
		!isFiniteVec3(d.LinearVelocity) ||
		!isFiniteVec3(d.AngularVelocity) ||
		!isFinite32(d.LinearDamping) ||
		!isFinite32(d.AngularDamping) ||
		!isFinite32(d.GravityScale) ||
		!isFinite32(d.SleepThreshold) ||
		!isFinite32(d.SafetyFactor) {
		return ErrNonFinite
	}
	if err := validateSafetyFactor(d.SafetyFactor); err != nil {
		return err
	}
	if err := isBoundedPos(d.Position); err != nil {
		return err
	}
	if err := isValidQuat(d.Rotation); err != nil {
		return err
	}
	if err := validateLinearVelocity(d.LinearVelocity); err != nil {
		return err
	}
	if err := validateAngularVelocity(d.AngularVelocity); err != nil {
		return err
	}
	maxSpeed := maxSafeLinearSpeed * currentLengthUnits()
	if d.LinearDamping < 0 || float64(d.LinearDamping) > maxSafeDamping ||
		d.AngularDamping < 0 || float64(d.AngularDamping) > maxSafeDamping ||
		math.Abs(float64(d.GravityScale)) > maxSafeDamping ||
		d.SleepThreshold < 0 || float64(d.SleepThreshold) > maxSpeed {
		return ErrInvalidConfig
	}
	return nil
}

func validateSurfaceMaterial(m SurfaceMaterial) error {
	if !isFinite32(m.Friction) || !isFinite32(m.Restitution) ||
		!isFinite32(m.RollingResistance) || !isFiniteVec3(m.TangentVelocity) {
		return ErrNonFinite
	}
	if m.Friction < 0 || m.Friction > maxSafeMaterialCoeff ||
		m.Restitution < 0 || m.Restitution > maxSafeRestitution ||
		m.RollingResistance < 0 || m.RollingResistance > maxSafeMaterialCoeff {
		return ErrInvalidConfig
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(m.TangentVelocity.X)) > limit ||
		math.Abs(float64(m.TangentVelocity.Y)) > limit ||
		math.Abs(float64(m.TangentVelocity.Z)) > limit {
		return ErrInvalidConfig
	}
	return nil
}

func validateShapeDef(d ShapeDef) error {
	if !d.initialized {
		return ErrUninitializedDef
	}
	if !isFinite32(d.Density) || !isFinite32(d.ExplosionScale) {
		return ErrNonFinite
	}
	if err := validateSurfaceMaterial(SurfaceMaterial{
		Friction:          d.Friction,
		Restitution:       d.Restitution,
		RollingResistance: d.RollingResistance,
		TangentVelocity:   d.TangentVelocity,
		UserMaterialID:    d.UserMaterialID,
		CustomColor:       d.CustomColor,
	}); err != nil {
		return err
	}
	for _, m := range d.Materials {
		if err := validateSurfaceMaterial(m); err != nil {
			return err
		}
	}
	if len(d.Materials) > 256 ||
		d.Density < 0 || d.Density > maxSafeDensity ||
		math.Abs(float64(d.ExplosionScale)) > maxSafeDamping {
		return ErrInvalidConfig
	}
	return nil
}

func validateExplosionDef(d ExplosionDef) error {
	if !isFinitePos(d.Position) || !isFinite32(d.Radius) || !isFinite32(d.Falloff) || !isFinite32(d.ImpulsePerArea) {
		return ErrNonFinite
	}
	if err := isBoundedPos(d.Position); err != nil {
		return err
	}
	localLim := effectiveLocalHugeCoord()
	if d.Radius < 0 || d.Falloff < 0 || float64(d.Radius)+float64(d.Falloff) > localLim ||
		math.Abs(float64(d.ImpulsePerArea)) > maxSafeForceImpulse {
		return ErrInvalidConfig
	}
	return nil
}

func validateMassData(md MassData) error {
	if !isFinite32(md.Mass) || !isFiniteVec3(md.Center) ||
		!isFiniteVec3(md.Inertia.CX) || !isFiniteVec3(md.Inertia.CY) || !isFiniteVec3(md.Inertia.CZ) {
		return ErrNonFinite
	}
	if md.Mass < 0 || md.Mass > 1.0e30 {
		return ErrInvalidConfig
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(md.Center.X)) > limit ||
		math.Abs(float64(md.Center.Y)) > limit ||
		math.Abs(float64(md.Center.Z)) > limit {
		return ErrInvalidGeometry
	}
	return nil
}

func validateApplyWind(wind Vec3, drag, lift float32) error {
	if !isFiniteVec3(wind) || !isFinite32(drag) || !isFinite32(lift) {
		return ErrNonFinite
	}
	lu := currentLengthUnits()
	maxWind := maxSafeLinearSpeed * lu
	if math.Abs(float64(wind.X)) > maxWind ||
		math.Abs(float64(wind.Y)) > maxWind ||
		math.Abs(float64(wind.Z)) > maxWind {
		return ErrInvalidConfig
	}
	if drag < 0 || drag > 1.0e4 || math.Abs(float64(lift)) > 1.0e4 {
		return ErrInvalidConfig
	}
	return nil
}

// normalizes a zero Rotation value to IdentityQuat.
func validateBox(b Box) (Quat, error) {
	if !isFiniteVec3(b.HalfExtents) || !isFiniteVec3(b.Center) {
		return Quat{}, ErrNonFinite
	}
	if !isFinite32(b.Rotation.X) || !isFinite32(b.Rotation.Y) || !isFinite32(b.Rotation.Z) || !isFinite32(b.Rotation.W) {
		return Quat{}, ErrNonFinite
	}
	minHalf := effectiveMinBoxHalfExtent()
	if float64(b.HalfExtents.X) < minHalf || float64(b.HalfExtents.Y) < minHalf || float64(b.HalfExtents.Z) < minHalf {
		return Quat{}, ErrInvalidGeometry
	}
	limit := effectiveLocalHugeCoord()
	if float64(b.HalfExtents.X) > limit || float64(b.HalfExtents.Y) > limit || float64(b.HalfExtents.Z) > limit {
		return Quat{}, ErrInvalidGeometry
	}
	if math.Abs(float64(b.Center.X))+float64(b.HalfExtents.X) > limit ||
		math.Abs(float64(b.Center.Y))+float64(b.HalfExtents.Y) > limit ||
		math.Abs(float64(b.Center.Z))+float64(b.HalfExtents.Z) > limit {
		return Quat{}, ErrInvalidGeometry
	}
	rot := b.Rotation
	if rot.X == 0 && rot.Y == 0 && rot.Z == 0 && rot.W == 0 {
		rot = IdentityQuat()
	} else if err := isValidQuat(rot); err != nil {
		return Quat{}, err
	}
	return rot, nil
}

func validateSphere(s Sphere) error {
	if !isFiniteVec3(s.Center) || !isFinite32(s.Radius) {
		return ErrNonFinite
	}
	if float64(s.Radius) < effectiveMinSphereRadius() {
		return ErrInvalidGeometry
	}
	limit := effectiveLocalHugeCoord()
	if float64(s.Radius) > limit ||
		math.Abs(float64(s.Center.X))+float64(s.Radius) > limit ||
		math.Abs(float64(s.Center.Y))+float64(s.Radius) > limit ||
		math.Abs(float64(s.Center.Z))+float64(s.Radius) > limit {
		return ErrInvalidGeometry
	}
	return nil
}

func validateCapsule(c Capsule) error {
	if !isFiniteVec3(c.Center1) || !isFiniteVec3(c.Center2) || !isFinite32(c.Radius) {
		return ErrNonFinite
	}
	if float64(c.Radius) < effectiveMinSphereRadius() {
		return ErrInvalidGeometry
	}
	limit := effectiveLocalHugeCoord()
	r := float64(c.Radius)
	if r > limit ||
		math.Abs(float64(c.Center1.X))+r > limit ||
		math.Abs(float64(c.Center1.Y))+r > limit ||
		math.Abs(float64(c.Center1.Z))+r > limit ||
		math.Abs(float64(c.Center2.X))+r > limit ||
		math.Abs(float64(c.Center2.Y))+r > limit ||
		math.Abs(float64(c.Center2.Z))+r > limit {
		return ErrInvalidGeometry
	}
	return nil
}

func prepareHullPoints(points []Vec3, maxVertices int) ([]Vec3, int, error) {
	for _, p := range points {
		if !isFiniteVec3(p) {
			return nil, 0, ErrNonFinite
		}
	}
	if maxVertices == 0 {
		maxVertices = DefaultMaxHullVertices
	} else if maxVertices < 4 || maxVertices > MaxHullVertices {
		return nil, 0, ErrInvalidConfig
	}
	if len(points) < 4 || len(points) > MaxHullInputPoints {
		return nil, 0, ErrInvalidGeometry
	}

	limit := effectiveLocalHugeCoord()
	minX, maxX := float64(points[0].X), float64(points[0].X)
	minY, maxY := float64(points[0].Y), float64(points[0].Y)
	minZ, maxZ := float64(points[0].Z), float64(points[0].Z)
	for _, p := range points {
		px, py, pz := float64(p.X), float64(p.Y), float64(p.Z)
		if math.Abs(px) > limit || math.Abs(py) > limit || math.Abs(pz) > limit {
			return nil, 0, ErrInvalidGeometry
		}
		if px < minX {
			minX = px
		}
		if px > maxX {
			maxX = px
		}
		if py < minY {
			minY = py
		}
		if py > maxY {
			maxY = py
		}
		if pz < minZ {
			minZ = pz
		}
		if pz > maxZ {
			maxZ = pz
		}
	}

	spanX, spanY, spanZ := maxX-minX, maxY-minY, maxZ-minZ
	maxSpan := math.Max(spanX, math.Max(spanY, spanZ))
	// Require 3D thickness both above Box3D's 2*MinBoxHalfExtent floor (2 mm at 1 m/unit)
	// and at least 1e-3 of overall diameter so float32 Quickhull plane normals
	// never suffer catastrophic mantissa cancellation.
	minThickness := math.Max(2.0*effectiveMinBoxHalfExtent(), 1.0e-3*maxSpan)
	if spanX < minThickness || spanY < minThickness || spanZ < minThickness {
		return nil, 0, ErrInvalidGeometry
	}

	// Deduplicate coincident and near-coincident vertices within weldEps so
	// duplicate points cannot trigger float32 plane-offset noise in Quickhull.
	weldEps := math.Max(1.0e-4*currentLengthUnits(), 1.0e-4*maxSpan)
	invWeld := 1.0 / weldEps
	seen := make(map[[3]int64]struct{}, len(points))
	cleaned := make([]Vec3, 0, len(points))
	for _, p := range points {
		key := [3]int64{
			int64(math.Round((float64(p.X) - minX) * invWeld)),
			int64(math.Round((float64(p.Y) - minY) * invWeld)),
			int64(math.Round((float64(p.Z) - minZ) * invWeld)),
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		cleaned = append(cleaned, p)
	}
	if len(cleaned) < 4 {
		return nil, 0, ErrInvalidGeometry
	}

	// Verify in float64 that cleaned contains a non-degenerate 4-point 3D simplex
	// with line and plane heights >= minThickness.
	i1, i2 := 0, 0
	for i, p := range cleaned {
		switch {
		case spanX >= spanY && spanX >= spanZ:
			if p.X < cleaned[i1].X {
				i1 = i
			}
			if p.X > cleaned[i2].X {
				i2 = i
			}
		case spanY >= spanZ:
			if p.Y < cleaned[i1].Y {
				i1 = i
			}
			if p.Y > cleaned[i2].Y {
				i2 = i
			}
		default:
			if p.Z < cleaned[i1].Z {
				i1 = i
			}
			if p.Z > cleaned[i2].Z {
				i2 = i
			}
		}
	}
	a := cleaned[i1]
	b := cleaned[i2]
	abx, aby, abz := float64(b.X-a.X), float64(b.Y-a.Y), float64(b.Z-a.Z)
	abLen := math.Sqrt(abx*abx + aby*aby + abz*abz)
	if abLen < minThickness {
		return nil, 0, ErrInvalidGeometry
	}
	ux, uy, uz := abx/abLen, aby/abLen, abz/abLen

	i3 := -1
	bestLineDist := 0.0
	for i, p := range cleaned {
		if i == i1 || i == i2 {
			continue
		}
		apx, apy, apz := float64(p.X-a.X), float64(p.Y-a.Y), float64(p.Z-a.Z)
		cx := apy*uz - apz*uy
		cy := apz*ux - apx*uz
		cz := apx*uy - apy*ux
		d := math.Sqrt(cx*cx + cy*cy + cz*cz)
		if d > bestLineDist {
			bestLineDist = d
			i3 = i
		}
	}
	if i3 < 0 || bestLineDist < minThickness {
		return nil, 0, ErrInvalidGeometry
	}

	c := cleaned[i3]
	acx, acy, acz := float64(c.X-a.X), float64(c.Y-a.Y), float64(c.Z-a.Z)
	nx := aby*acz - abz*acy
	ny := abz*acx - abx*acz
	nz := abx*acy - aby*acx
	nLen := math.Sqrt(nx*nx + ny*ny + nz*nz)
	if nLen == 0 {
		return nil, 0, ErrInvalidGeometry
	}
	nx, ny, nz = nx/nLen, ny/nLen, nz/nLen

	bestPlaneDist := 0.0
	for i, p := range cleaned {
		if i == i1 || i == i2 || i == i3 {
			continue
		}
		apx, apy, apz := float64(p.X-a.X), float64(p.Y-a.Y), float64(p.Z-a.Z)
		d := math.Abs(nx*apx + ny*apy + nz*apz)
		if d > bestPlaneDist {
			bestPlaneDist = d
		}
	}
	if bestPlaneDist < minThickness {
		return nil, 0, ErrInvalidGeometry
	}

	return cleaned, maxVertices, nil
}

func validateTransformedHullParams(offset Vec3, rot Quat, scale Vec3) (Quat, error) {
	if !isFiniteVec3(offset) || !isFiniteVec3(scale) ||
		!isFinite32(rot.X) || !isFinite32(rot.Y) || !isFinite32(rot.Z) || !isFinite32(rot.W) {
		return Quat{}, ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	minScale := float64(MinShapeScale)
	sx, sy, sz := math.Abs(float64(scale.X)), math.Abs(float64(scale.Y)), math.Abs(float64(scale.Z))
	if sx < minScale || sy < minScale || sz < minScale || sx > limit || sy > limit || sz > limit {
		return Quat{}, ErrInvalidGeometry
	}
	if math.Abs(float64(offset.X)) > limit || math.Abs(float64(offset.Y)) > limit || math.Abs(float64(offset.Z)) > limit {
		return Quat{}, ErrInvalidGeometry
	}
	if rot.X == 0 && rot.Y == 0 && rot.Z == 0 && rot.W == 0 {
		rot = IdentityQuat()
	} else if err := isValidQuat(rot); err != nil {
		return Quat{}, err
	}
	return rot, nil
}

// minSafeMeshTriangleArea stays comfortably above Box3D's internal degenerate
// triangle threshold (0.01 * B3_LINEAR_SLOP^2 = 2.5e-7 m^2 at 1 m/unit) so at least one
// triangle survives b3CreateMesh's filter without hitting its empty-bounds return.
const minSafeMeshTriangleArea = 3.0e-7

// maxSafeWeldGridCoord bounds |floor(coord / (2 * WeldTolerance))| strictly inside
// IEEE-754 float64's 53-bit exact-integer mantissa and int64_t range (with ±1
// neighbor offsets) so subnormal or minuscule positive weld tolerances cannot
// overflow spatial-hash grid coordinates.
const maxSafeWeldGridCoord = float64(int64(1) << 50)

func validateMeshDef(d MeshDef) error {
	if !d.initialized {
		return ErrUninitializedDef
	}
	if !isFinite32(d.WeldTolerance) {
		return ErrNonFinite
	}
	for _, v := range d.Vertices {
		if !isFiniteVec3(v) {
			return ErrNonFinite
		}
	}
	limit := effectiveLocalHugeCoord()
	if d.WeldTolerance < 0 || float64(d.WeldTolerance) > limit {
		return ErrInvalidConfig
	}
	vCount := len(d.Vertices)
	if vCount < 3 || vCount > MaxMeshVertices {
		return ErrInvalidGeometry
	}
	iCount := len(d.Indices)
	if iCount < 3 || iCount%3 != 0 || iCount/3 > MaxMeshTriangles {
		return ErrInvalidGeometry
	}
	triCount := iCount / 3
	if len(d.MaterialIndices) != 0 && len(d.MaterialIndices) != triCount {
		return ErrInvalidGeometry
	}
	maxAbsCoord := 0.0
	for _, v := range d.Vertices {
		ax, ay, az := math.Abs(float64(v.X)), math.Abs(float64(v.Y)), math.Abs(float64(v.Z))
		if ax > limit || ay > limit || az > limit {
			return ErrInvalidGeometry
		}
		if ax > maxAbsCoord {
			maxAbsCoord = ax
		}
		if ay > maxAbsCoord {
			maxAbsCoord = ay
		}
		if az > maxAbsCoord {
			maxAbsCoord = az
		}
	}
	if d.WeldVertices && d.WeldTolerance > 0 {
		cellSize := 2.0 * float64(d.WeldTolerance)
		refSpan := math.Max(maxAbsCoord, currentLengthUnits())
		maxGrid := refSpan / cellSize
		if math.IsNaN(maxGrid) || math.IsInf(maxGrid, 0) || maxGrid > maxSafeWeldGridCoord {
			return ErrInvalidConfig
		}
	}
	lu := currentLengthUnits()
	minTriArea := minSafeMeshTriangleArea * lu * lu
	uVerts := uint32(vCount)
	hasNonDegenerate := false
	for t := 0; t < triCount; t++ {
		i0, i1, i2 := d.Indices[3*t], d.Indices[3*t+1], d.Indices[3*t+2]
		if i0 >= uVerts || i1 >= uVerts || i2 >= uVerts {
			return ErrInvalidGeometry
		}
		if hasNonDegenerate || i0 == i1 || i0 == i2 || i1 == i2 {
			continue
		}
		v0, v1, v2 := d.Vertices[i0], d.Vertices[i1], d.Vertices[i2]
		e1x, e1y, e1z := float64(v1.X-v0.X), float64(v1.Y-v0.Y), float64(v1.Z-v0.Z)
		e2x, e2y, e2z := float64(v2.X-v0.X), float64(v2.Y-v0.Y), float64(v2.Z-v0.Z)
		nx := e1y*e2z - e1z*e2y
		ny := e1z*e2x - e1x*e2z
		nz := e1x*e2y - e1y*e2x
		area := 0.5 * math.Sqrt(nx*nx+ny*ny+nz*nz)
		if area >= minTriArea {
			hasNonDegenerate = true
		}
	}
	if !hasNonDegenerate {
		return ErrInvalidGeometry
	}
	return nil
}

func validateMeshScale(scale Vec3) error {
	if !isFiniteVec3(scale) {
		return ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	minScale := float64(MinShapeScale)
	sx, sy, sz := math.Abs(float64(scale.X)), math.Abs(float64(scale.Y)), math.Abs(float64(scale.Z))
	if sx < minScale || sy < minScale || sz < minScale ||
		sx > limit || sy > limit || sz > limit {
		return ErrInvalidGeometry
	}
	return nil
}

func validateHeightFieldDef(d HeightFieldDef) (minH, maxH float32, err error) {
	if !d.initialized {
		return 0, 0, ErrUninitializedDef
	}
	if !isFiniteVec3(d.Scale) {
		return 0, 0, ErrNonFinite
	}
	if !d.AutoBounds && (!isFinite32(d.MinHeight) || !isFinite32(d.MaxHeight)) {
		return 0, 0, ErrNonFinite
	}
	for _, h := range d.Heights {
		if !isFinite32(h) {
			return 0, 0, ErrNonFinite
		}
	}
	if d.CountX < 2 || d.CountZ < 2 || d.CountX > MaxHeightFieldDim || d.CountZ > MaxHeightFieldDim {
		return 0, 0, ErrInvalidGeometry
	}
	n := d.CountX * d.CountZ
	if len(d.Heights) != n {
		return 0, 0, ErrInvalidGeometry
	}
	cells := (d.CountX - 1) * (d.CountZ - 1)
	if len(d.MaterialIndices) != 0 && len(d.MaterialIndices) != cells {
		return 0, 0, ErrInvalidGeometry
	}
	minCell := effectiveMinHeightFieldCellScale()
	minYScale := effectiveMinSphereRadius()
	if float64(d.Scale.X) < minCell || float64(d.Scale.Y) < minYScale || float64(d.Scale.Z) < minCell {
		return 0, 0, ErrInvalidGeometry
	}
	if d.AutoBounds {
		minH, maxH = d.Heights[0], d.Heights[0]
		for _, h := range d.Heights[1:] {
			if h < minH {
				minH = h
			}
			if h > maxH {
				maxH = h
			}
		}
	} else {
		if d.MinHeight > d.MaxHeight {
			return 0, 0, ErrInvalidConfig
		}
		minH, maxH = d.MinHeight, d.MaxHeight
	}
	limit := effectiveLocalHugeCoord()
	if float64(d.Scale.X)*float64(d.CountX-1) > limit ||
		float64(d.Scale.Z)*float64(d.CountZ-1) > limit ||
		math.Abs(float64(d.Scale.Y)*float64(minH)) > limit ||
		math.Abs(float64(d.Scale.Y)*float64(maxH)) > limit ||
		(float64(maxH)-float64(minH)) > limit {
		return 0, 0, ErrInvalidGeometry
	}
	return minH, maxH, nil
}

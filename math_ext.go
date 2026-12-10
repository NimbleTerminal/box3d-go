package box3d

import "math"

// Mathematical constants matching Box3D's math_functions.h.
const (
	Pi       float32 = 3.14159265359
	DegToRad float32 = 0.01745329251
	RadToDeg float32 = 57.2957795131
)

const float32MinNormal = 1.17549435e-38 // FLT_MIN

// Vec2 is a 2D float32 vector (mirrors b3Vec2).
type Vec2 struct {
	X, Y float32
}

// CosSin holds a deterministic cosine and sine pair (mirrors b3CosSin).
type CosSin struct {
	Cosine float32
	Sine   float32
}

// Matrix3 is a column-major 3x3 float32 matrix (mirrors b3Matrix3).
type Matrix3 struct {
	CX, CY, CZ Vec3
}

// IdentityMatrix3 returns the 3x3 identity matrix.
func IdentityMatrix3() Matrix3 {
	return Matrix3{
		CX: Vec3{X: 1},
		CY: Vec3{Y: 1},
		CZ: Vec3{Z: 1},
	}
}

// AABB is an axis-aligned 3D float32 bounding box (mirrors b3AABB).
type AABB struct {
	LowerBound Vec3
	UpperBound Vec3
}

// Plane represents a 3D plane with signed distance dot(Normal, p) - Offset (mirrors b3Plane).
type Plane struct {
	Normal Vec3
	Offset float32
}

// Separation returns the signed distance from point p to pl (dot(Normal, p) - Offset).
func (pl Plane) Separation(p Vec3) float32 {
	return pl.Normal.Dot(p) - pl.Offset
}

// IsValid reports whether pl has a finite unit normal and finite offset (mirrors b3IsValidPlane).
func (pl Plane) IsValid() bool {
	return isFiniteVec3(pl.Normal) && pl.Normal.IsNormalized() && isFinite32(pl.Offset)
}

// SegmentDistanceResult holds the closest points and barycentric fractions between two lines or segments.
type SegmentDistanceResult struct {
	Point1    Vec3
	Fraction1 float32
	Point2    Vec3
	Fraction2 float32
}

// MassData holds the mass, local center of mass, and rotational inertia tensor of a body or shape (mirrors b3MassData).
type MassData struct {
	Mass    float32
	Center  Vec3
	Inertia Matrix3
}

func absF32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func minF32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxF32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// ClampFloat clamps a into [lower, upper] (mirrors b3ClampFloat).
func ClampFloat(a, lower, upper float32) float32 {
	if a < lower {
		return lower
	}
	if a > upper {
		return upper
	}
	return a
}

// LerpFloat returns (1 - alpha)*a + alpha*b (mirrors b3LerpFloat).
func LerpFloat(a, b, alpha float32) float32 {
	return (1.0-alpha)*a + alpha*b
}

// Atan2 computes Box3D's cross-platform deterministic minimax arctangent approximation in [-Pi, Pi] (mirrors b3Atan2).
func Atan2(y, x float32) float32 {
	if x == 0 && y == 0 {
		return 0
	}
	ax := absF32(x)
	ay := absF32(y)
	mx := maxF32(ay, ax)
	mn := minF32(ay, ax)
	a := mn / mx

	s := a * a
	c := s * a
	q := s * s
	r := float32(0.024840285)*q + float32(0.18681418)
	t := float32(-0.094097948)*q - float32(0.33213072)
	r = r*s + t
	r = r*c + a

	if ay > ax {
		r = float32(1.57079637) - r
	}
	if x < 0 {
		r = float32(3.14159274) - r
	}
	if y < 0 {
		r = -r
	}
	return r
}

// UnwindAngle wraps radians into [-Pi, Pi] (mirrors b3UnwindAngle).
func UnwindAngle(radians float32) float32 {
	return float32(math.Remainder(float64(radians), 2.0*float64(Pi)))
}

// ComputeCosSin computes Box3D's deterministic Bhaskara I cosine and sine approximation (mirrors b3ComputeCosSin).
func ComputeCosSin(radians float32) CosSin {
	x := UnwindAngle(radians)
	pi2 := Pi * Pi

	var c float32
	if x < -0.5*Pi {
		y := x + Pi
		y2 := y * y
		c = -(pi2 - 4.0*y2) / (pi2 + y2)
	} else if x > 0.5*Pi {
		y := x - Pi
		y2 := y * y
		c = -(pi2 - 4.0*y2) / (pi2 + y2)
	} else {
		y2 := x * x
		c = (pi2 - 4.0*y2) / (pi2 + y2)
	}

	var s float32
	if x < 0 {
		y := x + Pi
		s = -16.0 * y * (Pi - y) / (5.0*pi2 - 4.0*y*(Pi-y))
	} else {
		s = 16.0 * x * (Pi - x) / (5.0*pi2 - 4.0*x*(Pi-x))
	}

	mag := float32(math.Sqrt(float64(s*s + c*c)))
	var invMag float32
	if mag > 0 {
		invMag = 1.0 / mag
	}
	return CosSin{Cosine: c * invMag, Sine: s * invMag}
}

// Mul returns component-wise product v * other (mirrors b3Mul).
func (v Vec3) Mul(other Vec3) Vec3 {
	return Vec3{X: v.X * other.X, Y: v.Y * other.Y, Z: v.Z * other.Z}
}

// Neg returns -v (mirrors b3Neg).
func (v Vec3) Neg() Vec3 {
	return Vec3{X: -v.X, Y: -v.Y, Z: -v.Z}
}

// Cross returns the cross product v x other (mirrors b3Cross).
func (v Vec3) Cross(other Vec3) Vec3 {
	return crossVec3(v, other)
}

// LengthSquared returns v.Dot(v) (mirrors b3LengthSquared).
func (v Vec3) LengthSquared() float32 {
	return v.X*v.X + v.Y*v.Y + v.Z*v.Z
}

// Distance returns the Euclidean distance between v and other (mirrors b3Distance).
func (v Vec3) Distance(other Vec3) float32 {
	return v.Sub(other).Length()
}

// DistanceSquared returns the squared Euclidean distance between v and other (mirrors b3DistanceSquared).
func (v Vec3) DistanceSquared(other Vec3) float32 {
	return v.Sub(other).LengthSquared()
}

// Normalize returns a unit-length copy of v, or zero Vec3 if near zero or non-finite (mirrors b3Normalize).
func (v Vec3) Normalize() Vec3 {
	lenSq := float64(v.X)*float64(v.X) + float64(v.Y)*float64(v.Y) + float64(v.Z)*float64(v.Z)
	if !(lenSq > 1000.0*float64(float32MinNormal)) || math.IsInf(lenSq, 0) {
		return Vec3{}
	}
	inv := 1.0 / math.Sqrt(lenSq)
	return Vec3{
		X: float32(float64(v.X) * inv),
		Y: float32(float64(v.Y) * inv),
		Z: float32(float64(v.Z) * inv),
	}
}

// LengthAndNormalize returns both v's length and its normalized unit vector (mirrors b3GetLengthAndNormalize).
func (v Vec3) LengthAndNormalize() (unit Vec3, length float32) {
	lenSq := float64(v.X)*float64(v.X) + float64(v.Y)*float64(v.Y) + float64(v.Z)*float64(v.Z)
	if math.IsNaN(lenSq) || math.IsInf(lenSq, 0) {
		return Vec3{}, 0
	}
	l := math.Sqrt(lenSq)
	if l < float64(float32Epsilon) {
		return Vec3{}, float32(l)
	}
	inv := 1.0 / l
	return Vec3{
		X: float32(float64(v.X) * inv),
		Y: float32(float64(v.Y) * inv),
		Z: float32(float64(v.Z) * inv),
	}, float32(l)
}

// Perp returns a unit vector perpendicular to v (mirrors b3Perp).
func (v Vec3) Perp() Vec3 {
	ax, ay, az := absF32(v.X), absF32(v.Y), absF32(v.Z)
	if ax < ay {
		if ax < az {
			return Vec3{X: 0, Y: v.Z, Z: -v.Y}.Normalize()
		}
		return Vec3{X: v.Y, Y: -v.X, Z: 0}.Normalize()
	}
	if ay < az {
		return Vec3{X: -v.Z, Y: 0, Z: v.X}.Normalize()
	}
	return Vec3{X: v.Y, Y: -v.X, Z: 0}.Normalize()
}

// IsNormalized reports whether v is finite and unit length within Box3D's 100*FLT_EPSILON tolerance (mirrors b3IsNormalized).
func (v Vec3) IsNormalized() bool {
	if !isFiniteVec3(v) {
		return false
	}
	dd := float64(v.X)*float64(v.X) + float64(v.Y)*float64(v.Y) + float64(v.Z)*float64(v.Z)
	return math.Abs(1.0-dd) < 100.0*float64(float32Epsilon)
}

// MulAdd returns v + s * other (mirrors b3MulAdd).
func (v Vec3) MulAdd(s float32, other Vec3) Vec3 {
	return Vec3{X: v.X + s*other.X, Y: v.Y + s*other.Y, Z: v.Z + s*other.Z}
}

// MulSub returns v - s * other (mirrors b3MulSub).
func (v Vec3) MulSub(s float32, other Vec3) Vec3 {
	return Vec3{X: v.X - s*other.X, Y: v.Y - s*other.Y, Z: v.Z - s*other.Z}
}

// Lerp linearly interpolates between v and other by alpha (clamped to [0, 1]; mirrors b3Lerp).
func (v Vec3) Lerp(other Vec3, alpha float32) Vec3 {
	t := ClampFloat(alpha, 0, 1)
	om := 1.0 - t
	return Vec3{
		X: om*v.X + t*other.X,
		Y: om*v.Y + t*other.Y,
		Z: om*v.Z + t*other.Z,
	}
}

// Abs returns the component-wise absolute value of v (mirrors b3Abs).
func (v Vec3) Abs() Vec3 {
	return Vec3{X: absF32(v.X), Y: absF32(v.Y), Z: absF32(v.Z)}
}

// Min returns the component-wise minimum of v and other (mirrors b3Min).
func (v Vec3) Min(other Vec3) Vec3 {
	return Vec3{X: minF32(v.X, other.X), Y: minF32(v.Y, other.Y), Z: minF32(v.Z, other.Z)}
}

// Max returns the component-wise maximum of v and other (mirrors b3Max).
func (v Vec3) Max(other Vec3) Vec3 {
	return Vec3{X: maxF32(v.X, other.X), Y: maxF32(v.Y, other.Y), Z: maxF32(v.Z, other.Z)}
}

// Clamp clamps v component-wise into [lower, upper] (mirrors b3Clamp).
func (v Vec3) Clamp(lower, upper Vec3) Vec3 {
	return Vec3{
		X: ClampFloat(v.X, lower.X, upper.X),
		Y: ClampFloat(v.Y, lower.Y, upper.Y),
		Z: ClampFloat(v.Z, lower.Z, upper.Z),
	}
}

// SafeScale clamps each component's magnitude to at least MinShapeScale (0.01) while preserving sign (mirrors b3SafeScale).
func (v Vec3) SafeScale() Vec3 {
	clampAxis := func(s float32) float32 {
		if s < 0 {
			if s > -MinShapeScale {
				return -MinShapeScale
			}
			return s
		}
		if s < MinShapeScale {
			return MinShapeScale
		}
		return s
	}
	return Vec3{X: clampAxis(v.X), Y: clampAxis(v.Y), Z: clampAxis(v.Z)}
}

// InvRotateVector rotates v by the inverse (conjugate) of unit quaternion q (mirrors b3InvRotateVector).
func (q Quat) InvRotateVector(v Vec3) Vec3 {
	return q.Conjugate().RotateVector(v)
}

// Dot returns the 4D inner product of q and other (mirrors b3DotQuat).
func (q Quat) Dot(other Quat) float32 {
	return q.X*other.X + q.Y*other.Y + q.Z*other.Z + q.W*other.W
}

// Conjugate returns the quaternion conjugate (-X, -Y, -Z, W) (mirrors b3Conjugate).
func (q Quat) Conjugate() Quat {
	return Quat{X: -q.X, Y: -q.Y, Z: -q.Z, W: q.W}
}

// Negate returns (-X, -Y, -Z, -W) (mirrors b3NegateQuat).
func (q Quat) Negate() Quat {
	return Quat{X: -q.X, Y: -q.Y, Z: -q.Z, W: -q.W}
}

// Mul returns the Hamilton product q * other (mirrors b3MulQuat).
func (q Quat) Mul(other Quat) Quat {
	return Quat{
		X: q.W*other.X + q.X*other.W + q.Y*other.Z - q.Z*other.Y,
		Y: q.W*other.Y - q.X*other.Z + q.Y*other.W + q.Z*other.X,
		Z: q.W*other.Z + q.X*other.Y - q.Y*other.X + q.Z*other.W,
		W: q.W*other.W - q.X*other.X - q.Y*other.Y - q.Z*other.Z,
	}
}

// InvMul returns Conjugate(q) * other (mirrors b3InvMulQuat).
func (q Quat) InvMul(other Quat) Quat {
	return q.Conjugate().Mul(other)
}

// Angle returns the rotation angle of q in radians using deterministic Atan2 (mirrors b3GetQuatAngle).
func (q Quat) Angle() float32 {
	length := float32(math.Sqrt(float64(q.X*q.X + q.Y*q.Y + q.Z*q.Z)))
	return 2.0 * Atan2(length, q.W)
}

// AxisAngle extracts the rotation axis and angle (in radians) of unit quaternion q (mirrors b3GetAxisAngle).
func (q Quat) AxisAngle() (axis Vec3, radians float32) {
	length := float32(math.Sqrt(float64(q.X*q.X + q.Y*q.Y + q.Z*q.Z)))
	if length < float32Epsilon {
		return Vec3{X: 1}, 0
	}
	inv := 1.0 / length
	return Vec3{X: q.X * inv, Y: q.Y * inv, Z: q.Z * inv}, 2.0 * Atan2(length, q.W)
}

// TwistAngle returns the twist angle of q around the local Z axis in [-Pi, Pi] (mirrors b3GetTwistAngle).
func (q Quat) TwistAngle() float32 {
	var twist float32
	if q.W < 0 {
		twist = Atan2(-q.Z, -q.W)
	} else {
		twist = Atan2(q.Z, q.W)
	}
	return ClampFloat(2.0*twist, -Pi, Pi)
}

// SwingAngle returns the cone swing angle of q in [0, Pi] (mirrors b3GetSwingAngle).
func (q Quat) SwingAngle() float32 {
	x := float32(math.Sqrt(float64(q.Z*q.Z + q.W*q.W)))
	y := float32(math.Sqrt(float64(q.X*q.X + q.Y*q.Y)))
	return ClampFloat(2.0*Atan2(y, x), 0, Pi)
}

// NLerp performs shortest-path normalized linear interpolation between q and other by alpha in [0, 1] (mirrors b3NLerp).
func (q Quat) NLerp(other Quat, alpha float32) Quat {
	t := ClampFloat(alpha, 0, 1)
	q1 := q
	if q1.Dot(other) < 0 {
		q1 = q1.Negate()
	}
	om := 1.0 - t
	res := Quat{
		X: om*q1.X + t*other.X,
		Y: om*q1.Y + t*other.Y,
		Z: om*q1.Z + t*other.Z,
		W: om*q1.W + t*other.W,
	}
	return res.Normalize()
}

// QuatFromMatrix extracts a normalized quaternion from rotation matrix m (mirrors b3MakeQuatFromMatrix).
func QuatFromMatrix(m Matrix3) Quat {
	c1, c2, c3 := m.CX, m.CY, m.CZ
	var q Quat
	trace := c1.X + c2.Y + c3.Z
	if trace >= 0 {
		q.X = c2.Z - c3.Y
		q.Y = c3.X - c1.Z
		q.Z = c1.Y - c2.X
		q.W = trace + 1.0
	} else if c1.X > c2.Y && c1.X > c3.Z {
		q.X = c1.X - c2.Y - c3.Z + 1.0
		q.Y = c2.X + c1.Y
		q.Z = c3.X + c1.Z
		q.W = c2.Z - c3.Y
	} else if c2.Y > c3.Z {
		q.X = c1.Y + c2.X
		q.Y = c2.Y - c3.Z - c1.X + 1.0
		q.Z = c3.Y + c2.Z
		q.W = c3.X - c1.Z
	} else {
		q.X = c1.Z + c3.X
		q.Y = c2.Z + c3.Y
		q.Z = c3.Z - c1.X - c2.Y + 1.0
		q.W = c1.Y - c2.X
	}
	return q.Normalize()
}

// QuatBetweenUnitVectors computes a unit quaternion rotating unit vector v1 to unit vector v2 (mirrors b3ComputeQuatBetweenUnitVectors).
func QuatBetweenUnitVectors(v1, v2 Vec3) (Quat, error) {
	if !isFiniteVec3(v1) || !isFiniteVec3(v2) {
		return Quat{}, ErrNonFinite
	}
	u1, l1 := v1.LengthAndNormalize()
	u2, l2 := v2.LengthAndNormalize()
	if l1 < float32Epsilon || l2 < float32Epsilon {
		return Quat{}, ErrInvalidRotation
	}
	m := u1.Lerp(u2, 0.5)
	tol := float32(100.0 * float32Epsilon)
	var out Quat
	if m.LengthSquared() > tol*tol {
		cv := u1.Cross(m)
		out = Quat{X: cv.X, Y: cv.Y, Z: cv.Z, W: u1.Dot(m)}
	} else if absF32(u1.X) > 0.5 {
		out = Quat{X: u1.Y, Y: -u1.X, Z: 0, W: 0}
	} else {
		out = Quat{X: 0, Y: u1.Z, Z: -u1.Y, W: 0}
	}
	return out.Normalize(), nil
}

// LerpPos linearly interpolates between world positions a and b by t (mirrors b3LerpPosition).
func LerpPos(a, b Pos, t float32) Pos {
	om := PosScalar(1.0 - t)
	ts := PosScalar(t)
	return Pos{
		X: om*a.X + ts*b.X,
		Y: om*a.Y + ts*b.Y,
		Z: om*a.Z + ts*b.Z,
	}
}

// InvTransformPoint maps a world-space point into t's local frame (mirrors b3InvTransformWorldPoint).
func (t Transform) InvTransformPoint(worldPoint Pos) Vec3 {
	d := worldPoint.Sub(t.P)
	return t.Q.InvRotateVector(d)
}

// MulLocal composes world transform t with local transform local (mirrors b3MulWorldTransforms).
func (t Transform) MulLocal(local LocalTransform) Transform {
	return Transform{
		P: t.P.Offset(t.Q.RotateVector(local.P)),
		Q: t.Q.Mul(local.Q),
	}
}

// InvMul computes the relative local transform of frame other in t's frame (mirrors b3InvMulWorldTransforms).
func (t Transform) InvMul(other Transform) LocalTransform {
	return LocalTransform{
		P: t.Q.InvRotateVector(other.P.Sub(t.P)),
		Q: t.Q.InvMul(other.Q),
	}
}

// ToRelative shifts world transform t into the frame of base position (mirrors b3ToRelativeTransform).
func (t Transform) ToRelative(base Pos) LocalTransform {
	return LocalTransform{
		P: t.P.Sub(base),
		Q: t.Q,
	}
}

// Mul composes local transforms t and other (mirrors b3MulTransforms).
func (t LocalTransform) Mul(other LocalTransform) LocalTransform {
	return LocalTransform{
		P: t.Q.RotateVector(other.P).Add(t.P),
		Q: t.Q.Mul(other.Q),
	}
}

// InvMul computes inv(t) * other (mirrors b3InvMulTransforms).
func (t LocalTransform) InvMul(other LocalTransform) LocalTransform {
	return LocalTransform{
		P: t.Q.InvRotateVector(other.P.Sub(t.P)),
		Q: t.Q.InvMul(other.Q),
	}
}

// Invert returns the inverse of local transform t (mirrors b3InvertTransform).
func (t LocalTransform) Invert() LocalTransform {
	return LocalTransform{
		P: t.Q.InvRotateVector(t.P.Neg()),
		Q: t.Q.Conjugate(),
	}
}

// TransformPoint maps v through local transform t (mirrors b3TransformPoint).
func (t LocalTransform) TransformPoint(v Vec3) Vec3 {
	return t.Q.RotateVector(v).Add(t.P)
}

// InvTransformPoint maps v through inverse local transform t (mirrors b3InvTransformPoint).
func (t LocalTransform) InvTransformPoint(v Vec3) Vec3 {
	return t.Q.InvRotateVector(v.Sub(t.P))
}

// ToWorld promotes local transform t to a world Transform (mirrors b3MakeWorldTransform).
func (t LocalTransform) ToWorld() Transform {
	return Transform{
		P: PosFromVec3(t.P),
		Q: t.Q,
	}
}

func roundDownFloat(x float64) float32 {
	f := float32(x)
	if expectedDoublePrecision && float64(f) > x {
		return math.Nextafter32(f, -math.MaxFloat32)
	}
	return f
}

func roundUpFloat(x float64) float32 {
	f := float32(x)
	if expectedDoublePrecision && float64(f) < x {
		return math.Nextafter32(f, math.MaxFloat32)
	}
	return f
}

// OffsetAABB translates localBox by world origin, rounding outward in box3d_double mode (mirrors b3OffsetAABB).
func OffsetAABB(localBox AABB, origin Pos) AABB {
	return AABB{
		LowerBound: Vec3{
			X: roundDownFloat(float64(origin.X) + float64(localBox.LowerBound.X)),
			Y: roundDownFloat(float64(origin.Y) + float64(localBox.LowerBound.Y)),
			Z: roundDownFloat(float64(origin.Z) + float64(localBox.LowerBound.Z)),
		},
		UpperBound: Vec3{
			X: roundUpFloat(float64(origin.X) + float64(localBox.UpperBound.X)),
			Y: roundUpFloat(float64(origin.Y) + float64(localBox.UpperBound.Y)),
			Z: roundUpFloat(float64(origin.Z) + float64(localBox.UpperBound.Z)),
		},
	}
}

// Matrix3FromQuat converts unit quaternion q into a 3x3 rotation matrix (mirrors b3MakeMatrixFromQuat).
func Matrix3FromQuat(q Quat) Matrix3 {
	xx := q.X * q.X
	yy := q.Y * q.Y
	zz := q.Z * q.Z
	xy := q.X * q.Y
	xz := q.X * q.Z
	xw := q.X * q.W
	yz := q.Y * q.Z
	yw := q.Y * q.W
	zw := q.Z * q.W
	return Matrix3{
		CX: Vec3{X: 1.0 - 2.0*(yy+zz), Y: 2.0 * (xy + zw), Z: 2.0 * (xz - yw)},
		CY: Vec3{X: 2.0 * (xy - zw), Y: 1.0 - 2.0*(xx+zz), Z: 2.0 * (yz + xw)},
		CZ: Vec3{X: 2.0 * (xz + yw), Y: 2.0 * (yz - xw), Z: 1.0 - 2.0*(xx+yy)},
	}
}

// Steiner returns the parallel-axis rotational inertia offset matrix for mass at origin (mirrors b3Steiner).
func Steiner(mass float32, origin Vec3) Matrix3 {
	ixx := mass * (origin.Y*origin.Y + origin.Z*origin.Z)
	iyy := mass * (origin.X*origin.X + origin.Z*origin.Z)
	izz := mass * (origin.X*origin.X + origin.Y*origin.Y)
	ixy := -mass * origin.X * origin.Y
	ixz := -mass * origin.X * origin.Z
	iyz := -mass * origin.Y * origin.Z
	return Matrix3{
		CX: Vec3{X: ixx, Y: ixy, Z: ixz},
		CY: Vec3{X: ixy, Y: iyy, Z: iyz},
		CZ: Vec3{X: ixz, Y: iyz, Z: izz},
	}
}

// Det returns the determinant of m (mirrors b3Det).
func (m Matrix3) Det() float32 {
	return m.CX.Dot(m.CY.Cross(m.CZ))
}

// MulVec multiplies column-major matrix m by column vector v (mirrors b3MulMV).
func (m Matrix3) MulVec(v Vec3) Vec3 {
	return Vec3{
		X: m.CX.X*v.X + m.CY.X*v.Y + m.CZ.X*v.Z,
		Y: m.CX.Y*v.X + m.CY.Y*v.Y + m.CZ.Y*v.Z,
		Z: m.CX.Z*v.X + m.CY.Z*v.Y + m.CZ.Z*v.Z,
	}
}

// Negate returns -m (mirrors b3NegateMat3).
func (m Matrix3) Negate() Matrix3 {
	return Matrix3{CX: m.CX.Neg(), CY: m.CY.Neg(), CZ: m.CZ.Neg()}
}

// Add returns m + other (mirrors b3AddMM).
func (m Matrix3) Add(other Matrix3) Matrix3 {
	return Matrix3{CX: m.CX.Add(other.CX), CY: m.CY.Add(other.CY), CZ: m.CZ.Add(other.CZ)}
}

// Sub returns m - other (mirrors b3SubMM).
func (m Matrix3) Sub(other Matrix3) Matrix3 {
	return Matrix3{CX: m.CX.Sub(other.CX), CY: m.CY.Sub(other.CY), CZ: m.CZ.Sub(other.CZ)}
}

// Scale returns s * m (mirrors b3MulSM).
func (m Matrix3) Scale(s float32) Matrix3 {
	return Matrix3{CX: m.CX.Scale(s), CY: m.CY.Scale(s), CZ: m.CZ.Scale(s)}
}

// Mul returns m * other (mirrors b3MulMM).
func (m Matrix3) Mul(other Matrix3) Matrix3 {
	return Matrix3{
		CX: m.MulVec(other.CX),
		CY: m.MulVec(other.CY),
		CZ: m.MulVec(other.CZ),
	}
}

// Transpose returns the transpose of m (mirrors b3Transpose).
func (m Matrix3) Transpose() Matrix3 {
	return Matrix3{
		CX: Vec3{X: m.CX.X, Y: m.CY.X, Z: m.CZ.X},
		CY: Vec3{X: m.CX.Y, Y: m.CY.Y, Z: m.CZ.Y},
		CZ: Vec3{X: m.CX.Z, Y: m.CY.Z, Z: m.CZ.Z},
	}
}

// InvertT returns the adjugate/det without final transpose (mirrors b3InvertT, identical to Invert for symmetric matrices).
func (m Matrix3) InvertT() Matrix3 {
	det := m.Det()
	if absF32(det) > 1000.0*float32MinNormal && isFinite32(det) {
		invDet := 1.0 / det
		return Matrix3{
			CX: m.CY.Cross(m.CZ).Scale(invDet),
			CY: m.CZ.Cross(m.CX).Scale(invDet),
			CZ: m.CX.Cross(m.CY).Scale(invDet),
		}
	}
	return Matrix3{}
}

// Invert returns the general 3x3 inverse of m, or zero Matrix3 if singular (mirrors b3InvertMatrix).
func (m Matrix3) Invert() Matrix3 {
	return m.InvertT().Transpose()
}

// Solve3 solves m * x = b for x, returning zero Vec3 if singular (mirrors b3Solve3).
func (m Matrix3) Solve3(b Vec3) Vec3 {
	det := m.Det()
	if absF32(det) > 1000.0*float32MinNormal && isFinite32(det) {
		invDet := 1.0 / det
		s0 := m.CY.Cross(m.CZ)
		s1 := m.CZ.Cross(m.CX)
		s2 := m.CX.Cross(m.CY)
		return Vec3{
			X: invDet * s0.Dot(b),
			Y: invDet * s1.Dot(b),
			Z: invDet * s2.Dot(b),
		}
	}
	return Vec3{}
}

// Abs returns the component-wise absolute value of m (mirrors b3AbsMatrix3).
func (m Matrix3) Abs() Matrix3 {
	return Matrix3{CX: m.CX.Abs(), CY: m.CY.Abs(), CZ: m.CZ.Abs()}
}

// MakeAABB computes the bounding box of points expanded by radius >= 0 (mirrors b3MakeAABB).
func MakeAABB(points []Vec3, radius float32) (AABB, error) {
	if len(points) == 0 {
		return AABB{}, ErrInvalidGeometry
	}
	if !isFinite32(radius) {
		return AABB{}, ErrNonFinite
	}
	if radius < 0 {
		return AABB{}, ErrInvalidGeometry
	}
	for _, p := range points {
		if !isFiniteVec3(p) {
			return AABB{}, ErrNonFinite
		}
	}
	lo, hi := points[0], points[0]
	for _, p := range points[1:] {
		lo = lo.Min(p)
		hi = hi.Max(p)
	}
	r := Vec3{X: radius, Y: radius, Z: radius}
	return AABB{LowerBound: lo.Sub(r), UpperBound: hi.Add(r)}, nil
}

// IsValid reports whether a has finite bounds with LowerBound <= UpperBound (mirrors b3IsValidAABB).
func (a AABB) IsValid() bool {
	if !isFiniteVec3(a.LowerBound) || !isFiniteVec3(a.UpperBound) {
		return false
	}
	return a.LowerBound.X <= a.UpperBound.X &&
		a.LowerBound.Y <= a.UpperBound.Y &&
		a.LowerBound.Z <= a.UpperBound.Z
}

// IsSane reports whether a is valid and bounded within ±LocalHugeCoord * LengthUnitsPerMeter (mirrors b3IsSaneAABB).
func (a AABB) IsSane() bool {
	if !a.IsValid() {
		return false
	}
	lim := float32(effectiveLocalHugeCoord())
	return a.LowerBound.X >= -lim && a.LowerBound.Y >= -lim && a.LowerBound.Z >= -lim &&
		a.UpperBound.X <= lim && a.UpperBound.Y <= lim && a.UpperBound.Z <= lim
}

// Contains reports whether a fully contains other (mirrors b3AABB_Contains).
func (a AABB) Contains(other AABB) bool {
	return a.LowerBound.X <= other.LowerBound.X && other.UpperBound.X <= a.UpperBound.X &&
		a.LowerBound.Y <= other.LowerBound.Y && other.UpperBound.Y <= a.UpperBound.Y &&
		a.LowerBound.Z <= other.LowerBound.Z && other.UpperBound.Z <= a.UpperBound.Z
}

// Overlaps reports whether a and other intersect (mirrors b3AABB_Overlaps).
func (a AABB) Overlaps(other AABB) bool {
	return !(other.LowerBound.X > a.UpperBound.X || other.UpperBound.X < a.LowerBound.X ||
		other.LowerBound.Y > a.UpperBound.Y || other.UpperBound.Y < a.LowerBound.Y ||
		other.LowerBound.Z > a.UpperBound.Z || other.UpperBound.Z < a.LowerBound.Z)
}

// Area returns the surface area of a (mirrors b3AABB_Area).
func (a AABB) Area() float32 {
	d := a.UpperBound.Sub(a.LowerBound)
	return 2.0 * (d.X*d.Y + d.Y*d.Z + d.Z*d.X)
}

// Center returns the midpoint of a (mirrors b3AABB_Center).
func (a AABB) Center() Vec3 {
	return a.LowerBound.Add(a.UpperBound).Scale(0.5)
}

// Extents returns the half-extents of a (mirrors b3AABB_Extents).
func (a AABB) Extents() Vec3 {
	return a.UpperBound.Sub(a.LowerBound).Scale(0.5)
}

// ClosestPoint clamps point onto or inside a (mirrors b3ClosestPointToAABB).
func (a AABB) ClosestPoint(point Vec3) Vec3 {
	return point.Clamp(a.LowerBound, a.UpperBound)
}

// Union returns the smallest AABB containing both a and other (mirrors b3AABB_Union).
func (a AABB) Union(other AABB) AABB {
	return AABB{
		LowerBound: a.LowerBound.Min(other.LowerBound),
		UpperBound: a.UpperBound.Max(other.UpperBound),
	}
}

// Inflate expands (or shrinks) a by extension on every face (mirrors b3AABB_Inflate).
func (a AABB) Inflate(extension float32) AABB {
	r := Vec3{X: extension, Y: extension, Z: extension}
	return AABB{
		LowerBound: a.LowerBound.Sub(r),
		UpperBound: a.UpperBound.Add(r),
	}
}

// Transform computes the enclosing AABB of a rotated and translated by xf (mirrors b3AABB_Transform).
func (a AABB) Transform(xf LocalTransform) AABB {
	c := xf.TransformPoint(a.Center())
	e := a.Extents()
	absR := Matrix3FromQuat(xf.Q).Abs()
	he := absR.MulVec(e)
	return AABB{
		LowerBound: c.Sub(he),
		UpperBound: c.Add(he),
	}
}

// PointToSegmentDistance returns the point on segment [a, b] closest to q (mirrors b3PointToSegmentDistance).
func PointToSegmentDistance(a, b, q Vec3) Vec3 {
	ab := b.Sub(a)
	aq := q.Sub(a)
	alpha := ab.Dot(aq)
	if alpha <= 0 {
		return a
	}
	denom := ab.Dot(ab)
	if alpha > denom || denom <= 0 {
		return b
	}
	return a.MulAdd(alpha/denom, ab)
}

// LineDistance returns the closest points between two infinite lines p1 + s1*d1 and p2 + s2*d2 (mirrors b3LineDistance).
func LineDistance(p1, d1, p2, d2 Vec3) (SegmentDistanceResult, error) {
	if !isFiniteVec3(p1) || !isFiniteVec3(d1) || !isFiniteVec3(p2) || !isFiniteVec3(d2) {
		return SegmentDistanceResult{}, ErrNonFinite
	}
	a11 := d1.Dot(d1)
	d22 := d2.Dot(d2)
	if a11 <= 1000.0*float32MinNormal || d22 <= 1000.0*float32MinNormal {
		return SegmentDistanceResult{}, ErrInvalidGeometry
	}
	a12 := -d1.Dot(d2)
	a21 := d2.Dot(d1)
	a22 := -d22

	w := p1.Sub(p2)
	b1 := -d1.Dot(w)
	b2 := -d2.Dot(w)

	det := a11*a22 - a12*a21
	if det*det < 1000.0*float32MinNormal {
		s1 := p2.Sub(p1).Dot(d1) / a11
		return SegmentDistanceResult{
			Point1:    p1.MulAdd(s1, d1),
			Fraction1: s1,
			Point2:    p2,
			Fraction2: 0,
		}, nil
	}
	s1 := (a22*b1 - a12*b2) / det
	s2 := (a11*b2 - a21*b1) / det
	return SegmentDistanceResult{
		Point1:    p1.MulAdd(s1, d1),
		Fraction1: s1,
		Point2:    p2.MulAdd(s2, d2),
		Fraction2: s2,
	}, nil
}

// SegmentDistance returns the closest points between finite segments [p1, q1] and [p2, q2] (mirrors b3SegmentDistance).
func SegmentDistance(p1, q1, p2, q2 Vec3) SegmentDistanceResult {
	d1 := q1.Sub(p1)
	d2 := q2.Sub(p2)
	r := p1.Sub(p2)

	a := d1.Dot(d1)
	b := d1.Dot(d2)
	c := d1.Dot(r)
	e := d2.Dot(d2)
	f := d2.Dot(r)

	eps := float32(100.0 * float32Epsilon)
	if a < eps && e < eps {
		return SegmentDistanceResult{Point1: p1, Point2: p2}
	}
	if a < eps {
		s2 := ClampFloat(f/e, 0, 1)
		return SegmentDistanceResult{Point1: p1, Point2: p2.MulAdd(s2, d2), Fraction2: s2}
	}
	if e < eps {
		s1 := ClampFloat(-c/a, 0, 1)
		return SegmentDistanceResult{Point1: p1.MulAdd(s1, d1), Fraction1: s1, Point2: p2}
	}

	denom := a*e - b*b
	var s1 float32
	if denom > 1000.0*float32MinNormal {
		s1 = ClampFloat((b*f-c*e)/denom, 0, 1)
	}
	s2 := (b*s1 + f) / e
	if s2 < 0 {
		s1 = ClampFloat(-c/a, 0, 1)
		s2 = 0
	} else if s2 > 1 {
		s1 = ClampFloat((b-c)/a, 0, 1)
		s2 = 1
	}
	return SegmentDistanceResult{
		Point1:    p1.MulAdd(s1, d1),
		Fraction1: s1,
		Point2:    p2.MulAdd(s2, d2),
		Fraction2: s2,
	}
}

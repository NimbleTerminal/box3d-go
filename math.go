package box3d

import "math"

// Version describes the linked Box3D library's semantic version.
type Version struct {
	Major    int
	Minor    int
	Revision int
}

// Vec3 is a 3D float32 vector used for velocities, forces, torques, local
// offsets, normals, and extents.
type Vec3 struct {
	X, Y, Z float32
}

// Add returns v + other.
func (v Vec3) Add(other Vec3) Vec3 {
	return Vec3{X: v.X + other.X, Y: v.Y + other.Y, Z: v.Z + other.Z}
}

// Sub returns v - other.
func (v Vec3) Sub(other Vec3) Vec3 {
	return Vec3{X: v.X - other.X, Y: v.Y - other.Y, Z: v.Z - other.Z}
}

// Scale returns s * v.
func (v Vec3) Scale(s float32) Vec3 {
	return Vec3{X: s * v.X, Y: s * v.Y, Z: s * v.Z}
}

// Dot returns the dot product of v and other.
func (v Vec3) Dot(other Vec3) float32 {
	return v.X*other.X + v.Y*other.Y + v.Z*other.Z
}

// Length returns the Euclidean length of v.
func (v Vec3) Length() float32 {
	return float32(math.Sqrt(float64(v.X)*float64(v.X) + float64(v.Y)*float64(v.Y) + float64(v.Z)*float64(v.Z)))
}

// Pos is a world-space position in meters, corresponding to Box3D's b3Pos.
// Keeping Pos distinct from Vec3 separates absolute world coordinates from
// frame-local vectors, velocities, and forces so large-world double-precision
// builds can widen Pos without changing local math types.
type Pos struct {
	X, Y, Z PosScalar
}

// PosFromVec3 promotes a float32 vector to a world position (mirrors b3ToPos).
func PosFromVec3(v Vec3) Pos {
	return Pos{X: PosScalar(v.X), Y: PosScalar(v.Y), Z: PosScalar(v.Z)}
}

// Vec3 converts a world position to a float32 vector (mirrors b3ToVec3; lossy
// far from the origin in double-precision builds).
func (p Pos) Vec3() Vec3 {
	return Vec3{X: float32(p.X), Y: float32(p.Y), Z: float32(p.Z)}
}

// Sub returns the displacement p - other as a float32 Vec3 (mirrors b3SubPos).
func (p Pos) Sub(other Pos) Vec3 {
	return Vec3{
		X: float32(p.X - other.X),
		Y: float32(p.Y - other.Y),
		Z: float32(p.Z - other.Z),
	}
}

// Offset translates p by a float32 delta vector (mirrors b3OffsetPos).
func (p Pos) Offset(delta Vec3) Pos {
	return Pos{
		X: p.X + PosScalar(delta.X),
		Y: p.Y + PosScalar(delta.Y),
		Z: p.Z + PosScalar(delta.Z),
	}
}

// Quat is a rotation quaternion stored as imaginary vector (X, Y, Z) and real
// scalar W, matching Box3D's b3Quat { b3Vec3 v; float s; } memory layout.
type Quat struct {
	X, Y, Z, W float32
}

// IdentityQuat returns the identity rotation quaternion (0, 0, 0, 1).
func IdentityQuat() Quat {
	return Quat{W: 1}
}

// QuatFromAxisAngle constructs a unit quaternion rotating by radians around axis.
// Returns an error if axis or radians is non-finite or axis has near-zero length.
func QuatFromAxisAngle(axis Vec3, radians float32) (Quat, error) {
	if !isFiniteVec3(axis) || !isFinite32(radians) {
		return Quat{}, ErrNonFinite
	}
	lenSq := float64(axis.X)*float64(axis.X) + float64(axis.Y)*float64(axis.Y) + float64(axis.Z)*float64(axis.Z)
	if lenSq <= 1e-24 || math.IsInf(lenSq, 0) {
		return Quat{}, ErrInvalidRotation
	}
	invLen := 1.0 / math.Sqrt(lenSq)
	ux := float64(axis.X) * invLen
	uy := float64(axis.Y) * invLen
	uz := float64(axis.Z) * invLen

	half := 0.5 * float64(radians)
	s, c := math.Sincos(half)
	q := Quat{
		X: float32(s * ux),
		Y: float32(s * uy),
		Z: float32(s * uz),
		W: float32(c),
	}
	return q.Normalize(), nil
}

// Normalize returns a unit-length copy of q, or IdentityQuat if q is near zero.
func (q Quat) Normalize() Quat {
	lenSq := float64(q.X)*float64(q.X) + float64(q.Y)*float64(q.Y) + float64(q.Z)*float64(q.Z) + float64(q.W)*float64(q.W)
	if !(lenSq > 1e-30) || math.IsInf(lenSq, 0) {
		return IdentityQuat()
	}
	inv := 1.0 / math.Sqrt(lenSq)
	return Quat{
		X: float32(float64(q.X) * inv),
		Y: float32(float64(q.Y) * inv),
		Z: float32(float64(q.Z) * inv),
		W: float32(float64(q.W) * inv),
	}
}

// IsNormalized reports whether q is finite and unit length within Box3D's tolerance.
func (q Quat) IsNormalized() bool {
	return isValidQuat(q) == nil
}

// RotateVector rotates v by unit quaternion q.
func (q Quat) RotateVector(v Vec3) Vec3 {
	qv := Vec3{X: q.X, Y: q.Y, Z: q.Z}
	// v + 2 * cross(q.v, cross(q.v, v) + q.w * v)
	t1 := crossVec3(qv, v)
	t2 := Vec3{X: t1.X + q.W*v.X, Y: t1.Y + q.W*v.Y, Z: t1.Z + q.W*v.Z}
	t3 := crossVec3(qv, t2)
	return Vec3{X: v.X + 2*t3.X, Y: v.Y + 2*t3.Y, Z: v.Z + 2*t3.Z}
}

func crossVec3(a, b Vec3) Vec3 {
	return Vec3{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}

// Transform is a world-space rigid pose (world position P and unit quaternion Q),
// corresponding to Box3D's b3WorldTransform.
type Transform struct {
	P Pos
	Q Quat
}

// IdentityTransform returns the world origin with identity rotation.
func IdentityTransform() Transform {
	return Transform{Q: IdentityQuat()}
}

// TransformPoint maps a body-local point into world space.
func (t Transform) TransformPoint(local Vec3) Pos {
	return t.P.Offset(t.Q.RotateVector(local))
}

// LocalTransform is a frame-local rigid pose (float32 translation and unit
// quaternion), corresponding to Box3D's b3Transform.
type LocalTransform struct {
	P Vec3
	Q Quat
}

// IdentityLocalTransform returns the zero translation with identity rotation.
func IdentityLocalTransform() LocalTransform {
	return LocalTransform{Q: IdentityQuat()}
}

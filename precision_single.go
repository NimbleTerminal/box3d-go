//go:build !box3d_double

package box3d

// PosScalar is the coordinate component type for world-space positions (float32
// in the standard single-precision build; float64 with -tags=box3d_double).
type PosScalar = float32

// HugeCoord is Box3D's world coordinate sanity bound in meters at 1 m/unit
// (B3_HUGE = 100 km in single-precision mode; 1,000,000 km in box3d_double mode).
const HugeCoord float32 = 1.0e5

const expectedDoublePrecision = false

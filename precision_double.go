//go:build box3d_double

package box3d

// PosScalar is the coordinate component type for world-space positions (float64
// when built in large-world mode with -tags=box3d_double).
type PosScalar = float64

// HugeCoord is Box3D's world coordinate sanity bound in meters at 1 m/unit
// (B3_HUGE = 1.0e9 m = 1,000,000 km in box3d_double mode).
const HugeCoord float32 = 1.0e9

const expectedDoublePrecision = true

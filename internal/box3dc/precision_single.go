//go:build cgo && !js && !box3d_double

package box3dc

// PosScalar matches box3d_pos_scalar (float32 in single-precision mode).
type PosScalar = float32

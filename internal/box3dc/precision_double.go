//go:build cgo && !js && box3d_double

package box3dc

/*
#cgo CFLAGS: -DBOX3D_DOUBLE_PRECISION
*/
import "C"

// PosScalar matches box3d_pos_scalar (float64 in BOX3D_DOUBLE_PRECISION mode).
type PosScalar = float64

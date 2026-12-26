//go:build js && wasm && box3d_double

package box3d

const (
	wasmTransformSize       = 40
	wasmBodyMoveEventSize   = 56
	wasmContactHitEventSize = 144
)

//go:build js && wasm && !box3d_double

package box3d

const (
	wasmTransformSize       = 28
	wasmBodyMoveEventSize   = 44
	wasmContactHitEventSize = 128
)

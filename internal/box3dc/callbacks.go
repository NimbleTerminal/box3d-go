//go:build cgo && !js

package box3dc

/*
#include <stdint.h>
*/
import "C"
import (
	"sync/atomic"
	"unsafe"
)

// HostCallbackHandler handles callbacks raised from C into Go.
type HostCallbackHandler func(kind, ctxOrWorld0 int32, payload unsafe.Pointer, payloadSize int32) int32

var hostCallbackHandler atomic.Value // stores HostCallbackHandler

// RegisterHostCallback installs the package-level C->Go callback handler.
func RegisterHostCallback(fn HostCallbackHandler) {
	hostCallbackHandler.Store(fn)
}

//export box3dcHostCallback
func box3dcHostCallback(kind, ctxOrWorld0 C.int32_t, payload unsafe.Pointer, payloadSize C.int32_t) C.int32_t {
	if v := hostCallbackHandler.Load(); v != nil {
		if fn, ok := v.(HostCallbackHandler); ok && fn != nil {
			return C.int32_t(fn(int32(kind), int32(ctxOrWorld0), payload, int32(payloadSize)))
		}
	}
	return 0
}

#!/usr/bin/env sh
# Compiles the vendored pure-C17 Box3D engine + bridge into a standalone,
# path-independent single-threaded WebAssembly reactor module (box3d.wasm)
# using zig cc.
set -eu

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
cd "$ROOT"

LC_ALL=C
export LC_ALL

OUT_DIR="cmd/box3d-wasm-assets/assets"
mkdir -p "$OUT_DIR"

ZIG_BIN="${ZIG:-zig}"

build_reactor() {
	out_file="$1"
	shift
	"$ZIG_BIN" cc \
		-target wasm32-wasi \
		-mexec-model=reactor \
		-O2 \
		-Wl,--strip-all \
		-ffile-prefix-map=.=box3d-go \
		-ffile-prefix-map="$ROOT"=box3d-go \
		-DNDEBUG \
		-std=gnu17 \
		-DBOX3D_DISABLE_SIMD \
		-ffp-contract=off \
		-Wno-unused-value \
		"$@" \
		-Iinternal/box3dc \
		-Iinternal/box3dc/box3d_vendor/include \
		-Iinternal/box3dc/box3d_vendor/src \
		internal/box3dc/bridge*.c \
		internal/box3dc/wasm_abi*.c \
		internal/box3dc/box3d_vendor/src/*.c \
		-o "$out_file"
	chmod 0644 "$out_file"
}

build_reactor "$OUT_DIR/box3d.wasm"
build_reactor "$OUT_DIR/box3d_double.wasm" -DBOX3D_DOUBLE_PRECISION

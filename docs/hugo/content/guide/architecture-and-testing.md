---
title: "Architecture, determinism & testing"
weight: 60
---

# Architecture, determinism & testing

## Package and bridge layout

```text
box3d-go/
├── id.go, defs.go, math.go, events.go, errors.go, validate.go, assets.go
├── backend_cgo.go                 # native CGo backend (//go:build cgo && !js)
├── backend_js.go                  # WebAssembly backend (//go:build js && wasm)
├── internal/box3dc/
│   ├── bridge.h, bridge.c         # flat pointer-free C17 bridge + _Static_assert checks
│   ├── bridge.go                  # CGo bindings + unsafe.Sizeof layout assertions
│   ├── wasm_abi.c                 # wasm32-wasi reactor exports & scratch buffer ABI
│   └── box3d_vendor/              # vendored Erin Catto Box3D 0.2.0-dev C17 headers & sources
├── cmd/box3d-wasm-assets/         # embeds box3d.wasm + box3d-shim.js for web builds
└── examples/
    ├── falling-box/               # dependency-free CLI example
    └── demos/                     # isolated module for the Booba TUI physics chamber
```

### Why a flat C17/WASI bridge?

1. **Zero Go pointers across CGo**: Every struct shared across `bridge.h` (`box3d_transform`, `box3d_body_move_event`, `box3d_sensor_touch_event`, `box3d_contact_touch_event`, `box3d_contact_hit_event`, `box3d_manifold`) contains strictly fixed-width scalar fields (`float`, `int32_t`, `uint16_t`, `uint32_t`, `uint64_t`) verified at compile time with C11 `_Static_assert` and Go `unsafe.Sizeof` / `unsafe.Offsetof` checks.
2. **Zero-allocation steady state**: Batch readers (`box3d_world_get_transforms`, `box3d_world_read_body_events`, `box3d_world_read_sensor_events`, `box3d_world_read_contact_events`, `box3d_contact_read_data`) return counts by value rather than via Go stack out-pointers, preventing CGo escape-analysis heap allocations (`0 allocs/op` verified by `testing.AllocsPerRun`).
3. **Downstream `go mod vendor` safety**: `internal/box3dc/bridge.go` embeds `box3d_vendor` into an unreferenced `embed.FS` (eliminated by the linker at zero binary size cost) so `go mod vendor` copies every C header/source file and edits to any `.c` or `.h` file invalidate `cmd/go`'s build cache automatically.

## Cross-compiler & cross-worker determinism

Box3D's constraint graph coloring and Soft Step solver are deterministic across thread counts (`1` worker vs `4` workers) and across runs. To achieve **bit-exact** `float32` parity across Clang, GCC, and `zig cc -target wasm32-wasi`, `box3d-go` disables floating-point FMA contraction in all C translation units:

- Clang / C17: `#pragma STDC FP_CONTRACT OFF`
- GCC: `#pragma GCC optimize ("fp-contract=off")`
- WASI reactor build (`scripts/build_wasm_shim.sh`): `-ffp-contract=off -DBOX3D_DISABLE_SIMD`

`TestCrossCompilerGoldenTrace` pins 64-bit FNV-1a digests of IEEE-754 `float32` transform bit patterns across 300 ticks of a 12-body multi-shape collision pile and verifies them on native Clang, native GCC (`TestGCCDeterminismParity`), and Node.js WebAssembly (`task test:wasm`).

## Reproducible `box3d.wasm` reactor

`task build-wasm-shim` (`scripts/build_wasm_shim.sh`) compiles `cmd/box3d-wasm-assets/assets/box3d.wasm` with `zig cc -target wasm32-wasi -mexec-model=reactor -O2 -Wl,--strip-all` and `-ffile-prefix-map` path normalization (`LC_ALL=C`, `chmod 0644`), so clean checkouts at any filesystem path produce bit-identical WebAssembly binaries with zero embedded local paths.

## Validation and fuzzing

Because Box3D uses `B3_ASSERT` internally for precondition checks, `box3d-go` validates every public input at the Go/C boundary before calling into Box3D:

- Finiteness and coordinate bounds (`HugeCoord = 100,000 m`), strict unit quaternion norm (`16 * FLT_EPSILON`), `Restitution` in `[0, 1]`, and minimum primitive dimensions (`MinBoxHalfExtent = 0.001 m`, sphere/capsule radius `>= 1e-4 m`).
- Dynamic mass & rotational inertia simulation in Box3D's exact `float32` accumulation order on shape creation, `Shape.Destroy(true)`, and `Body.ApplyMassFromShapes()`.
- 64-bit spatial-hash grid bounds (`maxSafeWeldGridCoord = 2^50`) for mesh vertex welding, plus allocation-leak checks via `box3d.AllocatedByteCount()`.

Run the full test and fuzzing suites with [Go Task](https://taskfile.dev):

```sh
task ci                     # fmt:check, vet (single & double, native & js/wasm), -race tests, Node js/wasm, builds
task test                   # includes single/double precision, downstream go mod vendor & C cache-invalidation tests
task test:double            # native CGo -tags=box3d_double -race
task test:wasm:double       # Node.js js/wasm -tags=box3d_double against box3d_double.wasm
task fuzz FUZZTIME=30s      # FuzzGeometryInputs + FuzzCollisionAssets
```

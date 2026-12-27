---
title: "Raycasting, spatial queries & WebAssembly"
weight: 50
---

# Raycasting, spatial queries & WebAssembly

## Closest-hit raycasting

`World.CastRayClosest(origin, translation, filter)` casts a finite ray segment from `origin` to `origin.Offset(translation)` and returns the closest shape intersection matching `filter`:

```go
filter := box3d.DefaultQueryFilter() // CategoryBits = AllMaskBits, MaskBits = AllMaskBits

hit, err := world.CastRayClosest(
	box3d.Pos{X: 0, Y: 0, Z: 10},
	box3d.Vec3{X: 0, Y: 0, Z: -20},
	filter,
)
if err != nil {
	return err
}
if hit.Hit {
	// hit.Shape, hit.Point, hit.Normal, hit.Fraction (in [0, 1])
	// hit.UserMaterialID, hit.TriangleIndex (-1 for convex shapes), hit.ChildIndex
}
```

Passing a zero-length `translation` returns the exact `origin` without an intersection (`hit.Hit == false`). Sensors are ignored by `CastRayClosest`, and `QueryFilter` honors each shape's `Filter.CategoryBits` and `Filter.MaskBits` (plus optional `filter.ID` and `filter.Name` tags recorded during deterministic replay).

## Visitor callbacks, zero-alloc collectors, and Character Mover

Every broad-phase world query provides **both** a visitor callback (supporting Box3D's clip/ignore/early-stop return semantics) **and** a zero-allocation `Append*` slice collector:

- `World.OverlapAABB` / `World.AppendOverlapAABB`
- `World.OverlapShape` / `World.AppendOverlapShape`
- `World.CastRay` / `World.AppendCastRay` (visitor returns `-1` to ignore, `0` to stop, `hit.Fraction` to clip to closest hit, or `1` to continue unclipped)
- `World.CastShape` / `World.AppendCastShape`
- `World.CastMover`, `World.CollideMover` / `World.AppendCollideMover`, `box3d.SolvePlanes`, and `box3d.ClipVector` for Quake/Source-style capsule character controllers
- Direct body/shape queries (`Body.CastRay`, `Body.CastShape`, `Body.OverlapShape`, `Body.CollideMover`, `Shape.RayCast`), standalone `box3d.DynamicTree`, and pairwise GJK `ShapeDistance`, `ShapeCast`, `TimeOfImpact`, and local `Collide*` narrow-phase functions.

## Running in WebAssembly (`GOOS=js GOARCH=wasm`)

Every public type, method, and error sentinel in `box3d-go` compiles unchanged for `GOOS=js GOARCH=wasm` with `CGO_ENABLED=0`.

Under the hood, the `js/wasm` backend delegates physics simulation to a standalone single-threaded `wasm32-wasi` reactor module (`box3d.wasm`, ~492 KiB) instantiated on `globalThis.__box3d` by `box3d-shim.js` **before** your Go `app.wasm` starts.

### 1. Stage the embedded WASI reactor assets

Run `cmd/box3d-wasm-assets` against your web output directory (pass `--double` for `box3d_double.wasm` when building Go with `-tags=box3d_double`, or `--all` to stage both):

```sh
go run nimbleterminal.dev/box3d-go/cmd/box3d-wasm-assets@latest dist/web/
```

The assets must come from the same `box3d-go` version your module requires. On a pre-release, replace `@latest` with
that version (for example `@v0.2.0-pre.1`), because `@latest` resolves to the last full release.

This writes two files into `dist/web/box3d/`:

- `dist/web/box3d/box3d.wasm` — deterministic Box3D `0.2.0`-dev C17 WASI reactor
- `dist/web/box3d/box3d-shim.js` — zero-dependency ES module loader that instantiates `box3d.wasm`, calls `_initialize()`, and exposes `globalThis.__box3d`

### 2. Initialize `box3d.wasm` before running Go WASM

In your browser bootstrap module (before `go.run(instance)`):

```js
import { loadBox3DWasm } from './box3d/box3d-shim.js';

// Instantiate and register globalThis.__box3d first:
await loadBox3DWasm('./box3d/box3d.wasm');

// Then instantiate and run your Go WebAssembly binary as usual:
const go = new Go();
const { instance } = await WebAssembly.instantiateStreaming(fetch('./app.wasm'), go.importObject);
await go.run(instance);
```

See [`web/sandbox.js`](https://github.com/NimbleTerminal/box3d-go/blob/main/web/sandbox.js) in the repository for a complete [Booba](https://github.com/NimbleTerminal/booba) Ghostty terminal bootstrap.

### 3. Running `js/wasm` unit tests in Node.js

`scripts/run_wasm_test.sh` preloads `box3d.wasm` in Node.js before delegating to Go's `wasm_exec_node.js`, allowing the entire unit and golden-trace test suite to execute in `< 0.25s`:

```sh
task test:wasm
task test:wasm:double
```

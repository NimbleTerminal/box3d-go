---
title: "box3d-go"
type: docs
bookToC: false
---

# box3d-go

Idiomatic, zero-dependency Go bindings to Erin Catto's [Box3D](https://github.com/erincatto/box3d) (`0.2.0`-dev (upstream `main` at `804557e`)) C17 3D rigid-body physics engine, with an identical Go API across native CGo and `GOOS=js GOARCH=wasm`.

[**Try the Box3D Physics Chamber in your browser →**](https://nimbleterminal.github.io/box3d-go/) The browser demo is the exact same Go Bubble Tea program you can run natively in a terminal (`task demo`), compiled to WebAssembly with [Booba](https://github.com/NimbleTerminal/booba).

## A first look

```go
wdef := box3d.DefaultWorldDef()
wdef.Gravity = box3d.Vec3{Z: -9.81}
world, _ := box3d.NewWorld(wdef)
defer world.Destroy()

bdef := box3d.DefaultBodyDef()
bdef.Type = box3d.DynamicBody
bdef.Position = box3d.Pos{Z: 4}
crate, _ := world.CreateBody(bdef)
_, _ = crate.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5))

_ = world.Step(1.0/60.0, 4)
xf, _ := crate.Transform()
```

[Getting started](guide/getting-started/) turns that into a complete simulation with a static floor, dynamic bodies, and clean resource teardown.

## What it does

- **Zero external Go dependencies**: Box3D's pure-C17 sources are vendored directly under `internal/box3dc/box3d_vendor`, so `go get` and `go mod vendor` work anywhere a C17 compiler is available, without `cmake` or prebuilt native `.a` archives.
- **Native CGo & WebAssembly parity**: `GOOS=js GOARCH=wasm` drives an embedded, reproducible `wasm32-wasi` Box3D reactor (`box3d.wasm`) with the exact same Go types, sentinel errors, and bit-deterministic float32 results as native Clang and GCC builds.
- **Generational value handles & boundary guards**: `World`, `Body`, `Shape`, `Contact`, `Hull`, `Mesh`, and `HeightField` are pointer-free comparable structs with generation counters, refcounted static asset lifetimes, NaN/Inf/degeneracy rejection, and Box3D-exact `float32` inertia invertibility checks.
- **Full 3D collision geometry**: `Box`, `Sphere`, `Capsule`, Quickhull convex `Hull` (including non-uniform and mirrored `CreateTransformedHullShape`), static triangle-mesh BVH `Mesh`, and compressed static terrain `HeightField` with cell holes.
- **Zero-allocation batch transforms, events & contacts**: Batched `World.Transforms`, post-step `BodyEventsInto`, `SensorEventsInto`, and `ContactEventsInto`, active `Shape.AppendSensorOverlaps`, multi-manifold `ContactData`, and closest-hit raycasting (`World.CastRayClosest`).

## Where to look

- **[Guide](guide/)**: from a first simulation through bodies, collision assets, post-step events, raycasting, WebAssembly deployment, and bridge internals.
- **[ntbox3d](https://nimbleterminal.github.io/ntbox3d/docs/)**: higher-level scene node binding, sub-tick render interpolation, and Gerstner wave buoyancy for [`nt3d`](https://github.com/NimbleTerminal/nt3d).
- **API reference**: `go doc nimbleterminal.dev/box3d-go` or [pkg.go.dev/nimbleterminal.dev/box3d-go](https://pkg.go.dev/nimbleterminal.dev/box3d-go).

## Source

`box3d-go` is MIT-licensed, copyright Neomantra Corp. Source and issues are on [GitHub](https://github.com/NimbleTerminal/box3d-go).

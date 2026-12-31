---
title: "Getting started"
weight: 10
---

# Getting started

## Install

`box3d-go` is a zero-dependency Go module (`nimbleterminal.dev/box3d-go`) requiring Go 1.27 or later:

```sh
go get nimbleterminal.dev/box3d-go@latest
```

`@latest` installs `v0.1.0`, which wraps Box3D `v0.1.0`. This page describes the `v0.2.0` pre-releases, which track
Box3D `main` ahead of its `0.2.0` release and change the API (see the [changelog](https://github.com/NimbleTerminal/box3d-go/blob/main/CHANGELOG.md)). To use one, name it:

```sh
go get nimbleterminal.dev/box3d-go@v0.2.0-pre.1
```

- **Native builds (`cgo && !js`)** compile the vendored pure-C17 Box3D `0.2.0`-dev sources automatically via `go build` using your system C17 compiler (Clang, GCC, or MinGW). No external C libraries, `pkg-config`, or `cmake` steps are required.
- **WebAssembly builds (`GOOS=js GOARCH=wasm`)** compile with `CGO_ENABLED=0` and talk to an embedded `wasm32-wasi` Box3D reactor (`box3d.wasm`). See [Raycasting & WebAssembly](../raycasting-and-wasm/) for browser setup.

## Units and coordinate conventions

Box3D uses **SI units** (meters, kilograms, seconds, radians, newtons, newton-meters) in a **right-handed** coordinate frame with **no hardcoded up-axis**:

- For **Z-up** worlds (matching [`nt3d`](https://github.com/NimbleTerminal/nt3d) and [`ntbox3d`](https://github.com/NimbleTerminal/ntbox3d)), set `wdef.Gravity = box3d.Vec3{Z: -9.81}`.
- For **Y-up** worlds (Box3D's `DefaultWorldDef()` default), leave `wdef.Gravity = box3d.Vec3{Y: -10.0}` or set `{Y: -9.81}`.

Keep dynamic rigid bodies near human/engineering scales (`0.1 m` to `50 m`) for optimal Soft Step constraint convergence.

## A first simulation

Every definition struct (`WorldDef`, `BodyDef`, `ShapeDef`, `MeshDef`, `HeightFieldDef`) **must** be initialized via its `Default*Def()` constructor; passing a zero-initialized definition returns `box3d.ErrUninitializedDef`.

```go
package main

import (
	"fmt"
	"log"

	box3d "nimbleterminal.dev/box3d-go"
)

func main() {
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{Z: -9.81}
	world, err := box3d.NewWorld(wdef)
	if err != nil {
		log.Fatal(err)
	}
	defer world.Destroy()

	// Static ground slab whose top surface sits at Z = 0.
	groundDef := box3d.DefaultBodyDef()
	groundDef.Type = box3d.StaticBody
	groundDef.Position = box3d.Pos{Z: -0.5}
	ground, err := world.CreateBody(groundDef)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := ground.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(10, 10, 0.5)); err != nil {
		log.Fatal(err)
	}

	// Dynamic 1 m cube dropped from Z = 4 m.
	crateDef := box3d.DefaultBodyDef()
	crateDef.Type = box3d.DynamicBody
	crateDef.Position = box3d.Pos{Z: 4.0}
	crate, err := world.CreateBody(crateDef)
	if err != nil {
		log.Fatal(err)
	}
	shapeDef := box3d.DefaultShapeDef()
	shapeDef.Density = 500 // kg/m^3
	shapeDef.Friction = 0.5
	shapeDef.Restitution = 0.2
	if _, err := crate.CreateBoxShape(shapeDef, box3d.NewCube(0.5)); err != nil {
		log.Fatal(err)
	}

	// Advance 120 fixed 60 Hz ticks with 4 Soft Step substeps per tick.
	for step := 1; step <= 120; step++ {
		if err := world.Step(1.0/60.0, 4); err != nil {
			log.Fatal(err)
		}
		if step%30 == 0 {
			pos, _ := crate.Position()
			awake, _ := crate.IsAwake()
			fmt.Printf("step=%3d z=%.4f m awake=%v\n", step, pos.Z, awake)
		}
	}
}
```

## Generational handles and errors

All handles in `box3d-go` are small, pointer-free value types safe to use as Go `map` keys and across `==` comparisons without retaining GC pointers:

| Handle | Size | Scope | Invalidated by |
| :--- | :--- | :--- | :--- |
| `World` | 4 B | Process (`MaxWorlds = 128`) | `World.Destroy()` |
| `Body` | 12 B | Owned by `World` | `Body.Destroy()` or `World.Destroy()` |
| `Shape` | 12 B | Owned by `Body` / `World` | `Shape.Destroy(...)`, `Body.Destroy()`, or `World.Destroy()` |
| `Contact` | 12 B | Ephemeral broadphase/touching pair | Shapes separating, filter change, or body/shape/world destruction |
| `Hull`, `Mesh`, `HeightField` | 8 B | Process-wide reusable collision assets | `Asset.Destroy()` (native memory freed once last referencing `Shape` is destroyed) |

Stale or zero handles never trigger C assertions or undefined memory access. Instead, `IsValid()` returns `false` and mutators/accessors return typed sentinel errors testable via `errors.Is` (`ErrInvalidWorld`, `ErrInvalidBody`, `ErrInvalidShape`, `ErrInvalidContact`, `ErrInvalidHull`, `ErrInvalidMesh`, `ErrInvalidHeightField`, `ErrNonFinite`, `ErrInvalidGeometry`, `ErrInvalidRotation`, `ErrInvalidConfig`).

## Where next

- [Worlds, bodies & transforms](../worlds-and-bodies/) covers Soft Step parameters, kinematic targets, deferred mass updates, and zero-allocation transform batching.
- [Shapes, hulls, meshes & height fields](../shapes-and-assets/) details all six 3D collision primitives and reusable static assets.
- [Step events, sensors & contacts](../events-sensors-and-contacts/) shows how to process movement, trigger volumes, hit impacts, and contact manifolds after each step.

# box3d-go — Erin Catto's Box3D 3D rigid-body physics for Go and WebAssembly

<p>
    <a href="https://nimbleterminal.github.io/box3d-go/"><img src="https://img.shields.io/badge/Live%20Demo-E24F36" alt="Live Demo"></a>
    <a href="https://nimbleterminal.github.io/box3d-go/docs/"><img src="https://img.shields.io/badge/User%20Guide-6B2DAD" alt="User Guide"></a>
    <a href="https://github.com/NimbleTerminal/box3d-go/tags"><img src="https://img.shields.io/github/tag/NimbleTerminal/box3d-go.svg" alt="Latest Release"></a>
    <a href="https://pkg.go.dev/nimbleterminal.dev/box3d-go"><img src="https://pkg.go.dev/badge/nimbleterminal.dev/box3d-go.svg" alt="Go Reference"></a>
    <a href="https://github.com/NimbleTerminal/box3d-go/actions/workflows/go.yml"><img src="https://github.com/NimbleTerminal/box3d-go/actions/workflows/go.yml/badge.svg" alt="CI"></a>
    <a href="./LICENSE.txt"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
    <a href="./CODE_OF_CONDUCT.md"><img src="https://img.shields.io/badge/Contributor%20Covenant-2.1-4baaaa.svg" alt="Code Of Conduct"></a>
</p>

Idiomatic, zero-dependency Go bindings to Erin Catto's [Box3D](https://github.com/erincatto/box3d) (`0.2.0`-dev (upstream `main` at `804557e`)) C17 3D rigid-body physics engine, with an identical Go API across native CGo and `GOOS=js GOARCH=wasm`.

Box3D's pure-C17 sources are vendored directly inside the module—so `go get` and `go mod vendor` work out of the box with any C17 compiler—while browser and Node.js builds drive a reproducible embedded `wasm32-wasi` reactor (`box3d.wasm`). To bind rigid bodies and Gerstner wave buoyancy directly to [`nt3d`](https://github.com/NimbleTerminal/nt3d) scenes, see [`ntbox3d`](https://github.com/NimbleTerminal/ntbox3d).

**[Try the live browser demo →](https://nimbleterminal.github.io/box3d-go/)** · **[Read the user guide →](https://nimbleterminal.github.io/box3d-go/docs/)** · **[Getting started](https://nimbleterminal.github.io/box3d-go/docs/guide/getting-started/)** · **[Go reference](https://pkg.go.dev/nimbleterminal.dev/box3d-go)**

## Quickstart

```sh
go get nimbleterminal.dev/box3d-go@latest
```

`@latest` installs `v0.1.0`, which wraps Box3D `v0.1.0`. This page describes the `v0.2.0` pre-releases, which track
Box3D `main` ahead of its `0.2.0` release and change the API (see the [changelog](CHANGELOG.md)). To use one, name it:

```sh
go get nimbleterminal.dev/box3d-go@v0.2.0-pre.1
```

Requires Go 1.26 or later (plus a C17 compiler for native builds; `GOOS=js GOARCH=wasm` builds need no C toolchain).

```go
wdef := box3d.DefaultWorldDef()
wdef.Gravity = box3d.Vec3{Z: -9.81} // right-handed Z-up (or Y: -9.81 for Y-up)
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

See [Getting started](https://nimbleterminal.github.io/box3d-go/docs/guide/getting-started/) and [`examples/falling-box`](./examples/falling-box) (`task example`) for a complete runnable simulation.

## What's inside

- **Zero external Go dependencies** — The root `nimbleterminal.dev/box3d-go` module imports only the Go standard library. Box3D `0.2.0`-dev C17 sources live under `internal/box3dc/box3d_vendor` so `go build` and downstream `go mod vendor` carry every header and source file automatically.
- **Native CGo, WebAssembly & Large-World Double Precision** — The Box3D `0.2.0`-dev API, including the joints, queries, buoyancy, and non-blocking stepping added since `v0.1.0`, works identically across Clang/GCC CGo and `GOOS=js GOARCH=wasm`, in both default `float32` mode and `-tags=box3d_double` (`BOX3D_DOUBLE_PRECISION`, widening `Pos` and `Transform.P` to `float64` up to `10^9 m`). `cmd/box3d-wasm-assets` stages `box3d.wasm`, `box3d_double.wasm` (`--double` / `--all`), and `box3d-shim.js`.
- **Safe generational handles & boundary validation** — `World`, `Body`, `Shape`, `Joint`, `Contact`, `Hull`, `Mesh`, `HeightField`, `Compound`, `DynamicTree`, `Recording`, and `RecPlayer` are pointer-free comparable value handles with generation counters, refcounted static asset lifetimes, world-lock guards (`ErrWorldLocked`), and `float32` overflow/scale/inertia checks that return typed Go errors instead of hitting C `B3_ASSERT` traps.
- **3D collision primitives, Compounds & procedural geometry** — `Box`, `Sphere`, `Capsule`, Quickhull convex `Hull`, multi-material BVH `Mesh`, compressed terrain `HeightField`, deduplicated static `Compound` shapes (with portable byte serialization), procedural builders (`NewCylinderHull`, `NewConeHull`, `NewRockHull`, `NewGridMesh`, `NewWaveMesh`, `NewTorusMesh`, `NewWaveHeightField`, etc.), and raw topology snapshots.
- **All 9 Joint types & mid-step callbacks** — `ParallelJoint`, `DistanceJoint`, `FilterJoint`, `MotorJoint`, `PrismaticJoint`, `RevoluteJoint`, `SphericalJoint`, `WeldJoint`, and `WheelJoint`, post-step `World.JointEvents`, plus mid-step `CustomFilter`, `PreSolve`, `FrictionCallback`, `RestitutionCallback`, and external task scheduler hooks (`EnqueueTask` / `FinishTask`).
- **Spatial queries, Character Mover, Debug Draw & Deterministic Replay** — Both visitor callbacks (supporting clip/ignore/stop semantics) and zero-allocation `Append*` slice collectors for `OverlapAABB`, `OverlapShape`, `CastRay`, `CastShape`, and `CollideMover`; `CastMover`, `SolvePlanes`, and `ClipVector`; standalone `DynamicTree`, GJK `ShapeDistance`, `ShapeCast`, `TimeOfImpact`, and local narrow-phase `Collide*`; `World.Draw` debug rendering; and deterministic `'B3RC'` `Recording`, `ValidateReplay`, and keyframe-scrubbing `RecPlayer`.

### Packages

| Import path | Package | Purpose |
| :--- | :--- | :--- |
| [`nimbleterminal.dev/box3d-go`](https://pkg.go.dev/nimbleterminal.dev/box3d-go) | `box3d` | Worlds, rigid bodies, collision shapes, convex hulls, static meshes & height fields, post-step events, contacts, sensors, and raycasting |
| [`nimbleterminal.dev/box3d-go/cmd/box3d-wasm-assets`](https://pkg.go.dev/nimbleterminal.dev/box3d-go/cmd/box3d-wasm-assets) | `main` | CLI asset helper that writes the embedded `box3d.wasm` WASI reactor and `box3d-shim.js` loader into a web directory |

## Demos & Examples

The **[Box3D Physics Suite](https://nimbleterminal.github.io/box3d-go/)** (`examples/demos/cmd/sandbox`) is a multi-scene [Bubble Tea](https://github.com/charmbracelet/bubbletea) TUI running Box3D `0.2.0`-dev at 60 Hz on a subpixel Braille canvas—compiled to WebAssembly in the browser with [Booba](https://github.com/NimbleTerminal/booba) or run natively in your terminal (`task demo`). Because it lives in its own `examples/demos/go.mod`, Bubble Tea and Booba are never pulled into `box3d-go` consumers.

| Browser / Terminal | Command / Key | What it showcases |
| :--- | :--- | :--- |
| **[Interactive 3D Braille Suite ↗](https://nimbleterminal.github.io/box3d-go/)** | `task demo` · key `1` | **Physics Chamber** — Boxes, spheres, capsules, Quickhull crystals, concave V-bowl `Mesh`, kinematic paddle, `World.Explode` radial blast, gravity presets, and `CastRayClosest` laser scanner |
| **[Interactive 3D Braille Suite ↗](https://nimbleterminal.github.io/box3d-go/)** | `task demo` · key `2` | **Joints & Mechanisms Lab** — Motorized `RevoluteJoint` rotor, 6-plank suspension bridge with a breakable `ForceThreshold` hinge (`World.JointEvents`), `PrismaticJoint` elevator, spring `DistanceJoint`, `SphericalJoint`, and `WeldJoint` |
| **[Interactive 3D Braille Suite ↗](https://nimbleterminal.github.io/box3d-go/)** | `task demo` · key `3` | **Off-Road Rover** — `WheelJoint` suspension springs & motorized spin drive over a sculpted Z-up `HeightField`, `NewRockHull` boulders, and a byte-serialized `Compound` archway |
| **[Interactive 3D Braille Suite ↗](https://nimbleterminal.github.io/box3d-go/)** | `task demo` · key `4` | **Character Mover Arena** — Quake-style capsule controller (`CastMover`, `AppendCollideMover`, `SolvePlanes`, `ClipVector`), ramp & stairs, moving kinematic bridge, pushable crates, and `OverlapAABB` goal zone |
| **[Interactive 3D Braille Suite ↗](https://nimbleterminal.github.io/box3d-go/)** | keys `d` / `v` | **Cross-Scene `World.Draw` & `'B3RC'` Time-Scrubber** — Cycle `World.Draw` contact/AABB/graph-color overlays (`d`), or record live gameplay into a `'B3RC'` stream, verify deterministic hashes (`ValidateReplay`), and scrub frames backward/forward with `RecPlayer` (`v`, `,`, `.`) |
| Standalone CLI | `task example` | Minimal Z-up rigid-body drop (`./examples/falling-box`) |
| Standalone CLI | `task example:joints-and-replay` | Articulated joints, breakable `ForceThreshold` latch, `World.Draw`, `'B3RC'` `Recording`, 2-worker `ValidateReplay`, and `RecPlayer` seeking (`./examples/joints-and-replay`) |
| Standalone CLI | `task example:character-mover` | Capsule character controller (`CastMover`, `AppendCollideMover`, `SolvePlanes`, `ClipVector`) across ramp, stair step, serialized `Compound`, and crate (`./examples/character-mover`) |

To run tests, fuzzers, the native TUI demo, or the local web bundle + user guide (using [Go Task](https://taskfile.dev)):

```sh
task                        # fmt:check + vet (native & js/wasm) + race-enabled unit tests
task ci                     # full CI: fmt, vet, race tests, Node.js js/wasm suite, and builds
task fuzz                   # fuzz geometry, deferred mass, events, and collision assets
task demo                   # run the interactive 3D Braille physics chamber in your terminal
task build-site && task serve # serve the browser demo and /docs/ guide on http://127.0.0.1:8080
```

## User Guide

The **[box3d-go User Guide](https://nimbleterminal.github.io/box3d-go/docs/)** covers every part of the binding with runnable Go patterns:

- **Core simulation**: [Getting started](https://nimbleterminal.github.io/box3d-go/docs/guide/getting-started/) · [Worlds, bodies & transforms](https://nimbleterminal.github.io/box3d-go/docs/guide/worlds-and-bodies/) · [Shapes, hulls, meshes & height fields](https://nimbleterminal.github.io/box3d-go/docs/guide/shapes-and-assets/)
- **Queries, joints, replay & platforms**: [Step events, sensors & contacts](https://nimbleterminal.github.io/box3d-go/docs/guide/events-sensors-and-contacts/) · [Raycasting, spatial queries & WebAssembly](https://nimbleterminal.github.io/box3d-go/docs/guide/raycasting-and-wasm/) · [Joints, debug draw, replay & large worlds](https://nimbleterminal.github.io/box3d-go/docs/guide/joints-debug-and-recording/) · [Architecture, determinism & testing](https://nimbleterminal.github.io/box3d-go/docs/guide/architecture-and-testing/) · [`NOTES.md`](./NOTES.md)

The guide's Markdown source lives in [`docs/hugo/content/guide/`](./docs/hugo/content/guide/). To preview it locally, initialize the theme submodule (`git submodule update --init`) and run `task docs:hugo:serve` (requires [Hugo](https://gohugo.io/) >= 0.170 and [Dart Sass](https://sass-lang.com/dart-sass/)).

## Open Collaboration

Run `task ci` before submitting changes. [`NOTES.md`](./NOTES.md) documents Box3D header invariants and C/WASM bridge design, and [Architecture, determinism & testing](./docs/hugo/content/guide/architecture-and-testing.md) covers float32 inertia validation, golden-trace cross-compiler checks, and fuzzing.

Contributions and feedback are welcome. Please adhere to our [Code of Conduct](./CODE_OF_CONDUCT.md).

- [Report an issue](https://github.com/NimbleTerminal/box3d-go/issues)
- [Submit a pull request](https://github.com/NimbleTerminal/box3d-go/pulls)

## Acknowledgements

Thanks to **Erin Catto** for creating [Box3D](https://github.com/erincatto/box3d) (MIT; vendored under [`internal/box3dc/box3d_vendor`](./internal/box3dc/box3d_vendor)) and Box2D.

The interactive terminal and browser demo builds on [Booba](https://github.com/NimbleTerminal/booba), [ntwebterm](https://github.com/NimbleTerminal/ntwebterm), [Ghostty](https://ghostty.org), and [Charm](https://charm.land)'s [Bubble Tea](https://github.com/charmbracelet/bubbletea) and Lip Gloss, with [Zig](https://ziglang.org) compiling the reproducible `wasm32-wasi` C17 reactor.

The user guide uses the [hugo-book](https://github.com/alex-shpak/hugo-book) theme (MIT) and [Open Sans](https://fonts.google.com/specimen/Open+Sans) fonts ([SIL Open Font License](./docs/hugo/static/fonts/OFL.txt)).

## License

Released under the [MIT License](./LICENSE.txt).

Copyright (c) 2026 [Neomantra Corp](https://www.neomantra.com).

----
Made with :heart: and :fire: by the team behind [Nimble Terminal](https://nimbleterminal.dev).

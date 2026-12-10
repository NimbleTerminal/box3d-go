---
title: "Guide"
weight: 10
bookToC: false
---

# User Guide

How to simulate 3D rigid bodies with `box3d-go` natively and in WebAssembly.

- [Getting started](getting-started/) — installing, units & coordinate frames, a complete falling-box simulation, and generational handles.
- [Worlds, bodies & transforms](worlds-and-bodies/) — Soft Step tuning, static/kinematic/dynamic bodies, forces & impulses, deferred mass updates, and zero-allocation batched transform reads.
- [Shapes, hulls, meshes & height fields](shapes-and-assets/) — boxes, spheres, capsules, Quickhull convex polyhedra, static BVH triangle meshes, Z-up terrain height fields, `Compound` shapes, procedural geometry, materials, and collision filters.
- [Step events, sensors & contacts](events-sensors-and-contacts/) — post-step body move, sensor overlap, contact begin/end/hit, and joint threshold streams, mid-step callbacks (`CustomFilter`, `PreSolve`, `Friction`, `Restitution`), and multi-manifold contact readback.
- [Raycasting, spatial queries & WebAssembly](raycasting-and-wasm/) — ray/shape casts, AABB/shape overlaps (visitor callbacks & zero-alloc `Append*` collectors), Character Mover (`CastMover`, `CollideMover`, `SolvePlanes`), standalone `DynamicTree` & GJK/TOI, and running `box3d.wasm` / `box3d_double.wasm` in browsers or Node.js.
- [Joints, debug draw, replay & large worlds](joints-debug-and-recording/) — all 9 constraint joint types, `World.Draw` debug rendering, deterministic `'B3RC'` `Recording` & interactive `RecPlayer` scrubbing, and `-tags=box3d_double` large-world double precision.
- [Architecture, determinism & testing](architecture-and-testing/) — flat C17/WASI ABI design, `float32` inertia & scale validation, cross-compiler `-ffp-contract=off` golden traces (single & double precision), reproducible WASI builds, and fuzzing.

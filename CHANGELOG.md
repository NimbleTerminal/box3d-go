# Changelog

## Unreleased

Re-vendors Box3D from `v0.1.0` to upstream `main` at `804557e` (2026-12-15, reports version `0.2.0`).
This is a breaking change. Recordings, dynamic-tree snapshots, and compound bytes saved with
`v0.1.0` no longer load, and simulation results differ from `v0.1.0`.

- **Motion locks:** `MotionLocks`, `BodyDef.MotionLocks`, `Body.MotionLocks`, and `Body.SetMotionLocks`
  are removed. Use `BodyDef.FixedRotation` with `Body.SetFixedRotation` / `Body.IsFixedRotation` to stop
  all rotation, or the new `MotionLockJointDef` / `World.CreateMotionLockJoint` for per-axis locks.
- **Renamed:** `Body.WorldCenterOfMass` → `Body.WorldCenter`, `Body.LocalCenterOfMass` → `Body.LocalCenter`,
  `Body.CreateCompoundShape` → `Body.CreateBakedCompoundShape`, `DynamicTree.ValidateNoEnlarged` →
  `DynamicTree.ValidateNoMoved`, `Profile.ApplyRestitution` → `Profile.Restitution`,
  `ContactManifoldCountBuckets` → `MaxManifolds`, and `Collide{Sphere,Capsule,Hull}AndTriangle` →
  `CollideTriangleAnd{Sphere,Capsule,Hull}` with the triangle first.
- **Removed:** `SetStallThreshold`, `GetStallThreshold`, `World.RebuildStaticTree`, `World.Dump`,
  `World.DumpAwake`, `World.DumpShapeBounds`, `MaxBodyNameLength`, `DebugDraw.DrawFrictionForces`, and
  `LocalManifold.I1` / `I2` / `I3` / `SquaredDistance` / `TriangleFlags`.
- **Changed signatures:** `Shape.ApplyWind` no longer takes `maxSpeed`, `DebugDraw.DrawShape` no longer
  returns a `bool`, `DebugDraw.DrawAnchorA` is a `bool`, and `CollideTriangleAndHull` takes
  `enableSpeculative` instead of triangle flags.
- **Added:** `Counters.EnqueueCount`, `DebugDraw.DrawSleep`, `LocalManifoldPoint.TriangleFeature` /
  `MeshFlags`, `MeshContactFlags`, and `JointType` values `MoverJoint`, `PogoJoint`, `MotionLockJoint`,
  and `TireJoint`.
- **Limits:** `MaxHullVertices` is 128 (was 254) and `MaxShapeCastPoints` is 128 (was 64).
- **Behaviour:** a wheel joint without steering now gets half the spin-motor torque it got under
  `v0.1.0`, which applied it twice; `DefaultDebugDraw().ForceScale` is `0.001` (was `1.0`);
  `CreatePrismaticJoint` and `CreateWeldJoint` accept a static `BodyB`.
- **Not bound yet:** mover, pogo, and tire joints, shape buoyancy, static-only queries, and pull-model
  stepping.

## v0.1.0 — 2026-12-13

Initial release of `box3d-go`.

- Go bindings for Box3D v0.1.0 share one API across native CGo and WebAssembly.
  The root module bundles the C sources and has no external Go dependencies.
- The `box3d_double` build tag enables double-precision world positions on both platforms.
- The Box3D Physics Suite runs in the terminal and browser. Its separate demo
  module uses Booba v0.14.0 and upstream Bubble Tea v2.3.0, replacing the pinned fork.

# Changelog

## v0.2.0 — 2027-01-01

The first full release of the API that `v0.2.0-pre.1` introduced. It changes the API from `v0.1.0`; the
`v0.2.0-pre.1` entry below lists every change. The bindings themselves are the same as in `v0.2.0-pre.1`.

- **Box3D version:** built from upstream `main` at `804557e` (2026-12-15, reports version `0.2.0`). Box3D has
  not released its own `0.2.0` yet, and this release no longer waits for it. If Box3D's `0.2.0` differs, a later
  `box3d-go` version will carry it, so the two version numbers may not match from here on.
- Requires Go 1.27.
- The demos use Bubble Tea v2.4.2 and Booba v0.16.1.

## v0.2.0-pre.1 — 2026-12-27

A pre-release: it tracks an untagged Box3D commit, and `v0.2.0` is held for the upstream `0.2.0` release.
`go get nimbleterminal.dev/box3d-go@latest` still resolves to `v0.1.0`; ask for `@v0.2.0-pre.1` by name.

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
  `World.DumpAwake`, `World.DumpShapeBounds`, `MaxBodyNameLength`, `MaxCompoundMeshMaterials`,
  `DebugDraw.DrawFrictionForces`, and `LocalManifold.I1` / `I2` / `I3` / `SquaredDistance` /
  `TriangleFlags`.
- **Changed signatures:** `Shape.ApplyWind` no longer takes `maxSpeed`, `DebugDraw.DrawShape` no longer
  returns a `bool`, `DebugDraw.DrawAnchorA` is a `bool`, `CollideTriangleAndHull` takes
  `enableSpeculative` instead of triangle flags, and `CompoundMesh.MaterialIndices` /
  `CompoundChild.MaterialIndices` are `[]int` (a mesh child may now use up to 256 materials, was 4).
- **Added with the port:** `Counters.EnqueueCount`, `DebugDraw.DrawSleep`,
  `LocalManifoldPoint.TriangleFeature` / `MeshFlags`, `ManifoldPoint.TriangleFeature` / `MeshFlags`,
  `MeshContactFlags`, and `JointType` values `MoverJoint`, `PogoJoint`, `MotionLockJoint`, and
  `TireJoint`.

New bindings for what Box3D added since `v0.1.0`:

- **Joints:** mover, pogo, and tire joints (`World.CreateMoverJoint`, `CreatePogoJoint`,
  `CreateTireJoint` with their defs and `Joint.Mover*`, `Pogo*`, `Tire*` accessors),
  `RevoluteJointDef.MaxSpringTorque` with `Joint.RevoluteMaxSpringTorque` /
  `RevoluteSetMaxSpringTorque`, and `Joint.IsAwake`.
- **World:** `WorldDef.RestitutionIterations`, `EnableRestitutionPropagation`, and
  `IsotropicInertiaTolerance` with matching `World` getters and setters, `World.EnableSSE2Fallback`,
  `GetMaxManifoldPoints`, and `IsAVX2Available`.
- **Stepping without blocking:** `World.BeginStep` / `World.ContinueStep` hand out `StepBatch`es of
  `StepTask`s for the caller to run, as an alternative to `World.Step`.
- **Bodies:** `BodyDef.SafetyFactor`, `Body.SafetyFactor` / `SetSafetyFactor`, `Body.AllowFastRotation` /
  `IsFastRotationAllowed`, and `Body.MinExtent` / `MaxExtent` / `MaxExtentOrigin`.
- **Shapes:** `Shape.ApplyBuoyancy` for sphere, capsule, and hull shapes, `ShapeDef.Name` with
  `Shape.Name` / `SetName`, `ShapeDef.EnableSpeculativeContact`, and `Shape.Compound`.
- **Events:** `ContactHitEvent` carries both bodies' linear and angular velocity from before the hit.
- **Queries:** static-only `World.CastRayStatic`, `CastShapeStatic`, `OverlapAABBStatic`, and
  `OverlapShapeStatic` (with `Append…Static` forms), which may run while the world is stepping;
  `Body.TimeOfImpactMover`; `CollideMeshAndHull` / `CollideMeshAndSphere`; and
  `PlaneResult.TriangleIndex` / `ChildIndex` / `MaterialIndex`.
- **Geometry:** `NewComplexHull`, `Hull.EdgeCosines`, `Hull2D` / `SimplifyHull2D`, `Mesh.EdgeAngles` /
  `VertexFlags`, `MeshDef.ClockWiseWinding`, and `Compound.Bounds` / `TreeHeight`.
- **Replay:** `RecPlayer.SubStepFrame` and `RecPlayer.IsAtPreStep`.
- **Limits:** `MaxHullVertices` is 128 (was 254) and `MaxShapeCastPoints` is 128 (was 64).
- **Behaviour:** a wheel joint without steering now gets half the spin-motor torque it got under
  `v0.1.0`, which applied it twice; `DefaultDebugDraw().ForceScale` is `0.001` (was `1.0`);
  `CreatePrismaticJoint` and `CreateWeldJoint` accept a static `BodyB`; `Body.CastRay`, `CastShape`,
  `OverlapShape`, and `AppendCollideMover` return `ErrWorldLocked` during a step; and a
  `RevoluteJointDef` not built from `DefaultRevoluteJointDef` has a zero spring torque cap.

## v0.1.0 — 2026-12-13

Initial release of `box3d-go`.

- Go bindings for Box3D v0.1.0 share one API across native CGo and WebAssembly.
  The root module bundles the C sources and has no external Go dependencies.
- The `box3d_double` build tag enables double-precision world positions on both platforms.
- The Box3D Physics Suite runs in the terminal and browser. Its separate demo
  module uses Booba v0.14.0 and upstream Bubble Tea v2.3.0, replacing the pinned fork.

# Box3D v0.1.0 Header & Source Findings (`NOTES.md`)

This document records verified facts from Box3D `v0.1.0` (`erincatto/box3d` commit `8441b4a06d6d09dcfb0b0f704df4d847d1437b92`), followed by `box3d-go`'s native CGo and WebAssembly (`GOOS=js GOARCH=wasm`) binding architecture. Facts from Box3D headers/source/docs are kept strictly separate from binding design choices.

---

## Status: re-vendored to upstream `main` at `804557e`

The vendored Box3D is now `erincatto/box3d` commit `804557eb957ae77454c33f09b34a23bd4ffb0708` (2026-12-15, untagged, `b3GetVersion()` reports `0.2.0`). Part 1 below was verified against `v0.1.0`. Its line-number citations still point at `v0.1.0` sources, and facts not listed here have **not** been re-verified against the new commit.

Differences from Part 1 that the port had to account for:

- **Motion locks (§3 body defs):** `b3MotionLocks`, `b3BodyDef.motionLocks`, and `b3Body_Get/SetMotionLocks` are gone. `b3BodyDef.fixedRotation` with `b3Body_SetFixedRotation` / `b3Body_IsFixedRotation` locks all rotation, and the new motion-lock joint (`b3MotionLockJointDef`, `b3CreateMotionLockJoint`) locks linear X/Y/Z and angular XY in the joint frame on body A.
- **Renamed functions:** `b3Body_GetWorldCenterOfMass` → `b3Body_GetWorldCenter`, `b3Body_GetLocalCenterOfMass` → `b3Body_GetLocalCenter`, `b3CreateCompoundShape` → `b3CreateBakedCompoundShape`, `b3RecPlayer_Create` / `b3RecPlayer_Destroy` → `b3CreatePlayer` / `b3DestroyPlayer`, `b3DynamicTree_ValidateNoEnlarged` → `b3DynamicTree_ValidateNoMoved`, and `b3Collide{Sphere,Capsule,Hull}AndTriangle` → `b3CollideTriangleAnd{Sphere,Capsule,Hull}` with the triangle as shape A.
- **Removed functions:** `b3SetStallThreshold` / `b3GetStallThreshold`, `b3World_RebuildStaticTree`, `b3World_Dump`, `b3World_DumpAwake`, and `b3ConvertCompoundToBytes` / `b3ConvertBytesToCompound`. `b3World_DumpShapeBounds` is still declared in `box3d.h` but has no definition in `src/`, so it cannot be linked.
- **Changed signatures:** `b3Shape_ApplyWind` lost its `maxSpeed` parameter, `b3GetByteCount` returns `int64_t`, `b3AllocFcn` takes `size_t size`, `b3FreeFcn` takes `(void* mem, size_t size)`, and `b3EnqueueTaskCallback`'s last parameter is a `b3TaskType` instead of a task-name string (§4).
- **Debug draw (§5):** `DrawShapeFcn` returns `void`, `drawFrictionForces` is gone, `drawAnchorA` is a `bool`, `drawSleep` is new, and the default `forceScale` is `0.001f`.
- **Structs:** `b3Counters` starts with an `int64_t byteCount` and gained `enqueueCount` (208 bytes); `b3Profile.applyRestitution` is now `restitution`; `b3TreeNode` / `b3DynamicTree` use a split node/proxy layout; `b3CompoundData` no longer embeds a `b3DynamicTree`; hull, mesh, height-field, and compound blobs have new version magics and 64-bit hashes.
- **Limits:** `B3_MAX_HULL_VERTICES` / `FACES` / `EDGES` are 128 and `B3_MAX_SHAPE_CAST_POINTS` follows the vertex limit (128, was 64). `B3_BODY_NAME_LENGTH` is gone because names live in a per-world name cache.
- **Formats:** recordings are version 9.11 (was 2.2). Recordings, dynamic-tree snapshots, and compound bytes written by `v0.1.0` are rejected.
- **Wheel joint:** `v0.1.0` warm-started the spin impulse twice when steering was disabled, which doubled the effective spin-motor torque; upstream now applies it once.
- **Source layout:** `src/` has 56 `.c` files (was 49): `motion_lock_joint.c`, `mover_joint.c`, `name_cache.c`, `pogo_joint.c`, `tire_joint.c`, `wide4.c`, and `wide8.c` are new, and `recording_replay.c` is now `replay.c`.
- **Bound since the port:** the functions Box3D added after `v0.1.0`, including the mover, pogo, and tire joints, `b3Shape_ApplyBuoyancy`, the `_Static` query variants, `b3World_BeginStep` / `b3World_ContinueStep`, and hit-event velocities. Deliberately left out: `b3GetHullSoaVertices` / `b3GetHullSoaNormals` (a padded SIMD copy of data already exposed), `b3SpringDamper`, and the user-data and file helpers that the Go side already covers.

---

## Part 1 — Verified Facts from Box3D `v0.1.0`

### 1. Precision and Large-World (`BOX3D_DOUBLE_PRECISION`) Types

Source: `include/box3d/config.h`, `include/box3d/base.h`, `include/box3d/math_functions.h`, `include/box3d/box3d.h`, `docs/large_worlds.md`.

- **Default precision is `float` (`float32`).** `BOX3D_DOUBLE_PRECISION` is commented out in `config.h` and `OFF` by default in `CMakeLists.txt`.
- **Core math types (always `float` in both modes):**
  - `b3Vec2 { float x, y; }`
  - `b3Vec3 { float x, y, z; }`
  - `b3Quat { b3Vec3 v; float s; }` — identity is `{{0, 0, 0}, 1.0f}` (`v` is imaginary `(x, y, z)`, `s` is real scalar `w`).
  - `b3Transform { b3Vec3 p; b3Quat q; }` — used for local and relative frames in both modes.
  - `b3Matrix3 { b3Vec3 cx, cy, cz; }` — column-major 3×3 matrix.
  - `b3AABB { b3Vec3 lowerBound, upperBound; }` — broad-phase tree and AABBs remain `float` in both modes.
- **World-position boundary types (`math_functions.h:70-95`):**
  - When `BOX3D_DOUBLE_PRECISION` is **not** defined (default):
    ```c
    typedef b3Vec3 b3Pos;
    typedef b3Transform b3WorldTransform;
    ```
  - When `BOX3D_DOUBLE_PRECISION` **is** defined:
    ```c
    typedef struct b3Pos { double x, y, z; } b3Pos;
    typedef struct b3WorldTransform { b3Pos p; b3Quat q; } b3WorldTransform;
    ```
    Note that rotation `q` remains a single-precision `b3Quat` even in large-world mode; only world translation `p` widens to `double`.
  - Ray/shape cast world output also switches: `b3WorldCastOutput` has `b3Pos point` under `BOX3D_DOUBLE_PRECISION` and aliases `b3CastOutput` otherwise (`types.h:1430-1466`). `b3RayResult`, `b3BodyCastResult`, `b3ContactHitEvent`, and `b3BodyMoveEvent` always declare their world point/transform using `b3Pos` / `b3WorldTransform`.
- **ABI mismatch guards:**
  - Compile/link time (`box3d.h:25-30`): `#if defined(BOX3D_DOUBLE_PRECISION)` redefines `#define b3CreateWorld b3CreateWorldDoublePrecision` so mismatched callers fail to link on `b3CreateWorld`.
  - Runtime (`base.h:164`): `bool b3IsDoublePrecision(void)` reports whether the library was compiled with `BOX3D_DOUBLE_PRECISION`.
- **Coordinate sanity limit (`constants.h:26-30`):**
  - `B3_HUGE` is `1.0e5f * b3GetLengthUnitsPerMeter()` (100 km) in single-precision mode, and `1.0e9f * b3GetLengthUnitsPerMeter()` in double-precision mode. Docs note float positions degrade above ~16 km and large-world broad-phase performance is best within ±1e7 to ±1e8 m.

---

### 2. ID Handles and Generation Counters

Source: `include/box3d/id.h`, `src/physics_world.c`.

All Box3D IDs are small by-value structs with generation counters. Any ID with `index1 == 0` is null (`B3_IS_NULL(id)`), so zero-initialization produces a null ID.

| C Type | Fields | Bit-packing helpers in `id.h` |
| --- | --- | --- |
| `b3WorldId` | `uint16_t index1; uint16_t generation;` (4 B) | `b3StoreWorldId` / `b3LoadWorldId` (`uint32_t`) |
| `b3BodyId` | `int32_t index1; uint16_t world0; uint16_t generation;` (8 B) | `b3StoreBodyId` / `b3LoadBodyId` (`uint64_t`) |
| `b3ShapeId` | `int32_t index1; uint16_t world0; uint16_t generation;` (8 B) | `b3StoreShapeId` / `b3LoadShapeId` (`uint64_t`) |
| `b3JointId` | `int32_t index1; uint16_t world0; uint16_t generation;` (8 B) | `b3StoreJointId` / `b3LoadJointId` (`uint64_t`) |
| `b3ContactId` | `int32_t index1; uint16_t world0; int16_t padding; uint32_t generation;` (12 B) | `b3StoreContactId` / `b3LoadContactId` (`uint32_t[3]`) |

Validation functions exist for all 5 handle types and do **not** assert on invalid handles:
- `bool b3World_IsValid(b3WorldId id)`
- `bool b3Body_IsValid(b3BodyId id)`
- `bool b3Shape_IsValid(b3ShapeId id)`
- `bool b3Joint_IsValid(b3JointId id)`
- `bool b3Contact_IsValid(b3ContactId id)`

**Two important v0.1.0 validation subtleties verified in `src/physics_world.c`:**
1. **Unallocated world slot 0 in `b3World_IsValid` (`src/physics_world.c:1777-1793`):**
   `b3_worlds[B3_MAX_WORLDS]` is zero-initialized (`worldId = 0`, `generation = 0`, `inUse = false`), and `b3DestroyWorld` (`src/physics_world.c:522-524`) runs `memset(world, 0, sizeof(b3World)); world->generation = generation + 1;`. Because `b3World_IsValid` checks `world->worldId != id.index1 - 1` and `id.generation == world->generation` **without** checking `world->inUse`, a forged handle `{index1: 1, generation: b3_worlds[0].generation}` returns `true` from `b3World_IsValid` even when world slot 0 is not allocated (`inUse == false`).
2. **World-slot reuse on `b3BodyId` / `b3ShapeId` / `b3JointId` (`src/physics_world.c:257-298`, `src/body.c:291`):**
   `b3BodyId` stores `world0` (0-based world index in `[0, 127]`) and the body slot's `uint16_t generation`, but **not** the world's `generation`. Destroying a world frees its `bodies`/`shapes`/`joints` arrays; if a new world later reuses the same `world0` slot, its body/shape/joint generation counters start fresh from `1`. Consequently, a stale `b3BodyId` from a destroyed world can match the first body allocated in a new world occupying the same `world0` slot unless world generation is also tracked.

---

### 3. Exact C API Names & Signatures

Source: `include/box3d/box3d.h`, `include/box3d/collision.h`, `include/box3d/types.h`, `src/types.c`.

#### Definitions & Defaults
Definitions carry an internal sentinel (`internalValue = B3_SECRET_COOKIE`) checked by `B3_CHECK_DEF(def)` assertions, so C callers must initialize via `b3Default*Def()`:
- `b3WorldDef b3DefaultWorldDef(void)` — defaults: `gravity = {0, -10, 0}`, `restitutionThreshold = 1`, `hitEventThreshold = 1`, `contactHertz = 30`, `contactDampingRatio = 10`, `contactSpeed = 3`, `maximumLinearSpeed = 400`, `enableSleep = true`, `enableContinuous = true`, `workerCount = 0` (treated as 1).
- `b3BodyDef b3DefaultBodyDef(void)` — defaults: `type = b3_staticBody`, `position = {0, 0, 0}`, `rotation = {{0, 0, 0}, 1}`, `sleepThreshold = 0.05`, `gravityScale = 1`, `enableSleep = true`, `isAwake = true`, `isEnabled = true`, `enableContactRecycling = true`.
- `b3ShapeDef b3DefaultShapeDef(void)` — defaults: `baseMaterial.friction = 0.6`, `baseMaterial.restitution = 0`, `density = 1000` (water in kg/m³), `explosionScale = 1`, `filter = {UINT64_MAX, UINT64_MAX, 0}`, `updateBodyMass = true`, `invokeContactCreation = true`.

#### World Lifecycle & Step
- `b3WorldId b3CreateWorld(const b3WorldDef* def)` (up to `B3_MAX_WORLDS = 128` simultaneous worlds; asserts if exceeded)
- `void b3DestroyWorld(b3WorldId worldId)`
- `bool b3World_IsValid(b3WorldId id)`
- `void b3World_Step(b3WorldId worldId, float timeStep, int subStepCount)` (recommended `timeStep = 1.0f/60.0f`, `subStepCount = 4`)
- `void b3World_SetGravity(b3WorldId worldId, b3Vec3 gravity)` / `b3Vec3 b3World_GetGravity(b3WorldId worldId)`
- `b3BodyEvents b3World_GetBodyEvents(b3WorldId worldId)` — returns transient `{ b3BodyMoveEvent* moveEvents; int moveCount; }` for bodies moved by simulation during the last step.

#### Body Lifecycle, Transforms, Velocities, Forces & Impulses
- `b3BodyId b3CreateBody(b3WorldId worldId, const b3BodyDef* def)`
- `void b3DestroyBody(b3BodyId bodyId)`
- `bool b3Body_IsValid(b3BodyId id)`
- Transforms:
  - `b3Pos b3Body_GetPosition(b3BodyId bodyId)`
  - `b3Quat b3Body_GetRotation(b3BodyId bodyId)`
  - `b3WorldTransform b3Body_GetTransform(b3BodyId bodyId)`
  - `void b3Body_SetTransform(b3BodyId bodyId, b3Pos position, b3Quat rotation)` (teleport)
  - `void b3Body_SetTargetTransform(b3BodyId bodyId, b3WorldTransform target, float timeStep, bool wake)` (kinematic velocity target)
- Velocities:
  - `b3Vec3 b3Body_GetLinearVelocity(b3BodyId bodyId)`
  - `void b3Body_SetLinearVelocity(b3BodyId bodyId, b3Vec3 linearVelocity)`
  - `b3Vec3 b3Body_GetAngularVelocity(b3BodyId bodyId)`
  - `void b3Body_SetAngularVelocity(b3BodyId bodyId, b3Vec3 angularVelocity)`
  - `b3Vec3 b3Body_GetLocalPointVelocity(b3BodyId bodyId, b3Vec3 localPoint)`
  - `b3Vec3 b3Body_GetWorldPointVelocity(b3BodyId bodyId, b3Pos worldPoint)`
- Forces, torques, and impulses:
  - `void b3Body_ApplyForce(b3BodyId bodyId, b3Vec3 force, b3Pos point, bool wake)`
  - `void b3Body_ApplyForceToCenter(b3BodyId bodyId, b3Vec3 force, bool wake)`
  - `void b3Body_ApplyTorque(b3BodyId bodyId, b3Vec3 torque, bool wake)`
  - `void b3Body_ApplyLinearImpulse(b3BodyId bodyId, b3Vec3 impulse, b3Pos point, bool wake)`
  - `void b3Body_ApplyLinearImpulseToCenter(b3BodyId bodyId, b3Vec3 impulse, bool wake)`
  - `void b3Body_ApplyAngularImpulse(b3BodyId bodyId, b3Vec3 impulse, bool wake)`

#### Shapes & Box/Sphere Geometry
- Box geometry is represented as a convex hull via stack-allocated `b3BoxHull` (`types.h:2021-2032`, `collision.h:212-234`); **do not** call `b3DestroyHull` on a `b3BoxHull`:
  - `b3BoxHull b3MakeCubeHull(float halfWidth)`
  - `b3BoxHull b3MakeBoxHull(float hx, float hy, float hz)`
  - `b3BoxHull b3MakeOffsetBoxHull(float hx, float hy, float hz, b3Vec3 offset)`
  - `b3BoxHull b3MakeTransformedBoxHull(float hx, float hy, float hz, b3Transform transform)`
  - `b3BoxHull b3MakeScaledBoxHull(b3Vec3 halfWidths, b3Transform transform, b3Vec3 postScale)`
  - Pass `&boxHull.base` (`const b3HullData*`) to `b3CreateHullShape`; Box3D clones and deduplicates it in the per-world hull database (`world->hullDatabase`).
- Sphere geometry: `b3Sphere { b3Vec3 center; float radius; }`.
- Shape creation & destruction:
  - `b3ShapeId b3CreateSphereShape(b3BodyId bodyId, const b3ShapeDef* def, const b3Sphere* sphere)`
  - `b3ShapeId b3CreateCapsuleShape(b3BodyId bodyId, const b3ShapeDef* def, const b3Capsule* capsule)`
  - `b3ShapeId b3CreateHullShape(b3BodyId bodyId, const b3ShapeDef* def, const b3HullData* hull)`
  - `b3ShapeId b3CreateTransformedHullShape(b3BodyId bodyId, const b3ShapeDef* def, const b3HullData* hull, b3Transform transform, b3Vec3 scale)`
  - `b3ShapeId b3CreateMeshShape(b3BodyId bodyId, const b3ShapeDef* def, const b3MeshData* mesh, b3Vec3 scale)` (static bodies only; retains pointer to `mesh`)
  - `b3ShapeId b3CreateHeightFieldShape(b3BodyId bodyId, const b3ShapeDef* def, const b3HeightFieldData* heightField)` (static bodies only; retains pointer to `heightField`)
  - `b3ShapeId b3CreateCompoundShape(b3BodyId bodyId, b3ShapeDef* def, const b3CompoundData* compound)` (static non-sensor bodies only; retains pointer to `compound`)
  - `void b3DestroyShape(b3ShapeId shapeId, bool updateBodyMass)`
  - `bool b3Shape_IsValid(b3ShapeId id)`

#### Ray Casts
- `b3QueryFilter b3DefaultQueryFilter(void)` — `{ categoryBits: UINT64_MAX, maskBits: UINT64_MAX, id: 0, name: NULL }`
- `b3TreeStats b3World_CastRay(b3WorldId worldId, b3Pos origin, b3Vec3 translation, b3QueryFilter filter, b3CastResultFcn* fcn, void* context)`
  - Callback: `typedef float b3CastResultFcn(b3ShapeId shapeId, b3Pos point, b3Vec3 normal, float fraction, uint64_t userMaterialId, int triangleIndex, int childIndex, void* context);` (return `-1` to filter/ignore, `0` to terminate, `fraction` to clip for closest hit, `1` to continue unclipped).
- `b3RayResult b3World_CastRayClosest(b3WorldId worldId, b3Pos origin, b3Vec3 translation, b3QueryFilter filter)` — returns `{ b3ShapeId shapeId; b3Pos point; b3Vec3 normal; uint64_t userMaterialId; float fraction; int triangleIndex; int childIndex; int nodeVisits; int leafVisits; bool hit; }` without needing a callback.
- Direct body/shape casts: `b3Body_CastRay`, `b3Shape_RayCast`.

---

### 4. Task System & Threading

Source: `include/box3d/types.h:16-40,180-196`, `include/box3d/constants.h:33-39`, `src/scheduler.h`, `src/physics_world.c:355-381`, `docs/foundation.md`.

- **Callback signatures:**
  ```c
  typedef void  b3TaskCallback(void* taskContext);
  typedef void* b3EnqueueTaskCallback(b3TaskCallback* task, void* taskContext, void* userContext, const char* taskName);
  typedef void  b3FinishTaskCallback(void* userTask, void* userContext);
  ```
- **`b3WorldDef` fields:** `uint32_t workerCount` (clamped to `[1, B3_MAX_WORKERS=32]`), `b3EnqueueTaskCallback* enqueueTask`, `b3FinishTaskCallback* finishTask`, `void* userTaskContext` (at most `B3_MAX_TASKS = 256` tasks queued per step).
- **Built-in C scheduler (`src/physics_world.c:364-372`):** Although `docs/foundation.md` states that Box3D does not create threads itself, `b3CreateWorld` actually compiles and wires in `src/scheduler.c` automatically when `def->workerCount > 1` and `enqueueTask == NULL` (`b3CreateScheduler(world->workerCount)`), and destroys it in `b3DestroyWorld`. Setting `workerCount > 1` with null callbacks runs multithreaded entirely in C with zero C→Go callbacks.
- **Thread-safety rules (`docs/foundation.md:216-239`):**
  - Never read or write a world while `b3World_Step` is running on it.
  - Read-only spatial queries (`CastRay`, `CastShape`, `Overlap*`) are thread-safe concurrently outside `b3World_Step`.
  - Separate worlds can step in parallel on separate threads, **except** `b3CreateWorld` and `b3DestroyWorld` touch shared globals (`b3_worlds`, `b3InitializeContactRegisters`) and **must** be guarded by a mutex when called from multiple threads.

---

### 5. Debug Draw Structs & Callbacks

Source: `include/box3d/types.h:42-48,200-209,2922-3033`, `include/box3d/box3d.h:55-56`.

- **Per-world shape lifecycle hooks on `b3WorldDef`:**
  - `typedef void* b3CreateDebugShapeCallback(const b3DebugShape* debugShape, void* userContext);`
  - `typedef void b3DestroyDebugShapeCallback(void* userShape, void* userContext);`
  - `b3DebugShape` contains `{ b3ShapeId shapeId; b3ShapeType type; union { capsule, compound, heightField, hull, mesh, sphere }; }`.
- **Per-frame draw struct `b3DebugDraw` (init with `b3DefaultDebugDraw()`, pass to `b3World_Draw(worldId, &draw, maskBits)`):**
  - Function pointers (populated with no-op stubs by `b3DefaultDebugDraw()`):
    - `bool (*DrawShapeFcn)(void* userShape, b3WorldTransform transform, b3HexColor color, void* context)`
    - `void (*DrawSegmentFcn)(b3Pos p1, b3Pos p2, b3HexColor color, void* context)`
    - `void (*DrawTransformFcn)(b3WorldTransform transform, void* context)`
    - `void (*DrawPointFcn)(b3Pos p, float size, b3HexColor color, void* context)`
    - `void (*DrawSphereFcn)(b3Pos p, float radius, b3HexColor color, float alpha, void* context)`
    - `void (*DrawCapsuleFcn)(b3Pos p1, b3Pos p2, float radius, b3HexColor color, float alpha, void* context)`
    - `void (*DrawBoundsFcn)(b3AABB aabb, b3HexColor color, void* context)`
    - `void (*DrawBoxFcn)(b3Vec3 extents, b3WorldTransform transform, b3HexColor color, void* context)`
    - `void (*DrawStringFcn)(b3Pos p, const char* s, b3HexColor color, void* context)`
  - Options/fields: `b3AABB drawingBounds`, `float forceScale`, `float jointScale`, `bool drawShapes`, `bool drawJoints`, `bool drawJointExtras`, `bool drawBounds`, `bool drawMass`, `bool drawBodyNames`, `bool drawContacts`, `int drawAnchorA`, `bool drawGraphColors`, `bool drawContactFeatures`, `bool drawContactNormals`, `bool drawContactForces`, `bool drawFrictionForces`, `bool drawIslands`, `void* context`.

---

### 6. Other Open Questions Answered from Box3D Source & Docs

- **Determinism (`CMakeLists.txt:85-87`, `docs/faq.md:118-130`, `docs/large_worlds.md:113-119`):**
  - Confirmed: deterministic for identical inputs across thread/worker counts and across platforms when compiled with `-ffp-contract=off` (disabling FMA contraction) and IEEE-754 floats (Box3D uses custom polynomial `b3Atan2` and `b3ComputeCosSin`).
  - Confirmed: **no rollback determinism** via public setters because solver warm-start impulses, contact recycling caches, SAT caches, and island ordering are internal state.
- **Snapshots & Recording (`box3d.h:255-469`, `docs/recording.md`, `src/world_snapshot.h`):**
  - Box3D exposes `b3Recording` (`b3CreateRecording`, `b3World_StartRecording`, `b3World_StopRecording`, `b3ValidateReplay`) and `b3RecPlayer` (with periodic keyframe snapshots for backward seeking).
  - Internally (`src/world_snapshot.h`), recordings are seeded by `b3SerializeWorld` / `b3DeserializeIntoShell`, which serialize a raw struct-layout-gated world snapshot. This snapshot API is currently private to `src/` (`docs/recording.md:144-145`).
- **Geometry Serialization (`types.h:1958-2462`, `collision.h:393-397,435-440`):**
  - `b3HullData`, `b3MeshData`, and `b3HeightFieldData` are contiguous single-allocation blobs (`byteCount` total bytes, `version` magic header, `hash`, and relative byte offsets instead of internal pointers).
  - `b3CompoundData` provides `b3ConvertCompoundToBytes` and `b3ConvertBytesToCompound`.
  - Height fields also have `b3DumpHeightData` and `b3LoadHeightField`.
- **Float32 overflow/underflow boundaries and box half-extent floor (`src/body.c:873-904`, `math_functions.h:902-916`, `src/physics_world.c:154`, `src/hull.c:2682`):**
  - Rotational inertia scales as $\text{density} \times L^5$, so `b3Det(body->inertia)` scales as $\text{density}^3 \times L^{15}$. At default water density (`1000 kg/m³`), a dynamic cube with half-extent $h \ge 93\text{ m}$ overflows `float32` `det` to `+Inf` (`invDet = 0`), and at $h \ge 800\text{ m}$ `b3Cross(m.cy, m.cz)` also overflows to `+Inf`, causing `b3MulSV(invDet, ...)` to compute `0.0f * (+Inf) = NaN` in `invInertiaLocal`. Static and kinematic bodies skip mass/inertia computation and are unaffected.
  - Conversely, `src/body.c:875` computes `bodySim->invMass = 1.0f / body->mass` whenever `body->mass > 0.0f`; positive subnormal `float32` masses (`< 2.94e-39 kg`) overflow `invMass` to `+Inf`.
  - Default friction mixing (`sqrtf(frictionA * frictionB)`) overflows `float32` if `friction > ~1.8e19`.
  - `b3MakeTransformedBoxHull` (`src/hull.c:2682-2683`) silently clamps every box half-extent up to `0.2f * B3_LINEAR_SLOP` (`0.001 m` at default `1 m` length unit), inflating volume and mass if smaller half-extents are passed.

---

## Part 2 — `box3d-go` Architecture & Binding Design Decisions

### Native CGo & Handle Design

1. **Vendored C17 copy packaged inside `internal/box3dc/box3d_vendor` with `//go:embed` tracking:**
   - Go module zip downloads (`go get nimbleterminal.dev/box3d-go`) strip git submodules, and `go mod vendor` in downstream consumer modules omits directories that are not part of an imported Go package.
   - Placing Box3D (`include/`, `src/`, `LICENSE`, `README.md`, `CMakeLists.txt`, ~2.6 MB, zero C++) inside `internal/box3dc/box3d_vendor` and matching it with `//go:embed box3d_vendor` on an unreferenced `embed.FS` guarantees:
     1. Downstream `go mod vendor` + `go build -mod=vendor` carries all C headers, `.c` sources, and `.inl` files automatically.
     2. Editing any vendored `.c`, `.h`, or `.inl` file invalidates `cmd/go`'s package build action ID and forces CGo to recompile.
     3. The Go linker dead-code eliminates the unreferenced `embed.FS`, adding zero bytes to compiled binaries.
2. **Isolated C17 compilation in `internal/box3dc` with cross-compiler FP contraction disabled:**
   Each of Box3D's 56 `.c` files is compiled in its own wrapper translation unit (`internal/box3dc/tu_*.c`) so CGo compiles them in parallel with zero static-symbol or macro collisions, while keeping the root `box3d` package completely free of `import "C"` types (shared across `//go:build cgo && !js` and `//go:build js && wasm`). Because Go's `#cgo CFLAGS` allowlist rejects `-ffp-contract=off` without `CGO_CFLAGS_ALLOW` — and GCC ignores `#pragma STDC FP_CONTRACT OFF` — each wrapper TU uses `#pragma GCC optimize ("fp-contract=off")` on GCC and `#pragma STDC FP_CONTRACT OFF` on Clang, producing zero FMA (`fmadd`/`fmsub`/`fmla`) instructions and bit-identical simulation traces across Clang, GCC, and WebAssembly.
3. **Hardened ID validation (`inUse` + `worldGen`), refcounted static collision assets, deferred-mass inertia guard, and `MinBoxHalfExtent` check:**
   - A Go-side `[128]atomic.Uint32` live-world registry closes the v0.1.0 slot-0 `b3World_IsValid` false-positive noted in Part 1 §2.
   - Go `Body` and `Shape` value handles carry `worldGen uint16` alongside `(index1, world0, generation)` (still pure 12-byte comparable value types with no pointers) so handles from a destroyed world remain invalid even after a new world reuses the same `world0` slot.
   - Reusable collision assets (`Hull`, `Mesh`, `HeightField`) use generational slot handles (`assets.go`). Because Box3D static shapes retain raw pointers to `b3MeshData` and `b3HeightFieldData` (unlike `b3HullData`, which is cloned into `world->hullDatabase`), `Mesh` and `HeightField` slots are reference-counted across active shapes and freed automatically once both the user handle and all referencing shapes/bodies/worlds are destroyed.
   - `NewWorld` and `World.Destroy` acquire a package-level Go mutex per `docs/foundation.md`, and `NewWorld` checks `B3_MAX_WORLDS` before calling `b3CreateWorld` so exceeding 128 worlds returns `ErrWorldLimitReached` instead of tripping `B3_ASSERT`.
   - Dynamic shape attachment (`CreateBoxShape`, `CreateSphereShape`, `CreateCapsuleShape`, `CreateHullShape`, `CreateTransformedHullShape`) and `Body.ApplyMassFromShapes` check candidate shape finiteness, then evaluate cumulative mass and 3×3 Steiner rotational inertia across **all** attached shapes (including shapes previously attached with `ShapeDef.UpdateBodyMass = false`) plus the candidate shape using Box3D's exact `float32` arithmetic and `headShapeId` linked-list accumulation order, verifying Sylvester's criterion (positive-definiteness) on both `b3InvertT(bodyInertia)` and world-space inverse inertia before mutating the body.
   - `CreateBoxShape` rejects half-extents below `MinBoxHalfExtent` (`0.001 m` = `0.2 * B3_LINEAR_SLOP`) with `ErrInvalidGeometry`, Quickhull input validation deduplicates near-coincident vertices and enforces 3D simplex thickness, and `NewHeightField` enforces `MinHeightFieldCellScale` (`0.01 m`) to prevent `int32` cell-scan overflow under large AABBs.

---

### WebAssembly (`GOOS=js GOARCH=wasm`) Architecture

1. **Standalone `wasm32-wasi` Box3D Reactor (`scripts/build_wasm_shim.sh`):**
   - `zig cc -target wasm32-wasi -mexec-model=reactor -O2 -Wl,--strip-all -DBOX3D_DISABLE_SIMD -ffp-contract=off` compiles `internal/box3dc/bridge.c`, `internal/box3dc/wasm_abi.c`, and all 56 vendored Box3D `.c` files into a ~1.2 MB `box3d.wasm` reactor requiring only 4 WASI preview1 imports (`fd_close`, `fd_fdstat_get`, `fd_seek`, `fd_write`) and no `SharedArrayBuffer` / COOP / COEP headers (`workerCount = 1` hits `src/timer.c`'s built-in single-threaded fallback).
   - `cmd/box3d-wasm-assets` embeds `box3d.wasm` and its ES module loader (`box3d-shim.js`, which exposes `loadBox3DWasm` / `instantiateBox3DWasm` and sets `globalThis.__box3d`) with zero external Go dependencies.
2. **Zero-BigInt Go `syscall/js` Backend (`backend_js.go`):**
   - `internal/box3dc/wasm_abi.c` exposes `i32`/`f32`-only WASM exports backed by an aligned 256-byte static scratch buffer for struct definitions and multi-value outputs, avoiding `syscall/js` `uint64` / `BigInt` conversions completely.
   - `World.Transforms(bodies, out)` reuses persistent WASM linear-memory buffers and copies packed 12-byte `Body` handles in and 28-byte `Transform` structs out via two bulk `Uint8Array` copies (`js.CopyBytesToJS` / `js.CopyBytesToGo`) per simulation step.
3. **Dual-Precision Large-World Mode (`-tags=box3d_double`), Host Callback Trampoline, and Full Subsystem Parity:**
   - Building with `-tags=box3d_double` enables `-DBOX3D_DOUBLE_PRECISION` in CGo (`internal/box3dc/precision_double.go`) and selects `box3d_double.wasm` on WebAssembly (`BOX3D_WASM_DOUBLE=1` in Node.js tests; `--double` / `--all` in `cmd/box3d-wasm-assets`), widening `PosScalar` to `float64` and `HugeCoord` to `1.0e9 m` with verified bit-exact 64-bit FNV-1a trace parity between native CGo and `wasm32-wasi`.
   - Mid-step callbacks (`CustomFilter`, `PreSolve`, `FrictionCallback`, `RestitutionCallback`, external `EnqueueTask`/`FinishTask`), spatial query visitors, `CreateDebugShape`/`DestroyDebugShape`, and `World.Draw` / `RecPlayer.DrawFrameQueries` route through a unified fixed-offset binary callback ABI (`box3dcHostCallback` on CGo and `env.box3d_host_callback` in `box3d-shim.js` on WASM) while `worldStepDepth` / `worldQueryDepth` atomics reject re-entrant world mutations with `ErrWorldLocked` instead of hitting C `B3_ASSERT(false)`.
   - Type-specific `Shape` and `Joint` operations verify the live runtime enum before calling C (`ErrShapeTypeMismatch` / `ErrJointTypeMismatch`), `PrismaticJoint` and `WeldJoint` guard upstream Box3D's `bodyB->setIndex == b3_awakeSet` solver assertion when anchoring to a `StaticBody`, `WheelJoint.AngularSeparation` guards upstream's unimplemented `B3_ASSERT(false)` branch, `SimplexCache` and `SATCache` sanitize out-of-range indices before GJK/SAT narrow-phase calls, and `Recording` / `RecPlayer` pre-validate 48-byte `'B3RC'` headers (including `pointerWidth`, finite `lengthScale`, and 64-bit offsets) while synchronizing `liveWorlds` and `LengthUnitsPerMeter` across replay lifecycles.
   - `task test:wasm` and `task test:wasm:double` run the Go unit test suites under `GOOS=js GOARCH=wasm` in Node.js (`scripts/run_wasm_test.sh`), verifying bit-identical 64-bit FNV-1a golden simulation traces across native CGo (Clang & GCC) and WebAssembly in both single and double precision.

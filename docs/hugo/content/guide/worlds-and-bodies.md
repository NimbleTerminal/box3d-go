---
title: "Worlds, bodies & transforms"
weight: 20
---

# Worlds, bodies & transforms

## Configuring a `World`

Start from `box3d.DefaultWorldDef()` and override only what your scene needs:

| Field | Default | Meaning |
| :--- | :--- | :--- |
| `Gravity` | `(0, -10, 0)` | World acceleration vector in m/s² (set `{Z: -9.81}` for Z-up scenes) |
| `RestitutionThreshold` | `1.0` | Minimum approach speed (m/s) required before restitution bounce is applied |
| `HitEventThreshold` | `1.0` | Minimum approach speed (m/s) required to emit a `ContactHitEvent` |
| `ContactHertz` | `30.0` | Soft Step contact stiffness in cycles/sec (higher resolves overlap faster) |
| `ContactDampingRatio` | `10.0` | Non-dimensional Soft Step contact damping ratio |
| `ContactSpeed` | `3.0` | Maximum overlap-recovery push speed (m/s) |
| `MaximumLinearSpeed` | `400.0` | Per-substep linear velocity clamp (m/s, `> 0`) |
| `WorkerCount` | `1` | Internal Box3D task worker count (`0` or `1` runs single-threaded; clamped to `1` on `js/wasm`) |
| `EnableSleep` | `true` | Put resting islands to sleep automatically |
| `EnableContinuous` | `true` | Speculative + time-of-impact continuous collision detection |

 Box3D supports up to `box3d.MaxWorlds` (`128`) concurrent live worlds per process (`ErrWorldLimitReached` if exceeded). Always call `world.Destroy()` when a simulation finishes to release its C arena and slot.

### Stepping the solver

```go
err := world.Step(1.0/60.0, 4)
```

Box3D's Soft Step solver divides `dt` into `substeps` (`1 .. MaxSubsteps`; `4` is standard at `60 Hz`). Passing `dt == 0` is a valid no-op. Keep `dt` fixed (for example `1.0/60.0`) so contact stiffness and determinism remain invariant to display frame rate.

## Body types

`BodyDef.Type` selects how a body participates in simulation:

- **`StaticBody`** (default): Zero mass, infinite inertia, does not move under forces, and collides with dynamic bodies. Required parent body type for `Mesh` and `HeightField` shapes.
- **`KinematicBody`**: Zero mass, driven explicitly by application logic. Collides with and pushes dynamic bodies without being deflected by them.
- **`DynamicBody`**: Simulated under gravity, forces, torques, impulses, and constraints, with mass and rotational inertia computed from attached positive-density shapes.

### Driving kinematic bodies with `SetTargetTransform`

Do not teleport kinematic platforms or paddles with `SetTransform` during active gameplay—teleporting gives the body zero solver velocity, so resting dynamic bodies will be penetrated rather than carried smoothly. Instead, call `Body.SetTargetTransform(target, dt, wake)` before `world.Step(dt, substeps)`:

```go
target := box3d.Transform{
	P: box3d.Pos{X: 0, Y: 0, Z: 2.0 + float32(math.Sin(t))},
	Q: box3d.IdentityQuat(),
}
if err := platform.SetTargetTransform(target, 1.0/60.0, true); err != nil {
	return err
}
```

`SetTargetTransform` computes the exact linear and angular velocity needed to reach `target` over `dt`, giving stacked crates realistic friction and launch momentum.

## Forces, torques, and impulses

Forces and torques accumulate over the next `World.Step` and are cleared at the end of the step; impulses modify velocity immediately:

- `Body.ApplyForce(force, worldPoint, wake)` / `Body.ApplyForceToCenter(force, wake)` (newtons)
- `Body.ApplyTorque(torque, wake)` (newton-meters)
- `Body.ApplyLinearImpulse(impulse, worldPoint, wake)` / `Body.ApplyLinearImpulseToCenter(impulse, wake)` (N·s)
- `Body.ApplyAngularImpulse(impulse, wake)` (N·m·s)

Off-center forces and impulses generate torque relative to `Body.WorldCenterOfMass()`—which shifts automatically whenever shapes are attached with non-zero local offsets.

## Deferred mass updates & `float32` inertia validation

When attaching many shapes to a single compound `DynamicBody`, you can defer mass recomputation until all shapes are attached:

```go
sdef := box3d.DefaultShapeDef()
sdef.UpdateBodyMass = false

for _, part := range parts {
	if _, err := compound.CreateBoxShape(sdef, part); err != nil {
		return err
	}
}
if err := compound.ApplyMassFromShapes(); err != nil {
	return err
}
```

`box3d-go` validates cumulative dynamic mass and rotational inertia on **every** shape attachment, `Shape.Destroy(true)`, and `Body.ApplyMassFromShapes()` using Box3D's exact `float32` arithmetic and linked-list accumulation order:

- A tiny detail shape (e.g. `MinBoxHalfExtent` at `1 kg/m³`) is accepted on an otherwise valid dynamic body even if the detail shape's own inertia determinant would underflow in isolation.
- Configurations whose combined `float32` inertia tensor overflows or loses rank via Steiner-shift absorption (for example, widely separated small masses whose parallel-axis `m·r²` absorbs central inertia in 24-bit mantissa precision) are rejected cleanly with `ErrInvalidGeometry` **before** mutating the body, guaranteeing that accepted positive-density dynamic bodies never silently lose angular response.

## Zero-allocation batched transform reads

For scenes with dozens or hundreds of dynamic bodies, avoid per-body CGo/WASM calls by reading all transforms in a single call with `World.Transforms`—or by reading only bodies that moved via [`World.BodyEventsInto`](../events-sensors-and-contacts/):

```go
// Preallocate once and reuse every frame: 0 heap allocations on native CGo.
poses := make([]box3d.Transform, len(bodies))

if err := world.Transforms(bodies, poses); err != nil {
	return err
}
```

If any handle in `bodies` is invalid or belongs to a different `World`, `World.Transforms` returns `ErrInvalidBody` without modifying `poses`.

---
title: "Joints, debug draw, replay & large worlds"
weight: 55
---

# Joints, debug draw, replay & large worlds

## All 13 constraint joint types

`box3d-go` binds all 13 upstream Box3D joint types through generation-checked `box3d.Joint` handles:

- `World.CreateParallelJoint` (`DefaultParallelJointDef`) — 3D orientation alignment without restricting translation
- `World.CreateDistanceJoint` (`DefaultDistanceJointDef`) — point-to-point distance constraint with optional spring, length limits, and linear motor
- `World.CreateFilterJoint` (`DefaultFilterJointDef`) — non-physical collision exclusion pair
- `World.CreateMotorJoint` (`DefaultMotorJointDef`) — 6-DOF relative linear/angular velocity and spring pose drive
- `World.CreatePrismaticJoint` (`DefaultPrismaticJointDef`) — 1-DOF X-axis slider with spring, translation limits, and motor
- `World.CreateRevoluteJoint` (`DefaultRevoluteJointDef`) — 1-DOF Z-axis hinge with spring, angle limits, and motor
- `World.CreateSphericalJoint` (`DefaultSphericalJointDef`) — 3-DOF ball-and-socket with cone limit, twist limits, 3D rotational spring, and 3D motor
- `World.CreateWeldJoint` (`DefaultWeldJointDef`) — rigid or soft 6-DOF weld
- `World.CreateWheelJoint` (`DefaultWheelJointDef`) — vehicle suspension, spin motor, and steering joint
- `World.CreateMotionLockJoint` (`DefaultMotionLockJointDef`) — locks `BodyB`'s translation along chosen axes of the joint frame on `BodyA`, and optionally its rotation to that frame's Z axis; this replaces the per-body `MotionLocks` of Box3D `v0.1.0` (to stop all rotation, set `BodyDef.FixedRotation`)
- `World.CreateMoverJoint` (`DefaultMoverJointDef`) — drives `BodyB`'s velocity relative to `BodyA` toward a target under a force cap, along the X and Z axes of the joint frame on `BodyB`
- `World.CreatePogoJoint` (`DefaultPogoJointDef`) — a spring leg that holds a character (`BodyB`) at a rest length above a ground hit point on `BodyA`
- `World.CreateTireJoint` (`DefaultTireJointDef`) — a wheel without a wheel body: suspension, lateral grip, rolling, and braking between the ground (`BodyA`) and a chassis (`BodyB`), fed each step with `Joint.TireSetContact`

Calling a type-specific accessor on the wrong `JointType` returns `box3d.ErrJointTypeMismatch` instead of tripping a C assertion. Set `JointDef.ForceThreshold` or `JointDef.TorqueThreshold` to receive post-step `World.JointEvents()` / `World.JointEventsInto(&events)` notifications carrying your Go `UserData`.

## Debug draw (`World.Draw`)

Initialize `dd := box3d.DefaultDebugDraw()`, configure the primitive callbacks you want (`DrawShape`, `DrawSegment`, `DrawTransform`, `DrawPoint`, `DrawSphere`, `DrawCapsule`, `DrawBounds`, `DrawBox`, `DrawString`) and visual flags (`DrawShapes`, `DrawJoints`, `DrawAABBs`, `DrawContacts`, `DrawGraphColors`, `DrawIslands`), and call `world.Draw(&dd, box3d.AllMaskBits)`.

When `DrawShapes` is enabled, optional `WorldDef.CreateDebugShape` and `WorldDef.DestroyDebugShape` callbacks let your renderer build and cache arbitrary Go mesh objects per shape without crossing FFI pointers.

## Deterministic recording & interactive replay

Record any world session into an in-memory `'B3RC'` stream, validate bit-exact replay determinism across worker counts, or scrub frames interactively with `RecPlayer`:

```go
rec, _ := box3d.NewRecording(0)
defer rec.Destroy()

_ = world.StartRecording(rec)
for range 120 {
	_ = world.Step(1.0/60.0, 4)
}
_ = world.StopRecording()

data, _ := rec.Bytes()
ok, _ := box3d.ValidateReplay(data, 4) // verifies post-step FNV-1a state hashes

player, _ := box3d.NewRecPlayer(data, 1)
defer player.Destroy()

_ = player.SeekFrame(60)
replayWorld, _ := player.World() // inspect bodies, counters, or render via replayWorld.Draw
```

## Large-world double precision (`-tags=box3d_double`)

Build with `-tags=box3d_double` to compile Box3D with `BOX3D_DOUBLE_PRECISION` (or load `box3d_double.wasm` on WebAssembly). In double-precision mode:

- `box3d.PosScalar` (`Pos` and world `Transform.P`) widens from `float32` to `float64`, maintaining sub-millimeter accuracy tens of thousands of kilometers from the origin.
- `box3d.HugeCoord` expands from `100,000 m` (`1e5`) to `1,000,000,000 m` (`1e9`), while frame-local vectors (`Vec3`, `Quat`, `LocalTransform`, `AABB`) stay compact `float32`.

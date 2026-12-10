---
title: "Step events, sensors & contacts"
weight: 40
---

# Step events, sensors & contacts

Instead of invoking C callbacks mid-solve from worker threads, Box3D records flat event buffers during `World.Step`. This architecture maps cleanly to both CGo and WebAssembly and lets you reuse caller-owned Go slices across frames with **zero heap allocations** on native builds.

## Body movement events (`BodyEvents`)

`World.BodyEvents` (and zero-allocation `World.BodyEventsInto`) reports only awake bodies that moved during the most recent `World.Step`, along with a `FellAsleep` flag when an island transitions to sleep:

```go
var bodyEv box3d.BodyEvents // keep across frames for 0-alloc reuse

if err := world.Step(1.0/60.0, 4); err != nil {
	return err
}
if err := world.BodyEventsInto(&bodyEv); err != nil {
	return err
}
for _, ev := range bodyEv.Move {
	syncVisualNode(ev.Body, ev.Transform, ev.FellAsleep)
}
```

When most bodies in a large scene are sleeping, `BodyEventsInto` updates only the active subset rather than scanning every dynamic body.

## Sensors and overlap events (`SensorEvents`)

A shape created with `ShapeDef.IsSensor = true` detects overlaps without generating collision impulses.

> [!IMPORTANT]
> Box3D only tracks sensor overlaps against visitor shapes that **also** have `EnableSensorEvents = true` (set via `ShapeDef.EnableSensorEvents = true` at creation time or toggled at runtime via `Shape.EnableSensorEvents(true)`).

```go
// 1. Trigger volume:
sensorDef := box3d.DefaultShapeDef()
sensorDef.IsSensor = true
sensorDef.EnableSensorEvents = true
trigger, _ := triggerBody.CreateBoxShape(sensorDef, box3d.NewCube(2.0))

// 2. Dynamic visitor:
visitorDef := box3d.DefaultShapeDef()
visitorDef.EnableSensorEvents = true
playerShape, _ := playerBody.CreateCapsuleShape(visitorDef, box3d.NewCapsuleZ(0.6, 0.3))
```

After each step, read `Begin` and `End` transitions from the world, or query all currently overlapping visitors directly on the sensor `Shape`:

```go
var sensorEv box3d.SensorEvents
_ = world.SensorEventsInto(&sensorEv)

for _, b := range sensorEv.Begin {
	// b.SensorShape began overlapping b.VisitorShape
}
for _, e := range sensorEv.End {
	// e.SensorShape stopped overlapping e.VisitorShape.
	// Note: if the visitor was destroyed before this step, e.VisitorShape still
	// compares equal (==) to the original Shape map key while e.VisitorShape.IsValid() is false.
}

// Poll active overlaps on a sensor shape (0 allocs when scratch has capacity):
visitors, err := trigger.AppendSensorOverlaps(scratch[:0])
```

## Contact begin, end, and hit events (`ContactEvents`)

Contact events are opt-in per shape so large piles of debris pay zero event overhead unless requested:

- **Begin / End touch events**: set `ShapeDef.EnableContactEvents = true` (or `Shape.EnableContactEvents(true)`) on **at least one** of the two colliding shapes.
- **High-speed hit events**: set `ShapeDef.EnableHitEvents = true` (or `Shape.EnableHitEvents(true)` / `Body.EnableHitEvents(true)`) on **at least one** shape. Hits fire when normal approach speed meets or exceeds `World.HitEventThreshold()` (adjustable via `World.SetHitEventThreshold`).

```go
var contactEv box3d.ContactEvents
if err := world.ContactEventsInto(&contactEv); err != nil {
	return err
}

for _, hit := range contactEv.Hit {
	playImpactSound(hit.Point, hit.Normal, hit.ApproachSpeed, hit.UserMaterialIDA, hit.UserMaterialIDB)
}
```

Like `SensorEndTouchEvent`, `ContactEndTouchEvent` preserves the `ShapeA`, `ShapeB`, and `Contact` handle bits of destroyed objects so `map[box3d.Contact]...` cleanup works reliably even when a body was destroyed mid-contact.

## Inspecting `ContactData` and `Manifold`s

You can read full contact manifold snapshots either from a specific `Contact` handle (captured from a `ContactBeginTouchEvent` or `ContactHitEvent`) or across all currently touching non-sensor contacts on a `Body` or `Shape`:

```go
// Single contact handle (reusing dst.Manifolds slice capacity):
var cd box3d.ContactData
if contact.IsValid() {
	if err := contact.DataInto(&cd); err == nil {
		for i := range cd.Manifolds {
			m := &cd.Manifolds[i]
			for _, pt := range m.ActivePoints() {
				// pt.Separation, pt.TotalNormalImpulse, pt.NormalVelocity, pt.TriangleIndex
				_ = pt
			}
		}
	}
}

// All touching contacts on a body or shape:
contacts, err := body.ContactData() // or body.AppendContactData(dst[:0])
```

Convex-vs-convex contacts produce `1` manifold (`up to 4` `ActivePoints()`). Static `Mesh` and `HeightField` contacts cluster coplanar triangles and emit **multiple manifolds** on a single `ContactData` whenever a body bridges non-coplanar faces (such as a V-trough or corner), with each `ManifoldPoint.TriangleIndex` identifying its source mesh/heightfield triangle.

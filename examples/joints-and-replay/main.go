// Command joints-and-replay demonstrates Box3D v0.1.0 articulated joints
// (motorized RevoluteJoint, spring DistanceJoint, cone-limited SphericalJoint,
// and a breakable ForceThreshold WeldJoint monitored via World.JointEvents),
// captures the simulation into an in-memory 'B3RC' Recording, verifies
// multi-worker replay determinism via ValidateReplay, and scrubs frames
// backward and forward with RecPlayer and World.Draw.
package main

import (
	"fmt"
	"log"
	"math"

	box3d "nimbleterminal.dev/box3d-go"
)

func main() {
	shapeCount := 0
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{Z: -9.81}
	wdef.CreateDebugShape = func(ds box3d.DebugShape) any {
		shapeCount++
		return ds.Type
	}

	world, err := box3d.NewWorld(wdef)
	if err != nil {
		log.Fatalf("NewWorld: %v", err)
	}
	defer func() { _ = world.Destroy() }()

	// Static frame body (floor + overhead rigging bar).
	stDef := box3d.DefaultBodyDef()
	stDef.Type = box3d.StaticBody
	rig, err := world.CreateBody(stDef)
	if err != nil {
		log.Fatalf("CreateBody(rig): %v", err)
	}
	if _, err := rig.CreateBoxShape(box3d.DefaultShapeDef(), box3d.Box{
		Center:      box3d.Vec3{Z: -0.5},
		HalfExtents: box3d.Vec3{X: 12, Y: 12, Z: 0.5},
		Rotation:    box3d.IdentityQuat(),
	}); err != nil {
		log.Fatalf("CreateBoxShape(floor): %v", err)
	}

	// Start deterministic 'B3RC' recording before building dynamic mechanisms.
	rec, err := box3d.NewRecording(32 * 1024)
	if err != nil {
		log.Fatalf("NewRecording: %v", err)
	}
	defer func() { _ = rec.Destroy() }()
	if err := world.StartRecording(rec); err != nil {
		log.Fatalf("StartRecording: %v", err)
	}

	// 1. Motorized RevoluteJoint rotor arm swinging in the X-Z plane (hinge local +Z -> world +Y).
	qHingeY, err := box3d.QuatBetweenUnitVectors(box3d.Vec3{Z: 1}, box3d.Vec3{Y: 1})
	if err != nil {
		log.Fatalf("QuatBetweenUnitVectors: %v", err)
	}
	armDef := box3d.DefaultBodyDef()
	armDef.Type = box3d.DynamicBody
	armDef.Position = box3d.Pos{X: -2.0, Z: 4.5}
	arm, err := world.CreateBody(armDef)
	if err != nil {
		log.Fatalf("CreateBody(arm): %v", err)
	}
	sdef := box3d.DefaultShapeDef()
	sdef.Density = 120
	if _, err := arm.CreateBoxShape(sdef, box3d.NewBox(1.1, 0.25, 0.18)); err != nil {
		log.Fatalf("CreateBoxShape(arm): %v", err)
	}

	rjd := box3d.DefaultRevoluteJointDef()
	rjd.Base.BodyA = rig
	rjd.Base.BodyB = arm
	rjd.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: -2.0, Z: 4.5}, Q: qHingeY}
	rjd.Base.LocalFrameB = box3d.LocalTransform{Q: qHingeY}
	rjd.EnableMotor = true
	rjd.MotorSpeed = 3.2
	rjd.MaxMotorTorque = 1800
	rotorJoint, err := world.CreateRevoluteJoint(rjd)
	if err != nil {
		log.Fatalf("CreateRevoluteJoint: %v", err)
	}

	// 2. Spring DistanceJoint + cone-limited SphericalJoint pendulum bob.
	collarDef := box3d.DefaultBodyDef()
	collarDef.Type = box3d.DynamicBody
	collarDef.Position = box3d.Pos{X: 1.5, Z: 4.2}
	collarDef.LinearVelocity = box3d.Vec3{X: 2.4}
	collar, err := world.CreateBody(collarDef)
	if err != nil {
		log.Fatalf("CreateBody(collar): %v", err)
	}
	if _, err := collar.CreateSphereShape(sdef, box3d.Sphere{Radius: 0.25}); err != nil {
		log.Fatalf("CreateSphereShape(collar): %v", err)
	}

	djd := box3d.DefaultDistanceJointDef()
	djd.Base.BodyA = rig
	djd.Base.BodyB = collar
	djd.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: 1.5, Z: 6.0}, Q: box3d.IdentityQuat()}
	djd.Base.LocalFrameB = box3d.IdentityLocalTransform()
	djd.Length = 1.8
	djd.EnableSpring = true
	djd.Hertz = 2.4
	djd.DampingRatio = 0.25
	djd.EnableLimit = true
	djd.MinLength = 1.0
	djd.MaxLength = 2.8
	if _, err := world.CreateDistanceJoint(djd); err != nil {
		log.Fatalf("CreateDistanceJoint: %v", err)
	}

	bobDef := box3d.DefaultBodyDef()
	bobDef.Type = box3d.DynamicBody
	bobDef.Position = box3d.Pos{X: 1.5, Z: 3.1}
	bob, err := world.CreateBody(bobDef)
	if err != nil {
		log.Fatalf("CreateBody(bob): %v", err)
	}
	if _, err := bob.CreateCapsuleShape(sdef, box3d.NewCapsuleZ(0.32, 0.20)); err != nil {
		log.Fatalf("CreateCapsuleShape(bob): %v", err)
	}

	sjd := box3d.DefaultSphericalJointDef()
	sjd.Base.BodyA = collar
	sjd.Base.BodyB = bob
	sjd.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{Z: -0.35}, Q: box3d.IdentityQuat()}
	sjd.Base.LocalFrameB = box3d.LocalTransform{P: box3d.Vec3{Z: 0.75}, Q: box3d.IdentityQuat()}
	sjd.EnableConeLimit = true
	sjd.ConeAngle = 0.35 * math.Pi
	if _, err := world.CreateSphericalJoint(sjd); err != nil {
		log.Fatalf("CreateSphericalJoint: %v", err)
	}

	// 3. Heavy crate held by a breakable WeldJoint latch (ForceThreshold triggers World.JointEvents).
	crateDef := box3d.DefaultBodyDef()
	crateDef.Type = box3d.DynamicBody
	crateDef.Position = box3d.Pos{X: 0, Z: 3.4}
	crate, err := world.CreateBody(crateDef)
	if err != nil {
		log.Fatalf("CreateBody(crate): %v", err)
	}
	heavyShape := box3d.DefaultShapeDef()
	heavyShape.Density = 650
	if _, err := crate.CreateBoxShape(heavyShape, box3d.NewCube(0.45)); err != nil {
		log.Fatalf("CreateBoxShape(crate): %v", err)
	}

	wjd := box3d.DefaultWeldJointDef()
	wjd.Base.BodyA = rig // StaticBody must be BodyA on WeldJoint
	wjd.Base.BodyB = crate
	wjd.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: 0, Z: 3.85}, Q: box3d.IdentityQuat()}
	wjd.Base.LocalFrameB = box3d.LocalTransform{P: box3d.Vec3{Z: 0.45}, Q: box3d.IdentityQuat()}
	wjd.Base.ForceThreshold = 150.0
	wjd.Base.UserData = "cargo-latch"
	if _, err := world.CreateWeldJoint(wjd); err != nil {
		log.Fatalf("CreateWeldJoint: %v", err)
	}

	const (
		dt       = float32(1.0 / 60.0)
		substeps = 4
		ticks    = 60
	)

	fmt.Printf("Box3D v%d.%d.%d — Joints, World.Draw & Deterministic 'B3RC' Replay\n",
		box3d.GetVersion().Major, box3d.GetVersion().Minor, box3d.GetVersion().Revision)

	qf := box3d.DefaultQueryFilter()
	qf.ID = 7
	qf.Name = "altimeter_ray"

	for tick := 1; tick <= ticks; tick++ {
		// Record a tagged spatial query right before steps 15, 30, 45, 60 so RecPlayer captures it on those frames.
		if tick%15 == 0 {
			_, _ = world.CastRayClosest(box3d.Pos{X: 0, Z: 6.0}, box3d.Vec3{Z: -6.5}, qf)
		}

		if err := world.Step(dt, substeps); err != nil {
			log.Fatalf("Step(%d): %v", tick, err)
		}

		// Snap any joint whose constraint force exceeded its ForceThreshold.
		evs, err := world.JointEvents()
		if err != nil {
			log.Fatalf("JointEvents: %v", err)
		}
		for _, ev := range evs.Events {
			if ev.Joint.IsValid() {
				cf, _ := ev.Joint.ConstraintForce()
				fmt.Printf("  tick %2d: JointEvent %q exceeded ForceThreshold (|F| = %.1f N) -> snapping!\n",
					tick, ev.UserData, cf.Length())
				_ = ev.Joint.Destroy(true)
			}
		}

		if tick%20 == 0 {
			angle, _ := rotorJoint.RevoluteAngle()
			bobPos, _ := bob.Position()
			cratePos, _ := crate.Position()
			fmt.Printf("  tick %2d: rotor=%+5.2f rad  bob=(%.2f, %.2f)  crate.z=%.2f m\n",
				tick, angle, bobPos.X, bobPos.Z, cratePos.Z)
		}
	}

	liveDD := box3d.DefaultDebugDraw()
	liveDD.DrawShapes = true
	liveDD.DrawShape = func(_ any, _ box3d.Transform, _ box3d.HexColor) bool { return true }
	_ = world.Draw(&liveDD, box3d.AllMaskBits)

	if err := world.StopRecording(); err != nil {
		log.Fatalf("StopRecording: %v", err)
	}
	data, err := rec.Bytes()
	if err != nil {
		log.Fatalf("Recording.Bytes: %v", err)
	}

	// Verify 2-worker replay reproduces every step's FNV-1a state hash bit-identically.
	valid, err := box3d.ValidateReplay(data, 2)
	if err != nil || !valid {
		log.Fatalf("ValidateReplay(2 workers) = %v, err=%v", valid, err)
	}
	fmt.Printf("Recorded %d bytes ('B3RC') · ValidateReplay(2 workers) = %v (debug shapes created: %d)\n",
		len(data), valid, shapeCount)

	// Open interactive RecPlayer, configure keyframes, and scrub forward & backward!
	player, err := box3d.NewRecPlayer(data, 1)
	if err != nil {
		log.Fatalf("NewRecPlayer: %v", err)
	}
	defer func() { _ = player.Destroy() }()
	_ = player.SetKeyframePolicy(2*1024*1024, 10)
	_ = player.SetDebugShapeCallbacks(func(ds box3d.DebugShape) any { return ds.Type }, nil)

	for _, targetFrame := range []int{60, 15, 45} {
		if err := player.SeekFrame(targetFrame); err != nil {
			log.Fatalf("SeekFrame(%d): %v", targetFrame, err)
		}
		pw, _ := player.World()
		var drawnShapes, drawnSegments int
		dd := box3d.DefaultDebugDraw()
		dd.DrawShapes = true
		dd.DrawJoints = true
		dd.DrawShape = func(_ any, _ box3d.Transform, _ box3d.HexColor) bool {
			drawnShapes++
			return true
		}
		dd.DrawSegment = func(_, _ box3d.Pos, _ box3d.HexColor) { drawnSegments++ }
		dd.DrawPoint = func(_ box3d.Pos, _ float32, _ box3d.HexColor) {}
		if err := pw.Draw(&dd, box3d.AllMaskBits); err != nil {
			log.Fatalf("replay World.Draw: %v", err)
		}
		qc, _ := player.FrameQueryCount()
		div, _ := player.HasDiverged()
		fmt.Printf("  RecPlayer seek frame %2d: shapes=%d jointSegs=%d queries=%d diverged=%v\n",
			targetFrame, drawnShapes, drawnSegments, qc, div)
	}
}

// Command character-mover demonstrates a Quake/Source-style 3D capsule
// character controller in Box3D using World.AppendCollideMover,
// SolvePlanes, ClipVector, and World.CastMover across a ramp, stair step,
// serialized static Compound archway, and pushable dynamic crate.
package main

import (
	"fmt"
	"log"
	"math"

	box3d "nimbleterminal.dev/box3d-go"
)

func main() {
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{Z: -9.81}

	world, err := box3d.NewWorld(wdef)
	if err != nil {
		log.Fatalf("NewWorld: %v", err)
	}
	defer func() { _ = world.Destroy() }()

	// Static obstacle course: ground slab, 20-deg ramp, flat deck, and 0.38 m stair step.
	stDef := box3d.DefaultBodyDef()
	stDef.Type = box3d.StaticBody
	arena, err := world.CreateBody(stDef)
	if err != nil {
		log.Fatalf("CreateBody(arena): %v", err)
	}
	sdef := box3d.DefaultShapeDef()
	sdef.Friction = 0.7

	qRamp, err := box3d.QuatFromAxisAngle(box3d.Vec3{Y: 1}, -0.34)
	if err != nil {
		log.Fatalf("QuatFromAxisAngle: %v", err)
	}
	courseBoxes := []box3d.Box{
		{Center: box3d.Vec3{Z: -0.5}, HalfExtents: box3d.Vec3{X: 20, Y: 6, Z: 0.5}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 2.2, Z: 0.42}, HalfExtents: box3d.Vec3{X: 1.5, Y: 2, Z: 0.12}, Rotation: qRamp},
		{Center: box3d.Vec3{X: 4.8, Z: 0.45}, HalfExtents: box3d.Vec3{X: 1.3, Y: 2, Z: 0.45}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 7.2, Z: 0.64}, HalfExtents: box3d.Vec3{X: 1.3, Y: 2, Z: 0.64}, Rotation: box3d.IdentityQuat()},
	}
	for _, bx := range courseBoxes {
		if _, err := arena.CreateBoxShape(sdef, bx); err != nil {
			log.Fatalf("CreateBoxShape: %v", err)
		}
	}

	// Build a static Compound archway (procedural cylinder pillars + capsule crossbar),
	// round-trip through Compound.Bytes(), and attach to the static arena body.
	pillar, err := box3d.NewCylinderHull(2.4, 0.2, 0, 10)
	if err != nil {
		log.Fatalf("NewCylinderHull: %v", err)
	}
	defer func() { _ = pillar.Destroy() }()
	qZUp, _ := box3d.QuatFromAxisAngle(box3d.Vec3{X: 1}, 0.5*math.Pi)
	mat := box3d.DefaultSurfaceMaterial()

	compRaw, err := box3d.NewCompound(box3d.CompoundDef{
		Hulls: []box3d.CompoundHullDef{
			{Hull: pillar, Transform: box3d.LocalTransform{P: box3d.Vec3{X: 4.8, Y: -1.2, Z: 0.9}, Q: qZUp}, Material: mat},
			{Hull: pillar, Transform: box3d.LocalTransform{P: box3d.Vec3{X: 4.8, Y: 1.2, Z: 0.9}, Q: qZUp}, Material: mat},
		},
		Capsules: []box3d.CompoundCapsuleDef{
			{Capsule: box3d.Capsule{Center1: box3d.Vec3{X: 4.8, Y: -1.2, Z: 3.3}, Center2: box3d.Vec3{X: 4.8, Y: 1.2, Z: 3.3}, Radius: 0.2}, Material: mat},
		},
	})
	if err != nil {
		log.Fatalf("NewCompound: %v", err)
	}
	compBytes, err := compRaw.Bytes()
	_ = compRaw.Destroy()
	if err != nil {
		log.Fatalf("Compound.Bytes: %v", err)
	}
	arch, err := box3d.LoadCompoundFromBytes(compBytes)
	if err != nil {
		log.Fatalf("LoadCompoundFromBytes: %v", err)
	}
	defer func() { _ = arch.Destroy() }()
	if _, err := arena.CreateBakedCompoundShape(sdef, arch); err != nil {
		log.Fatalf("CreateBakedCompoundShape: %v", err)
	}

	// Dynamic crate on the upper step ready to be pushed by the character mover.
	crateDef := box3d.DefaultBodyDef()
	crateDef.Type = box3d.DynamicBody
	crateDef.Position = box3d.Pos{X: 7.4, Z: 1.75}
	crate, err := world.CreateBody(crateDef)
	if err != nil {
		log.Fatalf("CreateBody(crate): %v", err)
	}
	crateShape := box3d.DefaultShapeDef()
	crateShape.Density = 20
	crateShape.Friction = 0.45
	if _, err := crate.CreateBoxShape(crateShape, box3d.NewCube(0.4)); err != nil {
		log.Fatalf("CreateBoxShape(crate): %v", err)
	}

	// Character capsule mover (height 1.50 m, radius 0.35 m, local bottom at z = 0).
	mover := box3d.Capsule{
		Center1: box3d.Vec3{Z: 0.35},
		Center2: box3d.Vec3{Z: 1.15},
		Radius:  0.35,
	}
	pos := box3d.Pos{X: 0, Z: 0.05}
	vel := box3d.Vec3{}
	qf := box3d.DefaultQueryFilter()

	const (
		dt       = float32(1.0 / 60.0)
		substeps = 4
		ticks    = 120
	)

	fmt.Printf("Box3D v%d.%d.%d — Capsule Character Mover (CastMover + CollideMover + SolvePlanes)\n",
		box3d.GetVersion().Major, box3d.GetVersion().Minor, box3d.GetVersion().Revision)
	fmt.Println("tick   pos.x   pos.z  grounded  planes  crate.x")

	var rawPlanes []box3d.BodyPlaneResult
	var cPlanes []box3d.CollisionPlane

	for tick := 1; tick <= ticks; tick++ {
		vel.X = 4.6 // steady run along +X
		vel.Z -= 18.0 * dt

		var err error
		rawPlanes, err = world.AppendCollideMover(rawPlanes[:0], pos, mover, qf)
		if err != nil {
			log.Fatalf("AppendCollideMover: %v", err)
		}

		cPlanes = cPlanes[:0]
		grounded := false
		for _, bp := range rawPlanes {
			n := bp.Result.Plane.Normal
			if n.Z > 0.55 && bp.Result.Plane.Offset <= 0.05 {
				grounded = true
			}
			clipVel := true
			if body, err := bp.Shape.Body(); err == nil && body.IsValid() {
				if bt, _ := body.Type(); bt == box3d.DynamicBody && math.Abs(float64(n.X)) > 0.4 {
					mass, _ := body.Mass()
					_ = body.ApplyLinearImpulseToCenter(box3d.Vec3{X: -n.X * mass * 2.5, Z: mass * 0.3}, true)
					clipVel = false
				}
			}
			cPlanes = append(cPlanes, box3d.CollisionPlane{
				Plane:        bp.Result.Plane,
				PushLimit:    math.MaxFloat32,
				ClipVelocity: clipVel,
			})
		}

		delta := vel.Scale(dt)
		if len(cPlanes) > 0 {
			solved, err := box3d.SolvePlanes(delta, cPlanes)
			if err != nil {
				log.Fatalf("SolvePlanes: %v", err)
			}
			delta = solved.Delta
			vel, err = box3d.ClipVector(vel, cPlanes)
			if err != nil {
				log.Fatalf("ClipVector: %v", err)
			}
		}

		frac, err := world.CastMover(pos, mover, delta, qf, nil)
		if err != nil {
			log.Fatalf("CastMover: %v", err)
		}
		move := delta.Scale(frac)

		// Auto-step-up up to 0.45 m stair risers when blocked horizontally while grounded.
		if grounded && frac < 0.45 && delta.X > 1e-4 {
			if upFrac, _ := world.CastMover(pos, mover, box3d.Vec3{Z: 0.45}, qf, nil); upFrac > 0.95 {
				upPos := box3d.Pos{X: pos.X, Y: pos.Y, Z: pos.Z + 0.45}
				fwd := box3d.Vec3{X: delta.X}
				if fwdFrac, _ := world.CastMover(upPos, mover, fwd, qf, nil); fwdFrac > 0.5 {
					stepPos := box3d.Pos{X: upPos.X + box3d.PosScalar(fwd.X*fwdFrac), Y: upPos.Y, Z: upPos.Z}
					downFrac, _ := world.CastMover(stepPos, mover, box3d.Vec3{Z: -0.47}, qf, nil)
					pos = box3d.Pos{X: stepPos.X, Y: stepPos.Y, Z: stepPos.Z - box3d.PosScalar(0.47*downFrac)}
					move = box3d.Vec3{}
				}
			}
		}

		pos = box3d.Pos{
			X: pos.X + box3d.PosScalar(move.X),
			Y: pos.Y + box3d.PosScalar(move.Y),
			Z: pos.Z + box3d.PosScalar(move.Z),
		}

		if err := world.Step(dt, substeps); err != nil {
			log.Fatalf("Step(%d): %v", tick, err)
		}

		if tick == 1 || tick%20 == 0 {
			cratePos, _ := crate.Position()
			fmt.Printf("%4d   %5.2f   %5.2f   %-7v    %2d    %5.2f\n",
				tick, pos.X, pos.Z, grounded, len(cPlanes), cratePos.X)
		}
	}
}

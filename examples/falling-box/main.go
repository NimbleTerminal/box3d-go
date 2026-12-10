// Command falling-box simulates a 1 m dynamic cube falling onto a static ground
// slab in a Z-up Box3D world (gravity 0, 0, -9.81 m/s^2) at 60 Hz, printing the
// cube's height on each tick.
package main

import (
	"fmt"
	"log"

	box3d "nimbleterminal.dev/box3d-go"
)

func main() {
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{X: 0, Y: 0, Z: -9.81}

	world, err := box3d.NewWorld(wdef)
	if err != nil {
		log.Fatalf("NewWorld: %v", err)
	}
	defer func() {
		if err := world.Destroy(); err != nil {
			log.Printf("Destroy: %v", err)
		}
	}()

	// Static ground slab: center at z = -10, half-height = 10 -> top surface at z = 0.
	groundDef := box3d.DefaultBodyDef()
	groundDef.Type = box3d.StaticBody
	groundDef.Position = box3d.Pos{X: 0, Y: 0, Z: -10}
	ground, err := world.CreateBody(groundDef)
	if err != nil {
		log.Fatalf("CreateBody(ground): %v", err)
	}
	if _, err := ground.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(50, 50, 10)); err != nil {
		log.Fatalf("CreateBoxShape(ground): %v", err)
	}

	// Dynamic 1 m cube (half-extent 0.5 m) dropped from z = 4 m.
	boxDef := box3d.DefaultBodyDef()
	boxDef.Type = box3d.DynamicBody
	boxDef.Position = box3d.Pos{X: 0, Y: 0, Z: 4}
	cube, err := world.CreateBody(boxDef)
	if err != nil {
		log.Fatalf("CreateBody(cube): %v", err)
	}

	shapeDef := box3d.DefaultShapeDef()
	shapeDef.Density = 500
	shapeDef.Friction = 0.5
	if _, err := cube.CreateBoxShape(shapeDef, box3d.NewCube(0.5)); err != nil {
		log.Fatalf("CreateBoxShape(cube): %v", err)
	}

	const (
		dt       = float32(1.0 / 60.0)
		substeps = 4
		ticks    = 90
	)

	bodies := []box3d.Body{cube}
	transforms := make([]box3d.Transform, 1)

	fmt.Printf("Box3D v%d.%d.%d — Z-up falling box (60 Hz, %d substeps)\n",
		box3d.GetVersion().Major, box3d.GetVersion().Minor, box3d.GetVersion().Revision, substeps)
	fmt.Println("tick  time(s)    z(m)")

	for tick := 1; tick <= ticks; tick++ {
		if err := world.Step(dt, substeps); err != nil {
			log.Fatalf("Step(%d): %v", tick, err)
		}
		if err := world.Transforms(bodies, transforms); err != nil {
			log.Fatalf("Transforms(%d): %v", tick, err)
		}
		fmt.Printf("%4d   %6.3f   %6.3f\n", tick, float32(tick)*dt, transforms[0].P.Z)
	}
}

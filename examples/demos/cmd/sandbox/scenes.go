package main

import (
	"fmt"
	"math"

	box3d "nimbleterminal.dev/box3d-go"
)

type sceneID int

const (
	sceneChamber sceneID = iota
	sceneJointsLab
	sceneOffRoadRover
	sceneMoverArena
	sceneCount
)

var sceneTitles = [sceneCount]string{
	sceneChamber:      "1:Chamber",
	sceneJointsLab:    "2:Joints Lab",
	sceneOffRoadRover: "3:Rover+Terrain",
	sceneMoverArena:   "4:Char Mover",
}

func moverCapsuleGeom() box3d.Capsule {
	return box3d.Capsule{
		Center1: box3d.Vec3{Z: 0.36},
		Center2: box3d.Vec3{Z: 1.14},
		Radius:  0.36,
	}
}

func (m *model) newSceneWorld() (box3d.World, error) {
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = gravityPresets[m.gravIdx].g
	wdef.CreateDebugShape = m.createDebugShape
	return box3d.NewWorld(wdef)
}

func addContainmentWalls(chamber box3d.Body, includeFloor bool, glassFriction float32) error {
	sdef := box3d.DefaultShapeDef()
	sdef.Friction = 0.6
	sdef.Restitution = 0.2

	walls := []box3d.Box{
		{Center: box3d.Vec3{X: -9.6, Y: 0, Z: 6.0}, HalfExtents: box3d.Vec3{X: 0.4, Y: 2.6, Z: 7.0}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 9.6, Y: 0, Z: 6.0}, HalfExtents: box3d.Vec3{X: 0.4, Y: 2.6, Z: 7.0}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 0, Y: 0, Z: 12.2}, HalfExtents: box3d.Vec3{X: 10.0, Y: 2.6, Z: 0.5}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 0, Y: 0, Z: -0.9}, HalfExtents: box3d.Vec3{X: 10.0, Y: 2.6, Z: 0.5}, Rotation: box3d.IdentityQuat()},
	}
	if includeFloor {
		walls = append(walls, box3d.Box{
			Center:      box3d.Vec3{X: 0, Y: 0, Z: -0.3},
			HalfExtents: box3d.Vec3{X: 9.8, Y: 2.6, Z: 0.5},
			Rotation:    box3d.IdentityQuat(),
		})
	}
	for _, wb := range walls {
		if _, err := chamber.CreateBoxShape(sdef, wb); err != nil {
			return err
		}
	}

	glassDef := box3d.DefaultShapeDef()
	glassDef.Friction = glassFriction
	glassDef.Restitution = 0.05
	glassPlanes := []box3d.Box{
		{Center: box3d.Vec3{X: 0, Y: -1.85, Z: 6.0}, HalfExtents: box3d.Vec3{X: 10.0, Y: 0.35, Z: 7.0}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 0, Y: 1.85, Z: 6.0}, HalfExtents: box3d.Vec3{X: 10.0, Y: 0.35, Z: 7.0}, Rotation: box3d.IdentityQuat()},
	}
	for _, gp := range glassPlanes {
		if _, err := chamber.CreateBoxShape(glassDef, gp); err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Scene 2: Articulated Joints & Breakable Mechanisms Lab
// ---------------------------------------------------------------------------

func (m *model) initJointsLab() error {
	w, err := m.newSceneWorld()
	if err != nil {
		return err
	}
	m.world = w

	hull, err := box3d.NewHull(crystalVerts, 0)
	if err != nil {
		return err
	}
	m.crystalHull = hull

	stDef := box3d.DefaultBodyDef()
	stDef.Type = box3d.StaticBody
	chamber, err := w.CreateBody(stDef)
	if err != nil {
		return err
	}
	if err := addContainmentWalls(chamber, true, 0.15); err != nil {
		return err
	}

	sdef := box3d.DefaultShapeDef()
	sdef.Friction = 0.6
	sdef.Restitution = 0.25

	// Bridge abutments and upper elevator return chute.
	staticBoxes := []box3d.Box{
		{Center: box3d.Vec3{X: -5.85, Y: 0, Z: 3.8}, HalfExtents: box3d.Vec3{X: 0.45, Y: 1.0, Z: 0.24}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 1.85, Y: 0, Z: 3.8}, HalfExtents: box3d.Vec3{X: 0.45, Y: 1.0, Z: 0.24}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 4.55, Y: 0, Z: 6.3}, HalfExtents: box3d.Vec3{X: 1.35, Y: 0.9, Z: 0.14}, Rotation: axisQuat(box3d.Vec3{Y: 1}, 0.26)},
	}
	for _, sb := range staticBoxes {
		if _, err := chamber.CreateBoxShape(sdef, sb); err != nil {
			return err
		}
	}

	// RevoluteJoint rotates about local Z; map local +Z -> world +Y so hinges swing in X-Z.
	qHingeY, err := box3d.QuatBetweenUnitVectors(box3d.Vec3{Z: 1}, box3d.Vec3{Y: 1})
	if err != nil {
		return err
	}

	// 1. Motorized 4-blade Windmill Rotor (RevoluteJoint with motor).
	rdef := box3d.DefaultBodyDef()
	rdef.Type = box3d.DynamicBody
	rdef.Position = box3d.Pos{X: -6.5, Y: 0, Z: 7.7}
	rdef.AngularDamping = 0.05
	rotor, err := w.CreateBody(rdef)
	if err != nil {
		return err
	}
	bladeDef := box3d.DefaultShapeDef()
	bladeDef.Density = 80
	bladeDef.Friction = 0.5
	if _, err := rotor.CreateBoxShape(bladeDef, box3d.NewBox(1.55, 0.55, 0.14)); err != nil {
		return err
	}
	if _, err := rotor.CreateBoxShape(bladeDef, box3d.NewBox(0.14, 0.55, 1.55)); err != nil {
		return err
	}
	m.motorDir = 1.0
	revMotor := box3d.DefaultRevoluteJointDef()
	revMotor.Base.BodyA = chamber
	revMotor.Base.BodyB = rotor
	revMotor.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: -6.5, Y: 0, Z: 7.7}, Q: qHingeY}
	revMotor.Base.LocalFrameB = box3d.LocalTransform{Q: qHingeY}
	revMotor.EnableMotor = true
	revMotor.MotorSpeed = 2.4 * m.motorDir
	revMotor.MaxMotorTorque = 4200
	rotorJoint, err := w.CreateRevoluteJoint(revMotor)
	if err != nil {
		return err
	}
	m.rotorJoint = rotorJoint

	// 2. 6-plank Suspension Bridge (RevoluteJoint chain + breakable center pin via ForceThreshold).
	const plankCount = 6
	const stepX = float32(1.12)
	const startX = float32(-4.80)
	var planks [plankCount]box3d.Body
	plankShape := box3d.DefaultShapeDef()
	plankShape.Density = 65
	plankShape.Friction = 0.65
	for i := range plankCount {
		pbd := box3d.DefaultBodyDef()
		pbd.Type = box3d.DynamicBody
		pbd.Position = box3d.Pos{X: box3d.PosScalar(startX + float32(i)*stepX), Y: 0, Z: 3.8}
		pbd.LinearDamping = 0.35
		pbd.AngularDamping = 0.45
		pb, err := w.CreateBody(pbd)
		if err != nil {
			return err
		}
		if _, err := pb.CreateBoxShape(plankShape, box3d.NewBox(0.50, 0.85, 0.11)); err != nil {
			return err
		}
		planks[i] = pb
	}

	for j := range plankCount + 1 {
		rj := box3d.DefaultRevoluteJointDef()
		switch j {
		case 0:
			rj.Base.BodyA = chamber
			rj.Base.BodyB = planks[0]
			rj.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: startX - 0.56, Z: 3.8}, Q: qHingeY}
			rj.Base.LocalFrameB = box3d.LocalTransform{P: box3d.Vec3{X: -0.56}, Q: qHingeY}
		case plankCount:
			rj.Base.BodyA = planks[plankCount-1]
			rj.Base.BodyB = chamber
			rj.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: 0.56}, Q: qHingeY}
			rj.Base.LocalFrameB = box3d.LocalTransform{P: box3d.Vec3{X: startX + float32(plankCount-1)*stepX + 0.56, Z: 3.8}, Q: qHingeY}
		default:
			rj.Base.BodyA = planks[j-1]
			rj.Base.BodyB = planks[j]
			rj.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: 0.56}, Q: qHingeY}
			rj.Base.LocalFrameB = box3d.LocalTransform{P: box3d.Vec3{X: -0.56}, Q: qHingeY}
			if j == plankCount/2 {
				// Center pin snaps via World.JointEvents when overloaded by the heavy anvil!
				rj.Base.ForceThreshold = 2500.0
				rj.Base.UserData = "bridge-center-pin"
			}
		}
		jHandle, err := w.CreateRevoluteJoint(rj)
		if err != nil {
			return err
		}
		if j == plankCount/2 {
			m.bridgeFuseJoint = jHandle
		}
	}
	m.bridgeSnapped = false

	// 3. Hydraulic Piston Elevator (PrismaticJoint sliding along world +Z).
	// PrismaticJoint translates along local X of frame A; map local +X -> world +Z.
	qSlideZ, err := box3d.QuatBetweenUnitVectors(box3d.Vec3{X: 1}, box3d.Vec3{Z: 1})
	if err != nil {
		return err
	}
	edef := box3d.DefaultBodyDef()
	edef.Type = box3d.DynamicBody
	edef.Position = box3d.Pos{X: 7.05, Y: 0, Z: 1.1}
	edef.LinearDamping = 0.2
	elev, err := w.CreateBody(edef)
	if err != nil {
		return err
	}
	esDef := box3d.DefaultShapeDef()
	esDef.Density = 120
	esDef.Friction = 0.6
	// Tilted platform deck + outer guard lip so lifted spheres roll onto the upper chute.
	if _, err := elev.CreateBoxShape(esDef, box3d.Box{
		Center:      box3d.Vec3{},
		HalfExtents: box3d.Vec3{X: 1.25, Y: 0.9, Z: 0.15},
		Rotation:    axisQuat(box3d.Vec3{Y: 1}, 0.10),
	}); err != nil {
		return err
	}
	if _, err := elev.CreateBoxShape(esDef, box3d.Box{
		Center:      box3d.Vec3{X: 1.18, Y: 0, Z: 0.35},
		HalfExtents: box3d.Vec3{X: 0.12, Y: 0.9, Z: 0.32},
		Rotation:    box3d.IdentityQuat(),
	}); err != nil {
		return err
	}

	pjd := box3d.DefaultPrismaticJointDef()
	pjd.Base.BodyA = chamber // StaticBody must be BodyA on PrismaticJoint
	pjd.Base.BodyB = elev
	pjd.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: 7.05, Y: 0, Z: 1.1}, Q: qSlideZ}
	pjd.Base.LocalFrameB = box3d.LocalTransform{Q: qSlideZ}
	pjd.EnableLimit = true
	pjd.LowerTranslation = 0.0
	pjd.UpperTranslation = 5.6
	pjd.EnableSpring = true
	pjd.Hertz = 1.35
	pjd.DampingRatio = 0.92
	pjd.TargetTranslation = 2.8
	elevJoint, err := w.CreatePrismaticJoint(pjd)
	if err != nil {
		return err
	}
	m.elevatorJoint = elevJoint

	// 4. Bungee Pendulum: spring DistanceJoint + cone-limited SphericalJoint + soft WeldJoint crystal tail.
	cdef := box3d.DefaultBodyDef()
	cdef.Type = box3d.DynamicBody
	cdef.Position = box3d.Pos{X: 2.3, Y: 0, Z: 8.2}
	cdef.LinearVelocity = box3d.Vec3{X: 2.6}
	collar, err := w.CreateBody(cdef)
	if err != nil {
		return err
	}
	csDef := box3d.DefaultShapeDef()
	csDef.Density = 95
	if _, err := collar.CreateSphereShape(csDef, box3d.Sphere{Radius: 0.32}); err != nil {
		return err
	}

	djd := box3d.DefaultDistanceJointDef()
	djd.Base.BodyA = chamber
	djd.Base.BodyB = collar
	djd.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{X: 2.3, Y: 0, Z: 10.5}, Q: box3d.IdentityQuat()}
	djd.Base.LocalFrameB = box3d.IdentityLocalTransform()
	djd.Length = 2.1
	djd.EnableSpring = true
	djd.Hertz = 2.1
	djd.DampingRatio = 0.22
	djd.EnableLimit = true
	djd.MinLength = 1.1
	djd.MaxLength = 3.4
	if _, err := w.CreateDistanceJoint(djd); err != nil {
		return err
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{X: 2.3, Y: 0, Z: 6.9}
	bdef.LinearVelocity = box3d.Vec3{X: 3.4, Y: 0.7}
	bob, err := w.CreateBody(bdef)
	if err != nil {
		return err
	}
	if _, err := bob.CreateCapsuleShape(csDef, box3d.NewCapsuleZ(0.36, 0.24)); err != nil {
		return err
	}

	sjd := box3d.DefaultSphericalJointDef()
	sjd.Base.BodyA = collar
	sjd.Base.BodyB = bob
	sjd.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{Z: -0.45}, Q: box3d.IdentityQuat()}
	sjd.Base.LocalFrameB = box3d.LocalTransform{P: box3d.Vec3{Z: 0.85}, Q: box3d.IdentityQuat()}
	sjd.EnableConeLimit = true
	sjd.ConeAngle = 0.42 * math.Pi
	if _, err := w.CreateSphericalJoint(sjd); err != nil {
		return err
	}

	tdef := box3d.DefaultBodyDef()
	tdef.Type = box3d.DynamicBody
	tdef.Position = box3d.Pos{X: 2.3, Y: 0, Z: 5.75}
	tail, err := w.CreateBody(tdef)
	if err != nil {
		return err
	}
	if _, err := tail.CreateTransformedHullShape(csDef, hull, box3d.Vec3{}, box3d.IdentityQuat(), box3d.Vec3{X: 0.65, Y: 0.65, Z: 0.65}); err != nil {
		return err
	}
	wjd := box3d.DefaultWeldJointDef()
	wjd.Base.BodyA = bob
	wjd.Base.BodyB = tail
	wjd.Base.LocalFrameA = box3d.LocalTransform{P: box3d.Vec3{Z: -0.60}, Q: box3d.IdentityQuat()}
	wjd.Base.LocalFrameB = box3d.LocalTransform{P: box3d.Vec3{Z: 0.55}, Q: box3d.IdentityQuat()}
	wjd.LinearHertz = 8.0
	wjd.AngularHertz = 6.0
	wjd.LinearDampingRatio = 0.7
	wjd.AngularDampingRatio = 0.7
	if _, err := w.CreateWeldJoint(wjd); err != nil {
		return err
	}

	// Drop a few initial spheres onto the elevator & bridge.
	for i := range 5 {
		_ = m.spawnBodyAt(kindSphere, box3d.Pos{
			X: box3d.PosScalar(-4.2 + float32(i)*2.3),
			Y: 0,
			Z: box3d.PosScalar(5.8 + float32(i%2)*1.2),
		}, 120)
	}
	m.status = "Joints Lab · space drops heavy anvil (snaps bridge ForceThreshold!) · m reverse motor"
	return nil
}

func (m *model) stepJointsLab(nextT float64) {
	if !m.elevatorJoint.IsZero() && m.elevatorJoint.IsValid() {
		target := float32(2.8 + 2.65*math.Sin(0.95*nextT*float64(m.motorDir)))
		_ = m.elevatorJoint.PrismaticSetTargetTranslation(target)
		_ = m.elevatorJoint.WakeBodies()
	}
}

func (m *model) postStepJointsLab() {
	evs, err := m.world.JointEvents()
	if err != nil || len(evs.Events) == 0 {
		return
	}
	for _, ev := range evs.Events {
		if !ev.Joint.IsValid() {
			continue
		}
		cf, _ := ev.Joint.ConstraintForce()
		label := "joint"
		if s, ok := ev.UserData.(string); ok && s != "" {
			label = s
		}
		_ = ev.Joint.Destroy(true)
		m.bridgeSnapped = true
		m.status = fmt.Sprintf("SNAP! %s exceeded ForceThreshold (|F|=%.0f N) · press x to rebuild", label, cf.Length())
	}
}

func (m *model) dropJointsAnvil() {
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{X: -2.0, Y: 0, Z: 9.6}
	bdef.LinearVelocity = box3d.Vec3{Z: -4.5}
	body, err := m.world.CreateBody(bdef)
	if err != nil {
		return
	}
	sdef := box3d.DefaultShapeDef()
	sdef.Density = 1200.0
	sdef.Friction = 0.6
	sdef.Restitution = 0.15
	r := float32(0.64)
	if _, err := body.CreateSphereShape(sdef, box3d.Sphere{Radius: r}); err != nil {
		_ = body.Destroy()
		return
	}
	m.pushTrackedItem(dynItem{body: body, kind: kindSphere, ext: box3d.Vec3{X: r}})
	m.status = "dropped heavy iron anvil onto suspension bridge"
}

func (m *model) toggleJointsMotors() {
	m.motorDir = -m.motorDir
	if !m.rotorJoint.IsZero() && m.rotorJoint.IsValid() {
		_ = m.rotorJoint.RevoluteSetMotorSpeed(2.4 * m.motorDir)
		_ = m.rotorJoint.WakeBodies()
	}
	m.status = fmt.Sprintf("reversed Revolute/Prismatic drive direction (%+.1fx)", m.motorDir)
}

// ---------------------------------------------------------------------------
// Scene 3: Off-Road Rover (WheelJoint + HeightField + Serialized Compound)
// ---------------------------------------------------------------------------

func (m *model) initOffRoadRover() error {
	w, err := m.newSceneWorld()
	if err != nil {
		return err
	}
	m.world = w

	rock, err := box3d.NewRockHull(0.46)
	if err != nil {
		return err
	}
	m.rockHull = rock

	// 1. Sculpted HeightField terrain rotated +90 deg around X into Z-up world.
	const cols = 37
	const rows = 5
	hfDef := box3d.DefaultHeightFieldDef()
	hfDef.CountX = cols
	hfDef.CountZ = rows
	hfDef.Scale = box3d.Vec3{X: 18.4 / float32(cols-1), Y: 1.0, Z: 4.0 / float32(rows-1)}
	hfDef.Heights = make([]float32, rows*cols)
	for r := range rows {
		for c := range cols {
			x := -9.2 + 18.4*float32(c)/float32(cols-1)
			// Flat turnaround zones at ends, rolling hills + center tabletop ramp in middle.
			edgeFade := float32(1.0)
			if ax := float32(math.Abs(float64(x))); ax > 6.2 {
				edgeFade = max(0, 1.0-(ax-6.2)/2.6)
			}
			hill := 0.55 * float32(math.Sin(float64(x)*0.82)) * edgeFade
			ramp := 0.95 * float32(math.Exp(-float64((x-0.6)*(x-0.6))/3.4))
			hfDef.Heights[r*cols+c] = 0.85 + hill + ramp
		}
	}
	hf, err := box3d.NewHeightField(hfDef)
	if err != nil {
		return err
	}
	m.terrainHF = hf

	// Static terrain body positioned so local X in [0, 18.4] -> world [-9.2, 9.2],
	// local Z in [0, 4.0] -> world Y in [+2.0, -2.0], and local +Y -> world +Z!
	tbd := box3d.DefaultBodyDef()
	tbd.Type = box3d.StaticBody
	tbd.Position = box3d.Pos{X: -9.2, Y: 2.0, Z: 0.15}
	tbd.Rotation = axisQuat(box3d.Vec3{X: 1}, float32(0.5*math.Pi))
	terrainBody, err := w.CreateBody(tbd)
	if err != nil {
		return err
	}
	tsDef := box3d.DefaultShapeDef()
	tsDef.Friction = 1.05
	tsDef.Restitution = 0.1
	if _, err := terrainBody.CreateHeightFieldShape(tsDef, hf); err != nil {
		return err
	}

	// Outer containment chamber + zero-friction glass guide walls.
	stDef := box3d.DefaultBodyDef()
	stDef.Type = box3d.StaticBody
	chamber, err := w.CreateBody(stDef)
	if err != nil {
		return err
	}
	if err := addContainmentWalls(chamber, true, 0.0); err != nil {
		return err
	}

	// 2. Static Compound overhead arch + speed-bumpers, round-tripped via Compound.Bytes()!
	// NewCylinderHull extends along local +Y; rotate +90 deg around X so pillars stand vertically along +Z.
	pillarHull, err := box3d.NewCylinderHull(4.2, 0.22, 0.0, 10)
	if err != nil {
		return err
	}
	defer func() { _ = pillarHull.Destroy() }()
	qPillarZUp := axisQuat(box3d.Vec3{X: 1}, float32(0.5*math.Pi))

	matArch := box3d.DefaultSurfaceMaterial()
	matArch.Friction = 0.9
	matArch.UserMaterialID = 77

	rawComp, err := box3d.NewCompound(box3d.CompoundDef{
		Hulls: []box3d.CompoundHullDef{
			{Hull: pillarHull, Transform: box3d.LocalTransform{P: box3d.Vec3{X: 0.6, Y: -1.45, Z: 2.0}, Q: qPillarZUp}, Material: matArch},
			{Hull: pillarHull, Transform: box3d.LocalTransform{P: box3d.Vec3{X: 0.6, Y: 1.45, Z: 2.0}, Q: qPillarZUp}, Material: matArch},
		},
		Capsules: []box3d.CompoundCapsuleDef{
			{Capsule: box3d.Capsule{Center1: box3d.Vec3{X: -0.7, Y: -1.35, Z: 6.2}, Center2: box3d.Vec3{X: 1.9, Y: -1.35, Z: 6.2}, Radius: 0.22}, Material: matArch},
			{Capsule: box3d.Capsule{Center1: box3d.Vec3{X: -0.7, Y: 1.35, Z: 6.2}, Center2: box3d.Vec3{X: 1.9, Y: 1.35, Z: 6.2}, Radius: 0.22}, Material: matArch},
			{Capsule: box3d.Capsule{Center1: box3d.Vec3{X: 0.6, Y: -1.35, Z: 6.3}, Center2: box3d.Vec3{X: 0.6, Y: 1.35, Z: 6.3}, Radius: 0.24}, Material: matArch},
		},
		Spheres: []box3d.CompoundSphereDef{
			{Sphere: box3d.Sphere{Center: box3d.Vec3{X: -3.2, Y: 0, Z: 0.55}, Radius: 0.36}, Material: matArch},
			{Sphere: box3d.Sphere{Center: box3d.Vec3{X: 4.6, Y: 0, Z: 0.65}, Radius: 0.36}, Material: matArch},
		},
	})
	if err != nil {
		return err
	}
	compBytes, err := rawComp.Bytes()
	_ = rawComp.Destroy()
	if err != nil {
		return err
	}
	loadedComp, err := box3d.LoadCompoundFromBytes(compBytes)
	if err != nil {
		return err
	}
	m.archCompound = loadedComp
	m.compoundWireCache = buildCompoundWireCache(loadedComp)
	if _, err := chamber.CreateBakedCompoundShape(box3d.DefaultShapeDef(), loadedComp); err != nil {
		return err
	}

	// 3. 3D Off-Road Rover Chassis + Front/Rear WheelJoint suspension & spin drive.
	cbd := box3d.DefaultBodyDef()
	cbd.Type = box3d.DynamicBody
	cbd.Position = box3d.Pos{X: -6.2, Y: 0, Z: 3.1}
	cbd.LinearDamping = 0.08
	cbd.AngularDamping = 0.25
	chassis, err := w.CreateBody(cbd)
	if err != nil {
		return err
	}
	csDef := box3d.DefaultShapeDef()
	csDef.Density = 135
	csDef.Friction = 0.45
	if _, err := chassis.CreateBoxShape(csDef, box3d.NewBox(1.38, 0.72, 0.28)); err != nil {
		return err
	}
	if _, err := chassis.CreateBoxShape(csDef, box3d.Box{
		Center:      box3d.Vec3{X: -0.18, Y: 0, Z: 0.44},
		HalfExtents: box3d.Vec3{X: 0.72, Y: 0.64, Z: 0.24},
		Rotation:    box3d.IdentityQuat(),
	}); err != nil {
		return err
	}
	m.roverChassis = chassis

	// WheelJoint frame: local X = world +Z (vertical suspension), local Y = world +X (forward), local Z = world +Y (spin axle).
	qWheel := box3d.QuatFromMatrix(box3d.Matrix3{
		CX: box3d.Vec3{Z: 1},
		CY: box3d.Vec3{X: 1},
		CZ: box3d.Vec3{Y: 1},
	})

	m.roverAuto = true
	m.roverThrottle = 1.0
	wheelOffsets := [2]float32{-0.96, 0.96}
	for i, ox := range wheelOffsets {
		wbd := box3d.DefaultBodyDef()
		wbd.Type = box3d.DynamicBody
		wbd.Position = box3d.Pos{X: box3d.PosScalar(-6.2 + ox), Y: 0, Z: 2.38}
		wbd.AngularDamping = 0.05
		wheel, err := w.CreateBody(wbd)
		if err != nil {
			return err
		}
		wsDef := box3d.DefaultShapeDef()
		wsDef.Density = 150
		wsDef.Friction = 1.45
		wsDef.Restitution = 0.12
		if _, err := wheel.CreateSphereShape(wsDef, box3d.Sphere{Radius: 0.56}); err != nil {
			return err
		}
		m.roverWheels[i] = wheel

		wjd := box3d.DefaultWheelJointDef()
		wjd.Base.BodyA = chassis
		wjd.Base.BodyB = wheel
		wjd.Base.LocalFrameA = box3d.LocalTransform{
			P: box3d.Vec3{X: ox, Y: 0, Z: -0.72},
			Q: qWheel,
		}
		wjd.Base.LocalFrameB = box3d.LocalTransform{Q: qWheel}
		wjd.EnableSuspensionSpring = true
		wjd.SuspensionHertz = 4.8
		wjd.SuspensionDampingRatio = 0.72
		wjd.EnableSuspensionLimit = true
		wjd.LowerSuspensionLimit = -0.45
		wjd.UpperSuspensionLimit = 0.42
		wjd.EnableSpinMotor = true
		// Box3D v0.1.0 warm-started the spin impulse twice, doubling the effective drive torque; 720 keeps the same drive.
		wjd.MaxSpinTorque = 720.0
		wjd.SpinSpeed = 13.5 * m.roverThrottle
		wj, err := w.CreateWheelJoint(wjd)
		if err != nil {
			return err
		}
		m.roverWheelJoints[i] = wj
	}

	// Scatter 3 lightweight procedural rocks on the course.
	for i := range 3 {
		_ = m.dropRoverRockAt(box3d.Pos{X: box3d.PosScalar(-1.8 + float32(i)*3.1), Y: 0, Z: 5.4})
	}

	m.status = "Off-Road Rover · ←/→ (or j/k) drive · space hydraulic jump · r drop rock · m auto-cruise"
	return nil
}

func (m *model) stepOffRoadRover() {
	if m.roverChassis.IsZero() || !m.roverChassis.IsValid() {
		return
	}
	xf, err := m.roverChassis.Transform()
	if err != nil {
		return
	}
	if m.roverAuto {
		if xf.P.X > 6.3 && m.roverThrottle > 0 {
			m.roverThrottle = -1.0
		} else if xf.P.X < -6.3 && m.roverThrottle < 0 {
			m.roverThrottle = 1.0
		}
	}
	// Self-right gently if rover pitches past 95 degrees.
	up := xf.Q.RotateVector(box3d.Vec3{Z: 1})
	if up.Z < 0.05 {
		_ = m.roverChassis.ApplyTorque(box3d.Vec3{Y: -up.X * 420.0}, true)
	}
	targetSpin := 13.5 * m.roverThrottle
	for _, wj := range m.roverWheelJoints {
		if !wj.IsZero() && wj.IsValid() {
			_ = wj.WheelSetSpinMotorSpeed(targetSpin)
			_ = wj.WheelEnableSpinMotor(m.roverThrottle != 0)
			if m.roverThrottle != 0 {
				_ = wj.WakeBodies()
			}
		}
	}
}

func (m *model) driveRover(dir float32) {
	m.roverAuto = false
	m.roverThrottle = dir
	m.stepOffRoadRover()
	switch {
	case dir > 0:
		m.status = "rover manual drive: forward (+X)"
	case dir < 0:
		m.status = "rover manual drive: reverse (-X)"
	default:
		m.status = "rover neutral coasting"
	}
}

func (m *model) roverJump() {
	if m.roverChassis.IsZero() || !m.roverChassis.IsValid() {
		return
	}
	mass, _ := m.roverChassis.Mass()
	if mass <= 0 {
		mass = 120
	}
	_ = m.roverChassis.ApplyLinearImpulseToCenter(box3d.Vec3{
		X: m.roverThrottle * mass * 1.8,
		Z: mass * 5.6,
	}, true)
	m.status = "hydraulic suspension hop!"
}

func (m *model) dropRoverRockAt(pos box3d.Pos) error {
	if m.rockHull.IsZero() || !m.rockHull.IsValid() {
		return nil
	}
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = pos
	bdef.LinearDamping = 0.1
	bdef.AngularDamping = 0.15
	body, err := m.world.CreateBody(bdef)
	if err != nil {
		return err
	}
	sdef := box3d.DefaultShapeDef()
	sdef.Density = 65
	sdef.Friction = 0.8
	sdef.Restitution = 0.25
	scale := float32(0.85 + 0.35*m.nextRand())
	ext := box3d.Vec3{X: scale, Y: scale, Z: scale}
	if _, err := body.CreateTransformedHullShape(sdef, m.rockHull, box3d.Vec3{}, box3d.IdentityQuat(), ext); err != nil {
		_ = body.Destroy()
		return err
	}
	m.pushTrackedItem(dynItem{body: body, kind: kindHull, ext: ext})
	return nil
}

// ---------------------------------------------------------------------------
// Scene 4: Character Mover Arena (CastMover + CollideMover + SolvePlanes)
// ---------------------------------------------------------------------------

func (m *model) initMoverArena() error {
	w, err := m.newSceneWorld()
	if err != nil {
		return err
	}
	m.world = w

	hull, err := box3d.NewHull(crystalVerts, 0)
	if err != nil {
		return err
	}
	m.crystalHull = hull

	stDef := box3d.DefaultBodyDef()
	stDef.Type = box3d.StaticBody
	chamber, err := w.CreateBody(stDef)
	if err != nil {
		return err
	}
	if err := addContainmentWalls(chamber, true, 0.05); err != nil {
		return err
	}

	sdef := box3d.DefaultShapeDef()
	sdef.Friction = 0.7
	sdef.Restitution = 0.1

	// Left 22 deg slope + upper west ledge, right 4-step staircase + east goal terrace, and low ceiling arch.
	arenaGeom := []box3d.Box{
		// West ledge & ramp
		{Center: box3d.Vec3{X: -8.0, Y: 0, Z: 1.15}, HalfExtents: box3d.Vec3{X: 1.2, Y: 1.4, Z: 1.15}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: -4.95, Y: 0, Z: 1.12}, HalfExtents: box3d.Vec3{X: 2.15, Y: 1.4, Z: 0.16}, Rotation: axisQuat(box3d.Vec3{Y: 1}, 0.42)},
		// East 4-step staircase (0.42 m risers — climbed via CastMover + step-up!)
		{Center: box3d.Vec3{X: 3.2, Y: 0, Z: 0.21}, HalfExtents: box3d.Vec3{X: 0.45, Y: 1.4, Z: 0.21}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 4.1, Y: 0, Z: 0.42}, HalfExtents: box3d.Vec3{X: 0.45, Y: 1.4, Z: 0.42}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 5.0, Y: 0, Z: 0.63}, HalfExtents: box3d.Vec3{X: 0.45, Y: 1.4, Z: 0.63}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 5.9, Y: 0, Z: 0.84}, HalfExtents: box3d.Vec3{X: 0.45, Y: 1.4, Z: 0.84}, Rotation: box3d.IdentityQuat()},
		// East goal terrace
		{Center: box3d.Vec3{X: 7.75, Y: 0, Z: 0.95}, HalfExtents: box3d.Vec3{X: 1.45, Y: 1.4, Z: 0.95}, Rotation: box3d.IdentityQuat()},
	}
	for _, ab := range arenaGeom {
		if _, err := chamber.CreateBoxShape(sdef, ab); err != nil {
			return err
		}
	}

	// Moving horizontal kinematic bridge platform at Z = 2.55.
	pdef := box3d.DefaultBodyDef()
	pdef.Type = box3d.KinematicBody
	pdef.Position = box3d.Pos{X: -0.5, Y: 0, Z: 2.55}
	bridge, err := w.CreateBody(pdef)
	if err != nil {
		return err
	}
	m.paddle = bridge
	m.paddleHalf = box3d.Vec3{X: 1.55, Y: 1.3, Z: 0.16}
	if _, err := bridge.CreateBoxShape(sdef, box3d.NewBox(m.paddleHalf.X, m.paddleHalf.Y, m.paddleHalf.Z)); err != nil {
		return err
	}

	// Pushable dynamic crates on floor and terrace.
	crateSpots := []box3d.Pos{
		{X: -0.2, Y: 0, Z: 0.75},
		{X: 1.5, Y: 0, Z: 0.75},
		{X: 7.6, Y: 0, Z: 2.5},
		{X: -7.8, Y: 0, Z: 2.9},
	}
	for _, sp := range crateSpots {
		_ = m.spawnBodyAt(kindBox, sp, 18)
	}

	m.moverPos = box3d.Pos{X: -2.6, Y: 0, Z: 0.22}
	m.moverVel = box3d.Vec3{}
	m.moverInputX = 1.0
	m.moverAuto = true
	m.moverGrounded = false
	m.moverGoalOverlap = 0
	m.status = "Character Mover · ←/→ (or j/k) run · space jump · CastMover + SolvePlanes + ClipVector"
	return nil
}

func (m *model) stepMoverArena(nextT float64) {
	// Advance moving kinematic bridge.
	if !m.paddle.IsZero() && m.paddle.IsValid() {
		bx := float32(-0.4 + 2.4*math.Sin(0.9*nextT))
		_ = m.paddle.SetTargetTransform(box3d.Transform{
			P: box3d.Pos{X: box3d.PosScalar(bx), Y: 0, Z: 2.55},
			Q: box3d.IdentityQuat(),
		}, simDT, true)
	}

	mover := moverCapsuleGeom()
	if m.moverAuto {
		if m.moverPos.X > 8.1 && m.moverInputX > 0 {
			m.moverInputX = -1.0
		} else if m.moverPos.X < -8.1 && m.moverInputX < 0 {
			m.moverInputX = 1.0
		}
		// Opportunistic jump onto elevated bridge when passing beneath west/center ledges.
		if m.moverGrounded && math.Abs(float64(m.moverPos.X)-(-6.6)) < 0.25 && m.moverPos.Z > 2.0 {
			m.moverVel.Z = 7.4
			m.moverGrounded = false
		}
	}

	const runSpeed = float32(4.6)
	const accel = float32(26.0)
	targetVX := m.moverInputX * runSpeed
	dv := targetVX - m.moverVel.X
	maxDV := accel * simDT
	if dv > maxDV {
		dv = maxDV
	} else if dv < -maxDV {
		dv = -maxDV
	}
	m.moverVel.X += dv
	m.moverVel.Z += gravityPresets[m.gravIdx].g.Z * 1.8 * simDT

	// 1. Gather origin-relative collision planes via AppendCollideMover.
	qfCollide := box3d.DefaultQueryFilter()
	qfCollide.ID = 401
	qfCollide.Name = "collide_mover"
	planes, err := m.world.AppendCollideMover(m.moverPlanes[:0], m.moverPos, mover, qfCollide)
	if err == nil {
		m.moverPlanes = planes
	} else {
		m.moverPlanes = m.moverPlanes[:0]
	}

	m.solvePlanes = m.solvePlanes[:0]
	grounded := false
	var supportVelX float32
	for _, bp := range m.moverPlanes {
		n := bp.Result.Plane.Normal
		body, _ := bp.Shape.Body()
		if n.Z > 0.55 && bp.Result.Plane.Offset <= 0.05 {
			grounded = true
			if body.IsValid() {
				if bt, err := body.Type(); err == nil && bt == box3d.KinematicBody {
					if lv, err := body.LinearVelocity(); err == nil {
						supportVelX = lv.X
					}
				}
			}
		}
		// Push dynamic crates touched horizontally by the mover!
		clipVel := true
		if body.IsValid() && math.Abs(float64(n.X)) > 0.45 {
			if bt, err := body.Type(); err == nil && bt == box3d.DynamicBody {
				mass, _ := body.Mass()
				if mass <= 0 {
					mass = 15
				}
				_ = body.ApplyLinearImpulseToCenter(box3d.Vec3{X: -n.X * mass * 2.6, Z: mass * 0.35}, true)
				clipVel = false
			}
		}
		m.solvePlanes = append(m.solvePlanes, box3d.CollisionPlane{
			Plane:        bp.Result.Plane,
			PushLimit:    math.MaxFloat32,
			ClipVelocity: clipVel,
		})
	}
	m.moverGrounded = grounded

	// 2. Solve collision planes for target frame displacement + continuous CastMover sweep.
	targetDelta := box3d.Vec3{
		X: (m.moverVel.X + supportVelX) * simDT,
		Y: -float32(m.moverPos.Y) * 0.25, // keep centered in Y=0 plane
		Z: m.moverVel.Z * simDT,
	}
	solvedDelta := targetDelta
	if len(m.solvePlanes) > 0 {
		if res, err := box3d.SolvePlanes(targetDelta, m.solvePlanes); err == nil {
			solvedDelta = res.Delta
		}
		if clipped, err := box3d.ClipVector(m.moverVel, m.solvePlanes); err == nil {
			m.moverVel = clipped
		}
	}

	qfCast := box3d.DefaultQueryFilter()
	qfCast.ID = 402
	qfCast.Name = "cast_mover"
	frac, err := m.world.CastMover(m.moverPos, mover, solvedDelta, qfCast, nil)
	if err != nil {
		frac = 1.0
	}
	move := solvedDelta.Scale(frac)

	// Staircase auto-step-up (0.48 m) when horizontally blocked while grounded.
	if grounded && frac < 0.45 && math.Abs(float64(targetDelta.X)) > 1e-4 {
		upPos := box3d.Pos{X: m.moverPos.X, Y: m.moverPos.Y, Z: m.moverPos.Z + 0.48}
		if upFrac, err := m.world.CastMover(m.moverPos, mover, box3d.Vec3{Z: 0.48}, qfCast, nil); err == nil && upFrac > 0.95 {
			fwd := box3d.Vec3{X: targetDelta.X, Y: targetDelta.Y}
			if fwdFrac, err := m.world.CastMover(upPos, mover, fwd, qfCast, nil); err == nil && fwdFrac > 0.5 {
				steppedPos := box3d.Pos{
					X: upPos.X + box3d.PosScalar(fwd.X*fwdFrac),
					Y: upPos.Y + box3d.PosScalar(fwd.Y*fwdFrac),
					Z: upPos.Z,
				}
				downFrac, _ := m.world.CastMover(steppedPos, mover, box3d.Vec3{Z: -0.50}, qfCast, nil)
				m.moverPos = box3d.Pos{
					X: steppedPos.X,
					Y: steppedPos.Y,
					Z: steppedPos.Z - box3d.PosScalar(0.50*downFrac),
				}
				move = box3d.Vec3{}
			}
		}
	}

	m.moverPos = box3d.Pos{
		X: m.moverPos.X + box3d.PosScalar(move.X),
		Y: m.moverPos.Y + box3d.PosScalar(move.Y),
		Z: m.moverPos.Z + box3d.PosScalar(move.Z),
	}

	// 3. East terrace goal zone OverlapAABB + downward CastShape ground probe.
	goalAABB := box3d.AABB{
		LowerBound: box3d.Vec3{X: 6.5, Y: -1.4, Z: 1.9},
		UpperBound: box3d.Vec3{X: 9.0, Y: 1.4, Z: 3.9},
	}
	qfGoal := box3d.DefaultQueryFilter()
	qfGoal.ID = 403
	qfGoal.Name = "goal_zone"
	ovShapes, _, _ := m.world.AppendOverlapAABB(nil, goalAABB, qfGoal)
	m.moverGoalOverlap = len(ovShapes)
	if m.moverPos.X >= 6.5 && m.moverPos.X <= 9.0 && m.moverPos.Z >= 1.75 {
		m.moverGoalOverlap++
	}
}

func (m *model) steerMover(dir float32) {
	m.moverAuto = false
	m.moverInputX = dir
	switch {
	case dir > 0:
		m.status = "mover running right (+X)"
	case dir < 0:
		m.status = "mover running left (-X)"
	default:
		m.status = "mover idle"
	}
}

func (m *model) jumpMover() {
	if m.moverGrounded || m.moverPos.Z < 0.4 {
		m.moverVel.Z = 8.2
		m.moverGrounded = false
		m.status = "mover jump!"
	} else {
		m.moverVel.Z = max(m.moverVel.Z, 4.8)
		m.status = "mover air-boost!"
	}
}

func (m *model) renderMoverOverlays() {
	// Draw character mover capsule in bright lime/mint + active CollisionPlane normals!
	mover := moverCapsuleGeom()
	p1 := m.moverPos.Vec3().Add(mover.Center1)
	p2 := m.moverPos.Vec3().Add(mover.Center2)
	m.drawSegmentCapsulePacked(p1, p2, mover.Radius, packColor(15, 0x7CFF9B))

	// Draw velocity vector & active collision plane normals from CollideMover.
	center := p1.Add(p2).Scale(0.5)
	m.drawLine3DPacked(center, center.Add(m.moverVel.Scale(0.16)), packColor(16, 0xFFE066))
	for _, bp := range m.moverPlanes {
		pt := bp.Result.Point
		nEnd := pt.Add(bp.Result.Plane.Normal.Scale(0.75))
		m.drawLine3DPacked(pt, nEnd, packColor(17, 0xFFFFFF))
	}

	// Draw East terrace OverlapAABB sensor beacon frame.
	goalCol := uint32(0x55AAFF)
	if m.moverGoalOverlap > 0 {
		goalCol = 0x55FF88
	}
	m.drawAABBPacked(box3d.AABB{
		LowerBound: box3d.Vec3{X: 6.6, Y: -0.9, Z: 1.92},
		UpperBound: box3d.Vec3{X: 8.9, Y: 0.9, Z: 3.7},
	}, packColor(9, goalCol))
}

// Command sandbox runs an interactive multi-scene 3D Box3D rigid-body physics
// suite in Bubble Tea (natively in the terminal or in the browser via Booba +
// WASM) using a high-resolution Unicode Braille subpixel canvas.
package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	booba "nimbleterminal.dev/booba"
	"nimbleterminal.dev/booba/actions/bubblehelp"
	box3d "nimbleterminal.dev/box3d-go"
)

const (
	simDT       = 1.0 / 60.0
	simSubsteps = 4
	maxBodies   = 56
	viewMinX    = -9.4
	viewMaxX    = 9.4
	viewMinZ    = -0.2
	viewMaxZ    = 11.2
)

type shapeKind uint8

const (
	kindStatic    shapeKind = 1
	kindKinematic shapeKind = 2
	kindBox       shapeKind = 3
	kindSphere    shapeKind = 4
	kindCapsule   shapeKind = 5
	kindHull      shapeKind = 6
	kindLaser     shapeKind = 7
	kindNormal    shapeKind = 8
	kindJoint     shapeKind = 9
	kindAccent    shapeKind = 10
)

var paletteANSI = [...]string{
	0:             "\x1b[0m",
	kindStatic:    "\x1b[38;2;115;147;158m", // slate
	kindKinematic: "\x1b[38;2;232;213;116m", // gold paddle
	kindBox:       "\x1b[38;2;245;169;98m",  // warm amber
	kindSphere:    "\x1b[38;2;107;213;225m", // cyan
	kindCapsule:   "\x1b[38;2;155;229;170m", // mint
	kindHull:      "\x1b[38;2;242;125;155m", // coral crystal
	kindLaser:     "\x1b[38;2;185;248;112m", // lime laser
	kindNormal:    "\x1b[38;2;255;255;255m", // white hit normal
	kindJoint:     "\x1b[38;2;126;184;255m", // sky joint accent
	kindAccent:    "\x1b[38;2;255;140;102m", // tangerine accent
}

type gravityPreset struct {
	name string
	g    box3d.Vec3
}

var gravityPresets = []gravityPreset{
	{name: "Earth -9.81", g: box3d.Vec3{Z: -9.81}},
	{name: "Moon -1.62", g: box3d.Vec3{Z: -1.62}},
	{name: "Tilt Right", g: box3d.Vec3{X: 3.6, Z: -8.8}},
	{name: "Tilt Left", g: box3d.Vec3{X: -3.6, Z: -8.8}},
	{name: "Zero-G", g: box3d.Vec3{}},
}

type dynItem struct {
	body box3d.Body
	kind shapeKind
	ext  box3d.Vec3 // half-extents (box/hull) or (radius, halfSeg, 0)
}

type tickMsg time.Time

func nextTick() tea.Cmd {
	return tea.Tick(time.Second/60, func(t time.Time) tea.Msg { return tickMsg(t) })
}

type shelfSpec struct {
	center box3d.Pos
	half   box3d.Vec3
	angleY float32
}

type model struct {
	width  int
	height int

	scene        sceneID
	debugOverlay debugOverlayMode

	world             box3d.World
	bowlMesh          box3d.Mesh
	crystalHull       box3d.Hull
	rockHull          box3d.Hull
	terrainHF         box3d.HeightField
	archCompound      box3d.Compound
	compoundWireCache []debugChildWire

	paddle     box3d.Body
	paddleHalf box3d.Vec3
	shelves    []shelfSpec

	// Scene 2: Joints Lab
	rotorJoint      box3d.Joint
	elevatorJoint   box3d.Joint
	bridgeFuseJoint box3d.Joint
	motorDir        float32
	bridgeSnapped   bool

	// Scene 3: Off-Road Rover
	roverChassis     box3d.Body
	roverWheels      [2]box3d.Body
	roverWheelJoints [2]box3d.Joint
	roverThrottle    float32
	roverAuto        bool

	// Scene 4: Character Mover Arena
	moverPos         box3d.Pos
	moverVel         box3d.Vec3
	moverInputX      float32
	moverAuto        bool
	moverGrounded    bool
	moverGoalOverlap int
	moverPlanes      []box3d.BodyPlaneResult
	solvePlanes      []box3d.CollisionPlane

	// Live 'B3RC' Recording & RecPlayer state
	rec             box3d.Recording
	recordingActive bool
	recFrames       int
	player          box3d.RecPlayer
	replayActive    bool
	replayPlaying   bool
	replayValidated bool
	replayBytes     int

	items     []dynItem
	handleBuf []box3d.Body
	xfBuf     []box3d.Transform
	spawnSeq  uint32

	paused     bool
	laserOn    bool
	gravIdx    int
	simTime    float64
	stepCount  uint64
	lastStepUS int64
	awakeCount int
	counters   box3d.Counters
	rayOrigin  box3d.Pos
	rayEnd     box3d.Pos
	rayResult  box3d.RayResult
	status     string

	// Braille framebuffer reused across frames.
	cellCols int
	cellRows int
	dots     []uint8
	colors   []uint32 // packed (priority << 24) | 0xRRGGBB
}

var crystalVerts = []box3d.Vec3{
	{X: 0.62, Y: 0, Z: 0},
	{X: -0.62, Y: 0, Z: 0},
	{X: 0, Y: 0.56, Z: 0},
	{X: 0, Y: -0.56, Z: 0},
	{X: 0, Y: 0, Z: 0.78},
	{X: 0, Y: 0, Z: -0.78},
}

var crystalEdges = [][2]int{
	{4, 0}, {4, 1}, {4, 2}, {4, 3},
	{5, 0}, {5, 1}, {5, 2}, {5, 3},
	{0, 2}, {2, 1}, {1, 3}, {3, 0},
}

var boxCorners = [8]box3d.Vec3{
	{X: -1, Y: -1, Z: -1}, {X: 1, Y: -1, Z: -1}, {X: 1, Y: 1, Z: -1}, {X: -1, Y: 1, Z: -1},
	{X: -1, Y: -1, Z: 1}, {X: 1, Y: -1, Z: 1}, {X: 1, Y: 1, Z: 1}, {X: -1, Y: 1, Z: 1},
}

var boxEdges = [12][2]int{
	{0, 1}, {1, 2}, {2, 3}, {3, 0},
	{4, 5}, {5, 6}, {6, 7}, {7, 4},
	{0, 4}, {1, 5}, {2, 6}, {3, 7},
}

func newModel() (*model, error) {
	m := &model{
		width:   96,
		height:  28,
		scene:   sceneChamber,
		laserOn: true,
		status:  "ready · 1-4 scenes · space blast · d debug · v record/replay",
	}
	if err := m.resetWorld(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *model) closeWorld() {
	m.stopReplay()
	m.stopActiveRecording()

	if !m.world.IsZero() && m.world.IsValid() {
		_ = m.world.Destroy()
	}
	if !m.bowlMesh.IsZero() && m.bowlMesh.IsValid() {
		_ = m.bowlMesh.Destroy()
	}
	if !m.crystalHull.IsZero() && m.crystalHull.IsValid() {
		_ = m.crystalHull.Destroy()
	}
	if !m.rockHull.IsZero() && m.rockHull.IsValid() {
		_ = m.rockHull.Destroy()
	}
	if !m.terrainHF.IsZero() && m.terrainHF.IsValid() {
		_ = m.terrainHF.Destroy()
	}
	if !m.archCompound.IsZero() && m.archCompound.IsValid() {
		_ = m.archCompound.Destroy()
	}
	m.world = box3d.World{}
	m.bowlMesh = box3d.Mesh{}
	m.crystalHull = box3d.Hull{}
	m.rockHull = box3d.Hull{}
	m.terrainHF = box3d.HeightField{}
	m.archCompound = box3d.Compound{}
	m.compoundWireCache = nil

	m.paddle = box3d.Body{}
	m.shelves = nil
	m.rotorJoint = box3d.Joint{}
	m.elevatorJoint = box3d.Joint{}
	m.bridgeFuseJoint = box3d.Joint{}
	m.roverChassis = box3d.Body{}
	m.roverWheels = [2]box3d.Body{}
	m.roverWheelJoints = [2]box3d.Joint{}
	m.moverPlanes = m.moverPlanes[:0]
	m.solvePlanes = m.solvePlanes[:0]
	m.items = m.items[:0]
}

func (m *model) switchScene(next sceneID) error {
	if next < 0 {
		next = sceneCount - 1
	} else if next >= sceneCount {
		next = 0
	}
	m.scene = next
	m.paused = false
	return m.resetWorld()
}

func (m *model) resetWorld() error {
	m.closeWorld()
	m.simTime = 0
	m.stepCount = 0

	var err error
	switch m.scene {
	case sceneJointsLab:
		err = m.initJointsLab()
	case sceneOffRoadRover:
		err = m.initOffRoadRover()
	case sceneMoverArena:
		err = m.initMoverArena()
	default:
		err = m.initChamber()
	}
	if err != nil {
		return err
	}
	m.stepPhysics()
	return nil
}

func (m *model) initChamber() error {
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

	// Concave V-bowl static triangle mesh floor:
	// (-9.2, 2.5) -> (-4.4, 0.35) -> (4.4, 0.35) -> (9.2, 2.5), extruded across Y in [-2.4, 2.4].
	mdef := box3d.DefaultMeshDef()
	mdef.Vertices = []box3d.Vec3{
		{X: -9.2, Y: -2.4, Z: 2.5},
		{X: -4.4, Y: -2.4, Z: 0.35},
		{X: 4.4, Y: -2.4, Z: 0.35},
		{X: 9.2, Y: -2.4, Z: 2.5},
		{X: -9.2, Y: 2.4, Z: 2.5},
		{X: -4.4, Y: 2.4, Z: 0.35},
		{X: 4.4, Y: 2.4, Z: 0.35},
		{X: 9.2, Y: 2.4, Z: 2.5},
	}
	mdef.Indices = []uint32{
		0, 1, 5, 0, 5, 4,
		1, 2, 6, 1, 6, 5,
		2, 3, 7, 2, 7, 6,
	}
	mesh, err := box3d.NewMesh(mdef)
	if err != nil {
		return err
	}
	m.bowlMesh = mesh

	stDef := box3d.DefaultBodyDef()
	stDef.Type = box3d.StaticBody
	chamber, err := w.CreateBody(stDef)
	if err != nil {
		return err
	}
	sdef := box3d.DefaultShapeDef()
	sdef.Friction = 0.55
	sdef.Restitution = 0.25
	if _, err := chamber.CreateMeshShape(sdef, mesh, box3d.Vec3{X: 1, Y: 1, Z: 1}); err != nil {
		return err
	}

	// Containment walls (left, right, front/back glass planes, ceiling, safety sub-floor).
	walls := []box3d.Box{
		{Center: box3d.Vec3{X: -9.6, Y: 0, Z: 6.0}, HalfExtents: box3d.Vec3{X: 0.4, Y: 2.6, Z: 7.0}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 9.6, Y: 0, Z: 6.0}, HalfExtents: box3d.Vec3{X: 0.4, Y: 2.6, Z: 7.0}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 0, Y: -2.0, Z: 6.0}, HalfExtents: box3d.Vec3{X: 10.0, Y: 0.35, Z: 7.0}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 0, Y: 2.0, Z: 6.0}, HalfExtents: box3d.Vec3{X: 10.0, Y: 0.35, Z: 7.0}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 0, Y: 0, Z: 12.2}, HalfExtents: box3d.Vec3{X: 10.0, Y: 2.6, Z: 0.5}, Rotation: box3d.IdentityQuat()},
		{Center: box3d.Vec3{X: 0, Y: 0, Z: -0.6}, HalfExtents: box3d.Vec3{X: 10.0, Y: 2.6, Z: 0.5}, Rotation: box3d.IdentityQuat()},
	}
	for _, wb := range walls {
		if _, err := chamber.CreateBoxShape(sdef, wb); err != nil {
			return err
		}
	}

	// Angled static deflector shelves.
	m.shelves = []shelfSpec{
		{center: box3d.Pos{X: -4.3, Y: 0, Z: 5.5}, half: box3d.Vec3{X: 2.1, Y: 1.5, Z: 0.16}, angleY: 0.30},
		{center: box3d.Pos{X: 4.3, Y: 0, Z: 6.7}, half: box3d.Vec3{X: 2.1, Y: 1.5, Z: 0.16}, angleY: -0.30},
	}
	for _, sh := range m.shelves {
		q := axisQuat(box3d.Vec3{Y: 1}, sh.angleY)
		bx := box3d.Box{
			Center:      box3d.Vec3{X: float32(sh.center.X), Y: float32(sh.center.Y), Z: float32(sh.center.Z)},
			HalfExtents: sh.half,
			Rotation:    q,
		}
		if _, err := chamber.CreateBoxShape(sdef, bx); err != nil {
			return err
		}
	}

	// Oscillating kinematic paddle driven with SetTargetTransform.
	pdef := box3d.DefaultBodyDef()
	pdef.Type = box3d.KinematicBody
	pdef.Position = box3d.Pos{X: 0, Y: 0, Z: 2.55}
	paddle, err := w.CreateBody(pdef)
	if err != nil {
		return err
	}
	m.paddle = paddle
	m.paddleHalf = box3d.Vec3{X: 1.45, Y: 1.35, Z: 0.18}
	ps := box3d.DefaultShapeDef()
	ps.Friction = 0.7
	ps.Restitution = 0.35
	if _, err := paddle.CreateBoxShape(ps, box3d.NewBox(m.paddleHalf.X, m.paddleHalf.Y, m.paddleHalf.Z)); err != nil {
		return err
	}

	// Seed an initial mix of 16 rigid bodies across all 4 dynamic shape types.
	kinds := []shapeKind{kindBox, kindSphere, kindCapsule, kindHull}
	for i := range 16 {
		if err := m.spawnBody(kinds[i%len(kinds)]); err != nil {
			return err
		}
	}
	return nil
}

func (m *model) nextRand() float32 {
	m.spawnSeq = m.spawnSeq*1664525 + 1013904223
	return float32(m.spawnSeq&0xFFFF) / 65535.0
}

func (m *model) pushTrackedItem(it dynItem) {
	if len(m.items) >= maxBodies {
		oldest := m.items[0]
		_ = oldest.body.Destroy()
		copy(m.items, m.items[1:])
		m.items = m.items[:len(m.items)-1]
	}
	m.items = append(m.items, it)
}

func (m *model) spawnBody(kind shapeKind) error {
	rx := (m.nextRand()*2 - 1) * 6.2
	ry := (m.nextRand()*2 - 1) * 0.75
	rz := 8.6 + m.nextRand()*1.8
	return m.spawnBodyAt(kind, box3d.Pos{
		X: box3d.PosScalar(rx),
		Y: box3d.PosScalar(ry),
		Z: box3d.PosScalar(rz),
	}, 120.0)
}

func (m *model) spawnBodyAt(kind shapeKind, pos box3d.Pos, density float32) error {
	axis := normVec3(box3d.Vec3{
		X: m.nextRand()*2 - 1,
		Y: m.nextRand()*2 - 1,
		Z: m.nextRand()*2 - 1,
	})
	if axis.Length() < 0.5 {
		axis = normVec3(box3d.Vec3{X: 1, Y: 1, Z: 0})
	}
	angle := m.nextRand() * 2 * math.Pi

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = pos
	bdef.Rotation = axisQuat(axis, angle)
	bdef.LinearVelocity = box3d.Vec3{X: (m.nextRand()*2 - 1) * 2.2, Y: (m.nextRand()*2 - 1) * 0.8}
	bdef.AngularVelocity = box3d.Vec3{
		X: (m.nextRand()*2 - 1) * 3.5,
		Y: (m.nextRand()*2 - 1) * 3.5,
		Z: (m.nextRand()*2 - 1) * 3.5,
	}
	bdef.LinearDamping = 0.05
	bdef.AngularDamping = 0.08

	body, err := m.world.CreateBody(bdef)
	if err != nil {
		return err
	}

	sdef := box3d.DefaultShapeDef()
	sdef.Density = density
	sdef.Friction = 0.48
	sdef.Restitution = 0.34

	var ext box3d.Vec3
	switch kind {
	case kindBox:
		ext = box3d.Vec3{
			X: 0.38 + 0.18*m.nextRand(),
			Y: 0.38 + 0.16*m.nextRand(),
			Z: 0.36 + 0.18*m.nextRand(),
		}
		_, err = body.CreateBoxShape(sdef, box3d.NewBox(ext.X, ext.Y, ext.Z))
	case kindSphere:
		r := 0.38 + 0.20*m.nextRand()
		sdef.Restitution = 0.52
		ext = box3d.Vec3{X: r}
		_, err = body.CreateSphereShape(sdef, box3d.Sphere{Radius: r})
	case kindCapsule:
		r := 0.24 + 0.08*m.nextRand()
		halfSeg := 0.40 + 0.16*m.nextRand()
		ext = box3d.Vec3{X: r, Y: halfSeg}
		_, err = body.CreateCapsuleShape(sdef, box3d.NewCapsuleZ(halfSeg, r))
	case kindHull:
		hull := m.crystalHull
		if hull.IsZero() && !m.rockHull.IsZero() {
			hull = m.rockHull
		}
		if hull.IsZero() {
			_ = body.Destroy()
			return nil
		}
		scale := 0.72 + 0.34*m.nextRand()
		ext = box3d.Vec3{X: scale, Y: scale, Z: scale}
		_, err = body.CreateTransformedHullShape(sdef, hull, box3d.Vec3{}, box3d.IdentityQuat(), ext)
	}
	if err != nil {
		_ = body.Destroy()
		return err
	}

	m.pushTrackedItem(dynItem{body: body, kind: kind, ext: ext})
	return nil
}

func (m *model) triggerShockwave() {
	ed := box3d.DefaultExplosionDef()
	ed.Position = box3d.Pos{X: 0, Y: 0, Z: 1.2}
	ed.Radius = 7.5
	ed.Falloff = 6.0
	ed.ImpulsePerArea = 780.0
	if err := m.world.Explode(ed); err == nil {
		m.status = "World.Explode radial blast applied"
	}
}

// refreshSnapshot pulls body transforms, awake body count, solver counters, and
// the current laser raycast without advancing simulation time, so spawning or
// toggling controls while paused updates the rendered frame immediately.
func (m *model) refreshSnapshot() {
	if m.world.IsZero() || !m.world.IsValid() {
		return
	}
	if m.scene == sceneChamber {
		total := 1 + len(m.items)
		if cap(m.handleBuf) < total {
			m.handleBuf = make([]box3d.Body, total)
			m.xfBuf = make([]box3d.Transform, total)
		}
		m.handleBuf = m.handleBuf[:total]
		m.xfBuf = m.xfBuf[:total]
		m.handleBuf[0] = m.paddle
		for i, it := range m.items {
			m.handleBuf[1+i] = it.body
		}
		_ = m.world.Transforms(m.handleBuf, m.xfBuf)
	}
	m.awakeCount, _ = m.world.AwakeBodyCount()
	m.counters, _ = m.world.Counters()

	if m.laserOn {
		sweepX := float32(6.6 * math.Sin(0.75*m.simTime))
		trans := box3d.Vec3{X: -1.8 * float32(math.Sin(0.75*m.simTime)), Y: 0, Z: -10.3}
		m.rayOrigin = box3d.Pos{X: box3d.PosScalar(sweepX), Y: 0, Z: 10.6}
		m.rayEnd = box3d.Pos{X: box3d.PosScalar(sweepX + trans.X), Y: 0, Z: box3d.PosScalar(10.6 + trans.Z)}
		qf := box3d.DefaultQueryFilter()
		qf.ID = 100
		qf.Name = "laser_scanner"
		res, err := m.world.CastRayClosest(m.rayOrigin, trans, qf)
		if err == nil {
			m.rayResult = res
		}
	}
}

func (m *model) stepPhysics() {
	start := time.Now()
	nextT := m.simTime + simDT

	switch m.scene {
	case sceneChamber:
		px := float32(2.7 * math.Sin(1.35*nextT))
		tilt := float32(0.18 * math.Cos(1.35*nextT))
		target := box3d.Transform{
			P: box3d.Pos{X: box3d.PosScalar(px), Y: 0, Z: 2.55},
			Q: axisQuat(box3d.Vec3{Y: 1}, tilt),
		}
		_ = m.paddle.SetTargetTransform(target, simDT, true)
	case sceneJointsLab:
		m.stepJointsLab(nextT)
	case sceneOffRoadRover:
		m.stepOffRoadRover()
	case sceneMoverArena:
		m.stepMoverArena(nextT)
	}

	_ = m.world.Step(simDT, simSubsteps)
	m.simTime = nextT
	m.stepCount++
	if m.recordingActive {
		m.recFrames++
	}

	if m.scene == sceneJointsLab {
		m.postStepJointsLab()
	}

	m.refreshSnapshot()
	m.lastStepUS = time.Since(start).Microseconds()
}

func (m *model) Init() tea.Cmd {
	return nextTick()
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = max(48, v.Width)
		m.height = max(14, v.Height)
		return m, nil
	case tickMsg:
		if m.replayActive {
			if m.replayPlaying {
				m.stepReplayTick()
			}
			return m, nextTick()
		}
		if !m.paused {
			m.stepPhysics()
		}
		return m, nextTick()
	case tea.KeyPressMsg:
		k := v.String()

		// Global quit & scene switching.
		switch k {
		case "q", "ctrl+c":
			m.closeWorld()
			return m, tea.Quit
		case "1":
			_ = m.switchScene(sceneChamber)
			return m, nil
		case "2":
			_ = m.switchScene(sceneJointsLab)
			return m, nil
		case "3":
			_ = m.switchScene(sceneOffRoadRover)
			return m, nil
		case "4":
			_ = m.switchScene(sceneMoverArena)
			return m, nil
		case "[":
			_ = m.switchScene(m.scene - 1)
			return m, nil
		case "]":
			_ = m.switchScene(m.scene + 1)
			return m, nil
		case "d":
			m.debugOverlay = (m.debugOverlay + 1) % debugOverlayCount
			m.status = "debug overlay: " + m.debugOverlay.label()
			return m, nil
		case "v":
			m.toggleRecordingOrReplay()
			return m, nil
		}

		// Replay-mode scrubbing controls.
		if m.replayActive {
			switch k {
			case "a", "p", " ", "space":
				m.replayPlaying = !m.replayPlaying
				if m.replayPlaying {
					m.status = "RecPlayer playing at 60 Hz"
				} else {
					m.status = "RecPlayer paused · ,/. scrub ±1 · </> ±15 · 0 rewind · v live"
				}
			case ",", "left":
				m.seekReplayDelta(-1)
			case ".", "right":
				m.seekReplayDelta(1)
			case "<":
				m.seekReplayDelta(-15)
			case ">":
				m.seekReplayDelta(15)
			case "0":
				m.restartReplay()
			case "esc", "x":
				m.toggleRecordingOrReplay()
			}
			return m, nil
		}

		// Live simulation controls.
		switch k {
		case "a", "p":
			m.paused = !m.paused
			if m.paused {
				m.status = "paused · press . to single-step"
			} else {
				m.status = "resumed 60 Hz simulation"
			}
		case ".":
			m.paused = true
			m.stepPhysics()
			m.status = fmt.Sprintf("stepped tick #%d", m.stepCount)
		case "b":
			if err := m.spawnBody(kindBox); err == nil {
				m.refreshSnapshot()
				m.status = "spawned 3D box"
			}
		case "s":
			if err := m.spawnBody(kindSphere); err == nil {
				m.refreshSnapshot()
				m.status = "spawned 3D sphere"
			}
		case "c":
			if err := m.spawnBody(kindCapsule); err == nil {
				m.refreshSnapshot()
				m.status = "spawned 3D capsule"
			}
		case "h":
			if err := m.spawnBody(kindHull); err == nil {
				m.refreshSnapshot()
				m.status = "spawned convex hull"
			}
		case "r":
			if m.scene == sceneOffRoadRover {
				_ = m.dropRoverRockAt(box3d.Pos{
					X: box3d.PosScalar((m.nextRand()*2 - 1) * 5.2),
					Y: 0,
					Z: 7.4,
				})
				m.refreshSnapshot()
				m.status = "dropped procedural NewRockHull boulder"
			} else {
				kinds := []shapeKind{kindBox, kindSphere, kindCapsule, kindHull}
				for i := range 8 {
					_ = m.spawnBody(kinds[i%len(kinds)])
				}
				m.refreshSnapshot()
				m.status = "dropped 8 mixed 3D bodies"
			}
		case " ", "space":
			switch m.scene {
			case sceneJointsLab:
				m.dropJointsAnvil()
			case sceneOffRoadRover:
				m.roverJump()
			case sceneMoverArena:
				m.jumpMover()
			default:
				m.triggerShockwave()
			}
			m.refreshSnapshot()
		case "left", "j":
			switch m.scene {
			case sceneOffRoadRover:
				m.driveRover(-1.0)
			case sceneMoverArena:
				m.steerMover(-1.0)
			}
		case "right", "k":
			switch m.scene {
			case sceneOffRoadRover:
				m.driveRover(1.0)
			case sceneMoverArena:
				m.steerMover(1.0)
			}
		case "up", "w":
			if m.scene == sceneMoverArena {
				m.jumpMover()
			}
		case "down":
			switch m.scene {
			case sceneOffRoadRover:
				m.driveRover(0)
			case sceneMoverArena:
				m.steerMover(0)
			}
		case "m":
			switch m.scene {
			case sceneJointsLab:
				m.toggleJointsMotors()
			case sceneOffRoadRover:
				m.roverAuto = !m.roverAuto
				if m.roverAuto && m.roverThrottle == 0 {
					m.roverThrottle = 1.0
				}
				m.status = fmt.Sprintf("rover auto-cruise: %v", m.roverAuto)
			case sceneMoverArena:
				m.moverAuto = !m.moverAuto
				if m.moverAuto && m.moverInputX == 0 {
					m.moverInputX = 1.0
				}
				m.status = fmt.Sprintf("character auto-patrol: %v", m.moverAuto)
			default:
				m.triggerShockwave()
				m.refreshSnapshot()
			}
		case "g":
			m.gravIdx = (m.gravIdx + 1) % len(gravityPresets)
			gp := gravityPresets[m.gravIdx]
			_ = m.world.SetGravity(gp.g)
			for _, it := range m.items {
				_ = it.body.SetAwake(true)
			}
			m.refreshSnapshot()
			m.status = "gravity: " + gp.name
		case "l":
			m.laserOn = !m.laserOn
			if m.laserOn {
				m.refreshSnapshot()
				m.status = "CastRayClosest laser scanner enabled"
			} else {
				m.status = "laser scanner hidden"
			}
		case "x":
			_ = m.resetWorld()
			m.status = sceneTitles[m.scene] + " reset"
		}
	}
	return m, nil
}

// Braille dot mask table: column 0..1, row 0..3 -> Unicode U+2800 bit.
var brailleBit = [2][4]uint8{
	{0x01, 0x02, 0x04, 0x40},
	{0x08, 0x10, 0x20, 0x80},
}

func (m *model) resizeCanvas(cols, rows int) {
	cols = max(20, cols)
	rows = max(8, rows)
	if cols != m.cellCols || rows != m.cellRows {
		m.cellCols = cols
		m.cellRows = rows
		m.dots = make([]uint8, cols*rows)
		m.colors = make([]uint32, cols*rows)
	} else {
		clear(m.dots)
		clear(m.colors)
	}
}

func (m *model) project(x, y, z float32) (int, int) {
	// Subtle perspective depth factor from Y in [-2, 2] so 3D rotation is readable.
	persp := 1.0 / (1.0 + 0.045*float64(y))
	px := float64(x) * persp
	pz := 5.2 + (float64(z)-5.2)*persp

	subW := float64(m.cellCols * 2)
	subH := float64(m.cellRows * 4)

	sx := int(math.Round((px - viewMinX) / (viewMaxX - viewMinX) * (subW - 1)))
	sz := int(math.Round((viewMaxZ - pz) / (viewMaxZ - viewMinZ) * (subH - 1)))
	return sx, sz
}

func (m *model) plotDotPacked(sx, sz int, packedCol uint32) {
	if sx < 0 || sz < 0 || sx >= m.cellCols*2 || sz >= m.cellRows*4 {
		return
	}
	idx := (sz/4)*m.cellCols + (sx / 2)
	m.dots[idx] |= brailleBit[sx&1][sz&3]
	if (packedCol >> 24) >= (m.colors[idx] >> 24) {
		m.colors[idx] = packedCol
	}
}

func (m *model) plotDot(sx, sz int, col shapeKind) {
	m.plotDotPacked(sx, sz, kindPackedColor[col])
}

func (m *model) drawLine2DPacked(x0, y0, x1, y1 int, packedCol uint32) {
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx - dy
	steps := 0
	maxSteps := m.cellCols*2 + m.cellRows*4 + 4
	for steps <= maxSteps {
		m.plotDotPacked(x0, y0, packedCol)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
		steps++
	}
}

func (m *model) drawLine3DPacked(a, b box3d.Vec3, packedCol uint32) {
	x0, y0 := m.project(a.X, a.Y, a.Z)
	x1, y1 := m.project(b.X, b.Y, b.Z)
	m.drawLine2DPacked(x0, y0, x1, y1, packedCol)
}

func (m *model) drawLine3D(a, b box3d.Vec3, col shapeKind) {
	m.drawLine3DPacked(a, b, kindPackedColor[col])
}

func normVec3(v box3d.Vec3) box3d.Vec3 {
	l := v.Length()
	if l <= 1e-6 {
		return box3d.Vec3{Z: 1}
	}
	return v.Scale(1.0 / l)
}

func axisQuat(axis box3d.Vec3, radians float32) box3d.Quat {
	q, err := box3d.QuatFromAxisAngle(axis, radians)
	if err != nil {
		return box3d.IdentityQuat()
	}
	return q
}

func xfPoint(xf box3d.Transform, local box3d.Vec3) box3d.Vec3 {
	return xf.TransformPoint(local).Vec3()
}

func (m *model) drawOrientedBoxPacked(xf box3d.Transform, half box3d.Vec3, packedCol uint32) {
	var pts [8]box3d.Vec3
	for i, c := range boxCorners {
		pts[i] = xfPoint(xf, box3d.Vec3{X: c.X * half.X, Y: c.Y * half.Y, Z: c.Z * half.Z})
	}
	for _, e := range boxEdges {
		m.drawLine3DPacked(pts[e[0]], pts[e[1]], packedCol)
	}
}

func (m *model) drawOrientedBox(xf box3d.Transform, half box3d.Vec3, col shapeKind) {
	m.drawOrientedBoxPacked(xf, half, kindPackedColor[col])
}

func (m *model) drawSpherePacked(xf box3d.Transform, radius float32, packedCol uint32) {
	const segs = 16
	pos := xf.P.Vec3()
	for i := range segs {
		a0 := float64(i) * (2 * math.Pi / segs)
		a1 := float64(i+1) * (2 * math.Pi / segs)
		c0, s0 := float32(math.Cos(a0))*radius, float32(math.Sin(a0))*radius
		c1, s1 := float32(math.Cos(a1))*radius, float32(math.Sin(a1))*radius

		// Screen-aligned silhouette circle.
		p0 := box3d.Vec3{X: pos.X + c0, Y: pos.Y, Z: pos.Z + s0}
		p1 := box3d.Vec3{X: pos.X + c1, Y: pos.Y, Z: pos.Z + s1}
		m.drawLine3DPacked(p0, p1, packedCol)

		// Body-rotated meridian ring in X-Z so wheel & ball spin is clearly visible!
		m0 := xfPoint(xf, box3d.Vec3{X: c0, Y: 0, Z: s0})
		m1 := xfPoint(xf, box3d.Vec3{X: c1, Y: 0, Z: s1})
		m.drawLine3DPacked(m0, m1, packedCol)
	}
	// Body-rotated spoke cross for crisp spin perception on rover tires and spheres.
	m.drawLine3DPacked(xfPoint(xf, box3d.Vec3{X: -radius}), xfPoint(xf, box3d.Vec3{X: radius}), packedCol)
	m.drawLine3DPacked(xfPoint(xf, box3d.Vec3{Z: -radius}), xfPoint(xf, box3d.Vec3{Z: radius}), packedCol)
}

func (m *model) drawSphere(xf box3d.Transform, radius float32, col shapeKind) {
	m.drawSpherePacked(xf, radius, kindPackedColor[col])
}

func (m *model) drawCapsule(xf box3d.Transform, radius, halfSeg float32, col shapeKind) {
	c1 := xfPoint(xf, box3d.Vec3{Z: -halfSeg})
	c2 := xfPoint(xf, box3d.Vec3{Z: halfSeg})
	m.drawSegmentCapsulePacked(c1, c2, radius, kindPackedColor[col])
}

func (m *model) drawCrystal(xf box3d.Transform, scale box3d.Vec3, col shapeKind) {
	var pts [6]box3d.Vec3
	for i, v := range crystalVerts {
		pts[i] = xfPoint(xf, box3d.Vec3{X: v.X * scale.X, Y: v.Y * scale.Y, Z: v.Z * scale.Z})
	}
	for _, e := range crystalEdges {
		m.drawLine3D(pts[e[0]], pts[e[1]], col)
	}
}

func (m *model) renderChamberScene() {
	// Static V-bowl contour (front and back rails + cross ribs).
	bowlPts := [4][2]float32{{-9.2, 2.5}, {-4.4, 0.35}, {4.4, 0.35}, {9.2, 2.5}}
	for _, y := range []float32{-1.6, 1.6} {
		for i := range 3 {
			a := box3d.Vec3{X: bowlPts[i][0], Y: y, Z: bowlPts[i][1]}
			b := box3d.Vec3{X: bowlPts[i+1][0], Y: y, Z: bowlPts[i+1][1]}
			m.drawLine3D(a, b, kindStatic)
		}
	}
	for _, pt := range bowlPts {
		m.drawLine3D(box3d.Vec3{X: pt[0], Y: -1.6, Z: pt[1]}, box3d.Vec3{X: pt[0], Y: 1.6, Z: pt[1]}, kindStatic)
	}
	m.drawLine3D(box3d.Vec3{X: -9.2, Z: 2.5}, box3d.Vec3{X: -9.2, Z: 10.9}, kindStatic)
	m.drawLine3D(box3d.Vec3{X: 9.2, Z: 2.5}, box3d.Vec3{X: 9.2, Z: 10.9}, kindStatic)

	// Static angled shelves.
	for _, sh := range m.shelves {
		xf := box3d.Transform{
			P: sh.center,
			Q: axisQuat(box3d.Vec3{Y: 1}, sh.angleY),
		}
		m.drawOrientedBox(xf, sh.half, kindStatic)
	}

	// Kinematic paddle + dynamic bodies from batched xfBuf.
	if len(m.xfBuf) >= 1+len(m.items) {
		m.drawOrientedBox(m.xfBuf[0], m.paddleHalf, kindKinematic)
		for i, it := range m.items {
			xf := m.xfBuf[1+i]
			switch it.kind {
			case kindBox:
				m.drawOrientedBox(xf, it.ext, kindBox)
			case kindSphere:
				m.drawSphere(xf, it.ext.X, kindSphere)
			case kindCapsule:
				m.drawCapsule(xf, it.ext.X, it.ext.Y, kindCapsule)
			case kindHull:
				m.drawCrystal(xf, it.ext, kindHull)
			}
		}
	}
}

func (m *model) renderLaserOverlay() {
	if !m.laserOn {
		return
	}
	orig := m.rayOrigin.Vec3()
	if m.rayResult.Hit {
		hit := m.rayResult.Point.Vec3()
		m.drawLine3D(orig, hit, kindLaser)
		nEnd := hit.Add(m.rayResult.Normal.Scale(0.95))
		m.drawLine3D(hit, nEnd, kindNormal)
		hx, hz := m.project(hit.X, hit.Y, hit.Z)
		for d := -2; d <= 2; d++ {
			m.plotDot(hx+d, hz, kindNormal)
			m.plotDot(hx, hz+d, kindNormal)
		}
	} else {
		m.drawLine3D(orig, m.rayEnd.Vec3(), kindLaser)
	}
}

func (m *model) renderScene() string {
	cols := max(30, m.width)
	rows := max(10, m.height-2)
	m.resizeCanvas(cols, rows)

	if m.replayActive {
		m.renderReplayWorld()
	} else if m.scene == sceneChamber && m.debugOverlay != debugOverlayWorldDraw {
		m.renderChamberScene()
		if m.debugOverlay != debugOverlayOff && !m.world.IsZero() && m.world.IsValid() {
			dd := m.makeBrailleDebugDraw(
				false,
				true,
				m.debugOverlay == debugOverlayJointsContacts,
				m.debugOverlay == debugOverlayAABBs,
				false,
			)
			_ = m.world.Draw(&dd, box3d.AllMaskBits)
		}
		m.renderLaserOverlay()
	} else if !m.world.IsZero() && m.world.IsValid() {
		// Scenes 2-4 (and Scene 1 in full World.Draw mode) render directly via Box3D's World.Draw!
		drawContacts := m.debugOverlay == debugOverlayJointsContacts || m.debugOverlay == debugOverlayWorldDraw
		drawAABBs := m.debugOverlay == debugOverlayAABBs
		drawGraph := m.debugOverlay == debugOverlayWorldDraw
		dd := m.makeBrailleDebugDraw(true, true, drawContacts, drawAABBs, drawGraph)
		_ = m.world.Draw(&dd, box3d.AllMaskBits)
		if m.scene == sceneMoverArena {
			m.renderMoverOverlays()
		}
		m.renderLaserOverlay()
	}

	var sb strings.Builder
	sb.Grow(m.cellCols*m.cellRows*8 + 256)
	for r := range m.cellRows {
		if r > 0 {
			sb.WriteByte('\n')
		}
		curRGB := uint32(0xFFFFFFFF)
		rowBase := r * m.cellCols
		for c := range m.cellCols {
			d := m.dots[rowBase+c]
			if d == 0 {
				if curRGB != 0xFFFFFFFF {
					sb.WriteString("\x1b[0m")
					curRGB = 0xFFFFFFFF
				}
				sb.WriteByte(' ')
				continue
			}
			rgb := m.colors[rowBase+c] & 0x00FFFFFF
			if rgb != curRGB {
				writeANSITrueColor(&sb, rgb)
				curRGB = rgb
			}
			sb.WriteRune(rune(0x2800) + rune(d))
		}
		if curRGB != 0xFFFFFFFF {
			sb.WriteString("\x1b[0m")
		}
	}
	return sb.String()
}

func clampRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return string(r[:maxRunes])
	}
	return string(r[:maxRunes-1]) + "…"
}

func (m *model) sceneControlsSummary() string {
	if m.replayActive {
		return " · ,/. ±1f · </> ±15f · 0 start · a play/pause · d debug · v exit replay · 1-4 scene"
	}
	switch m.scene {
	case sceneJointsLab:
		return " · 1-4 scene · space anvil(snap!) · m motor · b/s/c/h spawn · d debug · v rec/replay · x reset"
	case sceneOffRoadRover:
		return " · 1-4 scene · ←/→(j/k) drive · space jump · r rock · m auto · d debug · v rec/replay · x reset"
	case sceneMoverArena:
		return " · 1-4 scene · ←/→(j/k) run · space jump · m auto · b crate · d debug · v rec/replay · x reset"
	default:
		return " · 1-4 scene · b/s/c/h spawn · r rain · space blast · d debug · v rec/replay · g/l/a/./x"
	}
}

func (m *model) View() tea.View {
	ver := box3d.GetVersion()
	prefix := fmt.Sprintf("box3d-go v%d.%d.%d [%s]", ver.Major, ver.Minor, ver.Revision, sceneTitles[m.scene])
	badge := ""
	if m.recordingActive {
		badge = fmt.Sprintf(" ●REC(%df)", m.recFrames)
	} else if m.replayActive {
		f, _ := m.player.Frame()
		fc, _ := m.player.FrameCount()
		badge = fmt.Sprintf(" ▶REPLAY(%d/%d)", f, fc)
	}
	fullPrefix := prefix + badge
	controls := m.sceneControlsSummary()
	avail := max(0, m.width-len([]rune(fullPrefix)))
	headerColor := "\x1b[1;38;2;181;229;176m"
	if m.recordingActive {
		headerColor = "\x1b[1;38;2;255;120;120m"
	} else if m.replayActive {
		headerColor = "\x1b[1;38;2;130;210;255m"
	}
	header := headerColor + clampRunes(fullPrefix, m.width) + "\x1b[0m" + clampRunes(controls, avail)

	var footer string
	if m.replayActive {
		f, _ := m.player.Frame()
		fc, _ := m.player.FrameCount()
		bc, _ := m.player.BodyCount()
		qc, _ := m.player.FrameQueryCount()
		hashStr := "HASH OK"
		if div, _ := m.player.HasDiverged(); div || !m.replayValidated {
			hashStr = "DIVERGED"
		}
		footer = clampRunes(fmt.Sprintf(
			"replay %d/%d · %d bodies · %d queries · %s · %.1f KB · %s",
			f, fc, bc, qc, hashStr, float64(m.replayBytes)/1024.0, m.status,
		), m.width)
	} else {
		state := "running"
		if m.paused {
			state = "paused"
		}
		extra := fmt.Sprintf("dbg:%s", m.debugOverlay.label())
		if m.scene == sceneMoverArena {
			gStr := "air"
			if m.moverGrounded {
				gStr = "ground"
			}
			extra = fmt.Sprintf("mover:%s planes:%d goal:%d", gStr, len(m.moverPlanes), m.moverGoalOverlap)
		} else if m.counters.JointCount > 0 {
			extra = fmt.Sprintf("%d joints · %d contacts", m.counters.JointCount, m.counters.ContactCount)
		}
		footer = clampRunes(fmt.Sprintf(
			"%s · %2d bodies (%2d awake) · %4d µs · %s · %s · %s",
			state,
			m.counters.BodyCount,
			m.awakeCount,
			m.lastStepUS,
			extra,
			gravityPresets[m.gravIdx].name,
			m.status,
		), m.width)
	}

	return tea.View{
		Content:   header + "\n" + m.renderScene() + "\n" + footer,
		AltScreen: true,
	}
}

type dynamicKeyMap struct {
	primary []key.Binding
	sim     []key.Binding
}

func bind(k, label, desc string) key.Binding {
	return key.NewBinding(key.WithKeys(k), key.WithHelp(label, desc))
}

func (k dynamicKeyMap) ShortHelp() []key.Binding {
	return append(append([]key.Binding{}, k.primary...), k.sim...)
}

func (k dynamicKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.primary, k.sim}
}

func (m *model) keyMap() dynamicKeyMap {
	sceneKeys := []key.Binding{
		bind("1", "1", "chamber"),
		bind("2", "2", "joints"),
		bind("3", "3", "rover"),
		bind("4", "4", "mover"),
	}
	if m.replayActive {
		return dynamicKeyMap{
			primary: []key.Binding{
				bind(",", ",", "-1f"),
				bind(".", ".", "+1f"),
				bind("<", "<", "-15f"),
				bind(">", ">", "+15f"),
				bind("0", "0", "start"),
				bind("a", "a", "play"),
				bind("d", "d", "debug"),
				bind("v", "v", "exit"),
			},
			sim: sceneKeys,
		}
	}
	commonSim := []key.Binding{
		bind("d", "d", "debug"),
		bind("v", "v", "rec/play"),
		bind("a", "a", "pause"),
		bind("x", "x", "reset"),
	}
	switch m.scene {
	case sceneJointsLab:
		return dynamicKeyMap{
			primary: append(sceneKeys,
				bind(" ", "space", "anvil"),
				bind("m", "m", "motor"),
				bind("s", "s", "sphere"),
				bind("h", "h", "hull"),
			),
			sim: commonSim,
		}
	case sceneOffRoadRover:
		return dynamicKeyMap{
			primary: append(sceneKeys,
				bind("j", "←/j", "rev"),
				bind("k", "→/k", "fwd"),
				bind(" ", "space", "jump"),
				bind("r", "r", "rock"),
				bind("m", "m", "auto"),
			),
			sim: commonSim,
		}
	case sceneMoverArena:
		return dynamicKeyMap{
			primary: append(sceneKeys,
				bind("j", "←/j", "left"),
				bind("k", "→/k", "right"),
				bind(" ", "space", "jump"),
				bind("b", "b", "crate"),
				bind("m", "m", "auto"),
			),
			sim: commonSim,
		}
	default:
		return dynamicKeyMap{
			primary: append(sceneKeys,
				bind("b", "b", "box"),
				bind("s", "s", "sphere"),
				bind("c", "c", "capsule"),
				bind("r", "r", "rain"),
				bind(" ", "space", "blast"),
				bind("g", "g", "grav"),
				bind("l", "l", "laser"),
			),
			sim: commonSim,
		}
	}
}

func main() {
	m, err := newModel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if runtime.GOOS == "js" {
		wrapped, _ := bubblehelp.NewModelWithFallback(m, func(tm tea.Model) bubblehelp.Description {
			if sm, ok := tm.(*model); ok {
				return bubblehelp.Description{Context: "sandbox", Keys: sm.keyMap()}
			}
			return bubblehelp.Description{Context: "sandbox", Keys: m.keyMap()}
		}, bubblehelp.ModelOptions{Instance: "box3d-sandbox"})
		if err := booba.Run(wrapped, tea.WithoutSignalHandler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		select {}
	}
	if err := booba.Run(m); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

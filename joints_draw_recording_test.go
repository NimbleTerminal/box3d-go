package box3d_test

import (
	"encoding/binary"
	"errors"
	"hash/fnv"
	"math"
	"path/filepath"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func TestAllNineJointTypesAndJointEvents(t *testing.T) {
	w := newZUpWorld(t, 1)

	mkBody := func(bt box3d.BodyType, p box3d.Pos) box3d.Body {
		t.Helper()
		bdef := box3d.DefaultBodyDef()
		bdef.Type = bt
		bdef.Position = p
		b, err := w.CreateBody(bdef)
		if err != nil {
			t.Fatalf("CreateBody: %v", err)
		}
		if bt == box3d.DynamicBody {
			if _, err := b.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Radius: 0.3}); err != nil {
				t.Fatalf("CreateSphereShape: %v", err)
			}
		}
		return b
	}

	anchor := mkBody(box3d.StaticBody, box3d.Pos{Z: 5})

	// 1. ParallelJoint
	pBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 1, Z: 5})
	pDef := box3d.DefaultParallelJointDef()
	pDef.Base.BodyA = anchor
	pDef.Base.BodyB = pBody
	pDef.Hertz = 4.0
	pDef.DampingRatio = 0.8
	pJoint, err := w.CreateParallelJoint(pDef)
	if err != nil {
		t.Fatalf("CreateParallelJoint: %v", err)
	}
	if jt, err := pJoint.Type(); err != nil || jt != box3d.ParallelJoint {
		t.Fatalf("ParallelJoint.Type = %v, %v", jt, err)
	}
	if err := pJoint.ParallelSetSpringHertz(6.0); err != nil {
		t.Fatalf("ParallelSetSpringHertz: %v", err)
	}
	if hz, err := pJoint.ParallelSpringHertz(); err != nil || hz != 6.0 {
		t.Fatalf("ParallelSpringHertz = %v, %v", hz, err)
	}
	// Cross-type call must return ErrJointTypeMismatch instead of hitting B3_ASSERT!
	if _, err := pJoint.RevoluteAngle(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("expected ErrJointTypeMismatch calling RevoluteAngle on ParallelJoint, got %v", err)
	}

	// 2. DistanceJoint + low ForceThreshold to trigger JointEvent!
	dBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 2, Z: 3})
	dDef := box3d.DefaultDistanceJointDef()
	dDef.Base.BodyA = anchor
	dDef.Base.BodyB = dBody
	dDef.Base.ForceThreshold = 0.01
	dDef.Base.UserData = "pendulum-cable"
	dDef.Length = 2.0
	dJoint, err := w.CreateDistanceJoint(dDef)
	if err != nil {
		t.Fatalf("CreateDistanceJoint: %v", err)
	}
	if err := dJoint.DistanceEnableLimit(true); err != nil {
		t.Fatalf("DistanceEnableLimit: %v", err)
	}
	if err := dJoint.DistanceSetLengthRange(1.0, 2.5); err != nil {
		t.Fatalf("DistanceSetLengthRange: %v", err)
	}

	// 3. FilterJoint
	fBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 3, Z: 5})
	fDef := box3d.DefaultFilterJointDef()
	fDef.Base.BodyA = pBody
	fDef.Base.BodyB = fBody
	fJoint, err := w.CreateFilterJoint(fDef)
	if err != nil {
		t.Fatalf("CreateFilterJoint: %v", err)
	}
	if jt, err := fJoint.Type(); err != nil || jt != box3d.FilterJoint {
		t.Fatalf("FilterJoint.Type = %v, %v", jt, err)
	}

	// 4. MotorJoint
	mBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 4, Z: 5})
	mDef := box3d.DefaultMotorJointDef()
	mDef.Base.BodyA = anchor
	mDef.Base.BodyB = mBody
	mDef.LinearHertz = 2.0
	mDef.LinearDampingRatio = 0.7
	mDef.MaxSpringForce = 100.0
	mJoint, err := w.CreateMotorJoint(mDef)
	if err != nil {
		t.Fatalf("CreateMotorJoint: %v", err)
	}
	if err := mJoint.MotorSetLinearVelocity(box3d.Vec3{X: 0.5}); err != nil {
		t.Fatalf("MotorSetLinearVelocity: %v", err)
	}

	// 5. PrismaticJoint (also verify (DynamicBody, StaticBody) rejection!)
	prBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 5, Z: 5})
	badPrDef := box3d.DefaultPrismaticJointDef()
	badPrDef.Base.BodyA = prBody // DynamicBody as BodyA
	badPrDef.Base.BodyB = anchor // StaticBody as BodyB -> upstream trap!
	if _, err := w.CreatePrismaticJoint(badPrDef); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for PrismaticJoint(Dynamic, Static), got %v", err)
	}
	prDef := box3d.DefaultPrismaticJointDef()
	prDef.Base.BodyA = anchor
	prDef.Base.BodyB = prBody
	prDef.EnableLimit = true
	prDef.LowerTranslation = -1.0
	prDef.UpperTranslation = 1.0
	prJoint, err := w.CreatePrismaticJoint(prDef)
	if err != nil {
		t.Fatalf("CreatePrismaticJoint: %v", err)
	}
	if err := prJoint.PrismaticEnableMotor(true); err != nil {
		t.Fatalf("PrismaticEnableMotor: %v", err)
	}
	if err := prJoint.PrismaticSetMaxMotorForce(50); err != nil {
		t.Fatalf("PrismaticSetMaxMotorForce: %v", err)
	}

	// 6. RevoluteJoint
	rBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 6, Z: 5})
	rDef := box3d.DefaultRevoluteJointDef()
	rDef.Base.BodyA = anchor
	rDef.Base.BodyB = rBody
	rDef.EnableLimit = true
	rDef.LowerAngle = -0.5
	rDef.UpperAngle = 0.5
	rJoint, err := w.CreateRevoluteJoint(rDef)
	if err != nil {
		t.Fatalf("CreateRevoluteJoint: %v", err)
	}
	if err := rJoint.RevoluteSetTargetAngle(5.0); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for RevoluteSetTargetAngle > Pi, got %v", err)
	}
	if err := rJoint.RevoluteSetTargetAngle(0.25); err != nil {
		t.Fatalf("RevoluteSetTargetAngle: %v", err)
	}

	// 7. SphericalJoint
	spBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 7, Z: 5})
	spDef := box3d.DefaultSphericalJointDef()
	spDef.Base.BodyA = anchor
	spDef.Base.BodyB = spBody
	spDef.EnableConeLimit = true
	spDef.ConeAngle = 0.5
	spJoint, err := w.CreateSphericalJoint(spDef)
	if err != nil {
		t.Fatalf("CreateSphericalJoint: %v", err)
	}
	if err := spJoint.SphericalSetConeLimit(2.5); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for SphericalSetConeLimit > Pi/2, got %v", err)
	}
	if err := spJoint.SphericalSetConeLimit(0.4); err != nil {
		t.Fatalf("SphericalSetConeLimit: %v", err)
	}

	// 8. WeldJoint (also verify (DynamicBody, StaticBody) rejection!)
	wBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 8, Z: 5})
	badWDef := box3d.DefaultWeldJointDef()
	badWDef.Base.BodyA = wBody
	badWDef.Base.BodyB = anchor
	if _, err := w.CreateWeldJoint(badWDef); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for WeldJoint(Dynamic, Static), got %v", err)
	}
	wDef := box3d.DefaultWeldJointDef()
	wDef.Base.BodyA = anchor
	wDef.Base.BodyB = wBody
	wDef.LinearHertz = 10
	wDef.AngularHertz = 10
	wJoint, err := w.CreateWeldJoint(wDef)
	if err != nil {
		t.Fatalf("CreateWeldJoint: %v", err)
	}
	if hz, err := wJoint.WeldLinearHertz(); err != nil || hz != 10 {
		t.Fatalf("WeldLinearHertz = %v, %v", hz, err)
	}

	// 9. WheelJoint (and AngularSeparation trap guard!)
	chassis := mkBody(box3d.DynamicBody, box3d.Pos{X: 10, Z: 5})
	wheel := mkBody(box3d.DynamicBody, box3d.Pos{X: 10, Z: 4})
	whDef := box3d.DefaultWheelJointDef()
	whDef.Base.BodyA = chassis
	whDef.Base.BodyB = wheel
	whDef.EnableSpinMotor = true
	whDef.MaxSpinTorque = 20
	whDef.SpinSpeed = 5
	whJoint, err := w.CreateWheelJoint(whDef)
	if err != nil {
		t.Fatalf("CreateWheelJoint: %v", err)
	}
	if _, err := whJoint.AngularSeparation(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("expected ErrJointTypeMismatch on WheelJoint.AngularSeparation, got %v", err)
	}

	// Verify Body.JointCount and Body.Joints on anchor.
	jc, err := anchor.JointCount()
	if err != nil || jc != 7 {
		t.Fatalf("anchor.JointCount = %d, %v, want 7", jc, err)
	}
	jList, err := anchor.Joints()
	if err != nil || len(jList) != 7 {
		t.Fatalf("anchor.Joints len=%d, err=%v", len(jList), err)
	}

	// Step simulation and verify JointEvents fires on dJoint with UserData intact!
	sawEvent := false
	for i := 0; i < 15; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step(%d): %v", i, err)
		}
		jev, err := w.JointEvents()
		if err != nil {
			t.Fatalf("JointEvents: %v", err)
		}
		for _, ev := range jev.Events {
			if ev.Joint == dJoint && ev.UserData == "pendulum-cable" {
				sawEvent = true
			}
		}
	}
	if !sawEvent {
		t.Fatalf("expected JointEvent for DistanceJoint exceeding ForceThreshold")
	}
	if _, err := dJoint.ConstraintForce(); err != nil {
		t.Fatalf("ConstraintForce: %v", err)
	}
	if _, err := dJoint.LinearSeparation(); err != nil {
		t.Fatalf("LinearSeparation: %v", err)
	}

	// Destroying dBody automatically destroys dJoint and cleans up its UserData.
	if err := dBody.Destroy(); err != nil {
		t.Fatalf("dBody.Destroy: %v", err)
	}
	if dJoint.IsValid() {
		t.Fatalf("expected dJoint to become invalid after attached body destruction")
	}
	if _, err := dJoint.UserData(); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("expected ErrInvalidJoint on destroyed joint UserData, got %v", err)
	}
}

func TestDebugDrawRecordingAndRecPlayer(t *testing.T) {
	if _, err := box3d.GetGraphColor(-1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for GetGraphColor(-1), got %v", err)
	}
	if c0, err := box3d.GetGraphColor(0); err != nil || c0 != box3d.ColorRed {
		t.Fatalf("GetGraphColor(0) = 0x%x, %v, want ColorRed", c0, err)
	}
	packedColor := box3d.MakeDebugColor(box3d.ColorBox2DBlue, box3d.DebugMaterialGlossy)
	if packedColor&0x00FFFFFF != uint32(box3d.ColorBox2DBlue) {
		t.Fatalf("MakeDebugColor = 0x%x", packedColor)
	}

	var createdDebugShapes, destroyedDebugShapes int
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{Z: -9.81}
	wdef.CreateDebugShape = func(ds box3d.DebugShape) any {
		createdDebugShapes++
		return ds.Type
	}
	wdef.DestroyDebugShape = func(userShape any) {
		if userShape != nil {
			destroyedDebugShapes++
		}
	}
	w, err := box3d.NewWorld(wdef)
	if err != nil {
		t.Fatalf("NewWorld: %v", err)
	}
	cleaned := false
	defer func() {
		if !cleaned {
			_ = w.Destroy()
		}
	}()

	rec, err := box3d.NewRecording(4096)
	if err != nil {
		t.Fatalf("NewRecording: %v", err)
	}
	defer func() { _ = rec.Destroy() }()

	if err := w.StartRecording(rec); err != nil {
		t.Fatalf("StartRecording: %v", err)
	}
	// Destroying an actively attached Recording must fail cleanly instead of dangling world->recording!
	if err := rec.Destroy(); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig destroying active Recording, got %v", err)
	}

	ground := addStaticGround(t, w)
	_ = ground

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{Z: 2.0}
	bdef.Name = "rec_ball"
	ball, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	if _, err := ball.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Radius: 0.5}); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}

	qf := box3d.DefaultQueryFilter()
	qf.ID = 42
	qf.Name = "down_probe"

	for i := 0; i < 20; i++ {
		if i == 5 {
			_, _ = w.CastRayClosest(box3d.Pos{Z: 5}, box3d.Vec3{Z: -10}, qf)
		}
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step(%d): %v", i, err)
		}
	}
	finalRecordedPos, err := ball.Position()
	if err != nil {
		t.Fatalf("ball.Position: %v", err)
	}

	// Test World.Draw callbacks and mutation lock inside Draw callback.
	var shapeDraws, boundsDraws, xformDraws, strDraws int
	var drawMutLockOK bool
	dd := box3d.DefaultDebugDraw()
	dd.DrawShapes = true
	dd.DrawAABBs = true
	dd.DrawMass = true
	dd.DrawBodyNames = true
	dd.DrawContacts = true
	dd.DrawContactNormals = true
	dd.DrawShape = func(userShape any, xf box3d.Transform, color box3d.HexColor) bool {
		shapeDraws++
		if err := w.EnableSleeping(false); errors.Is(err, box3d.ErrWorldLocked) {
			drawMutLockOK = true
		}
		return true
	}
	dd.DrawBounds = func(aabb box3d.AABB, color box3d.HexColor) { boundsDraws++ }
	dd.DrawTransform = func(xf box3d.Transform) { xformDraws++ }
	dd.DrawString = func(p box3d.Pos, text string, color box3d.HexColor) { strDraws++ }
	dd.DrawSegment = func(p1, p2 box3d.Pos, color box3d.HexColor) {}
	dd.DrawPoint = func(p box3d.Pos, size float32, color box3d.HexColor) {}
	if err := w.Draw(&dd, box3d.AllMaskBits); err != nil {
		t.Fatalf("World.Draw: %v", err)
	}
	if createdDebugShapes < 2 || shapeDraws < 2 || boundsDraws < 2 || xformDraws < 1 || strDraws < 1 || !drawMutLockOK {
		t.Fatalf("unexpected Draw counts: created=%d shapes=%d bounds=%d xform=%d str=%d lockOK=%v",
			createdDebugShapes, shapeDraws, boundsDraws, xformDraws, strDraws, drawMutLockOK)
	}

	if err := w.StopRecording(); err != nil {
		t.Fatalf("StopRecording: %v", err)
	}
	recBytes, err := rec.Bytes()
	if err != nil || len(recBytes) < 48 {
		t.Fatalf("rec.Bytes len=%d err=%v", len(recBytes), err)
	}

	// Save & LoadRecordingFromFile roundtrip.
	recPath := filepath.Join(t.TempDir(), "sim.b3rc")
	if err := rec.SaveToFile(recPath); err != nil {
		t.Fatalf("SaveToFile: %v", err)
	}
	recLoaded, err := box3d.LoadRecordingFromFile(recPath)
	if err != nil {
		t.Fatalf("LoadRecordingFromFile: %v", err)
	}
	defer func() { _ = recLoaded.Destroy() }()

	// Verify +Inf lengthScale in header is rejected before hitting b3SetLengthUnitsPerMeter B3_ASSERT!
	badHdr := append([]byte(nil), recBytes...)
	binary.LittleEndian.PutUint32(badHdr[12:16], math.Float32bits(float32(math.Inf(1))))
	if _, err := box3d.ValidateReplay(badHdr, 1); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("expected ErrNonFinite for +Inf header lengthScale, got %v", err)
	}

	valid, err := box3d.ValidateReplay(recBytes, 2)
	if err != nil || !valid {
		t.Fatalf("ValidateReplay = %v, %v, want true", valid, err)
	}

	// Interactive RecPlayer test: keyframes, seeking, query inspection, debug shapes, and World.Destroy guard.
	player, err := box3d.NewRecPlayer(recBytes, 1)
	if err != nil {
		t.Fatalf("NewRecPlayer: %v", err)
	}
	defer func() { _ = player.Destroy() }()

	inf, err := player.Info()
	if err != nil || inf.FrameCount != 20 {
		t.Fatalf("RecPlayer.Info = %+v, %v, want 20 frames", inf, err)
	}
	pw, err := player.World()
	if err != nil || !pw.IsValid() {
		t.Fatalf("player.World = %+v, %v", pw, err)
	}
	if err := pw.Destroy(); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig calling Destroy on RecPlayer-owned World, got %v", err)
	}

	var playerShapesCreated, playerShapesDestroyed int
	if err := player.SetDebugShapeCallbacks(
		func(ds box3d.DebugShape) any {
			playerShapesCreated++
			return ds.Shape
		},
		func(userShape any) {
			if userShape != nil {
				playerShapesDestroyed++
			}
		},
	); err != nil {
		t.Fatalf("player.SetDebugShapeCallbacks: %v", err)
	}
	if err := player.SetKeyframePolicy(4*1024*1024, 4); err != nil {
		t.Fatalf("SetKeyframePolicy: %v", err)
	}

	// Step to frame 6 (which recorded the tagged CastRayClosest query right before step 6!).
	if err := player.SeekFrame(6); err != nil {
		t.Fatalf("SeekFrame(6): %v", err)
	}
	if qc, err := player.FrameQueryCount(); err != nil || qc != 1 {
		t.Fatalf("FrameQueryCount at frame 6 = %d, %v, want 1", qc, err)
	}
	qInfo, err := player.FrameQuery(0)
	if err != nil || qInfo.Type != box3d.RecQueryCastRayClosest || qInfo.Name != "down_probe" || qInfo.ID != 42 || qInfo.HitCount != 1 {
		t.Fatalf("FrameQuery(0) = %+v, %v", qInfo, err)
	}
	if qHit, err := player.FrameQueryHit(0, 0); err != nil || !(qHit.Fraction > 0 && qHit.Fraction < 1) {
		t.Fatalf("FrameQueryHit(0,0) = %+v, %v", qHit, err)
	}
	var querySegDraws, queryLabelDraws int
	qdd := box3d.DefaultDebugDraw()
	qdd.DrawSegment = func(p1, p2 box3d.Pos, color box3d.HexColor) { querySegDraws++ }
	qdd.DrawString = func(p box3d.Pos, text string, color box3d.HexColor) { queryLabelDraws++ }
	if err := player.DrawFrameQueries(&qdd, -1, 0); err != nil {
		t.Fatalf("DrawFrameQueries: %v", err)
	}
	if querySegDraws == 0 || queryLabelDraws == 0 {
		t.Fatalf("expected DrawFrameQueries to draw ray segment(%d) and label(%d)", querySegDraws, queryLabelDraws)
	}

	// Seek to end (frame 20), draw replay world, then seek backward to frame 2 and back to frame 20!
	if err := player.SeekFrame(20); err != nil {
		t.Fatalf("SeekFrame(20): %v", err)
	}
	pw, _ = player.World()
	pdd := box3d.DefaultDebugDraw()
	pdd.DrawShapes = true
	pdd.DrawShape = func(userShape any, xf box3d.Transform, color box3d.HexColor) bool { return true }
	if err := pw.Draw(&pdd, box3d.AllMaskBits); err != nil {
		t.Fatalf("replay World.Draw: %v", err)
	}
	if playerShapesCreated < 2 {
		t.Fatalf("expected player debug shapes created >= 2, got %d", playerShapesCreated)
	}

	if err := player.SeekFrame(2); err != nil {
		t.Fatalf("backward SeekFrame(2): %v", err)
	}
	if f, err := player.Frame(); err != nil || f != 2 {
		t.Fatalf("Frame after SeekFrame(2) = %d, %v", f, err)
	}
	if err := player.SeekFrame(20); err != nil {
		t.Fatalf("forward SeekFrame(20): %v", err)
	}
	if div, err := player.HasDiverged(); err != nil || div {
		t.Fatalf("HasDiverged = %v, %v, want false", div, err)
	}
	bodies, err := player.Bodies()
	if err != nil || len(bodies) != 2 {
		t.Fatalf("player.Bodies = %v, %v", bodies, err)
	}
	replayBallPos, err := bodies[1].Position()
	if err != nil || replayBallPos != finalRecordedPos {
		t.Fatalf("replay ball pos = %+v, want exact match %+v (err=%v)", replayBallPos, finalRecordedPos, err)
	}

	// Verify DestroyDebugShape fires for every created shape when World is destroyed.
	cleaned = true
	if err := w.Destroy(); err != nil {
		t.Fatalf("w.Destroy: %v", err)
	}
	if destroyedDebugShapes != createdDebugShapes {
		t.Fatalf("destroyedDebugShapes=%d != createdDebugShapes=%d", destroyedDebugShapes, createdDebugShapes)
	}
}

func TestLargeWorldDoublePrecision(t *testing.T) {
	if !box3d.IsDoublePrecision() {
		t.Skip("skipping 1e7 m large-world test in single-precision build")
	}

	const base = box3d.PosScalar(1.0e7)
	w := newZUpWorld(t, 2)

	// Static floor centered at (1e7, 2e7, 1e7 - 1.0) so top surface is at Z = 1e7.
	sbDef := box3d.DefaultBodyDef()
	sbDef.Type = box3d.StaticBody
	sbDef.Position = box3d.Pos{X: base, Y: 2 * base, Z: base - 1.0}
	floor, err := w.CreateBody(sbDef)
	if err != nil {
		t.Fatalf("CreateBody(floor at 1e7m): %v", err)
	}
	if _, err := floor.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(10, 10, 1.0)); err != nil {
		t.Fatalf("CreateBoxShape(floor): %v", err)
	}

	dbDef := box3d.DefaultBodyDef()
	dbDef.Type = box3d.DynamicBody
	dbDef.Position = box3d.Pos{X: base + 0.125, Y: 2*base - 0.25, Z: base + 1.5}
	crate, err := w.CreateBody(dbDef)
	if err != nil {
		t.Fatalf("CreateBody(crate at 1e7m): %v", err)
	}
	if _, err := crate.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5)); err != nil {
		t.Fatalf("CreateBoxShape(crate): %v", err)
	}

	rec, err := box3d.NewRecording(4096)
	if err != nil {
		t.Fatalf("NewRecording: %v", err)
	}
	defer func() { _ = rec.Destroy() }()
	if err := w.StartRecording(rec); err != nil {
		t.Fatalf("StartRecording: %v", err)
	}

	for i := 0; i < 180; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step(%d): %v", i, err)
		}
	}
	if err := w.StopRecording(); err != nil {
		t.Fatalf("StopRecording: %v", err)
	}

	pos, err := crate.Position()
	if err != nil {
		t.Fatalf("crate.Position: %v", err)
	}
	// In single precision at 1e7 m, float32 ULP is 1.0 m! Verify sub-centimeter accuracy at 1e7 m:
	if math.Abs(float64(pos.X-(base+0.125))) > 0.01 ||
		math.Abs(float64(pos.Y-(2*base-0.25))) > 0.01 ||
		math.Abs(float64(pos.Z-(base+0.5))) > 0.02 {
		t.Fatalf("expected sub-cm precision at 1e7 m, got pos=(%.6f, %.6f, %.6f)", pos.X, pos.Y, pos.Z)
	}

	rr, err := w.CastRayClosest(
		box3d.Pos{X: base + 0.125, Y: 2*base - 0.25, Z: base + 3.0},
		box3d.Vec3{Z: -5.0},
		box3d.DefaultQueryFilter(),
	)
	if err != nil || !rr.Hit || math.Abs(float64(rr.Point.Z-(base+1.0))) > 0.02 {
		t.Fatalf("large-world CastRayClosest = %+v, %v", rr, err)
	}

	recData, err := rec.Bytes()
	if err != nil {
		t.Fatalf("rec.Bytes: %v", err)
	}
	if ok, err := box3d.ValidateReplay(recData, 2); err != nil || !ok {
		t.Fatalf("large-world ValidateReplay = %v, %v", ok, err)
	}
}

func hashTransformsFullFNV(transforms []box3d.Transform) uint64 {
	h := fnv.New64a()
	var buf [40]byte
	for _, xf := range transforms {
		binary.LittleEndian.PutUint64(buf[0:8], math.Float64bits(float64(xf.P.X)))
		binary.LittleEndian.PutUint64(buf[8:16], math.Float64bits(float64(xf.P.Y)))
		binary.LittleEndian.PutUint64(buf[16:24], math.Float64bits(float64(xf.P.Z)))
		binary.LittleEndian.PutUint32(buf[24:28], math.Float32bits(xf.Q.X))
		binary.LittleEndian.PutUint32(buf[28:32], math.Float32bits(xf.Q.Y))
		binary.LittleEndian.PutUint32(buf[32:36], math.Float32bits(xf.Q.Z))
		binary.LittleEndian.PutUint32(buf[36:40], math.Float32bits(xf.Q.W))
		_, _ = h.Write(buf[:])
	}
	return h.Sum64()
}

func TestDoublePrecisionGoldenTrace(t *testing.T) {
	if !box3d.IsDoublePrecision() {
		t.Skip("double-precision golden trace; single-precision trace verified in TestCrossCompilerGoldenTrace")
	}

	w1, bodies1 := buildDeterministicScene(t, 1)
	w4, bodies4 := buildDeterministicScene(t, 4)
	xf1 := make([]box3d.Transform, len(bodies1))
	xf4 := make([]box3d.Transform, len(bodies4))

	wantCheckpoints := []struct {
		tick int
		hash uint64
	}{
		{tick: 30, hash: 0xac3cab2776948522},
		{tick: 60, hash: 0x0b210a98d09d79fc},
		{tick: 120, hash: 0x371616a0fd17c193},
		{tick: 180, hash: 0x9501906dbcecc079},
		{tick: 300, hash: 0xf6ea07178d8babbd},
	}

	nextIdx := 0
	for tick := 1; tick <= 300; tick++ {
		if err := w1.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("w1.Step(%d): %v", tick, err)
		}
		if err := w4.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("w4.Step(%d): %v", tick, err)
		}
		if nextIdx < len(wantCheckpoints) && tick == wantCheckpoints[nextIdx].tick {
			if err := w1.Transforms(bodies1, xf1); err != nil {
				t.Fatalf("w1.Transforms(%d): %v", tick, err)
			}
			if err := w4.Transforms(bodies4, xf4); err != nil {
				t.Fatalf("w4.Transforms(%d): %v", tick, err)
			}
			h1 := hashTransformsFullFNV(xf1)
			h4 := hashTransformsFullFNV(xf4)
			if h1 != h4 {
				t.Fatalf("double-precision 1w vs 4w hash mismatch at tick %d: %#x vs %#x", tick, h1, h4)
			}
			if h1 != wantCheckpoints[nextIdx].hash {
				t.Fatalf("double-precision golden trace mismatch at tick %d: got %#x, want %#x", tick, h1, wantCheckpoints[nextIdx].hash)
			}
			nextIdx++
		}
	}
}

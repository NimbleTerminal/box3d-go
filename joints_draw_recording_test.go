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

	// 5. PrismaticJoint (the (DynamicBody, StaticBody) order is covered by TestJointsAcceptStaticBodyB)
	prBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 5, Z: 5})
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

	// 8. WeldJoint (the (DynamicBody, StaticBody) order is covered by TestJointsAcceptStaticBodyB)
	wBody := mkBody(box3d.DynamicBody, box3d.Pos{X: 8, Z: 5})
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

// TestJointsAcceptStaticBodyB covers anchoring a moving BodyA to a static BodyB with a WeldJoint or a
// PrismaticJoint. Box3D v0.1.0 asserted on that order, so box3d-go rejected it with ErrInvalidConfig;
// upstream now solves it like every other joint type.
func TestJointsAcceptStaticBodyB(t *testing.T) {
	w := newZUpWorld(t, 1)

	mkBody := func(bt box3d.BodyType, p box3d.Pos) box3d.Body {
		t.Helper()
		bdef := box3d.DefaultBodyDef()
		bdef.Type = bt
		bdef.Position = p
		bdef.EnableSleep = false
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

	// Welded to the anchor from the moving side: the frame on the anchor is the body's start pose.
	welded := mkBody(box3d.DynamicBody, box3d.Pos{X: 2, Z: 5})
	wDef := box3d.DefaultWeldJointDef()
	wDef.Base.BodyA = welded
	wDef.Base.BodyB = anchor
	wDef.Base.LocalFrameB.P = box3d.Vec3{X: 2}
	if _, err := w.CreateWeldJoint(wDef); err != nil {
		t.Fatalf("CreateWeldJoint(Dynamic, Static): %v", err)
	}

	// On a slider whose axis is the moving body's local X axis, so gravity along -Z cannot move it.
	slider := mkBody(box3d.DynamicBody, box3d.Pos{X: 4, Z: 5})
	pDef := box3d.DefaultPrismaticJointDef()
	pDef.Base.BodyA = slider
	pDef.Base.BodyB = anchor
	pDef.Base.LocalFrameB.P = box3d.Vec3{X: 4}
	pJoint, err := w.CreatePrismaticJoint(pDef)
	if err != nil {
		t.Fatalf("CreatePrismaticJoint(Dynamic, Static): %v", err)
	}

	// A free body shows the scene really is under gravity.
	free := mkBody(box3d.DynamicBody, box3d.Pos{X: 6, Z: 5})

	for i := 0; i < 60; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	for name, b := range map[string]box3d.Body{"welded": welded, "slider": slider} {
		p, err := b.Position()
		if err != nil {
			t.Fatalf("%s Position: %v", name, err)
		}
		if math.Abs(float64(p.Z)-5) > 0.02 {
			t.Fatalf("%s body anchored to a static BodyB drifted to z = %v, want 5", name, p.Z)
		}
	}
	if p, err := free.Position(); err != nil || float64(p.Z) > 1 {
		t.Fatalf("free body should have fallen, got z = %v, %v", p.Z, err)
	}
	if tr, err := pJoint.PrismaticTranslation(); err != nil || math.Abs(float64(tr)) > 0.02 {
		t.Fatalf("PrismaticTranslation = %v, %v, want about 0", tr, err)
	}
}

// TestMotionLockJoint covers the joint that replaced Box3D v0.1.0's per-body motion locks: linear
// locks along the joint frame A axes, the angular XY lock, runtime toggling, and type checking.
func TestMotionLockJoint(t *testing.T) {
	w := newZUpWorld(t, 1)

	// Record the whole scene so the joint's create and toggle calls are also checked through replay.
	rec, err := box3d.NewRecording(0)
	if err != nil {
		t.Fatalf("NewRecording: %v", err)
	}
	defer func() { _ = rec.Destroy() }()
	if err := w.StartRecording(rec); err != nil {
		t.Fatalf("StartRecording: %v", err)
	}

	mkBody := func(bt box3d.BodyType, p box3d.Pos) box3d.Body {
		t.Helper()
		bdef := box3d.DefaultBodyDef()
		bdef.Type = bt
		bdef.Position = p
		bdef.EnableSleep = false
		b, err := w.CreateBody(bdef)
		if err != nil {
			t.Fatalf("CreateBody: %v", err)
		}
		if bt == box3d.DynamicBody {
			if _, err := b.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(0.3, 0.2, 0.1)); err != nil {
				t.Fatalf("CreateBoxShape: %v", err)
			}
		}
		return b
	}
	step := func(n int) {
		t.Helper()
		for i := 0; i < n; i++ {
			if err := w.Step(1.0/60.0, 4); err != nil {
				t.Fatalf("Step: %v", err)
			}
		}
	}

	anchor := mkBody(box3d.StaticBody, box3d.Pos{})
	body := mkBody(box3d.DynamicBody, box3d.Pos{Z: 5})

	// Uninitialized defs are rejected like every other joint def.
	if _, err := w.CreateMotionLockJoint(box3d.MotionLockJointDef{}); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("expected ErrUninitializedDef for a zero MotionLockJointDef, got %v", err)
	}

	// Joint frame A sits at the body's start position, so the locks hold it where it was created:
	// gravity acts along -Z, which is locked, and tipping about X or Y is locked too.
	def := box3d.DefaultMotionLockJointDef()
	if def.LockLinearX || def.LockLinearY || def.LockLinearZ || def.LockAngularXY {
		t.Fatalf("DefaultMotionLockJointDef should have every lock disabled, got %+v", def)
	}
	def.Base.BodyA = anchor
	def.Base.BodyB = body
	def.Base.LocalFrameA.P = box3d.Vec3{Z: 5}
	def.Base.UserData = "planar-lock"
	def.LockLinearZ = true
	def.LockAngularXY = true
	joint, err := w.CreateMotionLockJoint(def)
	if err != nil {
		t.Fatalf("CreateMotionLockJoint: %v", err)
	}
	if jt, err := joint.Type(); err != nil || jt != box3d.MotionLockJoint {
		t.Fatalf("MotionLockJoint.Type = %v, %v", jt, err)
	}
	if ud, err := joint.UserData(); err != nil || ud != "planar-lock" {
		t.Fatalf("MotionLockJoint.UserData = %v, %v", ud, err)
	}
	for axis, want := range []bool{false, false, true} {
		if got, err := joint.MotionLockIsLinearLockEnabled(axis); err != nil || got != want {
			t.Fatalf("MotionLockIsLinearLockEnabled(%d) = %v, %v, want %v", axis, got, err, want)
		}
	}
	if got, err := joint.MotionLockIsAngularLockEnabled(); err != nil || !got {
		t.Fatalf("MotionLockIsAngularLockEnabled = %v, %v, want true", got, err)
	}

	// Out-of-range axes and cross-type calls return errors instead of reaching upstream asserts.
	for _, axis := range []int{-1, 3} {
		if err := joint.MotionLockEnableLinearLock(axis, true); !errors.Is(err, box3d.ErrInvalidConfig) {
			t.Fatalf("MotionLockEnableLinearLock(%d) = %v, want ErrInvalidConfig", axis, err)
		}
		if _, err := joint.MotionLockIsLinearLockEnabled(axis); !errors.Is(err, box3d.ErrInvalidConfig) {
			t.Fatalf("MotionLockIsLinearLockEnabled(%d) = %v, want ErrInvalidConfig", axis, err)
		}
	}
	if _, err := joint.RevoluteAngle(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("expected ErrJointTypeMismatch calling RevoluteAngle on MotionLockJoint, got %v", err)
	}
	other := mkBody(box3d.DynamicBody, box3d.Pos{X: 4, Z: 5})
	fDef := box3d.DefaultFilterJointDef()
	fDef.Base.BodyA = anchor
	fDef.Base.BodyB = other
	fJoint, err := w.CreateFilterJoint(fDef)
	if err != nil {
		t.Fatalf("CreateFilterJoint: %v", err)
	}
	if err := fJoint.MotionLockEnableAngularLock(true); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("expected ErrJointTypeMismatch calling MotionLockEnableAngularLock on FilterJoint, got %v", err)
	}
	if _, err := fJoint.MotionLockIsLinearLockEnabled(0); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("expected ErrJointTypeMismatch calling MotionLockIsLinearLockEnabled on FilterJoint, got %v", err)
	}

	// Push along the free X axis and try to tip the body about X: it should slide in X, stay at
	// its Z height under gravity, and stay upright.
	if err := body.ApplyLinearImpulseToCenter(box3d.Vec3{X: 60}, true); err != nil {
		t.Fatalf("ApplyLinearImpulseToCenter: %v", err)
	}
	if err := body.ApplyAngularImpulse(box3d.Vec3{X: 2}, true); err != nil {
		t.Fatalf("ApplyAngularImpulse: %v", err)
	}
	step(60)
	xf, err := body.Transform()
	if err != nil {
		t.Fatalf("Transform: %v", err)
	}
	if math.Abs(float64(xf.P.Z)-5) > 0.02 {
		t.Fatalf("Z-locked body drifted to z = %v, want 5", xf.P.Z)
	}
	if float64(xf.P.X) < 0.5 {
		t.Fatalf("body should slide along the free X axis, got x = %v", xf.P.X)
	}
	if tilt := xf.Q.RotateVector(box3d.Vec3{Z: 1}); tilt.Z < 0.999 {
		t.Fatalf("angular XY lock should keep the body upright, local Z axis is now %+v", tilt)
	}
	if sep, err := joint.LinearSeparation(); err != nil || !(sep >= 0) {
		t.Fatalf("LinearSeparation = %v, %v", sep, err)
	}
	if sep, err := joint.AngularSeparation(); err != nil || math.Abs(float64(sep)) > 0.02 {
		t.Fatalf("AngularSeparation = %v, %v, want about 0", sep, err)
	}

	// Releasing the Z lock lets gravity take over; releasing the angular lock lets it tip.
	if err := joint.MotionLockEnableLinearLock(2, false); err != nil {
		t.Fatalf("MotionLockEnableLinearLock(2, false): %v", err)
	}
	if got, err := joint.MotionLockIsLinearLockEnabled(2); err != nil || got {
		t.Fatalf("MotionLockIsLinearLockEnabled(2) after release = %v, %v, want false", got, err)
	}
	if err := joint.MotionLockEnableAngularLock(false); err != nil {
		t.Fatalf("MotionLockEnableAngularLock(false): %v", err)
	}
	if got, err := joint.MotionLockIsAngularLockEnabled(); err != nil || got {
		t.Fatalf("MotionLockIsAngularLockEnabled after release = %v, %v, want false", got, err)
	}
	if err := body.ApplyAngularImpulse(box3d.Vec3{X: 2}, true); err != nil {
		t.Fatalf("ApplyAngularImpulse: %v", err)
	}
	step(30)
	xf, err = body.Transform()
	if err != nil {
		t.Fatalf("Transform: %v", err)
	}
	if float64(xf.P.Z) > 4.5 {
		t.Fatalf("body should fall once the Z lock is released, got z = %v", xf.P.Z)
	}
	if tilt := xf.Q.RotateVector(box3d.Vec3{Z: 1}); tilt.Z > 0.99 {
		t.Fatalf("body should tip once the angular lock is released, local Z axis is still %+v", tilt)
	}

	// A destroyed joint reports an error instead of reaching upstream asserts.
	if err := joint.Destroy(true); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if err := joint.MotionLockEnableLinearLock(0, true); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("expected ErrInvalidJoint on a destroyed MotionLockJoint, got %v", err)
	}

	step(5)
	if err := w.StopRecording(); err != nil {
		t.Fatalf("StopRecording: %v", err)
	}
	recBytes, err := rec.Bytes()
	if err != nil {
		t.Fatalf("rec.Bytes: %v", err)
	}
	if valid, err := box3d.ValidateReplay(recBytes, 1); err != nil || !valid {
		t.Fatalf("ValidateReplay of the motion-lock scene = %v, %v, want true", valid, err)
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
	dd.DrawShape = func(userShape any, xf box3d.Transform, color box3d.HexColor) {
		shapeDraws++
		if err := w.EnableSleeping(false); errors.Is(err, box3d.ErrWorldLocked) {
			drawMutLockOK = true
		}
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

	// A recording written by Box3D v0.1.0 carries format version 2.2, which this Box3D no longer reads.
	// Every way of opening one must return an error instead of reaching an upstream assert.
	oldHdr := append([]byte(nil), recBytes...)
	binary.LittleEndian.PutUint16(oldHdr[4:6], 2)
	binary.LittleEndian.PutUint16(oldHdr[6:8], 2)
	if _, err := box3d.ValidateReplay(oldHdr, 1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig from ValidateReplay on a v2.2 recording, got %v", err)
	}
	if _, err := box3d.NewRecPlayer(oldHdr, 1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig from NewRecPlayer on a v2.2 recording, got %v", err)
	}
	if _, err := box3d.LoadRecordingFromBytes(oldHdr); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig from LoadRecordingFromBytes on a v2.2 recording, got %v", err)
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
	pdd.DrawShape = func(userShape any, xf box3d.Transform, color box3d.HexColor) {}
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
		{tick: 30, hash: 0x6061b0f8c15bb285},
		{tick: 60, hash: 0x5e29703f979582e4},
		{tick: 120, hash: 0xede33251dfe5543c},
		{tick: 180, hash: 0xfb06db555eda2bf7},
		{tick: 300, hash: 0xaf7389ac848f0160},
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

package box3d_test

import (
	"errors"
	"math"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

// zUpFrame rotates a joint frame so its local Y axis is world +Z, which is what the mover and pogo
// joints treat as "up". Local X stays world +X and local Z becomes world -Y.
func zUpFrame() box3d.Quat {
	return box3d.QuatFromMatrix(box3d.Matrix3{
		CX: box3d.Vec3{X: 1},
		CY: box3d.Vec3{Z: 1},
		CZ: box3d.Vec3{Y: -1},
	})
}

// wheelMountFrame is a tire joint frame B whose X axis (suspension) is world +Z and whose Z axis
// (axle) is world +Y, so the wheel rolls along world X.
func wheelMountFrame() box3d.Quat {
	return box3d.QuatFromMatrix(box3d.Matrix3{
		CX: box3d.Vec3{Z: 1},
		CY: box3d.Vec3{X: 1},
		CZ: box3d.Vec3{Y: 1},
	})
}

func startTestRecording(t *testing.T, w box3d.World) box3d.Recording {
	t.Helper()
	rec, err := box3d.NewRecording(0)
	if err != nil {
		t.Fatalf("NewRecording: %v", err)
	}
	t.Cleanup(func() { _ = rec.Destroy() })
	if err := w.StartRecording(rec); err != nil {
		t.Fatalf("StartRecording: %v", err)
	}
	return rec
}

func stopAndValidateRecording(t *testing.T, w box3d.World, rec box3d.Recording) []byte {
	t.Helper()
	if err := w.StopRecording(); err != nil {
		t.Fatalf("StopRecording: %v", err)
	}
	data, err := rec.Bytes()
	if err != nil {
		t.Fatalf("rec.Bytes: %v", err)
	}
	if valid, err := box3d.ValidateReplay(data, 1); err != nil || !valid {
		t.Fatalf("ValidateReplay = %v, %v, want true", valid, err)
	}
	return data
}

func stepWorld(t *testing.T, w box3d.World, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
}

func mustBody(t *testing.T, w box3d.World, bt box3d.BodyType, p box3d.Pos, mutate func(*box3d.BodyDef)) box3d.Body {
	t.Helper()
	bdef := box3d.DefaultBodyDef()
	bdef.Type = bt
	bdef.Position = p
	bdef.EnableSleep = false
	if mutate != nil {
		mutate(&bdef)
	}
	b, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	return b
}

func TestMoverJoint(t *testing.T) {
	w := newZUpWorld(t, 1)
	rec := startTestRecording(t, w)

	anchor := mustBody(t, w, box3d.StaticBody, box3d.Pos{}, nil)
	body := mustBody(t, w, box3d.DynamicBody, box3d.Pos{Z: 50}, func(d *box3d.BodyDef) { d.FixedRotation = true })
	if _, err := body.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.25)); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}
	mass, err := body.Mass()
	if err != nil || !(mass > 0) {
		t.Fatalf("Mass = %v, %v", mass, err)
	}

	if _, err := w.CreateMoverJoint(box3d.MoverJointDef{}); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("expected ErrUninitializedDef for a zero MoverJointDef, got %v", err)
	}

	def := box3d.DefaultMoverJointDef()
	if def.LinearVelocity != (box3d.Vec3{}) || def.MaxForce != 0 {
		t.Fatalf("DefaultMoverJointDef should be zero velocity and zero force, got %+v", def)
	}
	def.Base.BodyA = anchor
	def.Base.BodyB = body
	def.Base.LocalFrameB.Q = zUpFrame()
	def.LinearVelocity = box3d.Vec3{X: 3, Y: -2}
	def.MaxForce = 1.0e6

	bad := def
	bad.MaxForce = -1
	if _, err := w.CreateMoverJoint(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for a negative MaxForce, got %v", err)
	}
	bad = def
	bad.LinearVelocity.X = float32(math.NaN())
	if _, err := w.CreateMoverJoint(bad); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("expected ErrNonFinite for a NaN LinearVelocity, got %v", err)
	}

	joint, err := w.CreateMoverJoint(def)
	if err != nil {
		t.Fatalf("CreateMoverJoint: %v", err)
	}
	if jt, err := joint.Type(); err != nil || jt != box3d.MoverJoint {
		t.Fatalf("Type = %v, %v, want MoverJoint", jt, err)
	}
	if v, err := joint.MoverLinearVelocity(); err != nil || v != def.LinearVelocity {
		t.Fatalf("MoverLinearVelocity = %+v, %v", v, err)
	}
	if f, err := joint.MoverMaxVelocityForce(); err != nil || f != 1.0e6 {
		t.Fatalf("MoverMaxVelocityForce = %v, %v", f, err)
	}
	if awake, err := joint.IsAwake(); err != nil || !awake {
		t.Fatalf("Joint.IsAwake = %v, %v, want true", awake, err)
	}

	// With a generous force the body reaches the commanded horizontal velocity right away, while
	// the frame's Y axis (world Z here) stays free, so it still falls under gravity.
	stepWorld(t, w, 30)
	v, err := body.LinearVelocity()
	if err != nil {
		t.Fatalf("LinearVelocity: %v", err)
	}
	if math.Abs(float64(v.X)-3) > 0.02 || math.Abs(float64(v.Y)+2) > 0.02 {
		t.Fatalf("mover should drive the horizontal velocity to (3, -2), got %+v", v)
	}
	if wantVz := -9.81 * 0.5; math.Abs(float64(v.Z)-wantVz) > 0.1 {
		t.Fatalf("mover must leave the up axis free: vz = %v, want about %v", v.Z, wantVz)
	}

	// Under a force cap the body can only accelerate at MaxForce / mass.
	if err := body.SetLinearVelocity(box3d.Vec3{}); err != nil {
		t.Fatalf("SetLinearVelocity: %v", err)
	}
	const accel = 2.0
	if err := joint.MoverSetMaxVelocityForce(mass * accel); err != nil {
		t.Fatalf("MoverSetMaxVelocityForce: %v", err)
	}
	if err := joint.MoverSetLinearVelocity(box3d.Vec3{X: 100}); err != nil {
		t.Fatalf("MoverSetLinearVelocity: %v", err)
	}
	stepWorld(t, w, 60)
	v, err = body.LinearVelocity()
	if err != nil {
		t.Fatalf("LinearVelocity: %v", err)
	}
	if math.Abs(float64(v.X)-accel) > 0.05*accel {
		t.Fatalf("force-capped mover should reach vx = %v after 1 s, got %v", accel, v.X)
	}
	if f, err := joint.ConstraintForce(); err != nil || math.Abs(float64(f.X)-float64(mass)*accel) > 0.05*float64(mass)*accel {
		t.Fatalf("ConstraintForce = %+v, %v, want about %v along X", f, err, mass*accel)
	}

	// Invalid inputs, cross-type calls and stale handles return errors.
	if err := joint.MoverSetMaxVelocityForce(-1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("MoverSetMaxVelocityForce(-1) = %v, want ErrInvalidConfig", err)
	}
	if err := joint.MoverSetMaxVelocityForce(float32(math.Inf(1))); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("MoverSetMaxVelocityForce(+Inf) = %v, want ErrNonFinite", err)
	}
	if err := joint.MoverSetLinearVelocity(box3d.Vec3{Y: float32(math.NaN())}); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("MoverSetLinearVelocity(NaN) = %v, want ErrNonFinite", err)
	}
	if _, err := joint.PogoRestLength(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("PogoRestLength on a MoverJoint = %v, want ErrJointTypeMismatch", err)
	}
	if err := joint.TireSetBrakeForce(1); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("TireSetBrakeForce on a MoverJoint = %v, want ErrJointTypeMismatch", err)
	}
	if err := joint.Destroy(true); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if _, err := joint.MoverLinearVelocity(); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("MoverLinearVelocity on a destroyed joint = %v, want ErrInvalidJoint", err)
	}
	if err := joint.MoverSetMaxVelocityForce(1); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("MoverSetMaxVelocityForce on a destroyed joint = %v, want ErrInvalidJoint", err)
	}
	if _, err := joint.IsAwake(); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("IsAwake on a destroyed joint = %v, want ErrInvalidJoint", err)
	}

	stepWorld(t, w, 2)
	stopAndValidateRecording(t, w, rec)
}

func TestPogoJoint(t *testing.T) {
	w := newZUpWorld(t, 1)
	ground := addStaticGround(t, w)
	rec := startTestRecording(t, w)

	const restLength = 1.0
	char := mustBody(t, w, box3d.DynamicBody, box3d.Pos{Z: 1.3}, func(d *box3d.BodyDef) { d.FixedRotation = true })
	if _, err := char.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.25)); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}
	mass, err := char.Mass()
	if err != nil || !(mass > 0) {
		t.Fatalf("Mass = %v, %v", mass, err)
	}
	weight := float64(mass) * 9.81

	hitLocal, err := ground.LocalPoint(box3d.Pos{})
	if err != nil {
		t.Fatalf("LocalPoint: %v", err)
	}

	if _, err := w.CreatePogoJoint(box3d.PogoJointDef{}); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("expected ErrUninitializedDef for a zero PogoJointDef, got %v", err)
	}
	def := box3d.DefaultPogoJointDef()
	if def.Normal != (box3d.Vec3{Y: 1}) || def.Hertz != 0 || def.MaxCompressionForce != 0 {
		t.Fatalf("unexpected DefaultPogoJointDef: %+v", def)
	}
	def.Base.BodyA = ground
	def.Base.BodyB = char
	def.Base.LocalFrameA.P = hitLocal
	def.Base.LocalFrameB.Q = zUpFrame()
	def.Base.CollideConnected = true
	def.Normal = box3d.Vec3{Z: 1}
	def.RestLength = restLength
	def.Hertz = 5
	def.DampingRatio = 1
	def.MaxCompressionForce = float32(10 * weight)
	def.MaxTensionForce = float32(5 * weight)

	bad := def
	bad.Normal = box3d.Vec3{Z: 2}
	if _, err := w.CreatePogoJoint(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for a non-unit Normal, got %v", err)
	}
	bad = def
	bad.RestLength = -1
	if _, err := w.CreatePogoJoint(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for a negative RestLength, got %v", err)
	}
	bad = def
	bad.MaxTensionForce = float32(math.NaN())
	if _, err := w.CreatePogoJoint(bad); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("expected ErrNonFinite for a NaN MaxTensionForce, got %v", err)
	}
	bad = def
	bad.Impulse = 1.0e17
	if _, err := w.CreatePogoJoint(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for an Impulse far beyond the body's mass, got %v", err)
	}

	joint, err := w.CreatePogoJoint(def)
	if err != nil {
		t.Fatalf("CreatePogoJoint: %v", err)
	}
	if jt, err := joint.Type(); err != nil || jt != box3d.PogoJoint {
		t.Fatalf("Type = %v, %v, want PogoJoint", jt, err)
	}
	if n, err := joint.PogoNormal(); err != nil || n != (box3d.Vec3{Z: 1}) {
		t.Fatalf("PogoNormal = %+v, %v", n, err)
	}
	if l, err := joint.PogoCurrentLength(); err != nil || math.Abs(float64(l)-1.3) > 1e-4 {
		t.Fatalf("PogoCurrentLength before stepping = %v, %v, want 1.3", l, err)
	}

	// The pogo pulls the character down to its rest length above the contact point and then
	// carries its weight.
	stepWorld(t, w, 240)
	p, err := char.Position()
	if err != nil {
		t.Fatalf("Position: %v", err)
	}
	if math.Abs(float64(p.Z)-restLength) > 0.01 {
		t.Fatalf("pogo should hold the character at z = %v, got %v", restLength, p.Z)
	}
	if l, err := joint.PogoCurrentLength(); err != nil || math.Abs(float64(l)-restLength) > 0.01 {
		t.Fatalf("PogoCurrentLength = %v, %v, want %v", l, err, restLength)
	}
	if f, err := joint.ConstraintForce(); err != nil || math.Abs(float64(f.Z)-weight) > 0.03*weight {
		t.Fatalf("ConstraintForce = %+v, %v, want about %v along Z", f, err, weight)
	}
	// The impulse is accumulated per sub-step: weight * (1/60) / 4.
	if imp, err := joint.PogoImpulse(); err != nil || math.Abs(float64(imp)-weight/240) > 0.03*weight/240 {
		t.Fatalf("PogoImpulse = %v, %v, want about %v", imp, err, weight/240)
	}
	if s, err := joint.PogoCurrentSpeed(); err != nil || math.Abs(float64(s)) > 0.01 {
		t.Fatalf("PogoCurrentSpeed at rest = %v, %v, want about 0", s, err)
	}

	// Getters and setters round-trip.
	if err := joint.PogoSetSpringHertz(8); err != nil {
		t.Fatalf("PogoSetSpringHertz: %v", err)
	}
	if h, err := joint.PogoSpringHertz(); err != nil || h != 8 {
		t.Fatalf("PogoSpringHertz = %v, %v", h, err)
	}
	if err := joint.PogoSetSpringDampingRatio(0.7); err != nil {
		t.Fatalf("PogoSetSpringDampingRatio: %v", err)
	}
	if d, err := joint.PogoSpringDampingRatio(); err != nil || d != 0.7 {
		t.Fatalf("PogoSpringDampingRatio = %v, %v", d, err)
	}
	if c, err := joint.PogoMaxCompressionForce(); err != nil || c != def.MaxCompressionForce {
		t.Fatalf("PogoMaxCompressionForce = %v, %v", c, err)
	}
	if tn, err := joint.PogoMaxTensionForce(); err != nil || tn != def.MaxTensionForce {
		t.Fatalf("PogoMaxTensionForce = %v, %v", tn, err)
	}

	// With no tension allowed the pogo cannot pull, so the character can jump away freely.
	if err := joint.PogoSetMaxTensionForce(0); err != nil {
		t.Fatalf("PogoSetMaxTensionForce(0): %v", err)
	}
	if err := char.SetLinearVelocity(box3d.Vec3{Z: 3}); err != nil {
		t.Fatalf("SetLinearVelocity: %v", err)
	}
	stepWorld(t, w, 12)
	p, _ = char.Position()
	if float64(p.Z) < restLength+0.3 {
		t.Fatalf("with zero tension the character should leave the ground, got z = %v", p.Z)
	}

	// With tension the pogo pulls the character back and keeps it glued to its rest length.
	if err := joint.PogoSetMaxTensionForce(float32(50 * weight)); err != nil {
		t.Fatalf("PogoSetMaxTensionForce: %v", err)
	}
	stepWorld(t, w, 240)
	p, _ = char.Position()
	if math.Abs(float64(p.Z)-restLength) > 0.01 {
		t.Fatalf("tension should pull the character back to z = %v, got %v", restLength, p.Z)
	}
	if err := char.SetLinearVelocity(box3d.Vec3{Z: 3}); err != nil {
		t.Fatalf("SetLinearVelocity: %v", err)
	}
	stepWorld(t, w, 12)
	p, _ = char.Position()
	if float64(p.Z) > restLength+0.1 {
		t.Fatalf("with tension the pogo should hold the character down, got z = %v", p.Z)
	}
	stepWorld(t, w, 120)

	// A shorter rest length lowers the character; a compression cap below its weight drops it.
	if err := joint.PogoSetRestLength(0.6); err != nil {
		t.Fatalf("PogoSetRestLength: %v", err)
	}
	if l, err := joint.PogoRestLength(); err != nil || l != 0.6 {
		t.Fatalf("PogoRestLength = %v, %v", l, err)
	}
	stepWorld(t, w, 240)
	p, _ = char.Position()
	if math.Abs(float64(p.Z)-0.6) > 0.01 {
		t.Fatalf("character should settle at the new rest length 0.6, got z = %v", p.Z)
	}
	if err := joint.PogoSetMaxTensionForce(0); err != nil {
		t.Fatalf("PogoSetMaxTensionForce(0): %v", err)
	}
	if err := joint.PogoSetMaxCompressionForce(float32(0.5 * weight)); err != nil {
		t.Fatalf("PogoSetMaxCompressionForce: %v", err)
	}
	stepWorld(t, w, 120)
	p, _ = char.Position()
	if math.Abs(float64(p.Z)-0.25) > 0.02 {
		t.Fatalf("a pogo weaker than gravity should let the sphere rest on the ground at z = 0.25, got %v", p.Z)
	}

	// Invalid inputs, cross-type calls and stale handles return errors.
	if err := joint.PogoSetNormal(box3d.Vec3{Z: 2}); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("PogoSetNormal(non-unit) = %v, want ErrInvalidConfig", err)
	}
	if err := joint.PogoSetNormal(box3d.Vec3{X: float32(math.NaN())}); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("PogoSetNormal(NaN) = %v, want ErrNonFinite", err)
	}
	tilted := box3d.Vec3{X: 0.6, Z: 0.8}
	if err := joint.PogoSetNormal(tilted); err != nil {
		t.Fatalf("PogoSetNormal(unit): %v", err)
	}
	if n, err := joint.PogoNormal(); err != nil || n != tilted {
		t.Fatalf("PogoNormal = %+v, %v, want %+v", n, err, tilted)
	}
	for name, call := range map[string]func(float32) error{
		"PogoSetRestLength":          joint.PogoSetRestLength,
		"PogoSetSpringHertz":         joint.PogoSetSpringHertz,
		"PogoSetSpringDampingRatio":  joint.PogoSetSpringDampingRatio,
		"PogoSetMaxTensionForce":     joint.PogoSetMaxTensionForce,
		"PogoSetMaxCompressionForce": joint.PogoSetMaxCompressionForce,
	} {
		if err := call(-1); !errors.Is(err, box3d.ErrInvalidConfig) {
			t.Fatalf("%s(-1) = %v, want ErrInvalidConfig", name, err)
		}
		if err := call(float32(math.NaN())); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("%s(NaN) = %v, want ErrNonFinite", name, err)
		}
	}
	if _, err := joint.MoverLinearVelocity(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("MoverLinearVelocity on a PogoJoint = %v, want ErrJointTypeMismatch", err)
	}
	if _, err := joint.TireIsSaturated(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("TireIsSaturated on a PogoJoint = %v, want ErrJointTypeMismatch", err)
	}

	// Recreating the joint carries the spring state forward through the seed fields.
	if err := joint.Destroy(true); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if _, err := joint.PogoImpulse(); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("PogoImpulse on a destroyed joint = %v, want ErrInvalidJoint", err)
	}
	if err := joint.PogoSetRestLength(1); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("PogoSetRestLength on a destroyed joint = %v, want ErrInvalidJoint", err)
	}
	seeded := def
	seeded.Impulse = float32(weight / 240)
	seeded.Velocity = -0.125
	joint2, err := w.CreatePogoJoint(seeded)
	if err != nil {
		t.Fatalf("CreatePogoJoint(seeded): %v", err)
	}
	if imp, err := joint2.PogoImpulse(); err != nil || imp != seeded.Impulse {
		t.Fatalf("seeded PogoImpulse = %v, %v, want %v", imp, err, seeded.Impulse)
	}
	if s, err := joint2.PogoCurrentSpeed(); err != nil || s != seeded.Velocity {
		t.Fatalf("seeded PogoCurrentSpeed = %v, %v, want %v", s, err, seeded.Velocity)
	}

	stepWorld(t, w, 5)
	stopAndValidateRecording(t, w, rec)
}

type testWheel struct {
	mount box3d.Vec3
	joint box3d.Joint
}

func TestTireJoint(t *testing.T) {
	w := newZUpWorld(t, 1)
	ground := addStaticGround(t, w)
	rec := startTestRecording(t, w)

	const (
		radius     = 0.3
		restLength = 0.3
		hertz      = 4.0
	)
	chassis := mustBody(t, w, box3d.DynamicBody, box3d.Pos{Z: 0.75}, nil)
	if _, err := chassis.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(1.0, 0.5, 0.1)); err != nil {
		t.Fatalf("CreateBoxShape: %v", err)
	}
	mass, err := chassis.Mass()
	if err != nil || !(mass > 0) {
		t.Fatalf("Mass = %v, %v", mass, err)
	}
	weight := float64(mass) * 9.81

	if _, err := w.CreateTireJoint(box3d.TireJointDef{}); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("expected ErrUninitializedDef for a zero TireJointDef, got %v", err)
	}
	base := box3d.DefaultTireJointDef()
	if base.Radius != 0.5 || base.MaxSuspensionLength != 0.1 || base.RestLength != 0.1 || base.SuspensionHertz != 2 ||
		base.LateralFriction != 0.8 || base.RollingFriction != 0.8 || base.RollingResistance != 0.02 ||
		base.MaxSuspensionForce != math.MaxFloat32 || base.Normal != (box3d.Vec3{Y: 1}) {
		t.Fatalf("unexpected DefaultTireJointDef: %+v", base)
	}

	// The caller plays the role of the wheel cast: the ground is the plane z = 0, so the contact
	// under each wheel is the mount point dropped onto that plane.
	contactUnder := func(mount box3d.Vec3) box3d.Vec3 {
		t.Helper()
		wp, err := chassis.WorldPoint(mount)
		if err != nil {
			t.Fatalf("WorldPoint: %v", err)
		}
		wp.Z = 0
		lp, err := ground.LocalPoint(wp)
		if err != nil {
			t.Fatalf("LocalPoint: %v", err)
		}
		return lp
	}
	makeDef := func(mount box3d.Vec3) box3d.TireJointDef {
		def := box3d.DefaultTireJointDef()
		def.Base.BodyA = ground
		def.Base.BodyB = chassis
		def.Base.LocalFrameA.P = contactUnder(mount)
		def.Base.LocalFrameB.P = mount
		def.Base.LocalFrameB.Q = wheelMountFrame()
		def.Base.CollideConnected = true
		def.Normal = box3d.Vec3{Z: 1}
		def.Radius = radius
		def.HalfWidth = 0.1
		def.MaxSuspensionLength = restLength
		def.RestLength = restLength
		def.SuspensionHertz = hertz
		def.SuspensionDampingRatio = 1
		def.BumpDampingRatio = 1
		return def
	}

	first := makeDef(box3d.Vec3{X: 0.8, Y: 0.9, Z: -0.1})
	bad := first
	bad.Normal = box3d.Vec3{Z: 0.5}
	if _, err := w.CreateTireJoint(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for a non-unit Normal, got %v", err)
	}
	bad = first
	bad.HalfWidth = radius + 0.1
	if _, err := w.CreateTireJoint(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for HalfWidth > Radius, got %v", err)
	}
	bad = first
	bad.LateralFriction = -0.1
	if _, err := w.CreateTireJoint(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for a negative LateralFriction, got %v", err)
	}
	bad = first
	bad.BumpStopHertz = float32(math.Inf(1))
	if _, err := w.CreateTireJoint(bad); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("expected ErrNonFinite for an infinite BumpStopHertz, got %v", err)
	}
	bad = first
	bad.SuspensionImpulse = 1.0e17
	if _, err := w.CreateTireJoint(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for a SuspensionImpulse far beyond the chassis mass, got %v", err)
	}

	// The track is wide enough that the sideways slide below cannot roll the chassis over.
	wheels := []*testWheel{
		{mount: box3d.Vec3{X: 0.8, Y: 0.9, Z: -0.1}},
		{mount: box3d.Vec3{X: 0.8, Y: -0.9, Z: -0.1}},
		{mount: box3d.Vec3{X: -0.8, Y: 0.9, Z: -0.1}},
		{mount: box3d.Vec3{X: -0.8, Y: -0.9, Z: -0.1}},
	}
	for _, wh := range wheels {
		j, err := w.CreateTireJoint(makeDef(wh.mount))
		if err != nil {
			t.Fatalf("CreateTireJoint: %v", err)
		}
		wh.joint = j
	}
	if jt, err := wheels[0].joint.Type(); err != nil || jt != box3d.TireJoint {
		t.Fatalf("Type = %v, %v, want TireJoint", jt, err)
	}
	if n, err := wheels[0].joint.TireNormal(); err != nil || n != (box3d.Vec3{Z: 1}) {
		t.Fatalf("TireNormal = %+v, %v", n, err)
	}

	drive := func(n int) {
		t.Helper()
		for i := 0; i < n; i++ {
			for _, wh := range wheels {
				if err := wh.joint.TireSetContact(contactUnder(wh.mount), box3d.Vec3{Z: 1}); err != nil {
					t.Fatalf("TireSetContact: %v", err)
				}
			}
			stepWorld(t, w, 1)
		}
	}

	// The four tires carry the chassis, a quarter of the weight each. Each suspension is a soft
	// constraint with stiffness m_eff * omega^2, where m_eff is the chassis mass seen at that wheel
	// along the normal, so it settles load / stiffness short of its rest length.
	drive(300)
	inertia, err := chassis.LocalRotationalInertia()
	if err != nil {
		t.Fatalf("LocalRotationalInertia: %v", err)
	}
	mount := wheels[0].mount
	invEffMass := 1/float64(mass) + float64(mount.Y*mount.Y)/float64(inertia.CX.X) + float64(mount.X*mount.X)/float64(inertia.CY.Y)
	deflection := (weight / 4) * invEffMass / math.Pow(2*math.Pi*hertz, 2)
	wantLength := restLength - deflection
	var normalSum float64
	for i, wh := range wheels {
		l, err := wh.joint.TireSuspensionLength()
		if err != nil || math.Abs(float64(l)-wantLength) > 0.003 {
			t.Fatalf("wheel %d TireSuspensionLength = %v, %v, want about %v", i, l, err, wantLength)
		}
		nf, err := wh.joint.TireNormalForce()
		if err != nil || !(nf > 0) {
			t.Fatalf("wheel %d TireNormalForce = %v, %v", i, nf, err)
		}
		normalSum += float64(nf)
		si, err := wh.joint.TireSuspensionImpulse()
		if err != nil || !(si > 0) {
			t.Fatalf("wheel %d TireSuspensionImpulse = %v, %v", i, si, err)
		}
		if sat, err := wh.joint.TireIsSaturated(); err != nil || sat {
			t.Fatalf("wheel %d TireIsSaturated at rest = %v, %v, want false", i, sat, err)
		}
	}
	if math.Abs(normalSum-weight) > 0.03*weight {
		t.Fatalf("tire normal forces sum to %v, want the chassis weight %v", normalSum, weight)
	}
	p, err := chassis.Position()
	if err != nil {
		t.Fatalf("Position: %v", err)
	}
	if wantZ := radius + wantLength + 0.1; math.Abs(float64(p.Z)-wantZ) > 0.01 {
		t.Fatalf("chassis should ride at z = %v, got %v", wantZ, p.Z)
	}

	// Rolling forward is nearly free: only the small rolling resistance slows the chassis.
	if err := chassis.SetLinearVelocity(box3d.Vec3{X: 5}); err != nil {
		t.Fatalf("SetLinearVelocity: %v", err)
	}
	drive(60)
	v, err := chassis.LinearVelocity()
	if err != nil {
		t.Fatalf("LinearVelocity: %v", err)
	}
	if wantVx := 5 - 0.02*9.81; math.Abs(float64(v.X)-wantVx) > 0.1 {
		t.Fatalf("free rolling should only lose the rolling resistance: vx = %v, want about %v", v.X, wantVx)
	}

	// Braking adds a deceleration of the total brake force over the mass.
	const brakeDecel = 3.0
	for _, wh := range wheels {
		if err := wh.joint.TireSetBrakeForce(mass * brakeDecel / 4); err != nil {
			t.Fatalf("TireSetBrakeForce: %v", err)
		}
	}
	if f, err := wheels[0].joint.TireBrakeForce(); err != nil || f != mass*brakeDecel/4 {
		t.Fatalf("TireBrakeForce = %v, %v", f, err)
	}
	before := float64(v.X)
	drive(30)
	v, _ = chassis.LinearVelocity()
	if wantDrop := (brakeDecel + 0.02*9.81) * 0.5; math.Abs((before-float64(v.X))-wantDrop) > 0.15 {
		t.Fatalf("braking for 0.5 s should shed about %v m/s, shed %v", wantDrop, before-float64(v.X))
	}
	if rf, err := wheels[0].joint.TireRollingForce(); err != nil || rf == 0 {
		t.Fatalf("TireRollingForce while braking = %v, %v, want non-zero", rf, err)
	}
	if ri, err := wheels[0].joint.TireRollingImpulse(); err != nil || ri == 0 {
		t.Fatalf("TireRollingImpulse while braking = %v, %v, want non-zero", ri, err)
	}
	for _, wh := range wheels {
		if err := wh.joint.TireSetBrakeForce(float32(100 * weight)); err != nil {
			t.Fatalf("TireSetBrakeForce: %v", err)
		}
	}
	drive(120)
	v, _ = chassis.LinearVelocity()
	if math.Abs(float64(v.X)) > 0.05 {
		t.Fatalf("locked brakes should stop the chassis, vx = %v", v.X)
	}

	// A sideways shove saturates the tires, which slide until lateral friction stops the chassis.
	if err := chassis.SetLinearVelocity(box3d.Vec3{Y: 4}); err != nil {
		t.Fatalf("SetLinearVelocity: %v", err)
	}
	drive(2)
	if sat, err := wheels[0].joint.TireIsSaturated(); err != nil || !sat {
		t.Fatalf("TireIsSaturated while sliding sideways = %v, %v, want true", sat, err)
	}
	if lf, err := wheels[0].joint.TireLateralForce(); err != nil || lf == 0 {
		t.Fatalf("TireLateralForce while sliding = %v, %v, want non-zero", lf, err)
	}
	if li, err := wheels[0].joint.TireLateralImpulse(); err != nil || li == 0 {
		t.Fatalf("TireLateralImpulse while sliding = %v, %v, want non-zero", li, err)
	}
	drive(120)
	v, _ = chassis.LinearVelocity()
	if math.Abs(float64(v.Y)) > 0.05 {
		t.Fatalf("lateral friction should stop the sideways slide, vy = %v", v.Y)
	}
	if st, err := wheels[0].joint.TireStopImpulse(); err != nil || st != 0 {
		t.Fatalf("TireStopImpulse without bottoming out = %v, %v, want 0", st, err)
	}

	// Invalid inputs, cross-type calls and stale handles return errors.
	j0 := wheels[0].joint
	if err := j0.TireSetContact(contactUnder(wheels[0].mount), box3d.Vec3{Z: 1.5}); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("TireSetContact(non-unit normal) = %v, want ErrInvalidConfig", err)
	}
	if err := j0.TireSetContact(box3d.Vec3{X: float32(math.NaN())}, box3d.Vec3{Z: 1}); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("TireSetContact(NaN point) = %v, want ErrNonFinite", err)
	}
	if err := j0.TireSetBrakeForce(-1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("TireSetBrakeForce(-1) = %v, want ErrInvalidConfig", err)
	}
	if err := j0.TireSetBrakeForce(float32(math.NaN())); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("TireSetBrakeForce(NaN) = %v, want ErrNonFinite", err)
	}
	if _, err := j0.PogoImpulse(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("PogoImpulse on a TireJoint = %v, want ErrJointTypeMismatch", err)
	}
	if _, err := j0.WheelSpinSpeed(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("WheelSpinSpeed on a TireJoint = %v, want ErrJointTypeMismatch", err)
	}

	// When the ground body changes the joint is recreated, carrying its impulses forward.
	susp, _ := j0.TireSuspensionImpulse()
	lat, _ := j0.TireLateralImpulse()
	roll, _ := j0.TireRollingImpulse()
	if err := j0.Destroy(true); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if _, err := j0.TireNormalForce(); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("TireNormalForce on a destroyed joint = %v, want ErrInvalidJoint", err)
	}
	if err := j0.TireSetContact(box3d.Vec3{}, box3d.Vec3{Z: 1}); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("TireSetContact on a destroyed joint = %v, want ErrInvalidJoint", err)
	}
	carry := makeDef(wheels[0].mount)
	carry.SuspensionImpulse = susp
	carry.LateralImpulse = lat
	carry.RollingImpulse = roll
	wheels[0].joint, err = w.CreateTireJoint(carry)
	if err != nil {
		t.Fatalf("CreateTireJoint(carry): %v", err)
	}
	if got, err := wheels[0].joint.TireSuspensionImpulse(); err != nil || got != susp {
		t.Fatalf("carried TireSuspensionImpulse = %v, %v, want %v", got, err, susp)
	}
	drive(30)
	xf, err := chassis.Transform()
	if err != nil {
		t.Fatalf("Transform: %v", err)
	}
	if wantZ := radius + wantLength + 0.1; math.Abs(float64(xf.P.Z)-wantZ) > 0.01 {
		t.Fatalf("chassis should keep riding at z = %v after the joint swap, got %v", wantZ, xf.P.Z)
	}
	if up := xf.Q.RotateVector(box3d.Vec3{Z: 1}); up.Z < 0.999 {
		t.Fatalf("chassis should still be upright, its up axis is %+v", up)
	}

	stopAndValidateRecording(t, w, rec)
}

func TestRevoluteMaxSpringTorque(t *testing.T) {
	w := newZUpWorld(t, 1)
	rec := startTestRecording(t, w)

	def0 := box3d.DefaultRevoluteJointDef()
	if def0.MaxSpringTorque != math.MaxFloat32 {
		t.Fatalf("DefaultRevoluteJointDef.MaxSpringTorque = %v, want MaxFloat32", def0.MaxSpringTorque)
	}

	anchor := mustBody(t, w, box3d.StaticBody, box3d.Pos{}, nil)
	// spin measures the angular speed about the hinge (the frame Z axis, world Z here) reached after applying a constant
	// torque for half a second against a stiff spring capped at maxSpringTorque.
	const torque = 40.0
	spin := func(x float64, maxSpringTorque float32) (float64, box3d.Joint) {
		t.Helper()
		body := mustBody(t, w, box3d.DynamicBody, box3d.Pos{X: box3d.PosScalar(x), Z: 5}, func(d *box3d.BodyDef) { d.GravityScale = 0 })
		if _, err := body.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(0.4, 0.4, 0.2)); err != nil {
			t.Fatalf("CreateBoxShape: %v", err)
		}
		def := box3d.DefaultRevoluteJointDef()
		def.Base.BodyA = anchor
		def.Base.BodyB = body
		def.Base.LocalFrameA.P = box3d.Vec3{X: float32(x), Z: 5}
		def.EnableSpring = true
		def.Hertz = 30
		def.DampingRatio = 1
		def.MaxSpringTorque = maxSpringTorque
		j, err := w.CreateRevoluteJoint(def)
		if err != nil {
			t.Fatalf("CreateRevoluteJoint: %v", err)
		}
		for i := 0; i < 30; i++ {
			if err := body.ApplyTorque(box3d.Vec3{Z: torque}, true); err != nil {
				t.Fatalf("ApplyTorque: %v", err)
			}
			stepWorld(t, w, 1)
		}
		av, err := body.AngularVelocity()
		if err != nil {
			t.Fatalf("AngularVelocity: %v", err)
		}
		return float64(av.Z), j
	}

	free, jFree := spin(0, 0)
	half, jHalf := spin(4, torque/2)
	held, jHeld := spin(8, math.MaxFloat32)
	if !(free > 0.5) {
		t.Fatalf("with a zero spring cap the torque should spin the body freely, got %v rad/s", free)
	}
	if math.Abs(half/free-0.5) > 0.05 {
		t.Fatalf("a spring capped at half the applied torque should halve the spin-up: %v vs %v rad/s", half, free)
	}
	if math.Abs(held) > 0.02*free {
		t.Fatalf("an uncapped stiff spring should hold the body, got %v rad/s", held)
	}
	if got, err := jHalf.RevoluteMaxSpringTorque(); err != nil || got != torque/2 {
		t.Fatalf("RevoluteMaxSpringTorque = %v, %v, want %v", got, err, torque/2)
	}
	if got, err := jHeld.RevoluteMaxSpringTorque(); err != nil || got != math.MaxFloat32 {
		t.Fatalf("RevoluteMaxSpringTorque = %v, %v, want MaxFloat32", got, err)
	}
	if err := jFree.RevoluteSetMaxSpringTorque(12.5); err != nil {
		t.Fatalf("RevoluteSetMaxSpringTorque: %v", err)
	}
	if got, err := jFree.RevoluteMaxSpringTorque(); err != nil || got != 12.5 {
		t.Fatalf("RevoluteMaxSpringTorque after set = %v, %v, want 12.5", got, err)
	}
	if err := jFree.RevoluteSetMaxSpringTorque(-1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("RevoluteSetMaxSpringTorque(-1) = %v, want ErrInvalidConfig", err)
	}
	if err := jFree.RevoluteSetMaxSpringTorque(float32(math.NaN())); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("RevoluteSetMaxSpringTorque(NaN) = %v, want ErrNonFinite", err)
	}
	badDef := box3d.DefaultRevoluteJointDef()
	badDef.Base.BodyA = anchor
	badDef.Base.BodyB, _ = jFree.BodyB()
	badDef.MaxSpringTorque = -5
	if _, err := w.CreateRevoluteJoint(badDef); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for a negative MaxSpringTorque, got %v", err)
	}

	// The cap is a revolute property only.
	wDef := box3d.DefaultWeldJointDef()
	wDef.Base.BodyA = anchor
	wDef.Base.BodyB = mustBody(t, w, box3d.DynamicBody, box3d.Pos{X: 12, Z: 5}, nil)
	weld, err := w.CreateWeldJoint(wDef)
	if err != nil {
		t.Fatalf("CreateWeldJoint: %v", err)
	}
	if _, err := weld.RevoluteMaxSpringTorque(); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("RevoluteMaxSpringTorque on a WeldJoint = %v, want ErrJointTypeMismatch", err)
	}
	if err := weld.RevoluteSetMaxSpringTorque(1); !errors.Is(err, box3d.ErrJointTypeMismatch) {
		t.Fatalf("RevoluteSetMaxSpringTorque on a WeldJoint = %v, want ErrJointTypeMismatch", err)
	}

	stepWorld(t, w, 2)
	stopAndValidateRecording(t, w, rec)
}

func TestJointIsAwake(t *testing.T) {
	w := newZUpWorld(t, 1)
	anchor := mustBody(t, w, box3d.StaticBody, box3d.Pos{}, nil)
	body := mustBody(t, w, box3d.DynamicBody, box3d.Pos{Z: 2}, func(d *box3d.BodyDef) { d.EnableSleep = true })
	if _, err := body.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.25)); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}
	def := box3d.DefaultWeldJointDef()
	def.Base.BodyA = anchor
	def.Base.BodyB = body
	def.Base.LocalFrameA.P = box3d.Vec3{Z: 2}
	joint, err := w.CreateWeldJoint(def)
	if err != nil {
		t.Fatalf("CreateWeldJoint: %v", err)
	}
	if awake, err := joint.IsAwake(); err != nil || !awake {
		t.Fatalf("IsAwake on a fresh joint = %v, %v, want true", awake, err)
	}
	stepWorld(t, w, 2)
	if err := body.SetAwake(false); err != nil {
		t.Fatalf("SetAwake(false): %v", err)
	}
	if awake, err := joint.IsAwake(); err != nil || awake {
		t.Fatalf("IsAwake after putting the body to sleep = %v, %v, want false", awake, err)
	}
	if err := joint.WakeBodies(); err != nil {
		t.Fatalf("WakeBodies: %v", err)
	}
	if awake, err := joint.IsAwake(); err != nil || !awake {
		t.Fatalf("IsAwake after WakeBodies = %v, %v, want true", awake, err)
	}
	if _, err := (box3d.Joint{}).IsAwake(); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("IsAwake on a zero Joint = %v, want ErrInvalidJoint", err)
	}
	if err := joint.Destroy(true); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if _, err := joint.IsAwake(); !errors.Is(err, box3d.ErrInvalidJoint) {
		t.Fatalf("IsAwake on a destroyed joint = %v, want ErrInvalidJoint", err)
	}
}

func TestRecPlayerSubStepFrame(t *testing.T) {
	w := newZUpWorld(t, 1)
	rec := startTestRecording(t, w)

	drop := func(x float64) {
		t.Helper()
		b := mustBody(t, w, box3d.DynamicBody, box3d.Pos{X: box3d.PosScalar(x), Z: 5}, nil)
		if _, err := b.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.25)); err != nil {
			t.Fatalf("CreateSphereShape: %v", err)
		}
	}
	// Frame 1 creates a body, frames 2-3 do not, frame 4 creates another, frame 5 does not.
	drop(0)
	stepWorld(t, w, 3)
	drop(2)
	stepWorld(t, w, 2)
	data := stopAndValidateRecording(t, w, rec)

	player, err := box3d.NewRecPlayer(data, 1)
	if err != nil {
		t.Fatalf("NewRecPlayer: %v", err)
	}
	defer func() { _ = player.Destroy() }()

	expect := func(label string, wantFrame int, wantPre bool, wantBodies int) {
		t.Helper()
		frame, err := player.Frame()
		if err != nil || frame != wantFrame {
			t.Fatalf("%s: Frame = %d, %v, want %d", label, frame, err, wantFrame)
		}
		pre, err := player.IsAtPreStep()
		if err != nil || pre != wantPre {
			t.Fatalf("%s: IsAtPreStep = %v, %v, want %v", label, pre, err, wantPre)
		}
		pw, err := player.World()
		if err != nil {
			t.Fatalf("%s: World: %v", label, err)
		}
		c, err := pw.Counters()
		if err != nil || c.BodyCount != wantBodies {
			t.Fatalf("%s: replay world BodyCount = %d, %v, want %d", label, c.BodyCount, err, wantBodies)
		}
	}
	sub := func() {
		t.Helper()
		if err := player.SubStepFrame(); err != nil {
			t.Fatalf("SubStepFrame: %v", err)
		}
	}
	firstBodyZ := func() float64 {
		t.Helper()
		b, err := player.Body(0)
		if err != nil {
			t.Fatalf("player.Body(0): %v", err)
		}
		p, err := b.Position()
		if err != nil {
			t.Fatalf("Position: %v", err)
		}
		return float64(p.Z)
	}

	expect("start", 0, false, 0)
	// The first sub-step creates the body and pauses before the world step, so the body can be
	// seen at its creation pose.
	sub()
	expect("frame 1 pre-step", 0, true, 1)
	if z := firstBodyZ(); z != 5 {
		t.Fatalf("at the pre-step pause the body should still be at its creation height 5, got %v", z)
	}
	sub()
	expect("frame 1 stepped", 1, false, 1)
	if z := firstBodyZ(); !(z < 5) {
		t.Fatalf("after the step the body should have started falling, got z = %v", z)
	}
	// Frames that create no body step in a single call.
	sub()
	expect("frame 2", 2, false, 1)
	sub()
	expect("frame 3", 3, false, 1)
	// Frame 4 creates the second body: pause again, then finish it with a full StepFrame.
	sub()
	expect("frame 4 pre-step", 3, true, 2)
	if stepped, err := player.StepFrame(); err != nil || !stepped {
		t.Fatalf("StepFrame from the pre-step pause = %v, %v, want true", stepped, err)
	}
	expect("frame 4 stepped", 4, false, 2)

	// Restart and SeekFrame both clear a pending pre-step pause.
	if err := player.Restart(); err != nil {
		t.Fatalf("Restart: %v", err)
	}
	sub()
	expect("after restart, frame 1 pre-step", 0, true, 1)
	if err := player.Restart(); err != nil {
		t.Fatalf("Restart at pre-step: %v", err)
	}
	expect("restart at pre-step", 0, false, 0)
	sub()
	expect("frame 1 pre-step again", 0, true, 1)
	if err := player.SeekFrame(2); err != nil {
		t.Fatalf("SeekFrame at pre-step: %v", err)
	}
	expect("seek at pre-step", 2, false, 1)

	// Sub-stepping to the end replays every frame without diverging.
	for i := 0; i < 16; i++ {
		if atEnd, err := player.IsAtEnd(); err != nil {
			t.Fatalf("IsAtEnd: %v", err)
		} else if atEnd {
			break
		}
		sub()
	}
	if atEnd, err := player.IsAtEnd(); err != nil || !atEnd {
		t.Fatalf("IsAtEnd after sub-stepping through = %v, %v, want true", atEnd, err)
	}
	expect("end", 5, false, 2)
	if div, err := player.HasDiverged(); err != nil || div {
		t.Fatalf("HasDiverged = %v, %v, want false", div, err)
	}
	// Sub-stepping at the end is a no-op.
	sub()
	expect("past end", 5, false, 2)

	if err := player.Destroy(); err != nil {
		t.Fatalf("player.Destroy: %v", err)
	}
	if err := player.SubStepFrame(); !errors.Is(err, box3d.ErrInvalidRecPlayer) {
		t.Fatalf("SubStepFrame on a destroyed player = %v, want ErrInvalidRecPlayer", err)
	}
	if _, err := player.IsAtPreStep(); !errors.Is(err, box3d.ErrInvalidRecPlayer) {
		t.Fatalf("IsAtPreStep on a destroyed player = %v, want ErrInvalidRecPlayer", err)
	}
}

// TestNewJointExtremesDoNotAssert drives the mover, pogo and tire joints with the most extreme
// values their validators accept and checks that no internal Box3D assertion fires.
func TestNewJointExtremesDoNotAssert(t *testing.T) {
	var asserts []string
	box3d.SetAssertFcn(func(condition, fileName string, lineNumber int) int {
		asserts = append(asserts, condition)
		return 0
	})
	defer box3d.SetAssertFcn(nil)

	w := newZUpWorld(t, 1)
	ground := addStaticGround(t, w)
	newBall := func(x float64) box3d.Body {
		t.Helper()
		b := mustBody(t, w, box3d.DynamicBody, box3d.Pos{X: box3d.PosScalar(x), Z: 2}, nil)
		if _, err := b.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.25)); err != nil {
			t.Fatalf("CreateSphereShape: %v", err)
		}
		return b
	}
	const big = float32(1.0e6)

	// Mover: fastest accepted velocity with an unlimited force, then no force at all.
	mdef := box3d.DefaultMoverJointDef()
	mdef.Base.BodyA = ground
	mdef.Base.BodyB = newBall(0)
	mdef.LinearVelocity = box3d.Vec3{X: 1.0e12, Y: -1.0e12, Z: 1.0e12}
	mdef.MaxForce = math.MaxFloat32
	mover, err := w.CreateMoverJoint(mdef)
	if err != nil {
		t.Fatalf("CreateMoverJoint(extreme): %v", err)
	}
	stepWorld(t, w, 3)
	if err := mover.MoverSetMaxVelocityForce(0); err != nil {
		t.Fatalf("MoverSetMaxVelocityForce(0): %v", err)
	}
	stepWorld(t, w, 3)

	// Pogo: disabled spring, then the stiffest accepted spring with unlimited forces.
	pdef := box3d.DefaultPogoJointDef()
	pdef.Base.BodyA = ground
	pdef.Base.BodyB = newBall(3)
	pdef.Base.LocalFrameB.Q = zUpFrame()
	pdef.Normal = box3d.Vec3{Z: 1}
	pogo, err := w.CreatePogoJoint(pdef)
	if err != nil {
		t.Fatalf("CreatePogoJoint(zero): %v", err)
	}
	stepWorld(t, w, 3)
	pdef.Base.BodyB = newBall(6)
	pdef.Hertz = big
	pdef.DampingRatio = big
	pdef.RestLength = 1.0e4
	pdef.MaxTensionForce = math.MaxFloat32
	pdef.MaxCompressionForce = math.MaxFloat32
	pdef.Velocity = 1.0e12
	if _, err := w.CreatePogoJoint(pdef); err != nil {
		t.Fatalf("CreatePogoJoint(extreme): %v", err)
	}
	stepWorld(t, w, 3)
	if err := pogo.PogoSetSpringHertz(big); err != nil {
		t.Fatalf("PogoSetSpringHertz: %v", err)
	}
	if err := pogo.PogoSetMaxCompressionForce(math.MaxFloat32); err != nil {
		t.Fatalf("PogoSetMaxCompressionForce: %v", err)
	}
	stepWorld(t, w, 3)

	// Tire: a degenerate zero-size wheel, then the stiffest, grippiest accepted wheel.
	tdef := box3d.DefaultTireJointDef()
	tdef.Base.BodyA = ground
	tdef.Base.BodyB = newBall(9)
	tdef.Base.LocalFrameB.Q = wheelMountFrame()
	tdef.Normal = box3d.Vec3{Z: 1}
	tdef.Radius = 0
	tdef.HalfWidth = 0
	tdef.MaxSuspensionLength = 0
	tdef.RestLength = 0
	tdef.SuspensionHertz = 0
	tdef.MaxSuspensionForce = 0
	tdef.LateralFriction = 0
	tdef.RollingFriction = 0
	tdef.RollingResistance = 0
	if _, err := w.CreateTireJoint(tdef); err != nil {
		t.Fatalf("CreateTireJoint(zero): %v", err)
	}
	stepWorld(t, w, 3)
	tdef = box3d.DefaultTireJointDef()
	tdef.Base.BodyA = ground
	tdef.Base.BodyB = newBall(12)
	tdef.Base.LocalFrameB.Q = wheelMountFrame()
	tdef.Normal = box3d.Vec3{X: 0.6, Z: 0.8}
	tdef.Radius = 1.0e4
	tdef.HalfWidth = 1.0e4
	tdef.MaxSuspensionLength = 1.0e4
	tdef.RestLength = 1.0e4
	tdef.SuspensionHertz = big
	tdef.SuspensionDampingRatio = big
	tdef.BumpDampingRatio = big
	tdef.BumpStopHertz = big
	tdef.BumpStopDampingRatio = big
	tdef.LateralFriction = big
	tdef.RollingFriction = big
	tdef.RollingResistance = big
	tdef.BrakeForce = math.MaxFloat32
	tdef.TireForceHeight = -1.0e4
	tire, err := w.CreateTireJoint(tdef)
	if err != nil {
		t.Fatalf("CreateTireJoint(extreme): %v", err)
	}
	stepWorld(t, w, 3)
	if err := tire.TireSetContact(box3d.Vec3{X: 1.0e4, Y: -1.0e4, Z: 1.0e4}, box3d.Vec3{Y: -1}); err != nil {
		t.Fatalf("TireSetContact(extreme): %v", err)
	}
	stepWorld(t, w, 3)
	for _, get := range []func() (float32, error){
		tire.TireSuspensionLength, tire.TireNormalForce, tire.TireLateralForce, tire.TireRollingForce,
		tire.TireSuspensionImpulse, tire.TireStopImpulse, tire.TireLateralImpulse, tire.TireRollingImpulse,
		pogo.PogoCurrentLength, pogo.PogoCurrentSpeed, pogo.PogoImpulse,
	} {
		if v, err := get(); err != nil || math.IsNaN(float64(v)) {
			t.Fatalf("getter after extreme inputs = %v, %v", v, err)
		}
	}

	if len(asserts) != 0 {
		t.Fatalf("extreme but accepted joint inputs tripped %d Box3D assertions, first: %q", len(asserts), asserts[0])
	}
}

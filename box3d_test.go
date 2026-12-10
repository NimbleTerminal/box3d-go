package box3d_test

import (
	"encoding/binary"
	"errors"
	"hash/fnv"
	"math"
	"runtime"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func newZUpWorld(t *testing.T, workers int) box3d.World {
	t.Helper()
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{X: 0, Y: 0, Z: -9.81}
	wdef.WorkerCount = workers
	w, err := box3d.NewWorld(wdef)
	if err != nil {
		t.Fatalf("NewWorld: %v", err)
	}
	t.Cleanup(func() {
		_ = w.Destroy()
	})
	return w
}

func addStaticGround(t *testing.T, w box3d.World) box3d.Body {
	t.Helper()
	// Top surface sits at z = 0 (center z = -10, half-height = 10).
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.StaticBody
	bdef.Position = box3d.Pos{X: 0, Y: 0, Z: -10}
	ground, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(ground): %v", err)
	}
	sdef := box3d.DefaultShapeDef()
	if _, err := ground.CreateBoxShape(sdef, box3d.NewBox(50, 50, 10)); err != nil {
		t.Fatalf("CreateBoxShape(ground): %v", err)
	}
	return ground
}

func TestVersionAndPrecision(t *testing.T) {
	v := box3d.GetVersion()
	if v.Major != 0 || v.Minor != 1 || v.Revision != 0 {
		t.Fatalf("unexpected Box3D version: %+v, want 0.1.0", v)
	}
	wantDouble := box3d.HugeCoord > 1.0e6
	if box3d.IsDoublePrecision() != wantDouble {
		t.Fatalf("IsDoublePrecision() = %v, want %v", box3d.IsDoublePrecision(), wantDouble)
	}
}

func TestFallingBoxRestsOnGroundZUp(t *testing.T) {
	w := newZUpWorld(t, 1)
	ground := addStaticGround(t, w)

	// 1m cube (half-extent 0.5) dropped from z = 4 m.
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{X: 0, Y: 0, Z: 4}
	boxBody, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(box): %v", err)
	}

	sdef := box3d.DefaultShapeDef()
	sdef.Density = 500.0
	sdef.Friction = 0.5
	shape, err := boxBody.CreateBoxShape(sdef, box3d.NewCube(0.5))
	if err != nil {
		t.Fatalf("CreateBoxShape(box): %v", err)
	}
	if !shape.IsValid() {
		t.Fatalf("expected valid shape handle")
	}

	mass, err := boxBody.Mass()
	if err != nil {
		t.Fatalf("Mass: %v", err)
	}
	if math.Abs(float64(mass)-500.0) > 1e-2 {
		t.Fatalf("unexpected 1m^3 box mass: got %v, want 500", mass)
	}

	const (
		dt       = float32(1.0 / 60.0)
		substeps = 4
	)

	// Step for 4 seconds (240 ticks): enough time to fall ~3.5m, settle, and sleep.
	var midZ float32
	for tick := 0; tick < 240; tick++ {
		if err := w.Step(dt, substeps); err != nil {
			t.Fatalf("Step(%d): %v", tick, err)
		}
		if tick == 20 {
			xf, err := boxBody.Transform()
			if err != nil {
				t.Fatalf("Transform at tick 20: %v", err)
			}
			midZ = float32(xf.P.Z)
		}
	}

	if !(midZ < 3.9 && midZ > 0.5) {
		t.Fatalf("expected box to be mid-fall at tick 20, got z=%v", midZ)
	}

	xf, err := boxBody.Transform()
	if err != nil {
		t.Fatalf("final Transform: %v", err)
	}
	if math.Abs(float64(xf.P.Z)-0.5) > 0.02 {
		t.Fatalf("expected resting box center near z=0.5, got pos=%+v", xf.P)
	}
	if math.Abs(float64(xf.P.X)) > 0.01 || math.Abs(float64(xf.P.Y)) > 0.01 {
		t.Fatalf("unexpected lateral drift on resting box: pos=%+v", xf.P)
	}

	vel, err := boxBody.LinearVelocity()
	if err != nil {
		t.Fatalf("LinearVelocity: %v", err)
	}
	if vel.Length() > 0.02 {
		t.Fatalf("expected near-zero resting velocity, got %+v", vel)
	}

	awake, err := boxBody.IsAwake()
	if err != nil {
		t.Fatalf("IsAwake: %v", err)
	}
	if awake {
		t.Fatalf("expected resting box to enter island sleep after 4s")
	}

	// Ray cast straight down from z = 5 should hit the top of the resting box at z ≈ 1.0.
	hit, err := w.CastRayClosest(box3d.Pos{X: 0, Y: 0, Z: 5}, box3d.Vec3{X: 0, Y: 0, Z: -10}, box3d.DefaultQueryFilter())
	if err != nil {
		t.Fatalf("CastRayClosest: %v", err)
	}
	if !hit.Hit || hit.Shape != shape {
		t.Fatalf("expected ray to hit dynamic box shape, got %+v", hit)
	}
	if math.Abs(float64(hit.Point.Z)-1.0) > 0.02 || hit.Normal.Z < 0.99 {
		t.Fatalf("unexpected ray hit point/normal: point=%+v normal=%+v", hit.Point, hit.Normal)
	}
	_ = ground
}

func TestSphereVelocityAndForce(t *testing.T) {
	w := newZUpWorld(t, 1)
	if err := w.SetGravity(box3d.Vec3{}); err != nil {
		t.Fatalf("SetGravity(zero): %v", err)
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{X: 0, Y: 0, Z: 0}
	sphereBody, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}

	// Choose density so mass is ~10 kg for radius 0.5m (volume = 4/3 * pi * 0.125 ≈ 0.5236 m^3).
	sdef := box3d.DefaultShapeDef()
	sdef.Density = 10.0 / (4.0 / 3.0 * math.Pi * 0.125)
	if _, err := sphereBody.CreateSphereShape(sdef, box3d.NewSphere(0.5)); err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}

	if err := sphereBody.SetLinearVelocity(box3d.Vec3{X: 2, Y: 0, Z: 0}); err != nil {
		t.Fatalf("SetLinearVelocity: %v", err)
	}
	for i := 0; i < 60; i++ {
		// Also apply a +10 N upward force at an off-center point (+0.5m along X) to induce Z velocity and -Y pitch torque.
		pos, err := sphereBody.Position()
		if err != nil {
			t.Fatalf("Position: %v", err)
		}
		if err := sphereBody.ApplyForce(box3d.Vec3{X: 0, Y: 0, Z: 10}, pos.Offset(box3d.Vec3{X: 0.5}), true); err != nil {
			t.Fatalf("ApplyForce: %v", err)
		}
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}

	xf, err := sphereBody.Transform()
	if err != nil {
		t.Fatalf("Transform: %v", err)
	}
	// After 1s at vx=2 m/s, x ≈ 2.0m; with Fz=10 N on m=10 kg (az=1 m/s^2), z ≈ 0.5m.
	if math.Abs(float64(xf.P.X)-2.0) > 0.05 {
		t.Fatalf("expected x ≈ 2.0, got %v", xf.P.X)
	}
	if !(xf.P.Z > 0.45 && xf.P.Z < 0.55) {
		t.Fatalf("expected z ≈ 0.5 from 10N upward force on 10kg sphere, got %v", xf.P.Z)
	}
	angVel, err := sphereBody.AngularVelocity()
	if err != nil {
		t.Fatalf("AngularVelocity: %v", err)
	}
	if math.Abs(float64(angVel.Y)) < 0.5 {
		t.Fatalf("expected off-center force to induce angular velocity around Y, got %+v", angVel)
	}
}

func TestBatchedTransformsAndZeroAllocs(t *testing.T) {
	w := newZUpWorld(t, 1)
	ground := addStaticGround(t, w)

	bodies := make([]box3d.Body, 0, 17)
	bodies = append(bodies, ground)

	sdef := box3d.DefaultShapeDef()
	for i := 0; i < 16; i++ {
		bdef := box3d.DefaultBodyDef()
		bdef.Type = box3d.DynamicBody
		bdef.Position = box3d.Pos{X: box3d.PosScalar(i%4) * 1.5, Y: box3d.PosScalar(i/4) * 1.5, Z: 2 + box3d.PosScalar(i)*0.5}
		q, err := box3d.QuatFromAxisAngle(box3d.Vec3{X: 1, Y: 1, Z: 0}, float32(i)*0.2)
		if err != nil {
			t.Fatalf("QuatFromAxisAngle: %v", err)
		}
		bdef.Rotation = q
		b, err := w.CreateBody(bdef)
		if err != nil {
			t.Fatalf("CreateBody(%d): %v", i, err)
		}
		if i%2 == 0 {
			if _, err := b.CreateBoxShape(sdef, box3d.NewBox(0.4, 0.3, 0.5)); err != nil {
				t.Fatalf("CreateBoxShape(%d): %v", i, err)
			}
		} else {
			if _, err := b.CreateSphereShape(sdef, box3d.NewSphere(0.4)); err != nil {
				t.Fatalf("CreateSphereShape(%d): %v", i, err)
			}
		}
		bodies = append(bodies, b)
	}

	for tick := 0; tick < 30; tick++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}

	out := make([]box3d.Transform, len(bodies))
	if err := w.Transforms(bodies, out); err != nil {
		t.Fatalf("Transforms: %v", err)
	}
	for i, b := range bodies {
		want, err := b.Transform()
		if err != nil {
			t.Fatalf("Body(%d).Transform: %v", i, err)
		}
		if out[i] != want {
			t.Fatalf("batch mismatch at %d: got %+v, want %+v", i, out[i], want)
		}
	}

	allocs := testing.AllocsPerRun(100, func() {
		if err := w.Transforms(bodies, out); err != nil {
			t.Fatalf("Transforms in alloc check: %v", err)
		}
	})
	if runtime.GOOS == "js" {
		// syscall/js Value.Invoke/New allocates a constant O(1) 4 small JS wrapper
		// values for the entire batch (independent of len(bodies)).
		if allocs > 8 {
			t.Fatalf("expected O(1) <= 8 syscall/js allocs per batched World.Transforms call, got %v", allocs)
		}
	} else if allocs != 0 {
		t.Fatalf("expected 0 allocs per batched World.Transforms call, got %v", allocs)
	}

	// Too-small destination slice must fail cleanly.
	if err := w.Transforms(bodies, out[:len(bodies)-1]); !errors.Is(err, box3d.ErrBufferTooSmall) {
		t.Fatalf("expected ErrBufferTooSmall, got %v", err)
	}

	// Empty slice on valid world is a no-op.
	if err := w.Transforms(nil, nil); err != nil {
		t.Fatalf("Transforms(nil, nil): %v", err)
	}

	// A body from another live world must fail without mutating out.
	w2 := newZUpWorld(t, 1)
	otherBody, err := w2.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("w2.CreateBody: %v", err)
	}
	sentinel := box3d.Transform{P: box3d.Pos{X: 123, Y: 456, Z: 789}, Q: box3d.IdentityQuat()}
	outCheck := []box3d.Transform{sentinel, sentinel}
	if err := w.Transforms([]box3d.Body{bodies[0], otherBody}, outCheck); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("expected ErrInvalidBody for cross-world body, got %v", err)
	}
	if outCheck[0] != sentinel || outCheck[1] != sentinel {
		t.Fatalf("expected out slice untouched on validation failure, got %+v", outCheck)
	}
}

func TestInvalidDestroyedAndReusedIDs(t *testing.T) {
	// Zero handles and forged slot-0 handle (verifying Box3D v0.1.0 slot-0 inUse hardening).
	var zeroWorld box3d.World
	var zeroBody box3d.Body
	var zeroShape box3d.Shape

	if !zeroWorld.IsZero() || zeroWorld.IsValid() {
		t.Fatalf("zeroWorld should be zero and invalid")
	}
	forgedSlot0 := box3d.LoadWorld(1 << 16)
	if forgedSlot0.IsValid() {
		t.Fatalf("forged unallocated slot-0 world must be invalid")
	}
	if err := forgedSlot0.Step(1.0/60.0, 4); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("expected ErrInvalidWorld on forged world Step, got %v", err)
	}
	if err := zeroWorld.Destroy(); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("expected ErrInvalidWorld on zeroWorld.Destroy, got %v", err)
	}
	if _, err := zeroBody.Transform(); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("expected ErrInvalidBody on zeroBody.Transform, got %v", err)
	}
	if err := zeroShape.Destroy(true); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("expected ErrInvalidShape on zeroShape.Destroy, got %v", err)
	}

	// Create w1, allocate body + shape, destroy shape, then destroy body, then destroy w1.
	wdef := box3d.DefaultWorldDef()
	w1, err := box3d.NewWorld(wdef)
	if err != nil {
		t.Fatalf("NewWorld(w1): %v", err)
	}
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	b1, err := w1.CreateBody(bdef)
	if err != nil {
		t.Fatalf("w1.CreateBody(b1): %v", err)
	}
	s1, err := b1.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.5))
	if err != nil {
		t.Fatalf("b1.CreateSphereShape(s1): %v", err)
	}

	// Also keep a second body/shape alive until w1.Destroy() to test world-slot reuse aliasing.
	bStale, err := w1.CreateBody(bdef)
	if err != nil {
		t.Fatalf("w1.CreateBody(bStale): %v", err)
	}
	sStale, err := bStale.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5))
	if err != nil {
		t.Fatalf("bStale.CreateBoxShape(sStale): %v", err)
	}

	if err := s1.Destroy(true); err != nil {
		t.Fatalf("s1.Destroy: %v", err)
	}
	if s1.IsValid() {
		t.Fatalf("destroyed shape must report invalid")
	}
	if err := s1.Destroy(true); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("second s1.Destroy: got %v, want ErrInvalidShape", err)
	}
	if _, err := s1.Friction(); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("destroyed s1.Friction: got %v, want ErrInvalidShape", err)
	}

	if err := b1.Destroy(); err != nil {
		t.Fatalf("b1.Destroy: %v", err)
	}
	if b1.IsValid() {
		t.Fatalf("destroyed body must report invalid")
	}
	if _, err := b1.Transform(); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("destroyed b1.Transform: got %v, want ErrInvalidBody", err)
	}
	if err := b1.SetLinearVelocity(box3d.Vec3{X: 1}); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("destroyed b1.SetLinearVelocity: got %v, want ErrInvalidBody", err)
	}

	if err := w1.Destroy(); err != nil {
		t.Fatalf("w1.Destroy: %v", err)
	}
	if w1.IsValid() {
		t.Fatalf("destroyed w1 must report invalid")
	}
	if err := w1.Destroy(); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("second w1.Destroy: got %v, want ErrInvalidWorld", err)
	}
	if err := w1.Step(1.0/60.0, 4); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("destroyed w1.Step: got %v, want ErrInvalidWorld", err)
	}

	// Allocate w2 (reusing w1's world slot!) and allocate bodies/shapes in w2.
	// Stale handles bStale and sStale from w1 MUST still be rejected.
	w2 := newZUpWorld(t, 1)
	for i := 0; i < 3; i++ {
		nb, err := w2.CreateBody(bdef)
		if err != nil {
			t.Fatalf("w2.CreateBody(%d): %v", i, err)
		}
		if _, err := nb.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5)); err != nil {
			t.Fatalf("nb.CreateBoxShape(%d): %v", i, err)
		}
	}
	if bStale.IsValid() {
		t.Fatalf("stale body from destroyed w1 must not alias body in w2")
	}
	if _, err := bStale.Transform(); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("expected ErrInvalidBody on stale body after world slot reuse, got %v", err)
	}
	if sStale.IsValid() {
		t.Fatalf("stale shape from destroyed w1 must not alias shape in w2")
	}
	if _, err := sStale.Density(); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("expected ErrInvalidShape on stale shape after world slot reuse, got %v", err)
	}
}

func TestNaNInfAndBoundaryValidation(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	// Uninitialized definitions must fail with ErrUninitializedDef.
	if _, err := box3d.NewWorld(box3d.WorldDef{}); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("uninitialized WorldDef: got %v, want ErrUninitializedDef", err)
	}

	for _, bad := range []float32{nan, posInf, negInf} {
		wdef := box3d.DefaultWorldDef()
		wdef.Gravity.Z = bad
		if _, err := box3d.NewWorld(wdef); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("NewWorld bad gravity %v: got %v, want ErrNonFinite", bad, err)
		}
	}

	w := newZUpWorld(t, 1)
	if _, err := w.CreateBody(box3d.BodyDef{}); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("uninitialized BodyDef: got %v, want ErrUninitializedDef", err)
	}

	for _, bad := range []float32{nan, posInf, negInf} {
		if err := w.Step(bad, 4); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("Step(%v): got %v, want ErrNonFinite", bad, err)
		}
		if err := w.SetGravity(box3d.Vec3{Z: bad}); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("SetGravity(%v): got %v, want ErrNonFinite", bad, err)
		}

		bdef := box3d.DefaultBodyDef()
		bdef.Position.Z = box3d.PosScalar(bad)
		if _, err := w.CreateBody(bdef); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("CreateBody pos %v: got %v, want ErrNonFinite", bad, err)
		}
	}

	if err := w.Step(-0.01, 4); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("Step(-0.01): got %v, want ErrInvalidStep", err)
	}
	if err := w.Step(1.0/60.0, 0); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("Step(substeps=0): got %v, want ErrInvalidStep", err)
	}

	// Non-unit quaternion rejection.
	badRotDef := box3d.DefaultBodyDef()
	badRotDef.Rotation = box3d.Quat{X: 0, Y: 0, Z: 0, W: 2}
	if _, err := w.CreateBody(badRotDef); !errors.Is(err, box3d.ErrInvalidRotation) {
		t.Fatalf("CreateBody unnormalized quat: got %v, want ErrInvalidRotation", err)
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	if _, err := body.CreateBoxShape(box3d.ShapeDef{}, box3d.NewCube(1)); !errors.Is(err, box3d.ErrUninitializedDef) {
		t.Fatalf("uninitialized ShapeDef: got %v, want ErrUninitializedDef", err)
	}

	for _, bad := range []float32{nan, posInf, negInf} {
		if err := body.SetLinearVelocity(box3d.Vec3{X: bad}); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("SetLinearVelocity(%v): got %v, want ErrNonFinite", bad, err)
		}
		if err := body.SetAngularVelocity(box3d.Vec3{Y: bad}); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("SetAngularVelocity(%v): got %v, want ErrNonFinite", bad, err)
		}
		if err := body.ApplyForce(box3d.Vec3{Z: bad}, box3d.Pos{}, true); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("ApplyForce(force=%v): got %v, want ErrNonFinite", bad, err)
		}
		if err := body.ApplyForce(box3d.Vec3{Z: 1}, box3d.Pos{X: box3d.PosScalar(bad)}, true); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("ApplyForce(point=%v): got %v, want ErrNonFinite", bad, err)
		}
		if err := body.SetTransform(box3d.Pos{Z: box3d.PosScalar(bad)}, box3d.IdentityQuat()); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("SetTransform(pos=%v): got %v, want ErrNonFinite", bad, err)
		}
		if _, err := body.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(bad, 1, 1)); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("CreateBoxShape(%v): got %v, want ErrNonFinite", bad, err)
		}
		if _, err := body.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(bad)); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("CreateSphereShape(%v): got %v, want ErrNonFinite", bad, err)
		}
		if _, err := w.CastRayClosest(box3d.Pos{X: box3d.PosScalar(bad)}, box3d.Vec3{Z: -1}, box3d.DefaultQueryFilter()); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("CastRayClosest(%v): got %v, want ErrNonFinite", bad, err)
		}
	}

	// Non-positive, sub-minimum, and inertia-overflowing geometry must return ErrInvalidGeometry.
	if _, err := body.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(0, 1, 1)); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("CreateBoxShape(0): got %v, want ErrInvalidGeometry", err)
	}
	if _, err := body.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(-0.5)); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("CreateSphereShape(-0.5): got %v, want ErrInvalidGeometry", err)
	}
	if _, err := body.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(1000)); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("CreateBoxShape(overflow dynamic cube): got %v, want ErrInvalidGeometry", err)
	}
}

func TestSmallBoxHalfExtentFloor(t *testing.T) {
	w := newZUpWorld(t, 1)

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	dynBody, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(dynamic): %v", err)
	}

	staticBody, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody(static): %v", err)
	}

	sdef := box3d.DefaultShapeDef() // density = 1000 kg/m^3

	// Half-extent 0.0005 m is below Box3D's 0.001 m clamp floor and must be rejected
	// rather than silently clamped to 8x volume/mass.
	if _, err := dynBody.CreateBoxShape(sdef, box3d.NewCube(0.0005)); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("dynamic CreateBoxShape(0.0005): got %v, want ErrInvalidGeometry", err)
	}
	if _, err := staticBody.CreateBoxShape(sdef, box3d.NewCube(0.0005)); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("static CreateBoxShape(0.0005): got %v, want ErrInvalidGeometry", err)
	}
	if _, err := dynBody.CreateBoxShape(sdef, box3d.NewBox(0.001, 0.0009, 0.001)); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("CreateBoxShape(0.001, 0.0009, 0.001): got %v, want ErrInvalidGeometry", err)
	}

	// Exact MinBoxHalfExtent (0.001 m -> 0.002 m edge cube) must succeed with exact mass:
	// 1000 kg/m^3 * (0.002 m)^3 = 8e-6 kg.
	if _, err := dynBody.CreateBoxShape(sdef, box3d.NewCube(box3d.MinBoxHalfExtent)); err != nil {
		t.Fatalf("CreateBoxShape(MinBoxHalfExtent): %v", err)
	}
	mass, err := dynBody.Mass()
	if err != nil {
		t.Fatalf("Mass: %v", err)
	}
	wantMass := 1000.0 * math.Pow(2*float64(box3d.MinBoxHalfExtent), 3)
	if math.Abs(float64(mass)-wantMass) > 1e-10 {
		t.Fatalf("unexpected mass at MinBoxHalfExtent: got %g, want %g", mass, wantMass)
	}
}

func TestDeferredMassUpdateGuardsCumulativeInertia(t *testing.T) {
	w := newZUpWorld(t, 1)
	if err := w.SetGravity(box3d.Vec3{}); err != nil {
		t.Fatalf("SetGravity: %v", err)
	}

	// At default water density (1000 kg/m^3), one cube of half-extent 80 m (160 m edge)
	// has mass = 4.096e9 kg and central inertia Ixx = 1.7476e13 kg*m^2 (det ≈ 5.34e39 > FLT_MAX),
	// whereas one cube of half-extent 40 m (80 m edge) has Ixx = 5.461e11 kg*m^2 (det ≈ 1.63e35 < FLT_MAX)
	// and sixteen 40 m cubes have combined Ixx = 8.738e12 kg*m^2 (det ≈ 6.67e38 > FLT_MAX).
	// Specifically, at half-extent 50 m (100 m edge), one cube has Ixx = 1.667e12 (det ≈ 4.63e36 < FLT_MAX,
	// invertible in float32), while two 50 m cubes have combined Ixx = 3.333e12 (det ≈ 3.70e37 < FLT_MAX)
	// and five 50 m cubes exceed FLT_MAX; at half-extent 72 m, one cube has Ixx = 1.032e13 (det ≈ 1.10e39 > FLT_MAX)
	// while at half-extent 60 m, one cube has Ixx = 4.147e12 (det ≈ 7.13e37 < FLT_MAX) and two 60 m cubes
	// have combined Ixx = 8.294e12 (det ≈ 5.71e38 > FLT_MAX).
	largeCube := box3d.NewCube(60)

	// 1. Immediate mass updates: first succeeds, second is rejected.
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	immBody, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(immBody): %v", err)
	}
	immDef := box3d.DefaultShapeDef()
	immDef.UpdateBodyMass = true
	if _, err := immBody.CreateBoxShape(immDef, largeCube); err != nil {
		t.Fatalf("immBody first large cube: %v", err)
	}
	if _, err := immBody.CreateBoxShape(immDef, largeCube); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("immBody second large cube: got %v, want ErrInvalidGeometry", err)
	}

	// 2. Deferred mass updates (UpdateBodyMass = false until 16th shape):
	// must ALSO reject starting on the 2nd large cube rather than accepting all 16
	// and silently zeroing inverse rotational inertia.
	defBody, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(defBody): %v", err)
	}
	deferDef := box3d.DefaultShapeDef()
	deferDef.UpdateBodyMass = false
	if _, err := defBody.CreateBoxShape(deferDef, largeCube); err != nil {
		t.Fatalf("defBody first deferred large cube: %v", err)
	}
	for i := 2; i <= 16; i++ {
		tryDef := deferDef
		if i == 16 {
			tryDef.UpdateBodyMass = true
		}
		if _, err := defBody.CreateBoxShape(tryDef, largeCube); !errors.Is(err, box3d.ErrInvalidGeometry) {
			t.Fatalf("defBody deferred large cube #%d: got %v, want ErrInvalidGeometry", i, err)
		}
	}
	if err := defBody.ApplyMassFromShapes(); err != nil {
		t.Fatalf("defBody.ApplyMassFromShapes: %v", err)
	}
	if err := defBody.ApplyAngularImpulse(box3d.Vec3{X: 5e12}, true); err != nil {
		t.Fatalf("defBody.ApplyAngularImpulse: %v", err)
	}
	angVel, err := defBody.AngularVelocity()
	if err != nil {
		t.Fatalf("defBody.AngularVelocity: %v", err)
	}
	if !(angVel.X > 0.5) {
		t.Fatalf("expected non-zero angular velocity after angular impulse on defBody, got %+v", angVel)
	}

	// 3. Valid deferred batch: 8 unit cubes (half-extent 0.5, volume 1 m^3 each)
	// attached with UpdateBodyMass = false, finalized via ApplyMassFromShapes.
	batchBody, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(batchBody): %v", err)
	}
	for i := 0; i < 8; i++ {
		box := box3d.NewCube(0.5)
		box.Center = box3d.Vec3{X: float32(i) - 3.5}
		if _, err := batchBody.CreateBoxShape(deferDef, box); err != nil {
			t.Fatalf("batchBody.CreateBoxShape(%d): %v", i, err)
		}
	}
	massBefore, err := batchBody.Mass()
	if err != nil {
		t.Fatalf("batchBody.Mass before ApplyMassFromShapes: %v", err)
	}
	if massBefore != 0 {
		t.Fatalf("expected 0 mass before ApplyMassFromShapes, got %v", massBefore)
	}
	if err := batchBody.ApplyMassFromShapes(); err != nil {
		t.Fatalf("batchBody.ApplyMassFromShapes: %v", err)
	}
	massAfter, err := batchBody.Mass()
	if err != nil {
		t.Fatalf("batchBody.Mass after ApplyMassFromShapes: %v", err)
	}
	if math.Abs(float64(massAfter)-8000.0) > 1e-1 {
		t.Fatalf("expected batch mass 8000 kg, got %v", massAfter)
	}
	if err := batchBody.ApplyAngularImpulse(box3d.Vec3{Z: 50000}, true); err != nil {
		t.Fatalf("batchBody.ApplyAngularImpulse: %v", err)
	}
	batchAngVel, err := batchBody.AngularVelocity()
	if err != nil {
		t.Fatalf("batchBody.AngularVelocity: %v", err)
	}
	if !(batchAngVel.Z > 0.5) {
		t.Fatalf("expected positive Z angular velocity on batchBody, got %+v", batchAngVel)
	}
}

func TestFloat32AbsorptionSingularInertiaRejected(t *testing.T) {
	w := newZUpWorld(t, 1)
	if err := w.SetGravity(box3d.Vec3{}); err != nil {
		t.Fatalf("SetGravity: %v", err)
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}

	// Density for a 1 kg sphere of radius 0.125 m: 1 / ((4/3)*pi*0.125^3).
	const r = 0.125
	sdef := box3d.DefaultShapeDef()
	sdef.Density = float32(1.0 / ((4.0 / 3.0) * math.Pi * r * r * r))

	// First offset sphere alone has CoM at (362.05, 362.05, 0) and central inertia
	// 0.00625 kg*m^2, which is invertible in float32.
	s1 := box3d.Sphere{Center: box3d.Vec3{X: 362.05, Y: 362.05, Z: 0}, Radius: r}
	if _, err := body.CreateSphereShape(sdef, s1); err != nil {
		t.Fatalf("CreateSphereShape(s1): %v", err)
	}

	// Adding the symmetric partner at (-362.05, -362.05, 0) moves CoM to (0,0,0),
	// where the Steiner shift 362.05^2 = 131080.203125 absorbs the sphere's 0.00625
	// central inertia in float32 (1 ULP at 131080 is 0.015625), making Box3D's
	// float32 inertia tensor singular along (1, 1, 0). Must be rejected.
	s2 := box3d.Sphere{Center: box3d.Vec3{X: -362.05, Y: -362.05, Z: 0}, Radius: r}
	if _, err := body.CreateSphereShape(sdef, s2); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("CreateSphereShape(s2 float32-singular pair): got %v, want ErrInvalidGeometry", err)
	}

	// Also verify deferred UpdateBodyMass=false rejects the same float32-singular pair.
	deferDef := sdef
	deferDef.UpdateBodyMass = false
	if _, err := body.CreateSphereShape(deferDef, s2); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("CreateSphereShape(s2 deferred float32-singular pair): got %v, want ErrInvalidGeometry", err)
	}

	// The body still holds only s1 (mass ≈ 1 kg) and retains full angular response.
	mass, err := body.Mass()
	if err != nil {
		t.Fatalf("Mass: %v", err)
	}
	if math.Abs(float64(mass)-1.0) > 1e-3 {
		t.Fatalf("expected mass ≈ 1 kg after rejected s2, got %v", mass)
	}
	if err := body.ApplyAngularImpulse(box3d.Vec3{X: 1, Y: 1, Z: 0}, true); err != nil {
		t.Fatalf("ApplyAngularImpulse: %v", err)
	}
	angVel, err := body.AngularVelocity()
	if err != nil {
		t.Fatalf("AngularVelocity: %v", err)
	}
	if !(angVel.X > 10 && angVel.Y > 10) {
		t.Fatalf("expected strong angular response on single 1 kg sphere, got %+v", angVel)
	}
}

func TestSmallDetailShapeAcceptedOnValidDynamicBody(t *testing.T) {
	w := newZUpWorld(t, 1)
	if err := w.SetGravity(box3d.Vec3{}); err != nil {
		t.Fatalf("SetGravity: %v", err)
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}

	// Main 1 m dynamic cube at default water density (1000 kg/m^3 -> 1000 kg).
	if _, err := body.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5)); err != nil {
		t.Fatalf("CreateBoxShape(main 1m cube): %v", err)
	}

	// Tiny detail cube at MinBoxHalfExtent (0.001 m) and density 1 kg/m^3
	// (individual det(I) ≈ 1.5e-43 < 1000*FLT_MIN, not independently invertible,
	// yet combined body inertia is ~166.67 kg*m^2 and completely invertible).
	detailDef := box3d.DefaultShapeDef()
	detailDef.Density = 1.0
	detailBox := box3d.NewCube(box3d.MinBoxHalfExtent)
	detailBox.Center = box3d.Vec3{X: 0.5, Y: 0, Z: 0.5}
	if _, err := body.CreateBoxShape(detailDef, detailBox); err != nil {
		t.Fatalf("CreateBoxShape(small detail cube on valid body): %v", err)
	}

	if err := body.ApplyAngularImpulse(box3d.Vec3{X: 500, Y: 500, Z: 500}, true); err != nil {
		t.Fatalf("ApplyAngularImpulse: %v", err)
	}
	angVel, err := body.AngularVelocity()
	if err != nil {
		t.Fatalf("AngularVelocity: %v", err)
	}
	if !(angVel.X > 1 && angVel.Y > 1 && angVel.Z > 1) {
		t.Fatalf("expected non-zero angular velocity on body with detail shape, got %+v", angVel)
	}
}

func TestShapeDestroyValidatesRemainingDynamicMass(t *testing.T) {
	w := newZUpWorld(t, 1)
	if err := w.SetGravity(box3d.Vec3{}); err != nil {
		t.Fatalf("SetGravity: %v", err)
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}

	// Attach a 1 m main cube (1000 kg) and a MinBoxHalfExtent detail cube at 1 kg/m^3.
	mainShape, err := body.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5))
	if err != nil {
		t.Fatalf("CreateBoxShape(main): %v", err)
	}
	detailDef := box3d.DefaultShapeDef()
	detailDef.Density = 1.0
	detailShape, err := body.CreateBoxShape(detailDef, box3d.NewCube(box3d.MinBoxHalfExtent))
	if err != nil {
		t.Fatalf("CreateBoxShape(detail): %v", err)
	}

	// Removing mainShape with updateBodyMass=true would leave only detailShape,
	// whose float32 inertia determinant underflows. Must fail and keep mainShape attached.
	if err := mainShape.Destroy(true); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("mainShape.Destroy(true) with non-invertible remainder: got %v, want ErrInvalidGeometry", err)
	}
	if !mainShape.IsValid() {
		t.Fatalf("expected mainShape to remain valid after rejected Destroy(true)")
	}
	mass, err := body.Mass()
	if err != nil || math.Abs(float64(mass)-1000.0) > 1.0 {
		t.Fatalf("expected body mass ~1000 kg after rejected Destroy(true), got (%v, %v)", mass, err)
	}
	if err := body.ApplyAngularImpulse(box3d.Vec3{X: 500, Y: 500, Z: 500}, true); err != nil {
		t.Fatalf("ApplyAngularImpulse: %v", err)
	}
	angVel, err := body.AngularVelocity()
	if err != nil || !(angVel.X > 1 && angVel.Y > 1 && angVel.Z > 1) {
		t.Fatalf("expected full angular response after rejected Destroy(true), got (%+v, %v)", angVel, err)
	}

	// Conversely, removing detailShape with updateBodyMass=true leaves mainShape (valid),
	// and then removing mainShape leaves zero shapes (valid empty dynamic body).
	if err := detailShape.Destroy(true); err != nil {
		t.Fatalf("detailShape.Destroy(true): %v", err)
	}
	if err := mainShape.Destroy(true); err != nil {
		t.Fatalf("mainShape.Destroy(true) as last shape: %v", err)
	}

	// Also test the 3-shape float32-cancellation case: 1 m cube at origin stabilizing
	// two 1 kg r=0.125 m spheres at ±(362.05, 362.05, 0). Removing the center cube
	// leaves the float32-singular sphere pair and must be rejected.
	body2, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody(body2): %v", err)
	}
	centerCube, err := body2.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5))
	if err != nil {
		t.Fatalf("CreateBoxShape(centerCube): %v", err)
	}
	const r = 0.125
	sphereDef := box3d.DefaultShapeDef()
	sphereDef.Density = float32(1.0 / ((4.0 / 3.0) * math.Pi * r * r * r))
	if _, err := body2.CreateSphereShape(sphereDef, box3d.Sphere{Center: box3d.Vec3{X: 362.05, Y: 362.05}, Radius: r}); err != nil {
		t.Fatalf("CreateSphereShape(+362.05): %v", err)
	}
	if _, err := body2.CreateSphereShape(sphereDef, box3d.Sphere{Center: box3d.Vec3{X: -362.05, Y: -362.05}, Radius: r}); err != nil {
		t.Fatalf("CreateSphereShape(-362.05): %v", err)
	}
	if err := centerCube.Destroy(true); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("centerCube.Destroy(true) leaving singular sphere pair: got %v, want ErrInvalidGeometry", err)
	}
	if !centerCube.IsValid() {
		t.Fatalf("expected centerCube to remain attached after rejected Destroy(true)")
	}
}

func buildDeterministicScene(t *testing.T, workers int) (box3d.World, []box3d.Body) {
	t.Helper()
	w := newZUpWorld(t, workers)
	addStaticGround(t, w)

	sdef := box3d.DefaultShapeDef()
	sdef.Density = 400
	sdef.Friction = 0.45
	sdef.Restitution = 0.2

	var bodies []box3d.Body
	for i := 0; i < 12; i++ {
		bdef := box3d.DefaultBodyDef()
		bdef.Type = box3d.DynamicBody
		// Slightly staggered stack so boxes and spheres collide, tip, and slide against each other.
		bdef.Position = box3d.Pos{
			X: box3d.PosScalar(float32(i%3)*0.35 - 0.35),
			Y: box3d.PosScalar(float32((i/3)%2)*0.35 - 0.17),
			Z: box3d.PosScalar(1.0 + float32(i)*1.15),
		}
		rot, err := box3d.QuatFromAxisAngle(box3d.Vec3{X: 0.3, Y: 0.7, Z: 0.5}, float32(i)*0.25)
		if err != nil {
			t.Fatalf("QuatFromAxisAngle: %v", err)
		}
		bdef.Rotation = rot
		bdef.LinearVelocity = box3d.Vec3{X: float32(i%2)*0.5 - 0.25, Y: 0.1, Z: -0.5}

		b, err := w.CreateBody(bdef)
		if err != nil {
			t.Fatalf("CreateBody(%d): %v", i, err)
		}
		if i%3 == 0 {
			if _, err := b.CreateSphereShape(sdef, box3d.NewSphere(0.45)); err != nil {
				t.Fatalf("CreateSphereShape(%d): %v", i, err)
			}
		} else {
			if _, err := b.CreateBoxShape(sdef, box3d.NewBox(0.45, 0.35, 0.4)); err != nil {
				t.Fatalf("CreateBoxShape(%d): %v", i, err)
			}
		}
		bodies = append(bodies, b)
	}
	return w, bodies
}

func TestDeterminismIdenticalWorldsAndCrossWorkerCount(t *testing.T) {
	wA, bodiesA := buildDeterministicScene(t, 1)
	wB, bodiesB := buildDeterministicScene(t, 1)
	wMT, bodiesMT := buildDeterministicScene(t, 4)

	xfA := make([]box3d.Transform, len(bodiesA))
	xfB := make([]box3d.Transform, len(bodiesB))
	xfMT := make([]box3d.Transform, len(bodiesMT))

	const (
		dt       = float32(1.0 / 60.0)
		substeps = 4
	)
	for tick := 0; tick < 300; tick++ {
		if err := wA.Step(dt, substeps); err != nil {
			t.Fatalf("wA.Step(%d): %v", tick, err)
		}
		if err := wB.Step(dt, substeps); err != nil {
			t.Fatalf("wB.Step(%d): %v", tick, err)
		}
		if err := wMT.Step(dt, substeps); err != nil {
			t.Fatalf("wMT.Step(%d): %v", tick, err)
		}
	}

	if err := wA.Transforms(bodiesA, xfA); err != nil {
		t.Fatalf("wA.Transforms: %v", err)
	}
	if err := wB.Transforms(bodiesB, xfB); err != nil {
		t.Fatalf("wB.Transforms: %v", err)
	}
	if err := wMT.Transforms(bodiesMT, xfMT); err != nil {
		t.Fatalf("wMT.Transforms: %v", err)
	}

	for i := range xfA {
		if xfA[i] != xfB[i] {
			t.Fatalf("single-thread determinism mismatch on body %d:\n  A:  %+v\n  B:  %+v", i, xfA[i], xfB[i])
		}
		if xfA[i] != xfMT[i] {
			t.Fatalf("cross-worker (1 vs 4 workers) determinism mismatch on body %d:\n  1w: %+v\n  4w: %+v", i, xfA[i], xfMT[i])
		}
	}
}

func hashTransformsFNV(transforms []box3d.Transform) uint64 {
	h := fnv.New64a()
	var buf [28]byte
	for _, xf := range transforms {
		binary.LittleEndian.PutUint32(buf[0:4], math.Float32bits(float32(xf.P.X)))
		binary.LittleEndian.PutUint32(buf[4:8], math.Float32bits(float32(xf.P.Y)))
		binary.LittleEndian.PutUint32(buf[8:12], math.Float32bits(float32(xf.P.Z)))
		binary.LittleEndian.PutUint32(buf[12:16], math.Float32bits(xf.Q.X))
		binary.LittleEndian.PutUint32(buf[16:20], math.Float32bits(xf.Q.Y))
		binary.LittleEndian.PutUint32(buf[20:24], math.Float32bits(xf.Q.Z))
		binary.LittleEndian.PutUint32(buf[24:28], math.Float32bits(xf.Q.W))
		_, _ = h.Write(buf[:])
	}
	return h.Sum64()
}

func TestCrossCompilerGoldenTrace(t *testing.T) {
	w, bodies := buildDeterministicScene(t, 1)
	xfs := make([]box3d.Transform, len(bodies))

	if box3d.IsDoublePrecision() {
		t.Skip("single-precision golden trace; double-precision trace verified in TestDoublePrecisionGoldenTrace")
	}
	// colliding bodies at ticks 30, 60, 120, 180, and 300. Both Clang and GCC builds
	// (with FP contraction disabled) must reproduce these exact bit patterns.
	wantCheckpoints := []struct {
		tick int
		hash uint64
	}{
		{tick: 30, hash: 0xa52857a14c3b0758},
		{tick: 60, hash: 0xa828810fc572ba68},
		{tick: 120, hash: 0x6ed117715b653493},
		{tick: 180, hash: 0x51758372049da6d5},
		{tick: 300, hash: 0x4864a89cf405f5cc},
	}

	nextIdx := 0
	for tick := 1; tick <= 300; tick++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step(%d): %v", tick, err)
		}
		if nextIdx < len(wantCheckpoints) && tick == wantCheckpoints[nextIdx].tick {
			if err := w.Transforms(bodies, xfs); err != nil {
				t.Fatalf("Transforms(%d): %v", tick, err)
			}
			got := hashTransformsFNV(xfs)
			if got != wantCheckpoints[nextIdx].hash {
				t.Fatalf("golden trace mismatch at tick %d: got %#x, want %#x", tick, got, wantCheckpoints[nextIdx].hash)
			}
			nextIdx++
		}
	}

	// Also verify exact final IEEE-754 float32 position bits on body 0 and body 11.
	const (
		wantB0X  uint32 = 0xc093de06
		wantB0Y  uint32 = 0xc0c5e956
		wantB0Z  uint32 = 0x3ee61c73
		wantB11X uint32 = 0x3fec51ea
		wantB11Y uint32 = 0x40719acf
		wantB11Z uint32 = 0x3eb328d8
	)
	if got := math.Float32bits(float32(xfs[0].P.X)); got != wantB0X {
		t.Fatalf("body 0 final P.X bits: got %#x, want %#x", got, wantB0X)
	}
	if got := math.Float32bits(float32(xfs[0].P.Y)); got != wantB0Y {
		t.Fatalf("body 0 final P.Y bits: got %#x, want %#x", got, wantB0Y)
	}
	if got := math.Float32bits(float32(xfs[0].P.Z)); got != wantB0Z {
		t.Fatalf("body 0 final P.Z bits: got %#x, want %#x", got, wantB0Z)
	}
	if got := math.Float32bits(float32(xfs[11].P.X)); got != wantB11X {
		t.Fatalf("body 11 final P.X bits: got %#x, want %#x", got, wantB11X)
	}
	if got := math.Float32bits(float32(xfs[11].P.Y)); got != wantB11Y {
		t.Fatalf("body 11 final P.Y bits: got %#x, want %#x", got, wantB11Y)
	}
	if got := math.Float32bits(float32(xfs[11].P.Z)); got != wantB11Z {
		t.Fatalf("body 11 final P.Z bits: got %#x, want %#x", got, wantB11Z)
	}
}

func TestBodySetTargetTransformAndWorldCenterOfMass(t *testing.T) {
	w := newZUpWorld(t, 1)

	// 1. Offset shape on a dynamic body shifts WorldCenterOfMass away from body origin.
	dynDef := box3d.DefaultBodyDef()
	dynDef.Type = box3d.DynamicBody
	dynDef.Position = box3d.Pos{X: 10, Y: -4, Z: 2}
	dynBody, err := w.CreateBody(dynDef)
	if err != nil {
		t.Fatalf("CreateBody(dynamic): %v", err)
	}
	offsetBox := box3d.NewBox(0.5, 0.5, 0.5)
	offsetBox.Center = box3d.Vec3{X: 1.5, Y: -2.0, Z: 0.75}
	if _, err := dynBody.CreateBoxShape(box3d.DefaultShapeDef(), offsetBox); err != nil {
		t.Fatalf("CreateBoxShape(offset): %v", err)
	}
	com, err := dynBody.WorldCenterOfMass()
	if err != nil {
		t.Fatalf("WorldCenterOfMass: %v", err)
	}
	if math.Abs(float64(com.X)-11.5) > 1e-4 ||
		math.Abs(float64(com.Y)-(-6.0)) > 1e-4 ||
		math.Abs(float64(com.Z)-2.75) > 1e-4 {
		t.Fatalf("unexpected WorldCenterOfMass: got %+v, want (11.5, -6.0, 2.75)", com)
	}

	// 2. Kinematic body driven via SetTargetTransform acquires solver velocities
	// and reaches target after World.Step(dt, substeps).
	kinDef := box3d.DefaultBodyDef()
	kinDef.Type = box3d.KinematicBody
	kinDef.Position = box3d.Pos{X: 0, Y: 0, Z: 1}
	kinBody, err := w.CreateBody(kinDef)
	if err != nil {
		t.Fatalf("CreateBody(kinematic): %v", err)
	}
	if _, err := kinBody.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(1, 1, 0.25)); err != nil {
		t.Fatalf("CreateBoxShape(kinematic): %v", err)
	}

	const dt = float32(1.0 / 60.0)
	targetRot, err := box3d.QuatFromAxisAngle(box3d.Vec3{Z: 1}, 0.2)
	if err != nil {
		t.Fatalf("QuatFromAxisAngle: %v", err)
	}
	target := box3d.Transform{
		P: box3d.Pos{X: 0.5, Y: -0.25, Z: 1.1},
		Q: targetRot,
	}
	if err := kinBody.SetTargetTransform(target, dt, true); err != nil {
		t.Fatalf("SetTargetTransform: %v", err)
	}

	linVel, err := kinBody.LinearVelocity()
	if err != nil {
		t.Fatalf("LinearVelocity: %v", err)
	}
	if math.Abs(float64(linVel.X)-30.0) > 1e-2 ||
		math.Abs(float64(linVel.Y)-(-15.0)) > 1e-2 ||
		math.Abs(float64(linVel.Z)-6.0) > 1e-2 {
		t.Fatalf("unexpected kinematic LinearVelocity: got %+v, want (30, -15, 6)", linVel)
	}
	angVel, err := kinBody.AngularVelocity()
	if err != nil {
		t.Fatalf("AngularVelocity: %v", err)
	}
	if !(angVel.Z > 10.0) {
		t.Fatalf("expected positive Z angular velocity toward targetRot, got %+v", angVel)
	}

	if err := w.Step(dt, 4); err != nil {
		t.Fatalf("Step: %v", err)
	}
	gotXF, err := kinBody.Transform()
	if err != nil {
		t.Fatalf("Transform: %v", err)
	}
	if math.Abs(float64(gotXF.P.X-target.P.X)) > 1e-4 ||
		math.Abs(float64(gotXF.P.Y-target.P.Y)) > 1e-4 ||
		math.Abs(float64(gotXF.P.Z-target.P.Z)) > 1e-4 {
		t.Fatalf("kinematic position did not reach target: got %+v, want %+v", gotXF.P, target.P)
	}
	dot := math.Abs(float64(gotXF.Q.X*target.Q.X + gotXF.Q.Y*target.Q.Y + gotXF.Q.Z*target.Q.Z + gotXF.Q.W*target.Q.W))
	if dot < 0.9995 {
		t.Fatalf("kinematic rotation did not reach target: got %+v, want %+v (|dot|=%f)", gotXF.Q, target.Q, dot)
	}

	// 3. Invalid dt values (<= 0, sub-nanosecond overflow hazard, NaN) are rejected cleanly.
	if err := kinBody.SetTargetTransform(target, 0, true); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("SetTargetTransform(dt=0): got %v, want ErrInvalidStep", err)
	}
	if err := kinBody.SetTargetTransform(target, 1e-38, true); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("SetTargetTransform(dt=1e-38): got %v, want ErrInvalidStep", err)
	}
	if err := kinBody.SetTargetTransform(target, float32(math.NaN()), true); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("SetTargetTransform(dt=NaN): got %v, want ErrNonFinite", err)
	}
}

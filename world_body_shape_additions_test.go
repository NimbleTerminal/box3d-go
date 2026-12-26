package box3d_test

import (
	"errors"
	"math"
	"runtime"
	"strings"
	"sync"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func near32(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

func TestWorldRestitutionInertiaAndSIMDSettings(t *testing.T) {
	if n := box3d.GetMaxManifoldPoints(); n < 1 || n > 64 {
		t.Fatalf("GetMaxManifoldPoints() = %d", n)
	}
	if (runtime.GOARCH == "arm64" || runtime.GOARCH == "wasm") && box3d.IsAVX2Available() {
		t.Fatalf("IsAVX2Available() = true on %s", runtime.GOARCH)
	}

	// Defaults flow from DefaultWorldDef into the world.
	w := newZUpWorld(t, 1)
	if n, err := w.RestitutionIterations(); err != nil || n != 2 {
		t.Fatalf("RestitutionIterations() = (%d, %v), want (2, nil)", n, err)
	}
	if on, err := w.IsRestitutionPropagationEnabled(); err != nil || on {
		t.Fatalf("IsRestitutionPropagationEnabled() = (%v, %v), want (false, nil)", on, err)
	}
	if tol, err := w.IsotropicInertiaTolerance(); err != nil || !near32(tol, 0.2, 1e-6) {
		t.Fatalf("IsotropicInertiaTolerance() = (%v, %v), want (0.2, nil)", tol, err)
	}

	// Non-default definition values are applied at creation.
	wdef := box3d.DefaultWorldDef()
	wdef.RestitutionIterations = 7
	wdef.EnableRestitutionPropagation = true
	wdef.IsotropicInertiaTolerance = 0.05
	w2, err := box3d.NewWorld(wdef)
	if err != nil {
		t.Fatalf("NewWorld: %v", err)
	}
	defer func() { _ = w2.Destroy() }()
	if n, err := w2.RestitutionIterations(); err != nil || n != 7 {
		t.Fatalf("w2.RestitutionIterations() = (%d, %v), want (7, nil)", n, err)
	}
	if on, err := w2.IsRestitutionPropagationEnabled(); err != nil || !on {
		t.Fatalf("w2.IsRestitutionPropagationEnabled() = (%v, %v), want (true, nil)", on, err)
	}
	if tol, err := w2.IsotropicInertiaTolerance(); err != nil || !near32(tol, 0.05, 1e-6) {
		t.Fatalf("w2.IsotropicInertiaTolerance() = (%v, %v), want (0.05, nil)", tol, err)
	}

	// Setters round-trip.
	if err := w.SetRestitutionIterations(box3d.MaxRestitutionIterations); err != nil {
		t.Fatalf("SetRestitutionIterations(max): %v", err)
	}
	if n, _ := w.RestitutionIterations(); n != box3d.MaxRestitutionIterations {
		t.Fatalf("RestitutionIterations() = %d, want %d", n, box3d.MaxRestitutionIterations)
	}
	if err := w.SetRestitutionIterations(0); err != nil {
		t.Fatalf("SetRestitutionIterations(0): %v", err)
	}
	if err := w.EnableRestitutionPropagation(true); err != nil {
		t.Fatalf("EnableRestitutionPropagation: %v", err)
	}
	if on, _ := w.IsRestitutionPropagationEnabled(); !on {
		t.Fatalf("restitution propagation not enabled after EnableRestitutionPropagation(true)")
	}
	if err := w.SetIsotropicInertiaTolerance(1); err != nil {
		t.Fatalf("SetIsotropicInertiaTolerance(1): %v", err)
	}
	if tol, _ := w.IsotropicInertiaTolerance(); tol != 1 {
		t.Fatalf("IsotropicInertiaTolerance() = %v, want 1", tol)
	}
	if err := w.EnableSSE2Fallback(true); err != nil {
		t.Fatalf("EnableSSE2Fallback(true): %v", err)
	}
	if err := w.Step(1.0/60.0, 4); err != nil {
		t.Fatalf("Step with SSE2 fallback: %v", err)
	}
	if err := w.EnableSSE2Fallback(false); err != nil {
		t.Fatalf("EnableSSE2Fallback(false): %v", err)
	}

	// Invalid inputs are rejected before reaching Box3D.
	if err := w.SetRestitutionIterations(-1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("SetRestitutionIterations(-1) = %v, want ErrInvalidConfig", err)
	}
	if err := w.SetRestitutionIterations(box3d.MaxRestitutionIterations + 1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("SetRestitutionIterations(max+1) = %v, want ErrInvalidConfig", err)
	}
	if err := w.SetIsotropicInertiaTolerance(float32(math.NaN())); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("SetIsotropicInertiaTolerance(NaN) = %v, want ErrNonFinite", err)
	}
	if err := w.SetIsotropicInertiaTolerance(1.5); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("SetIsotropicInertiaTolerance(1.5) = %v, want ErrInvalidConfig", err)
	}
	bad := box3d.DefaultWorldDef()
	bad.RestitutionIterations = box3d.MaxRestitutionIterations + 1
	if _, err := box3d.NewWorld(bad); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("NewWorld(RestitutionIterations too large) = %v, want ErrInvalidConfig", err)
	}
	bad = box3d.DefaultWorldDef()
	bad.IsotropicInertiaTolerance = float32(math.Inf(1))
	if _, err := box3d.NewWorld(bad); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("NewWorld(IsotropicInertiaTolerance = +Inf) = %v, want ErrNonFinite", err)
	}

	// Destroyed worlds are rejected.
	dead, err := box3d.NewWorld(box3d.DefaultWorldDef())
	if err != nil {
		t.Fatalf("NewWorld(dead): %v", err)
	}
	if err := dead.Destroy(); err != nil {
		t.Fatalf("dead.Destroy: %v", err)
	}
	if _, err := dead.RestitutionIterations(); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("dead.RestitutionIterations() = %v, want ErrInvalidWorld", err)
	}
	if err := dead.EnableSSE2Fallback(true); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("dead.EnableSSE2Fallback() = %v, want ErrInvalidWorld", err)
	}
	if _, err := dead.BeginStep(1.0/60.0, 4); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("dead.BeginStep() = %v, want ErrInvalidWorld", err)
	}
}

func TestBodySafetyFactorFastRotationAndExtents(t *testing.T) {
	w := newZUpWorld(t, 1)

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{Z: 5}
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	if sf, err := body.SafetyFactor(); err != nil || !near32(sf, 0.5, 1e-6) {
		t.Fatalf("SafetyFactor() = (%v, %v), want (0.5, nil)", sf, err)
	}
	if on, err := body.IsFastRotationAllowed(); err != nil || on {
		t.Fatalf("IsFastRotationAllowed() = (%v, %v), want (false, nil)", on, err)
	}

	// Definition values are applied at creation.
	bdef2 := box3d.DefaultBodyDef()
	bdef2.Type = box3d.DynamicBody
	bdef2.Position = box3d.Pos{X: 10, Z: 5}
	bdef2.SafetyFactor = 0.125
	bdef2.AllowFastRotation = true
	body2, err := w.CreateBody(bdef2)
	if err != nil {
		t.Fatalf("CreateBody(body2): %v", err)
	}
	if sf, err := body2.SafetyFactor(); err != nil || !near32(sf, 0.125, 1e-6) {
		t.Fatalf("body2.SafetyFactor() = (%v, %v), want (0.125, nil)", sf, err)
	}
	if on, err := body2.IsFastRotationAllowed(); err != nil || !on {
		t.Fatalf("body2.IsFastRotationAllowed() = (%v, %v), want (true, nil)", on, err)
	}

	if err := body.SetSafetyFactor(0.01); err != nil {
		t.Fatalf("SetSafetyFactor(0.01): %v", err)
	}
	if sf, _ := body.SafetyFactor(); !near32(sf, 0.01, 1e-7) {
		t.Fatalf("SafetyFactor() after set = %v, want 0.01", sf)
	}
	if err := body.AllowFastRotation(true); err != nil {
		t.Fatalf("AllowFastRotation(true): %v", err)
	}
	if on, _ := body.IsFastRotationAllowed(); !on {
		t.Fatalf("IsFastRotationAllowed() = false after AllowFastRotation(true)")
	}
	if err := body.AllowFastRotation(false); err != nil {
		t.Fatalf("AllowFastRotation(false): %v", err)
	}
	if on, _ := body.IsFastRotationAllowed(); on {
		t.Fatalf("IsFastRotationAllowed() = true after AllowFastRotation(false)")
	}

	if err := body.SetSafetyFactor(float32(math.NaN())); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("SetSafetyFactor(NaN) = %v, want ErrNonFinite", err)
	}
	if err := body.SetSafetyFactor(-0.1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("SetSafetyFactor(-0.1) = %v, want ErrInvalidConfig", err)
	}
	badDef := box3d.DefaultBodyDef()
	badDef.SafetyFactor = -1
	if _, err := w.CreateBody(badDef); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("CreateBody(SafetyFactor = -1) = %v, want ErrInvalidConfig", err)
	}

	// Extents of a centered 1 x 2 x 3 half-extent box.
	sdef := box3d.DefaultShapeDef()
	if _, err := body.CreateBoxShape(sdef, box3d.NewBox(1, 2, 3)); err != nil {
		t.Fatalf("CreateBoxShape: %v", err)
	}
	minExt, err := body.MinExtent()
	if err != nil || !near32(minExt, 1, 0.05) {
		t.Fatalf("MinExtent() = (%v, %v), want about 1", minExt, err)
	}
	maxExt, err := body.MaxExtent()
	if err != nil || !near32(maxExt.X, 1, 0.05) || !near32(maxExt.Y, 2, 0.05) || !near32(maxExt.Z, 3, 0.05) {
		t.Fatalf("MaxExtent() = (%+v, %v), want about (1, 2, 3)", maxExt, err)
	}
	maxOrigin, err := body.MaxExtentOrigin()
	if err != nil || !near32(maxOrigin.X, 1, 0.05) || !near32(maxOrigin.Y, 2, 0.05) || !near32(maxOrigin.Z, 3, 0.05) {
		t.Fatalf("MaxExtentOrigin() = (%+v, %v), want about (1, 2, 3)", maxOrigin, err)
	}

	// An offset shape moves the center of mass, so the origin extent grows by the offset.
	if _, err := body2.CreateBoxShape(sdef, box3d.Box{
		HalfExtents: box3d.Vec3{X: 1, Y: 1, Z: 1},
		Center:      box3d.Vec3{X: 4},
		Rotation:    box3d.IdentityQuat(),
	}); err != nil {
		t.Fatalf("CreateBoxShape(offset): %v", err)
	}
	maxExt2, err := body2.MaxExtent()
	if err != nil || !near32(maxExt2.X, 1, 0.05) {
		t.Fatalf("body2.MaxExtent() = (%+v, %v), want X about 1", maxExt2, err)
	}
	maxOrigin2, err := body2.MaxExtentOrigin()
	if err != nil || !near32(maxOrigin2.X, 5, 0.05) || !near32(maxOrigin2.Y, 1, 0.05) {
		t.Fatalf("body2.MaxExtentOrigin() = (%+v, %v), want about (5, 1, 1)", maxOrigin2, err)
	}

	// Stale handles.
	if err := body.Destroy(); err != nil {
		t.Fatalf("body.Destroy: %v", err)
	}
	if _, err := body.SafetyFactor(); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("stale SafetyFactor() = %v, want ErrInvalidBody", err)
	}
	if err := body.AllowFastRotation(true); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("stale AllowFastRotation() = %v, want ErrInvalidBody", err)
	}
	if _, err := body.MaxExtent(); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("stale MaxExtent() = %v, want ErrInvalidBody", err)
	}
}

func TestShapeNameAndSpeculativeContactDef(t *testing.T) {
	w := newZUpWorld(t, 1)
	addStaticGround(t, w)

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{Z: 2}
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}

	sdef := box3d.DefaultShapeDef()
	if !sdef.EnableSpeculativeContact {
		t.Fatalf("DefaultShapeDef().EnableSpeculativeContact = false, want true")
	}
	sdef.Name = "hull-plate"
	named, err := body.CreateBoxShape(sdef, box3d.NewBox(0.5, 0.5, 0.5))
	if err != nil {
		t.Fatalf("CreateBoxShape(named): %v", err)
	}
	if name, err := named.Name(); err != nil || name != "hull-plate" {
		t.Fatalf("Name() = (%q, %v), want (\"hull-plate\", nil)", name, err)
	}

	sdef.Name = ""
	sdef.EnableSpeculativeContact = false
	plain, err := body.CreateSphereShape(sdef, box3d.Sphere{Center: box3d.Vec3{X: 2}, Radius: 0.5})
	if err != nil {
		t.Fatalf("CreateSphereShape(plain): %v", err)
	}
	if name, err := plain.Name(); err != nil || name != "" {
		t.Fatalf("unnamed Name() = (%q, %v), want (\"\", nil)", name, err)
	}
	if err := plain.SetName("float"); err != nil {
		t.Fatalf("SetName: %v", err)
	}
	if name, _ := plain.Name(); name != "float" {
		t.Fatalf("Name() after SetName = %q, want \"float\"", name)
	}
	// The other shape keeps its own name.
	if name, _ := named.Name(); name != "hull-plate" {
		t.Fatalf("named.Name() changed to %q", name)
	}

	long := strings.Repeat("n", 200)
	if err := plain.SetName(long); err != nil {
		t.Fatalf("SetName(long): %v", err)
	}
	if name, _ := plain.Name(); name != long[:box3d.MaxShapeNameLength] {
		t.Fatalf("long Name() has length %d, want %d", len(name), box3d.MaxShapeNameLength)
	}

	// A shape without speculative contacts still simulates and lands on the ground.
	for range 120 {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	if p, err := body.Position(); err != nil || p.Z < 0.3 || p.Z > 1.0 {
		t.Fatalf("resting Position() = (%+v, %v), want Z near 0.5", p, err)
	}

	if err := plain.Destroy(true); err != nil {
		t.Fatalf("plain.Destroy: %v", err)
	}
	if _, err := plain.Name(); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("stale Name() = %v, want ErrInvalidShape", err)
	}
	if err := plain.SetName("x"); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("stale SetName() = %v, want ErrInvalidShape", err)
	}
}

// floatSphere creates a dynamic sphere of the given density centered at z and returns its body and shape.
func floatSphere(t *testing.T, w box3d.World, x, z, density float32) (box3d.Body, box3d.Shape) {
	t.Helper()
	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{X: box3d.PosScalar(x), Z: box3d.PosScalar(z)}
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	sdef := box3d.DefaultShapeDef()
	sdef.Density = density
	shape, err := body.CreateSphereShape(sdef, box3d.Sphere{Radius: 0.5})
	if err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}
	return body, shape
}

func TestShapeApplyBuoyancy(t *testing.T) {
	w := newZUpWorld(t, 1)
	up := box3d.Vec3{Z: 1}
	surface := box3d.Pos{} // water surface is the plane z = 0

	// Half the density of water: floats half submerged, so its center settles near z = 0.
	light, lightShape := floatSphere(t, w, 0, 0.4, 500)
	// Twice the density of water: sinks, but more slowly than free fall.
	heavy, heavyShape := floatSphere(t, w, 5, 0, 2000)
	// Same heavy sphere with no buoyancy applied.
	free, _ := floatSphere(t, w, 10, 0, 2000)
	// Buoyancy with an unnormalized normal must behave exactly like the unit normal.
	lightB, lightShapeB := floatSphere(t, w, 15, 0.4, 500)

	for range 240 {
		if err := lightShape.ApplyBuoyancy(up, surface, 1000, box3d.Vec3{}, 2, 1, true); err != nil {
			t.Fatalf("light ApplyBuoyancy: %v", err)
		}
		if err := heavyShape.ApplyBuoyancy(up, surface, 1000, box3d.Vec3{}, 2, 1, true); err != nil {
			t.Fatalf("heavy ApplyBuoyancy: %v", err)
		}
		if err := lightShapeB.ApplyBuoyancy(box3d.Vec3{Z: 7}, surface, 1000, box3d.Vec3{}, 2, 1, true); err != nil {
			t.Fatalf("lightB ApplyBuoyancy: %v", err)
		}
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}

	lp, _ := light.Position()
	lv, _ := light.LinearVelocity()
	if math.Abs(float64(lp.Z)) > 0.1 || math.Abs(float64(lv.Z)) > 0.2 {
		t.Fatalf("half-density sphere should float with its center near the surface: z=%v vz=%v", lp.Z, lv.Z)
	}
	lpB, _ := lightB.Position()
	if lpB.Z != lp.Z {
		t.Fatalf("unnormalized water normal changed the result: z=%v vs %v", lpB.Z, lp.Z)
	}
	hp, _ := heavy.Position()
	fp, _ := free.Position()
	if hp.Z > -1 {
		t.Fatalf("double-density sphere should sink: z=%v", hp.Z)
	}
	if fp.Z >= hp.Z-1 {
		t.Fatalf("buoyancy and drag should slow the sinking sphere: buoyant z=%v, free z=%v", hp.Z, fp.Z)
	}

	// A current drags a floating shape along.
	if err := light.SetLinearVelocity(box3d.Vec3{}); err != nil {
		t.Fatalf("SetLinearVelocity: %v", err)
	}
	for range 120 {
		if err := lightShape.ApplyBuoyancy(up, surface, 1000, box3d.Vec3{X: 3}, 2, 1, true); err != nil {
			t.Fatalf("current ApplyBuoyancy: %v", err)
		}
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
	}
	if cv, _ := light.LinearVelocity(); cv.X < 1 || cv.X > 3.01 {
		t.Fatalf("water current should carry the floating sphere toward 3 m/s: vx=%v", cv.X)
	}

	// Invalid inputs are rejected before reaching Box3D.
	nan := float32(math.NaN())
	cases := []struct {
		name    string
		normal  box3d.Vec3
		pos     box3d.Pos
		density float32
		vel     box3d.Vec3
		lin     float32
		ang     float32
		want    error
	}{
		{"zero normal", box3d.Vec3{}, surface, 1000, box3d.Vec3{}, 1, 1, box3d.ErrInvalidConfig},
		{"NaN normal", box3d.Vec3{Z: nan}, surface, 1000, box3d.Vec3{}, 1, 1, box3d.ErrNonFinite},
		{"NaN position", up, box3d.Pos{X: box3d.PosScalar(math.NaN())}, 1000, box3d.Vec3{}, 1, 1, box3d.ErrNonFinite},
		{"negative density", up, surface, -1, box3d.Vec3{}, 1, 1, box3d.ErrInvalidConfig},
		{"Inf density", up, surface, float32(math.Inf(1)), box3d.Vec3{}, 1, 1, box3d.ErrNonFinite},
		{"NaN current", up, surface, 1000, box3d.Vec3{Y: nan}, 1, 1, box3d.ErrNonFinite},
		{"negative linear drag", up, surface, 1000, box3d.Vec3{}, -1, 1, box3d.ErrInvalidConfig},
		{"negative angular drag", up, surface, 1000, box3d.Vec3{}, 1, -1, box3d.ErrInvalidConfig},
	}
	for _, c := range cases {
		if err := lightShape.ApplyBuoyancy(c.normal, c.pos, c.density, c.vel, c.lin, c.ang, true); !errors.Is(err, c.want) {
			t.Fatalf("ApplyBuoyancy(%s) = %v, want %v", c.name, err, c.want)
		}
	}

	// Mesh shapes are not supported.
	mdef := box3d.DefaultMeshDef()
	mdef.Vertices = []box3d.Vec3{{X: -1, Y: -1, Z: -5}, {X: 1, Y: -1, Z: -5}, {X: 1, Y: 1, Z: -5}, {X: -1, Y: 1, Z: -5}}
	mdef.Indices = []uint32{0, 1, 2, 0, 2, 3}
	mesh, err := box3d.NewMesh(mdef)
	if err != nil {
		t.Fatalf("NewMesh: %v", err)
	}
	defer func() { _ = mesh.Destroy() }()
	meshBody, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody(mesh): %v", err)
	}
	meshShape, err := meshBody.CreateMeshShape(box3d.DefaultShapeDef(), mesh, box3d.Vec3{X: 1, Y: 1, Z: 1})
	if err != nil {
		t.Fatalf("CreateMeshShape: %v", err)
	}
	if err := meshShape.ApplyBuoyancy(up, surface, 1000, box3d.Vec3{}, 1, 1, true); !errors.Is(err, box3d.ErrShapeTypeMismatch) {
		t.Fatalf("mesh ApplyBuoyancy = %v, want ErrShapeTypeMismatch", err)
	}

	if err := heavyShape.Destroy(true); err != nil {
		t.Fatalf("heavyShape.Destroy: %v", err)
	}
	if err := heavyShape.ApplyBuoyancy(up, surface, 1000, box3d.Vec3{}, 1, 1, true); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("stale ApplyBuoyancy = %v, want ErrInvalidShape", err)
	}
}

func TestContactHitEventVelocities(t *testing.T) {
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{Z: -9.81}
	wdef.HitEventThreshold = 1
	w, err := box3d.NewWorld(wdef)
	if err != nil {
		t.Fatalf("NewWorld: %v", err)
	}
	defer func() { _ = w.Destroy() }()
	addStaticGround(t, w)

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{Z: 3}
	bdef.LinearVelocity = box3d.Vec3{X: 1.5}
	bdef.AngularVelocity = box3d.Vec3{Y: 2}
	ball, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	sdef := box3d.DefaultShapeDef()
	sdef.EnableHitEvents = true
	sdef.EnableContactEvents = true
	ballShape, err := ball.CreateSphereShape(sdef, box3d.Sphere{Radius: 0.5})
	if err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}

	var hit *box3d.ContactHitEvent
	for tick := 0; tick < 240 && hit == nil; tick++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
		ev, err := w.ContactEvents()
		if err != nil {
			t.Fatalf("ContactEvents: %v", err)
		}
		if len(ev.Hit) > 0 {
			h := ev.Hit[0]
			hit = &h
		}
	}
	if hit == nil {
		t.Fatalf("no hit event for a sphere dropped from 2.5 m")
	}

	ballLin, ballAng := hit.LinearVelocityA, hit.AngularVelocityA
	groundLin, groundAng := hit.LinearVelocityB, hit.AngularVelocityB
	if hit.ShapeB == ballShape {
		ballLin, ballAng = hit.LinearVelocityB, hit.AngularVelocityB
		groundLin, groundAng = hit.LinearVelocityA, hit.AngularVelocityA
	} else if hit.ShapeA != ballShape {
		t.Fatalf("hit event does not involve the ball: %+v", hit)
	}
	if groundLin != (box3d.Vec3{}) || groundAng != (box3d.Vec3{}) {
		t.Fatalf("static ground reported velocity %+v / %+v, want zero", groundLin, groundAng)
	}
	// The ball arrives moving down at about the approach speed, still carrying its sideways and spin velocity.
	if ballLin.Z >= 0 || !near32(-ballLin.Z, hit.ApproachSpeed, 0.5) {
		t.Fatalf("ball pre-solve vertical velocity %v does not match approach speed %v", ballLin.Z, hit.ApproachSpeed)
	}
	if !near32(ballLin.X, 1.5, 0.1) {
		t.Fatalf("ball pre-solve sideways velocity = %v, want about 1.5", ballLin.X)
	}
	if !near32(ballAng.Y, 2, 0.2) {
		t.Fatalf("ball pre-solve spin = %v, want about 2", ballAng.Y)
	}
}

// runPullStep drives one pull-model step to completion, running each batch with run.
func runPullStep(t *testing.T, w box3d.World, run func([]box3d.StepTask)) {
	t.Helper()
	batch, err := w.BeginStep(1.0/60.0, 4)
	if err != nil {
		t.Fatalf("BeginStep: %v", err)
	}
	for !batch.Done() {
		run(batch.Tasks)
		run(batch.JoinTasks)
		if batch, err = w.ContinueStep(); err != nil {
			t.Fatalf("ContinueStep: %v", err)
		}
	}
}

func TestPullModelStepMatchesStep(t *testing.T) {
	sequential := func(tasks []box3d.StepTask) {
		for _, task := range tasks {
			// A join task was already run with its own batch; running it again reports ErrInvalidStep.
			if err := task.Run(); err != nil && !errors.Is(err, box3d.ErrInvalidStep) {
				panic(err)
			}
		}
	}
	concurrent := func(tasks []box3d.StepTask) {
		var wg sync.WaitGroup
		for _, task := range tasks {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := task.Run(); err != nil && !errors.Is(err, box3d.ErrInvalidStep) {
					panic(err)
				}
			}()
		}
		wg.Wait()
	}

	workerCounts := []int{1, 4}
	for _, workers := range workerCounts {
		ref, refBodies := buildDeterministicScene(t, workers)
		seq, seqBodies := buildDeterministicScene(t, workers)
		par, parBodies := buildDeterministicScene(t, workers)
		refXf := make([]box3d.Transform, len(refBodies))
		seqXf := make([]box3d.Transform, len(seqBodies))
		parXf := make([]box3d.Transform, len(parBodies))

		for tick := 1; tick <= 120; tick++ {
			if err := ref.Step(1.0/60.0, 4); err != nil {
				t.Fatalf("ref.Step: %v", err)
			}
			runPullStep(t, seq, sequential)
			runPullStep(t, par, concurrent)
		}
		if err := ref.Transforms(refBodies, refXf); err != nil {
			t.Fatalf("ref.Transforms: %v", err)
		}
		if err := seq.Transforms(seqBodies, seqXf); err != nil {
			t.Fatalf("seq.Transforms: %v", err)
		}
		if err := par.Transforms(parBodies, parXf); err != nil {
			t.Fatalf("par.Transforms: %v", err)
		}
		for i := range refXf {
			if refXf[i] != seqXf[i] {
				t.Fatalf("workers=%d: sequential pull step diverged from Step on body %d:\n  step: %+v\n  pull: %+v", workers, i, refXf[i], seqXf[i])
			}
			if refXf[i] != parXf[i] {
				t.Fatalf("workers=%d: concurrent pull step diverged from Step on body %d:\n  step: %+v\n  pull: %+v", workers, i, refXf[i], parXf[i])
			}
		}
	}
}

func TestPullModelStepLockingAndMisuse(t *testing.T) {
	w, bodies := buildDeterministicScene(t, 2)

	if _, err := w.ContinueStep(); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("ContinueStep without BeginStep = %v, want ErrInvalidStep", err)
	}
	if _, err := w.BeginStep(float32(math.NaN()), 4); !errors.Is(err, box3d.ErrNonFinite) && !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("BeginStep(NaN) = %v, want a step validation error", err)
	}
	if _, err := w.BeginStep(1.0/60.0, 0); err == nil {
		t.Fatalf("BeginStep(substeps = 0) succeeded")
	}
	// A rejected BeginStep must not leave the world locked.
	if err := w.Step(1.0/60.0, 4); err != nil {
		t.Fatalf("Step after rejected BeginStep: %v", err)
	}

	batch, err := w.BeginStep(1.0/60.0, 4)
	if err != nil {
		t.Fatalf("BeginStep: %v", err)
	}
	if batch.Done() || len(batch.Tasks) == 0 {
		t.Fatalf("first batch of a populated world is empty")
	}
	for _, task := range batch.Tasks {
		if task.Type.String() == "" {
			t.Fatalf("task has unknown type %d", task.Type)
		}
	}

	// The world is locked for the whole step.
	if _, err := w.BeginStep(1.0/60.0, 4); !errors.Is(err, box3d.ErrWorldLocked) {
		t.Fatalf("nested BeginStep = %v, want ErrWorldLocked", err)
	}
	if err := w.Step(1.0/60.0, 4); !errors.Is(err, box3d.ErrWorldLocked) {
		t.Fatalf("Step during pull step = %v, want ErrWorldLocked", err)
	}
	if err := w.Destroy(); !errors.Is(err, box3d.ErrWorldLocked) {
		t.Fatalf("Destroy during pull step = %v, want ErrWorldLocked", err)
	}
	if _, err := w.CreateBody(box3d.DefaultBodyDef()); !errors.Is(err, box3d.ErrWorldLocked) {
		t.Fatalf("CreateBody during pull step = %v, want ErrWorldLocked", err)
	}
	if err := w.SetRestitutionIterations(3); !errors.Is(err, box3d.ErrWorldLocked) {
		t.Fatalf("SetRestitutionIterations during pull step = %v, want ErrWorldLocked", err)
	}
	if err := bodies[0].SetSafetyFactor(0.2); !errors.Is(err, box3d.ErrWorldLocked) {
		t.Fatalf("SetSafetyFactor during pull step = %v, want ErrWorldLocked", err)
	}

	// Continuing before the batch has run is refused and leaves the step intact.
	if _, err := w.ContinueStep(); !errors.Is(err, box3d.ErrStepTasksPending) {
		t.Fatalf("ContinueStep with pending tasks = %v, want ErrStepTasksPending", err)
	}

	first := batch.Tasks[0]
	if err := first.Run(); err != nil {
		t.Fatalf("first.Run: %v", err)
	}
	if err := first.Run(); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("second Run of the same task = %v, want ErrInvalidStep", err)
	}

	// Finish the step.
	for _, task := range batch.Tasks[1:] {
		if err := task.Run(); err != nil {
			t.Fatalf("Run: %v", err)
		}
	}
	for {
		batch, err = w.ContinueStep()
		if err != nil {
			t.Fatalf("ContinueStep: %v", err)
		}
		if batch.Done() {
			break
		}
		for _, task := range batch.Tasks {
			if err := task.Run(); err != nil {
				t.Fatalf("Run: %v", err)
			}
		}
		for _, task := range batch.JoinTasks {
			if err := task.Run(); err != nil && !errors.Is(err, box3d.ErrInvalidStep) {
				t.Fatalf("join Run: %v", err)
			}
		}
	}

	// A task from a finished step cannot run, and the world is unlocked again.
	if err := first.Run(); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("Run after the step finished = %v, want ErrInvalidStep", err)
	}
	if _, err := w.ContinueStep(); !errors.Is(err, box3d.ErrInvalidStep) {
		t.Fatalf("ContinueStep after the step finished = %v, want ErrInvalidStep", err)
	}
	if err := w.SetRestitutionIterations(3); err != nil {
		t.Fatalf("SetRestitutionIterations after the step: %v", err)
	}
	if err := w.Step(1.0/60.0, 4); err != nil {
		t.Fatalf("Step after the pull step: %v", err)
	}
	if (box3d.StepTask{}).Run() == nil {
		t.Fatalf("zero StepTask ran")
	}
}

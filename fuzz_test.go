package box3d_test

import (
	"math"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func isFiniteFloat32(x float32) bool {
	f := float64(x)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func isFiniteVec3(v box3d.Vec3) bool {
	return isFiniteFloat32(v.X) && isFiniteFloat32(v.Y) && isFiniteFloat32(v.Z)
}

func isFiniteTransform(xf box3d.Transform) bool {
	return isFiniteFloat32(float32(xf.P.X)) && isFiniteFloat32(float32(xf.P.Y)) && isFiniteFloat32(float32(xf.P.Z)) &&
		isFiniteFloat32(xf.Q.X) && isFiniteFloat32(xf.Q.Y) && isFiniteFloat32(xf.Q.Z) && isFiniteFloat32(xf.Q.W)
}

func checkFuzzContactData(t *testing.T, label string, cd box3d.ContactData, requireTouching bool) {
	t.Helper()
	if !cd.Contact.IsValid() {
		t.Fatalf("%s: invalid Contact handle %+v", label, cd.Contact)
	}
	if !cd.ShapeA.IsValid() || !cd.ShapeB.IsValid() {
		t.Fatalf("%s: invalid shape handle A=%+v B=%+v", label, cd.ShapeA, cd.ShapeB)
	}
	if requireTouching && len(cd.Manifolds) == 0 {
		t.Fatalf("%s: touching contact returned 0 manifolds", label)
	}
	for i := range cd.Manifolds {
		m := &cd.Manifolds[i]
		if m.PointCount < 0 || m.PointCount > box3d.MaxManifoldPoints {
			t.Fatalf("%s: manifold[%d] PointCount=%d out of [0,%d]", label, i, m.PointCount, box3d.MaxManifoldPoints)
		}
		if !isFiniteVec3(m.Normal) || !isFiniteFloat32(m.TwistImpulse) ||
			!isFiniteVec3(m.FrictionImpulse) || !isFiniteVec3(m.RollingImpulse) {
			t.Fatalf("%s: non-finite manifold[%d]: %+v", label, i, *m)
		}
		for j, pt := range m.ActivePoints() {
			if !isFiniteVec3(pt.AnchorA) || !isFiniteVec3(pt.AnchorB) ||
				!isFiniteFloat32(pt.Separation) || !isFiniteFloat32(pt.BaseSeparation) ||
				!isFiniteFloat32(pt.NormalImpulse) || !isFiniteFloat32(pt.TotalNormalImpulse) ||
				!isFiniteFloat32(pt.NormalVelocity) {
				t.Fatalf("%s: non-finite manifold[%d].Points[%d]: %+v", label, i, j, pt)
			}
		}
	}
}

// FuzzGeometryInputs fuzzes box and sphere geometry parameters, material
// coefficients, local offsets, and quaternions across both static and dynamic
// bodies. Whenever shape creation succeeds, it steps the world and verifies
// that Box3D never asserts, crashes, or produces non-finite transforms.
func FuzzGeometryInputs(f *testing.F) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	ninf := float32(math.Inf(-1))
	tiny := float32(math.SmallestNonzeroFloat32)
	huge := float32(math.MaxFloat32)

	f.Add(true, false, float32(1000), float32(0.5), float32(0.1), float32(0.5), float32(0.5), float32(0.5), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(1), float32(0.5))
	f.Add(false, true, float32(1000), float32(0.6), float32(0.0), float32(50), float32(50), float32(10), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(2.0))
	f.Add(true, true, float32(0), float32(0), float32(0), float32(0), float32(1), float32(1), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(1), float32(0))
	f.Add(true, false, nan, float32(0.5), float32(0.2), float32(1), float32(1), float32(1), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(1), nan)
	f.Add(true, true, float32(1000), inf, ninf, huge, huge, huge, float32(1e4), float32(-1e4), float32(0), float32(1), float32(2), float32(3), float32(4), huge)
	f.Add(true, false, tiny, float32(0.3), float32(0.5), tiny, tiny, tiny, float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(1), tiny)
	f.Add(true, true, float32(1000), float32(0.5), float32(0.1), float32(40), float32(40), float32(40), float32(50), float32(50), float32(50), float32(0), float32(0), float32(0), float32(1), float32(40))
	f.Add(true, true, float32(1000), float32(0.4), float32(0.3), float32(0.0005), float32(0.001), float32(0.001), float32(0), float32(0), float32(0), float32(0), float32(0.70710677), float32(0), float32(0.70710677), float32(-5))
	f.Add(true, true, float32(1000), float32(0.4), float32(1.0), float32(675.0045), float32(0.001), float32(0.001), float32(0), float32(0), float32(0), float32(0), float32(0.70710677), float32(0), float32(0.70710677), float32(-5))
	f.Add(true, true, float32(1000), float32(0.4), float32(981.60004), float32(675.0045), float32(0.001), float32(0.001), float32(0), float32(0), float32(0), float32(0), float32(0.70710677), float32(0), float32(0.70710677), float32(-5))

	f.Fuzz(func(
		t *testing.T,
		isDynamic bool,
		deferMass bool,
		density, friction, restitution float32,
		hx, hy, hz float32,
		cx, cy, cz float32,
		qx, qy, qz, qw float32,
		radius float32,
	) {
		wdef := box3d.DefaultWorldDef()
		wdef.Gravity = box3d.Vec3{X: 0, Y: 0, Z: -9.81}
		w, err := box3d.NewWorld(wdef)
		if err != nil {
			t.Fatalf("NewWorld: %v", err)
		}
		defer func() {
			if derr := w.Destroy(); derr != nil {
				t.Fatalf("Destroy: %v", derr)
			}
		}()

		groundDef := box3d.DefaultBodyDef()
		groundDef.Type = box3d.StaticBody
		groundDef.Position = box3d.Pos{X: 0, Y: 0, Z: -10}
		ground, err := w.CreateBody(groundDef)
		if err != nil {
			t.Fatalf("CreateBody(ground): %v", err)
		}
		if _, err := ground.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(50, 50, 10)); err != nil {
			t.Fatalf("CreateBoxShape(ground): %v", err)
		}
		sensorDef := box3d.DefaultShapeDef()
		sensorDef.IsSensor = true
		sensorDef.EnableSensorEvents = true
		sensorShape, err := ground.CreateBoxShape(sensorDef, box3d.Box{
			Center:      box3d.Vec3{Z: 15},
			HalfExtents: box3d.Vec3{X: 50, Y: 50, Z: 10},
			Rotation:    box3d.IdentityQuat(),
		})
		if err != nil {
			t.Fatalf("CreateBoxShape(sensor): %v", err)
		}

		bdef := box3d.DefaultBodyDef()
		if isDynamic {
			bdef.Type = box3d.DynamicBody
		} else {
			bdef.Type = box3d.StaticBody
		}
		bdef.Position = box3d.Pos{X: 0, Y: 0, Z: 5}
		body, err := w.CreateBody(bdef)
		if err != nil {
			t.Fatalf("CreateBody(target): %v", err)
		}

		sdef := box3d.DefaultShapeDef()
		sdef.Density = density
		sdef.Friction = friction
		sdef.Restitution = restitution
		sdef.EnableSensorEvents = true
		sdef.EnableContactEvents = true
		sdef.EnableHitEvents = true
		sdef.UpdateBodyMass = !deferMass

		boxSpec := box3d.Box{
			HalfExtents: box3d.Vec3{X: hx, Y: hy, Z: hz},
			Center:      box3d.Vec3{X: cx, Y: cy, Z: cz},
			Rotation:    box3d.Quat{X: qx, Y: qy, Z: qz, W: qw},
		}
		sphereSpec := box3d.Sphere{
			Center: box3d.Vec3{X: cx, Y: cy, Z: cz},
			Radius: radius,
		}
		capSpec := box3d.Capsule{
			Center1: box3d.Vec3{X: cx, Y: cy, Z: cz},
			Center2: box3d.Vec3{X: cx + hx, Y: cy + hy, Z: cz + hz},
			Radius:  radius,
		}

		acceptedShapes := 0
		sBox, boxErr := body.CreateBoxShape(sdef, boxSpec)
		if boxErr == nil {
			if !sBox.IsValid() {
				t.Fatalf("CreateBoxShape returned invalid shape handle")
			}
			acceptedShapes++
		}
		sSphere, sphereErr := body.CreateSphereShape(sdef, sphereSpec)
		if sphereErr == nil {
			if !sSphere.IsValid() {
				t.Fatalf("CreateSphereShape returned invalid shape handle")
			}
			acceptedShapes++
		}
		sCap, capErr := body.CreateCapsuleShape(sdef, capSpec)
		if capErr == nil {
			if !sCap.IsValid() {
				t.Fatalf("CreateCapsuleShape returned invalid shape handle")
			}
			acceptedShapes++
		}

		if acceptedShapes == 0 {
			return
		}
		if deferMass {
			if err := body.ApplyMassFromShapes(); err != nil {
				t.Fatalf("ApplyMassFromShapes after accepted shapes: %v", err)
			}
		}

		// Every accepted dynamic body with positive density must exhibit finite,
		// non-zero angular response to a non-zero angular impulse.
		if isDynamic && density > 0 {
			if err := body.ApplyAngularImpulse(box3d.Vec3{X: 1, Y: 1, Z: 1}, true); err != nil {
				t.Fatalf("ApplyAngularImpulse: %v", err)
			}
			angVel, err := body.AngularVelocity()
			if err != nil {
				t.Fatalf("AngularVelocity: %v", err)
			}
			if !isFiniteFloat32(angVel.X) || !isFiniteFloat32(angVel.Y) || !isFiniteFloat32(angVel.Z) {
				t.Fatalf("non-finite angular velocity after impulse: %+v", angVel)
			}
			if angVel.X == 0 && angVel.Y == 0 && angVel.Z == 0 {
				t.Fatalf("accepted positive-density dynamic body lost all angular response (density=%g boxErr=%v sphereErr=%v)", density, boxErr, sphereErr)
			}
		}

		for step := 0; step < 3; step++ {
			if err := w.Step(1.0/60.0, 4); err != nil {
				t.Fatalf("Step(%d): %v", step, err)
			}
			bev, err := w.BodyEvents()
			if err != nil {
				t.Fatalf("BodyEvents(%d): %v", step, err)
			}
			for _, m := range bev.Move {
				if !m.Body.IsValid() || m.Body != body || !isFiniteTransform(m.Transform) {
					t.Fatalf("BodyEvents(%d): invalid move event %+v", step, m)
				}
			}
			sev, err := w.SensorEvents()
			if err != nil {
				t.Fatalf("SensorEvents(%d): %v", step, err)
			}
			for _, e := range sev.Begin {
				if !e.SensorShape.IsValid() || !e.VisitorShape.IsValid() {
					t.Fatalf("SensorEvents(%d) begin: invalid handle %+v", step, e)
				}
			}
			cev, err := w.ContactEvents()
			if err != nil {
				t.Fatalf("ContactEvents(%d): %v", step, err)
			}
			for _, b := range cev.Begin {
				if !b.ShapeA.IsValid() || !b.ShapeB.IsValid() {
					t.Fatalf("ContactEvents(%d) begin: invalid shape handle %+v", step, b)
				}
				if b.Contact.IsValid() {
					cd, err := b.Contact.Data()
					if err != nil {
						t.Fatalf("Contact.Data(%d): %v", step, err)
					}
					if cd.Contact != b.Contact {
						t.Fatalf("Contact.Data(%d): contact mismatch got %+v, want %+v", step, cd.Contact, b.Contact)
					}
					checkFuzzContactData(t, "Contact.Data", cd, false)
				}
			}
			for _, h := range cev.Hit {
				if !h.ShapeA.IsValid() || !h.ShapeB.IsValid() ||
					!isFiniteFloat32(float32(h.Point.X)) || !isFiniteFloat32(float32(h.Point.Y)) || !isFiniteFloat32(float32(h.Point.Z)) ||
					!isFiniteVec3(h.Normal) || !isFiniteFloat32(h.ApproachSpeed) {
					t.Fatalf("ContactEvents(%d) hit: invalid event %+v", step, h)
				}
			}
		}
		overlaps, err := sensorShape.SensorOverlaps()
		if err != nil {
			t.Fatalf("SensorOverlaps: %v", err)
		}
		for _, ov := range overlaps {
			ovBody, err := ov.Body()
			if !ov.IsValid() || err != nil || ovBody != body {
				t.Fatalf("SensorOverlaps: invalid visitor %+v (body=%+v err=%v)", ov, ovBody, err)
			}
		}
		cds, err := body.ContactData()
		if err != nil {
			t.Fatalf("Body.ContactData: %v", err)
		}
		for _, cd := range cds {
			checkFuzzContactData(t, "Body.ContactData", cd, true)
		}
		shapes, err := body.Shapes()
		if err != nil {
			t.Fatalf("Body.Shapes: %v", err)
		}
		if len(shapes) != acceptedShapes {
			t.Fatalf("Body.Shapes len = %d, want %d", len(shapes), acceptedShapes)
		}
		for _, s := range shapes {
			sBody, err := s.Body()
			if !s.IsValid() || err != nil || sBody != body {
				t.Fatalf("Body.Shapes: invalid shape %+v (body=%+v err=%v)", s, sBody, err)
			}
		}
		scds, err := shapes[0].ContactData()
		if err != nil {
			t.Fatalf("Shape.ContactData: %v", err)
		}
		if len(scds) > 0 {
			checkFuzzContactData(t, "Shape.ContactData", scds[0], true)
		}

		xf, err := body.Transform()
		if err != nil {
			t.Fatalf("Transform: %v", err)
		}
		if !isFiniteTransform(xf) {
			t.Fatalf("non-finite transform after step: %+v", xf)
		}
	})
}

// FuzzCollisionAssets fuzzes arbitrary byte buffers decoded into convex Hull point clouds,
// Triangle Mesh vertex/index buffers, and HeightField grids, stepping a simulation world
// whenever asset construction succeeds.
func FuzzCollisionAssets(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}, uint8(0), float32(1.0), float32(1000.0))
	f.Add([]byte("tetrahedron-mesh-heightfield-seed-data-0123456789abcdef"), uint8(40), float32(0.5), float32(500.0))
	f.Add([]byte{0xff, 0x7f, 0x80, 0x7f, 0x00, 0x00, 0xc0, 0x7f}, uint8(255), float32(-1.0), float32(0.0))

	f.Fuzz(func(t *testing.T, raw []byte, maxVerts uint8, scale float32, density float32) {
		var pts []box3d.Vec3
		for i := 0; i+12 <= len(raw) && len(pts) < 64; i += 12 {
			b0 := uint32(raw[i]) | uint32(raw[i+1])<<8 | uint32(raw[i+2])<<16 | uint32(raw[i+3])<<24
			b1 := uint32(raw[i+4]) | uint32(raw[i+5])<<8 | uint32(raw[i+6])<<16 | uint32(raw[i+7])<<24
			b2 := uint32(raw[i+8]) | uint32(raw[i+9])<<8 | uint32(raw[i+10])<<16 | uint32(raw[i+11])<<24
			pts = append(pts, box3d.Vec3{
				X: math.Float32frombits(b0),
				Y: math.Float32frombits(b1),
				Z: math.Float32frombits(b2),
			})
		}

		hull, hullErr := box3d.NewHull(pts, int(maxVerts))
		if hullErr == nil {
			defer func() { _ = hull.Destroy() }()
		}

		mdef := box3d.DefaultMeshDef()
		mdef.Vertices = pts
		for i := 0; i+3 <= len(raw) && len(mdef.Indices) < 96; i += 3 {
			if len(pts) > 0 && (raw[i]&0x80) == 0 {
				mdef.Indices = append(mdef.Indices,
					uint32(raw[i])%uint32(len(pts)),
					uint32(raw[i+1])%uint32(len(pts)),
					uint32(raw[i+2])%uint32(len(pts)),
				)
			} else {
				mdef.Indices = append(mdef.Indices, uint32(raw[i]), uint32(raw[i+1]), uint32(raw[i+2]))
			}
		}
		mesh, meshErr := box3d.NewMesh(mdef)
		if meshErr == nil {
			defer func() { _ = mesh.Destroy() }()
		}

		hfDef := box3d.DefaultHeightFieldDef()
		hfDef.CountX = 3
		hfDef.CountZ = 3
		hfDef.Scale = box3d.Vec3{X: scale, Y: scale, Z: scale}
		for i := 0; i+4 <= len(raw) && len(hfDef.Heights) < 9; i += 4 {
			bits := uint32(raw[i]) | uint32(raw[i+1])<<8 | uint32(raw[i+2])<<16 | uint32(raw[i+3])<<24
			hfDef.Heights = append(hfDef.Heights, math.Float32frombits(bits))
		}
		hf, hfErr := box3d.NewHeightField(hfDef)
		if hfErr == nil {
			defer func() { _ = hf.Destroy() }()
		}

		if hullErr != nil && meshErr != nil && hfErr != nil {
			return
		}

		wdef := box3d.DefaultWorldDef()
		wdef.Gravity = box3d.Vec3{Z: -9.81}
		w, err := box3d.NewWorld(wdef)
		if err != nil {
			t.Fatalf("NewWorld: %v", err)
		}
		defer func() { _ = w.Destroy() }()

		staticBody, err := w.CreateBody(box3d.DefaultBodyDef())
		if err != nil {
			t.Fatalf("CreateBody(static): %v", err)
		}
		if meshErr == nil {
			_, _ = staticBody.CreateMeshShape(box3d.DefaultShapeDef(), mesh, box3d.Vec3{X: scale, Y: scale, Z: scale})
		}
		if hfErr == nil {
			_, _ = staticBody.CreateHeightFieldShape(box3d.DefaultShapeDef(), hf)
		}

		if hullErr == nil {
			ddef := box3d.DefaultBodyDef()
			ddef.Type = box3d.DynamicBody
			ddef.Position = box3d.Pos{Z: 3}
			dyn, err := w.CreateBody(ddef)
			if err != nil {
				t.Fatalf("CreateBody(dynamic): %v", err)
			}
			sdef := box3d.DefaultShapeDef()
			sdef.Density = density
			if _, err := dyn.CreateHullShape(sdef, hull); err == nil {
				if density > 0 {
					if err := dyn.ApplyAngularImpulse(box3d.Vec3{X: 1, Y: 1, Z: 1}, true); err != nil {
						t.Fatalf("ApplyAngularImpulse: %v", err)
					}
					angVel, err := dyn.AngularVelocity()
					if err != nil || (angVel.X == 0 && angVel.Y == 0 && angVel.Z == 0) {
						t.Fatalf("accepted dynamic hull lost angular response (density=%g)", density)
					}
				}
			}
		}

		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step: %v", err)
		}
		if _, err := w.BodyEvents(); err != nil {
			t.Fatalf("BodyEvents: %v", err)
		}
		if _, err := w.SensorEvents(); err != nil {
			t.Fatalf("SensorEvents: %v", err)
		}
		if _, err := w.ContactEvents(); err != nil {
			t.Fatalf("ContactEvents: %v", err)
		}
		scds, err := staticBody.ContactData()
		if err != nil {
			t.Fatalf("staticBody.ContactData: %v", err)
		}
		for _, cd := range scds {
			checkFuzzContactData(t, "FuzzCollisionAssets.ContactData", cd, true)
		}
	})
}

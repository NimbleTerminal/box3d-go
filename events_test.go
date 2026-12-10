package box3d_test

import (
	"errors"
	"math"
	"runtime"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func TestBodyEventsMoveSleepAndZeroAllocReuse(t *testing.T) {
	w := newZUpWorld(t, 1)
	ground := addStaticGround(t, w)

	ddef := box3d.DefaultBodyDef()
	ddef.Type = box3d.DynamicBody
	ddef.Position = box3d.Pos{X: 0, Y: 0, Z: 1.0}
	falling, err := w.CreateBody(ddef)
	if err != nil {
		t.Fatalf("CreateBody(falling): %v", err)
	}
	if _, err := falling.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5)); err != nil {
		t.Fatalf("CreateBoxShape(falling): %v", err)
	}

	sawMove := false
	sawFellAsleep := false
	var evBuf box3d.BodyEvents

	for step := 0; step < 240; step++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step(%d): %v", step, err)
		}
		if err := w.BodyEventsInto(&evBuf); err != nil {
			t.Fatalf("BodyEventsInto(%d): %v", step, err)
		}
		for _, m := range evBuf.Move {
			if m.Body == ground {
				t.Fatalf("static ground should never emit BodyMoveEvent")
			}
			if m.Body != falling {
				t.Fatalf("unexpected body in BodyMoveEvent: got %+v, want %+v", m.Body, falling)
			}
			if m.Body.World() != w {
				t.Fatalf("BodyMoveEvent.Body.World() mismatch: got %+v, want %+v", m.Body.World(), w)
			}
			sawMove = true
			if m.FellAsleep {
				sawFellAsleep = true
			}
		}
		if sawFellAsleep {
			// Verifytransform matches settled body transform.
			xf, err := falling.Transform()
			if err != nil {
				t.Fatalf("falling.Transform: %v", err)
			}
			last := evBuf.Move[len(evBuf.Move)-1]
			if math.Abs(float64(last.Transform.P.Z-xf.P.Z)) > 1e-5 {
				t.Fatalf("BodyMoveEvent transform P.Z = %v, body Transform P.Z = %v", last.Transform.P.Z, xf.P.Z)
			}
			break
		}
	}
	if !sawMove {
		t.Fatalf("expected BodyMoveEvent while body was falling")
	}
	if !sawFellAsleep {
		t.Fatalf("expected BodyMoveEvent with FellAsleep=true once cube settled")
	}

	// Next step while asleep must emit zero move events.
	if err := w.Step(1.0/60.0, 4); err != nil {
		t.Fatalf("Step(asleep): %v", err)
	}
	asleepEv, err := w.BodyEvents()
	if err != nil {
		t.Fatalf("BodyEvents(asleep): %v", err)
	}
	if len(asleepEv.Move) != 0 {
		t.Fatalf("expected 0 move events while all bodies are asleep, got %d", len(asleepEv.Move))
	}

	// Wake body and verify steady-state BodyEventsInto buffer reuse allocates 0 on native (O(1) on js/wasm).
	if err := falling.SetAwake(true); err != nil {
		t.Fatalf("SetAwake(true): %v", err)
	}
	if err := w.Step(1.0/60.0, 4); err != nil {
		t.Fatalf("Step(woken): %v", err)
	}
	if err := w.BodyEventsInto(&evBuf); err != nil {
		t.Fatalf("BodyEventsInto(warmup): %v", err)
	}
	if len(evBuf.Move) != 1 {
		t.Fatalf("expected 1 move event after wake, got %d", len(evBuf.Move))
	}
	allocs := testing.AllocsPerRun(20, func() {
		if err := w.BodyEventsInto(&evBuf); err != nil {
			t.Fatalf("BodyEventsInto: %v", err)
		}
	})
	if runtime.GOOS == "js" {
		if allocs > 8 {
			t.Fatalf("expected O(1) <= 8 allocs on js/wasm for BodyEventsInto, got %v", allocs)
		}
	} else if allocs != 0 {
		t.Fatalf("expected 0 allocs for pre-sized BodyEventsInto, got %v", allocs)
	}
}

func TestSensorEventsOverlapsAndDestroyedVisitorEndEvent(t *testing.T) {
	w := newZUpWorld(t, 1)
	if err := w.SetGravity(box3d.Vec3{}); err != nil {
		t.Fatalf("SetGravity: %v", err)
	}

	// Static sensor box centered at origin with half-extents (2, 2, 2).
	sensorBody, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody(sensorBody): %v", err)
	}
	sensorDef := box3d.DefaultShapeDef()
	sensorDef.IsSensor = true
	sensorDef.EnableSensorEvents = true
	sensorShape, err := sensorBody.CreateBoxShape(sensorDef, box3d.NewCube(2.0))
	if err != nil {
		t.Fatalf("CreateBoxShape(sensor): %v", err)
	}
	isSens, err := sensorShape.IsSensor()
	if err != nil || !isSens {
		t.Fatalf("sensorShape.IsSensor() = (%v, %v), want (true, nil)", isSens, err)
	}
	sensEvOn, err := sensorShape.AreSensorEventsEnabled()
	if err != nil || !sensEvOn {
		t.Fatalf("sensorShape.AreSensorEventsEnabled() = (%v, %v), want (true, nil)", sensEvOn, err)
	}

	// Dynamic visitor A starting outside at X = -5, moving +X through sensor, with EnableSensorEvents=true.
	vDefA := box3d.DefaultBodyDef()
	vDefA.Type = box3d.DynamicBody
	vDefA.Position = box3d.Pos{X: -4.0}
	vDefA.LinearVelocity = box3d.Vec3{X: 12.0}
	visitorBodyA, err := w.CreateBody(vDefA)
	if err != nil {
		t.Fatalf("CreateBody(visitorA): %v", err)
	}
	vShapeDefA := box3d.DefaultShapeDef()
	vShapeDefA.EnableSensorEvents = true
	visitorShapeA, err := visitorBodyA.CreateSphereShape(vShapeDefA, box3d.NewSphere(0.5))
	if err != nil {
		t.Fatalf("CreateSphereShape(visitorA): %v", err)
	}
	if isS, err := visitorShapeA.IsSensor(); err != nil || isS {
		t.Fatalf("visitorShapeA.IsSensor() = (%v, %v), want (false, nil)", isS, err)
	}
	if overlaps, err := visitorShapeA.SensorOverlaps(); err != nil || len(overlaps) != 0 {
		t.Fatalf("non-sensor SensorOverlaps() = (%v, %v), want empty nil", overlaps, err)
	}

	// Dynamic visitor B placed directly inside the sensor, initially with EnableSensorEvents=false.
	vDefB := box3d.DefaultBodyDef()
	vDefB.Type = box3d.DynamicBody
	vDefB.Position = box3d.Pos{Y: 0.5}
	visitorBodyB, err := w.CreateBody(vDefB)
	if err != nil {
		t.Fatalf("CreateBody(visitorB): %v", err)
	}
	visitorShapeB, err := visitorBodyB.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.4))
	if err != nil {
		t.Fatalf("CreateSphereShape(visitorB): %v", err)
	}

	// Step 1: visitorA is still outside (X ≈ -3.8), visitorB has sensor events disabled -> 0 overlaps.
	if err := w.Step(1.0/60.0, 4); err != nil {
		t.Fatalf("Step(initial): %v", err)
	}
	sev, err := w.SensorEvents()
	if err != nil {
		t.Fatalf("SensorEvents: %v", err)
	}
	if len(sev.Begin) != 0 || len(sev.End) != 0 {
		t.Fatalf("expected 0 sensor events before visitorA enters and while visitorB disabled, got %+v", sev)
	}

	// Enable sensor events on visitorShapeB at runtime; next step must fire Begin for visitorShapeB.
	if err := visitorShapeB.EnableSensorEvents(true); err != nil {
		t.Fatalf("visitorShapeB.EnableSensorEvents(true): %v", err)
	}
	if on, err := visitorShapeB.AreSensorEventsEnabled(); err != nil || !on {
		t.Fatalf("visitorShapeB.AreSensorEventsEnabled() = (%v, %v), want (true, nil)", on, err)
	}
	if err := w.Step(1.0/60.0, 4); err != nil {
		t.Fatalf("Step(enable visitorB): %v", err)
	}
	sev, err = w.SensorEvents()
	if err != nil {
		t.Fatalf("SensorEvents(enable visitorB): %v", err)
	}
	if len(sev.Begin) != 1 || sev.Begin[0].SensorShape != sensorShape || sev.Begin[0].VisitorShape != visitorShapeB {
		t.Fatalf("unexpected Begin events for visitorB: %+v", sev.Begin)
	}

	// Advance until visitorA enters, persists inside, and exits the sensor on +X.
	sawBeginA := false
	sawEndA := false
	var overlapScratch []box3d.Shape
	var sensorEvBuf box3d.SensorEvents

	for step := 0; step < 90; step++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step(%d): %v", step, err)
		}
		if err := w.SensorEventsInto(&sensorEvBuf); err != nil {
			t.Fatalf("SensorEventsInto(%d): %v", step, err)
		}
		for _, b := range sensorEvBuf.Begin {
			if b.SensorShape == sensorShape && b.VisitorShape == visitorShapeA {
				sawBeginA = true
				overlapScratch, err = sensorShape.AppendSensorOverlaps(overlapScratch[:0])
				if err != nil {
					t.Fatalf("AppendSensorOverlaps: %v", err)
				}
				capCount, err := sensorShape.SensorCapacity()
				if err != nil || capCount != 2 || len(overlapScratch) != 2 {
					t.Fatalf("expected 2 sensor overlaps (A & B), cap=%d (%v), overlaps=%v", capCount, err, overlapScratch)
				}
				if runtime.GOOS != "js" {
					ovAllocs := testing.AllocsPerRun(10, func() {
						var aErr error
						overlapScratch, aErr = sensorShape.AppendSensorOverlaps(overlapScratch[:0])
						if aErr != nil {
							t.Fatalf("AppendSensorOverlaps: %v", aErr)
						}
					})
					if ovAllocs != 0 {
						t.Fatalf("expected 0 allocs for pre-sized AppendSensorOverlaps, got %v", ovAllocs)
					}
					seAllocs := testing.AllocsPerRun(10, func() {
						if sErr := w.SensorEventsInto(&sensorEvBuf); sErr != nil {
							t.Fatalf("SensorEventsInto: %v", sErr)
						}
					})
					if seAllocs != 0 {
						t.Fatalf("expected 0 allocs for pre-sized SensorEventsInto, got %v", seAllocs)
					}
				}
			}
		}
		for _, e := range sensorEvBuf.End {
			if e.SensorShape == sensorShape && e.VisitorShape == visitorShapeA {
				sawEndA = true
			}
		}
		if sawBeginA && sawEndA {
			break
		}
	}
	if !sawBeginA || !sawEndA {
		t.Fatalf("visitorA sensor lifecycle incomplete: sawBeginA=%v sawEndA=%v", sawBeginA, sawEndA)
	}

	// Destroying visitorBodyB while overlapping sensorShape must emit a SensorEndTouchEvent
	// whose VisitorShape handle still equals visitorShapeB (so map lookups work) while IsValid() is false.
	if err := visitorBodyB.Destroy(); err != nil {
		t.Fatalf("visitorBodyB.Destroy: %v", err)
	}
	if err := w.Step(1.0/60.0, 4); err != nil {
		t.Fatalf("Step(after destroy visitorB): %v", err)
	}
	sev, err = w.SensorEvents()
	if err != nil {
		t.Fatalf("SensorEvents(after destroy visitorB): %v", err)
	}
	if len(sev.End) != 1 || sev.End[0].SensorShape != sensorShape || sev.End[0].VisitorShape != visitorShapeB {
		t.Fatalf("expected End event for destroyed visitorShapeB, got %+v", sev.End)
	}
	if sev.End[0].VisitorShape.IsValid() {
		t.Fatalf("expected destroyed VisitorShape.IsValid() == false on End event")
	}
}

func TestContactEventsHitThresholdManifoldsAndMeshMultiManifold(t *testing.T) {
	beforeBytes := box3d.AllocatedByteCount()

	func() {
		wdef := box3d.DefaultWorldDef()
		wdef.Gravity = box3d.Vec3{Z: -9.81}
		wdef.HitEventThreshold = 2.0
		w, err := box3d.NewWorld(wdef)
		if err != nil {
			t.Fatalf("NewWorld: %v", err)
		}
		defer func() {
			if err := w.Destroy(); err != nil {
				t.Fatalf("w.Destroy: %v", err)
			}
		}()

		thresh, err := w.HitEventThreshold()
		if err != nil || thresh != 2.0 {
			t.Fatalf("HitEventThreshold() = (%v, %v), want (2.0, nil)", thresh, err)
		}
		if err := w.SetHitEventThreshold(1.5); err != nil {
			t.Fatalf("SetHitEventThreshold(1.5): %v", err)
		}
		if thresh, err = w.HitEventThreshold(); err != nil || thresh != 1.5 {
			t.Fatalf("HitEventThreshold() after set = (%v, %v), want (1.5, nil)", thresh, err)
		}

		// Static floor box with distinct 64-bit UserMaterialID.
		const matFloor = uint64(0xBEEF_CAFE_0000_1111)
		const matBall = uint64(0x1234_5678_9ABC_DEF0)

		floorDef := box3d.DefaultBodyDef()
		floorDef.Type = box3d.StaticBody
		floorDef.Position = box3d.Pos{Z: -0.5}
		floorBody, err := w.CreateBody(floorDef)
		if err != nil {
			t.Fatalf("CreateBody(floor): %v", err)
		}
		floorShapeDef := box3d.DefaultShapeDef()
		floorShapeDef.UserMaterialID = matFloor
		floorShape, err := floorBody.CreateBoxShape(floorShapeDef, box3d.NewBox(10, 10, 0.5))
		if err != nil {
			t.Fatalf("CreateBoxShape(floor): %v", err)
		}

		// Fast falling dynamic sphere with contact events enabled via ShapeDef and hit events via Body.EnableHitEvents.
		ballBodyDef := box3d.DefaultBodyDef()
		ballBodyDef.Type = box3d.DynamicBody
		ballBodyDef.Position = box3d.Pos{Z: 1.5}
		ballBodyDef.LinearVelocity = box3d.Vec3{Z: -6.0}
		ballBody, err := w.CreateBody(ballBodyDef)
		if err != nil {
			t.Fatalf("CreateBody(ball): %v", err)
		}
		ballShapeDef := box3d.DefaultShapeDef()
		ballShapeDef.UserMaterialID = matBall
		ballShapeDef.Restitution = 0.0
		ballShapeDef.EnableContactEvents = true
		ballShape, err := ballBody.CreateSphereShape(ballShapeDef, box3d.NewSphere(0.5))
		if err != nil {
			t.Fatalf("CreateSphereShape(ball): %v", err)
		}
		if on, err := ballShape.AreContactEventsEnabled(); err != nil || !on {
			t.Fatalf("AreContactEventsEnabled() = (%v, %v), want (true, nil)", on, err)
		}
		if on, err := ballShape.AreHitEventsEnabled(); err != nil || on {
			t.Fatalf("AreHitEventsEnabled() initial = (%v, %v), want (false, nil)", on, err)
		}
		if err := ballBody.EnableHitEvents(true); err != nil {
			t.Fatalf("ballBody.EnableHitEvents(true): %v", err)
		}
		if on, err := ballShape.AreHitEventsEnabled(); err != nil || !on {
			t.Fatalf("AreHitEventsEnabled() after Body.EnableHitEvents = (%v, %v), want (true, nil)", on, err)
		}

		// Verify Body.ShapeCount / Body.Shapes.
		if sc, err := ballBody.ShapeCount(); err != nil || sc != 1 {
			t.Fatalf("ballBody.ShapeCount() = (%d, %v), want (1, nil)", sc, err)
		}
		attachedShapes, err := ballBody.Shapes()
		if err != nil || len(attachedShapes) != 1 || attachedShapes[0] != ballShape {
			t.Fatalf("ballBody.Shapes() = (%v, %v), want [%+v]", attachedShapes, err, ballShape)
		}

		var (
			sawBegin     bool
			sawHit       bool
			firstContact box3d.Contact
			cev          box3d.ContactEvents
			reusedCD     box3d.ContactData
		)

		for step := 0; step < 40; step++ {
			if err := w.Step(1.0/60.0, 4); err != nil {
				t.Fatalf("Step(%d): %v", step, err)
			}
			if err := w.ContactEventsInto(&cev); err != nil {
				t.Fatalf("ContactEventsInto(%d): %v", step, err)
			}
			for _, b := range cev.Begin {
				matchPair := (b.ShapeA == floorShape && b.ShapeB == ballShape) || (b.ShapeA == ballShape && b.ShapeB == floorShape)
				if !matchPair {
					t.Fatalf("unexpected ContactBeginTouchEvent pair: %+v", b)
				}
				if b.Contact.IsZero() || !b.Contact.IsValid() || b.Contact.World() != w {
					t.Fatalf("invalid Contact handle on Begin event: %+v (valid=%v world=%+v)", b.Contact, b.Contact.IsValid(), b.Contact.World())
				}
				sawBegin = true
				firstContact = b.Contact
			}
			for _, h := range cev.Hit {
				matchMats := (h.UserMaterialIDA == matFloor && h.UserMaterialIDB == matBall) ||
					(h.UserMaterialIDA == matBall && h.UserMaterialIDB == matFloor)
				if !matchMats {
					t.Fatalf("64-bit UserMaterialID mismatch on ContactHitEvent: got (%#x, %#x)", h.UserMaterialIDA, h.UserMaterialIDB)
				}
				if !(h.ApproachSpeed >= 1.5) {
					t.Fatalf("expected HitEvent ApproachSpeed >= 1.5, got %v", h.ApproachSpeed)
				}
				nLen := h.Normal.Length()
				if math.Abs(float64(nLen)-1.0) > 1e-3 {
					t.Fatalf("expected unit Normal on ContactHitEvent, got %+v (len=%v)", h.Normal, nLen)
				}
				sawHit = true
			}
			if sawBegin && sawHit {
				break
			}
		}
		if !sawBegin || !sawHit {
			t.Fatalf("expected both ContactBeginTouchEvent (%v) and ContactHitEvent (%v)", sawBegin, sawHit)
		}

		// Step a few more frames so the ball rests solidly on the floor, then inspect ContactData.
		for range 10 {
			if err := w.Step(1.0/60.0, 4); err != nil {
				t.Fatalf("Step(settle): %v", err)
			}
		}
		if err := firstContact.DataInto(&reusedCD); err != nil {
			t.Fatalf("firstContact.DataInto: %v", err)
		}
		if len(reusedCD.Manifolds) != 1 {
			t.Fatalf("expected 1 manifold on sphere-box contact, got %d", len(reusedCD.Manifolds))
		}
		pts := reusedCD.Manifolds[0].ActivePoints()
		if len(pts) != 1 || !(pts[0].TotalNormalImpulse > 0) {
			t.Fatalf("expected 1 active manifold point with positive TotalNormalImpulse, got %+v", pts)
		}
		if runtime.GOOS != "js" {
			shapeScratch := make([]box3d.Shape, 0, 2)
			shAllocs := testing.AllocsPerRun(10, func() {
				var sErr error
				shapeScratch, sErr = ballBody.AppendShapes(shapeScratch[:0])
				if sErr != nil {
					t.Fatalf("AppendShapes: %v", sErr)
				}
			})
			if shAllocs != 0 {
				t.Fatalf("expected 0 allocs for pre-sized AppendShapes, got %v", shAllocs)
			}
			cdAllocs := testing.AllocsPerRun(10, func() {
				if dErr := firstContact.DataInto(&reusedCD); dErr != nil {
					t.Fatalf("firstContact.DataInto: %v", dErr)
				}
			})
			if cdAllocs != 0 {
				t.Fatalf("expected 0 allocs for pre-sized Contact.DataInto, got %v", cdAllocs)
			}
			ceAllocs := testing.AllocsPerRun(10, func() {
				if cErr := w.ContactEventsInto(&cev); cErr != nil {
					t.Fatalf("ContactEventsInto: %v", cErr)
				}
			})
			if ceAllocs != 0 {
				t.Fatalf("expected 0 allocs for pre-sized ContactEventsInto, got %v", ceAllocs)
			}
		}

		bodyCD, err := ballBody.ContactData()
		if err != nil || len(bodyCD) != 1 || bodyCD[0].Contact != firstContact {
			t.Fatalf("ballBody.ContactData() = (%+v, %v), want 1 contact %+v", bodyCD, err, firstContact)
		}
		shapeCD, err := ballShape.ContactData()
		if err != nil || len(shapeCD) != 1 || shapeCD[0].Contact != firstContact {
			t.Fatalf("ballShape.ContactData() = (%+v, %v), want 1 contact %+v", shapeCD, err, firstContact)
		}
		if capB, err := ballBody.ContactCapacity(); err != nil || capB < 1 {
			t.Fatalf("ballBody.ContactCapacity() = (%d, %v), want >= 1", capB, err)
		}
		if capS, err := ballShape.ContactCapacity(); err != nil || capS < 1 {
			t.Fatalf("ballShape.ContactCapacity() = (%d, %v), want >= 1", capS, err)
		}

		// Destroy ballBody: next step must emit ContactEndTouchEvent with Contact == firstContact,
		// and firstContact must report IsValid() == false and ErrInvalidContact on Data().
		if err := ballBody.Destroy(); err != nil {
			t.Fatalf("ballBody.Destroy: %v", err)
		}
		if firstContact.IsValid() {
			t.Fatalf("expected firstContact.IsValid() == false immediately after destroying body")
		}
		if _, err := firstContact.Data(); !errors.Is(err, box3d.ErrInvalidContact) {
			t.Fatalf("firstContact.Data() after destroy: got %v, want ErrInvalidContact", err)
		}
		if err := w.Step(1.0/60.0, 4); err != nil {
			t.Fatalf("Step(after ball destroy): %v", err)
		}
		endCev, err := w.ContactEvents()
		if err != nil {
			t.Fatalf("ContactEvents(after ball destroy): %v", err)
		}
		if len(endCev.End) != 1 || endCev.End[0].Contact != firstContact {
			t.Fatalf("expected 1 ContactEndTouchEvent for firstContact, got %+v", endCev.End)
		}

		// Multi-manifold static triangle-mesh test: a V-trough mesh with two non-coplanar
		// angled slopes meeting at X = 0 (Z = 2.0 at X = 0, Z = 3.5 at X = +-2) cradling a
		// dynamic sphere of radius 1.0 produces 2 distinct manifolds on a single ContactData.
		mdef := box3d.DefaultMeshDef()
		mdef.Vertices = []box3d.Vec3{
			{X: -2, Y: -2, Z: 3.5},
			{X: 0, Y: -2, Z: 2.0},
			{X: 2, Y: -2, Z: 3.5},
			{X: -2, Y: 2, Z: 3.5},
			{X: 0, Y: 2, Z: 2.0},
			{X: 2, Y: 2, Z: 3.5},
		}
		mdef.Indices = []uint32{
			0, 1, 4, 0, 4, 3,
			1, 2, 5, 1, 5, 4,
		}
		mesh, err := box3d.NewMesh(mdef)
		if err != nil {
			t.Fatalf("NewMesh: %v", err)
		}
		defer func() { _ = mesh.Destroy() }()

		meshBody, err := w.CreateBody(box3d.DefaultBodyDef())
		if err != nil {
			t.Fatalf("CreateBody(meshBody): %v", err)
		}
		if _, err := meshBody.CreateMeshShape(box3d.DefaultShapeDef(), mesh, box3d.Vec3{X: 1, Y: 1, Z: 1}); err != nil {
			t.Fatalf("CreateMeshShape: %v", err)
		}

		rollerDef := box3d.DefaultBodyDef()
		rollerDef.Type = box3d.DynamicBody
		rollerDef.Position = box3d.Pos{Z: 3.4}
		roller, err := w.CreateBody(rollerDef)
		if err != nil {
			t.Fatalf("CreateBody(roller): %v", err)
		}
		if _, err := roller.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(1.0)); err != nil {
			t.Fatalf("CreateSphereShape(roller): %v", err)
		}
		for range 30 {
			if err := w.Step(1.0/60.0, 4); err != nil {
				t.Fatalf("Step(roller): %v", err)
			}
		}
		rollerCD, err := roller.ContactData()
		if err != nil || len(rollerCD) != 1 {
			t.Fatalf("roller.ContactData() = (%+v, %v), want 1 mesh contact", rollerCD, err)
		}
		if len(rollerCD[0].Manifolds) < 2 {
			t.Fatalf("expected multi-manifold V-trough mesh contact (>= 2 clusters), got %d manifolds", len(rollerCD[0].Manifolds))
		}
		if dot := rollerCD[0].Manifolds[0].Normal.Dot(rollerCD[0].Manifolds[1].Normal); dot > 0.9 {
			t.Fatalf("expected distinct normals across V-trough manifolds, got %+v and %+v (dot=%v)",
				rollerCD[0].Manifolds[0].Normal, rollerCD[0].Manifolds[1].Normal, dot)
		}
		for i := range rollerCD[0].Manifolds {
			ap := rollerCD[0].Manifolds[i].ActivePoints()
			if len(ap) == 0 || ap[0].TriangleIndex < 0 {
				t.Fatalf("manifold %d missing valid mesh TriangleIndex: %+v", i, ap)
			}
		}
	}()

	afterBytes := box3d.AllocatedByteCount()
	if afterBytes != beforeBytes {
		t.Fatalf("Box3D heap byte count mismatch after world destroy: before=%d, after=%d", beforeBytes, afterBytes)
	}
}

func TestEventAndContactInvalidHandlesAndValidation(t *testing.T) {
	var zeroWorld box3d.World
	var zeroBody box3d.Body
	var zeroShape box3d.Shape
	var zeroContact box3d.Contact

	if !zeroContact.IsZero() || zeroContact.IsValid() || !zeroContact.World().IsZero() {
		t.Fatalf("unexpected zero Contact state: zero=%v valid=%v world=%+v", zeroContact.IsZero(), zeroContact.IsValid(), zeroContact.World())
	}
	if _, err := zeroWorld.BodyEvents(); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("zeroWorld.BodyEvents: got %v, want ErrInvalidWorld", err)
	}
	if _, err := zeroWorld.SensorEvents(); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("zeroWorld.SensorEvents: got %v, want ErrInvalidWorld", err)
	}
	if _, err := zeroWorld.ContactEvents(); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("zeroWorld.ContactEvents: got %v, want ErrInvalidWorld", err)
	}
	if _, err := zeroWorld.HitEventThreshold(); !errors.Is(err, box3d.ErrInvalidWorld) {
		t.Fatalf("zeroWorld.HitEventThreshold: got %v, want ErrInvalidWorld", err)
	}
	if _, err := zeroBody.Shapes(); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("zeroBody.Shapes: got %v, want ErrInvalidBody", err)
	}
	if _, err := zeroBody.ContactData(); !errors.Is(err, box3d.ErrInvalidBody) {
		t.Fatalf("zeroBody.ContactData: got %v, want ErrInvalidBody", err)
	}
	if _, err := zeroShape.SensorOverlaps(); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("zeroShape.SensorOverlaps: got %v, want ErrInvalidShape", err)
	}
	if _, err := zeroShape.ContactData(); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("zeroShape.ContactData: got %v, want ErrInvalidShape", err)
	}
	if _, err := zeroContact.Data(); !errors.Is(err, box3d.ErrInvalidContact) {
		t.Fatalf("zeroContact.Data: got %v, want ErrInvalidContact", err)
	}

	w := newZUpWorld(t, 1)
	if err := w.BodyEventsInto(nil); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("BodyEventsInto(nil): got %v, want ErrInvalidConfig", err)
	}
	if err := w.SensorEventsInto(nil); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("SensorEventsInto(nil): got %v, want ErrInvalidConfig", err)
	}
	if err := w.ContactEventsInto(nil); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("ContactEventsInto(nil): got %v, want ErrInvalidConfig", err)
	}
	if err := w.SetHitEventThreshold(-0.1); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("SetHitEventThreshold(-0.1): got %v, want ErrInvalidConfig", err)
	}
	if err := w.SetHitEventThreshold(float32(math.NaN())); !errors.Is(err, box3d.ErrNonFinite) {
		t.Fatalf("SetHitEventThreshold(NaN): got %v, want ErrNonFinite", err)
	}

	body, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	badRestDef := box3d.DefaultShapeDef()
	badRestDef.Restitution = 1.01
	if _, err := body.CreateSphereShape(badRestDef, box3d.NewSphere(0.5)); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("CreateSphereShape(Restitution=1.01): got %v, want ErrInvalidConfig", err)
	}
	okShape, err := body.CreateSphereShape(box3d.DefaultShapeDef(), box3d.NewSphere(0.5))
	if err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}
	if err := okShape.SetRestitution(1.0); err != nil {
		t.Fatalf("SetRestitution(1.0): %v", err)
	}
	if err := okShape.SetRestitution(1.01); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("SetRestitution(1.01): got %v, want ErrInvalidConfig", err)
	}
}

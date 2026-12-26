package box3d

// MaxManifoldPoints is the maximum number of contact points in a single Manifold
// (mirrors Box3D's B3_MAX_MANIFOLD_POINTS).
const MaxManifoldPoints = 4

// BodyMoveEvent reports the post-step world transform and sleep transition of a
// DynamicBody or KinematicBody that moved due to simulation during the most recent
// World.Step (not emitted for explicit SetTransform teleports).
type BodyMoveEvent struct {
	Transform  Transform
	Body       Body
	FellAsleep bool
	_          [3]byte
}

// BodyEvents holds the body movement events buffered during the most recent World.Step.
type BodyEvents struct {
	Move []BodyMoveEvent
}

// SensorBeginTouchEvent reports that VisitorShape began overlapping SensorShape
// during the most recent World.Step. Both shapes must have sensor events enabled
// (ShapeDef.EnableSensorEvents or Shape.EnableSensorEvents).
type SensorBeginTouchEvent struct {
	SensorShape  Shape
	VisitorShape Shape
}

// SensorEndTouchEvent reports that VisitorShape stopped overlapping SensorShape.
// Either shape may have been destroyed prior to or during the step; call
// Shape.IsValid before querying properties on SensorShape or VisitorShape.
type SensorEndTouchEvent struct {
	SensorShape  Shape
	VisitorShape Shape
}

// SensorEvents holds the sensor begin- and end-overlap events buffered during
// the most recent World.Step.
type SensorEvents struct {
	Begin []SensorBeginTouchEvent
	End   []SensorEndTouchEvent
}

// ContactBeginTouchEvent reports that two non-sensor shapes began touching during
// the most recent World.Step (emitted when at least one shape had contact events
// enabled when the contact pair was created).
type ContactBeginTouchEvent struct {
	ShapeA  Shape
	ShapeB  Shape
	Contact Contact
}

// ContactEndTouchEvent reports that two non-sensor shapes stopped touching.
// ShapeA, ShapeB, or Contact may have already been destroyed (for example when
// destroying a body/shape or teleporting a body); call IsValid before querying them.
type ContactEndTouchEvent struct {
	ShapeA  Shape
	ShapeB  Shape
	Contact Contact
}

// ContactHitEvent reports an impact between ShapeA and ShapeB whose pre-solve
// approach speed exceeded World.HitEventThreshold (when at least one shape has
// hit events enabled via ShapeDef.EnableHitEvents, Shape.EnableHitEvents, or
// Body.EnableHitEvents). Normal points from ShapeA toward ShapeB.
type ContactHitEvent struct {
	ShapeA        Shape
	ShapeB        Shape
	Contact       Contact
	Point         Pos
	Normal        Vec3
	ApproachSpeed float32
	// LinearVelocityA and AngularVelocityA are body A's center-of-mass linear velocity and
	// angular velocity at the beginning of the step, before the solver resolved the hit. Both
	// are zero for a static body.
	LinearVelocityA  Vec3
	AngularVelocityA Vec3
	// LinearVelocityB and AngularVelocityB are the same for body B.
	LinearVelocityB  Vec3
	AngularVelocityB Vec3
	UserMaterialIDA  uint64
	UserMaterialIDB  uint64
}

// ContactEvents holds the contact begin-touch, end-touch, and high-speed hit
// events buffered during the most recent World.Step.
type ContactEvents struct {
	Begin []ContactBeginTouchEvent
	End   []ContactEndTouchEvent
	Hit   []ContactHitEvent
}

// ManifoldPoint describes one contact point within a Manifold.
// Because Box3D uses speculative collision, Separation may be positive even on
// active manifolds; check TotalNormalImpulse > 0 to confirm solver impulse during
// the step.
type ManifoldPoint struct {
	// AnchorA is the contact point offset relative to Body A's center of mass, in world space.
	AnchorA Vec3
	// AnchorB is the contact point offset relative to Body B's center of mass, in world space.
	AnchorB Vec3
	// Separation is the signed distance along Manifold.Normal (negative when penetrating, meters).
	Separation float32
	// BaseSeparation is the cached separation used for contact recycling (meters).
	BaseSeparation float32
	// NormalImpulse is the normal impulse from the final substep (N*s).
	NormalImpulse float32
	// TotalNormalImpulse is the sum of normal impulses across all substeps in the step (N*s).
	TotalNormalImpulse float32
	// NormalVelocity is the pre-solve relative normal velocity (negative when approaching, m/s).
	NormalVelocity float32
	// FeatureID uniquely identifies the geometric feature pair between ShapeA and ShapeB.
	FeatureID uint32
	// TriangleIndex is the triangle index when one shape is a Mesh or HeightField (-1 otherwise).
	TriangleIndex int32
	// Persisted reports whether this contact point existed in the previous time step.
	Persisted bool
	// TriangleFeature is the b3TriangleFeature this point came from when one shape is a Mesh or
	// HeightField (compare with TriangleFeature(p.TriangleFeature); 0 otherwise).
	TriangleFeature uint8
	// MeshFlags describes how a Mesh or HeightField contact point was generated (0 otherwise).
	MeshFlags MeshContactFlags
	_         [1]byte
}

// Manifold describes up to MaxManifoldPoints contact points sharing a world-space
// contact normal (pointing from ShapeA toward ShapeB) along with central friction,
// twist, and rolling impulses.
type Manifold struct {
	Points          [MaxManifoldPoints]ManifoldPoint
	Normal          Vec3
	TwistImpulse    float32
	FrictionImpulse Vec3
	RollingImpulse  Vec3
	PointCount      int32
}

// ActivePoints returns the active prefix m.Points[:n] where n is clamped to [0, MaxManifoldPoints].
func (m *Manifold) ActivePoints() []ManifoldPoint {
	n := int(m.PointCount)
	if n <= 0 {
		return nil
	}
	if n > MaxManifoldPoints {
		n = MaxManifoldPoints
	}
	return m.Points[:n]
}

// ContactData snapshots the participating shapes and contact manifolds of a contact.
// Convex-vs-convex touching contacts have 1 manifold; Mesh and HeightField contacts
// may have multiple manifolds (one per non-coplanar touching triangle cluster).
// Manifolds are copied into Go memory so they remain safe to read across subsequent
// simulation steps.
type ContactData struct {
	Contact   Contact
	ShapeA    Shape
	ShapeB    Shape
	Manifolds []Manifold
}

// BodyEvents returns a copy of the body movement events from the most recent World.Step.
// To reuse slice capacity across frames with zero allocations, use World.BodyEventsInto.
func (w World) BodyEvents() (BodyEvents, error) {
	var out BodyEvents
	err := w.BodyEventsInto(&out)
	return out, err
}

// SensorEvents returns a copy of the sensor begin/end overlap events from the most recent World.Step.
// To reuse slice capacity across frames with zero allocations, use World.SensorEventsInto.
func (w World) SensorEvents() (SensorEvents, error) {
	var out SensorEvents
	err := w.SensorEventsInto(&out)
	return out, err
}

// ContactEvents returns a copy of the contact begin/end/hit events from the most recent World.Step.
// To reuse slice capacity across frames with zero allocations, use World.ContactEventsInto.
func (w World) ContactEvents() (ContactEvents, error) {
	var out ContactEvents
	err := w.ContactEventsInto(&out)
	return out, err
}

// Shapes returns all collision Shape handles currently attached to b.
// To reuse slice capacity with zero allocations, use Body.AppendShapes.
func (b Body) Shapes() ([]Shape, error) {
	return b.AppendShapes(nil)
}

// ContactData returns snapshots of all currently touching non-sensor contacts on b.
// To reuse slice capacity across calls, use Body.AppendContactData.
func (b Body) ContactData() ([]ContactData, error) {
	return b.AppendContactData(nil)
}

// SensorOverlaps returns all Shape handles currently overlapping sensor shape s
// (or an empty slice with nil error if s is a valid non-sensor shape).
// Note that overlapped visitor shapes may have been destroyed since the last step;
// call Shape.IsValid to confirm each returned handle is still live.
// To reuse slice capacity with zero allocations, use Shape.AppendSensorOverlaps.
func (s Shape) SensorOverlaps() ([]Shape, error) {
	return s.AppendSensorOverlaps(nil)
}

// ContactData returns snapshots of all currently touching non-sensor contacts involving s.
// To reuse slice capacity across calls, use Shape.AppendContactData.
func (s Shape) ContactData() ([]ContactData, error) {
	return s.AppendContactData(nil)
}

// Data returns a snapshot of c's shapes and current manifolds (or ErrInvalidContact
// if c is zero, stale, or destroyed). To reuse Manifold slice capacity, use Contact.DataInto.
func (c Contact) Data() (ContactData, error) {
	var out ContactData
	err := c.DataInto(&out)
	return out, err
}

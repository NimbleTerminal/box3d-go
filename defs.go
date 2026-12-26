package box3d

import "math"

const (
	// AllMaskBits matches every collision category (UINT64_MAX).
	AllMaskBits uint64 = math.MaxUint64

	// MaxWorlds is Box3D's maximum number of simultaneously allocated worlds (B3_MAX_WORLDS).
	MaxWorlds = 128

	// MaxWorkers is Box3D's maximum parallel worker count per world (B3_MAX_WORKERS).
	MaxWorkers = 32

	// MaxSubsteps caps World.Step substeps to prevent runaway step loops.
	MaxSubsteps = 1024

	// LocalHugeCoord is Box3D's local-space float32 coordinate sanity bound in meters at 1 m/unit (100 km).
	LocalHugeCoord float32 = 1.0e5

	// MinBoxHalfExtent is Box3D's minimum half-extent for box hulls in meters
	// (0.2 * B3_LINEAR_SLOP = 0.001 m at 1 m/unit). Half-extents below this
	// floor are rejected with ErrInvalidGeometry rather than silently clamped.
	MinBoxHalfExtent float32 = 0.001

	// MinShapeScale is Box3D's minimum per-axis scale magnitude (B3_MIN_SCALE = 0.01)
	// for scaled shapes (CreateMeshShape and CreateTransformedHullShape). Scales
	// strictly below this floor are rejected with ErrInvalidGeometry rather than
	// silently clamped by Box3D's b3SafeScale.
	MinShapeScale float32 = 0.01

	// MinHeightFieldCellScale is the minimum horizontal cell spacing (Scale.X, Scale.Z)
	// in meters for HeightFieldDef (2 * B3_LINEAR_SLOP = 0.01 m). This prevents
	// int32 grid-index overflow and O(10^9) empty cell scans when large AABBs
	// overlap a height field.
	MinHeightFieldCellScale float32 = 0.01

	// DefaultMaxHullVertices is the default simplified vertex budget used by NewHull
	// when maxVertices == 0. Box3D caps a finalized hull at B3_MAX_HULL_VERTICES (128)
	// vertices, B3_MAX_HULL_FACES (128) faces, and B3_MAX_HULL_EDGES (128) edges, i.e. 256
	// half-edges. Capping general triangular polyhedra at 40 vertices guarantees
	// 2V - 4 = 76 faces and 6V - 12 = 228 half-edges so dense meshes always succeed.
	DefaultMaxHullVertices = 40

	// MaxHullVertices is Box3D's hard upper bound on finalized convex hull vertices (B3_MAX_HULL_VERTICES).
	// A hull also fails to build when its face or edge count exceeds 128, which a fully
	// triangulated hull reaches at 45 vertices.
	MaxHullVertices = 128

	// MaxHullInputPoints caps point-cloud slice length passed to NewHull.
	MaxHullInputPoints = 1 << 20

	// MaxMeshVertices caps vertex slice length passed to NewMesh.
	MaxMeshVertices = 1 << 20

	// MaxMeshTriangles caps triangle count passed to NewMesh.
	MaxMeshTriangles = 1 << 20

	// MaxHeightFieldDim caps CountX and CountZ on HeightFieldDef.
	MaxHeightFieldDim = 4096

	// HeightFieldHole marks a missing quad cell in HeightFieldDef.MaterialIndices (B3_HEIGHT_FIELD_HOLE).
	HeightFieldHole uint8 = 0xFF

	// MaxManifolds is the number of manifold count histogram buckets in Counters (B3_MAX_MANIFOLDS).
	MaxManifolds = 8

	// HashInit is the initial seed for Box3D's DJB2 Hash function (B3_HASH_INIT).
	HashInit uint32 = 5381
)

// WorldCapacity pre-allocates internal world object pools when passed on WorldDef.Capacity,
// and reports high-water pool capacities via World.MaxCapacity (mirrors b3Capacity).
type WorldCapacity struct {
	StaticShapeCount  int
	DynamicShapeCount int
	StaticBodyCount   int
	DynamicBodyCount  int
	ContactCount      int
}

// Profile reports per-stage execution times in milliseconds for the most recent World.Step (mirrors b3Profile).
type Profile struct {
	Step                float32
	Pairs               float32
	Collide             float32
	Solve               float32
	SolverSetup         float32
	Constraints         float32
	PrepareConstraints  float32
	IntegrateVelocities float32
	WarmStart           float32
	SolveImpulses       float32
	IntegratePositions  float32
	RelaxImpulses       float32
	Restitution         float32
	StoreImpulses       float32
	SplitIslands        float32
	Transforms          float32
	SensorHits          float32
	JointEvents         float32
	HitEvents           float32
	Refit               float32
	Bullets             float32
	SleepIslands        float32
	Sensors             float32
}

// Counters reports object, memory, tree, and solver statistics for a World (mirrors b3Counters).
type Counters struct {
	BodyCount            int
	ShapeCount           int
	ContactCount         int
	JointCount           int
	IslandCount          int
	StackUsed            int
	ArenaCapacity        int
	StaticTreeHeight     int
	TreeHeight           int
	SATCallCount         int
	SATCacheHitCount     int
	ByteCount            int
	TaskCount            int
	EnqueueCount         int
	ColorCounts          [GraphColorCount]int
	ManifoldCounts       [MaxManifolds]int
	AwakeContactCount    int
	RecycledContactCount int
	DistanceIterations   int
	PushBackIterations   int
	RootIterations       int
}

// ExplosionDef configures a radial impulse explosion or implosion for World.Explode (mirrors b3ExplosionDef).
type ExplosionDef struct {
	MaskBits       uint64
	Position       Pos
	Radius         float32
	Falloff        float32
	ImpulsePerArea float32
}

// DefaultExplosionDef returns an ExplosionDef matching all categories (mirrors b3DefaultExplosionDef).
func DefaultExplosionDef() ExplosionDef {
	return ExplosionDef{
		MaskBits: AllMaskBits,
	}
}

// WorldDef configures a new simulation World. Always start from DefaultWorldDef().
type WorldDef struct {
	// Gravity vector in m/s^2. Box3D has no built-in up axis; use Vec3{Z: -9.81}
	// for Z-up worlds. DefaultWorldDef sets Vec3{Y: -10} matching Box3D's C default.
	Gravity Vec3

	RestitutionThreshold float32
	HitEventThreshold    float32
	ContactHertz         float32
	ContactDampingRatio  float32
	ContactSpeed         float32
	MaximumLinearSpeed   float32
	// RestitutionIterations is the number of restitution solver iterations, in
	// [0, MaxRestitutionIterations]. The default is 2.
	RestitutionIterations int
	// EnableRestitutionPropagation lets restitution propagate through stacked and chained
	// contacts. Off by default.
	EnableRestitutionPropagation bool
	// IsotropicInertiaTolerance is the tolerance, in [0, 1], below which a body's inertia is
	// treated as isotropic and gyroscopic torque is skipped. The default is 0.2.
	IsotropicInertiaTolerance float32

	// WorkerCount sets the number of threads used during World.Step.
	// 0 or 1 runs single-threaded; values in [2, MaxWorkers] activate Box3D's
	// built-in C worker scheduler without C-to-Go callbacks on native builds.
	// On single-threaded WebAssembly (GOOS=js GOARCH=wasm), values > 1 are
	// clamped to 1.
	WorkerCount int

	EnableSleep      bool
	EnableContinuous bool

	// Optional pre-allocation capacities, user data, and callbacks.
	Capacity            WorldCapacity
	UserData            any
	FrictionCallback    FrictionCallback
	RestitutionCallback RestitutionCallback
	EnqueueTask         EnqueueTaskCallback
	FinishTask          FinishTaskCallback
	CreateDebugShape    CreateDebugShapeCallback
	DestroyDebugShape   DestroyDebugShapeCallback

	initialized bool
}

// DefaultWorldDef returns a WorldDef populated with Box3D's default parameters.
func DefaultWorldDef() WorldDef {
	return WorldDef{
		Gravity:                   Vec3{X: 0, Y: -10, Z: 0},
		RestitutionThreshold:      1.0,
		HitEventThreshold:         1.0,
		ContactHertz:              30.0,
		ContactDampingRatio:       10.0,
		ContactSpeed:              3.0,
		MaximumLinearSpeed:        400.0,
		RestitutionIterations:     2,
		IsotropicInertiaTolerance: 0.2,
		WorkerCount:               1,
		EnableSleep:               true,
		EnableContinuous:          true,
		initialized:               true,
	}
}

// BodyType controls how a rigid body participates in simulation.
type BodyType int32

const (
	// StaticBody has zero mass and zero velocity, and only moves if explicitly teleported.
	StaticBody BodyType = 0
	// KinematicBody has zero mass and moves according to its user-set velocity.
	KinematicBody BodyType = 1
	// DynamicBody has positive mass from its shapes and responds to forces and contacts.
	DynamicBody BodyType = 2
)

// ShapeType identifies the underlying collision primitive of a Shape (mirrors b3ShapeType).
type ShapeType int32

const (
	CapsuleShape     ShapeType = 0
	CompoundShape    ShapeType = 1
	HeightFieldShape ShapeType = 2
	HullShape        ShapeType = 3
	MeshShape        ShapeType = 4
	SphereShape      ShapeType = 5
)

// BodyDef configures a new Body. Always start from DefaultBodyDef().
type BodyDef struct {
	Type            BodyType
	Position        Pos
	Rotation        Quat
	LinearVelocity  Vec3
	AngularVelocity Vec3
	LinearDamping   float32
	AngularDamping  float32
	GravityScale    float32
	SleepThreshold  float32
	// SafetyFactor is the continuous collision safety factor: a body that could tunnel after
	// moving N meters gets continuous collision once it moves more than SafetyFactor * N in a
	// step. Recommended range [0.01, 0.5]; the default is 0.5.
	SafetyFactor           float32
	FixedRotation          bool
	EnableSleep            bool
	IsAwake                bool
	IsBullet               bool
	IsEnabled              bool
	AllowFastRotation      bool
	EnableContactRecycling bool
	Name                   string
	UserData               any

	initialized bool
}

// DefaultBodyDef returns a BodyDef populated with Box3D's default parameters
// (StaticBody at the world origin with identity rotation).
func DefaultBodyDef() BodyDef {
	return BodyDef{
		Type:                   StaticBody,
		Rotation:               IdentityQuat(),
		GravityScale:           1.0,
		SleepThreshold:         0.05,
		SafetyFactor:           0.5,
		EnableSleep:            true,
		IsAwake:                true,
		IsEnabled:              true,
		EnableContactRecycling: true,
		initialized:            true,
	}
}

// Filter controls shape-vs-shape and shape-vs-query collision filtering.
type Filter struct {
	CategoryBits uint64
	MaskBits     uint64
	GroupIndex   int32
}

// DefaultFilter returns a Filter that belongs to and collides with all categories.
func DefaultFilter() Filter {
	return Filter{
		CategoryBits: AllMaskBits,
		MaskBits:     AllMaskBits,
		GroupIndex:   0,
	}
}

// SurfaceMaterial defines surface friction, restitution, rolling resistance, conveyor
// tangent velocity, user material ID, and debug custom color (mirrors b3SurfaceMaterial).
type SurfaceMaterial struct {
	Friction          float32
	Restitution       float32
	RollingResistance float32
	TangentVelocity   Vec3
	UserMaterialID    uint64
	CustomColor       uint32
}

// DefaultSurfaceMaterial returns a SurfaceMaterial with Box3D's defaults (friction 0.6, restitution 0).
func DefaultSurfaceMaterial() SurfaceMaterial {
	return SurfaceMaterial{
		Friction: 0.6,
	}
}

// ShapeDef configures material, mass, filtering, and events when attaching a
// shape to a Body. Always start from DefaultShapeDef().
type ShapeDef struct {
	Friction          float32
	Restitution       float32
	RollingResistance float32
	TangentVelocity   Vec3
	UserMaterialID    uint64
	CustomColor       uint32
	// Materials optionally supplies a per-triangle or per-cell material table for
	// Mesh and HeightField shapes (indexed by MeshDef.MaterialIndices / HeightFieldDef.MaterialIndices).
	// When empty, the single inline material fields above are used as material slot 0.
	Materials      []SurfaceMaterial
	Density        float32
	ExplosionScale float32
	Filter         Filter
	UserData       any
	IsSensor       bool
	// EnableSensorEvents must be enabled on BOTH the sensor shape (IsSensor: true)
	// and any visitor shapes that sensors should detect in World.SensorEvents and
	// Shape.SensorOverlaps. False by default, even when IsSensor is true.
	EnableSensorEvents    bool
	EnableContactEvents   bool
	EnableHitEvents       bool
	EnableCustomFiltering bool
	EnablePreSolveEvents  bool
	InvokeContactCreation bool
	UpdateBodyMass        bool
	// EnableSpeculativeContact lets the shape generate speculative contacts ahead of a
	// collision. On by default.
	EnableSpeculativeContact bool
	// Name is an optional debug name for the shape, truncated to MaxShapeNameLength bytes.
	Name string

	initialized bool
}

// DefaultShapeDef returns a ShapeDef populated with Box3D's defaults
// (friction 0.6, restitution 0, density 1000 kg/m^3, explosionScale 1.0).
func DefaultShapeDef() ShapeDef {
	lu := float32(currentLengthUnits())
	return ShapeDef{
		Friction:                 0.6,
		Restitution:              0.0,
		RollingResistance:        0.0,
		Density:                  1000.0 / (lu * lu * lu),
		ExplosionScale:           1.0,
		Filter:                   DefaultFilter(),
		InvokeContactCreation:    true,
		UpdateBodyMass:           true,
		EnableSpeculativeContact: true,
		initialized:              true,
	}
}

// Box describes a solid box shape in body-local space by its positive
// half-extents (HalfExtents.X, HalfExtents.Y, HalfExtents.Z, each >= MinBoxHalfExtent)
// and an optional local Center offset and Rotation. Leaving Rotation at its
// zero value is treated as IdentityQuat().
type Box struct {
	HalfExtents Vec3
	Center      Vec3
	Rotation    Quat
}

// NewBox returns an axis-aligned Box centered on the body origin with half-extents (hx, hy, hz).
func NewBox(hx, hy, hz float32) Box {
	return Box{
		HalfExtents: Vec3{X: hx, Y: hy, Z: hz},
		Rotation:    IdentityQuat(),
	}
}

// NewCube returns an axis-aligned cube Box centered on the body origin with half-extent h on every axis.
func NewCube(halfWidth float32) Box {
	return NewBox(halfWidth, halfWidth, halfWidth)
}

// Sphere describes a solid sphere shape in body-local space.
type Sphere struct {
	Center Vec3
	Radius float32
}

// NewSphere returns a Sphere centered on the body origin with the given radius.
func NewSphere(radius float32) Sphere {
	return Sphere{Radius: radius}
}

// Capsule describes a solid capsule (line segment swept by Radius) in body-local space.
// Note that if the distance between Center1 and Center2 is at most 0.005 m (B3_LINEAR_SLOP),
// Box3D represents the shape internally as a SphereShape at their midpoint.
type Capsule struct {
	Center1 Vec3
	Center2 Vec3
	Radius  float32
}

// NewCapsule returns a Capsule between local endpoints center1 and center2 with radius.
func NewCapsule(center1, center2 Vec3, radius float32) Capsule {
	return Capsule{Center1: center1, Center2: center2, Radius: radius}
}

// NewCapsuleZ returns a Z-axis-aligned Capsule centered on the body origin with
// segment endpoints at (0, 0, -halfSegment) and (0, 0, +halfSegment) and the given radius
// (total tip-to-tip height is 2*halfSegment + 2*radius).
func NewCapsuleZ(halfSegment, radius float32) Capsule {
	return Capsule{
		Center1: Vec3{Z: -halfSegment},
		Center2: Vec3{Z: halfSegment},
		Radius:  radius,
	}
}

// MeshDef configures a static triangle-mesh BVH collision asset created by NewMesh.
// Always start from DefaultMeshDef().
type MeshDef struct {
	// Vertices holds at least 3 vertex positions in mesh-local space.
	Vertices []Vec3

	// Indices holds 3*TriangleCount 0-based vertex indices (len >= 3, len%3 == 0).
	Indices []uint32

	// MaterialIndices optionally holds 1 material slot index per triangle (len == 0 or len == len(Indices)/3).
	MaterialIndices []uint8

	// WeldTolerance sets the distance threshold in meters when WeldVertices is true.
	WeldTolerance float32

	// WeldVertices merges nearby vertices within WeldTolerance when > 0.
	WeldVertices bool

	// UseMedianSplit selects median BVH splitting (faster build on regular grids) instead of SAH.
	UseMedianSplit bool

	// IdentifyEdges computes shared-edge concavity flags to prevent internal-edge ghost collisions.
	IdentifyEdges bool

	// ClockWiseWinding declares that Indices list each triangle clockwise when seen from its front
	// (collision) side; the default is counter-clockwise. It flips every triangle's normal.
	ClockWiseWinding bool

	initialized bool
}

// DefaultMeshDef returns a MeshDef with edge adjacency identification enabled.
func DefaultMeshDef() MeshDef {
	return MeshDef{
		IdentifyEdges: true,
		initialized:   true,
	}
}

// HeightFieldDef configures a compressed static height-field collision asset created by NewHeightField.
// Always start from DefaultHeightFieldDef().
//
// In Box3D's height-field local coordinate frame:
//   - Columns (0 .. CountX-1) run along local +X: x = Scale.X * col
//   - Rows    (0 .. CountZ-1) run along local +Z: z = Scale.Z * row
//   - Heights[row*CountX + col] run along local +Y: y = Scale.Y * height
//
// In Z-up worlds, rotate the static body (for example by Quat{X: 0.5, Y: 0.5, Z: 0.5, W: 0.5}
// or +90 deg around X) so local +Y maps to world +Z.
type HeightFieldDef struct {
	CountX           int
	CountZ           int
	Heights          []float32
	MaterialIndices  []uint8
	Scale            Vec3
	MinHeight        float32
	MaxHeight        float32
	AutoBounds       bool
	ClockwiseWinding bool

	initialized bool
}

// DefaultHeightFieldDef returns a HeightFieldDef with unit Scale (1, 1, 1) and AutoBounds = true.
func DefaultHeightFieldDef() HeightFieldDef {
	return HeightFieldDef{
		Scale:       Vec3{X: 1, Y: 1, Z: 1},
		AutoBounds:  true,
		initialized: true,
	}
}

// TreeStats reports dynamic BVH node and leaf visits during a spatial query (mirrors b3TreeStats).
type TreeStats struct {
	NodeVisits int
	LeafVisits int
}

// QueryFilter filters shapes visited by ray and overlap queries (mirrors b3QueryFilter).
type QueryFilter struct {
	CategoryBits uint64
	MaskBits     uint64
	ID           uint64
	Name         string
}

// DefaultQueryFilter returns a QueryFilter matching all collision categories.
func DefaultQueryFilter() QueryFilter {
	return QueryFilter{
		CategoryBits: AllMaskBits,
		MaskBits:     AllMaskBits,
	}
}

// RayResult holds the closest hit returned by World.CastRayClosest (mirrors b3RayResult).
type RayResult struct {
	Hit            bool
	Shape          Shape
	Point          Pos
	Normal         Vec3
	Fraction       float32
	UserMaterialID uint64
	TriangleIndex  int32
	ChildIndex     int32
	NodeVisits     int32
	LeafVisits     int32
}

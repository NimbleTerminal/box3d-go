package box3d

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func init() {
	registerHostCallbackDispatcher(dispatchCompoundGeomCallback)
}

func dispatchCompoundGeomCallback(kind, ctxOrWorld0 int32, buf []byte) (int32, bool) {
	switch kind {
	case cbMeshQuery:
		if len(buf) < 40 {
			return 1, true
		}
		fn, ok := getCallSlot(ctxOrWorld0).(MeshQueryFcn)
		if !ok || fn == nil {
			return 1, true
		}
		a := Vec3{X: cbReadF32(buf, 0), Y: cbReadF32(buf, 4), Z: cbReadF32(buf, 8)}
		b := Vec3{X: cbReadF32(buf, 12), Y: cbReadF32(buf, 16), Z: cbReadF32(buf, 20)}
		c := Vec3{X: cbReadF32(buf, 24), Y: cbReadF32(buf, 28), Z: cbReadF32(buf, 32)}
		triIdx := int(cbReadI32(buf, 36))
		if fn(a, b, c, triIdx) {
			return 1, true
		}
		return 0, true

	case cbCompoundQuery:
		if len(buf) < 4 {
			return 1, true
		}
		fn, ok := getCallSlot(ctxOrWorld0).(CompoundQueryFcn)
		if !ok || fn == nil {
			return 1, true
		}
		ci := int(cbReadI32(buf, 0))
		if fn(ci) {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

// ---------------------------------------------------------------------------
// Raw Hull Geometry & Procedural Hull Builders (box3d/collision.h)
// ---------------------------------------------------------------------------

// HullHalfEdge represents a directed half-edge in a convex hull's topological mesh (mirrors b3HullHalfEdge).
type HullHalfEdge struct {
	Next   uint8
	Twin   uint8
	Origin uint8
	Face   uint8
}

// HullSnapshot holds an immutable copy of all topological, geometric, and bulk mass data of a convex Hull (mirrors b3HullData).
type HullSnapshot struct {
	AABB           AABB
	SurfaceArea    float32
	Volume         float32
	InnerRadius    float32
	Center         Vec3
	CentralInertia Matrix3
	Points         []Vec3
	VertexEdges    []uint8
	HalfEdges      []HullHalfEdge
	FaceEdges      []uint8
	Planes         []Plane

	// EdgeCosines holds, for each full edge i (the half-edge pair HalfEdges[2*i] and HalfEdges[2*i+1]), the dot
	// product of the two adjacent face normals: 1 for coplanar faces, 0 for a right angle (b3GetHullEdgeCosines).
	EdgeCosines []float32
}

// Snapshot returns a complete immutable copy of h's geometry, topology, and bulk properties.
func (h Hull) Snapshot() (HullSnapshot, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(h.index1, h.generation) {
		return HullSnapshot{}, ErrInvalidHull
	}
	snap, ok := backendHullSnapshot(int32(h.index1 - 1))
	if !ok {
		return HullSnapshot{}, ErrInvalidHull
	}
	return snap, nil
}

// AABB returns the local-space axis-aligned bounding box of h.
func (h Hull) AABB() (AABB, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return AABB{}, err
	}
	return snap.AABB, nil
}

// SurfaceArea returns the surface area of h in length-units squared.
func (h Hull) SurfaceArea() (float32, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.SurfaceArea, nil
}

// InnerRadius returns the radius of the largest inscribed sphere centered at h's centroid.
func (h Hull) InnerRadius() (float32, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.InnerRadius, nil
}

// Center returns the local centroid of h.
func (h Hull) Center() (Vec3, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return Vec3{}, err
	}
	return snap.Center, nil
}

// CentralInertia returns the unit-density rotational inertia tensor about h's centroid.
func (h Hull) CentralInertia() (Matrix3, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return Matrix3{}, err
	}
	return snap.CentralInertia, nil
}

// Points returns a copy of h's vertex positions (b3GetHullPoints).
func (h Hull) Points() ([]Vec3, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.Points, nil
}

// VertexEdges returns one outgoing half-edge index per hull vertex (b3GetHullVertices).
func (h Hull) VertexEdges() ([]uint8, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.VertexEdges, nil
}

// HalfEdges returns a copy of h's half-edge table (b3GetHullEdges).
func (h Hull) HalfEdges() ([]HullHalfEdge, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.HalfEdges, nil
}

// FaceEdges returns one boundary half-edge index per hull face (b3GetHullFaces).
func (h Hull) FaceEdges() ([]uint8, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.FaceEdges, nil
}

// Planes returns a copy of h's outward face planes (b3GetHullPlanes).
func (h Hull) Planes() ([]Plane, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.Planes, nil
}

// EdgeCosines returns the dot product of the two adjacent face normals for each full edge of h
// (len(HalfEdges)/2 values; b3GetHullEdgeCosines).
func (h Hull) EdgeCosines() ([]float32, error) {
	snap, err := h.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.EdgeCosines, nil
}

// HullSnapshot returns a complete snapshot of s's baked convex hull geometry when s.Type() == HullShape (mirrors b3Shape_GetHull).
func (s Shape) HullSnapshot() (HullSnapshot, error) {
	if !s.checkWorldLive() {
		return HullSnapshot{}, ErrInvalidShape
	}
	snap, st := backendShapeHullSnapshot(s.packed())
	switch st {
	case 0:
		return snap, nil
	case 6:
		return HullSnapshot{}, ErrShapeTypeMismatch
	default:
		return HullSnapshot{}, ErrInvalidShape
	}
}

// Clone deep-copies h into a new independent Hull asset (mirrors b3CloneHull).
func (h Hull) Clone() (Hull, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(h.index1, h.generation) {
		return Hull{}, ErrInvalidHull
	}
	srcIdx0 := int32(h.index1 - 1)
	dstIdx0, gen := hullPool.alloc()
	if !backendHullCloneAt(int32(dstIdx0), srcIdx0) {
		hullPool.abort(dstIdx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: dstIdx0 + 1, generation: gen}, nil
}

// CloneTransformed clones h, applies non-uniform/mirroring scale, and transforms into xf (mirrors b3CloneAndTransformHull).
func (h Hull) CloneTransformed(xf LocalTransform, scale Vec3) (Hull, error) {
	rot, err := validateTransformedHullParams(xf.P, xf.Q, scale)
	if err != nil {
		return Hull{}, err
	}
	xf.Q = rot

	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(h.index1, h.generation) {
		return Hull{}, ErrInvalidHull
	}
	srcIdx0 := int32(h.index1 - 1)
	dstIdx0, gen := hullPool.alloc()
	if !backendHullCloneTransformedAt(int32(dstIdx0), srcIdx0, xf, scale) {
		hullPool.abort(dstIdx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: dstIdx0 + 1, generation: gen}, nil
}

// NewBoxHull creates a standalone convex Hull asset from a Box definition (mirrors b3MakeBoxHull / b3MakeTransformedBoxHull).
func NewBoxHull(box Box) (Hull, error) {
	rot, err := validateBox(box)
	if err != nil {
		return Hull{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := hullPool.alloc()
	if !backendHullMakeBoxAt(int32(idx0), box.HalfExtents, box.Center, rot) {
		hullPool.abort(idx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: idx0 + 1, generation: gen}, nil
}

// NewCubeHull creates a standalone cube Hull asset centered at the origin with halfWidth (mirrors b3MakeCubeHull).
func NewCubeHull(halfWidth float32) (Hull, error) {
	return NewBoxHull(NewCube(halfWidth))
}

// NewScaledBoxHull creates a standalone convex Hull asset from a Box after resolving postScale (mirrors b3MakeScaledBoxHull).
func NewScaledBoxHull(box Box, postScale Vec3) (Hull, error) {
	rot, err := validateBox(box)
	if err != nil {
		return Hull{}, err
	}
	if err := validateMeshScale(postScale); err != nil {
		return Hull{}, err
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(box.Center.X)*float64(postScale.X)) > limit ||
		math.Abs(float64(box.Center.Y)*float64(postScale.Y)) > limit ||
		math.Abs(float64(box.Center.Z)*float64(postScale.Z)) > limit {
		return Hull{}, ErrInvalidGeometry
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := hullPool.alloc()
	if !backendHullMakeScaledBoxAt(int32(idx0), box.HalfExtents, box.Center, rot, postScale) {
		hullPool.abort(idx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: idx0 + 1, generation: gen}, nil
}

// ScaleBox resolves non-uniform or negative postScale onto box, enforcing minHalfWidth on each axis
// (approximate under shear; mirrors b3ScaleBox).
func ScaleBox(box Box, postScale Vec3, minHalfWidth float32) (Box, error) {
	q, err := validateBox(box)
	if err != nil {
		return Box{}, err
	}
	if !isFiniteVec3(postScale) || !isFinite32(minHalfWidth) {
		return Box{}, ErrNonFinite
	}
	if minHalfWidth <= 0 || float64(minHalfWidth) > effectiveLocalHugeCoord() {
		return Box{}, ErrInvalidConfig
	}
	if err := validateMeshScale(postScale); err != nil {
		return Box{}, err
	}

	if postScale.X < 0 || postScale.Y < 0 || postScale.Z < 0 {
		m := Matrix3FromQuat(q)
		m.CX.X *= postScale.X
		m.CY.X *= postScale.X
		m.CZ.X *= postScale.X
		m.CX.Y *= postScale.Y
		m.CY.Y *= postScale.Y
		m.CZ.Y *= postScale.Y
		m.CX.Z *= postScale.Z
		m.CY.Z *= postScale.Z
		m.CZ.Z *= postScale.Z
		m.CX = m.CX.Normalize()
		m.CY = m.CY.Normalize()
		m.CZ = m.CZ.Normalize()
		if postScale.X < 0 {
			m.CX = m.CX.Neg()
		}
		if postScale.Y < 0 {
			m.CY = m.CY.Neg()
		}
		if postScale.Z < 0 {
			m.CZ = m.CZ.Neg()
		}
		q = QuatFromMatrix(m)
	}

	absScale := postScale.Abs()
	h := box.HalfExtents
	p1 := absScale.Mul(q.RotateVector(h.Neg()))
	p2 := absScale.Mul(q.RotateVector(h))
	localP1 := q.InvRotateVector(p1)
	localP2 := q.InvRotateVector(p2)
	lower := localP1.Min(localP2)
	upper := localP1.Max(localP2)
	scaledHalf := upper.Sub(lower).Scale(0.5)
	mLimit := Vec3{X: minHalfWidth, Y: minHalfWidth, Z: minHalfWidth}
	newHalf := scaledHalf.Max(mLimit)
	newCenter := postScale.Mul(box.Center)

	out := Box{
		HalfExtents: newHalf,
		Center:      newCenter,
		Rotation:    q,
	}
	if _, err := validateBox(out); err != nil {
		return Box{}, err
	}
	return out, nil
}

// NewCylinderHull creates a tessellated convex cylinder Hull along the local Y axis from yOffset to yOffset+height
// with sides in [3, 32] (mirrors b3CreateCylinder with full vertex-count & degenerate-geometry safety).
func NewCylinderHull(height, radius, yOffset float32, sides int) (Hull, error) {
	if !isFinite32(height) || !isFinite32(radius) || !isFinite32(yOffset) {
		return Hull{}, ErrNonFinite
	}
	if sides < 3 || sides > 32 {
		return Hull{}, ErrInvalidConfig
	}
	minH := 2.0 * effectiveMinBoxHalfExtent()
	limit := effectiveLocalHugeCoord()
	if float64(height) < minH || float64(radius) < minH ||
		float64(radius) > limit || math.Abs(float64(yOffset)) > limit ||
		math.Abs(float64(yOffset)+float64(height)) > limit {
		return Hull{}, ErrInvalidGeometry
	}

	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := hullPool.alloc()
	if !backendHullBuildCylinderAt(int32(idx0), height, radius, yOffset, int32(sides)) {
		hullPool.abort(idx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: idx0 + 1, generation: gen}, nil
}

// NewConeHull creates a tessellated truncated-cone convex Hull along the local Y axis from y=0 (radius1) to
// y=height (radius2) with slices in [4, 32] (mirrors b3CreateCone with full Quickhull safety).
func NewConeHull(height, radius1, radius2 float32, slices int) (Hull, error) {
	if !isFinite32(height) || !isFinite32(radius1) || !isFinite32(radius2) {
		return Hull{}, ErrNonFinite
	}
	if slices < 4 || slices > 32 {
		return Hull{}, ErrInvalidConfig
	}
	minH := 2.0 * effectiveMinBoxHalfExtent()
	limit := effectiveLocalHugeCoord()
	if float64(height) < minH || float64(radius1) < minH || float64(radius2) < minH ||
		float64(height) > limit || float64(radius1) > limit || float64(radius2) > limit {
		return Hull{}, ErrInvalidGeometry
	}

	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := hullPool.alloc()
	if !backendHullBuildConeAt(int32(idx0), height, radius1, radius2, int32(slices)) {
		hullPool.abort(idx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: idx0 + 1, generation: gen}, nil
}

// NewRockHull creates a procedural irregular rock convex Hull of approximate radius (mirrors b3CreateRock).
func NewRockHull(radius float32) (Hull, error) {
	if !isFinite32(radius) {
		return Hull{}, ErrNonFinite
	}
	minR := 4.0 * effectiveMinBoxHalfExtent()
	if float64(radius) < minR || float64(radius) > effectiveLocalHugeCoord()*0.5 {
		return Hull{}, ErrInvalidGeometry
	}

	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := hullPool.alloc()
	if !backendHullBuildRockAt(int32(idx0), radius) {
		hullPool.abort(idx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: idx0 + 1, generation: gen}, nil
}

// NewComplexHull creates the convex Hull of 32 fixed pseudo-random points on a sphere of radius, a
// many-faced test shape (mirrors b3CreateComplexHull).
func NewComplexHull(radius float32) (Hull, error) {
	if !isFinite32(radius) {
		return Hull{}, ErrNonFinite
	}
	minR := 4.0 * effectiveMinBoxHalfExtent()
	if float64(radius) < minR || float64(radius) > effectiveLocalHugeCoord()*0.5 {
		return Hull{}, ErrInvalidGeometry
	}

	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := hullPool.alloc()
	if !backendHullBuildComplexAt(int32(idx0), radius) {
		hullPool.abort(idx0)
		return Hull{}, ErrInvalidGeometry
	}
	return Hull{index1: idx0 + 1, generation: gen}, nil
}

// Point2D is a 2D point tagged with the contact separation and original index it came from (mirrors b3Point2D).
// Box3D uses it to reduce contact manifolds; Hull2D and SimplifyHull2D expose that machinery for testing.
type Point2D struct {
	P             Vec2
	Separation    float32
	OriginalIndex int32
}

// Hull2DFlags selects how Hull2D builds a 2D hull (mirrors b3Hull2DFlags).
type Hull2DFlags int32

const (
	// Hull2DKeepCollinear keeps points that lie on a hull edge instead of dropping them.
	Hull2DKeepCollinear Hull2DFlags = 0x01
	// Hull2DExactMerge merges only points with identical coordinates (keeping the deeper Separation)
	// instead of welding points closer than a quarter of the linear slop.
	Hull2DExactMerge Hull2DFlags = 0x02
	// Hull2DIndexOrder orders the output by OriginalIndex instead of counter-clockwise.
	Hull2DIndexOrder Hull2DFlags = 0x04
)

// MaxHull2DPoints is the largest point count Hull2D and SimplifyHull2D accept (a box3d-go limit).
const MaxHull2DPoints = 1 << 16

func validatePoints2D(points []Point2D) error {
	if len(points) == 0 || len(points) > MaxHull2DPoints {
		return ErrInvalidConfig
	}
	limit := effectiveLocalHugeCoord()
	for _, p := range points {
		if !isFinite32(p.P.X) || !isFinite32(p.P.Y) || !isFinite32(p.Separation) {
			return ErrNonFinite
		}
		if math.Abs(float64(p.P.X)) > limit || math.Abs(float64(p.P.Y)) > limit {
			return ErrInvalidGeometry
		}
	}
	return nil
}

// Hull2D returns the convex hull of points (mirrors b3Hull2D). The result is counter-clockwise (positive
// cross-product turns) starting at the point with the smallest X, then Y, unless Hull2DIndexOrder is set.
// Nearby points are welded first, keeping the one with the smallest OriginalIndex. One or two distinct
// points are returned as they are. points is not modified.
func Hull2D(points []Point2D, flags Hull2DFlags) ([]Point2D, error) {
	if flags&^(Hull2DKeepCollinear|Hull2DExactMerge|Hull2DIndexOrder) != 0 {
		return nil, ErrInvalidConfig
	}
	if err := validatePoints2D(points); err != nil {
		return nil, err
	}
	work := make([]Point2D, len(points))
	copy(work, points)
	hull, ok := backendHull2D(work, int32(flags))
	if !ok {
		return nil, ErrInvalidGeometry
	}
	return hull, nil
}

// SimplifyHull2D reduces a counter-clockwise convex hull, as returned by Hull2D, to at most target points
// (target >= 3) by repeatedly dropping the vertex that spans the least area; vertices spanning almost no
// area are dropped even below target (mirrors b3SimplifyHull2D). hull is not modified.
func SimplifyHull2D(hull []Point2D, target int) ([]Point2D, error) {
	if target < 3 || target > MaxHull2DPoints {
		return nil, ErrInvalidConfig
	}
	if err := validatePoints2D(hull); err != nil {
		return nil, err
	}
	work := make([]Point2D, len(hull))
	copy(work, hull)
	out, ok := backendSimplifyHull2D(work, int32(target))
	if !ok {
		return nil, ErrInvalidGeometry
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Raw Mesh Geometry, QueryAABB, & Procedural Mesh Builders (box3d/collision.h)
// ---------------------------------------------------------------------------

// MeshEdgeFlags encodes triangle edge concavity and flatness flags (mirrors b3MeshEdgeFlags).
type MeshEdgeFlags uint8

const (
	ConcaveEdge1        MeshEdgeFlags = 0x01
	ConcaveEdge2        MeshEdgeFlags = 0x02
	ConcaveEdge3        MeshEdgeFlags = 0x04
	InverseConcaveEdge1 MeshEdgeFlags = 0x10
	InverseConcaveEdge2 MeshEdgeFlags = 0x20
	InverseConcaveEdge3 MeshEdgeFlags = 0x40
	AllConcaveEdges     MeshEdgeFlags = ConcaveEdge1 | ConcaveEdge2 | ConcaveEdge3
	FlatEdge1           MeshEdgeFlags = ConcaveEdge1 | InverseConcaveEdge1
	FlatEdge2           MeshEdgeFlags = ConcaveEdge2 | InverseConcaveEdge2
	FlatEdge3           MeshEdgeFlags = ConcaveEdge3 | InverseConcaveEdge3
	AllFlatEdges        MeshEdgeFlags = FlatEdge1 | FlatEdge2 | FlatEdge3
)

// MeshVertexFlags classifies a mesh vertex for ghost-collision handling (mirrors b3MeshVertexFlags).
type MeshVertexFlags uint8

const (
	// MeshFlatVertex is set when every edge meeting at the vertex is flat.
	MeshFlatVertex MeshVertexFlags = 0x01
	// MeshConcaveVertex is set when any edge meeting at the vertex is concave.
	MeshConcaveVertex MeshVertexFlags = 0x02
)

const (
	// MeshBoundaryEdgeAngle is the MeshSnapshot.EdgeAngles value of an edge with no neighboring triangle
	// (B3_BOUNDARY_EDGE_ANGLE).
	MeshBoundaryEdgeAngle int8 = -128

	// MeshEdgeAngleSteps is the number of quantization steps per pi radians in MeshSnapshot.EdgeAngles.
	MeshEdgeAngleSteps = 127
)

// MeshEdgeAngleRadians converts a quantized MeshSnapshot.EdgeAngles value to radians. The angle is the signed
// turn from a triangle's normal to its neighbor's normal across the shared edge: positive for a convex edge
// (a ridge), negative for a concave edge (a valley), and 0 for coplanar neighbors. It reports false for
// MeshBoundaryEdgeAngle.
func MeshEdgeAngleRadians(quantized int8) (float32, bool) {
	if quantized == MeshBoundaryEdgeAngle {
		return 0, false
	}
	return float32(float64(quantized) * math.Pi / MeshEdgeAngleSteps), true
}

// MeshTriangle holds 0-based vertex indices for a BVH-sorted mesh triangle (mirrors b3MeshTriangle).
type MeshTriangle struct {
	Index1 int32
	Index2 int32
	Index3 int32
}

// MeshNode represents a BVH node in a Mesh (mirrors b3MeshNode).
type MeshNode struct {
	LowerBound     Vec3
	RawData        uint32
	UpperBound     Vec3
	TriangleOffset uint32
}

// IsLeaf reports whether n is a leaf BVH node ((RawData & 3) == 3).
func (n MeshNode) IsLeaf() bool { return (n.RawData & 3) == 3 }

// Axis returns the split axis (0=X, 1=Y, 2=Z) when n is an internal BVH node.
func (n MeshNode) Axis() int { return int(n.RawData & 3) }

// ChildOffset returns the index of the second child node when n is an internal BVH node.
func (n MeshNode) ChildOffset() int { return int(n.RawData >> 2) }

// TriangleCount returns the leaf triangle count when n.IsLeaf() is true.
func (n MeshNode) TriangleCount() int { return int(n.RawData >> 2) }

// MeshSnapshot holds an immutable copy of all BVH nodes, vertices, triangles, materials, and edge flags of a Mesh.
type MeshSnapshot struct {
	Bounds          AABB
	SurfaceArea     float32
	TreeHeight      int
	DegenerateCount int
	MaterialCount   int
	Scale           Vec3
	Nodes           []MeshNode
	Vertices        []Vec3
	Triangles       []MeshTriangle
	MaterialIndices []uint8
	EdgeFlags       []uint8

	// EdgeAngles holds three quantized neighbor angles per triangle, one per edge in the order
	// (Index1,Index2), (Index2,Index3), (Index3,Index1); see MeshEdgeAngleRadians. It is nil unless the mesh
	// was built with IdentifyEdges (b3GetMeshEdgeAngles).
	EdgeAngles []int8

	// VertexFlags holds one MeshVertexFlags value per vertex. It is nil unless the mesh was built with
	// IdentifyEdges (b3GetMeshVertexFlags).
	VertexFlags []uint8
}

// MeshQueryFcn visits triangles overlapping a local-space AABB in Mesh.QueryAABB or HeightField.QueryAABB (mirrors b3MeshQueryFcn).
// Return true to continue the query or false to stop early.
type MeshQueryFcn func(a, b, c Vec3, triangleIndex int) bool

// MeshQueryHit records a triangle visited by Mesh.AppendQueryAABB or HeightField.AppendQueryAABB.
type MeshQueryHit struct {
	A, B, C       Vec3
	TriangleIndex int
}

// Snapshot returns a complete immutable copy of m's BVH nodes, vertices, triangles, material indices, and edge flags.
func (m Mesh) Snapshot() (MeshSnapshot, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(m.index1, m.generation) {
		return MeshSnapshot{}, ErrInvalidMesh
	}
	snap, ok := backendMeshSnapshot(int32(m.index1 - 1))
	if !ok {
		return MeshSnapshot{}, ErrInvalidMesh
	}
	return snap, nil
}

// Bounds returns the unscaled local AABB of m.
func (m Mesh) Bounds() (AABB, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return AABB{}, err
	}
	return snap.Bounds, nil
}

// SurfaceArea returns the single-sided combined triangle surface area of m.
func (m Mesh) SurfaceArea() (float32, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.SurfaceArea, nil
}

// TreeHeight returns the BVH tree height of m (mirrors b3GetHeight).
func (m Mesh) TreeHeight() (int, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.TreeHeight, nil
}

// DegenerateCount returns the number of degenerate triangles discarded when m was built.
func (m Mesh) DegenerateCount() (int, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.DegenerateCount, nil
}

// MaterialCount returns the number of distinct material slots required by m (max(materialIndex)+1, at least 1).
func (m Mesh) MaterialCount() (int, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.MaterialCount, nil
}

// Nodes returns a copy of m's BVH node array (b3GetMeshNodes).
func (m Mesh) Nodes() ([]MeshNode, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.Nodes, nil
}

// Vertices returns a copy of m's stored vertex array (b3GetMeshVertices).
func (m Mesh) Vertices() ([]Vec3, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.Vertices, nil
}

// Triangles returns a copy of m's BVH-sorted triangle index array (b3GetMeshTriangles).
func (m Mesh) Triangles() ([]MeshTriangle, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.Triangles, nil
}

// MaterialIndices returns a copy of m's per-triangle material indices (b3GetMeshMaterialIndices).
func (m Mesh) MaterialIndices() ([]uint8, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.MaterialIndices, nil
}

// EdgeFlags returns a copy of m's per-triangle edge concavity flags (b3GetMeshFlags).
func (m Mesh) EdgeFlags() ([]uint8, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.EdgeFlags, nil
}

// EdgeAngles returns three quantized neighbor angles per triangle (see MeshSnapshot.EdgeAngles), or nil when m
// was built without IdentifyEdges (b3GetMeshEdgeAngles).
func (m Mesh) EdgeAngles() ([]int8, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.EdgeAngles, nil
}

// VertexFlags returns one MeshVertexFlags value per vertex, or nil when m was built without IdentifyEdges
// (b3GetMeshVertexFlags).
func (m Mesh) VertexFlags() ([]uint8, error) {
	snap, err := m.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.VertexFlags, nil
}

// MeshSnapshot returns a complete snapshot of s's mesh data and per-instance Scale when s.Type() == MeshShape (mirrors b3Shape_GetMesh).
func (s Shape) MeshSnapshot() (MeshSnapshot, error) {
	if !s.checkWorldLive() {
		return MeshSnapshot{}, ErrInvalidShape
	}
	snap, st := backendShapeMeshSnapshot(s.packed())
	switch st {
	case 0:
		return snap, nil
	case 6:
		return MeshSnapshot{}, ErrShapeTypeMismatch
	default:
		return MeshSnapshot{}, ErrInvalidShape
	}
}

func validateLocalQueryAABB(b AABB) error {
	if !isFiniteVec3(b.LowerBound) || !isFiniteVec3(b.UpperBound) {
		return ErrNonFinite
	}
	if b.LowerBound.X > b.UpperBound.X || b.LowerBound.Y > b.UpperBound.Y || b.LowerBound.Z > b.UpperBound.Z {
		return ErrInvalidConfig
	}
	return nil
}

// QueryAABB invokes fn for each scaled triangle in m whose bounding box overlaps bounds (mirrors b3QueryMesh).
func (m Mesh) QueryAABB(scale Vec3, bounds AABB, fn MeshQueryFcn) error {
	if fn == nil {
		return ErrInvalidConfig
	}
	if err := validateMeshScale(scale); err != nil {
		return err
	}
	if err := validateLocalQueryAABB(bounds); err != nil {
		return err
	}
	assetMu.Lock()
	if !meshPool.retainForShape(m.index1, m.generation) {
		assetMu.Unlock()
		return ErrInvalidMesh
	}
	idx0 := m.index1 - 1
	assetMu.Unlock()
	defer func() {
		assetMu.Lock()
		meshPool.releaseShapeRef(idx0)
		assetMu.Unlock()
	}()

	cs := allocCallSlot(fn)
	defer freeCallSlot(cs)
	if !backendMeshQueryAABB(int32(idx0), scale, bounds, cs) {
		return ErrInvalidMesh
	}
	return nil
}

// AppendQueryAABB appends all scaled triangles in m overlapping bounds to dst without requiring a closure callback.
func (m Mesh) AppendQueryAABB(dst []MeshQueryHit, scale Vec3, bounds AABB) ([]MeshQueryHit, error) {
	out := dst
	err := m.QueryAABB(scale, bounds, func(a, b, c Vec3, triangleIndex int) bool {
		out = append(out, MeshQueryHit{A: a, B: b, C: c, TriangleIndex: triangleIndex})
		return true
	})
	if err != nil {
		return dst, err
	}
	return out, nil
}

// NewMeshWithDegenerates builds a Mesh asset from def and returns the indices of any non-collapsed
// degenerate triangles skipped during BVH construction (up to maxDegenerates; mirrors b3CreateMesh).
func NewMeshWithDegenerates(def MeshDef, maxDegenerates int) (Mesh, []int32, error) {
	if maxDegenerates < 0 || maxDegenerates > MaxMeshTriangles {
		return Mesh{}, nil, ErrInvalidConfig
	}
	if err := validateMeshDef(def); err != nil {
		return Mesh{}, nil, err
	}
	var degBuf []int32
	if maxDegenerates > 0 {
		// Upstream b3CreateMesh writes while degenerateCount < degenerateCapacity, so allocate maxDegenerates+1.
		degBuf = make([]int32, maxDegenerates+1)
	}

	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := meshPool.alloc()
	degCount, ok := backendMeshBuildWithDegeneratesAt(int32(idx0), def, degBuf)
	if !ok {
		meshPool.abort(idx0)
		return Mesh{}, nil, ErrInvalidGeometry
	}
	var outDeg []int32
	if maxDegenerates > 0 && degCount > 0 {
		n := int(degCount)
		if n > maxDegenerates {
			n = maxDegenerates
		}
		outDeg = degBuf[:n:n]
	}
	return Mesh{index1: idx0 + 1, generation: gen}, outDeg, nil
}

func validateGridMeshParams(xCount, zCount int, cellWidth float32) error {
	if !isFinite32(cellWidth) {
		return ErrNonFinite
	}
	if xCount < 1 || zCount < 1 || int64(xCount)*int64(zCount)*2 > MaxMeshTriangles ||
		int64(xCount+1)*int64(zCount+1) > MaxMeshVertices {
		return ErrInvalidConfig
	}
	lu := currentLengthUnits()
	minTriArea := minSafeMeshTriangleArea * lu * lu
	if cellWidth <= 0 || 0.5*float64(cellWidth)*float64(cellWidth) < minTriArea {
		return ErrInvalidGeometry
	}
	limit := effectiveLocalHugeCoord()
	if 0.5*float64(cellWidth)*float64(xCount) > limit || 0.5*float64(cellWidth)*float64(zCount) > limit {
		return ErrInvalidGeometry
	}
	return nil
}

// NewGridMesh creates a regular X-Z grid Mesh centered at the origin (mirrors b3CreateGridMesh).
func NewGridMesh(xCount, zCount int, cellWidth float32, materialCount int, identifyEdges bool) (Mesh, error) {
	if materialCount < 0 || materialCount > 256 {
		return Mesh{}, ErrInvalidConfig
	}
	if err := validateGridMeshParams(xCount, zCount, cellWidth); err != nil {
		return Mesh{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := meshPool.alloc()
	if !backendMeshBuildGridAt(int32(idx0), int32(xCount), int32(zCount), cellWidth, int32(materialCount), identifyEdges) {
		meshPool.abort(idx0)
		return Mesh{}, ErrInvalidGeometry
	}
	return Mesh{index1: idx0 + 1, generation: gen}, nil
}

// NewWaveMesh creates a sinusoidal X-Z wave Mesh centered at the origin (mirrors b3CreateWaveMesh).
func NewWaveMesh(xCount, zCount int, cellWidth, amplitude, rowFrequency, columnFrequency float32) (Mesh, error) {
	if !isFinite32(amplitude) || !isFinite32(rowFrequency) || !isFinite32(columnFrequency) {
		return Mesh{}, ErrNonFinite
	}
	if err := validateGridMeshParams(xCount, zCount, cellWidth); err != nil {
		return Mesh{}, err
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(amplitude)) > limit {
		return Mesh{}, ErrInvalidGeometry
	}
	if math.Abs(float64(rowFrequency)*float64(cellWidth)*float64(zCount)) > 1.0e6 ||
		math.Abs(float64(columnFrequency)*float64(cellWidth)*float64(xCount)) > 1.0e6 {
		return Mesh{}, ErrInvalidConfig
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := meshPool.alloc()
	if !backendMeshBuildWaveAt(int32(idx0), int32(xCount), int32(zCount), cellWidth, amplitude, rowFrequency, columnFrequency) {
		meshPool.abort(idx0)
		return Mesh{}, ErrInvalidGeometry
	}
	return Mesh{index1: idx0 + 1, generation: gen}, nil
}

// NewTorusMesh creates a procedural torus Mesh in the X-Y plane with Z cross-section (mirrors b3CreateTorusMesh).
func NewTorusMesh(radialResolution, tubularResolution int, radius, thickness float32) (Mesh, error) {
	if !isFinite32(radius) || !isFinite32(thickness) {
		return Mesh{}, ErrNonFinite
	}
	if radialResolution < 3 || tubularResolution < 3 ||
		int64(radialResolution)*int64(tubularResolution)*2 > MaxMeshTriangles ||
		int64(radialResolution)*int64(tubularResolution) > MaxMeshVertices {
		return Mesh{}, ErrInvalidConfig
	}
	minStep := effectiveMinBoxHalfExtent()
	limit := effectiveLocalHugeCoord()
	if radius <= 0 || thickness <= 0 || float64(radius)+float64(thickness) > limit ||
		float64(thickness)/float64(radialResolution) < minStep ||
		float64(radius)/float64(tubularResolution) < minStep {
		return Mesh{}, ErrInvalidGeometry
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := meshPool.alloc()
	if !backendMeshBuildTorusAt(int32(idx0), int32(radialResolution), int32(tubularResolution), radius, thickness) {
		meshPool.abort(idx0)
		return Mesh{}, ErrInvalidGeometry
	}
	return Mesh{index1: idx0 + 1, generation: gen}, nil
}

func validateBoxMeshParams(center, extent Vec3) error {
	if !isFiniteVec3(center) || !isFiniteVec3(extent) {
		return ErrNonFinite
	}
	minHalf := effectiveMinBoxHalfExtent()
	limit := effectiveLocalHugeCoord()
	if float64(extent.X) < minHalf || float64(extent.Y) < minHalf || float64(extent.Z) < minHalf {
		return ErrInvalidGeometry
	}
	if math.Abs(float64(center.X))+float64(extent.X) > limit ||
		math.Abs(float64(center.Y))+float64(extent.Y) > limit ||
		math.Abs(float64(center.Z))+float64(extent.Z) > limit {
		return ErrInvalidGeometry
	}
	return nil
}

// NewBoxMesh creates an outward-facing 12-triangle box Mesh (mirrors b3CreateBoxMesh).
func NewBoxMesh(center, extent Vec3, identifyEdges bool) (Mesh, error) {
	if err := validateBoxMeshParams(center, extent); err != nil {
		return Mesh{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := meshPool.alloc()
	if !backendMeshBuildBoxAt(int32(idx0), center, extent, identifyEdges) {
		meshPool.abort(idx0)
		return Mesh{}, ErrInvalidGeometry
	}
	return Mesh{index1: idx0 + 1, generation: gen}, nil
}

// NewHollowBoxMesh creates an inward-facing 12-triangle room/enclosure Mesh (mirrors b3CreateHollowBoxMesh).
func NewHollowBoxMesh(center, extent Vec3) (Mesh, error) {
	if err := validateBoxMeshParams(center, extent); err != nil {
		return Mesh{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := meshPool.alloc()
	if !backendMeshBuildHollowBoxAt(int32(idx0), center, extent) {
		meshPool.abort(idx0)
		return Mesh{}, ErrInvalidGeometry
	}
	return Mesh{index1: idx0 + 1, generation: gen}, nil
}

// NewPlatformMesh creates a 12-triangle truncated-pyramid platform Mesh (mirrors b3CreatePlatformMesh).
func NewPlatformMesh(center Vec3, height, topWidth, bottomWidth float32) (Mesh, error) {
	if !isFiniteVec3(center) || !isFinite32(height) || !isFinite32(topWidth) || !isFinite32(bottomWidth) {
		return Mesh{}, ErrNonFinite
	}
	minDim := 2.0 * effectiveMinBoxHalfExtent()
	limit := effectiveLocalHugeCoord()
	if float64(height) < minDim || float64(topWidth) < minDim || float64(bottomWidth) < minDim {
		return Mesh{}, ErrInvalidGeometry
	}
	halfW := 0.5 * math.Max(float64(topWidth), float64(bottomWidth))
	if math.Abs(float64(center.X))+halfW > limit ||
		math.Abs(float64(center.Y))+0.5*float64(height) > limit ||
		math.Abs(float64(center.Z))+halfW > limit {
		return Mesh{}, ErrInvalidGeometry
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := meshPool.alloc()
	if !backendMeshBuildPlatformAt(int32(idx0), center, height, topWidth, bottomWidth) {
		meshPool.abort(idx0)
		return Mesh{}, ErrInvalidGeometry
	}
	return Mesh{index1: idx0 + 1, generation: gen}, nil
}

// ---------------------------------------------------------------------------
// Raw HeightField Geometry, QueryAABB, Procedural & File Helpers (box3d/collision.h)
// ---------------------------------------------------------------------------

// HeightFieldSnapshot holds an immutable copy of all compressed heights, material indices, edge flags, and metadata of a HeightField.
type HeightFieldSnapshot struct {
	AABB              AABB
	MinHeight         float32
	MaxHeight         float32
	HeightScale       float32
	Scale             Vec3
	ColumnCount       int
	RowCount          int
	Clockwise         bool
	CompressedHeights []uint16
	MaterialIndices   []uint8
	EdgeFlags         []uint8
}

// Snapshot returns a complete immutable copy of hf's compressed samples, cell materials, triangle flags, and bounds.
func (hf HeightField) Snapshot() (HeightFieldSnapshot, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !heightFieldPool.isUserValid(hf.index1, hf.generation) {
		return HeightFieldSnapshot{}, ErrInvalidHeightField
	}
	snap, ok := backendHeightFieldSnapshot(int32(hf.index1 - 1))
	if !ok {
		return HeightFieldSnapshot{}, ErrInvalidHeightField
	}
	return snap, nil
}

// AABB returns the local-space axis-aligned bounding box of hf.
func (hf HeightField) AABB() (AABB, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return AABB{}, err
	}
	return snap.AABB, nil
}

// MinHeight returns the minimum quantized local Y height of hf.
func (hf HeightField) MinHeight() (float32, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.MinHeight, nil
}

// MaxHeight returns the maximum quantized local Y height of hf.
func (hf HeightField) MaxHeight() (float32, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.MaxHeight, nil
}

// HeightScale returns the uint16 quantization step of hf.
func (hf HeightField) HeightScale() (float32, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return 0, err
	}
	return snap.HeightScale, nil
}

// Scale returns the 3D cell/height scale of hf.
func (hf HeightField) Scale() (Vec3, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return Vec3{}, err
	}
	return snap.Scale, nil
}

// Clockwise reports whether hf uses clockwise triangle winding.
func (hf HeightField) Clockwise() (bool, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return false, err
	}
	return snap.Clockwise, nil
}

// CompressedHeights returns a copy of hf's quantized uint16 height samples (b3GetHeightFieldCompressedHeights).
func (hf HeightField) CompressedHeights() ([]uint16, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.CompressedHeights, nil
}

// MaterialIndices returns a copy of hf's per-cell material indices (b3GetHeightFieldMaterialIndices).
func (hf HeightField) MaterialIndices() ([]uint8, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.MaterialIndices, nil
}

// EdgeFlags returns a copy of hf's per-triangle edge concavity flags (b3GetHeightFieldFlags).
func (hf HeightField) EdgeFlags() ([]uint8, error) {
	snap, err := hf.Snapshot()
	if err != nil {
		return nil, err
	}
	return snap.EdgeFlags, nil
}

// HeightFieldSnapshot returns a complete snapshot of s's height-field data when s.Type() == HeightFieldShape (mirrors b3Shape_GetHeightField).
func (s Shape) HeightFieldSnapshot() (HeightFieldSnapshot, error) {
	if !s.checkWorldLive() {
		return HeightFieldSnapshot{}, ErrInvalidShape
	}
	snap, st := backendShapeHeightFieldSnapshot(s.packed())
	switch st {
	case 0:
		return snap, nil
	case 6:
		return HeightFieldSnapshot{}, ErrShapeTypeMismatch
	default:
		return HeightFieldSnapshot{}, ErrInvalidShape
	}
}

// QueryAABB invokes fn for each non-hole triangle in hf overlapping local-space bounds (mirrors b3QueryHeightField).
func (hf HeightField) QueryAABB(bounds AABB, fn MeshQueryFcn) error {
	if fn == nil {
		return ErrInvalidConfig
	}
	if err := validateLocalQueryAABB(bounds); err != nil {
		return err
	}
	assetMu.Lock()
	if !heightFieldPool.retainForShape(hf.index1, hf.generation) {
		assetMu.Unlock()
		return ErrInvalidHeightField
	}
	idx0 := hf.index1 - 1
	assetMu.Unlock()
	defer func() {
		assetMu.Lock()
		heightFieldPool.releaseShapeRef(idx0)
		assetMu.Unlock()
	}()

	cs := allocCallSlot(fn)
	defer freeCallSlot(cs)
	if !backendHeightFieldQueryAABB(int32(idx0), bounds, cs) {
		return ErrInvalidHeightField
	}
	return nil
}

// AppendQueryAABB appends all non-hole triangles in hf overlapping bounds to dst.
func (hf HeightField) AppendQueryAABB(dst []MeshQueryHit, bounds AABB) ([]MeshQueryHit, error) {
	out := dst
	err := hf.QueryAABB(bounds, func(a, b, c Vec3, triangleIndex int) bool {
		out = append(out, MeshQueryHit{A: a, B: b, C: c, TriangleIndex: triangleIndex})
		return true
	})
	if err != nil {
		return dst, err
	}
	return out, nil
}

func validateProceduralHFParams(rowCount, columnCount int, scale Vec3) error {
	if !isFiniteVec3(scale) {
		return ErrNonFinite
	}
	if rowCount < 2 || columnCount < 2 || rowCount > MaxHeightFieldDim || columnCount > MaxHeightFieldDim {
		return ErrInvalidConfig
	}
	minCell := effectiveMinHeightFieldCellScale()
	minY := effectiveMinSphereRadius()
	limit := effectiveLocalHugeCoord()
	if float64(scale.X) < minCell || float64(scale.Y) < minY || float64(scale.Z) < minCell {
		return ErrInvalidGeometry
	}
	// b3CreateGrid and b3CreateWave use globalMinimumHeight = -256 and globalMaximumHeight = +256.
	if float64(scale.X)*float64(columnCount-1) > limit ||
		float64(scale.Z)*float64(rowCount-1) > limit ||
		float64(scale.Y)*256.0 > limit {
		return ErrInvalidGeometry
	}
	return nil
}

// NewGridHeightField creates a flat grid HeightField with rowCount (Z) by columnCount (X) samples and optional periodic holes (mirrors b3CreateGrid).
func NewGridHeightField(rowCount, columnCount int, scale Vec3, makeHoles bool) (HeightField, error) {
	if err := validateProceduralHFParams(rowCount, columnCount, scale); err != nil {
		return HeightField{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := heightFieldPool.alloc()
	if !backendHeightFieldBuildGridAt(int32(idx0), int32(rowCount), int32(columnCount), scale, makeHoles) {
		heightFieldPool.abort(idx0)
		return HeightField{}, ErrInvalidGeometry
	}
	return HeightField{index1: idx0 + 1, generation: gen}, nil
}

// NewWaveHeightField creates a sinusoidal wave HeightField with rowCount (Z) by columnCount (X) samples (mirrors b3CreateWave).
func NewWaveHeightField(rowCount, columnCount int, scale Vec3, rowFrequency, columnFrequency float32, makeHoles bool) (HeightField, error) {
	if !isFinite32(rowFrequency) || !isFinite32(columnFrequency) {
		return HeightField{}, ErrNonFinite
	}
	if err := validateProceduralHFParams(rowCount, columnCount, scale); err != nil {
		return HeightField{}, err
	}
	if math.Abs(float64(rowFrequency)*float64(rowCount)) > 1.0e6 ||
		math.Abs(float64(columnFrequency)*float64(columnCount)) > 1.0e6 {
		return HeightField{}, ErrInvalidConfig
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := heightFieldPool.alloc()
	if !backendHeightFieldBuildWaveAt(int32(idx0), int32(rowCount), int32(columnCount), scale, rowFrequency, columnFrequency, makeHoles) {
		heightFieldPool.abort(idx0)
		return HeightField{}, ErrInvalidGeometry
	}
	return HeightField{index1: idx0 + 1, generation: gen}, nil
}

// DumpHeightData writes def to filePath in Box3D's plain-text height-field dump format (mirrors b3DumpHeightData,
// safely defaulting nil MaterialIndices to 0 and validating def before writing).
func DumpHeightData(def HeightFieldDef, filePath string) error {
	minH, maxH, err := validateHeightFieldDef(def)
	if err != nil {
		return err
	}
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	bw := bufio.NewWriter(f)
	cw := 0
	if def.ClockwiseWinding {
		cw = 1
	}
	if _, err := fmt.Fprintf(bw, "%d %d\n%.9f %.9f %.9f\n%.9f %.9f\n%d\n",
		def.CountX, def.CountZ,
		def.Scale.X, def.Scale.Y, def.Scale.Z,
		minH, maxH,
		cw,
	); err != nil {
		_ = f.Close()
		return err
	}
	for _, h := range def.Heights {
		if _, err := fmt.Fprintf(bw, "%.9f\n", h); err != nil {
			_ = f.Close()
			return err
		}
	}
	cells := (def.CountX - 1) * (def.CountZ - 1)
	for i := 0; i < cells; i++ {
		var mat uint8
		if i < len(def.MaterialIndices) {
			mat = def.MaterialIndices[i]
		}
		if _, err := fmt.Fprintf(bw, "%d\n", mat); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err := bw.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// LoadHeightFieldFromFile loads a HeightField written by DumpHeightData / b3DumpHeightData with full bounds validation (mirrors b3LoadHeightField).
func LoadHeightFieldFromFile(filePath string) (HeightField, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return HeightField{}, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Split(bufio.ScanWords)

	nextInt := func() (int, error) {
		if !sc.Scan() {
			if err := sc.Err(); err != nil {
				return 0, err
			}
			return 0, ErrInvalidGeometry
		}
		v, err := strconv.Atoi(sc.Text())
		if err != nil {
			return 0, ErrInvalidGeometry
		}
		return v, nil
	}
	nextF32 := func() (float32, error) {
		if !sc.Scan() {
			if err := sc.Err(); err != nil {
				return 0, err
			}
			return 0, ErrInvalidGeometry
		}
		v, err := strconv.ParseFloat(sc.Text(), 32)
		if err != nil {
			return 0, ErrInvalidGeometry
		}
		return float32(v), nil
	}

	countX, err := nextInt()
	if err != nil {
		return HeightField{}, err
	}
	countZ, err := nextInt()
	if err != nil {
		return HeightField{}, err
	}
	if countX < 2 || countZ < 2 || countX > MaxHeightFieldDim || countZ > MaxHeightFieldDim {
		return HeightField{}, ErrInvalidGeometry
	}

	sx, err := nextF32()
	if err != nil {
		return HeightField{}, err
	}
	sy, err := nextF32()
	if err != nil {
		return HeightField{}, err
	}
	sz, err := nextF32()
	if err != nil {
		return HeightField{}, err
	}
	minH, err := nextF32()
	if err != nil {
		return HeightField{}, err
	}
	maxH, err := nextF32()
	if err != nil {
		return HeightField{}, err
	}
	cw, err := nextInt()
	if err != nil {
		return HeightField{}, err
	}

	heightCount := countX * countZ
	heights := make([]float32, heightCount)
	for i := 0; i < heightCount; i++ {
		h, err := nextF32()
		if err != nil {
			return HeightField{}, err
		}
		heights[i] = h
	}

	cellCount := (countX - 1) * (countZ - 1)
	mats := make([]uint8, cellCount)
	for i := 0; i < cellCount; i++ {
		m, err := nextInt()
		if err != nil {
			return HeightField{}, err
		}
		if m < 0 || m > 255 {
			return HeightField{}, ErrInvalidGeometry
		}
		mats[i] = uint8(m)
	}

	def := DefaultHeightFieldDef()
	def.CountX = countX
	def.CountZ = countZ
	def.Scale = Vec3{X: sx, Y: sy, Z: sz}
	def.MinHeight = minH
	def.MaxHeight = maxH
	def.AutoBounds = false
	def.ClockwiseWinding = cw != 0
	def.Heights = heights
	def.MaterialIndices = mats
	return NewHeightField(def)
}

// ---------------------------------------------------------------------------
// Compound Shapes & Asset Serialization (box3d/collision.h & box3d/box3d.h)
// ---------------------------------------------------------------------------

// MaxCompoundChildren is Box3D's strict upper limit on total children in a Compound (< 65536).
const MaxCompoundChildren = 65535

// MaxMeshMaterials is the largest material slot count of a Mesh: MeshDef.MaterialIndices holds one uint8 slot
// index per triangle, and a mesh has as many slots as its largest index plus one.
const MaxMeshMaterials = 256

// MaxCompoundMaterials is the largest number of distinct surface materials in one Compound, which stores
// material indices as uint16. NewCompound checks the worst case, in which no two children share a material.
const MaxCompoundMaterials = 65535

// CompoundCapsuleDef defines a capsule child in a CompoundDef (mirrors b3CompoundCapsuleDef).
type CompoundCapsuleDef struct {
	Capsule  Capsule
	Material SurfaceMaterial
}

// CompoundSphereDef defines a sphere child in a CompoundDef (mirrors b3CompoundSphereDef).
type CompoundSphereDef struct {
	Sphere   Sphere
	Material SurfaceMaterial
}

// CompoundHullDef defines a convex hull child instance in a CompoundDef (mirrors b3CompoundHullDef).
type CompoundHullDef struct {
	Hull      Hull
	Transform LocalTransform
	Material  SurfaceMaterial
}

// CompoundMeshDef defines a scaled triangle mesh child instance in a CompoundDef (mirrors b3CompoundMeshDef).
// len(Materials) must equal Mesh.MaterialCount(), which is at most MaxMeshMaterials (Materials may be omitted
// when Mesh.MaterialCount() == 1).
type CompoundMeshDef struct {
	Mesh      Mesh
	Transform LocalTransform
	Scale     Vec3
	Materials []SurfaceMaterial
}

// DefaultCompoundMeshDef returns a CompoundMeshDef with identity transform, unit scale, and DefaultSurfaceMaterial()
// slots sized for mesh.
func DefaultCompoundMeshDef(mesh Mesh) CompoundMeshDef {
	matCount := 1
	if mc, err := mesh.MaterialCount(); err == nil && mc >= 1 && mc <= MaxMeshMaterials {
		matCount = mc
	}
	mats := make([]SurfaceMaterial, matCount)
	for i := range mats {
		mats[i] = DefaultSurfaceMaterial()
	}
	return CompoundMeshDef{
		Mesh:      mesh,
		Transform: IdentityLocalTransform(),
		Scale:     Vec3{X: 1, Y: 1, Z: 1},
		Materials: mats,
	}
}

// CompoundDef configures a reusable static Compound asset containing up to 65,535 child capsules, hulls, meshes, and spheres
// indexed by an embedded immutable BVH (mirrors b3CompoundDef).
type CompoundDef struct {
	Capsules []CompoundCapsuleDef
	Hulls    []CompoundHullDef
	Meshes   []CompoundMeshDef
	Spheres  []CompoundSphereDef
}

// CompoundCapsule describes a capsule child stored inside a Compound (mirrors b3CompoundCapsule).
type CompoundCapsule struct {
	Capsule       Capsule
	MaterialIndex int
}

// CompoundSphere describes a sphere child stored inside a Compound (mirrors b3CompoundSphere).
type CompoundSphere struct {
	Sphere        Sphere
	MaterialIndex int
}

// CompoundHull describes a shared hull instance stored inside a Compound (mirrors b3CompoundHull).
type CompoundHull struct {
	Hull          HullSnapshot
	Transform     LocalTransform
	MaterialIndex int
}

// CompoundMesh describes a shared scaled mesh instance stored inside a Compound (mirrors b3CompoundMesh).
// MaterialIndices has one entry per mesh material slot: MaterialIndices[Mesh.MaterialIndices[triangle]] is the
// index of that triangle's material in Compound.Materials().
type CompoundMesh struct {
	Mesh            MeshSnapshot
	Transform       LocalTransform
	Scale           Vec3
	MaterialIndices []int
}

// CompoundChild is a tagged union view of any child shape in a Compound at [0, ChildCount) (mirrors b3ChildShape).
// Compound child ordering follows Box3D's contiguous layout: Capsules, then Hulls, then Meshes, then Spheres.
// MaterialIndices holds one index into Compound.Materials() for a capsule, hull, or sphere child, and one per
// mesh material slot for a mesh child.
type CompoundChild struct {
	Type            ShapeType
	Transform       LocalTransform
	MaterialIndices []int
	Capsule         Capsule
	Sphere          Sphere
	Hull            *HullSnapshot
	Mesh            *MeshSnapshot
}

// CompoundQueryFcn visits compound child indices overlapping an AABB in Compound.QueryAABB (mirrors b3CompoundQueryFcn).
// Return true to continue the query or false to stop early.
type CompoundQueryFcn func(childIndex int) bool

type rawCompoundHullItem struct {
	hullSlot int32
	xf       LocalTransform
	mat      SurfaceMaterial
}

type rawCompoundMeshItem struct {
	meshSlot int32
	xf       LocalTransform
	scale    Vec3
	mats     []SurfaceMaterial
}

type compoundStats struct {
	capsuleCount    int32
	hullCount       int32
	meshCount       int32
	sphereCount     int32
	sharedHullCount int32
	sharedMeshCount int32
	materialCount   int32
	byteCount       int32
}

func validateLocalTransform(xf LocalTransform) (LocalTransform, error) {
	if !isFiniteVec3(xf.P) || !isFinite32(xf.Q.X) || !isFinite32(xf.Q.Y) || !isFinite32(xf.Q.Z) || !isFinite32(xf.Q.W) {
		return LocalTransform{}, ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(xf.P.X)) > limit || math.Abs(float64(xf.P.Y)) > limit || math.Abs(float64(xf.P.Z)) > limit {
		return LocalTransform{}, ErrInvalidGeometry
	}
	if xf.Q.X == 0 && xf.Q.Y == 0 && xf.Q.Z == 0 && xf.Q.W == 0 {
		xf.Q = IdentityQuat()
	} else if err := isValidQuat(xf.Q); err != nil {
		return LocalTransform{}, err
	}
	return xf, nil
}

// NewCompound builds an immutable, deduplicated static Compound collision asset from def (mirrors b3CreateCompound).
// All child hulls, meshes, and materials are deep-cloned into the compound blob so source Hull/Mesh handles may be
// destroyed afterward.
func NewCompound(def CompoundDef) (Compound, error) {
	total := len(def.Capsules) + len(def.Hulls) + len(def.Meshes) + len(def.Spheres)
	if total <= 0 || total > MaxCompoundChildren {
		return Compound{}, ErrInvalidConfig
	}

	for _, c := range def.Capsules {
		if err := validateCapsule(c.Capsule); err != nil {
			return Compound{}, err
		}
		if err := validateSurfaceMaterial(c.Material); err != nil {
			return Compound{}, err
		}
	}
	for _, s := range def.Spheres {
		if err := validateSphere(s.Sphere); err != nil {
			return Compound{}, err
		}
		if err := validateSurfaceMaterial(s.Material); err != nil {
			return Compound{}, err
		}
	}

	rawHulls := make([]rawCompoundHullItem, len(def.Hulls))
	for i, h := range def.Hulls {
		xf, err := validateLocalTransform(h.Transform)
		if err != nil {
			return Compound{}, err
		}
		if err := validateSurfaceMaterial(h.Material); err != nil {
			return Compound{}, err
		}
		rawHulls[i] = rawCompoundHullItem{
			xf:  xf,
			mat: h.Material,
		}
	}

	rawMeshes := make([]rawCompoundMeshItem, len(def.Meshes))
	materialSlots := len(def.Capsules) + len(def.Hulls) + len(def.Spheres)
	for i, m := range def.Meshes {
		xf, err := validateLocalTransform(m.Transform)
		if err != nil {
			return Compound{}, err
		}
		if err := validateMeshScale(m.Scale); err != nil {
			return Compound{}, err
		}
		if len(m.Materials) > MaxMeshMaterials {
			return Compound{}, ErrInvalidConfig
		}
		for _, mat := range m.Materials {
			if err := validateSurfaceMaterial(mat); err != nil {
				return Compound{}, err
			}
		}
		// A mesh child without Materials uses one default material.
		materialSlots += max(len(m.Materials), 1)
		rawMeshes[i] = rawCompoundMeshItem{
			xf:    xf,
			scale: m.Scale,
			mats:  append([]SurfaceMaterial(nil), m.Materials...),
		}
	}
	if materialSlots > MaxCompoundMaterials {
		return Compound{}, ErrInvalidConfig
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	for i, h := range def.Hulls {
		if !hullPool.isUserValid(h.Hull.index1, h.Hull.generation) {
			return Compound{}, ErrInvalidHull
		}
		rawHulls[i].hullSlot = int32(h.Hull.index1 - 1)
	}
	for i, m := range def.Meshes {
		if !meshPool.isUserValid(m.Mesh.index1, m.Mesh.generation) {
			return Compound{}, ErrInvalidMesh
		}
		rawMeshes[i].meshSlot = int32(m.Mesh.index1 - 1)
	}

	idx0, gen := compoundPool.alloc()
	st := backendCompoundBuildAt(int32(idx0), def.Capsules, rawHulls, rawMeshes, def.Spheres)
	switch st {
	case 0:
		return Compound{index1: idx0 + 1, generation: gen}, nil
	case 4:
		compoundPool.abort(idx0)
		return Compound{}, ErrInvalidConfig
	default:
		compoundPool.abort(idx0)
		return Compound{}, ErrInvalidGeometry
	}
}

// LoadCompoundFromBytes reconstructs a Compound asset from a serialized byte slice produced by Compound.Bytes
// (mirrors b3ValidateCompound with deeper header/offset/version/tree bounds validation). The baked compound
// format is tied to the Box3D version that wrote it, so bytes saved by another Box3D version are rejected with
// ErrInvalidGeometry.
func LoadCompoundFromBytes(data []byte) (Compound, error) {
	if len(data) == 0 {
		return Compound{}, ErrInvalidGeometry
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	idx0, gen := compoundPool.alloc()
	if !backendCompoundLoadBytesAt(int32(idx0), data) {
		compoundPool.abort(idx0)
		return Compound{}, ErrInvalidGeometry
	}
	return Compound{index1: idx0 + 1, generation: gen}, nil
}

// IsValid reports whether c refers to a live Compound asset handle.
func (c Compound) IsValid() bool {
	if c.index1 == 0 {
		return false
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	return compoundPool.isUserValid(c.index1, c.generation)
}

// Destroy invalidates c and releases its native memory once no live Shape references it (mirrors b3DestroyCompound).
func (c Compound) Destroy() error {
	if c.index1 == 0 {
		return ErrInvalidCompound
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.releaseUser(c.index1, c.generation) {
		return ErrInvalidCompound
	}
	return nil
}

func (c Compound) stats() (compoundStats, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return compoundStats{}, ErrInvalidCompound
	}
	st, ok := backendCompoundGetStats(int32(c.index1 - 1))
	if !ok {
		return compoundStats{}, ErrInvalidCompound
	}
	return st, nil
}

// Bytes returns a serialized byte snapshot of c suitable for disk/network storage and LoadCompoundFromBytes.
// A baked b3CompoundData is one relocatable blob that holds offsets instead of pointers, so the snapshot is a
// plain copy of it.
func (c Compound) Bytes() ([]byte, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return nil, ErrInvalidCompound
	}
	b, ok := backendCompoundBytes(int32(c.index1 - 1))
	if !ok {
		return nil, ErrInvalidCompound
	}
	return b, nil
}

// ByteCount returns the total serialized byte size of c.
func (c Compound) ByteCount() (int, error) {
	st, err := c.stats()
	if err != nil {
		return 0, err
	}
	return int(st.byteCount), nil
}

// Bounds returns the local-space axis-aligned bounding box enclosing every child of c (b3CompoundData::bounds).
func (c Compound) Bounds() (AABB, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return AABB{}, ErrInvalidCompound
	}
	b, _, ok := backendCompoundGetBounds(int32(c.index1 - 1))
	if !ok {
		return AABB{}, ErrInvalidCompound
	}
	return b, nil
}

// TreeHeight returns the height of c's embedded child BVH (b3CompoundData::treeHeight).
func (c Compound) TreeHeight() (int, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return 0, ErrInvalidCompound
	}
	_, height, ok := backendCompoundGetBounds(int32(c.index1 - 1))
	if !ok {
		return 0, ErrInvalidCompound
	}
	return int(height), nil
}

// ChildCount returns the total number of child shapes in c (Capsules + Hulls + Meshes + Spheres; mirrors b3GetCompoundChildCount).
func (c Compound) ChildCount() (int, error) {
	st, err := c.stats()
	if err != nil {
		return 0, err
	}
	return int(st.capsuleCount + st.hullCount + st.meshCount + st.sphereCount), nil
}

// CapsuleCount returns the number of capsule children in c.
func (c Compound) CapsuleCount() (int, error) {
	st, err := c.stats()
	if err != nil {
		return 0, err
	}
	return int(st.capsuleCount), nil
}

// HullCount returns the number of hull child instances in c.
func (c Compound) HullCount() (int, error) {
	st, err := c.stats()
	if err != nil {
		return 0, err
	}
	return int(st.hullCount), nil
}

// MeshCount returns the number of mesh child instances in c.
func (c Compound) MeshCount() (int, error) {
	st, err := c.stats()
	if err != nil {
		return 0, err
	}
	return int(st.meshCount), nil
}

// SphereCount returns the number of sphere children in c.
func (c Compound) SphereCount() (int, error) {
	st, err := c.stats()
	if err != nil {
		return 0, err
	}
	return int(st.sphereCount), nil
}

// SharedHullCount returns the number of deduplicated unique hulls stored in c.
func (c Compound) SharedHullCount() (int, error) {
	st, err := c.stats()
	if err != nil {
		return 0, err
	}
	return int(st.sharedHullCount), nil
}

// SharedMeshCount returns the number of deduplicated unique meshes stored in c.
func (c Compound) SharedMeshCount() (int, error) {
	st, err := c.stats()
	if err != nil {
		return 0, err
	}
	return int(st.sharedMeshCount), nil
}

// Materials returns a copy of c's deduplicated surface material table (mirrors b3GetCompoundMaterials).
func (c Compound) Materials() ([]SurfaceMaterial, error) {
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return nil, ErrInvalidCompound
	}
	mats, ok := backendCompoundMaterials(int32(c.index1 - 1))
	if !ok {
		return nil, ErrInvalidCompound
	}
	return mats, nil
}

// Capsule returns the index-th capsule child in [0, CapsuleCount) (mirrors b3GetCompoundCapsule).
func (c Compound) Capsule(index int) (CompoundCapsule, error) {
	if index < 0 {
		return CompoundCapsule{}, ErrInvalidConfig
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return CompoundCapsule{}, ErrInvalidCompound
	}
	out, ok := backendCompoundGetCapsule(int32(c.index1-1), int32(index))
	if !ok {
		return CompoundCapsule{}, ErrInvalidConfig
	}
	return out, nil
}

// Sphere returns the index-th sphere child in [0, SphereCount) (mirrors b3GetCompoundSphere).
func (c Compound) Sphere(index int) (CompoundSphere, error) {
	if index < 0 {
		return CompoundSphere{}, ErrInvalidConfig
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return CompoundSphere{}, ErrInvalidCompound
	}
	out, ok := backendCompoundGetSphere(int32(c.index1-1), int32(index))
	if !ok {
		return CompoundSphere{}, ErrInvalidConfig
	}
	return out, nil
}

// Hull returns the index-th hull child instance in [0, HullCount) (mirrors b3GetCompoundHull).
func (c Compound) Hull(index int) (CompoundHull, error) {
	if index < 0 {
		return CompoundHull{}, ErrInvalidConfig
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return CompoundHull{}, ErrInvalidCompound
	}
	out, ok := backendCompoundGetHull(int32(c.index1-1), int32(index))
	if !ok {
		return CompoundHull{}, ErrInvalidConfig
	}
	return out, nil
}

// Mesh returns the index-th mesh child instance in [0, MeshCount) (mirrors b3GetCompoundMesh).
func (c Compound) Mesh(index int) (CompoundMesh, error) {
	if index < 0 {
		return CompoundMesh{}, ErrInvalidConfig
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return CompoundMesh{}, ErrInvalidCompound
	}
	out, ok := backendCompoundGetMesh(int32(c.index1-1), int32(index))
	if !ok {
		return CompoundMesh{}, ErrInvalidConfig
	}
	return out, nil
}

// Child returns the child shape at combined childIndex in [0, ChildCount) (mirrors b3GetCompoundChild).
func (c Compound) Child(childIndex int) (CompoundChild, error) {
	if childIndex < 0 {
		return CompoundChild{}, ErrInvalidConfig
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(c.index1, c.generation) {
		return CompoundChild{}, ErrInvalidCompound
	}
	slot := int32(c.index1 - 1)
	st, ok := backendCompoundGetStats(slot)
	if !ok {
		return CompoundChild{}, ErrInvalidCompound
	}
	idx := int32(childIndex)
	if idx < st.capsuleCount {
		cc, ok := backendCompoundGetCapsule(slot, idx)
		if !ok {
			return CompoundChild{}, ErrInvalidConfig
		}
		return CompoundChild{
			Type:            CapsuleShape,
			Transform:       IdentityLocalTransform(),
			MaterialIndices: []int{cc.MaterialIndex},
			Capsule:         cc.Capsule,
		}, nil
	}
	idx -= st.capsuleCount
	if idx < st.hullCount {
		ch, ok := backendCompoundGetHull(slot, idx)
		if !ok {
			return CompoundChild{}, ErrInvalidConfig
		}
		snap := ch.Hull
		return CompoundChild{
			Type:            HullShape,
			Transform:       ch.Transform,
			MaterialIndices: []int{ch.MaterialIndex},
			Hull:            &snap,
		}, nil
	}
	idx -= st.hullCount
	if idx < st.meshCount {
		cm, ok := backendCompoundGetMesh(slot, idx)
		if !ok {
			return CompoundChild{}, ErrInvalidConfig
		}
		snap := cm.Mesh
		return CompoundChild{
			Type:            MeshShape,
			Transform:       cm.Transform,
			MaterialIndices: cm.MaterialIndices,
			Mesh:            &snap,
		}, nil
	}
	idx -= st.meshCount
	if idx < st.sphereCount {
		cs, ok := backendCompoundGetSphere(slot, idx)
		if !ok {
			return CompoundChild{}, ErrInvalidConfig
		}
		return CompoundChild{
			Type:            SphereShape,
			Transform:       IdentityLocalTransform(),
			MaterialIndices: []int{cs.MaterialIndex},
			Sphere:          cs.Sphere,
		}, nil
	}
	return CompoundChild{}, ErrInvalidConfig
}

// QueryAABB invokes fn for each child index in c whose local bounding box overlaps bounds (mirrors b3QueryCompound).
func (c Compound) QueryAABB(bounds AABB, fn CompoundQueryFcn) error {
	if fn == nil {
		return ErrInvalidConfig
	}
	if err := validateLocalQueryAABB(bounds); err != nil {
		return err
	}
	assetMu.Lock()
	if !compoundPool.retainForShape(c.index1, c.generation) {
		assetMu.Unlock()
		return ErrInvalidCompound
	}
	idx0 := c.index1 - 1
	assetMu.Unlock()
	defer func() {
		assetMu.Lock()
		compoundPool.releaseShapeRef(idx0)
		assetMu.Unlock()
	}()

	cs := allocCallSlot(fn)
	defer freeCallSlot(cs)
	if !backendCompoundQueryAABB(int32(idx0), bounds, cs) {
		return ErrInvalidCompound
	}
	return nil
}

// AppendQueryAABB appends all child indices in c overlapping bounds to dst.
func (c Compound) AppendQueryAABB(dst []int, bounds AABB) ([]int, error) {
	out := dst
	err := c.QueryAABB(bounds, func(childIndex int) bool {
		out = append(out, childIndex)
		return true
	})
	if err != nil {
		return dst, err
	}
	return out, nil
}

// CreateBakedCompoundShape attaches compound to a StaticBody b (mirrors b3CreateBakedCompoundShape).
// Baked compound shapes cannot be sensors (def.IsSensor == true returns ErrInvalidConfig) and require a
// StaticBody (DynamicBody or KinematicBody returns ErrStaticBodyRequired).
func (b Body) CreateBakedCompoundShape(def ShapeDef, compound Compound) (Shape, error) {
	if !b.checkWorldLive() {
		return Shape{}, ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return Shape{}, ErrWorldLocked
	}
	if err := validateShapeDef(def); err != nil {
		return Shape{}, err
	}
	if def.IsSensor {
		return Shape{}, ErrInvalidConfig
	}

	assetMu.Lock()
	defer assetMu.Unlock()

	if !compoundPool.isUserValid(compound.index1, compound.generation) {
		return Shape{}, ErrInvalidCompound
	}
	bodyPacked := b.packed()
	idx0 := compound.index1 - 1
	packed, status := backendCreateCompoundShape(bodyPacked, def, int32(idx0))
	switch status {
	case 0:
		compoundPool.retainForShape(compound.index1, compound.generation)
		recordShapeAssetRefLocked(b.world0, packed, bodyPacked, assetCompound, idx0)
		if def.UserData != nil {
			setShapeUserData(b.world0, packed, def.UserData)
		}
		applyShapeDefName(packed, def.Name)
		return makeShape(packed, b.worldGen), nil
	case 3:
		return Shape{}, ErrStaticBodyRequired
	case 4:
		return Shape{}, ErrInvalidConfig
	case 2:
		return Shape{}, ErrInvalidGeometry
	default:
		return Shape{}, ErrInvalidBody
	}
}

// Compound returns a handle to the Compound asset that compound shape s was created from (mirrors
// b3Shape_GetCompound). It works even after the handle passed to CreateBakedCompoundShape was destroyed, because
// the shape keeps the asset alive. The returned handle is a new owning reference: call Destroy on it once when
// done. It returns ErrShapeTypeMismatch when s.Type() != CompoundShape.
func (s Shape) Compound() (Compound, error) {
	st, err := s.Type()
	if err != nil {
		return Compound{}, err
	}
	if st != CompoundShape {
		return Compound{}, ErrShapeTypeMismatch
	}
	packed := s.packed()

	assetMu.Lock()
	defer assetMu.Unlock()
	if int(s.world0) >= MaxWorlds {
		return Compound{}, ErrInvalidShape
	}
	ref, ok := worldAssetRefs[s.world0][packed]
	if !ok || ref.kind != assetCompound {
		return Compound{}, ErrInvalidShape
	}
	switch backendShapeCheckCompoundSlot(packed, int32(ref.slotIdx0)) {
	case 0:
	case 6:
		return Compound{}, ErrShapeTypeMismatch
	default:
		return Compound{}, ErrInvalidShape
	}
	gen, ok := compoundPool.retainUser(ref.slotIdx0)
	if !ok {
		return Compound{}, ErrInvalidShape
	}
	return Compound{index1: ref.slotIdx0 + 1, generation: gen}, nil
}

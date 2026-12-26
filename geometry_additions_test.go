package box3d_test

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func dot3(a, b box3d.Vec3) float32 {
	return float32(float64(a.X)*float64(b.X) + float64(a.Y)*float64(b.Y) + float64(a.Z)*float64(b.Z))
}

// checkEdgeCosines verifies that snap.EdgeCosines holds, for every full edge, the dot product of the
// two face normals the edge separates.
func checkEdgeCosines(t *testing.T, name string, snap box3d.HullSnapshot) {
	t.Helper()
	if len(snap.HalfEdges) == 0 || len(snap.HalfEdges)%2 != 0 {
		t.Fatalf("%s: unexpected half-edge count %d", name, len(snap.HalfEdges))
	}
	if len(snap.EdgeCosines) != len(snap.HalfEdges)/2 {
		t.Fatalf("%s: len(EdgeCosines) = %d, want %d", name, len(snap.EdgeCosines), len(snap.HalfEdges)/2)
	}
	for i, c := range snap.EdgeCosines {
		e1, e2 := snap.HalfEdges[2*i], snap.HalfEdges[2*i+1]
		want := dot3(snap.Planes[e1.Face].Normal, snap.Planes[e2.Face].Normal)
		if math.Abs(float64(c-want)) > 1e-5 {
			t.Fatalf("%s: EdgeCosines[%d] = %v, want %v (faces %d and %d)", name, i, c, want, e1.Face, e2.Face)
		}
	}
}

func TestHullEdgeCosinesAndComplexHull(t *testing.T) {
	// A box has 12 edges and every dihedral angle is a right angle.
	box, err := box3d.NewBoxHull(box3d.NewBox(1, 2, 3))
	if err != nil {
		t.Fatalf("NewBoxHull: %v", err)
	}
	defer box.Destroy()
	boxSnap, err := box.Snapshot()
	if err != nil {
		t.Fatalf("box.Snapshot: %v", err)
	}
	checkEdgeCosines(t, "box", boxSnap)
	if len(boxSnap.EdgeCosines) != 12 {
		t.Fatalf("box edge cosine count = %d, want 12", len(boxSnap.EdgeCosines))
	}
	for i, c := range boxSnap.EdgeCosines {
		if math.Abs(float64(c)) > 1e-6 {
			t.Fatalf("box EdgeCosines[%d] = %v, want 0", i, c)
		}
	}
	if cos, err := box.EdgeCosines(); err != nil || !slices.Equal(cos, boxSnap.EdgeCosines) {
		t.Fatalf("Hull.EdgeCosines = %v, %v, want the snapshot values", cos, err)
	}

	// A right-triangle prism: the two legs meet at 90 degrees (cosine 0), each leg meets the
	// hypotenuse face at 45 degrees (normals 135 degrees apart, cosine -sqrt(2)/2), and the two
	// caps meet all three side faces at 90 degrees.
	wedge, err := box3d.NewHull([]box3d.Vec3{
		{X: 0, Y: 0, Z: 0}, {X: 1, Y: 0, Z: 0}, {X: 0, Y: 1, Z: 0},
		{X: 0, Y: 0, Z: 1}, {X: 1, Y: 0, Z: 1}, {X: 0, Y: 1, Z: 1},
	}, 0)
	if err != nil {
		t.Fatalf("NewHull(wedge): %v", err)
	}
	defer wedge.Destroy()
	wedgeSnap, err := wedge.Snapshot()
	if err != nil {
		t.Fatalf("wedge.Snapshot: %v", err)
	}
	checkEdgeCosines(t, "wedge", wedgeSnap)
	if len(wedgeSnap.EdgeCosines) != 9 {
		t.Fatalf("wedge edge cosine count = %d, want 9", len(wedgeSnap.EdgeCosines))
	}
	var rightAngles, slanted int
	for i, c := range wedgeSnap.EdgeCosines {
		switch {
		case math.Abs(float64(c)) < 1e-5:
			rightAngles++
		case math.Abs(float64(c)+math.Sqrt2/2) < 1e-5:
			slanted++
		default:
			t.Fatalf("wedge EdgeCosines[%d] = %v, want 0 or -sqrt(2)/2", i, c)
		}
	}
	if rightAngles != 7 || slanted != 2 {
		t.Fatalf("wedge has %d right-angle and %d slanted edges, want 7 and 2", rightAngles, slanted)
	}

	// The complex hull is the hull of 32 fixed points on a sphere.
	for _, r := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		if _, err := box3d.NewComplexHull(r); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("NewComplexHull(%v) error = %v, want ErrNonFinite", r, err)
		}
	}
	for _, r := range []float32{0, -1, 1e-6, 1e9} {
		if _, err := box3d.NewComplexHull(r); !errors.Is(err, box3d.ErrInvalidGeometry) {
			t.Fatalf("NewComplexHull(%v) error = %v, want ErrInvalidGeometry", r, err)
		}
	}
	const radius = 1.5
	complexHull, err := box3d.NewComplexHull(radius)
	if err != nil {
		t.Fatalf("NewComplexHull: %v", err)
	}
	complexSnap, err := complexHull.Snapshot()
	if err != nil {
		t.Fatalf("complex.Snapshot: %v", err)
	}
	if n := len(complexSnap.Points); n < 16 || n > 32 {
		t.Fatalf("complex hull has %d vertices, want 16..32", n)
	}
	for i, p := range complexSnap.Points {
		if d := math.Sqrt(float64(dot3(p, p))); math.Abs(d-radius) > 1e-4 {
			t.Fatalf("complex hull point %d is %v from the origin, want %v", i, d, radius)
		}
	}
	checkEdgeCosines(t, "complex", complexSnap)
	for i, c := range complexSnap.EdgeCosines {
		// A convex hull never folds back on itself, and distinct faces are never coplanar.
		if c <= -1 || c >= 1 {
			t.Fatalf("complex EdgeCosines[%d] = %v, want a value strictly inside (-1, 1)", i, c)
		}
	}
	again, err := box3d.NewComplexHull(radius)
	if err != nil {
		t.Fatalf("NewComplexHull (second): %v", err)
	}
	againSnap, err := again.Snapshot()
	if err != nil || !slices.Equal(againSnap.Points, complexSnap.Points) {
		t.Fatalf("NewComplexHull is not deterministic (err=%v)", err)
	}
	_ = again.Destroy()

	// The edge cosines also come back from a hull shape and from a compound hull child.
	w := newZUpWorld(t, 1)
	bdef := box3d.DefaultBodyDef()
	body, err := w.CreateBody(bdef)
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	hullShape, err := body.CreateHullShape(box3d.DefaultShapeDef(), wedge)
	if err != nil {
		t.Fatalf("CreateHullShape: %v", err)
	}
	shapeSnap, err := hullShape.HullSnapshot()
	if err != nil {
		t.Fatalf("Shape.HullSnapshot: %v", err)
	}
	checkEdgeCosines(t, "hull shape", shapeSnap)
	if len(shapeSnap.EdgeCosines) != 9 {
		t.Fatalf("hull shape edge cosine count = %d, want 9", len(shapeSnap.EdgeCosines))
	}

	comp, err := box3d.NewCompound(box3d.CompoundDef{
		Hulls: []box3d.CompoundHullDef{{Hull: complexHull, Transform: box3d.IdentityLocalTransform(), Material: box3d.DefaultSurfaceMaterial()}},
	})
	if err != nil {
		t.Fatalf("NewCompound: %v", err)
	}
	defer comp.Destroy()
	child, err := comp.Hull(0)
	if err != nil {
		t.Fatalf("Compound.Hull(0): %v", err)
	}
	checkEdgeCosines(t, "compound hull child", child.Hull)
	if !slices.Equal(child.Hull.EdgeCosines, complexSnap.EdgeCosines) {
		t.Fatalf("compound hull child edge cosines differ from the source hull")
	}

	// A destroyed handle is rejected.
	if err := complexHull.Destroy(); err != nil {
		t.Fatalf("complexHull.Destroy: %v", err)
	}
	if _, err := complexHull.EdgeCosines(); !errors.Is(err, box3d.ErrInvalidHull) {
		t.Fatalf("EdgeCosines on a destroyed hull error = %v, want ErrInvalidHull", err)
	}
	if _, err := (box3d.Hull{}).EdgeCosines(); !errors.Is(err, box3d.ErrInvalidHull) {
		t.Fatalf("EdgeCosines on the zero hull error = %v, want ErrInvalidHull", err)
	}
}

func pt2(x, y float32, index int32) box3d.Point2D {
	return box3d.Point2D{P: box3d.Vec2{X: x, Y: y}, OriginalIndex: index}
}

// signedArea2D returns the shoelace area of a polygon: positive when it is counter-clockwise.
func signedArea2D(poly []box3d.Point2D) float64 {
	var a float64
	for i, p := range poly {
		q := poly[(i+1)%len(poly)]
		a += float64(p.P.X)*float64(q.P.Y) - float64(q.P.X)*float64(p.P.Y)
	}
	return a / 2
}

func originalIndices(pts []box3d.Point2D) []int32 {
	out := make([]int32, len(pts))
	for i, p := range pts {
		out[i] = p.OriginalIndex
	}
	return out
}

func TestHull2DAndSimplifyHull2D(t *testing.T) {
	// The corners of a 2x2 square (indices 0, 2, 4, 5), a point on the bottom edge (3), an interior
	// point (1), and a second copy of the top-right corner (6).
	input := []box3d.Point2D{
		pt2(2, 2, 0), pt2(1, 1, 1), pt2(0, 0, 2), pt2(1, 0, 3), pt2(2, 0, 4), pt2(0, 2, 5), pt2(2, 2, 6),
	}
	saved := slices.Clone(input)

	hull, err := box3d.Hull2D(input, 0)
	if err != nil {
		t.Fatalf("Hull2D: %v", err)
	}
	if !slices.Equal(input, saved) {
		t.Fatalf("Hull2D modified its input")
	}
	// Counter-clockwise from the smallest (X, Y): (0,0), (2,0), (2,2), (0,2). The duplicate corner
	// keeps the smaller original index.
	if got, want := originalIndices(hull), []int32{2, 4, 0, 5}; !slices.Equal(got, want) {
		t.Fatalf("Hull2D original indices = %v, want %v", got, want)
	}
	for _, p := range hull {
		if p.P != saved[p.OriginalIndex].P {
			t.Fatalf("Hull2D point %+v does not match input point %d", p, p.OriginalIndex)
		}
	}
	if a := signedArea2D(hull); math.Abs(a-4) > 1e-6 {
		t.Fatalf("Hull2D signed area = %v, want +4 (counter-clockwise)", a)
	}

	// Keeping collinear points adds the bottom-edge point between the two bottom corners.
	withCollinear, err := box3d.Hull2D(input, box3d.Hull2DKeepCollinear)
	if err != nil {
		t.Fatalf("Hull2D(KeepCollinear): %v", err)
	}
	if got, want := originalIndices(withCollinear), []int32{2, 3, 4, 0, 5}; !slices.Equal(got, want) {
		t.Fatalf("Hull2D(KeepCollinear) original indices = %v, want %v", got, want)
	}

	// Index order sorts the same hull by original index.
	byIndex, err := box3d.Hull2D(input, box3d.Hull2DIndexOrder)
	if err != nil {
		t.Fatalf("Hull2D(IndexOrder): %v", err)
	}
	if got, want := originalIndices(byIndex), []int32{0, 2, 4, 5}; !slices.Equal(got, want) {
		t.Fatalf("Hull2D(IndexOrder) original indices = %v, want %v", got, want)
	}

	// Two points closer than a quarter of the linear slop are welded by default and kept apart by
	// exact merging, where the one further out replaces the other on the hull.
	near := []box3d.Point2D{pt2(0, 0, 0), pt2(2, 0, 1), pt2(2, 2, 2), pt2(2.0005, 2, 3), pt2(0, 2, 4)}
	welded, err := box3d.Hull2D(near, 0)
	if err != nil {
		t.Fatalf("Hull2D(near): %v", err)
	}
	if got, want := originalIndices(welded), []int32{0, 1, 2, 4}; !slices.Equal(got, want) {
		t.Fatalf("Hull2D(near) original indices = %v, want %v", got, want)
	}
	exact, err := box3d.Hull2D(near, box3d.Hull2DExactMerge)
	if err != nil {
		t.Fatalf("Hull2D(near, ExactMerge): %v", err)
	}
	if got, want := originalIndices(exact), []int32{0, 1, 3, 4}; !slices.Equal(got, want) {
		t.Fatalf("Hull2D(near, ExactMerge) original indices = %v, want %v", got, want)
	}
	// Exact merging keeps the deeper of two identical points.
	twins := []box3d.Point2D{pt2(0, 0, 0), pt2(2, 0, 1), pt2(0, 2, 2), pt2(0, 2, 3)}
	twins[3].Separation = -0.1
	merged, err := box3d.Hull2D(twins, box3d.Hull2DExactMerge)
	if err != nil {
		t.Fatalf("Hull2D(twins, ExactMerge): %v", err)
	}
	if got, want := originalIndices(merged), []int32{0, 1, 3}; !slices.Equal(got, want) {
		t.Fatalf("Hull2D(twins, ExactMerge) original indices = %v, want %v", got, want)
	}
	if merged[2].Separation != -0.1 {
		t.Fatalf("Hull2D(twins, ExactMerge) kept separation %v, want -0.1", merged[2].Separation)
	}

	// One or two points come back unchanged.
	if one, err := box3d.Hull2D(input[:1], 0); err != nil || len(one) != 1 || one[0] != input[0] {
		t.Fatalf("Hull2D(one point) = %v, %v", one, err)
	}
	if two, err := box3d.Hull2D([]box3d.Point2D{pt2(3, 1, 0), pt2(-1, 1, 1)}, 0); err != nil || len(two) != 2 || two[0].OriginalIndex != 1 {
		t.Fatalf("Hull2D(two points) = %v, %v, want both points sorted by X", two, err)
	}

	// A regular octagon simplifies down to the requested vertex count.
	var octagon []box3d.Point2D
	for i := range 8 {
		a := 2 * math.Pi * float64(i) / 8
		octagon = append(octagon, pt2(float32(math.Cos(a)), float32(math.Sin(a)), int32(i)))
	}
	octHull, err := box3d.Hull2D(octagon, 0)
	if err != nil || len(octHull) != 8 {
		t.Fatalf("Hull2D(octagon) has %d points, %v, want 8", len(octHull), err)
	}
	octSaved := slices.Clone(octHull)
	for _, target := range []int{8, 6, 4, 3} {
		simple, err := box3d.SimplifyHull2D(octHull, target)
		if err != nil {
			t.Fatalf("SimplifyHull2D(octagon, %d): %v", target, err)
		}
		if len(simple) != target {
			t.Fatalf("SimplifyHull2D(octagon, %d) has %d points", target, len(simple))
		}
		if a := signedArea2D(simple); a <= 0 {
			t.Fatalf("SimplifyHull2D(octagon, %d) signed area = %v, want a counter-clockwise polygon", target, a)
		}
		for _, p := range simple {
			if p.P != octagon[p.OriginalIndex].P {
				t.Fatalf("SimplifyHull2D(octagon, %d) point %+v is not an input point", target, p)
			}
		}
	}
	if !slices.Equal(octHull, octSaved) {
		t.Fatalf("SimplifyHull2D modified its input")
	}
	// A vertex that spans no area goes even when the hull is already under the target.
	trimmed, err := box3d.SimplifyHull2D(withCollinear, 16)
	if err != nil {
		t.Fatalf("SimplifyHull2D(withCollinear): %v", err)
	}
	if got, want := originalIndices(trimmed), []int32{2, 4, 0, 5}; !slices.Equal(got, want) {
		t.Fatalf("SimplifyHull2D(withCollinear) original indices = %v, want %v", got, want)
	}
	// Three or fewer points are returned as they are.
	if tri, err := box3d.SimplifyHull2D(octHull[:3], 3); err != nil || !slices.Equal(tri, octHull[:3]) {
		t.Fatalf("SimplifyHull2D(triangle) = %v, %v", tri, err)
	}

	// Invalid input.
	if _, err := box3d.Hull2D(nil, 0); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("Hull2D(nil) error = %v, want ErrInvalidConfig", err)
	}
	if _, err := box3d.Hull2D(input, 0x08); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("Hull2D(unknown flag) error = %v, want ErrInvalidConfig", err)
	}
	if _, err := box3d.Hull2D(make([]box3d.Point2D, box3d.MaxHull2DPoints+1), 0); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("Hull2D(too many points) error = %v, want ErrInvalidConfig", err)
	}
	nan := float32(math.NaN())
	for _, bad := range []box3d.Point2D{pt2(nan, 0, 0), pt2(0, float32(math.Inf(-1)), 0), {Separation: nan}} {
		if _, err := box3d.Hull2D([]box3d.Point2D{bad, pt2(1, 1, 1)}, 0); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("Hull2D(%+v) error = %v, want ErrNonFinite", bad, err)
		}
		if _, err := box3d.SimplifyHull2D([]box3d.Point2D{bad, pt2(1, 1, 1)}, 3); !errors.Is(err, box3d.ErrNonFinite) {
			t.Fatalf("SimplifyHull2D(%+v) error = %v, want ErrNonFinite", bad, err)
		}
	}
	if _, err := box3d.Hull2D([]box3d.Point2D{pt2(1e30, 0, 0)}, 0); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("Hull2D(huge coordinate) error = %v, want ErrInvalidGeometry", err)
	}
	for _, target := range []int{2, 0, -1, box3d.MaxHull2DPoints + 1} {
		if _, err := box3d.SimplifyHull2D(octHull, target); !errors.Is(err, box3d.ErrInvalidConfig) {
			t.Fatalf("SimplifyHull2D(target %d) error = %v, want ErrInvalidConfig", target, err)
		}
	}
	if _, err := box3d.SimplifyHull2D(nil, 3); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("SimplifyHull2D(nil) error = %v, want ErrInvalidConfig", err)
	}
}

// tentMeshDef returns a roof: two slopes that rise from x = -1 and x = +1 at y = 0 to a ridge along
// the z axis at y = 1, wound so that both slope normals point up and away from the ridge.
func tentMeshDef() box3d.MeshDef {
	def := box3d.DefaultMeshDef()
	def.Vertices = []box3d.Vec3{
		{X: -1, Y: 0, Z: 0}, // 0: left base
		{X: -1, Y: 0, Z: 1}, // 1: left base
		{X: 0, Y: 1, Z: 0},  // 2: ridge
		{X: 0, Y: 1, Z: 1},  // 3: ridge
		{X: 1, Y: 0, Z: 0},  // 4: right base
		{X: 1, Y: 0, Z: 1},  // 5: right base
	}
	def.Indices = []uint32{
		0, 3, 2, // left slope, normal (-1, 1, 0)
		0, 1, 3,
		4, 2, 3, // right slope, normal (1, 1, 0)
		4, 3, 5,
	}
	return def
}

// classifyTentEdges checks every edge angle of a tent mesh snapshot: the ridge edge must hold
// ridgeAngle, the diagonal inside each slope must be flat, and every other edge is a boundary.
func classifyTentEdges(t *testing.T, name string, snap box3d.MeshSnapshot, ridgeAngle int8) {
	t.Helper()
	if len(snap.Triangles) != 4 || len(snap.EdgeAngles) != 12 {
		t.Fatalf("%s: %d triangles and %d edge angles, want 4 and 12", name, len(snap.Triangles), len(snap.EdgeAngles))
	}
	var ridge, flat, boundary int
	for ti, tri := range snap.Triangles {
		idx := [3]int32{tri.Index1, tri.Index2, tri.Index3}
		for k := range 3 {
			a, b := snap.Vertices[idx[k]], snap.Vertices[idx[(k+1)%3]]
			got := snap.EdgeAngles[3*ti+k]
			switch {
			case a.Y == 1 && b.Y == 1:
				ridge++
				if got != ridgeAngle {
					t.Fatalf("%s: ridge edge angle = %d, want %d", name, got, ridgeAngle)
				}
			case a.Y != b.Y && a.Z != b.Z:
				flat++
				if got != 0 {
					t.Fatalf("%s: slope diagonal edge angle = %d, want 0", name, got)
				}
			default:
				boundary++
				if got != box3d.MeshBoundaryEdgeAngle {
					t.Fatalf("%s: boundary edge angle = %d, want %d", name, got, box3d.MeshBoundaryEdgeAngle)
				}
			}
		}
	}
	if ridge != 2 || flat != 4 || boundary != 6 {
		t.Fatalf("%s: %d ridge, %d flat, and %d boundary half-edges, want 2, 4, and 6", name, ridge, flat, boundary)
	}
}

func TestMeshEdgeAnglesAndVertexFlags(t *testing.T) {
	// The two slopes of the tent are 90 degrees apart, which quantizes to 127/2 rounded = 64 steps.
	if rad, ok := box3d.MeshEdgeAngleRadians(64); !ok || math.Abs(float64(rad)-math.Pi/2) > math.Pi/box3d.MeshEdgeAngleSteps {
		t.Fatalf("MeshEdgeAngleRadians(64) = %v, %v, want about pi/2", rad, ok)
	}
	if rad, ok := box3d.MeshEdgeAngleRadians(-127); !ok || math.Abs(float64(rad)+math.Pi) > 1e-6 {
		t.Fatalf("MeshEdgeAngleRadians(-127) = %v, %v, want -pi", rad, ok)
	}
	if _, ok := box3d.MeshEdgeAngleRadians(box3d.MeshBoundaryEdgeAngle); ok {
		t.Fatalf("MeshEdgeAngleRadians(boundary) reported an angle")
	}

	tent, err := box3d.NewMesh(tentMeshDef())
	if err != nil {
		t.Fatalf("NewMesh(tent): %v", err)
	}
	defer tent.Destroy()
	tentSnap, err := tent.Snapshot()
	if err != nil {
		t.Fatalf("tent.Snapshot: %v", err)
	}
	// Seen from the side the normals point to, the ridge is convex: a positive angle.
	classifyTentEdges(t, "tent", tentSnap, 64)
	if len(tentSnap.VertexFlags) != len(tentSnap.Vertices) {
		t.Fatalf("len(VertexFlags) = %d, want %d", len(tentSnap.VertexFlags), len(tentSnap.Vertices))
	}
	for i, f := range tentSnap.VertexFlags {
		// Every tent vertex touches a boundary edge, so none is flat, and the ridge is not concave.
		if f != 0 {
			t.Fatalf("tent VertexFlags[%d] = %#x, want 0", i, f)
		}
	}
	if angles, err := tent.EdgeAngles(); err != nil || !slices.Equal(angles, tentSnap.EdgeAngles) {
		t.Fatalf("Mesh.EdgeAngles = %v, %v", angles, err)
	}
	if flags, err := tent.VertexFlags(); err != nil || !slices.Equal(flags, tentSnap.VertexFlags) {
		t.Fatalf("Mesh.VertexFlags = %v, %v", flags, err)
	}

	// The same triangles declared clockwise face the other way, so the ridge becomes a valley:
	// a negative angle, and its two vertices are concave.
	valleyDef := tentMeshDef()
	valleyDef.ClockWiseWinding = true
	valley, err := box3d.NewMesh(valleyDef)
	if err != nil {
		t.Fatalf("NewMesh(valley): %v", err)
	}
	defer valley.Destroy()
	valleySnap, err := valley.Snapshot()
	if err != nil {
		t.Fatalf("valley.Snapshot: %v", err)
	}
	classifyTentEdges(t, "valley", valleySnap, -64)
	for i, f := range valleySnap.VertexFlags {
		want := uint8(0)
		if valleySnap.Vertices[i].Y == 1 {
			want = uint8(box3d.MeshConcaveVertex)
		}
		if f != want {
			t.Fatalf("valley VertexFlags[%d] = %#x, want %#x", i, f, want)
		}
	}

	// A flat grid: interior edges are flat, and the one interior vertex of a 2x2-cell grid is the
	// only vertex whose edges are all flat.
	grid, err := box3d.NewGridMesh(2, 2, 1, 0, true)
	if err != nil {
		t.Fatalf("NewGridMesh: %v", err)
	}
	defer grid.Destroy()
	gridSnap, err := grid.Snapshot()
	if err != nil {
		t.Fatalf("grid.Snapshot: %v", err)
	}
	if len(gridSnap.EdgeAngles) != 3*len(gridSnap.Triangles) || len(gridSnap.VertexFlags) != len(gridSnap.Vertices) {
		t.Fatalf("grid has %d edge angles and %d vertex flags for %d triangles and %d vertices",
			len(gridSnap.EdgeAngles), len(gridSnap.VertexFlags), len(gridSnap.Triangles), len(gridSnap.Vertices))
	}
	for i, a := range gridSnap.EdgeAngles {
		if a != 0 && a != box3d.MeshBoundaryEdgeAngle {
			t.Fatalf("grid EdgeAngles[%d] = %d, want 0 or the boundary marker", i, a)
		}
	}
	var flatVertices int
	for i, f := range gridSnap.VertexFlags {
		onBorder := false
		v := gridSnap.Vertices[i]
		for _, c := range []float32{v.X, v.Z} {
			if c == gridSnap.Bounds.LowerBound.X || c == gridSnap.Bounds.UpperBound.X {
				onBorder = true
			}
		}
		want := uint8(box3d.MeshFlatVertex)
		if onBorder {
			want = 0
		} else {
			flatVertices++
		}
		if f != want {
			t.Fatalf("grid VertexFlags[%d] (vertex %+v) = %#x, want %#x", i, v, f, want)
		}
	}
	if flatVertices != 1 {
		t.Fatalf("grid has %d interior vertices, want 1", flatVertices)
	}

	// Without edge identification there is no adjacency data.
	plainDef := tentMeshDef()
	plainDef.IdentifyEdges = false
	plain, err := box3d.NewMesh(plainDef)
	if err != nil {
		t.Fatalf("NewMesh(plain): %v", err)
	}
	plainSnap, err := plain.Snapshot()
	if err != nil || plainSnap.EdgeAngles != nil || plainSnap.VertexFlags != nil {
		t.Fatalf("plain mesh adjacency = %v / %v, %v, want none", plainSnap.EdgeAngles, plainSnap.VertexFlags, err)
	}

	// The adjacency data also comes back from a mesh shape and from a compound mesh child.
	w := newZUpWorld(t, 1)
	body, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	meshShape, err := body.CreateMeshShape(box3d.DefaultShapeDef(), valley, box3d.Vec3{X: 1, Y: 1, Z: 1})
	if err != nil {
		t.Fatalf("CreateMeshShape: %v", err)
	}
	shapeSnap, err := meshShape.MeshSnapshot()
	if err != nil {
		t.Fatalf("Shape.MeshSnapshot: %v", err)
	}
	classifyTentEdges(t, "mesh shape", shapeSnap, -64)
	if !slices.Equal(shapeSnap.VertexFlags, valleySnap.VertexFlags) {
		t.Fatalf("mesh shape vertex flags = %v, want %v", shapeSnap.VertexFlags, valleySnap.VertexFlags)
	}
	comp, err := box3d.NewCompound(box3d.CompoundDef{Meshes: []box3d.CompoundMeshDef{box3d.DefaultCompoundMeshDef(tent)}})
	if err != nil {
		t.Fatalf("NewCompound: %v", err)
	}
	defer comp.Destroy()
	child, err := comp.Mesh(0)
	if err != nil {
		t.Fatalf("Compound.Mesh(0): %v", err)
	}
	classifyTentEdges(t, "compound mesh child", child.Mesh, 64)

	// A destroyed handle is rejected.
	if err := plain.Destroy(); err != nil {
		t.Fatalf("plain.Destroy: %v", err)
	}
	if _, err := plain.EdgeAngles(); !errors.Is(err, box3d.ErrInvalidMesh) {
		t.Fatalf("EdgeAngles on a destroyed mesh error = %v, want ErrInvalidMesh", err)
	}
	if _, err := (box3d.Mesh{}).VertexFlags(); !errors.Is(err, box3d.ErrInvalidMesh) {
		t.Fatalf("VertexFlags on the zero mesh error = %v, want ErrInvalidMesh", err)
	}
}

// floorMeshDef returns a 4x4 square in the y = 0 plane wound counter-clockwise seen from +y.
func floorMeshDef() box3d.MeshDef {
	def := box3d.DefaultMeshDef()
	def.Vertices = []box3d.Vec3{
		{X: -2, Y: 0, Z: -2}, {X: 2, Y: 0, Z: -2}, {X: 2, Y: 0, Z: 2}, {X: -2, Y: 0, Z: 2},
	}
	def.Indices = []uint32{0, 2, 1, 0, 3, 2}
	return def
}

func TestMeshClockWiseWinding(t *testing.T) {
	ccwDef := floorMeshDef()
	ccw, err := box3d.NewMesh(ccwDef)
	if err != nil {
		t.Fatalf("NewMesh(ccw): %v", err)
	}
	defer ccw.Destroy()
	ccwSnap, err := ccw.Snapshot()
	if err != nil {
		t.Fatalf("ccw.Snapshot: %v", err)
	}

	// Declaring the same index list clockwise reverses every stored triangle.
	cwDef := floorMeshDef()
	cwDef.ClockWiseWinding = true
	cw, err := box3d.NewMesh(cwDef)
	if err != nil {
		t.Fatalf("NewMesh(cw): %v", err)
	}
	defer cw.Destroy()
	cwSnap, err := cw.Snapshot()
	if err != nil {
		t.Fatalf("cw.Snapshot: %v", err)
	}
	normalY := func(snap box3d.MeshSnapshot, tri box3d.MeshTriangle) float32 {
		a, b, c := snap.Vertices[tri.Index1], snap.Vertices[tri.Index2], snap.Vertices[tri.Index3]
		// y component of (b - a) x (c - a)
		return (b.Z-a.Z)*(c.X-a.X) - (b.X-a.X)*(c.Z-a.Z)
	}
	for i := range ccwSnap.Triangles {
		if n := normalY(ccwSnap, ccwSnap.Triangles[i]); n <= 0 {
			t.Fatalf("ccw triangle %d normal y = %v, want positive", i, n)
		}
		if n := normalY(cwSnap, cwSnap.Triangles[i]); n >= 0 {
			t.Fatalf("cw triangle %d normal y = %v, want negative", i, n)
		}
	}

	// Reversing the index list and declaring it clockwise gives back the original mesh. The same
	// holds on the NewMeshWithDegenerates path.
	swappedDef := floorMeshDef()
	swappedDef.Indices = []uint32{0, 1, 2, 0, 2, 3}
	swappedDef.ClockWiseWinding = true
	swapped, err := box3d.NewMesh(swappedDef)
	if err != nil {
		t.Fatalf("NewMesh(swapped): %v", err)
	}
	defer swapped.Destroy()
	swappedSnap, err := swapped.Snapshot()
	if err != nil || !slices.Equal(swappedSnap.Triangles, ccwSnap.Triangles) || !slices.Equal(swappedSnap.Vertices, ccwSnap.Vertices) {
		t.Fatalf("clockwise mesh with reversed indices differs from the counter-clockwise mesh (err=%v)", err)
	}
	swappedDeg, _, err := box3d.NewMeshWithDegenerates(swappedDef, 4)
	if err != nil {
		t.Fatalf("NewMeshWithDegenerates(swapped): %v", err)
	}
	defer swappedDeg.Destroy()
	swappedDegSnap, err := swappedDeg.Snapshot()
	if err != nil || !slices.Equal(swappedDegSnap.Triangles, ccwSnap.Triangles) {
		t.Fatalf("NewMeshWithDegenerates ignores ClockWiseWinding (err=%v)", err)
	}

	// Mesh triangles are one-sided. A ray hits the counter-clockwise floor only from above and
	// reports a +y normal; it hits the clockwise floor only from below and reports a -y normal.
	castFloor := func(mesh box3d.Mesh) (down, up box3d.RayResult) {
		w, err := box3d.NewWorld(box3d.DefaultWorldDef())
		if err != nil {
			t.Fatalf("NewWorld: %v", err)
		}
		defer w.Destroy()
		ground, err := w.CreateBody(box3d.DefaultBodyDef())
		if err != nil {
			t.Fatalf("CreateBody(ground): %v", err)
		}
		if _, err := ground.CreateMeshShape(box3d.DefaultShapeDef(), mesh, box3d.Vec3{X: 1, Y: 1, Z: 1}); err != nil {
			t.Fatalf("CreateMeshShape: %v", err)
		}
		down, err = w.CastRayClosest(box3d.Pos{X: 0.3, Y: 2, Z: 0.2}, box3d.Vec3{Y: -4}, box3d.DefaultQueryFilter())
		if err != nil {
			t.Fatalf("CastRayClosest(down): %v", err)
		}
		up, err = w.CastRayClosest(box3d.Pos{X: 0.3, Y: -2, Z: 0.2}, box3d.Vec3{Y: 4}, box3d.DefaultQueryFilter())
		if err != nil {
			t.Fatalf("CastRayClosest(up): %v", err)
		}
		return down, up
	}
	if down, up := castFloor(ccw); !down.Hit || down.Normal != (box3d.Vec3{Y: 1}) || up.Hit {
		t.Fatalf("counter-clockwise floor: ray down hit=%v normal=%+v, ray up hit=%v; want a +y hit from above only", down.Hit, down.Normal, up.Hit)
	}
	if down, up := castFloor(cw); down.Hit || !up.Hit || up.Normal != (box3d.Vec3{Y: -1}) {
		t.Fatalf("clockwise floor: ray down hit=%v, ray up hit=%v normal=%+v; want a -y hit from below only", down.Hit, up.Hit, up.Normal)
	}

	// The contact normal follows: a ball dropped on the counter-clockwise floor is pushed up along
	// +y, and a ball rising against the clockwise floor is pushed down along -y.
	rest := func(mesh box3d.Mesh, startY, gravityY float32) float32 {
		wdef := box3d.DefaultWorldDef()
		wdef.Gravity = box3d.Vec3{Y: gravityY}
		w, err := box3d.NewWorld(wdef)
		if err != nil {
			t.Fatalf("NewWorld: %v", err)
		}
		defer w.Destroy()
		ground, err := w.CreateBody(box3d.DefaultBodyDef())
		if err != nil {
			t.Fatalf("CreateBody(ground): %v", err)
		}
		if _, err := ground.CreateMeshShape(box3d.DefaultShapeDef(), mesh, box3d.Vec3{X: 1, Y: 1, Z: 1}); err != nil {
			t.Fatalf("CreateMeshShape: %v", err)
		}
		bdef := box3d.DefaultBodyDef()
		bdef.Type = box3d.DynamicBody
		bdef.Position = box3d.Pos{Y: box3d.PosScalar(startY)}
		ball, err := w.CreateBody(bdef)
		if err != nil {
			t.Fatalf("CreateBody(ball): %v", err)
		}
		if _, err := ball.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Radius: 0.25}); err != nil {
			t.Fatalf("CreateSphereShape: %v", err)
		}
		for range 120 {
			if err := w.Step(1.0/60.0, 4); err != nil {
				t.Fatalf("Step: %v", err)
			}
		}
		p, err := ball.Position()
		if err != nil {
			t.Fatalf("ball.Position: %v", err)
		}
		return float32(p.Y)
	}
	if y := rest(ccw, 1, -10); math.Abs(float64(y)-0.25) > 0.02 {
		t.Fatalf("ball dropped on the counter-clockwise floor rests at y = %v, want about 0.25", y)
	}
	if y := rest(cw, -1, 10); math.Abs(float64(y)+0.25) > 0.02 {
		t.Fatalf("ball rising against the clockwise floor rests at y = %v, want about -0.25", y)
	}
}

func TestShapeCompound(t *testing.T) {
	baseline := box3d.AllocatedByteCount()

	comp, err := box3d.NewCompound(box3d.CompoundDef{
		Spheres: []box3d.CompoundSphereDef{
			{Sphere: box3d.Sphere{Center: box3d.Vec3{X: -1}, Radius: 0.5}, Material: box3d.DefaultSurfaceMaterial()},
			{Sphere: box3d.Sphere{Center: box3d.Vec3{X: 1}, Radius: 0.25}, Material: box3d.DefaultSurfaceMaterial()},
		},
	})
	if err != nil {
		t.Fatalf("NewCompound: %v", err)
	}
	wantBytes, err := comp.Bytes()
	if err != nil {
		t.Fatalf("Compound.Bytes: %v", err)
	}

	// The root bounds enclose both spheres: x from -1.5 to 1.25, and the larger radius on y and z.
	bounds, err := comp.Bounds()
	if err != nil {
		t.Fatalf("Compound.Bounds: %v", err)
	}
	wantBounds := box3d.AABB{LowerBound: box3d.Vec3{X: -1.5, Y: -0.5, Z: -0.5}, UpperBound: box3d.Vec3{X: 1.25, Y: 0.5, Z: 0.5}}
	if bounds != wantBounds {
		t.Fatalf("Compound.Bounds = %+v, want %+v", bounds, wantBounds)
	}
	if h, err := comp.TreeHeight(); err != nil || h != 1 {
		t.Fatalf("Compound.TreeHeight = %d, %v, want 1 for two children", h, err)
	}
	if _, err := (box3d.Compound{}).Bounds(); !errors.Is(err, box3d.ErrInvalidCompound) {
		t.Fatalf("Bounds on the zero compound error = %v, want ErrInvalidCompound", err)
	}
	if _, err := (box3d.Compound{}).TreeHeight(); !errors.Is(err, box3d.ErrInvalidCompound) {
		t.Fatalf("TreeHeight on the zero compound error = %v, want ErrInvalidCompound", err)
	}

	w := newZUpWorld(t, 1)
	body, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("CreateBody: %v", err)
	}
	shape, err := body.CreateBakedCompoundShape(box3d.DefaultShapeDef(), comp)
	if err != nil {
		t.Fatalf("CreateBakedCompoundShape: %v", err)
	}
	sphereShape, err := body.CreateSphereShape(box3d.DefaultShapeDef(), box3d.Sphere{Center: box3d.Vec3{Z: 5}, Radius: 0.5})
	if err != nil {
		t.Fatalf("CreateSphereShape: %v", err)
	}

	// The shape hands back the asset it was built from, as a second owning handle.
	got, err := shape.Compound()
	if err != nil {
		t.Fatalf("Shape.Compound: %v", err)
	}
	if got != comp {
		t.Fatalf("Shape.Compound = %+v, want the handle the shape was created from (%+v)", got, comp)
	}
	if b, err := got.Bytes(); err != nil || string(b) != string(wantBytes) {
		t.Fatalf("Shape.Compound bytes differ from the source compound (err=%v)", err)
	}
	// Two owning handles need two Destroy calls.
	if err := comp.Destroy(); err != nil {
		t.Fatalf("first Destroy: %v", err)
	}
	if !got.IsValid() {
		t.Fatalf("handle from Shape.Compound became invalid after one Destroy")
	}
	if err := got.Destroy(); err != nil {
		t.Fatalf("second Destroy: %v", err)
	}
	if got.IsValid() || comp.IsValid() {
		t.Fatalf("compound handle is still valid after both owners released it")
	}
	if err := got.Destroy(); !errors.Is(err, box3d.ErrInvalidCompound) {
		t.Fatalf("third Destroy error = %v, want ErrInvalidCompound", err)
	}
	if _, err := got.ChildCount(); !errors.Is(err, box3d.ErrInvalidCompound) {
		t.Fatalf("ChildCount on a released handle error = %v, want ErrInvalidCompound", err)
	}
	if _, err := got.Bounds(); !errors.Is(err, box3d.ErrInvalidCompound) {
		t.Fatalf("Bounds on a released handle error = %v, want ErrInvalidCompound", err)
	}

	// With every user handle gone the shape still keeps the asset alive and can hand it back.
	again, err := shape.Compound()
	if err != nil {
		t.Fatalf("Shape.Compound after the user handles were destroyed: %v", err)
	}
	if n, err := again.ChildCount(); err != nil || n != 2 {
		t.Fatalf("ChildCount = %d, %v, want 2", n, err)
	}
	if s1, err := again.Sphere(1); err != nil || s1.Sphere.Radius != 0.25 {
		t.Fatalf("Sphere(1) = %+v, %v", s1, err)
	}
	if b, err := again.Bytes(); err != nil || string(b) != string(wantBytes) {
		t.Fatalf("bytes from the handed-back compound differ (err=%v)", err)
	}
	if b, err := again.Bounds(); err != nil || b != wantBounds {
		t.Fatalf("Bounds from the handed-back compound = %+v, %v", b, err)
	}

	// Only compound shapes have one.
	if _, err := sphereShape.Compound(); !errors.Is(err, box3d.ErrShapeTypeMismatch) {
		t.Fatalf("Compound on a sphere shape error = %v, want ErrShapeTypeMismatch", err)
	}
	if _, err := (box3d.Shape{}).Compound(); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("Compound on the zero shape error = %v, want ErrInvalidShape", err)
	}

	// The handed-back handle outlives the shape, and releasing it frees the asset.
	if err := shape.Destroy(false); err != nil {
		t.Fatalf("shape.Destroy: %v", err)
	}
	if _, err := shape.Compound(); !errors.Is(err, box3d.ErrInvalidShape) {
		t.Fatalf("Compound on a destroyed shape error = %v, want ErrInvalidShape", err)
	}
	if n, err := again.ChildCount(); err != nil || n != 2 {
		t.Fatalf("ChildCount after the shape was destroyed = %d, %v, want 2", n, err)
	}
	if err := again.Destroy(); err != nil {
		t.Fatalf("again.Destroy: %v", err)
	}
	if err := w.Destroy(); err != nil {
		t.Fatalf("World.Destroy: %v", err)
	}
	if after := box3d.AllocatedByteCount(); after != baseline {
		t.Fatalf("AllocatedByteCount = %d after cleanup, want the baseline %d", after, baseline)
	}
}

// stripMeshDef returns count unit quads side by side along x in the y = 0 plane (normal +y); quad i
// spans x in [i, i+1] and uses material slot i.
func stripMeshDef(count int) box3d.MeshDef {
	def := box3d.DefaultMeshDef()
	for i := 0; i <= count; i++ {
		def.Vertices = append(def.Vertices, box3d.Vec3{X: float32(i), Z: 0}, box3d.Vec3{X: float32(i), Z: 1})
	}
	for i := range count {
		a, b, c, d := uint32(2*i), uint32(2*i+1), uint32(2*i+2), uint32(2*i+3)
		def.Indices = append(def.Indices, a, b, d, a, d, c)
		def.MaterialIndices = append(def.MaterialIndices, uint8(i), uint8(i))
	}
	return def
}

func stripMaterials(count int) []box3d.SurfaceMaterial {
	mats := make([]box3d.SurfaceMaterial, count)
	for i := range mats {
		mats[i] = box3d.DefaultSurfaceMaterial()
		mats[i].UserMaterialID = uint64(1000 + i)
		mats[i].Friction = 0.1 + 0.001*float32(i)
	}
	return mats
}

// checkStripCompound verifies the material remap table of a strip compound and, through a compound
// shape, that a ray onto quad i reports material i.
func checkStripCompound(t *testing.T, name string, comp box3d.Compound, count int) {
	t.Helper()
	child, err := comp.Mesh(0)
	if err != nil {
		t.Fatalf("%s: Compound.Mesh(0): %v", name, err)
	}
	mats, err := comp.Materials()
	if err != nil {
		t.Fatalf("%s: Compound.Materials: %v", name, err)
	}
	if len(child.MaterialIndices) != count || len(mats) != count || child.Mesh.MaterialCount != count {
		t.Fatalf("%s: %d remap entries, %d compound materials, mesh material count %d, want %d each",
			name, len(child.MaterialIndices), len(mats), child.Mesh.MaterialCount, count)
	}
	for slot, mi := range child.MaterialIndices {
		if mi < 0 || mi >= len(mats) || mats[mi].UserMaterialID != uint64(1000+slot) {
			t.Fatalf("%s: material slot %d maps to compound material %d (%+v)", name, slot, mi, mats)
		}
	}
	generic, err := comp.Child(0)
	if err != nil || generic.Type != box3d.MeshShape || !slices.Equal(generic.MaterialIndices, child.MaterialIndices) {
		t.Fatalf("%s: Compound.Child(0) = type %v, indices %v, %v", name, generic.Type, generic.MaterialIndices, err)
	}

	wdef := box3d.DefaultWorldDef()
	w, err := box3d.NewWorld(wdef)
	if err != nil {
		t.Fatalf("%s: NewWorld: %v", name, err)
	}
	defer w.Destroy()
	body, err := w.CreateBody(box3d.DefaultBodyDef())
	if err != nil {
		t.Fatalf("%s: CreateBody: %v", name, err)
	}
	if _, err := body.CreateBakedCompoundShape(box3d.DefaultShapeDef(), comp); err != nil {
		t.Fatalf("%s: CreateBakedCompoundShape: %v", name, err)
	}
	for i := range count {
		origin := box3d.Pos{X: box3d.PosScalar(float32(i) + 0.5), Y: 2, Z: 0.5}
		res, err := w.CastRayClosest(origin, box3d.Vec3{Y: -4}, box3d.DefaultQueryFilter())
		if err != nil || !res.Hit {
			t.Fatalf("%s: ray onto quad %d: hit=%v err=%v", name, i, res.Hit, err)
		}
		if res.UserMaterialID != uint64(1000+i) {
			t.Fatalf("%s: ray onto quad %d reports material %d, want %d", name, i, res.UserMaterialID, 1000+i)
		}
	}
}

func TestCompoundMeshManyMaterials(t *testing.T) {
	baseline := box3d.AllocatedByteCount()

	// Six materials on one mesh child, more than the four the binding used to allow.
	const count = 6
	strip, err := box3d.NewMesh(stripMeshDef(count))
	if err != nil {
		t.Fatalf("NewMesh(strip): %v", err)
	}
	if mc, err := strip.MaterialCount(); err != nil || mc != count {
		t.Fatalf("strip.MaterialCount = %d, %v, want %d", mc, err, count)
	}
	if def := box3d.DefaultCompoundMeshDef(strip); len(def.Materials) != count {
		t.Fatalf("DefaultCompoundMeshDef sized %d materials, want %d", len(def.Materials), count)
	}
	meshDef := box3d.DefaultCompoundMeshDef(strip)
	meshDef.Materials = stripMaterials(count)
	comp, err := box3d.NewCompound(box3d.CompoundDef{Meshes: []box3d.CompoundMeshDef{meshDef}})
	if err != nil {
		t.Fatalf("NewCompound(6 materials): %v", err)
	}
	checkStripCompound(t, "built", comp, count)

	// It survives a byte round trip.
	blob, err := comp.Bytes()
	if err != nil {
		t.Fatalf("Compound.Bytes: %v", err)
	}
	loaded, err := box3d.LoadCompoundFromBytes(blob)
	if err != nil {
		t.Fatalf("LoadCompoundFromBytes: %v", err)
	}
	checkStripCompound(t, "reloaded", loaded, count)

	// The material count has to match the mesh.
	for _, n := range []int{0, 1, count - 1, count + 1} {
		bad := meshDef
		bad.Materials = stripMaterials(n)
		if _, err := box3d.NewCompound(box3d.CompoundDef{Meshes: []box3d.CompoundMeshDef{bad}}); !errors.Is(err, box3d.ErrInvalidConfig) {
			t.Fatalf("NewCompound with %d materials for a %d-material mesh error = %v, want ErrInvalidConfig", n, count, err)
		}
	}
	tooMany := meshDef
	tooMany.Materials = stripMaterials(box3d.MaxMeshMaterials + 1)
	if _, err := box3d.NewCompound(box3d.CompoundDef{Meshes: []box3d.CompoundMeshDef{tooMany}}); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("NewCompound with %d materials error = %v, want ErrInvalidConfig", box3d.MaxMeshMaterials+1, err)
	}
	nanMat := meshDef
	nanMat.Materials = stripMaterials(count)
	nanMat.Materials[count-1].Friction = float32(math.NaN())
	if _, err := box3d.NewCompound(box3d.CompoundDef{Meshes: []box3d.CompoundMeshDef{nanMat}}); err == nil {
		t.Fatalf("NewCompound accepted a non-finite friction in the last mesh material")
	}

	// Malformed bytes are rejected. The header keeps the material count at byte 52 and the mesh
	// instance offset at byte 76; a mesh instance holds its remap-table offset at byte 44 and its
	// material count at byte 48.
	meshOffset := binary.LittleEndian.Uint32(blob[76:])
	remapOffset := binary.LittleEndian.Uint32(blob[meshOffset+44:])
	if got := binary.LittleEndian.Uint32(blob[meshOffset+48:]); got != count {
		t.Fatalf("mesh instance material count in the blob = %d, want %d", got, count)
	}
	corruptions := map[string]func(b []byte){
		"mesh material count above the mesh limit": func(b []byte) { binary.LittleEndian.PutUint32(b[meshOffset+48:], 300) },
		"mesh material count below the mesh's":     func(b []byte) { binary.LittleEndian.PutUint32(b[meshOffset+48:], count-1) },
		"mesh material count above the mesh's":     func(b []byte) { binary.LittleEndian.PutUint32(b[meshOffset+48:], count+1) },
		"zero mesh material count":                 func(b []byte) { binary.LittleEndian.PutUint32(b[meshOffset+48:], 0) },
		"remap entry past the material table":      func(b []byte) { binary.LittleEndian.PutUint16(b[remapOffset+2*(count-1):], count) },
		"remap table past the blob":                func(b []byte) { binary.LittleEndian.PutUint32(b[meshOffset+44:], uint32(len(b)-2)) },
		"compound material count shrunk":           func(b []byte) { binary.LittleEndian.PutUint32(b[52:], count-1) },
		"compound material count past the blob":    func(b []byte) { binary.LittleEndian.PutUint32(b[52:], 60000) },
	}
	for name, corrupt := range corruptions {
		bad := slices.Clone(blob)
		corrupt(bad)
		if c, err := box3d.LoadCompoundFromBytes(bad); !errors.Is(err, box3d.ErrInvalidGeometry) {
			_ = c.Destroy()
			t.Fatalf("LoadCompoundFromBytes(%s) error = %v, want ErrInvalidGeometry", name, err)
		}
	}

	// A mesh can use every one of its 256 material slots.
	full, err := box3d.NewMesh(stripMeshDef(box3d.MaxMeshMaterials))
	if err != nil {
		t.Fatalf("NewMesh(256 materials): %v", err)
	}
	fullDef := box3d.DefaultCompoundMeshDef(full)
	fullDef.Materials = stripMaterials(box3d.MaxMeshMaterials)
	fullComp, err := box3d.NewCompound(box3d.CompoundDef{Meshes: []box3d.CompoundMeshDef{fullDef}})
	if err != nil {
		t.Fatalf("NewCompound(256 materials): %v", err)
	}
	checkStripCompound(t, "256 materials", fullComp, box3d.MaxMeshMaterials)
	fullBlob, err := fullComp.Bytes()
	if err != nil {
		t.Fatalf("Compound.Bytes(256 materials): %v", err)
	}
	fullLoaded, err := box3d.LoadCompoundFromBytes(fullBlob)
	if err != nil {
		t.Fatalf("LoadCompoundFromBytes(256 materials): %v", err)
	}
	checkStripCompound(t, "256 materials reloaded", fullLoaded, box3d.MaxMeshMaterials)

	// A compound stores material indices in 16 bits, so more than 65535 materials in the worst
	// case (no two children sharing one) is refused before anything is built.
	var crowd []box3d.CompoundMeshDef
	for range box3d.MaxCompoundMaterials/box3d.MaxMeshMaterials + 1 {
		crowd = append(crowd, fullDef)
	}
	if _, err := box3d.NewCompound(box3d.CompoundDef{Meshes: crowd}); !errors.Is(err, box3d.ErrInvalidConfig) {
		t.Fatalf("NewCompound with %d material slots error = %v, want ErrInvalidConfig", len(crowd)*box3d.MaxMeshMaterials, err)
	}

	for _, c := range []box3d.Compound{comp, loaded, fullComp, fullLoaded} {
		if err := c.Destroy(); err != nil {
			t.Fatalf("Compound.Destroy: %v", err)
		}
	}
	for _, m := range []box3d.Mesh{strip, full} {
		if err := m.Destroy(); err != nil {
			t.Fatalf("Mesh.Destroy: %v", err)
		}
	}
	if after := box3d.AllocatedByteCount(); after != baseline {
		t.Fatalf("AllocatedByteCount = %d after cleanup, want the baseline %d", after, baseline)
	}
}

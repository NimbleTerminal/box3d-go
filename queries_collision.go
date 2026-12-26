package box3d

import (
	"math"
	"os"
	"sync"
)

func init() {
	registerHostCallbackDispatcher(dispatchQueriesCollisionCallback)
}

type overlapCallState struct {
	worldGen uint16
	fn       OverlapResultFcn
	out      []Shape
}

type castCallState struct {
	worldGen uint16
	fn       CastResultFcn
	out      []CastHit
}

type moverFilterCallState struct {
	worldGen uint16
	fn       MoverFilterFcn
}

type planeResultCallState struct {
	worldGen uint16
	fn       PlaneResultFcn
	out      []BodyPlaneResult
	scratch  []PlaneResult
}

type treeCollectorState struct {
	out []TreeProxyHit
}

var (
	overlapStatePool = sync.Pool{New: func() any { return new(overlapCallState) }}
	castStatePool    = sync.Pool{New: func() any { return new(castCallState) }}
	moverFilterPool  = sync.Pool{New: func() any { return new(moverFilterCallState) }}
	planeStatePool   = sync.Pool{New: func() any { return new(planeResultCallState) }}
	treeCollectPool  = sync.Pool{New: func() any { return new(treeCollectorState) }}
)

func dispatchQueriesCollisionCallback(kind, ctxOrWorld0 int32, buf []byte) (int32, bool) {
	switch kind {
	case cbOverlapResult:
		if len(buf) < 8 {
			return 1, true
		}
		st, ok := getCallSlot(ctxOrWorld0).(*overlapCallState)
		if !ok || st == nil {
			return 1, true
		}
		sh := makeShape(cbReadU64(buf, 0), st.worldGen)
		if st.fn != nil {
			if st.fn(sh) {
				return 1, true
			}
			return 0, true
		}
		st.out = append(st.out, sh)
		return 1, true

	case cbCastResult:
		if len(buf) < 64 {
			return 1, true
		}
		st, ok := getCallSlot(ctxOrWorld0).(*castCallState)
		if !ok || st == nil {
			return 1, true
		}
		hit := CastHit{
			Shape:          makeShape(cbReadU64(buf, 0), st.worldGen),
			UserMaterialID: cbReadU64(buf, 8),
			Point: Pos{
				X: PosScalar(cbReadF64(buf, 16)),
				Y: PosScalar(cbReadF64(buf, 24)),
				Z: PosScalar(cbReadF64(buf, 32)),
			},
			Normal:        Vec3{X: cbReadF32(buf, 40), Y: cbReadF32(buf, 44), Z: cbReadF32(buf, 48)},
			Fraction:      cbReadF32(buf, 52),
			TriangleIndex: cbReadI32(buf, 56),
			ChildIndex:    cbReadI32(buf, 60),
		}
		if st.fn != nil {
			ret := st.fn(hit)
			cbWriteF32(buf, 52, ret)
			return 1, true
		}
		st.out = append(st.out, hit)
		cbWriteF32(buf, 52, 1.0)
		return 1, true

	case cbMoverFilter:
		if len(buf) < 8 {
			return 1, true
		}
		st, ok := getCallSlot(ctxOrWorld0).(*moverFilterCallState)
		if !ok || st == nil || st.fn == nil {
			return 1, true
		}
		if st.fn(makeShape(cbReadU64(buf, 0), st.worldGen)) {
			return 1, true
		}
		return 0, true

	case cbPlaneResult:
		if len(buf) < 16 {
			return 1, true
		}
		st, ok := getCallSlot(ctxOrWorld0).(*planeResultCallState)
		if !ok || st == nil {
			return 1, true
		}
		sh := makeShape(cbReadU64(buf, 0), st.worldGen)
		cnt := int(cbReadI32(buf, 8))
		if cnt <= 0 || len(buf) < 16+cnt*planeResultWireSize {
			return 1, true
		}
		if st.fn != nil {
			st.scratch = resizeSlice(st.scratch, cnt)
			for i := 0; i < cnt; i++ {
				st.scratch[i] = cbReadPlaneResult(buf, 16+i*planeResultWireSize)
			}
			if st.fn(sh, st.scratch) {
				return 1, true
			}
			return 0, true
		}
		for i := 0; i < cnt; i++ {
			st.out = append(st.out, BodyPlaneResult{
				Shape:  sh,
				Result: cbReadPlaneResult(buf, 16+i*planeResultWireSize),
			})
		}
		return 1, true

	case cbTreeQuery:
		if len(buf) < 12 {
			return 1, true
		}
		slotVal := getCallSlot(ctxOrWorld0)
		ud := cbReadU64(buf, 0)
		pid := int(cbReadI32(buf, 8))
		if fn, ok := slotVal.(TreeQueryFcn); ok && fn != nil {
			if fn(pid, ud) {
				return 1, true
			}
			return 0, true
		}
		if col, ok := slotVal.(*treeCollectorState); ok && col != nil {
			col.out = append(col.out, TreeProxyHit{ProxyID: pid, UserData: ud})
		}
		return 1, true

	case cbTreeQueryClosest:
		if len(buf) < 16 {
			return 0, true
		}
		fn, ok := getCallSlot(ctxOrWorld0).(TreeQueryClosestFcn)
		if !ok || fn == nil {
			return 0, true
		}
		ud := cbReadU64(buf, 0)
		pid := int(cbReadI32(buf, 8))
		minD2 := cbReadF32(buf, 12)
		cbWriteF32(buf, 12, fn(minD2, pid, ud))
		return 0, true

	case cbTreeRayCast:
		if len(buf) < 44 {
			return 0, true
		}
		fn, ok := getCallSlot(ctxOrWorld0).(TreeRayCastFcn)
		if !ok || fn == nil {
			return 0, true
		}
		ud := cbReadU64(buf, 0)
		pid := int(cbReadI32(buf, 8))
		in := RayCastInput{
			Origin:      Vec3{X: cbReadF32(buf, 12), Y: cbReadF32(buf, 16), Z: cbReadF32(buf, 20)},
			Translation: Vec3{X: cbReadF32(buf, 24), Y: cbReadF32(buf, 28), Z: cbReadF32(buf, 32)},
			MaxFraction: cbReadF32(buf, 36),
		}
		cbWriteF32(buf, 40, fn(in, pid, ud))
		return 0, true

	case cbTreeBoxCast:
		if len(buf) < 56 {
			return 0, true
		}
		fn, ok := getCallSlot(ctxOrWorld0).(TreeBoxCastFcn)
		if !ok || fn == nil {
			return 0, true
		}
		ud := cbReadU64(buf, 0)
		pid := int(cbReadI32(buf, 8))
		in := BoxCastInput{
			Box: AABB{
				LowerBound: Vec3{X: cbReadF32(buf, 12), Y: cbReadF32(buf, 16), Z: cbReadF32(buf, 20)},
				UpperBound: Vec3{X: cbReadF32(buf, 24), Y: cbReadF32(buf, 28), Z: cbReadF32(buf, 32)},
			},
			Translation: Vec3{X: cbReadF32(buf, 36), Y: cbReadF32(buf, 40), Z: cbReadF32(buf, 44)},
			MaxFraction: cbReadF32(buf, 48),
		}
		cbWriteF32(buf, 52, fn(in, pid, ud))
		return 0, true
	}
	return 0, false
}

// planeResultWireSize is the byte size of one plane in a cbPlaneResult payload
// (BOX3D_PLANE_RESULT_WIRE_SIZE): plane normal and offset, closest point, then the triangle,
// child, and material indices.
const planeResultWireSize = 40

func cbReadPlaneResult(buf []byte, off int) PlaneResult {
	return PlaneResult{
		Plane: Plane{
			Normal: Vec3{X: cbReadF32(buf, off+0), Y: cbReadF32(buf, off+4), Z: cbReadF32(buf, off+8)},
			Offset: cbReadF32(buf, off+12),
		},
		Point:         Vec3{X: cbReadF32(buf, off+16), Y: cbReadF32(buf, off+20), Z: cbReadF32(buf, off+24)},
		TriangleIndex: cbReadI32(buf, off+28),
		ChildIndex:    cbReadI32(buf, off+32),
		MaterialIndex: cbReadI32(buf, off+36),
	}
}

// ---------------------------------------------------------------------------
// ShapeProxy & Query Types (box3d/types.h)
// ---------------------------------------------------------------------------

// ShapeProxy represents a convex point cloud with an external Minkowski radius for GJK distance,
// overlap, shape-cast, and time-of-impact queries (mirrors b3ShapeProxy).
type ShapeProxy struct {
	Points []Vec3
	Radius float32
}

// MakeProxy validates and constructs a ShapeProxy from points (1 <= len <= MaxShapeCastPoints) and radius >= 0.
func MakeProxy(points []Vec3, radius float32) (ShapeProxy, error) {
	p := ShapeProxy{Points: append([]Vec3(nil), points...), Radius: radius}
	if err := validateShapeProxy(p, MaxShapeCastPoints); err != nil {
		return ShapeProxy{}, err
	}
	return p, nil
}

// MakeOffsetProxy constructs a ShapeProxy by transforming points through xf.
func MakeOffsetProxy(points []Vec3, radius float32, xf LocalTransform) (ShapeProxy, error) {
	xf, err := validateLocalTransform(xf)
	if err != nil {
		return ShapeProxy{}, err
	}
	if len(points) == 0 || len(points) > MaxShapeCastPoints {
		return ShapeProxy{}, ErrInvalidGeometry
	}
	pts := make([]Vec3, len(points))
	for i, pt := range points {
		if !isFiniteVec3(pt) {
			return ShapeProxy{}, ErrNonFinite
		}
		pts[i] = xf.TransformPoint(pt)
	}
	p := ShapeProxy{Points: pts, Radius: radius}
	if err := validateShapeProxy(p, MaxShapeCastPoints); err != nil {
		return ShapeProxy{}, err
	}
	return p, nil
}

// MakeSphereProxy returns a 1-point ShapeProxy representing s.
func MakeSphereProxy(s Sphere) (ShapeProxy, error) {
	if err := validateSphere(s); err != nil {
		return ShapeProxy{}, err
	}
	return ShapeProxy{
		Points: []Vec3{s.Center},
		Radius: s.Radius,
	}, nil
}

// MakeCapsuleProxy returns a 2-point ShapeProxy representing c.
func MakeCapsuleProxy(c Capsule) (ShapeProxy, error) {
	if err := validateCapsule(c); err != nil {
		return ShapeProxy{}, err
	}
	return ShapeProxy{
		Points: []Vec3{c.Center1, c.Center2},
		Radius: c.Radius,
	}, nil
}

// MakeBoxProxy returns an 8-point ShapeProxy representing b (Radius == 0).
func MakeBoxProxy(b Box) (ShapeProxy, error) {
	rot, err := validateBox(b)
	if err != nil {
		return ShapeProxy{}, err
	}
	xf := LocalTransform{P: b.Center, Q: rot}
	h := b.HalfExtents
	corners := [8]Vec3{
		xf.TransformPoint(Vec3{X: h.X, Y: h.Y, Z: h.Z}),
		xf.TransformPoint(Vec3{X: -h.X, Y: h.Y, Z: h.Z}),
		xf.TransformPoint(Vec3{X: -h.X, Y: -h.Y, Z: h.Z}),
		xf.TransformPoint(Vec3{X: h.X, Y: -h.Y, Z: h.Z}),
		xf.TransformPoint(Vec3{X: h.X, Y: h.Y, Z: -h.Z}),
		xf.TransformPoint(Vec3{X: -h.X, Y: h.Y, Z: -h.Z}),
		xf.TransformPoint(Vec3{X: -h.X, Y: -h.Y, Z: -h.Z}),
		xf.TransformPoint(Vec3{X: h.X, Y: -h.Y, Z: -h.Z}),
	}
	p := ShapeProxy{Points: corners[:], Radius: 0}
	if err := validateShapeProxy(p, MaxShapeCastPoints); err != nil {
		return ShapeProxy{}, err
	}
	return p, nil
}

// MakeHullProxy extracts a ShapeProxy from a live convex Hull asset (Radius == 0).
func MakeHullProxy(h Hull) (ShapeProxy, error) {
	pts, err := h.Points()
	if err != nil {
		return ShapeProxy{}, err
	}
	p := ShapeProxy{Points: pts, Radius: 0}
	if err := validateShapeProxy(p, MaxHullVertices); err != nil {
		return ShapeProxy{}, err
	}
	return p, nil
}

func validateShapeProxy(p ShapeProxy, maxPts int) error {
	if !isFinite32(p.Radius) {
		return ErrNonFinite
	}
	if len(p.Points) < 1 || len(p.Points) > maxPts {
		return ErrInvalidGeometry
	}
	limit := effectiveLocalHugeCoord()
	if p.Radius < 0 || float64(p.Radius) > limit {
		return ErrInvalidGeometry
	}
	for _, pt := range p.Points {
		if !isFiniteVec3(pt) {
			return ErrNonFinite
		}
		if math.Abs(float64(pt.X))+float64(p.Radius) > limit ||
			math.Abs(float64(pt.Y))+float64(p.Radius) > limit ||
			math.Abs(float64(pt.Z))+float64(p.Radius) > limit {
			return ErrInvalidGeometry
		}
	}
	return nil
}

// RayCastInput configures a local-space ray cast from Origin along Translation * [0, MaxFraction] (mirrors b3RayCastInput).
type RayCastInput struct {
	Origin      Vec3
	Translation Vec3
	MaxFraction float32
}

// ShapeCastInput configures a local-space convex proxy cast (mirrors b3ShapeCastInput).
type ShapeCastInput struct {
	Proxy       ShapeProxy
	Translation Vec3
	MaxFraction float32
	CanEncroach bool
}

// BoxCastInput configures an AABB sweep through a DynamicTree (mirrors b3BoxCastInput).
type BoxCastInput struct {
	Box         AABB
	Translation Vec3
	MaxFraction float32
}

// CastOutput holds the local-space hit result of a ray cast or shape cast (mirrors b3CastOutput).
type CastOutput struct {
	Normal        Vec3
	Point         Vec3
	Fraction      float32
	Iterations    int
	TriangleIndex int32
	ChildIndex    int32
	MaterialIndex int32
	Hit           bool
}

// CastHit holds a single world-space hit visited during World.CastRay or World.CastShape.
type CastHit struct {
	Shape          Shape
	Point          Pos
	Normal         Vec3
	Fraction       float32
	UserMaterialID uint64
	TriangleIndex  int32
	ChildIndex     int32
}

// BodyCastResult holds the world-space hit result of Body.CastRay or Body.CastShape (mirrors b3BodyCastResult).
type BodyCastResult struct {
	Hit            bool
	Shape          Shape
	Point          Pos
	Normal         Vec3
	Fraction       float32
	TriangleIndex  int32
	UserMaterialID uint64
	Iterations     int
}

// OverlapResultFcn visits shapes found in World.OverlapAABB or World.OverlapShape (mirrors b3OverlapResultFcn).
// Return true to continue the query or false to terminate early.
type OverlapResultFcn func(shape Shape) bool

// CastResultFcn visits shapes hit during World.CastRay or World.CastShape (mirrors b3CastResultFcn).
// Return:
//   - -1 to ignore this hit and continue without clipping
//   - 0 to terminate the cast immediately
//   - hit.Fraction to clip the ray/cast to this hit (for closest-hit filtering)
//   - 1 to record this hit without clipping and continue collecting all hits
type CastResultFcn func(hit CastHit) float32

// MoverFilterFcn filters shapes considered by World.CastMover (mirrors b3MoverFilterFcn).
// Return true to collide against shape or false to ignore it.
type MoverFilterFcn func(shape Shape) bool

// PlaneResult holds an origin-relative collision plane and closest point between a capsule mover and a shape (mirrors b3PlaneResult).
type PlaneResult struct {
	Plane Plane
	Point Vec3
	// TriangleIndex is the Mesh or HeightField triangle the plane came from (0 for other shape types,
	// and relative to the child mesh for a Compound mesh child).
	TriangleIndex int32
	// ChildIndex is the Compound child the plane came from (0 for other shape types).
	ChildIndex int32
	// MaterialIndex indexes the shape's surface materials (0 for single-material shapes).
	MaterialIndex int32
}

// BodyTOIResult is the result of Body.TimeOfImpactMover (mirrors b3BodyTOIResult).
type BodyTOIResult struct {
	// Hit reports whether the mover touches a shape on the body during the sweep. On a miss Shape is
	// zero and Fraction is 1.
	Hit bool
	// Shape is the first shape hit.
	Shape Shape
	// Point is the hit point in world space.
	Point Pos
	// Normal is the hit normal, pointing from the body to the mover.
	Normal Vec3
	// Fraction is the sweep time of the collision in (0, 1), or 1 on a miss.
	Fraction float32
}

// BodyPlaneResult pairs a shape with a character-mover PlaneResult (mirrors b3BodyPlaneResult).
type BodyPlaneResult struct {
	Shape  Shape
	Result PlaneResult
}

// PlaneResultFcn visits origin-relative collision planes gathered by World.CollideMover (mirrors b3PlaneResultFcn).
// Return true to continue gathering planes or false to stop early.
type PlaneResultFcn func(shape Shape, planes []PlaneResult) bool

// CollisionPlane configures a constraint plane for SolvePlanes and ClipVector (mirrors b3CollisionPlane).
type CollisionPlane struct {
	Plane        Plane
	PushLimit    float32 // math.MaxFloat32 for rigid collision; lower positive values for soft push
	Push         float32 // solved push written by SolvePlanes and consumed by ClipVector
	ClipVelocity bool    // true to clip velocity on this plane when Push > 0
}

// PlaneSolverResult holds the resolved displacement delta and iteration count from SolvePlanes (mirrors b3PlaneSolverResult).
type PlaneSolverResult struct {
	Delta          Vec3
	IterationCount int
}

// ---------------------------------------------------------------------------
// World & Body Spatial Queries and Character Mover (box3d/box3d.h & collision.h)
// ---------------------------------------------------------------------------

func validateWorldAABB(b AABB) error {
	if !isFiniteVec3(b.LowerBound) || !isFiniteVec3(b.UpperBound) {
		return ErrNonFinite
	}
	if b.LowerBound.X > b.UpperBound.X || b.LowerBound.Y > b.UpperBound.Y || b.LowerBound.Z > b.UpperBound.Z {
		return ErrInvalidConfig
	}
	limit := math.Max(effectiveHugeCoord(), float64(1.0e30))
	if !expectedDoublePrecision {
		limit = effectiveHugeCoord()
	}
	if math.Abs(float64(b.LowerBound.X)) > limit || math.Abs(float64(b.LowerBound.Y)) > limit || math.Abs(float64(b.LowerBound.Z)) > limit ||
		math.Abs(float64(b.UpperBound.X)) > limit || math.Abs(float64(b.UpperBound.Y)) > limit || math.Abs(float64(b.UpperBound.Z)) > limit {
		return ErrInvalidConfig
	}
	return nil
}

func validateWorldTranslation(v Vec3) error {
	if !isFiniteVec3(v) {
		return ErrNonFinite
	}
	maxDisp := 2.0 * math.Max(effectiveHugeCoord(), effectiveLocalHugeCoord())
	if math.Abs(float64(v.X)) > maxDisp || math.Abs(float64(v.Y)) > maxDisp || math.Abs(float64(v.Z)) > maxDisp {
		return ErrInvalidConfig
	}
	return nil
}

func validateCastFraction(maxFraction float32) error {
	if !isFinite32(maxFraction) {
		return ErrNonFinite
	}
	if maxFraction < 0 || float64(maxFraction) >= effectiveLocalHugeCoord() {
		return ErrInvalidConfig
	}
	return nil
}

// OverlapAABB invokes fn for every shape in w whose broad-phase AABB overlaps aabb and matches filter (mirrors b3World_OverlapAABB).
func (w World) OverlapAABB(aabb AABB, filter QueryFilter, fn OverlapResultFcn) (TreeStats, error) {
	return w.overlapAABB(aabb, filter, fn, false)
}

// OverlapAABBStatic is OverlapAABB restricted to shapes on static bodies (mirrors b3World_OverlapAABB_Static).
// See the static-only query rules on CastRayStatic.
func (w World) OverlapAABBStatic(aabb AABB, filter QueryFilter, fn OverlapResultFcn) (TreeStats, error) {
	return w.overlapAABB(aabb, filter, fn, true)
}

func (w World) overlapAABB(aabb AABB, filter QueryFilter, fn OverlapResultFcn, staticOnly bool) (TreeStats, error) {
	if !isWorldLive(w) {
		return TreeStats{}, ErrInvalidWorld
	}
	if !staticOnly && isWorldStepLocked(w.index1-1) {
		return TreeStats{}, ErrWorldLocked
	}
	if fn == nil {
		return TreeStats{}, ErrInvalidConfig
	}
	if err := validateWorldAABB(aabb); err != nil {
		return TreeStats{}, err
	}

	w0 := w.index1 - 1
	if staticOnly {
		beginWorldStaticQuery(w0)
		defer endWorldStaticQuery(w0)
	} else {
		beginWorldQuery(w0)
		defer endWorldQuery(w0)
	}

	st := overlapStatePool.Get().(*overlapCallState)
	st.worldGen = w.generation
	st.fn = fn
	st.out = nil
	cs := allocCallSlot(st)
	defer func() {
		freeCallSlot(cs)
		st.fn = nil
		overlapStatePool.Put(st)
	}()

	stats, ok := backendWorldOverlapAABB(w.Store(), aabb, filter, cs, staticOnly)
	if !ok {
		return TreeStats{}, ErrInvalidWorld
	}
	return stats, nil
}

// AppendOverlapAABB appends all shapes in w whose broad-phase AABBs overlap aabb (matching filter) to dst with zero closure allocations.
func (w World) AppendOverlapAABB(dst []Shape, aabb AABB, filter QueryFilter) ([]Shape, TreeStats, error) {
	return w.appendOverlapAABB(dst, aabb, filter, false)
}

// AppendOverlapAABBStatic is AppendOverlapAABB restricted to shapes on static bodies (mirrors b3World_OverlapAABB_Static).
// See the static-only query rules on CastRayStatic.
func (w World) AppendOverlapAABBStatic(dst []Shape, aabb AABB, filter QueryFilter) ([]Shape, TreeStats, error) {
	return w.appendOverlapAABB(dst, aabb, filter, true)
}

func (w World) appendOverlapAABB(dst []Shape, aabb AABB, filter QueryFilter, staticOnly bool) ([]Shape, TreeStats, error) {
	if !isWorldLive(w) {
		return dst, TreeStats{}, ErrInvalidWorld
	}
	if !staticOnly && isWorldStepLocked(w.index1-1) {
		return dst, TreeStats{}, ErrWorldLocked
	}
	if err := validateWorldAABB(aabb); err != nil {
		return dst, TreeStats{}, err
	}

	w0 := w.index1 - 1
	if staticOnly {
		beginWorldStaticQuery(w0)
		defer endWorldStaticQuery(w0)
	} else {
		beginWorldQuery(w0)
		defer endWorldQuery(w0)
	}

	st := overlapStatePool.Get().(*overlapCallState)
	st.worldGen = w.generation
	st.fn = nil
	st.out = dst
	cs := allocCallSlot(st)

	stats, ok := backendWorldOverlapAABB(w.Store(), aabb, filter, cs, staticOnly)
	out := st.out
	st.out = nil
	freeCallSlot(cs)
	overlapStatePool.Put(st)
	if !ok {
		return dst, TreeStats{}, ErrInvalidWorld
	}
	return out, stats, nil
}

// OverlapShape invokes fn for every shape in w overlapping origin-relative proxy and matching filter (mirrors b3World_OverlapShape).
func (w World) OverlapShape(origin Pos, proxy ShapeProxy, filter QueryFilter, fn OverlapResultFcn) (TreeStats, error) {
	return w.overlapShape(origin, proxy, filter, fn, false)
}

// OverlapShapeStatic is OverlapShape restricted to shapes on static bodies (mirrors b3World_OverlapShape_Static).
// See the static-only query rules on CastRayStatic.
func (w World) OverlapShapeStatic(origin Pos, proxy ShapeProxy, filter QueryFilter, fn OverlapResultFcn) (TreeStats, error) {
	return w.overlapShape(origin, proxy, filter, fn, true)
}

func (w World) overlapShape(origin Pos, proxy ShapeProxy, filter QueryFilter, fn OverlapResultFcn, staticOnly bool) (TreeStats, error) {
	if !isWorldLive(w) {
		return TreeStats{}, ErrInvalidWorld
	}
	if !staticOnly && isWorldStepLocked(w.index1-1) {
		return TreeStats{}, ErrWorldLocked
	}
	if fn == nil {
		return TreeStats{}, ErrInvalidConfig
	}
	if err := isBoundedPos(origin); err != nil {
		return TreeStats{}, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return TreeStats{}, err
	}

	w0 := w.index1 - 1
	if staticOnly {
		beginWorldStaticQuery(w0)
		defer endWorldStaticQuery(w0)
	} else {
		beginWorldQuery(w0)
		defer endWorldQuery(w0)
	}

	st := overlapStatePool.Get().(*overlapCallState)
	st.worldGen = w.generation
	st.fn = fn
	st.out = nil
	cs := allocCallSlot(st)
	defer func() {
		freeCallSlot(cs)
		st.fn = nil
		overlapStatePool.Put(st)
	}()

	stats, ok := backendWorldOverlapShape(w.Store(), origin, proxy, filter, cs, staticOnly)
	if !ok {
		return TreeStats{}, ErrInvalidWorld
	}
	return stats, nil
}

// AppendOverlapShape appends all shapes in w overlapping origin-relative proxy (matching filter) to dst with zero closure allocations.
func (w World) AppendOverlapShape(dst []Shape, origin Pos, proxy ShapeProxy, filter QueryFilter) ([]Shape, TreeStats, error) {
	return w.appendOverlapShape(dst, origin, proxy, filter, false)
}

// AppendOverlapShapeStatic is AppendOverlapShape restricted to shapes on static bodies (mirrors b3World_OverlapShape_Static).
// See the static-only query rules on CastRayStatic.
func (w World) AppendOverlapShapeStatic(dst []Shape, origin Pos, proxy ShapeProxy, filter QueryFilter) ([]Shape, TreeStats, error) {
	return w.appendOverlapShape(dst, origin, proxy, filter, true)
}

func (w World) appendOverlapShape(dst []Shape, origin Pos, proxy ShapeProxy, filter QueryFilter, staticOnly bool) ([]Shape, TreeStats, error) {
	if !isWorldLive(w) {
		return dst, TreeStats{}, ErrInvalidWorld
	}
	if !staticOnly && isWorldStepLocked(w.index1-1) {
		return dst, TreeStats{}, ErrWorldLocked
	}
	if err := isBoundedPos(origin); err != nil {
		return dst, TreeStats{}, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return dst, TreeStats{}, err
	}

	w0 := w.index1 - 1
	if staticOnly {
		beginWorldStaticQuery(w0)
		defer endWorldStaticQuery(w0)
	} else {
		beginWorldQuery(w0)
		defer endWorldQuery(w0)
	}

	st := overlapStatePool.Get().(*overlapCallState)
	st.worldGen = w.generation
	st.fn = nil
	st.out = dst
	cs := allocCallSlot(st)

	stats, ok := backendWorldOverlapShape(w.Store(), origin, proxy, filter, cs, staticOnly)
	out := st.out
	st.out = nil
	freeCallSlot(cs)
	overlapStatePool.Put(st)
	if !ok {
		return dst, TreeStats{}, ErrInvalidWorld
	}
	return out, stats, nil
}

// CastRay casts a ray from origin along translation into w, invoking fn for each candidate hit (mirrors b3World_CastRay).
func (w World) CastRay(origin Pos, translation Vec3, filter QueryFilter, fn CastResultFcn) (TreeStats, error) {
	return w.castRay(origin, translation, filter, fn, false)
}

// CastRayStatic is CastRay restricted to shapes on static bodies (mirrors b3World_CastRay_Static).
//
// Static-only query rules, shared by every *Static world query:
//
//   - Only the static broad-phase tree is traversed, so kinematic and dynamic bodies are never reported.
//   - Unlike the general queries, a static-only query does not return ErrWorldLocked while w is
//     stepping. It may be called from another goroutine during World.Step and from inside a mid-step
//     callback such as PreSolveCallback or CustomFilterCallback.
//   - It must not run concurrently with anything that creates, destroys, moves, or otherwise mutates
//     bodies or shapes in w, or with World.Destroy. Mutations attempted while a static-only query is
//     in flight return ErrWorldLocked, but one already in progress on another goroutine is not
//     detected. World.Step is not a mutation in this sense and is never blocked by a static-only
//     query.
//   - Static-only queries are not written to a Recording.
//
// Upstream describes these as a targeted workaround that may be removed later, not as a general
// strategy for concurrent queries.
func (w World) CastRayStatic(origin Pos, translation Vec3, filter QueryFilter, fn CastResultFcn) (TreeStats, error) {
	return w.castRay(origin, translation, filter, fn, true)
}

func (w World) castRay(origin Pos, translation Vec3, filter QueryFilter, fn CastResultFcn, staticOnly bool) (TreeStats, error) {
	if !isWorldLive(w) {
		return TreeStats{}, ErrInvalidWorld
	}
	if !staticOnly && isWorldStepLocked(w.index1-1) {
		return TreeStats{}, ErrWorldLocked
	}
	if fn == nil {
		return TreeStats{}, ErrInvalidConfig
	}
	if err := isBoundedRay(origin, translation); err != nil {
		return TreeStats{}, err
	}

	w0 := w.index1 - 1
	if staticOnly {
		beginWorldStaticQuery(w0)
		defer endWorldStaticQuery(w0)
	} else {
		beginWorldQuery(w0)
		defer endWorldQuery(w0)
	}

	st := castStatePool.Get().(*castCallState)
	st.worldGen = w.generation
	st.fn = fn
	st.out = nil
	cs := allocCallSlot(st)
	defer func() {
		freeCallSlot(cs)
		st.fn = nil
		castStatePool.Put(st)
	}()

	stats, ok := backendWorldCastRay(w.Store(), origin, translation, filter, cs, staticOnly)
	if !ok {
		return TreeStats{}, ErrInvalidWorld
	}
	return stats, nil
}

// AppendCastRay appends all unclipped ray hits along origin -> origin+translation in w (matching filter) to dst with zero closure allocations.
func (w World) AppendCastRay(dst []CastHit, origin Pos, translation Vec3, filter QueryFilter) ([]CastHit, TreeStats, error) {
	return w.appendCastRay(dst, origin, translation, filter, false)
}

// AppendCastRayStatic is AppendCastRay restricted to shapes on static bodies (mirrors b3World_CastRay_Static).
// See the static-only query rules on CastRayStatic.
func (w World) AppendCastRayStatic(dst []CastHit, origin Pos, translation Vec3, filter QueryFilter) ([]CastHit, TreeStats, error) {
	return w.appendCastRay(dst, origin, translation, filter, true)
}

func (w World) appendCastRay(dst []CastHit, origin Pos, translation Vec3, filter QueryFilter, staticOnly bool) ([]CastHit, TreeStats, error) {
	if !isWorldLive(w) {
		return dst, TreeStats{}, ErrInvalidWorld
	}
	if !staticOnly && isWorldStepLocked(w.index1-1) {
		return dst, TreeStats{}, ErrWorldLocked
	}
	if err := isBoundedRay(origin, translation); err != nil {
		return dst, TreeStats{}, err
	}

	w0 := w.index1 - 1
	if staticOnly {
		beginWorldStaticQuery(w0)
		defer endWorldStaticQuery(w0)
	} else {
		beginWorldQuery(w0)
		defer endWorldQuery(w0)
	}

	st := castStatePool.Get().(*castCallState)
	st.worldGen = w.generation
	st.fn = nil
	st.out = dst
	cs := allocCallSlot(st)

	stats, ok := backendWorldCastRay(w.Store(), origin, translation, filter, cs, staticOnly)
	out := st.out
	st.out = nil
	freeCallSlot(cs)
	castStatePool.Put(st)
	if !ok {
		return dst, TreeStats{}, ErrInvalidWorld
	}
	return out, stats, nil
}

// CastShape sweeps origin-relative proxy along translation through w, invoking fn for each hit (mirrors b3World_CastShape).
func (w World) CastShape(origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, fn CastResultFcn) (TreeStats, error) {
	return w.castShape(origin, proxy, translation, filter, fn, false)
}

// CastShapeStatic is CastShape restricted to shapes on static bodies (mirrors b3World_CastShape_Static).
// See the static-only query rules on CastRayStatic.
func (w World) CastShapeStatic(origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, fn CastResultFcn) (TreeStats, error) {
	return w.castShape(origin, proxy, translation, filter, fn, true)
}

func (w World) castShape(origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, fn CastResultFcn, staticOnly bool) (TreeStats, error) {
	if !isWorldLive(w) {
		return TreeStats{}, ErrInvalidWorld
	}
	if !staticOnly && isWorldStepLocked(w.index1-1) {
		return TreeStats{}, ErrWorldLocked
	}
	if fn == nil {
		return TreeStats{}, ErrInvalidConfig
	}
	if err := isBoundedPos(origin); err != nil {
		return TreeStats{}, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return TreeStats{}, err
	}
	if err := validateWorldTranslation(translation); err != nil {
		return TreeStats{}, err
	}

	w0 := w.index1 - 1
	if staticOnly {
		beginWorldStaticQuery(w0)
		defer endWorldStaticQuery(w0)
	} else {
		beginWorldQuery(w0)
		defer endWorldQuery(w0)
	}

	st := castStatePool.Get().(*castCallState)
	st.worldGen = w.generation
	st.fn = fn
	st.out = nil
	cs := allocCallSlot(st)
	defer func() {
		freeCallSlot(cs)
		st.fn = nil
		castStatePool.Put(st)
	}()

	stats, ok := backendWorldCastShape(w.Store(), origin, proxy, translation, filter, cs, staticOnly)
	if !ok {
		return TreeStats{}, ErrInvalidWorld
	}
	return stats, nil
}

// AppendCastShape appends all unclipped shape-cast hits of origin-relative proxy along translation in w to dst with zero closure allocations.
func (w World) AppendCastShape(dst []CastHit, origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter) ([]CastHit, TreeStats, error) {
	return w.appendCastShape(dst, origin, proxy, translation, filter, false)
}

// AppendCastShapeStatic is AppendCastShape restricted to shapes on static bodies (mirrors b3World_CastShape_Static).
// See the static-only query rules on CastRayStatic.
func (w World) AppendCastShapeStatic(dst []CastHit, origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter) ([]CastHit, TreeStats, error) {
	return w.appendCastShape(dst, origin, proxy, translation, filter, true)
}

func (w World) appendCastShape(dst []CastHit, origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, staticOnly bool) ([]CastHit, TreeStats, error) {
	if !isWorldLive(w) {
		return dst, TreeStats{}, ErrInvalidWorld
	}
	if !staticOnly && isWorldStepLocked(w.index1-1) {
		return dst, TreeStats{}, ErrWorldLocked
	}
	if err := isBoundedPos(origin); err != nil {
		return dst, TreeStats{}, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return dst, TreeStats{}, err
	}
	if err := validateWorldTranslation(translation); err != nil {
		return dst, TreeStats{}, err
	}

	w0 := w.index1 - 1
	if staticOnly {
		beginWorldStaticQuery(w0)
		defer endWorldStaticQuery(w0)
	} else {
		beginWorldQuery(w0)
		defer endWorldQuery(w0)
	}

	st := castStatePool.Get().(*castCallState)
	st.worldGen = w.generation
	st.fn = nil
	st.out = dst
	cs := allocCallSlot(st)

	stats, ok := backendWorldCastShape(w.Store(), origin, proxy, translation, filter, cs, staticOnly)
	out := st.out
	st.out = nil
	freeCallSlot(cs)
	castStatePool.Put(st)
	if !ok {
		return dst, TreeStats{}, ErrInvalidWorld
	}
	return out, stats, nil
}

// CastMover sweeps an origin-relative capsule mover along translation through w, returning the safe translation fraction in [0, 1]
// (pass nil filterFcn when no custom per-shape filter callback is needed; mirrors b3World_CastMover).
func (w World) CastMover(origin Pos, mover Capsule, translation Vec3, filter QueryFilter, filterFcn MoverFilterFcn) (float32, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return 0, ErrWorldLocked
	}
	if err := isBoundedPos(origin); err != nil {
		return 0, err
	}
	if err := validateCapsule(mover); err != nil {
		return 0, err
	}
	if err := validateWorldTranslation(translation); err != nil {
		return 0, err
	}

	w0 := w.index1 - 1
	beginWorldQuery(w0)
	defer endWorldQuery(w0)

	var cs int32 = -1
	hasFilter := filterFcn != nil
	if hasFilter {
		st := moverFilterPool.Get().(*moverFilterCallState)
		st.worldGen = w.generation
		st.fn = filterFcn
		cs = allocCallSlot(st)
		defer func() {
			freeCallSlot(cs)
			st.fn = nil
			moverFilterPool.Put(st)
		}()
	}

	frac, ok := backendWorldCastMover(w.Store(), origin, mover, translation, filter, cs, hasFilter)
	if !ok {
		return 0, ErrInvalidWorld
	}
	return frac, nil
}

// CollideMover gathers origin-relative collision planes between capsule mover and shapes in w via fn (mirrors b3World_CollideMover).
func (w World) CollideMover(origin Pos, mover Capsule, filter QueryFilter, fn PlaneResultFcn) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if fn == nil {
		return ErrInvalidConfig
	}
	if err := isBoundedPos(origin); err != nil {
		return err
	}
	if err := validateCapsule(mover); err != nil {
		return err
	}

	w0 := w.index1 - 1
	beginWorldQuery(w0)
	defer endWorldQuery(w0)

	st := planeStatePool.Get().(*planeResultCallState)
	st.worldGen = w.generation
	st.fn = fn
	st.out = nil
	cs := allocCallSlot(st)
	defer func() {
		freeCallSlot(cs)
		st.fn = nil
		planeStatePool.Put(st)
	}()

	if !backendWorldCollideMover(w.Store(), origin, mover, filter, cs) {
		return ErrInvalidWorld
	}
	return nil
}

// AppendCollideMover appends all origin-relative collision planes between capsule mover and shapes in w to dst with zero closure allocations.
func (w World) AppendCollideMover(dst []BodyPlaneResult, origin Pos, mover Capsule, filter QueryFilter) ([]BodyPlaneResult, error) {
	if !isWorldLive(w) {
		return dst, ErrInvalidWorld
	}
	if isWorldStepLocked(w.index1 - 1) {
		return dst, ErrWorldLocked
	}
	if err := isBoundedPos(origin); err != nil {
		return dst, err
	}
	if err := validateCapsule(mover); err != nil {
		return dst, err
	}

	w0 := w.index1 - 1
	beginWorldQuery(w0)
	defer endWorldQuery(w0)

	st := planeStatePool.Get().(*planeResultCallState)
	st.worldGen = w.generation
	st.fn = nil
	st.out = dst
	cs := allocCallSlot(st)

	ok := backendWorldCollideMover(w.Store(), origin, mover, filter, cs)
	out := st.out
	st.out = nil
	freeCallSlot(cs)
	planeStatePool.Put(st)
	if !ok {
		return dst, ErrInvalidWorld
	}
	return out, nil
}

func validateBodyTransformParam(xf Transform) (Transform, error) {
	if err := isBoundedPos(xf.P); err != nil {
		return Transform{}, err
	}
	if xf.Q.X == 0 && xf.Q.Y == 0 && xf.Q.Z == 0 && xf.Q.W == 0 {
		xf.Q = IdentityQuat()
	} else if err := isValidQuat(xf.Q); err != nil {
		return Transform{}, err
	}
	return xf, nil
}

// CastRay casts a ray against all shapes attached to b evaluated at explicit world pose bodyTransform (mirrors b3Body_CastRay).
func (b Body) CastRay(origin Pos, translation Vec3, filter QueryFilter, maxFraction float32, bodyTransform Transform) (BodyCastResult, error) {
	if !b.checkWorldLive() {
		return BodyCastResult{}, ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return BodyCastResult{}, ErrWorldLocked
	}
	if err := isBoundedRay(origin, translation); err != nil {
		return BodyCastResult{}, err
	}
	if err := validateCastFraction(maxFraction); err != nil {
		return BodyCastResult{}, err
	}
	bxf, err := validateBodyTransformParam(bodyTransform)
	if err != nil {
		return BodyCastResult{}, err
	}
	return backendBodyCastRay(b, origin, translation, filter, maxFraction, bxf)
}

// CastShape sweeps origin-relative proxy along translation against b evaluated at explicit world pose bodyTransform (mirrors b3Body_CastShape).
func (b Body) CastShape(origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, maxFraction float32, canEncroach bool, bodyTransform Transform) (BodyCastResult, error) {
	if !b.checkWorldLive() {
		return BodyCastResult{}, ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return BodyCastResult{}, ErrWorldLocked
	}
	if err := isBoundedPos(origin); err != nil {
		return BodyCastResult{}, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return BodyCastResult{}, err
	}
	if err := validateWorldTranslation(translation); err != nil {
		return BodyCastResult{}, err
	}
	if err := validateCastFraction(maxFraction); err != nil {
		return BodyCastResult{}, err
	}
	bxf, err := validateBodyTransformParam(bodyTransform)
	if err != nil {
		return BodyCastResult{}, err
	}
	return backendBodyCastShape(b, origin, proxy, translation, filter, maxFraction, canEncroach, bxf)
}

// OverlapShape reports whether origin-relative proxy overlaps any shape on b evaluated at explicit world pose bodyTransform (mirrors b3Body_OverlapShape).
func (b Body) OverlapShape(origin Pos, proxy ShapeProxy, filter QueryFilter, bodyTransform Transform) (bool, error) {
	if !b.checkWorldLive() {
		return false, ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return false, ErrWorldLocked
	}
	if err := isBoundedPos(origin); err != nil {
		return false, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return false, err
	}
	bxf, err := validateBodyTransformParam(bodyTransform)
	if err != nil {
		return false, err
	}
	return backendBodyOverlapShape(b.packed(), origin, proxy, filter, bxf)
}

// AppendCollideMover appends up to maxPlanes origin-relative collision planes between capsule mover and b (at bodyTransform) to dst
// (pass maxPlanes <= 0 to use default capacity 64; mirrors b3Body_CollideMover).
func (b Body) AppendCollideMover(dst []BodyPlaneResult, origin Pos, mover Capsule, filter QueryFilter, bodyTransform Transform, maxPlanes int) ([]BodyPlaneResult, error) {
	if !b.checkWorldLive() {
		return dst, ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return dst, ErrWorldLocked
	}
	if err := isBoundedPos(origin); err != nil {
		return dst, err
	}
	if err := validateCapsule(mover); err != nil {
		return dst, err
	}
	bxf, err := validateBodyTransformParam(bodyTransform)
	if err != nil {
		return dst, err
	}
	if maxPlanes <= 0 {
		maxPlanes = 64
	}
	if maxPlanes > 4096 {
		return dst, ErrInvalidConfig
	}
	return backendBodyCollideMover(b, dst, origin, mover, filter, bxf, maxPlanes)
}

// CollideMover returns origin-relative collision planes between capsule mover and b evaluated at bodyTransform.
func (b Body) CollideMover(origin Pos, mover Capsule, filter QueryFilter, bodyTransform Transform) ([]BodyPlaneResult, error) {
	return b.AppendCollideMover(nil, origin, mover, filter, bodyTransform, 64)
}

// TimeOfImpactMover sweeps origin-relative capsule mover along moverTranslation while b moves from
// world pose bodyTransform1 to bodyTransform2 over the same interval, and returns the first time
// they touch (mirrors b3Body_TimeOfImpactMover).
//
// Only sphere, capsule, and hull shapes on b are considered. A shape the mover already overlaps at
// the start of the sweep is ignored, so the mover can still hit a different, non-overlapped shape.
// The explicit transforms are used instead of b's current pose; a zero quaternion means identity.
func (b Body) TimeOfImpactMover(origin Pos, mover Capsule, moverTranslation Vec3, filter QueryFilter, bodyTransform1, bodyTransform2 Transform) (BodyTOIResult, error) {
	if !b.checkWorldLive() {
		return BodyTOIResult{}, ErrInvalidBody
	}
	if isWorldStepLocked(b.world0) {
		return BodyTOIResult{}, ErrWorldLocked
	}
	if err := isBoundedPos(origin); err != nil {
		return BodyTOIResult{}, err
	}
	if err := validateCapsule(mover); err != nil {
		return BodyTOIResult{}, err
	}
	if err := validateWorldTranslation(moverTranslation); err != nil {
		return BodyTOIResult{}, err
	}
	bxf1, err := validateBodyTransformParam(bodyTransform1)
	if err != nil {
		return BodyTOIResult{}, err
	}
	bxf2, err := validateBodyTransformParam(bodyTransform2)
	if err != nil {
		return BodyTOIResult{}, err
	}
	return backendBodyTimeOfImpactMover(b, origin, mover, moverTranslation, filter, bxf1, bxf2)
}

// SolvePlanes resolves targetDelta against planes in-place, updating planes[i].Push for each plane and returning the
// satisfied movement delta and solver iteration count (mirrors b3SolvePlanes).
func SolvePlanes(targetDelta Vec3, planes []CollisionPlane) (PlaneSolverResult, error) {
	if !isFiniteVec3(targetDelta) {
		return PlaneSolverResult{}, ErrNonFinite
	}
	for i := range planes {
		pl := &planes[i]
		if !isFiniteVec3(pl.Plane.Normal) || !isFinite32(pl.Plane.Offset) || !isFinite32(pl.PushLimit) {
			return PlaneSolverResult{}, ErrNonFinite
		}
		if !pl.Plane.Normal.IsNormalized() || pl.PushLimit < 0 {
			return PlaneSolverResult{}, ErrInvalidConfig
		}
	}
	for i := range planes {
		planes[i].Push = 0
	}

	slop := float32(0.005 * currentLengthUnits())
	delta := targetDelta
	tolerance := slop

	iteration := 0
	for ; iteration < 20; iteration++ {
		var totalPush float32
		for i := range planes {
			plane := &planes[i]
			separation := plane.Plane.Separation(delta) + slop
			push := -separation
			accumulated := plane.Push
			plane.Push = ClampFloat(plane.Push+push, 0.0, plane.PushLimit)
			push = plane.Push - accumulated
			delta = delta.MulAdd(push, plane.Plane.Normal)
			totalPush += absF32(push)
		}
		if totalPush < tolerance {
			break
		}
	}
	return PlaneSolverResult{
		Delta:          delta,
		IterationCount: iteration,
	}, nil
}

// ClipVector projects vector out of any plane in planes that has Push != 0 and ClipVelocity == true (mirrors b3ClipVector).
func ClipVector(vector Vec3, planes []CollisionPlane) (Vec3, error) {
	if !isFiniteVec3(vector) {
		return Vec3{}, ErrNonFinite
	}
	for i := range planes {
		pl := &planes[i]
		if pl.Push == 0 || !pl.ClipVelocity {
			continue
		}
		if !isFiniteVec3(pl.Plane.Normal) || !isFinite32(pl.Push) {
			return Vec3{}, ErrNonFinite
		}
		if !pl.Plane.Normal.IsNormalized() {
			return Vec3{}, ErrInvalidConfig
		}
	}
	v := vector
	for i := range planes {
		pl := &planes[i]
		if pl.Push == 0 || !pl.ClipVelocity {
			continue
		}
		d := minF32(0.0, v.Dot(pl.Plane.Normal))
		v = v.MulSub(d, pl.Plane.Normal)
	}
	return v, nil
}

// ---------------------------------------------------------------------------
// Standalone DynamicTree (box3d/collision.h)
// ---------------------------------------------------------------------------

// DynamicTree is an opaque, pointer-free by-value handle to a standalone dynamic AABB BVH tree (mirrors b3DynamicTree).
// Call DynamicTree.Destroy when no longer needed.
type DynamicTree struct {
	index1     uint32
	generation uint32
}

// IsZero reports whether t is the zero (null) handle.
func (t DynamicTree) IsZero() bool { return t.index1 == 0 }

// Store packs t into a uint64 value.
func (t DynamicTree) Store() uint64 { return (uint64(t.index1) << 32) | uint64(t.generation) }

// LoadDynamicTree unpacks a uint64 created by DynamicTree.Store.
func LoadDynamicTree(v uint64) DynamicTree {
	return DynamicTree{index1: uint32(v >> 32), generation: uint32(v)}
}

// TreeProxyHit records a proxy ID and userData visited by DynamicTree.AppendQuery.
type TreeProxyHit struct {
	ProxyID  int
	UserData uint64
}

// TreeQueryFcn visits leaf proxies overlapping an AABB in DynamicTree.Query (mirrors b3TreeQueryCallbackFcn).
// Return true to continue or false to stop early.
type TreeQueryFcn func(proxyID int, userData uint64) bool

// TreeQueryClosestFcn updates and returns the minimum squared distance to user objects in proxyID during DynamicTree.QueryClosest
// (mirrors b3TreeQueryClosestCallbackFcn).
type TreeQueryClosestFcn func(distanceSqrMin float32, proxyID int, userData uint64) float32

// TreeRayCastFcn processes a ray intersection against leaf proxyID in DynamicTree.RayCast (mirrors b3TreeRayCastCallbackFcn).
// Return 0 to stop, a fraction in (0, input.MaxFraction) to clip the ray, or input.MaxFraction to continue without clipping.
type TreeRayCastFcn func(input RayCastInput, proxyID int, userData uint64) float32

// TreeBoxCastFcn processes a swept AABB intersection against leaf proxyID in DynamicTree.BoxCast (mirrors b3TreeBoxCastCallbackFcn).
// Return 0 to stop, a fraction in (0, input.MaxFraction) to clip the sweep, or input.MaxFraction to continue without clipping.
type TreeBoxCastFcn func(input BoxCastInput, proxyID int, userData uint64) float32

type treeSlotState struct {
	generation uint32
	alive      bool
	queryDepth int
}

var (
	treeMu    sync.Mutex
	treeSlots []treeSlotState
	treeFree  []uint32
)

func allocTreeSlotLocked() (uint32, uint32) {
	if n := len(treeFree); n > 0 {
		idx0 := treeFree[n-1]
		treeFree = treeFree[:n-1]
		s := &treeSlots[idx0]
		s.alive = true
		s.queryDepth = 0
		return idx0, s.generation
	}
	idx0 := uint32(len(treeSlots))
	treeSlots = append(treeSlots, treeSlotState{generation: 1, alive: true})
	return idx0, 1
}

func recycleTreeSlotLocked(idx0 uint32) {
	s := &treeSlots[idx0]
	s.alive = false
	s.queryDepth = 0
	s.generation++
	if s.generation == 0 {
		s.generation = 1
	}
	treeFree = append(treeFree, idx0)
}

func checkTreeValidLocked(t DynamicTree) (int32, bool) {
	if t.index1 == 0 || int(t.index1-1) >= len(treeSlots) {
		return -1, false
	}
	s := &treeSlots[t.index1-1]
	if !s.alive || s.generation != t.generation {
		return -1, false
	}
	return int32(t.index1 - 1), true
}

func beginTreeRead(t DynamicTree) (int32, error) {
	treeMu.Lock()
	defer treeMu.Unlock()
	slot, ok := checkTreeValidLocked(t)
	if !ok {
		return -1, ErrInvalidDynamicTree
	}
	treeSlots[slot].queryDepth++
	return slot, nil
}

func endTreeRead(slot int32) {
	treeMu.Lock()
	if slot >= 0 && int(slot) < len(treeSlots) && treeSlots[slot].queryDepth > 0 {
		treeSlots[slot].queryDepth--
	}
	treeMu.Unlock()
}

// NewDynamicTree allocates a new standalone dynamic AABB tree with an optional proxyCapacity hint (clamped >= 16 by Box3D; mirrors b3DynamicTree_Create).
func NewDynamicTree(proxyCapacity int) (DynamicTree, error) {
	if proxyCapacity < 0 || proxyCapacity > (1<<20) {
		return DynamicTree{}, ErrInvalidConfig
	}
	treeMu.Lock()
	defer treeMu.Unlock()
	idx0, gen := allocTreeSlotLocked()
	if !backendTreeCreateAt(int32(idx0), int32(proxyCapacity)) {
		recycleTreeSlotLocked(idx0)
		return DynamicTree{}, ErrInvalidConfig
	}
	return DynamicTree{index1: idx0 + 1, generation: gen}, nil
}

// IsValid reports whether t refers to a live DynamicTree handle.
func (t DynamicTree) IsValid() bool {
	if t.index1 == 0 {
		return false
	}
	treeMu.Lock()
	_, ok := checkTreeValidLocked(t)
	treeMu.Unlock()
	return ok
}

// Destroy releases t's native node pool (returns ErrWorldLocked if called inside an active query callback on t; mirrors b3DynamicTree_Destroy).
func (t DynamicTree) Destroy() error {
	treeMu.Lock()
	defer treeMu.Unlock()
	slot, ok := checkTreeValidLocked(t)
	if !ok {
		return ErrInvalidDynamicTree
	}
	if treeSlots[slot].queryDepth > 0 {
		return ErrWorldLocked
	}
	backendTreeFreeAt(slot)
	recycleTreeSlotLocked(uint32(slot))
	return nil
}

func validateTreeAABB(b AABB) error {
	if !isFiniteVec3(b.LowerBound) || !isFiniteVec3(b.UpperBound) {
		return ErrNonFinite
	}
	if b.LowerBound.X > b.UpperBound.X || b.LowerBound.Y > b.UpperBound.Y || b.LowerBound.Z > b.UpperBound.Z {
		return ErrInvalidGeometry
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(b.LowerBound.X)) > limit || math.Abs(float64(b.LowerBound.Y)) > limit || math.Abs(float64(b.LowerBound.Z)) > limit ||
		math.Abs(float64(b.UpperBound.X)) > limit || math.Abs(float64(b.UpperBound.Y)) > limit || math.Abs(float64(b.UpperBound.Z)) > limit {
		return ErrInvalidGeometry
	}
	return nil
}

// CreateProxy inserts a leaf proxy with aabb, categoryBits, and userData into t and returns its proxyID (mirrors b3DynamicTree_CreateProxy).
func (t DynamicTree) CreateProxy(aabb AABB, categoryBits, userData uint64) (int, error) {
	if err := validateTreeAABB(aabb); err != nil {
		return DynamicTreeNull, err
	}
	treeMu.Lock()
	defer treeMu.Unlock()
	slot, ok := checkTreeValidLocked(t)
	if !ok {
		return DynamicTreeNull, ErrInvalidDynamicTree
	}
	if treeSlots[slot].queryDepth > 0 {
		return DynamicTreeNull, ErrWorldLocked
	}
	pid := backendTreeCreateProxy(slot, aabb, categoryBits, userData)
	if pid < 0 {
		return DynamicTreeNull, ErrInvalidGeometry
	}
	return int(pid), nil
}

// DestroyProxy removes leaf proxyID from t (safely rejecting invalid, freed, or internal node IDs; mirrors b3DynamicTree_DestroyProxy).
func (t DynamicTree) DestroyProxy(proxyID int) error {
	if proxyID < 0 {
		return ErrInvalidDynamicTree
	}
	treeMu.Lock()
	defer treeMu.Unlock()
	slot, ok := checkTreeValidLocked(t)
	if !ok {
		return ErrInvalidDynamicTree
	}
	if treeSlots[slot].queryDepth > 0 {
		return ErrWorldLocked
	}
	if !backendTreeDestroyProxy(slot, int32(proxyID)) {
		return ErrInvalidDynamicTree
	}
	return nil
}

// MoveProxy updates leaf proxyID to aabb by removing and reinserting it into t (mirrors b3DynamicTree_MoveProxy).
func (t DynamicTree) MoveProxy(proxyID int, aabb AABB) error {
	if proxyID < 0 {
		return ErrInvalidDynamicTree
	}
	if err := validateTreeAABB(aabb); err != nil {
		return err
	}
	treeMu.Lock()
	defer treeMu.Unlock()
	slot, ok := checkTreeValidLocked(t)
	if !ok {
		return ErrInvalidDynamicTree
	}
	if treeSlots[slot].queryDepth > 0 {
		return ErrWorldLocked
	}
	if !backendTreeMoveProxy(slot, int32(proxyID), aabb) {
		return ErrInvalidDynamicTree
	}
	return nil
}

// EnlargeProxy updates leaf proxyID to aabb and enlarges ancestor AABBs in-place without tree rotation, marking the
// touched nodes as moved until the next Rebuild(false) (mirrors b3DynamicTree_EnlargeProxy).
func (t DynamicTree) EnlargeProxy(proxyID int, aabb AABB) error {
	if proxyID < 0 {
		return ErrInvalidDynamicTree
	}
	if err := validateTreeAABB(aabb); err != nil {
		return err
	}
	treeMu.Lock()
	defer treeMu.Unlock()
	slot, ok := checkTreeValidLocked(t)
	if !ok {
		return ErrInvalidDynamicTree
	}
	if treeSlots[slot].queryDepth > 0 {
		return ErrWorldLocked
	}
	if !backendTreeEnlargeProxy(slot, int32(proxyID), aabb) {
		return ErrInvalidDynamicTree
	}
	return nil
}

// SetCategoryBits updates the collision category bitmask of leaf proxyID (mirrors b3DynamicTree_SetCategoryBits).
func (t DynamicTree) SetCategoryBits(proxyID int, categoryBits uint64) error {
	if proxyID < 0 {
		return ErrInvalidDynamicTree
	}
	treeMu.Lock()
	defer treeMu.Unlock()
	slot, ok := checkTreeValidLocked(t)
	if !ok {
		return ErrInvalidDynamicTree
	}
	if treeSlots[slot].queryDepth > 0 {
		return ErrWorldLocked
	}
	if !backendTreeSetCategoryBits(slot, int32(proxyID), categoryBits) {
		return ErrInvalidDynamicTree
	}
	return nil
}

// CategoryBits returns the collision category bitmask of leaf proxyID (mirrors b3DynamicTree_GetCategoryBits).
func (t DynamicTree) CategoryBits(proxyID int) (uint64, error) {
	if proxyID < 0 {
		return 0, ErrInvalidDynamicTree
	}
	slot, err := beginTreeRead(t)
	if err != nil {
		return 0, err
	}
	defer endTreeRead(slot)
	bits, ok := backendTreeGetCategoryBits(slot, int32(proxyID))
	if !ok {
		return 0, ErrInvalidDynamicTree
	}
	return bits, nil
}

// UserData returns the uint64 userData tag of leaf proxyID (mirrors b3DynamicTree_GetUserData).
func (t DynamicTree) UserData(proxyID int) (uint64, error) {
	if proxyID < 0 {
		return 0, ErrInvalidDynamicTree
	}
	slot, err := beginTreeRead(t)
	if err != nil {
		return 0, err
	}
	defer endTreeRead(slot)
	ud, ok := backendTreeGetUserData(slot, int32(proxyID))
	if !ok {
		return 0, ErrInvalidDynamicTree
	}
	return ud, nil
}

// AABB returns the stored AABB of leaf proxyID (mirrors b3DynamicTree_GetAABB).
func (t DynamicTree) AABB(proxyID int) (AABB, error) {
	if proxyID < 0 {
		return AABB{}, ErrInvalidDynamicTree
	}
	slot, err := beginTreeRead(t)
	if err != nil {
		return AABB{}, err
	}
	defer endTreeRead(slot)
	b, ok := backendTreeGetAABB(slot, int32(proxyID))
	if !ok {
		return AABB{}, ErrInvalidDynamicTree
	}
	return b, nil
}

// Query invokes fn for every leaf proxy in t overlapping aabb and matching maskBits (mirrors b3DynamicTree_Query).
func (t DynamicTree) Query(aabb AABB, maskBits uint64, requireAllBits bool, fn TreeQueryFcn) (TreeStats, error) {
	if fn == nil {
		return TreeStats{}, ErrInvalidConfig
	}
	if err := validateLocalQueryAABB(aabb); err != nil {
		return TreeStats{}, err
	}
	slot, err := beginTreeRead(t)
	if err != nil {
		return TreeStats{}, err
	}
	defer endTreeRead(slot)

	cs := allocCallSlot(fn)
	defer freeCallSlot(cs)
	stats, ok := backendTreeQuery(slot, aabb, maskBits, requireAllBits, cs)
	if !ok {
		return TreeStats{}, ErrInvalidDynamicTree
	}
	return stats, nil
}

// AppendQuery appends all leaf proxies in t overlapping aabb (matching maskBits) to dst with zero closure allocations.
func (t DynamicTree) AppendQuery(dst []TreeProxyHit, aabb AABB, maskBits uint64, requireAllBits bool) ([]TreeProxyHit, TreeStats, error) {
	if err := validateLocalQueryAABB(aabb); err != nil {
		return dst, TreeStats{}, err
	}
	slot, err := beginTreeRead(t)
	if err != nil {
		return dst, TreeStats{}, err
	}
	defer endTreeRead(slot)

	col := treeCollectPool.Get().(*treeCollectorState)
	col.out = dst
	cs := allocCallSlot(col)
	stats, ok := backendTreeQuery(slot, aabb, maskBits, requireAllBits, cs)
	out := col.out
	col.out = nil
	freeCallSlot(cs)
	treeCollectPool.Put(col)
	if !ok {
		return dst, TreeStats{}, ErrInvalidDynamicTree
	}
	return out, stats, nil
}

// QueryClosest searches t for the closest proxy to point within initialMinDistanceSqr, returning the updated minimum squared distance and TreeStats
// (mirrors b3DynamicTree_QueryClosest).
func (t DynamicTree) QueryClosest(point Vec3, maskBits uint64, requireAllBits bool, initialMinDistanceSqr float32, fn TreeQueryClosestFcn) (float32, TreeStats, error) {
	if fn == nil {
		return 0, TreeStats{}, ErrInvalidConfig
	}
	if !isFiniteVec3(point) || !isFinite32(initialMinDistanceSqr) {
		return 0, TreeStats{}, ErrNonFinite
	}
	if initialMinDistanceSqr < 0 {
		return 0, TreeStats{}, ErrInvalidConfig
	}
	slot, err := beginTreeRead(t)
	if err != nil {
		return 0, TreeStats{}, err
	}
	defer endTreeRead(slot)

	cs := allocCallSlot(fn)
	defer freeCallSlot(cs)
	minD2, stats, ok := backendTreeQueryClosest(slot, point, maskBits, requireAllBits, cs, initialMinDistanceSqr)
	if !ok {
		return 0, TreeStats{}, ErrInvalidDynamicTree
	}
	return minD2, stats, nil
}

// RayCast casts input against leaf proxies in t via fn (mirrors b3DynamicTree_RayCast).
func (t DynamicTree) RayCast(input RayCastInput, maskBits uint64, requireAllBits bool, fn TreeRayCastFcn) (TreeStats, error) {
	if fn == nil {
		return TreeStats{}, ErrInvalidConfig
	}
	if err := validateLocalRayCastInput(input); err != nil {
		return TreeStats{}, err
	}
	slot, err := beginTreeRead(t)
	if err != nil {
		return TreeStats{}, err
	}
	defer endTreeRead(slot)

	cs := allocCallSlot(fn)
	defer freeCallSlot(cs)
	stats, ok := backendTreeRayCast(slot, input, maskBits, requireAllBits, cs)
	if !ok {
		return TreeStats{}, ErrInvalidDynamicTree
	}
	return stats, nil
}

// BoxCast sweeps input.Box along input.Translation through t via fn (mirrors b3DynamicTree_BoxCast).
func (t DynamicTree) BoxCast(input BoxCastInput, maskBits uint64, requireAllBits bool, fn TreeBoxCastFcn) (TreeStats, error) {
	if fn == nil {
		return TreeStats{}, ErrInvalidConfig
	}
	if !isFiniteVec3(input.Box.LowerBound) || !isFiniteVec3(input.Box.UpperBound) ||
		!isFiniteVec3(input.Translation) || !isFinite32(input.MaxFraction) {
		return TreeStats{}, ErrNonFinite
	}
	if err := validateTreeAABB(input.Box); err != nil {
		return TreeStats{}, err
	}
	if err := validateCastFraction(input.MaxFraction); err != nil {
		return TreeStats{}, err
	}
	limit := 2.0 * effectiveLocalHugeCoord()
	if math.Abs(float64(input.Translation.X)) > limit ||
		math.Abs(float64(input.Translation.Y)) > limit ||
		math.Abs(float64(input.Translation.Z)) > limit {
		return TreeStats{}, ErrInvalidConfig
	}
	slot, err := beginTreeRead(t)
	if err != nil {
		return TreeStats{}, err
	}
	defer endTreeRead(slot)

	cs := allocCallSlot(fn)
	defer freeCallSlot(cs)
	stats, ok := backendTreeBoxCast(slot, input, maskBits, requireAllBits, cs)
	if !ok {
		return TreeStats{}, ErrInvalidDynamicTree
	}
	return stats, nil
}

// Rebuild bottom-up rebuilds t (retaining unchanged subtrees when fullBuild is false) and returns the number of sorted boxes (mirrors b3DynamicTree_Rebuild).
func (t DynamicTree) Rebuild(fullBuild bool) (int, error) {
	treeMu.Lock()
	defer treeMu.Unlock()
	slot, ok := checkTreeValidLocked(t)
	if !ok {
		return 0, ErrInvalidDynamicTree
	}
	if treeSlots[slot].queryDepth > 0 {
		return 0, ErrWorldLocked
	}
	n := backendTreeRebuild(slot, fullBuild)
	if n < 0 {
		return 0, ErrInvalidDynamicTree
	}
	return int(n), nil
}

type treeInfo struct {
	rootBounds AABB
	areaRatio  float32
	height     int
	proxyCount int
	byteCount  int
}

func (t DynamicTree) info() (treeInfo, error) {
	slot, err := beginTreeRead(t)
	if err != nil {
		return treeInfo{}, err
	}
	defer endTreeRead(slot)
	inf, ok := backendTreeGetInfo(slot)
	if !ok {
		return treeInfo{}, ErrInvalidDynamicTree
	}
	return inf, nil
}

// Height returns the binary tree height of t (mirrors b3DynamicTree_GetHeight).
func (t DynamicTree) Height() (int, error) {
	inf, err := t.info()
	return inf.height, err
}

// AreaRatio returns the ratio of internal node surface areas to the root surface area (mirrors b3DynamicTree_GetAreaRatio).
func (t DynamicTree) AreaRatio() (float32, error) {
	inf, err := t.info()
	return inf.areaRatio, err
}

// RootBounds returns the root AABB enclosing all proxies in t (or zero AABB if empty; mirrors b3DynamicTree_GetRootBounds).
func (t DynamicTree) RootBounds() (AABB, error) {
	inf, err := t.info()
	return inf.rootBounds, err
}

// ProxyCount returns the number of active leaf proxies in t (mirrors b3DynamicTree_GetProxyCount).
func (t DynamicTree) ProxyCount() (int, error) {
	inf, err := t.info()
	return inf.proxyCount, err
}

// ByteCount returns the total memory in bytes allocated by t (mirrors b3DynamicTree_GetByteCount).
func (t DynamicTree) ByteCount() (int, error) {
	inf, err := t.info()
	return inf.byteCount, err
}

// Validate checks t's internal binary tree structure, parent/child links, heights, AABB containment, moved flags, proxy
// back-links, and both free lists without triggering C abort traps (mirrors b3DynamicTree_Validate).
func (t DynamicTree) Validate() error {
	slot, err := beginTreeRead(t)
	if err != nil {
		return err
	}
	defer endTreeRead(slot)
	if !backendTreeValidate(slot, false) {
		return ErrInvalidGeometry
	}
	return nil
}

// ValidateNoMoved checks Validate() and additionally verifies that no node in t is flagged as moved, which is the
// state EnlargeProxy leaves behind until Rebuild(false) (mirrors b3DynamicTree_ValidateNoMoved).
func (t DynamicTree) ValidateNoMoved() error {
	slot, err := beginTreeRead(t)
	if err != nil {
		return err
	}
	defer endTreeRead(slot)
	if !backendTreeValidate(slot, true) {
		return ErrInvalidGeometry
	}
	return nil
}

// Bytes serializes t into a portable binary snapshot suitable for LoadDynamicTreeFromBytes and SaveToFile.
func (t DynamicTree) Bytes() ([]byte, error) {
	slot, err := beginTreeRead(t)
	if err != nil {
		return nil, err
	}
	defer endTreeRead(slot)
	b, ok := backendTreeBytes(slot)
	if !ok {
		return nil, ErrInvalidDynamicTree
	}
	return b, nil
}

// LoadDynamicTreeFromBytes reconstructs and validates a DynamicTree from data, scaling all node AABBs by scale > 0.
func LoadDynamicTreeFromBytes(data []byte, scale float32) (DynamicTree, error) {
	if !isFinite32(scale) {
		return DynamicTree{}, ErrNonFinite
	}
	if scale <= 0 || float64(scale) > effectiveLocalHugeCoord() {
		return DynamicTree{}, ErrInvalidConfig
	}
	if len(data) == 0 {
		return DynamicTree{}, ErrInvalidGeometry
	}
	treeMu.Lock()
	defer treeMu.Unlock()
	idx0, gen := allocTreeSlotLocked()
	if !backendTreeLoadBytesAt(int32(idx0), data, scale) {
		recycleTreeSlotLocked(idx0)
		return DynamicTree{}, ErrInvalidGeometry
	}
	return DynamicTree{index1: idx0 + 1, generation: gen}, nil
}

// SaveToFile writes t to filePath (mirrors b3DynamicTree_Save).
func (t DynamicTree) SaveToFile(filePath string) error {
	data, err := t.Bytes()
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, data, 0o644)
}

// LoadDynamicTreeFromFile loads and validates a DynamicTree saved by DynamicTree.SaveToFile, scaling AABBs by scale > 0 (mirrors b3DynamicTree_Load).
func LoadDynamicTreeFromFile(filePath string, scale float32) (DynamicTree, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return DynamicTree{}, err
	}
	return LoadDynamicTreeFromBytes(data, scale)
}

// ---------------------------------------------------------------------------
// Standalone Geometry Mass & AABB Helpers (box3d/collision.h)
// ---------------------------------------------------------------------------

func validateDensityParam(density float32) error {
	if !isFinite32(density) {
		return ErrNonFinite
	}
	if density < 0 || density > maxSafeDensity {
		return ErrInvalidConfig
	}
	return nil
}

// ComputeSphereMass computes the mass, center of mass, and rotational inertia tensor of sphere at density (mirrors b3ComputeSphereMass).
func ComputeSphereMass(sphere Sphere, density float32) (MassData, error) {
	if err := validateSphere(sphere); err != nil {
		return MassData{}, err
	}
	if err := validateDensityParam(density); err != nil {
		return MassData{}, err
	}
	return backendComputeSphereMass(sphere, density), nil
}

// ComputeCapsuleMass computes the mass, center of mass, and rotational inertia tensor of capsule at density (mirrors b3ComputeCapsuleMass).
func ComputeCapsuleMass(capsule Capsule, density float32) (MassData, error) {
	if err := validateCapsule(capsule); err != nil {
		return MassData{}, err
	}
	if err := validateDensityParam(density); err != nil {
		return MassData{}, err
	}
	return backendComputeCapsuleMass(capsule, density), nil
}

// ComputeHullMass computes the mass, center of mass, and rotational inertia tensor of hull at density (mirrors b3ComputeHullMass).
func ComputeHullMass(hull Hull, density float32) (MassData, error) {
	if err := validateDensityParam(density); err != nil {
		return MassData{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hull.index1, hull.generation) {
		return MassData{}, ErrInvalidHull
	}
	md, ok := backendComputeHullMass(int32(hull.index1-1), density)
	if !ok {
		return MassData{}, ErrInvalidHull
	}
	return md, nil
}

// ComputeSphereAABB computes the AABB of sphere transformed by xf (mirrors b3ComputeSphereAABB).
func ComputeSphereAABB(sphere Sphere, xf LocalTransform) (AABB, error) {
	if err := validateSphere(sphere); err != nil {
		return AABB{}, err
	}
	xf, err := validateLocalTransform(xf)
	if err != nil {
		return AABB{}, err
	}
	return backendComputeSphereAABB(sphere, xf), nil
}

// ComputeCapsuleAABB computes the AABB of capsule transformed by xf (mirrors b3ComputeCapsuleAABB).
func ComputeCapsuleAABB(capsule Capsule, xf LocalTransform) (AABB, error) {
	if err := validateCapsule(capsule); err != nil {
		return AABB{}, err
	}
	xf, err := validateLocalTransform(xf)
	if err != nil {
		return AABB{}, err
	}
	return backendComputeCapsuleAABB(capsule, xf), nil
}

// ComputeHullAABB computes the AABB of hull transformed by xf (mirrors b3ComputeHullAABB).
func ComputeHullAABB(hull Hull, xf LocalTransform) (AABB, error) {
	xf, err := validateLocalTransform(xf)
	if err != nil {
		return AABB{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hull.index1, hull.generation) {
		return AABB{}, ErrInvalidHull
	}
	b, ok := backendComputeHullAABB(int32(hull.index1-1), xf)
	if !ok {
		return AABB{}, ErrInvalidHull
	}
	return b, nil
}

// ComputeMeshAABB computes the AABB of mesh scaled by scale and transformed by xf (mirrors b3ComputeMeshAABB).
func ComputeMeshAABB(mesh Mesh, xf LocalTransform, scale Vec3) (AABB, error) {
	xf, err := validateLocalTransform(xf)
	if err != nil {
		return AABB{}, err
	}
	if err := validateMeshScale(scale); err != nil {
		return AABB{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(mesh.index1, mesh.generation) {
		return AABB{}, ErrInvalidMesh
	}
	b, ok := backendComputeMeshAABB(int32(mesh.index1-1), xf, scale)
	if !ok {
		return AABB{}, ErrInvalidMesh
	}
	return b, nil
}

// ComputeHeightFieldAABB computes the AABB of hf transformed by xf (mirrors b3ComputeHeightFieldAABB).
func ComputeHeightFieldAABB(hf HeightField, xf LocalTransform) (AABB, error) {
	xf, err := validateLocalTransform(xf)
	if err != nil {
		return AABB{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !heightFieldPool.isUserValid(hf.index1, hf.generation) {
		return AABB{}, ErrInvalidHeightField
	}
	b, ok := backendComputeHeightFieldAABB(int32(hf.index1-1), xf)
	if !ok {
		return AABB{}, ErrInvalidHeightField
	}
	return b, nil
}

// ComputeCompoundAABB computes the AABB of compound transformed by xf (mirrors b3ComputeCompoundAABB).
func ComputeCompoundAABB(compound Compound, xf LocalTransform) (AABB, error) {
	xf, err := validateLocalTransform(xf)
	if err != nil {
		return AABB{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(compound.index1, compound.generation) {
		return AABB{}, ErrInvalidCompound
	}
	b, ok := backendComputeCompoundAABB(int32(compound.index1-1), xf)
	if !ok {
		return AABB{}, ErrInvalidCompound
	}
	return b, nil
}

// ---------------------------------------------------------------------------
// Standalone Local Overlap, RayCast, & ShapeCast (box3d/collision.h)
// ---------------------------------------------------------------------------

// IsValidRay reports whether input satisfies Box3D's finite and maxFraction bounds (mirrors b3IsValidRay).
func IsValidRay(input RayCastInput) bool {
	if !isFiniteVec3(input.Origin) || !isFiniteVec3(input.Translation) || !isFinite32(input.MaxFraction) {
		return false
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(input.Origin.X)) > limit || math.Abs(float64(input.Origin.Y)) > limit || math.Abs(float64(input.Origin.Z)) > limit {
		return false
	}
	if math.Abs(float64(input.Translation.X)) > 2.0*limit ||
		math.Abs(float64(input.Translation.Y)) > 2.0*limit ||
		math.Abs(float64(input.Translation.Z)) > 2.0*limit {
		return false
	}
	return backendIsValidRay(input)
}

func validateLocalRayCastInput(in RayCastInput) error {
	if !isFiniteVec3(in.Origin) || !isFiniteVec3(in.Translation) || !isFinite32(in.MaxFraction) {
		return ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(in.Origin.X)) > limit || math.Abs(float64(in.Origin.Y)) > limit || math.Abs(float64(in.Origin.Z)) > limit ||
		math.Abs(float64(in.Translation.X)) > 2.0*limit || math.Abs(float64(in.Translation.Y)) > 2.0*limit || math.Abs(float64(in.Translation.Z)) > 2.0*limit ||
		in.MaxFraction < 0 || float64(in.MaxFraction) >= limit || !backendIsValidRay(in) {
		return ErrInvalidConfig
	}
	return nil
}

func validateLocalShapeCastInput(in ShapeCastInput) error {
	if err := validateShapeProxy(in.Proxy, MaxShapeCastPoints); err != nil {
		return err
	}
	if !isFiniteVec3(in.Translation) || !isFinite32(in.MaxFraction) {
		return ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(in.Translation.X)) > 2.0*limit ||
		math.Abs(float64(in.Translation.Y)) > 2.0*limit ||
		math.Abs(float64(in.Translation.Z)) > 2.0*limit ||
		in.MaxFraction < 0 || float64(in.MaxFraction) >= limit {
		return ErrInvalidConfig
	}
	return nil
}

// OverlapSphere reports whether proxy overlaps sphere placed at shapeTransform (mirrors b3OverlapSphere).
func OverlapSphere(sphere Sphere, shapeTransform LocalTransform, proxy ShapeProxy) (bool, error) {
	if err := validateSphere(sphere); err != nil {
		return false, err
	}
	xf, err := validateLocalTransform(shapeTransform)
	if err != nil {
		return false, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return false, err
	}
	return backendOverlapSphere(sphere, xf, proxy), nil
}

// OverlapCapsule reports whether proxy overlaps capsule placed at shapeTransform (mirrors b3OverlapCapsule).
func OverlapCapsule(capsule Capsule, shapeTransform LocalTransform, proxy ShapeProxy) (bool, error) {
	if err := validateCapsule(capsule); err != nil {
		return false, err
	}
	xf, err := validateLocalTransform(shapeTransform)
	if err != nil {
		return false, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return false, err
	}
	return backendOverlapCapsule(capsule, xf, proxy), nil
}

// OverlapHull reports whether proxy overlaps hull placed at shapeTransform (mirrors b3OverlapHull).
func OverlapHull(hull Hull, shapeTransform LocalTransform, proxy ShapeProxy) (bool, error) {
	xf, err := validateLocalTransform(shapeTransform)
	if err != nil {
		return false, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return false, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hull.index1, hull.generation) {
		return false, ErrInvalidHull
	}
	ov, ok := backendOverlapHull(int32(hull.index1-1), xf, proxy)
	if !ok {
		return false, ErrInvalidHull
	}
	return ov, nil
}

// OverlapMesh reports whether proxy overlaps scaled mesh placed at shapeTransform (mirrors b3OverlapMesh).
func OverlapMesh(mesh Mesh, scale Vec3, shapeTransform LocalTransform, proxy ShapeProxy) (bool, error) {
	if err := validateMeshScale(scale); err != nil {
		return false, err
	}
	xf, err := validateLocalTransform(shapeTransform)
	if err != nil {
		return false, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return false, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(mesh.index1, mesh.generation) {
		return false, ErrInvalidMesh
	}
	ov, ok := backendOverlapMesh(int32(mesh.index1-1), scale, xf, proxy)
	if !ok {
		return false, ErrInvalidMesh
	}
	return ov, nil
}

// OverlapHeightField reports whether proxy overlaps hf placed at shapeTransform (mirrors b3OverlapHeightField).
func OverlapHeightField(hf HeightField, shapeTransform LocalTransform, proxy ShapeProxy) (bool, error) {
	xf, err := validateLocalTransform(shapeTransform)
	if err != nil {
		return false, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return false, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !heightFieldPool.isUserValid(hf.index1, hf.generation) {
		return false, ErrInvalidHeightField
	}
	ov, ok := backendOverlapHeightField(int32(hf.index1-1), xf, proxy)
	if !ok {
		return false, ErrInvalidHeightField
	}
	return ov, nil
}

// OverlapCompound reports whether proxy overlaps compound placed at shapeTransform (mirrors b3OverlapCompound).
func OverlapCompound(compound Compound, shapeTransform LocalTransform, proxy ShapeProxy) (bool, error) {
	xf, err := validateLocalTransform(shapeTransform)
	if err != nil {
		return false, err
	}
	if err := validateShapeProxy(proxy, MaxShapeCastPoints); err != nil {
		return false, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(compound.index1, compound.generation) {
		return false, ErrInvalidCompound
	}
	ov, ok := backendOverlapCompound(int32(compound.index1-1), xf, proxy)
	if !ok {
		return false, ErrInvalidCompound
	}
	return ov, nil
}

// RayCastSphere casts input against solid sphere in local space (mirrors b3RayCastSphere).
func RayCastSphere(sphere Sphere, input RayCastInput) (CastOutput, error) {
	if err := validateSphere(sphere); err != nil {
		return CastOutput{}, err
	}
	if err := validateLocalRayCastInput(input); err != nil {
		return CastOutput{}, err
	}
	return backendRayCastSphere(sphere, input), nil
}

// RayCastHollowSphere casts input against a hollow spherical shell in local space (mirrors b3RayCastHollowSphere).
func RayCastHollowSphere(sphere Sphere, input RayCastInput) (CastOutput, error) {
	if err := validateSphere(sphere); err != nil {
		return CastOutput{}, err
	}
	if err := validateLocalRayCastInput(input); err != nil {
		return CastOutput{}, err
	}
	return backendRayCastHollowSphere(sphere, input), nil
}

// RayCastCapsule casts input against solid capsule in local space (mirrors b3RayCastCapsule).
func RayCastCapsule(capsule Capsule, input RayCastInput) (CastOutput, error) {
	if err := validateCapsule(capsule); err != nil {
		return CastOutput{}, err
	}
	if err := validateLocalRayCastInput(input); err != nil {
		return CastOutput{}, err
	}
	return backendRayCastCapsule(capsule, input), nil
}

// RayCastHull casts input against convex hull in local space (mirrors b3RayCastHull).
func RayCastHull(hull Hull, input RayCastInput) (CastOutput, error) {
	if err := validateLocalRayCastInput(input); err != nil {
		return CastOutput{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hull.index1, hull.generation) {
		return CastOutput{}, ErrInvalidHull
	}
	out, ok := backendRayCastHull(int32(hull.index1-1), input)
	if !ok {
		return CastOutput{}, ErrInvalidHull
	}
	return out, nil
}

// RayCastMesh casts input against scaled mesh in local space (mirrors b3RayCastMesh).
func RayCastMesh(mesh Mesh, scale Vec3, input RayCastInput) (CastOutput, error) {
	if err := validateMeshScale(scale); err != nil {
		return CastOutput{}, err
	}
	if err := validateLocalRayCastInput(input); err != nil {
		return CastOutput{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(mesh.index1, mesh.generation) {
		return CastOutput{}, ErrInvalidMesh
	}
	out, ok := backendRayCastMesh(int32(mesh.index1-1), scale, input)
	if !ok {
		return CastOutput{}, ErrInvalidMesh
	}
	return out, nil
}

// RayCastHeightField casts input against height-field hf in local space (mirrors b3RayCastHeightField).
func RayCastHeightField(hf HeightField, input RayCastInput) (CastOutput, error) {
	if err := validateLocalRayCastInput(input); err != nil {
		return CastOutput{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !heightFieldPool.isUserValid(hf.index1, hf.generation) {
		return CastOutput{}, ErrInvalidHeightField
	}
	out, ok := backendRayCastHeightField(int32(hf.index1-1), input)
	if !ok {
		return CastOutput{}, ErrInvalidHeightField
	}
	return out, nil
}

// RayCastCompound casts input against compound in local space (mirrors b3RayCastCompound).
func RayCastCompound(compound Compound, input RayCastInput) (CastOutput, error) {
	if err := validateLocalRayCastInput(input); err != nil {
		return CastOutput{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(compound.index1, compound.generation) {
		return CastOutput{}, ErrInvalidCompound
	}
	out, ok := backendRayCastCompound(int32(compound.index1-1), input)
	if !ok {
		return CastOutput{}, ErrInvalidCompound
	}
	return out, nil
}

// ShapeCastSphere sweeps input.Proxy against sphere in local space (mirrors b3ShapeCastSphere).
func ShapeCastSphere(sphere Sphere, input ShapeCastInput) (CastOutput, error) {
	if err := validateSphere(sphere); err != nil {
		return CastOutput{}, err
	}
	if err := validateLocalShapeCastInput(input); err != nil {
		return CastOutput{}, err
	}
	return backendShapeCastSphere(sphere, input), nil
}

// ShapeCastCapsule sweeps input.Proxy against capsule in local space (mirrors b3ShapeCastCapsule).
func ShapeCastCapsule(capsule Capsule, input ShapeCastInput) (CastOutput, error) {
	if err := validateCapsule(capsule); err != nil {
		return CastOutput{}, err
	}
	if err := validateLocalShapeCastInput(input); err != nil {
		return CastOutput{}, err
	}
	return backendShapeCastCapsule(capsule, input), nil
}

// ShapeCastHull sweeps input.Proxy against hull in local space (mirrors b3ShapeCastHull).
func ShapeCastHull(hull Hull, input ShapeCastInput) (CastOutput, error) {
	if err := validateLocalShapeCastInput(input); err != nil {
		return CastOutput{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hull.index1, hull.generation) {
		return CastOutput{}, ErrInvalidHull
	}
	out, ok := backendShapeCastHull(int32(hull.index1-1), input)
	if !ok {
		return CastOutput{}, ErrInvalidHull
	}
	return out, nil
}

// ShapeCastMesh sweeps input.Proxy against scaled mesh in local space (mirrors b3ShapeCastMesh).
func ShapeCastMesh(mesh Mesh, scale Vec3, input ShapeCastInput) (CastOutput, error) {
	if err := validateMeshScale(scale); err != nil {
		return CastOutput{}, err
	}
	if err := validateLocalShapeCastInput(input); err != nil {
		return CastOutput{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(mesh.index1, mesh.generation) {
		return CastOutput{}, ErrInvalidMesh
	}
	out, ok := backendShapeCastMesh(int32(mesh.index1-1), scale, input)
	if !ok {
		return CastOutput{}, ErrInvalidMesh
	}
	return out, nil
}

// ShapeCastHeightField sweeps input.Proxy against hf in local space (mirrors b3ShapeCastHeightField).
func ShapeCastHeightField(hf HeightField, input ShapeCastInput) (CastOutput, error) {
	if err := validateLocalShapeCastInput(input); err != nil {
		return CastOutput{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !heightFieldPool.isUserValid(hf.index1, hf.generation) {
		return CastOutput{}, ErrInvalidHeightField
	}
	out, ok := backendShapeCastHeightField(int32(hf.index1-1), input)
	if !ok {
		return CastOutput{}, ErrInvalidHeightField
	}
	return out, nil
}

// ShapeCastCompound sweeps input.Proxy against compound in local space (mirrors b3ShapeCastCompound).
func ShapeCastCompound(compound Compound, input ShapeCastInput) (CastOutput, error) {
	if err := validateLocalShapeCastInput(input); err != nil {
		return CastOutput{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !compoundPool.isUserValid(compound.index1, compound.generation) {
		return CastOutput{}, ErrInvalidCompound
	}
	out, ok := backendShapeCastCompound(int32(compound.index1-1), input)
	if !ok {
		return CastOutput{}, ErrInvalidCompound
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Pairwise GJK Distance, ShapeCast, Sweep, & TimeOfImpact (box3d/collision.h)
// ---------------------------------------------------------------------------

// SimplexCache warm-starts GJK queries across nearby transforms (zero-init on first call; mirrors b3SimplexCache).
type SimplexCache struct {
	Metric float32
	Count  uint16
	IndexA [4]uint8
	IndexB [4]uint8
}

// SimplexVertex holds support witness points and barycentric weight in a debug GJK Simplex (mirrors b3SimplexVertex).
type SimplexVertex struct {
	WA     Vec3
	WB     Vec3
	W      Vec3
	A      float32
	IndexA int32
	IndexB int32
}

// Simplex captures one GJK iteration state when debugging ShapeDistance (mirrors b3Simplex).
type Simplex struct {
	Vertices [4]SimplexVertex
	Count    int32
}

// DistanceInput configures a pairwise GJK closest-points query in proxyA's frame (mirrors b3DistanceInput).
type DistanceInput struct {
	ProxyA    ShapeProxy
	ProxyB    ShapeProxy
	Transform LocalTransform // pose of B in A's frame
	UseRadii  bool
}

// DistanceOutput holds witness points, A->B normal, and distance in frame A from ShapeDistance (mirrors b3DistanceOutput).
type DistanceOutput struct {
	PointA       Vec3
	PointB       Vec3
	Normal       Vec3
	Distance     float32
	Iterations   int
	SimplexCount int
}

// ShapeCastPairInput configures a linear cast of moving ProxyB against stationary ProxyA in frame A (mirrors b3ShapeCastPairInput).
type ShapeCastPairInput struct {
	ProxyA       ShapeProxy
	ProxyB       ShapeProxy
	Transform    LocalTransform // starting pose of B in A's frame
	TranslationB Vec3           // translation of B in A's frame
	MaxFraction  float32
	CanEncroach  bool
}

// Sweep describes continuous center-of-mass translation and rotation of a shape over t in [0, 1] (mirrors b3Sweep).
type Sweep struct {
	LocalCenter Vec3
	C1, C2      Vec3
	Q1, Q2      Quat
}

// TOIInput configures a swept separating-axis time-of-impact query over [0, MaxFraction] (0 <= MaxFraction <= 1; mirrors b3TOIInput).
type TOIInput struct {
	ProxyA      ShapeProxy
	ProxyB      ShapeProxy
	SweepA      Sweep
	SweepB      Sweep
	MaxFraction float32
}

// TOIState classifies the outcome of TimeOfImpact (mirrors b3TOIState).
type TOIState int32

const (
	TOIStateUnknown    TOIState = 0
	TOIStateFailed     TOIState = 1
	TOIStateOverlapped TOIState = 2
	TOIStateHit        TOIState = 3
	TOIStateSeparated  TOIState = 4
)

// TOIOutput holds the result and iteration diagnostics of TimeOfImpact (mirrors b3TOIOutput).
type TOIOutput struct {
	State              TOIState
	Point              Vec3
	Normal             Vec3
	Fraction           float32
	Distance           float32
	DistanceIterations int
	PushBackIterations int
	RootIterations     int
	UsedFallback       bool
}

// ShapeDistance computes the closest points and distance between input.ProxyA and input.ProxyB in frame A
// (cache and debugSimplexes may both be nil; out-of-range cache indices are safely reset; mirrors b3ShapeDistance).
func ShapeDistance(input DistanceInput, cache *SimplexCache, debugSimplexes []Simplex) (DistanceOutput, error) {
	if err := validateShapeProxy(input.ProxyA, MaxHullVertices); err != nil {
		return DistanceOutput{}, err
	}
	if err := validateShapeProxy(input.ProxyB, MaxHullVertices); err != nil {
		return DistanceOutput{}, err
	}
	xf, err := validateLocalTransform(input.Transform)
	if err != nil {
		return DistanceOutput{}, err
	}
	input.Transform = xf
	return backendShapeDistance(input, cache, debugSimplexes), nil
}

// ShapeCast performs a linear cast of moving input.ProxyB against fixed input.ProxyA in frame A (mirrors b3ShapeCast).
func ShapeCast(input ShapeCastPairInput) (CastOutput, error) {
	if err := validateShapeProxy(input.ProxyA, MaxShapeCastPoints); err != nil {
		return CastOutput{}, err
	}
	if err := validateShapeProxy(input.ProxyB, MaxShapeCastPoints); err != nil {
		return CastOutput{}, err
	}
	xf, err := validateLocalTransform(input.Transform)
	if err != nil {
		return CastOutput{}, err
	}
	if !isFiniteVec3(input.TranslationB) || !isFinite32(input.MaxFraction) {
		return CastOutput{}, ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	if math.Abs(float64(input.TranslationB.X)) > 2.0*limit ||
		math.Abs(float64(input.TranslationB.Y)) > 2.0*limit ||
		math.Abs(float64(input.TranslationB.Z)) > 2.0*limit ||
		input.MaxFraction < 0 || float64(input.MaxFraction) >= limit {
		return CastOutput{}, ErrInvalidConfig
	}
	input.Transform = xf
	return backendShapeCastPair(input), nil
}

func validateSweep(sw Sweep) (Sweep, error) {
	if !isFiniteVec3(sw.LocalCenter) || !isFiniteVec3(sw.C1) || !isFiniteVec3(sw.C2) ||
		!isFinite32(sw.Q1.X) || !isFinite32(sw.Q1.Y) || !isFinite32(sw.Q1.Z) || !isFinite32(sw.Q1.W) ||
		!isFinite32(sw.Q2.X) || !isFinite32(sw.Q2.Y) || !isFinite32(sw.Q2.Z) || !isFinite32(sw.Q2.W) {
		return Sweep{}, ErrNonFinite
	}
	limit := effectiveLocalHugeCoord()
	for _, v := range [3]Vec3{sw.LocalCenter, sw.C1, sw.C2} {
		if math.Abs(float64(v.X)) > limit || math.Abs(float64(v.Y)) > limit || math.Abs(float64(v.Z)) > limit {
			return Sweep{}, ErrInvalidGeometry
		}
	}
	if sw.Q1.X == 0 && sw.Q1.Y == 0 && sw.Q1.Z == 0 && sw.Q1.W == 0 {
		sw.Q1 = IdentityQuat()
	} else if err := isValidQuat(sw.Q1); err != nil {
		return Sweep{}, err
	}
	if sw.Q2.X == 0 && sw.Q2.Y == 0 && sw.Q2.Z == 0 && sw.Q2.W == 0 {
		sw.Q2 = IdentityQuat()
	} else if err := isValidQuat(sw.Q2); err != nil {
		return Sweep{}, err
	}
	return sw, nil
}

// GetSweepTransform evaluates sweep at normalized time in [0, 1] (mirrors b3GetSweepTransform).
func GetSweepTransform(sweep Sweep, time float32) (LocalTransform, error) {
	sw, err := validateSweep(sweep)
	if err != nil {
		return LocalTransform{}, err
	}
	if !isFinite32(time) {
		return LocalTransform{}, ErrNonFinite
	}
	if time < 0 || time > 1.0 {
		return LocalTransform{}, ErrInvalidConfig
	}
	return backendGetSweepTransform(sw, time), nil
}

// TimeOfImpact computes the upper bound on collision time in [0, input.MaxFraction] (0 <= MaxFraction <= 1) between two swept proxies
// (mirrors b3TimeOfImpact).
func TimeOfImpact(input TOIInput) (TOIOutput, error) {
	if err := validateShapeProxy(input.ProxyA, MaxHullVertices); err != nil {
		return TOIOutput{}, err
	}
	if err := validateShapeProxy(input.ProxyB, MaxHullVertices); err != nil {
		return TOIOutput{}, err
	}
	swA, err := validateSweep(input.SweepA)
	if err != nil {
		return TOIOutput{}, err
	}
	swB, err := validateSweep(input.SweepB)
	if err != nil {
		return TOIOutput{}, err
	}
	if !isFinite32(input.MaxFraction) {
		return TOIOutput{}, ErrNonFinite
	}
	if input.MaxFraction < 0 || input.MaxFraction > 1.0 {
		return TOIOutput{}, ErrInvalidConfig
	}
	input.SweepA = swA
	input.SweepB = swB
	return backendTimeOfImpact(input), nil
}

// ---------------------------------------------------------------------------
// Local Narrow-Phase Manifold Collision (box3d/collision.h)
// ---------------------------------------------------------------------------

// SeparatingFeature identifies the cached separating axis kind in SATCache (mirrors b3SeparatingFeature).
type SeparatingFeature uint8

const (
	SeparatingInvalidAxis       SeparatingFeature = 0
	SeparatingBacksideAxis      SeparatingFeature = 1
	SeparatingFaceAxisA         SeparatingFeature = 2
	SeparatingFaceAxisB         SeparatingFeature = 3
	SeparatingEdgePairAxis      SeparatingFeature = 4
	SeparatingClosestPointsAxis SeparatingFeature = 5
	SeparatingManualFaceAxisA   SeparatingFeature = 6
	SeparatingManualFaceAxisB   SeparatingFeature = 7
	SeparatingManualEdgePair    SeparatingFeature = 8
)

// TriangleFeature identifies the triangle feature involved in a triangle collision manifold (mirrors b3TriangleFeature).
type TriangleFeature int32

const (
	TriangleFeatureNone         TriangleFeature = 0
	TriangleFeatureTriangleFace TriangleFeature = 1
	TriangleFeatureHullFace     TriangleFeature = 2
	TriangleFeatureEdge1        TriangleFeature = 3
	TriangleFeatureEdge2        TriangleFeature = 4
	TriangleFeatureEdge3        TriangleFeature = 5
	TriangleFeatureVertex1      TriangleFeature = 6
	TriangleFeatureVertex2      TriangleFeature = 7
	TriangleFeatureVertex3      TriangleFeature = 8
)

// SATCache caches a separating axis between convex hulls or a hull and triangle for temporal coherence (zero-init on first call; mirrors b3SATCache).
type SATCache struct {
	Separation float32
	Type       SeparatingFeature
	IndexA     uint8
	IndexB     uint8
	Hit        uint8
}

// FeaturePair identifies the two intersecting edges producing a LocalManifoldPoint (mirrors b3FeaturePair).
type FeaturePair struct {
	Owner1 uint8
	Index1 uint8
	Owner2 uint8
	Index2 uint8
}

// MeshContactFlags is a debug bitmask describing how a mesh contact point was generated (mirrors b3MeshContactFlags).
type MeshContactFlags uint8

const (
	// MeshContactHullFace marks a point whose normal is a hull face normal.
	MeshContactHullFace MeshContactFlags = 0x01
	// MeshContactSnapped marks a point whose normal was snapped to the triangle normal.
	MeshContactSnapped MeshContactFlags = 0x02
	// MeshContactDeep marks a point that is considered deep (2 * linear slop).
	MeshContactDeep MeshContactFlags = 0x04
)

// LocalManifoldPoint holds one contact witness point and signed separation (negative for overlap) in frame A (mirrors b3LocalManifoldPoint).
type LocalManifoldPoint struct {
	Point         Vec3
	Separation    float32
	Pair          FeaturePair
	TriangleIndex int32
	// TriangleFeature is the triangle feature this point came from, for mesh contacts.
	TriangleFeature TriangleFeature
	// MeshFlags describes how this point was generated, for mesh contacts.
	MeshFlags MeshContactFlags
}

// LocalManifold holds the geometric contact manifold produced by Collide* functions in frame A (mirrors b3LocalManifold).
type LocalManifold struct {
	Normal         Vec3
	TriangleNormal Vec3
	Points         []LocalManifoldPoint
	TriangleIndex  int32
	Feature        TriangleFeature
}

func validateTrianglePoints(tri [3]Vec3) error {
	for _, p := range tri {
		if !isFiniteVec3(p) {
			return ErrNonFinite
		}
	}
	limit := effectiveLocalHugeCoord()
	for _, p := range tri {
		if math.Abs(float64(p.X)) > limit || math.Abs(float64(p.Y)) > limit || math.Abs(float64(p.Z)) > limit {
			return ErrInvalidGeometry
		}
	}
	e1x, e1y, e1z := float64(tri[1].X-tri[0].X), float64(tri[1].Y-tri[0].Y), float64(tri[1].Z-tri[0].Z)
	e2x, e2y, e2z := float64(tri[2].X-tri[0].X), float64(tri[2].Y-tri[0].Y), float64(tri[2].Z-tri[0].Z)
	nx := e1y*e2z - e1z*e2y
	ny := e1z*e2x - e1x*e2z
	nz := e1x*e2y - e1y*e2x
	lu := currentLengthUnits()
	area := 0.5 * math.Sqrt(nx*nx+ny*ny+nz*nz)
	if area < minSafeMeshTriangleArea*lu*lu {
		return ErrInvalidGeometry
	}
	return nil
}

// CollideSpheres computes the contact manifold between sphereA and sphereB (placed in A's frame by transformBtoA; mirrors b3CollideSpheres).
func CollideSpheres(sphereA, sphereB Sphere, transformBtoA LocalTransform) (LocalManifold, error) {
	if err := validateSphere(sphereA); err != nil {
		return LocalManifold{}, err
	}
	if err := validateSphere(sphereB); err != nil {
		return LocalManifold{}, err
	}
	xf, err := validateLocalTransform(transformBtoA)
	if err != nil {
		return LocalManifold{}, err
	}
	return backendCollideSpheres(sphereA, sphereB, xf), nil
}

// CollideCapsuleAndSphere computes the contact manifold between capsuleA and sphereB (placed in A's frame by transformBtoA; mirrors b3CollideCapsuleAndSphere).
func CollideCapsuleAndSphere(capsuleA Capsule, sphereB Sphere, transformBtoA LocalTransform) (LocalManifold, error) {
	if err := validateCapsule(capsuleA); err != nil {
		return LocalManifold{}, err
	}
	if err := validateSphere(sphereB); err != nil {
		return LocalManifold{}, err
	}
	xf, err := validateLocalTransform(transformBtoA)
	if err != nil {
		return LocalManifold{}, err
	}
	return backendCollideCapsuleAndSphere(capsuleA, sphereB, xf), nil
}

// CollideHullAndSphere computes the contact manifold between hullA and sphereB (cache may be nil; mirrors b3CollideHullAndSphere).
func CollideHullAndSphere(hullA Hull, sphereB Sphere, transformBtoA LocalTransform, cache *SimplexCache) (LocalManifold, error) {
	if err := validateSphere(sphereB); err != nil {
		return LocalManifold{}, err
	}
	xf, err := validateLocalTransform(transformBtoA)
	if err != nil {
		return LocalManifold{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hullA.index1, hullA.generation) {
		return LocalManifold{}, ErrInvalidHull
	}
	m, ok := backendCollideHullAndSphere(int32(hullA.index1-1), sphereB, xf, cache)
	if !ok {
		return LocalManifold{}, ErrInvalidHull
	}
	return m, nil
}

// CollideCapsules computes the contact manifold between capsuleA and capsuleB (placed in A's frame by transformBtoA; mirrors b3CollideCapsules).
func CollideCapsules(capsuleA, capsuleB Capsule, transformBtoA LocalTransform) (LocalManifold, error) {
	if err := validateCapsule(capsuleA); err != nil {
		return LocalManifold{}, err
	}
	if err := validateCapsule(capsuleB); err != nil {
		return LocalManifold{}, err
	}
	xf, err := validateLocalTransform(transformBtoA)
	if err != nil {
		return LocalManifold{}, err
	}
	return backendCollideCapsules(capsuleA, capsuleB, xf), nil
}

// CollideHullAndCapsule computes the contact manifold between hullA and capsuleB (cache may be nil; mirrors b3CollideHullAndCapsule).
func CollideHullAndCapsule(hullA Hull, capsuleB Capsule, transformBtoA LocalTransform, cache *SimplexCache) (LocalManifold, error) {
	if err := validateCapsule(capsuleB); err != nil {
		return LocalManifold{}, err
	}
	xf, err := validateLocalTransform(transformBtoA)
	if err != nil {
		return LocalManifold{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hullA.index1, hullA.generation) {
		return LocalManifold{}, ErrInvalidHull
	}
	m, ok := backendCollideHullAndCapsule(int32(hullA.index1-1), capsuleB, xf, cache)
	if !ok {
		return LocalManifold{}, ErrInvalidHull
	}
	return m, nil
}

// CollideHulls computes the SAT contact manifold between hullA and hullB (cache may be nil; out-of-range cache entries are safely sanitized; mirrors b3CollideHulls).
func CollideHulls(hullA, hullB Hull, transformBtoA LocalTransform, cache *SATCache) (LocalManifold, error) {
	xf, err := validateLocalTransform(transformBtoA)
	if err != nil {
		return LocalManifold{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hullA.index1, hullA.generation) || !hullPool.isUserValid(hullB.index1, hullB.generation) {
		return LocalManifold{}, ErrInvalidHull
	}
	m, ok := backendCollideHulls(int32(hullA.index1-1), int32(hullB.index1-1), xf, cache)
	if !ok {
		return LocalManifold{}, ErrInvalidHull
	}
	return m, nil
}

// CollideTriangleAndSphere computes the contact manifold between triangleA and sphereB, both in the same frame. The
// normal points from the triangle to the sphere and back-side contact is culled (mirrors b3CollideTriangleAndSphere).
func CollideTriangleAndSphere(triangleA [3]Vec3, sphereB Sphere) (LocalManifold, error) {
	if err := validateTrianglePoints(triangleA); err != nil {
		return LocalManifold{}, err
	}
	if err := validateSphere(sphereB); err != nil {
		return LocalManifold{}, err
	}
	return backendCollideTriangleAndSphere(triangleA, sphereB), nil
}

// CollideTriangleAndCapsule computes the contact manifold between triangleA and capsuleB, both in the same frame. The
// normal points from the triangle to the capsule and back-side contact is culled (cache may be nil; mirrors
// b3CollideTriangleAndCapsule).
func CollideTriangleAndCapsule(triangleA [3]Vec3, capsuleB Capsule, cache *SimplexCache) (LocalManifold, error) {
	if err := validateTrianglePoints(triangleA); err != nil {
		return LocalManifold{}, err
	}
	if err := validateCapsule(capsuleB); err != nil {
		return LocalManifold{}, err
	}
	return backendCollideTriangleAndCapsule(triangleA, capsuleB, cache), nil
}

// CollideTriangleAndHull computes the SAT contact manifold between triangleA, given in hullB's local frame, and hullB.
// The normal points from the triangle to the hull. enableSpeculative widens the contact margin from the mesh rest
// offset to the speculative distance (cache may be nil; out-of-range cache entries are safely sanitized; mirrors
// b3CollideTriangleAndHull).
func CollideTriangleAndHull(triangleA [3]Vec3, hullB Hull, cache *SATCache, enableSpeculative bool) (LocalManifold, error) {
	if err := validateTrianglePoints(triangleA); err != nil {
		return LocalManifold{}, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !hullPool.isUserValid(hullB.index1, hullB.generation) {
		return LocalManifold{}, ErrInvalidHull
	}
	m, ok := backendCollideTriangleAndHull(triangleA, int32(hullB.index1-1), enableSpeculative, cache)
	if !ok {
		return LocalManifold{}, ErrInvalidHull
	}
	return m, nil
}

// MaxMeshManifolds is the most manifolds CollideMeshAndHull and CollideMeshAndSphere can return
// (B3_MAX_MANIFOLDS).
const MaxMeshManifolds = MaxManifolds

func clampMeshManifoldCapacity(maxManifolds int) int {
	if maxManifolds <= 0 || maxManifolds > MaxMeshManifolds {
		return MaxMeshManifolds
	}
	return maxManifolds
}

// CollideMeshAndHull computes the clustered contact manifolds between scaled meshA and hullB, with
// hullB placed in the mesh frame by transformBtoA (mirrors b3CollideMeshAndHull, which upstream
// provides for testing).
//
// It returns at most maxManifolds manifolds; maxManifolds <= 0 or above MaxMeshManifolds means
// MaxMeshManifolds. Each Manifold.Normal is in the mesh frame and points from the mesh to the hull.
// ManifoldPoint.AnchorB is the contact point relative to hullB's origin and AnchorA the same point
// relative to the mesh origin, both in the mesh frame; Separation already has the mesh rest offset
// removed; TriangleIndex, TriangleFeature, and MeshFlags identify the source triangle. Impulse and
// velocity fields are zero. enableSpeculative widens the hull contact margin from the mesh rest offset
// to the speculative distance, so nearby separated points are reported too, and handleGhosts enables
// the ghost-collision reduction used by the solver.
func CollideMeshAndHull(meshA Mesh, scale Vec3, hullB Hull, transformBtoA LocalTransform, enableSpeculative, handleGhosts bool, maxManifolds int) ([]Manifold, error) {
	if err := validateMeshScale(scale); err != nil {
		return nil, err
	}
	xf, err := validateLocalTransform(transformBtoA)
	if err != nil {
		return nil, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(meshA.index1, meshA.generation) {
		return nil, ErrInvalidMesh
	}
	if !hullPool.isUserValid(hullB.index1, hullB.generation) {
		return nil, ErrInvalidHull
	}
	out, ok := backendCollideMeshAndHull(int32(meshA.index1-1), scale, int32(hullB.index1-1), xf, enableSpeculative, handleGhosts, clampMeshManifoldCapacity(maxManifolds))
	if !ok {
		return nil, ErrInvalidMesh
	}
	return out, nil
}

// CollideMeshAndSphere computes the clustered contact manifolds between scaled meshA and sphereB,
// with sphereB placed in the mesh frame by transformBtoA (mirrors b3CollideMeshAndSphere, which
// upstream provides for testing). The result follows the same conventions as CollideMeshAndHull.
func CollideMeshAndSphere(meshA Mesh, scale Vec3, sphereB Sphere, transformBtoA LocalTransform, enableSpeculative, handleGhosts bool, maxManifolds int) ([]Manifold, error) {
	if err := validateMeshScale(scale); err != nil {
		return nil, err
	}
	if err := validateSphere(sphereB); err != nil {
		return nil, err
	}
	xf, err := validateLocalTransform(transformBtoA)
	if err != nil {
		return nil, err
	}
	assetMu.Lock()
	defer assetMu.Unlock()
	if !meshPool.isUserValid(meshA.index1, meshA.generation) {
		return nil, ErrInvalidMesh
	}
	out, ok := backendCollideMeshAndSphere(int32(meshA.index1-1), scale, sphereB, xf, enableSpeculative, handleGhosts, clampMeshManifoldCapacity(maxManifolds))
	if !ok {
		return nil, ErrInvalidMesh
	}
	return out, nil
}

//go:build cgo && !js

package box3d

import (
	"unsafe"

	"nimbleterminal.dev/box3d-go/internal/box3dc"
)

var (
	_ [unsafe.Sizeof(SimplexCache{}) - unsafe.Sizeof(box3dc.SimplexCache{})]byte
	_ [unsafe.Sizeof(box3dc.SimplexCache{}) - unsafe.Sizeof(SimplexCache{})]byte
	_ [unsafe.Sizeof(SimplexVertex{}) - unsafe.Sizeof(box3dc.SimplexVertex{})]byte
	_ [unsafe.Sizeof(box3dc.SimplexVertex{}) - unsafe.Sizeof(SimplexVertex{})]byte
	_ [unsafe.Sizeof(Simplex{}) - unsafe.Sizeof(box3dc.Simplex{})]byte
	_ [unsafe.Sizeof(box3dc.Simplex{}) - unsafe.Sizeof(Simplex{})]byte
	_ [unsafe.Sizeof(Sweep{}) - unsafe.Sizeof(box3dc.Sweep{})]byte
	_ [unsafe.Sizeof(box3dc.Sweep{}) - unsafe.Sizeof(Sweep{})]byte
	_ [unsafe.Sizeof(SATCache{}) - unsafe.Sizeof(box3dc.SATCache{})]byte
	_ [unsafe.Sizeof(box3dc.SATCache{}) - unsafe.Sizeof(SATCache{})]byte
	_ [unsafe.Sizeof(LocalManifoldPoint{}) - unsafe.Sizeof(box3dc.LocalManifoldPoint{})]byte
	_ [unsafe.Sizeof(box3dc.LocalManifoldPoint{}) - unsafe.Sizeof(LocalManifoldPoint{})]byte
)

func fromCTreeStats(st box3dc.TreeStats) TreeStats {
	return TreeStats{NodeVisits: int(st.NodeVisits), LeafVisits: int(st.LeafVisits)}
}

func fromCCastOutput(c box3dc.CastOutput) CastOutput {
	return CastOutput{
		Normal:        *(*Vec3)(unsafe.Pointer(&c.Normal)),
		Point:         *(*Vec3)(unsafe.Pointer(&c.Point)),
		Fraction:      c.Fraction,
		Iterations:    int(c.Iterations),
		TriangleIndex: c.TriangleIndex,
		ChildIndex:    c.ChildIndex,
		MaterialIndex: c.MaterialIndex,
		Hit:           c.Hit != 0,
	}
}

func fromCBodyCastResult(r box3dc.BodyCastResult, worldGen uint16) BodyCastResult {
	if r.Hit == 0 {
		return BodyCastResult{Iterations: int(r.Iterations)}
	}
	return BodyCastResult{
		Hit:            true,
		Shape:          makeShape(r.PackedShapeID, worldGen),
		Point:          Pos{X: PosScalar(r.PX), Y: PosScalar(r.PY), Z: PosScalar(r.PZ)},
		Normal:         *(*Vec3)(unsafe.Pointer(&r.Normal)),
		Fraction:       r.Fraction,
		TriangleIndex:  r.TriangleIndex,
		UserMaterialID: r.UserMaterialID,
		Iterations:     int(r.Iterations),
	}
}

func fromCLocalManifold(m box3dc.LocalManifold) LocalManifold {
	n := int(m.PointCount)
	if n < 0 {
		n = 0
	} else if n > len(m.Points) {
		n = len(m.Points)
	}
	var pts []LocalManifoldPoint
	if n > 0 {
		pts = make([]LocalManifoldPoint, n)
		src := unsafe.Slice((*LocalManifoldPoint)(unsafe.Pointer(&m.Points[0])), n)
		copy(pts, src)
	}
	return LocalManifold{
		Normal:         *(*Vec3)(unsafe.Pointer(&m.Normal)),
		TriangleNormal: *(*Vec3)(unsafe.Pointer(&m.TriangleNormal)),
		Points:         pts,
		TriangleIndex:  m.TriangleIndex,
		Feature:        TriangleFeature(m.Feature),
	}
}

func cVec3Slice(pts []Vec3) []box3dc.Vec3 {
	if len(pts) == 0 {
		return nil
	}
	return unsafe.Slice((*box3dc.Vec3)(unsafe.Pointer(&pts[0])), len(pts))
}

// World & Body spatial queries and Mover CGo backend

func backendWorldCastRayClosestEx(w World, origin Pos, translation Vec3, filter QueryFilter) (RayResult, error) {
	res, ok := box3dc.WorldCastRayClosestEx(
		w.Store(),
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		translation.X, translation.Y, translation.Z,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
	)
	if !ok {
		return RayResult{}, ErrInvalidWorld
	}
	if !res.Hit {
		return RayResult{
			Hit:        false,
			NodeVisits: res.NodeVisits,
			LeafVisits: res.LeafVisits,
		}, nil
	}
	packedShape := (uint64(uint32(res.ShapeIndex1)) << 32) | (uint64(res.ShapeWorld0) << 16) | uint64(res.ShapeGeneration)
	return RayResult{
		Hit:            true,
		Shape:          makeShape(packedShape, w.generation),
		Point:          Pos{X: PosScalar(res.PointX), Y: PosScalar(res.PointY), Z: PosScalar(res.PointZ)},
		Normal:         Vec3{X: res.NormalX, Y: res.NormalY, Z: res.NormalZ},
		Fraction:       res.Fraction,
		UserMaterialID: res.UserMaterialID,
		TriangleIndex:  res.TriangleIndex,
		ChildIndex:     res.ChildIndex,
		NodeVisits:     res.NodeVisits,
		LeafVisits:     res.LeafVisits,
	}, nil
}

func backendWorldOverlapAABB(packedWorld uint32, aabb AABB, filter QueryFilter, callSlot int32, staticOnly bool) (TreeStats, bool) {
	st, ok := box3dc.WorldOverlapAABB(
		packedWorld,
		*(*box3dc.AABB)(unsafe.Pointer(&aabb)),
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		callSlot, staticOnly,
	)
	return fromCTreeStats(st), ok
}

func backendWorldOverlapShape(packedWorld uint32, origin Pos, proxy ShapeProxy, filter QueryFilter, callSlot int32, staticOnly bool) (TreeStats, bool) {
	st, ok := box3dc.WorldOverlapShape(
		packedWorld,
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		cVec3Slice(proxy.Points), proxy.Radius,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		callSlot, staticOnly,
	)
	return fromCTreeStats(st), ok
}

func backendWorldCastRay(packedWorld uint32, origin Pos, translation Vec3, filter QueryFilter, callSlot int32, staticOnly bool) (TreeStats, bool) {
	st, ok := box3dc.WorldCastRay(
		packedWorld,
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		translation.X, translation.Y, translation.Z,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		callSlot, staticOnly,
	)
	return fromCTreeStats(st), ok
}

func backendWorldCastShape(packedWorld uint32, origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, callSlot int32, staticOnly bool) (TreeStats, bool) {
	st, ok := box3dc.WorldCastShape(
		packedWorld,
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		cVec3Slice(proxy.Points), proxy.Radius,
		translation.X, translation.Y, translation.Z,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		callSlot, staticOnly,
	)
	return fromCTreeStats(st), ok
}

func backendWorldCastMover(packedWorld uint32, origin Pos, mover Capsule, translation Vec3, filter QueryFilter, callSlot int32, hasFilter bool) (float32, bool) {
	return box3dc.WorldCastMover(
		packedWorld,
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		mover.Center1.X, mover.Center1.Y, mover.Center1.Z,
		mover.Center2.X, mover.Center2.Y, mover.Center2.Z, mover.Radius,
		translation.X, translation.Y, translation.Z,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		callSlot, hasFilter,
	)
}

func backendWorldCollideMover(packedWorld uint32, origin Pos, mover Capsule, filter QueryFilter, callSlot int32) bool {
	return box3dc.WorldCollideMover(
		packedWorld,
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		mover.Center1.X, mover.Center1.Y, mover.Center1.Z,
		mover.Center2.X, mover.Center2.Y, mover.Center2.Z, mover.Radius,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		callSlot,
	)
}

func backendBodyCastRay(b Body, origin Pos, translation Vec3, filter QueryFilter, maxFraction float32, bodyXf Transform) (BodyCastResult, error) {
	r, ok := box3dc.BodyCastRay(
		b.packed(),
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		translation.X, translation.Y, translation.Z,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		maxFraction, *(*box3dc.Transform)(unsafe.Pointer(&bodyXf)),
	)
	if !ok {
		return BodyCastResult{}, ErrInvalidBody
	}
	return fromCBodyCastResult(r, b.worldGen), nil
}

func backendBodyCastShape(b Body, origin Pos, proxy ShapeProxy, translation Vec3, filter QueryFilter, maxFraction float32, canEncroach bool, bodyXf Transform) (BodyCastResult, error) {
	r, ok := box3dc.BodyCastShape(
		b.packed(),
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		cVec3Slice(proxy.Points), proxy.Radius,
		translation.X, translation.Y, translation.Z,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		maxFraction, canEncroach, *(*box3dc.Transform)(unsafe.Pointer(&bodyXf)),
	)
	if !ok {
		return BodyCastResult{}, ErrInvalidBody
	}
	return fromCBodyCastResult(r, b.worldGen), nil
}

func backendBodyOverlapShape(packedBody uint64, origin Pos, proxy ShapeProxy, filter QueryFilter, bodyXf Transform) (bool, error) {
	ov, ok := box3dc.BodyOverlapShape(
		packedBody,
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		cVec3Slice(proxy.Points), proxy.Radius,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		*(*box3dc.Transform)(unsafe.Pointer(&bodyXf)),
	)
	if !ok {
		return false, ErrInvalidBody
	}
	return ov, nil
}

func backendBodyCollideMover(b Body, dst []BodyPlaneResult, origin Pos, mover Capsule, filter QueryFilter, bodyXf Transform, maxPlanes int) ([]BodyPlaneResult, error) {
	var stackBuf [64]box3dc.BodyPlaneResult
	raw := stackBuf[:]
	if maxPlanes > len(stackBuf) {
		raw = make([]box3dc.BodyPlaneResult, maxPlanes)
	} else {
		raw = raw[:maxPlanes]
	}
	n := box3dc.BodyCollideMover(
		b.packed(),
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		mover.Center1.X, mover.Center1.Y, mover.Center1.Z,
		mover.Center2.X, mover.Center2.Y, mover.Center2.Z, mover.Radius,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		*(*box3dc.Transform)(unsafe.Pointer(&bodyXf)),
		raw,
	)
	if n < 0 {
		return dst, ErrInvalidBody
	}
	out := dst
	for i := int32(0); i < n; i++ {
		out = append(out, BodyPlaneResult{
			Shape: makeShape(raw[i].PackedShapeID, b.worldGen),
			Result: PlaneResult{
				Plane: Plane{
					Normal: *(*Vec3)(unsafe.Pointer(&raw[i].Normal)),
					Offset: raw[i].Offset,
				},
				Point:         *(*Vec3)(unsafe.Pointer(&raw[i].Point)),
				TriangleIndex: raw[i].TriangleIndex,
				ChildIndex:    raw[i].ChildIndex,
				MaterialIndex: raw[i].MaterialIndex,
			},
		})
	}
	return out, nil
}

func backendBodyTimeOfImpactMover(b Body, origin Pos, mover Capsule, translation Vec3, filter QueryFilter, bodyXf1, bodyXf2 Transform) (BodyTOIResult, error) {
	r, ok := box3dc.BodyTimeOfImpactMover(
		b.packed(),
		box3dc.PosScalar(origin.X), box3dc.PosScalar(origin.Y), box3dc.PosScalar(origin.Z),
		mover.Center1.X, mover.Center1.Y, mover.Center1.Z,
		mover.Center2.X, mover.Center2.Y, mover.Center2.Z, mover.Radius,
		translation.X, translation.Y, translation.Z,
		filter.CategoryBits, filter.MaskBits, filter.ID, filter.Name,
		*(*box3dc.Transform)(unsafe.Pointer(&bodyXf1)),
		*(*box3dc.Transform)(unsafe.Pointer(&bodyXf2)),
	)
	if !ok {
		return BodyTOIResult{}, ErrInvalidBody
	}
	if r.PackedShapeID == 0 {
		return BodyTOIResult{Fraction: 1}, nil
	}
	return BodyTOIResult{
		Hit:      true,
		Shape:    makeShape(r.PackedShapeID, b.worldGen),
		Point:    Pos{X: PosScalar(r.PX), Y: PosScalar(r.PY), Z: PosScalar(r.PZ)},
		Normal:   *(*Vec3)(unsafe.Pointer(&r.Normal)),
		Fraction: r.Fraction,
	}, nil
}

// DynamicTree CGo backend

func backendTreeCreateAt(slot, proxyCapacity int32) bool {
	return box3dc.TreeCreateAt(slot, proxyCapacity)
}

func backendTreeFreeAt(slot int32) {
	box3dc.TreeFreeAt(slot)
}

func backendTreeCreateProxy(slot int32, aabb AABB, categoryBits, userData uint64) int32 {
	return box3dc.TreeCreateProxy(slot, *(*box3dc.AABB)(unsafe.Pointer(&aabb)), categoryBits, userData)
}

func backendTreeDestroyProxy(slot, proxyID int32) bool {
	return box3dc.TreeDestroyProxy(slot, proxyID)
}

func backendTreeMoveProxy(slot, proxyID int32, aabb AABB) bool {
	return box3dc.TreeMoveProxy(slot, proxyID, *(*box3dc.AABB)(unsafe.Pointer(&aabb)))
}

func backendTreeEnlargeProxy(slot, proxyID int32, aabb AABB) bool {
	return box3dc.TreeEnlargeProxy(slot, proxyID, *(*box3dc.AABB)(unsafe.Pointer(&aabb)))
}

func backendTreeSetCategoryBits(slot, proxyID int32, categoryBits uint64) bool {
	return box3dc.TreeSetCategoryBits(slot, proxyID, categoryBits)
}

func backendTreeGetCategoryBits(slot, proxyID int32) (uint64, bool) {
	return box3dc.TreeGetCategoryBits(slot, proxyID)
}

func backendTreeGetUserData(slot, proxyID int32) (uint64, bool) {
	return box3dc.TreeGetUserData(slot, proxyID)
}

func backendTreeGetAABB(slot, proxyID int32) (AABB, bool) {
	b, ok := box3dc.TreeGetAABB(slot, proxyID)
	return *(*AABB)(unsafe.Pointer(&b)), ok
}

func backendTreeQuery(slot int32, aabb AABB, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	st, ok := box3dc.TreeQuery(slot, *(*box3dc.AABB)(unsafe.Pointer(&aabb)), maskBits, requireAllBits, callSlot)
	return fromCTreeStats(st), ok
}

func backendTreeQueryClosest(slot int32, point Vec3, maskBits uint64, requireAllBits bool, callSlot int32, minDistSqr float32) (float32, TreeStats, bool) {
	d, st, ok := box3dc.TreeQueryClosest(slot, point.X, point.Y, point.Z, maskBits, requireAllBits, callSlot, minDistSqr)
	return d, fromCTreeStats(st), ok
}

func backendTreeRayCast(slot int32, input RayCastInput, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	st, ok := box3dc.TreeRayCast(slot, input.Origin.X, input.Origin.Y, input.Origin.Z, input.Translation.X, input.Translation.Y, input.Translation.Z, input.MaxFraction, maskBits, requireAllBits, callSlot)
	return fromCTreeStats(st), ok
}

func backendTreeBoxCast(slot int32, input BoxCastInput, maskBits uint64, requireAllBits bool, callSlot int32) (TreeStats, bool) {
	st, ok := box3dc.TreeBoxCast(slot, *(*box3dc.AABB)(unsafe.Pointer(&input.Box)), input.Translation.X, input.Translation.Y, input.Translation.Z, input.MaxFraction, maskBits, requireAllBits, callSlot)
	return fromCTreeStats(st), ok
}

func backendTreeRebuild(slot int32, fullBuild bool) int32 {
	return box3dc.TreeRebuild(slot, fullBuild)
}

func backendTreeGetInfo(slot int32) (treeInfo, bool) {
	inf, ok := box3dc.TreeGetInfo(slot)
	if !ok {
		return treeInfo{}, false
	}
	return treeInfo{
		rootBounds: *(*AABB)(unsafe.Pointer(&inf.RootBounds)),
		areaRatio:  inf.AreaRatio,
		height:     int(inf.Height),
		proxyCount: int(inf.ProxyCount),
		byteCount:  int(inf.ByteCount),
	}, true
}

func backendTreeValidate(slot int32, requireNoMoved bool) bool {
	return box3dc.TreeValidate(slot, requireNoMoved)
}

func backendTreeBytes(slot int32) ([]byte, bool) {
	n := box3dc.TreeReadBytes(slot, nil)
	if n <= 0 {
		return nil, false
	}
	out := make([]byte, n)
	if box3dc.TreeReadBytes(slot, out) != n {
		return nil, false
	}
	return out, true
}

func backendTreeLoadBytesAt(slot int32, data []byte, scale float32) bool {
	return box3dc.TreeLoadBytesAt(slot, data, scale)
}

// Standalone Geometry Mass, AABB, Overlap, RayCast, ShapeCast, GJK, TOI, Collide* CGo backend

func backendComputeSphereMass(s Sphere, density float32) MassData {
	md := box3dc.ComputeSphereMass(s.Center.X, s.Center.Y, s.Center.Z, s.Radius, density)
	return *(*MassData)(unsafe.Pointer(&md))
}

func backendComputeCapsuleMass(c Capsule, density float32) MassData {
	md := box3dc.ComputeCapsuleMass(c.Center1.X, c.Center1.Y, c.Center1.Z, c.Center2.X, c.Center2.Y, c.Center2.Z, c.Radius, density)
	return *(*MassData)(unsafe.Pointer(&md))
}

func backendComputeHullMass(hullSlot int32, density float32) (MassData, bool) {
	md, ok := box3dc.ComputeHullMass(hullSlot, density)
	return *(*MassData)(unsafe.Pointer(&md)), ok
}

func backendComputeSphereAABB(s Sphere, xf LocalTransform) AABB {
	b := box3dc.ComputeSphereAABB(s.Center.X, s.Center.Y, s.Center.Z, s.Radius, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)))
	return *(*AABB)(unsafe.Pointer(&b))
}

func backendComputeCapsuleAABB(c Capsule, xf LocalTransform) AABB {
	b := box3dc.ComputeCapsuleAABB(c.Center1.X, c.Center1.Y, c.Center1.Z, c.Center2.X, c.Center2.Y, c.Center2.Z, c.Radius, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)))
	return *(*AABB)(unsafe.Pointer(&b))
}

func backendComputeHullAABB(hullSlot int32, xf LocalTransform) (AABB, bool) {
	b, ok := box3dc.ComputeHullAABB(hullSlot, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)))
	return *(*AABB)(unsafe.Pointer(&b)), ok
}

func backendComputeMeshAABB(meshSlot int32, xf LocalTransform, scale Vec3) (AABB, bool) {
	b, ok := box3dc.ComputeMeshAABB(meshSlot, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)), scale.X, scale.Y, scale.Z)
	return *(*AABB)(unsafe.Pointer(&b)), ok
}

func backendComputeHeightFieldAABB(hfSlot int32, xf LocalTransform) (AABB, bool) {
	b, ok := box3dc.ComputeHeightFieldAABB(hfSlot, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)))
	return *(*AABB)(unsafe.Pointer(&b)), ok
}

func backendComputeCompoundAABB(compoundSlot int32, xf LocalTransform) (AABB, bool) {
	b, ok := box3dc.ComputeCompoundAABB(compoundSlot, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)))
	return *(*AABB)(unsafe.Pointer(&b)), ok
}

func backendIsValidRay(in RayCastInput) bool {
	return box3dc.IsValidRay(in.Origin.X, in.Origin.Y, in.Origin.Z, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction)
}

func backendOverlapSphere(s Sphere, xf LocalTransform, proxy ShapeProxy) bool {
	return box3dc.OverlapSphere(s.Center.X, s.Center.Y, s.Center.Z, s.Radius, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)), cVec3Slice(proxy.Points), proxy.Radius)
}

func backendOverlapCapsule(c Capsule, xf LocalTransform, proxy ShapeProxy) bool {
	return box3dc.OverlapCapsule(c.Center1.X, c.Center1.Y, c.Center1.Z, c.Center2.X, c.Center2.Y, c.Center2.Z, c.Radius, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)), cVec3Slice(proxy.Points), proxy.Radius)
}

func backendOverlapHull(hullSlot int32, xf LocalTransform, proxy ShapeProxy) (bool, bool) {
	return box3dc.OverlapHull(hullSlot, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)), cVec3Slice(proxy.Points), proxy.Radius)
}

func backendOverlapMesh(meshSlot int32, scale Vec3, xf LocalTransform, proxy ShapeProxy) (bool, bool) {
	return box3dc.OverlapMesh(meshSlot, scale.X, scale.Y, scale.Z, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)), cVec3Slice(proxy.Points), proxy.Radius)
}

func backendOverlapHeightField(hfSlot int32, xf LocalTransform, proxy ShapeProxy) (bool, bool) {
	return box3dc.OverlapHeightField(hfSlot, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)), cVec3Slice(proxy.Points), proxy.Radius)
}

func backendOverlapCompound(compoundSlot int32, xf LocalTransform, proxy ShapeProxy) (bool, bool) {
	return box3dc.OverlapCompound(compoundSlot, *(*box3dc.LocalTransform)(unsafe.Pointer(&xf)), cVec3Slice(proxy.Points), proxy.Radius)
}

func backendRayCastSphere(s Sphere, in RayCastInput) CastOutput {
	return fromCCastOutput(box3dc.RayCastSphere(s.Center.X, s.Center.Y, s.Center.Z, s.Radius, in.Origin.X, in.Origin.Y, in.Origin.Z, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction))
}

func backendRayCastHollowSphere(s Sphere, in RayCastInput) CastOutput {
	return fromCCastOutput(box3dc.RayCastHollowSphere(s.Center.X, s.Center.Y, s.Center.Z, s.Radius, in.Origin.X, in.Origin.Y, in.Origin.Z, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction))
}

func backendRayCastCapsule(c Capsule, in RayCastInput) CastOutput {
	return fromCCastOutput(box3dc.RayCastCapsule(c.Center1.X, c.Center1.Y, c.Center1.Z, c.Center2.X, c.Center2.Y, c.Center2.Z, c.Radius, in.Origin.X, in.Origin.Y, in.Origin.Z, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction))
}

func backendRayCastHull(hullSlot int32, in RayCastInput) (CastOutput, bool) {
	out, ok := box3dc.RayCastHull(hullSlot, in.Origin.X, in.Origin.Y, in.Origin.Z, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction)
	return fromCCastOutput(out), ok
}

func backendRayCastMesh(meshSlot int32, scale Vec3, in RayCastInput) (CastOutput, bool) {
	out, ok := box3dc.RayCastMesh(meshSlot, scale.X, scale.Y, scale.Z, in.Origin.X, in.Origin.Y, in.Origin.Z, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction)
	return fromCCastOutput(out), ok
}

func backendRayCastHeightField(hfSlot int32, in RayCastInput) (CastOutput, bool) {
	out, ok := box3dc.RayCastHeightField(hfSlot, in.Origin.X, in.Origin.Y, in.Origin.Z, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction)
	return fromCCastOutput(out), ok
}

func backendRayCastCompound(compoundSlot int32, in RayCastInput) (CastOutput, bool) {
	out, ok := box3dc.RayCastCompound(compoundSlot, in.Origin.X, in.Origin.Y, in.Origin.Z, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction)
	return fromCCastOutput(out), ok
}

func backendShapeCastSphere(s Sphere, in ShapeCastInput) CastOutput {
	return fromCCastOutput(box3dc.ShapeCastSphere(s.Center.X, s.Center.Y, s.Center.Z, s.Radius, cVec3Slice(in.Proxy.Points), in.Proxy.Radius, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction, in.CanEncroach))
}

func backendShapeCastCapsule(c Capsule, in ShapeCastInput) CastOutput {
	return fromCCastOutput(box3dc.ShapeCastCapsule(c.Center1.X, c.Center1.Y, c.Center1.Z, c.Center2.X, c.Center2.Y, c.Center2.Z, c.Radius, cVec3Slice(in.Proxy.Points), in.Proxy.Radius, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction, in.CanEncroach))
}

func backendShapeCastHull(hullSlot int32, in ShapeCastInput) (CastOutput, bool) {
	out, ok := box3dc.ShapeCastHull(hullSlot, cVec3Slice(in.Proxy.Points), in.Proxy.Radius, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction, in.CanEncroach)
	return fromCCastOutput(out), ok
}

func backendShapeCastMesh(meshSlot int32, scale Vec3, in ShapeCastInput) (CastOutput, bool) {
	out, ok := box3dc.ShapeCastMesh(meshSlot, scale.X, scale.Y, scale.Z, cVec3Slice(in.Proxy.Points), in.Proxy.Radius, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction, in.CanEncroach)
	return fromCCastOutput(out), ok
}

func backendShapeCastHeightField(hfSlot int32, in ShapeCastInput) (CastOutput, bool) {
	out, ok := box3dc.ShapeCastHeightField(hfSlot, cVec3Slice(in.Proxy.Points), in.Proxy.Radius, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction, in.CanEncroach)
	return fromCCastOutput(out), ok
}

func backendShapeCastCompound(compoundSlot int32, in ShapeCastInput) (CastOutput, bool) {
	out, ok := box3dc.ShapeCastCompound(compoundSlot, cVec3Slice(in.Proxy.Points), in.Proxy.Radius, in.Translation.X, in.Translation.Y, in.Translation.Z, in.MaxFraction, in.CanEncroach)
	return fromCCastOutput(out), ok
}

func backendShapeDistance(in DistanceInput, cache *SimplexCache, debugSimplexes []Simplex) DistanceOutput {
	var cPtr *box3dc.SimplexCache
	if cache != nil {
		cPtr = (*box3dc.SimplexCache)(unsafe.Pointer(cache))
	}
	var rawSimp []box3dc.Simplex
	if len(debugSimplexes) > 0 {
		rawSimp = unsafe.Slice((*box3dc.Simplex)(unsafe.Pointer(&debugSimplexes[0])), len(debugSimplexes))
	}
	r := box3dc.ShapeDistance(
		cVec3Slice(in.ProxyA.Points), in.ProxyA.Radius,
		cVec3Slice(in.ProxyB.Points), in.ProxyB.Radius,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&in.Transform)), in.UseRadii,
		cPtr, rawSimp,
	)
	return DistanceOutput{
		PointA:       *(*Vec3)(unsafe.Pointer(&r.PointA)),
		PointB:       *(*Vec3)(unsafe.Pointer(&r.PointB)),
		Normal:       *(*Vec3)(unsafe.Pointer(&r.Normal)),
		Distance:     r.Distance,
		Iterations:   int(r.Iterations),
		SimplexCount: int(r.SimplexCount),
	}
}

func backendShapeCastPair(in ShapeCastPairInput) CastOutput {
	return fromCCastOutput(box3dc.ShapeCastPair(
		cVec3Slice(in.ProxyA.Points), in.ProxyA.Radius,
		cVec3Slice(in.ProxyB.Points), in.ProxyB.Radius,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&in.Transform)),
		in.TranslationB.X, in.TranslationB.Y, in.TranslationB.Z,
		in.MaxFraction, in.CanEncroach,
	))
}

func backendGetSweepTransform(sw Sweep, time float32) LocalTransform {
	out := box3dc.GetSweepTransform(*(*box3dc.Sweep)(unsafe.Pointer(&sw)), time)
	return *(*LocalTransform)(unsafe.Pointer(&out))
}

func backendTimeOfImpact(in TOIInput) TOIOutput {
	r := box3dc.TimeOfImpact(
		cVec3Slice(in.ProxyA.Points), in.ProxyA.Radius, *(*box3dc.Sweep)(unsafe.Pointer(&in.SweepA)),
		cVec3Slice(in.ProxyB.Points), in.ProxyB.Radius, *(*box3dc.Sweep)(unsafe.Pointer(&in.SweepB)),
		in.MaxFraction,
	)
	return TOIOutput{
		State:              TOIState(r.State),
		Point:              *(*Vec3)(unsafe.Pointer(&r.Point)),
		Normal:             *(*Vec3)(unsafe.Pointer(&r.Normal)),
		Fraction:           r.Fraction,
		Distance:           r.Distance,
		DistanceIterations: int(r.DistanceIterations),
		PushBackIterations: int(r.PushBackIterations),
		RootIterations:     int(r.RootIterations),
		UsedFallback:       r.UsedFallback != 0,
	}
}

func backendCollideSpheres(sA, sB Sphere, xfBtoA LocalTransform) LocalManifold {
	return fromCLocalManifold(box3dc.CollideSpheres(
		sA.Center.X, sA.Center.Y, sA.Center.Z, sA.Radius,
		sB.Center.X, sB.Center.Y, sB.Center.Z, sB.Radius,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&xfBtoA)),
	))
}

func backendCollideCapsuleAndSphere(cA Capsule, sB Sphere, xfBtoA LocalTransform) LocalManifold {
	return fromCLocalManifold(box3dc.CollideCapsuleAndSphere(
		cA.Center1.X, cA.Center1.Y, cA.Center1.Z, cA.Center2.X, cA.Center2.Y, cA.Center2.Z, cA.Radius,
		sB.Center.X, sB.Center.Y, sB.Center.Z, sB.Radius,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&xfBtoA)),
	))
}

func backendCollideHullAndSphere(hullSlotA int32, sB Sphere, xfBtoA LocalTransform, cache *SimplexCache) (LocalManifold, bool) {
	var cPtr *box3dc.SimplexCache
	if cache != nil {
		cPtr = (*box3dc.SimplexCache)(unsafe.Pointer(cache))
	}
	m, ok := box3dc.CollideHullAndSphere(
		hullSlotA,
		sB.Center.X, sB.Center.Y, sB.Center.Z, sB.Radius,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&xfBtoA)),
		cPtr,
	)
	if !ok {
		return LocalManifold{}, false
	}
	return fromCLocalManifold(m), true
}

func backendCollideCapsules(cA, cB Capsule, xfBtoA LocalTransform) LocalManifold {
	return fromCLocalManifold(box3dc.CollideCapsules(
		cA.Center1.X, cA.Center1.Y, cA.Center1.Z, cA.Center2.X, cA.Center2.Y, cA.Center2.Z, cA.Radius,
		cB.Center1.X, cB.Center1.Y, cB.Center1.Z, cB.Center2.X, cB.Center2.Y, cB.Center2.Z, cB.Radius,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&xfBtoA)),
	))
}

func backendCollideHullAndCapsule(hullSlotA int32, cB Capsule, xfBtoA LocalTransform, cache *SimplexCache) (LocalManifold, bool) {
	var cPtr *box3dc.SimplexCache
	if cache != nil {
		cPtr = (*box3dc.SimplexCache)(unsafe.Pointer(cache))
	}
	m, ok := box3dc.CollideHullAndCapsule(
		hullSlotA,
		cB.Center1.X, cB.Center1.Y, cB.Center1.Z, cB.Center2.X, cB.Center2.Y, cB.Center2.Z, cB.Radius,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&xfBtoA)),
		cPtr,
	)
	if !ok {
		return LocalManifold{}, false
	}
	return fromCLocalManifold(m), true
}

func backendCollideHulls(hullSlotA, hullSlotB int32, xfBtoA LocalTransform, cache *SATCache) (LocalManifold, bool) {
	var cPtr *box3dc.SATCache
	if cache != nil {
		cPtr = (*box3dc.SATCache)(unsafe.Pointer(cache))
	}
	m, ok := box3dc.CollideHulls(
		hullSlotA, hullSlotB,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&xfBtoA)),
		cPtr,
	)
	if !ok {
		return LocalManifold{}, false
	}
	return fromCLocalManifold(m), true
}

func backendCollideTriangleAndSphere(triA [3]Vec3, sB Sphere) LocalManifold {
	return fromCLocalManifold(box3dc.CollideTriangleAndSphere(
		*(*[3]box3dc.Vec3)(unsafe.Pointer(&triA)),
		sB.Center.X, sB.Center.Y, sB.Center.Z, sB.Radius,
	))
}

func backendCollideTriangleAndCapsule(triA [3]Vec3, cB Capsule, cache *SimplexCache) LocalManifold {
	var cPtr *box3dc.SimplexCache
	if cache != nil {
		cPtr = (*box3dc.SimplexCache)(unsafe.Pointer(cache))
	}
	return fromCLocalManifold(box3dc.CollideTriangleAndCapsule(
		*(*[3]box3dc.Vec3)(unsafe.Pointer(&triA)),
		cB.Center1.X, cB.Center1.Y, cB.Center1.Z, cB.Center2.X, cB.Center2.Y, cB.Center2.Z, cB.Radius,
		cPtr,
	))
}

func backendCollideTriangleAndHull(triA [3]Vec3, hullSlotB int32, enableSpeculative bool, cache *SATCache) (LocalManifold, bool) {
	var cPtr *box3dc.SATCache
	if cache != nil {
		cPtr = (*box3dc.SATCache)(unsafe.Pointer(cache))
	}
	m, ok := box3dc.CollideTriangleAndHull(
		*(*[3]box3dc.Vec3)(unsafe.Pointer(&triA)),
		hullSlotB,
		enableSpeculative,
		cPtr,
	)
	if !ok {
		return LocalManifold{}, false
	}
	return fromCLocalManifold(m), true
}

// backendCollideMeshAndHull returns up to maxManifolds manifolds, or ok == false for a bad slot.
func backendCollideMeshAndHull(meshSlotA int32, scale Vec3, hullSlotB int32, xf LocalTransform, enableSpeculative, handleGhosts bool, maxManifolds int) ([]Manifold, bool) {
	var raw [box3dc.MaxMeshManifolds]box3dc.Manifold
	n := box3dc.CollideMeshAndHull(
		meshSlotA, scale.X, scale.Y, scale.Z, hullSlotB,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&xf)),
		enableSpeculative, handleGhosts, raw[:maxManifolds],
	)
	return fromCMeshManifolds(raw[:], n)
}

// backendCollideMeshAndSphere returns up to maxManifolds manifolds, or ok == false for a bad slot.
func backendCollideMeshAndSphere(meshSlotA int32, scale Vec3, sphereB Sphere, xf LocalTransform, enableSpeculative, handleGhosts bool, maxManifolds int) ([]Manifold, bool) {
	var raw [box3dc.MaxMeshManifolds]box3dc.Manifold
	n := box3dc.CollideMeshAndSphere(
		meshSlotA, scale.X, scale.Y, scale.Z,
		sphereB.Center.X, sphereB.Center.Y, sphereB.Center.Z, sphereB.Radius,
		*(*box3dc.LocalTransform)(unsafe.Pointer(&xf)),
		enableSpeculative, handleGhosts, raw[:maxManifolds],
	)
	return fromCMeshManifolds(raw[:], n)
}

func fromCMeshManifolds(raw []box3dc.Manifold, n int32) ([]Manifold, bool) {
	if n < 0 {
		return nil, false
	}
	if n == 0 {
		return nil, true
	}
	out := make([]Manifold, n)
	copy(out, unsafe.Slice((*Manifold)(unsafe.Pointer(&raw[0])), int(n)))
	return out, true
}

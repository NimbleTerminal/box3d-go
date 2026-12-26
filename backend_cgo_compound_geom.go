//go:build cgo && !js

package box3d

import (
	"unsafe"

	"nimbleterminal.dev/box3d-go/internal/box3dc"
)

var (
	_ [unsafe.Sizeof(Plane{}) - unsafe.Sizeof(box3dc.Plane{})]byte
	_ [unsafe.Sizeof(box3dc.Plane{}) - unsafe.Sizeof(Plane{})]byte
	_ [unsafe.Sizeof(HullHalfEdge{}) - unsafe.Sizeof(box3dc.HullHalfEdge{})]byte
	_ [unsafe.Sizeof(box3dc.HullHalfEdge{}) - unsafe.Sizeof(HullHalfEdge{})]byte
	_ [unsafe.Sizeof(MeshTriangle{}) - unsafe.Sizeof(box3dc.MeshTriangle{})]byte
	_ [unsafe.Sizeof(box3dc.MeshTriangle{}) - unsafe.Sizeof(MeshTriangle{})]byte
	_ [unsafe.Sizeof(MeshNode{}) - unsafe.Sizeof(box3dc.MeshNode{})]byte
	_ [unsafe.Sizeof(box3dc.MeshNode{}) - unsafe.Sizeof(MeshNode{})]byte
	_ [unsafe.Sizeof(LocalTransform{}) - unsafe.Sizeof(box3dc.LocalTransform{})]byte
	_ [unsafe.Sizeof(box3dc.LocalTransform{}) - unsafe.Sizeof(LocalTransform{})]byte
	_ [unsafe.Sizeof(Point2D{}) - unsafe.Sizeof(box3dc.Point2D{})]byte
	_ [unsafe.Sizeof(box3dc.Point2D{}) - unsafe.Sizeof(Point2D{})]byte
)

// readHullEdgeCosines fills snap.EdgeCosines (one value per full edge) from the hull selected by
// (kind, id, index).
func readHullEdgeCosines(snap *HullSnapshot, kind int32, id uint64, index int32) bool {
	n := len(snap.HalfEdges) / 2
	if n == 0 {
		return true
	}
	out := make([]float32, n)
	got := box3dc.HullSourceReadEdgeCosines(kind, id, index, out)
	if got < 0 {
		return false
	}
	if int(got) == n {
		snap.EdgeCosines = out
	}
	return true
}

// readMeshAdjacency fills snap.EdgeAngles and snap.VertexFlags when the mesh selected by
// (kind, id, index) was built with edge identification.
func readMeshAdjacency(snap *MeshSnapshot, kind int32, id uint64, index int32) bool {
	angles := make([]int8, 3*len(snap.Triangles))
	vflags := make([]uint8, len(snap.Vertices))
	mask := box3dc.MeshSourceReadAdjacency(kind, id, index, angles, vflags)
	if mask < 0 {
		return false
	}
	if mask&1 != 0 && len(angles) > 0 {
		snap.EdgeAngles = angles
	}
	if mask&2 != 0 && len(vflags) > 0 {
		snap.VertexFlags = vflags
	}
	return true
}

func backendCompoundFreeAt(slot int32) {
	box3dc.CompoundFreeAt(slot)
}

func fillHullSnapFromHeader(hdr box3dc.HullHeader) (HullSnapshot, []box3dc.Vec3, []uint8, []box3dc.HullHalfEdge, []uint8, []box3dc.Plane) {
	snap := HullSnapshot{
		AABB:           *(*AABB)(unsafe.Pointer(&hdr.AABB)),
		SurfaceArea:    hdr.SurfaceArea,
		Volume:         hdr.Volume,
		InnerRadius:    hdr.InnerRadius,
		Center:         *(*Vec3)(unsafe.Pointer(&hdr.Center)),
		CentralInertia: *(*Matrix3)(unsafe.Pointer(&hdr.CentralInertia)),
	}
	var rawPts []box3dc.Vec3
	var rawEdges []box3dc.HullHalfEdge
	var rawPlanes []box3dc.Plane
	if hdr.VertexCount > 0 {
		snap.Points = make([]Vec3, hdr.VertexCount)
		snap.VertexEdges = make([]uint8, hdr.VertexCount)
		rawPts = unsafe.Slice((*box3dc.Vec3)(unsafe.Pointer(&snap.Points[0])), len(snap.Points))
	}
	if hdr.EdgeCount > 0 {
		snap.HalfEdges = make([]HullHalfEdge, hdr.EdgeCount)
		rawEdges = unsafe.Slice((*box3dc.HullHalfEdge)(unsafe.Pointer(&snap.HalfEdges[0])), len(snap.HalfEdges))
	}
	if hdr.FaceCount > 0 {
		snap.FaceEdges = make([]uint8, hdr.FaceCount)
		snap.Planes = make([]Plane, hdr.FaceCount)
		rawPlanes = unsafe.Slice((*box3dc.Plane)(unsafe.Pointer(&snap.Planes[0])), len(snap.Planes))
	}
	return snap, rawPts, snap.VertexEdges, rawEdges, snap.FaceEdges, rawPlanes
}

func backendHullSnapshot(slot int32) (HullSnapshot, bool) {
	hdr, ok := box3dc.HullGetHeader(slot)
	if !ok {
		return HullSnapshot{}, false
	}
	snap, rawPts, vEdges, rawEdges, fEdges, rawPlanes := fillHullSnapFromHeader(hdr)
	if !box3dc.HullReadArrays(slot, rawPts, vEdges, rawEdges, fEdges, rawPlanes) {
		return HullSnapshot{}, false
	}
	if !readHullEdgeCosines(&snap, box3dc.GeomSourceAsset, uint64(uint32(slot)), 0) {
		return HullSnapshot{}, false
	}
	return snap, true
}

func backendShapeHullSnapshot(packedShape uint64) (HullSnapshot, int32) {
	hdr, st := box3dc.ShapeGetHullHeader(packedShape)
	if st != box3dc.StatusOK {
		return HullSnapshot{}, st
	}
	snap, rawPts, vEdges, rawEdges, fEdges, rawPlanes := fillHullSnapFromHeader(hdr)
	st = box3dc.ShapeReadHullArrays(packedShape, rawPts, vEdges, rawEdges, fEdges, rawPlanes)
	if st != box3dc.StatusOK {
		return HullSnapshot{}, st
	}
	if !readHullEdgeCosines(&snap, box3dc.GeomSourceShape, packedShape, 0) {
		return HullSnapshot{}, box3dc.StatusInvalidID
	}
	return snap, st
}

func backendHullCloneAt(dstSlot, srcSlot int32) bool {
	return box3dc.HullCloneAt(dstSlot, srcSlot)
}

func backendHullCloneTransformedAt(dstSlot, srcSlot int32, xf LocalTransform, scale Vec3) bool {
	return box3dc.HullCloneTransformedAt(
		dstSlot, srcSlot,
		xf.P.X, xf.P.Y, xf.P.Z,
		xf.Q.X, xf.Q.Y, xf.Q.Z, xf.Q.W,
		scale.X, scale.Y, scale.Z,
	)
}

func backendHullMakeBoxAt(slot int32, halfExtents, center Vec3, rot Quat) bool {
	return box3dc.HullMakeBoxAt(
		slot,
		halfExtents.X, halfExtents.Y, halfExtents.Z,
		center.X, center.Y, center.Z,
		rot.X, rot.Y, rot.Z, rot.W,
	)
}

func backendHullMakeScaledBoxAt(slot int32, halfExtents, center Vec3, rot Quat, postScale Vec3) bool {
	return box3dc.HullMakeScaledBoxAt(
		slot,
		halfExtents.X, halfExtents.Y, halfExtents.Z,
		center.X, center.Y, center.Z,
		rot.X, rot.Y, rot.Z, rot.W,
		postScale.X, postScale.Y, postScale.Z,
	)
}

func backendHullBuildCylinderAt(slot int32, height, radius, yOffset float32, sides int32) bool {
	return box3dc.HullBuildCylinderAt(slot, height, radius, yOffset, sides)
}

func backendHullBuildConeAt(slot int32, height, radius1, radius2 float32, slices int32) bool {
	return box3dc.HullBuildConeAt(slot, height, radius1, radius2, slices)
}

func backendHullBuildRockAt(slot int32, radius float32) bool {
	return box3dc.HullBuildRockAt(slot, radius)
}

func backendHullBuildComplexAt(slot int32, radius float32) bool {
	return box3dc.HullBuildComplexAt(slot, radius)
}

// backendHull2D sorts and welds pts in place (pts is the caller's private copy) and returns the hull.
func backendHull2D(pts []Point2D, flags int32) ([]Point2D, bool) {
	hull := make([]Point2D, 2*len(pts))
	n := box3dc.Hull2D(
		unsafe.Slice((*box3dc.Point2D)(unsafe.Pointer(&pts[0])), len(pts)),
		unsafe.Slice((*box3dc.Point2D)(unsafe.Pointer(&hull[0])), len(hull)),
		flags,
	)
	if n < 0 || int(n) > len(hull) {
		return nil, false
	}
	return hull[:n:n], true
}

// backendSimplifyHull2D simplifies hull in place (hull is the caller's private copy).
func backendSimplifyHull2D(hull []Point2D, target int32) ([]Point2D, bool) {
	n := box3dc.SimplifyHull2D(unsafe.Slice((*box3dc.Point2D)(unsafe.Pointer(&hull[0])), len(hull)), target)
	if n < 0 || int(n) > len(hull) {
		return nil, false
	}
	return hull[:n:n], true
}

// Mesh backend

func fillMeshSnapFromHeader(hdr box3dc.MeshHeader, scale Vec3) (MeshSnapshot, []box3dc.MeshNode, []box3dc.Vec3, []box3dc.MeshTriangle, []uint8, []uint8) {
	snap := MeshSnapshot{
		Bounds:          *(*AABB)(unsafe.Pointer(&hdr.Bounds)),
		SurfaceArea:     hdr.SurfaceArea,
		TreeHeight:      int(hdr.TreeHeight),
		DegenerateCount: int(hdr.DegenerateCount),
		MaterialCount:   int(hdr.MaterialCount),
		Scale:           scale,
	}
	var rawNodes []box3dc.MeshNode
	var rawVerts []box3dc.Vec3
	var rawTris []box3dc.MeshTriangle
	if hdr.NodeCount > 0 {
		snap.Nodes = make([]MeshNode, hdr.NodeCount)
		rawNodes = unsafe.Slice((*box3dc.MeshNode)(unsafe.Pointer(&snap.Nodes[0])), len(snap.Nodes))
	}
	if hdr.VertexCount > 0 {
		snap.Vertices = make([]Vec3, hdr.VertexCount)
		rawVerts = unsafe.Slice((*box3dc.Vec3)(unsafe.Pointer(&snap.Vertices[0])), len(snap.Vertices))
	}
	if hdr.TriangleCount > 0 {
		snap.Triangles = make([]MeshTriangle, hdr.TriangleCount)
		snap.MaterialIndices = make([]uint8, hdr.TriangleCount)
		snap.EdgeFlags = make([]uint8, hdr.TriangleCount)
		rawTris = unsafe.Slice((*box3dc.MeshTriangle)(unsafe.Pointer(&snap.Triangles[0])), len(snap.Triangles))
	}
	return snap, rawNodes, rawVerts, rawTris, snap.MaterialIndices, snap.EdgeFlags
}

func backendMeshSnapshot(slot int32) (MeshSnapshot, bool) {
	hdr, ok := box3dc.MeshGetHeader(slot)
	if !ok {
		return MeshSnapshot{}, false
	}
	snap, rawNodes, rawVerts, rawTris, mats, flags := fillMeshSnapFromHeader(hdr, Vec3{X: 1, Y: 1, Z: 1})
	if !box3dc.MeshReadArrays(slot, rawNodes, rawVerts, rawTris, mats, flags) {
		return MeshSnapshot{}, false
	}
	if !readMeshAdjacency(&snap, box3dc.GeomSourceAsset, uint64(uint32(slot)), 0) {
		return MeshSnapshot{}, false
	}
	return snap, true
}

func backendShapeMeshSnapshot(packedShape uint64) (MeshSnapshot, int32) {
	hdr, sc, st := box3dc.ShapeGetMeshHeader(packedShape)
	if st != box3dc.StatusOK {
		return MeshSnapshot{}, st
	}
	snap, rawNodes, rawVerts, rawTris, mats, flags := fillMeshSnapFromHeader(hdr, *(*Vec3)(unsafe.Pointer(&sc)))
	st = box3dc.ShapeReadMeshArrays(packedShape, rawNodes, rawVerts, rawTris, mats, flags)
	if st != box3dc.StatusOK {
		return MeshSnapshot{}, st
	}
	if !readMeshAdjacency(&snap, box3dc.GeomSourceShape, packedShape, 0) {
		return MeshSnapshot{}, box3dc.StatusInvalidID
	}
	return snap, st
}

func backendMeshQueryAABB(slot int32, scale Vec3, bounds AABB, callSlot int32) bool {
	return box3dc.MeshQueryAABB(slot, scale.X, scale.Y, scale.Z, *(*box3dc.AABB)(unsafe.Pointer(&bounds)), callSlot)
}

func backendMeshBuildWithDegeneratesAt(slot int32, def MeshDef, outDegenerates []int32) (int32, bool) {
	rawVerts := unsafe.Slice((*box3dc.Vec3)(unsafe.Pointer(&def.Vertices[0])), len(def.Vertices))
	return box3dc.MeshBuildWithDegeneratesAt(
		slot,
		rawVerts,
		def.Indices,
		def.MaterialIndices,
		def.WeldTolerance,
		def.WeldVertices,
		def.UseMedianSplit,
		def.IdentifyEdges,
		def.ClockWiseWinding,
		outDegenerates,
	)
}

func backendMeshBuildGridAt(slot, xCount, zCount int32, cellWidth float32, materialCount int32, identifyEdges bool) bool {
	return box3dc.MeshBuildGridAt(slot, xCount, zCount, cellWidth, materialCount, identifyEdges)
}

func backendMeshBuildWaveAt(slot, xCount, zCount int32, cellWidth, amplitude, rowFreq, colFreq float32) bool {
	return box3dc.MeshBuildWaveAt(slot, xCount, zCount, cellWidth, amplitude, rowFreq, colFreq)
}

func backendMeshBuildTorusAt(slot, radialRes, tubularRes int32, radius, thickness float32) bool {
	return box3dc.MeshBuildTorusAt(slot, radialRes, tubularRes, radius, thickness)
}

func backendMeshBuildBoxAt(slot int32, center, extent Vec3, identifyEdges bool) bool {
	return box3dc.MeshBuildBoxAt(slot, center.X, center.Y, center.Z, extent.X, extent.Y, extent.Z, identifyEdges)
}

func backendMeshBuildHollowBoxAt(slot int32, center, extent Vec3) bool {
	return box3dc.MeshBuildHollowBoxAt(slot, center.X, center.Y, center.Z, extent.X, extent.Y, extent.Z)
}

func backendMeshBuildPlatformAt(slot int32, center Vec3, height, topWidth, bottomWidth float32) bool {
	return box3dc.MeshBuildPlatformAt(slot, center.X, center.Y, center.Z, height, topWidth, bottomWidth)
}

// HeightField backend

func fillHFSnapFromHeader(hdr box3dc.HFHeader) HeightFieldSnapshot {
	snap := HeightFieldSnapshot{
		AABB:        *(*AABB)(unsafe.Pointer(&hdr.AABB)),
		MinHeight:   hdr.MinHeight,
		MaxHeight:   hdr.MaxHeight,
		HeightScale: hdr.HeightScale,
		Scale:       *(*Vec3)(unsafe.Pointer(&hdr.Scale)),
		ColumnCount: int(hdr.ColumnCount),
		RowCount:    int(hdr.RowCount),
		Clockwise:   hdr.Clockwise != 0,
	}
	pts := int(hdr.ColumnCount) * int(hdr.RowCount)
	cells := int(hdr.ColumnCount-1) * int(hdr.RowCount-1)
	if pts > 0 {
		snap.CompressedHeights = make([]uint16, pts)
	}
	if cells > 0 {
		snap.MaterialIndices = make([]uint8, cells)
		snap.EdgeFlags = make([]uint8, 2*cells)
	}
	return snap
}

func backendHeightFieldSnapshot(slot int32) (HeightFieldSnapshot, bool) {
	hdr, ok := box3dc.HeightFieldGetHeader(slot)
	if !ok {
		return HeightFieldSnapshot{}, false
	}
	snap := fillHFSnapFromHeader(hdr)
	if !box3dc.HeightFieldReadArrays(slot, snap.CompressedHeights, snap.MaterialIndices, snap.EdgeFlags) {
		return HeightFieldSnapshot{}, false
	}
	return snap, true
}

func backendShapeHeightFieldSnapshot(packedShape uint64) (HeightFieldSnapshot, int32) {
	hdr, st := box3dc.ShapeGetHFHeader(packedShape)
	if st != box3dc.StatusOK {
		return HeightFieldSnapshot{}, st
	}
	snap := fillHFSnapFromHeader(hdr)
	st = box3dc.ShapeReadHFArrays(packedShape, snap.CompressedHeights, snap.MaterialIndices, snap.EdgeFlags)
	if st != box3dc.StatusOK {
		return HeightFieldSnapshot{}, st
	}
	return snap, st
}

func backendHeightFieldQueryAABB(slot int32, bounds AABB, callSlot int32) bool {
	return box3dc.HeightFieldQueryAABB(slot, *(*box3dc.AABB)(unsafe.Pointer(&bounds)), callSlot)
}

func backendHeightFieldBuildGridAt(slot, rowCount, colCount int32, scale Vec3, makeHoles bool) bool {
	return box3dc.HeightFieldBuildGridAt(slot, rowCount, colCount, scale.X, scale.Y, scale.Z, makeHoles)
}

func backendHeightFieldBuildWaveAt(slot, rowCount, colCount int32, scale Vec3, rowFreq, colFreq float32, makeHoles bool) bool {
	return box3dc.HeightFieldBuildWaveAt(slot, rowCount, colCount, scale.X, scale.Y, scale.Z, rowFreq, colFreq, makeHoles)
}

// Compound backend

func backendCompoundBuildAt(
	slot int32,
	caps []CompoundCapsuleDef,
	hulls []rawCompoundHullItem,
	meshes []rawCompoundMeshItem,
	spheres []CompoundSphereDef,
) int32 {
	var cCaps []box3dc.CompoundCapsuleDef
	if len(caps) > 0 {
		cCaps = make([]box3dc.CompoundCapsuleDef, len(caps))
		for i, c := range caps {
			cCaps[i] = box3dc.CompoundCapsuleDef{
				C1X: c.Capsule.Center1.X, C1Y: c.Capsule.Center1.Y, C1Z: c.Capsule.Center1.Z,
				C2X: c.Capsule.Center2.X, C2Y: c.Capsule.Center2.Y, C2Z: c.Capsule.Center2.Z,
				Radius:   c.Capsule.Radius,
				Material: toCSurfaceMaterial(c.Material),
			}
		}
	}
	var cHulls []box3dc.CompoundHullDef
	if len(hulls) > 0 {
		cHulls = make([]box3dc.CompoundHullDef, len(hulls))
		for i, h := range hulls {
			cHulls[i] = box3dc.CompoundHullDef{
				HullSlot:  h.hullSlot,
				Transform: *(*box3dc.LocalTransform)(unsafe.Pointer(&h.xf)),
				Material:  toCSurfaceMaterial(h.mat),
			}
		}
	}
	var cMeshes []box3dc.CompoundMeshDef
	var cMeshMats []box3dc.SurfaceMaterial
	if len(meshes) > 0 {
		cMeshes = make([]box3dc.CompoundMeshDef, len(meshes))
		for i, m := range meshes {
			cMeshes[i] = box3dc.CompoundMeshDef{
				MeshSlot:      m.meshSlot,
				MaterialCount: int32(len(m.mats)),
				Transform:     *(*box3dc.LocalTransform)(unsafe.Pointer(&m.xf)),
				SX:            m.scale.X, SY: m.scale.Y, SZ: m.scale.Z,
				MaterialStart: int32(len(cMeshMats)),
			}
			for _, mat := range m.mats {
				cMeshMats = append(cMeshMats, toCSurfaceMaterial(mat))
			}
		}
	}
	var cSpheres []box3dc.CompoundSphereDef
	if len(spheres) > 0 {
		cSpheres = make([]box3dc.CompoundSphereDef, len(spheres))
		for i, s := range spheres {
			cSpheres[i] = box3dc.CompoundSphereDef{
				CX: s.Sphere.Center.X, CY: s.Sphere.Center.Y, CZ: s.Sphere.Center.Z,
				Radius:   s.Sphere.Radius,
				Material: toCSurfaceMaterial(s.Material),
			}
		}
	}
	return box3dc.CompoundBuildAt(slot, cCaps, cHulls, cMeshes, cMeshMats, cSpheres)
}

func backendCompoundGetStats(slot int32) (compoundStats, bool) {
	st, ok := box3dc.CompoundGetStats(slot)
	if !ok {
		return compoundStats{}, false
	}
	return compoundStats{
		capsuleCount:    st.CapsuleCount,
		hullCount:       st.HullCount,
		meshCount:       st.MeshCount,
		sphereCount:     st.SphereCount,
		sharedHullCount: st.SharedHullCount,
		sharedMeshCount: st.SharedMeshCount,
		materialCount:   st.MaterialCount,
		byteCount:       st.ByteCount,
	}, true
}

func backendCompoundGetBounds(slot int32) (AABB, int32, bool) {
	b, height, ok := box3dc.CompoundGetBounds(slot)
	if !ok {
		return AABB{}, 0, false
	}
	return *(*AABB)(unsafe.Pointer(&b)), height, true
}

func backendCompoundBytes(slot int32) ([]byte, bool) {
	n := box3dc.CompoundReadBytes(slot, nil)
	if n <= 0 {
		return nil, false
	}
	out := make([]byte, n)
	if box3dc.CompoundReadBytes(slot, out) != n {
		return nil, false
	}
	return out, true
}

func backendCompoundLoadBytesAt(slot int32, data []byte) bool {
	return box3dc.CompoundLoadBytesAt(slot, data)
}

func backendCompoundMaterials(slot int32) ([]SurfaceMaterial, bool) {
	n := box3dc.CompoundReadMaterials(slot, nil)
	if n < 0 {
		return nil, false
	}
	if n == 0 {
		return nil, true
	}
	raw := make([]box3dc.SurfaceMaterial, n)
	if box3dc.CompoundReadMaterials(slot, raw) != n {
		return nil, false
	}
	out := make([]SurfaceMaterial, n)
	for i, m := range raw {
		out[i] = fromCSurfaceMaterial(m)
	}
	return out, true
}

func backendCompoundGetCapsule(slot, index int32) (CompoundCapsule, bool) {
	c1x, c1y, c1z, c2x, c2y, c2z, r, mi, ok := box3dc.CompoundGetCapsule(slot, index)
	if !ok {
		return CompoundCapsule{}, false
	}
	return CompoundCapsule{
		Capsule: Capsule{
			Center1: Vec3{X: c1x, Y: c1y, Z: c1z},
			Center2: Vec3{X: c2x, Y: c2y, Z: c2z},
			Radius:  r,
		},
		MaterialIndex: int(mi),
	}, true
}

func backendCompoundGetSphere(slot, index int32) (CompoundSphere, bool) {
	cx, cy, cz, r, mi, ok := box3dc.CompoundGetSphere(slot, index)
	if !ok {
		return CompoundSphere{}, false
	}
	return CompoundSphere{
		Sphere: Sphere{
			Center: Vec3{X: cx, Y: cy, Z: cz},
			Radius: r,
		},
		MaterialIndex: int(mi),
	}, true
}

func backendCompoundGetHull(slot, index int32) (CompoundHull, bool) {
	xf, mi, hdr, ok := box3dc.CompoundGetHullInfo(slot, index)
	if !ok {
		return CompoundHull{}, false
	}
	snap, rawPts, vEdges, rawEdges, fEdges, rawPlanes := fillHullSnapFromHeader(hdr)
	if !box3dc.CompoundReadHullArrays(slot, index, rawPts, vEdges, rawEdges, fEdges, rawPlanes) {
		return CompoundHull{}, false
	}
	if !readHullEdgeCosines(&snap, box3dc.GeomSourceCompound, uint64(uint32(slot)), index) {
		return CompoundHull{}, false
	}
	return CompoundHull{
		Hull:          snap,
		Transform:     *(*LocalTransform)(unsafe.Pointer(&xf)),
		MaterialIndex: int(mi),
	}, true
}

func backendCompoundGetMesh(slot, index int32) (CompoundMesh, bool) {
	xf, sc, matCount, hdr, ok := box3dc.CompoundGetMeshInfo(slot, index)
	if !ok || matCount < 0 {
		return CompoundMesh{}, false
	}
	scale := *(*Vec3)(unsafe.Pointer(&sc))
	snap, rawNodes, rawVerts, rawTris, mats, flags := fillMeshSnapFromHeader(hdr, scale)
	if !box3dc.CompoundReadMeshArrays(slot, index, rawNodes, rawVerts, rawTris, mats, flags) {
		return CompoundMesh{}, false
	}
	if !readMeshAdjacency(&snap, box3dc.GeomSourceCompound, uint64(uint32(slot)), index) {
		return CompoundMesh{}, false
	}
	var mi []int
	if matCount > 0 {
		raw := make([]int32, matCount)
		if box3dc.CompoundReadMeshMaterialIndices(slot, index, raw) != matCount {
			return CompoundMesh{}, false
		}
		mi = make([]int, matCount)
		for i, v := range raw {
			mi[i] = int(v)
		}
	}
	return CompoundMesh{
		Mesh:            snap,
		Transform:       *(*LocalTransform)(unsafe.Pointer(&xf)),
		Scale:           scale,
		MaterialIndices: mi,
	}, true
}

func backendCompoundQueryAABB(slot int32, bounds AABB, callSlot int32) bool {
	return box3dc.CompoundQueryAABB(slot, *(*box3dc.AABB)(unsafe.Pointer(&bounds)), callSlot)
}

func backendCreateCompoundShape(packedBody uint64, def ShapeDef, compoundSlot int32) (uint64, int32) {
	return box3dc.CreateCompoundShape(packedBody, toCShapeDef(def), compoundSlot)
}

func backendShapeCheckCompoundSlot(packedShape uint64, compoundSlot int32) int32 {
	return box3dc.ShapeCheckCompoundSlot(packedShape, compoundSlot)
}

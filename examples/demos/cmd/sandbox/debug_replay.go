package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	box3d "nimbleterminal.dev/box3d-go"
)

type debugOverlayMode uint8

const (
	debugOverlayOff debugOverlayMode = iota
	debugOverlayJointsContacts
	debugOverlayAABBs
	debugOverlayWorldDraw
	debugOverlayCount
)

func (d debugOverlayMode) label() string {
	switch d {
	case debugOverlayJointsContacts:
		return "joints+contacts"
	case debugOverlayAABBs:
		return "AABBs+joints"
	case debugOverlayWorldDraw:
		return "full World.Draw"
	default:
		return "off"
	}
}

// packColor combines an 8-bit draw priority (1..255) with a 24-bit RGB color.
func packColor(prio uint8, rgb uint32) uint32 {
	if prio == 0 {
		prio = 1
	}
	return (uint32(prio) << 24) | (rgb & 0x00FFFFFF)
}

var kindPackedColor = [...]uint32{
	0:             0,
	kindStatic:    packColor(uint8(kindStatic), 0x73939E),    // 115, 147, 158
	kindKinematic: packColor(uint8(kindKinematic), 0xE8D574), // 232, 213, 116
	kindBox:       packColor(uint8(kindBox), 0xF5A962),       // 245, 169, 98
	kindSphere:    packColor(uint8(kindSphere), 0x6BD5E1),    // 107, 213, 225
	kindCapsule:   packColor(uint8(kindCapsule), 0x9BE5AA),   // 155, 229, 170
	kindHull:      packColor(uint8(kindHull), 0xF27D9B),      // 242, 125, 155
	kindLaser:     packColor(uint8(kindLaser), 0xB9F870),     // 185, 248, 112
	kindNormal:    packColor(uint8(kindNormal), 0xFFFFFF),    // 255, 255, 255
	kindJoint:     packColor(uint8(kindJoint), 0x7EB8FF),     // 126, 184, 255
	kindAccent:    packColor(uint8(kindAccent), 0xFF8C66),    // 255, 140, 102
}

func writeANSITrueColor(sb *strings.Builder, rgb uint32) {
	r := uint64((rgb >> 16) & 0xFF)
	g := uint64((rgb >> 8) & 0xFF)
	b := uint64(rgb & 0xFF)
	var buf [24]byte
	out := append(buf[:0], "\x1b[38;2;"...)
	out = strconv.AppendUint(out, r, 10)
	out = append(out, ';')
	out = strconv.AppendUint(out, g, 10)
	out = append(out, ';')
	out = strconv.AppendUint(out, b, 10)
	out = append(out, 'm')
	sb.Write(out)
}

type debugChildWire struct {
	kind    box3d.ShapeType
	xf      box3d.LocalTransform
	sphere  box3d.Sphere
	capsule box3d.Capsule
	segs    [][2]box3d.Vec3
}

type debugWireframe struct {
	kind     box3d.ShapeType
	sphere   box3d.Sphere
	capsule  box3d.Capsule
	segs     [][2]box3d.Vec3
	children []debugChildWire
}

func hullSegmentsFromSnapshot(snap box3d.HullSnapshot) [][2]box3d.Vec3 {
	if len(snap.Points) == 0 || len(snap.HalfEdges) == 0 {
		return nil
	}
	segs := make([][2]box3d.Vec3, 0, len(snap.HalfEdges)/2)
	for ei, he := range snap.HalfEdges {
		twin := int(he.Twin)
		if twin > ei && twin < len(snap.HalfEdges) {
			i0 := int(he.Origin)
			i1 := int(snap.HalfEdges[twin].Origin)
			if i0 < len(snap.Points) && i1 < len(snap.Points) {
				segs = append(segs, [2]box3d.Vec3{snap.Points[i0], snap.Points[i1]})
			}
		}
	}
	return segs
}

func meshSegmentsFromSnapshot(snap box3d.MeshSnapshot, scale box3d.Vec3) [][2]box3d.Vec3 {
	if len(snap.Vertices) == 0 || len(snap.Triangles) == 0 {
		return nil
	}
	if scale.X == 0 && scale.Y == 0 && scale.Z == 0 {
		scale = box3d.Vec3{X: 1, Y: 1, Z: 1}
	}
	sv := func(idx int32) box3d.Vec3 {
		v := snap.Vertices[idx]
		return box3d.Vec3{X: v.X * scale.X, Y: v.Y * scale.Y, Z: v.Z * scale.Z}
	}
	type edgeKey struct{ a, b int32 }
	seen := make(map[edgeKey]struct{}, len(snap.Triangles)*2)
	segs := make([][2]box3d.Vec3, 0, len(snap.Triangles)*2)
	addEdge := func(i0, i1 int32) {
		if int(i0) >= len(snap.Vertices) || int(i1) >= len(snap.Vertices) {
			return
		}
		k := edgeKey{a: min(i0, i1), b: max(i0, i1)}
		if _, ok := seen[k]; ok {
			return
		}
		seen[k] = struct{}{}
		segs = append(segs, [2]box3d.Vec3{sv(i0), sv(i1)})
	}
	for ti, tri := range snap.Triangles {
		var flags box3d.MeshEdgeFlags
		if ti < len(snap.EdgeFlags) {
			flags = box3d.MeshEdgeFlags(snap.EdgeFlags[ti])
		}
		if flags&box3d.FlatEdge1 != box3d.FlatEdge1 {
			addEdge(tri.Index1, tri.Index2)
		}
		if flags&box3d.FlatEdge2 != box3d.FlatEdge2 {
			addEdge(tri.Index2, tri.Index3)
		}
		if flags&box3d.FlatEdge3 != box3d.FlatEdge3 {
			addEdge(tri.Index3, tri.Index1)
		}
	}
	return segs
}

func heightFieldSegmentsFromSnapshot(snap box3d.HeightFieldSnapshot) [][2]box3d.Vec3 {
	rows := snap.RowCount
	cols := snap.ColumnCount
	if rows < 2 || cols < 2 || len(snap.CompressedHeights) < rows*cols {
		return nil
	}
	pt := func(r, c int) box3d.Vec3 {
		h := snap.MinHeight + snap.HeightScale*float32(snap.CompressedHeights[r*cols+c])
		return box3d.Vec3{
			X: snap.Scale.X * float32(c),
			Y: snap.Scale.Y * h,
			Z: snap.Scale.Z * float32(r),
		}
	}
	isHole := func(r, c int) bool {
		if r < 0 || c < 0 || r >= rows-1 || c >= cols-1 {
			return false
		}
		ci := r*(cols-1) + c
		return ci < len(snap.MaterialIndices) && snap.MaterialIndices[ci] == box3d.HeightFieldHole
	}
	segs := make([][2]box3d.Vec3, 0, rows*(cols-1)+cols*(rows-1))
	for r := range rows {
		for c := range cols - 1 {
			if isHole(r, c) && isHole(r-1, c) {
				continue
			}
			segs = append(segs, [2]box3d.Vec3{pt(r, c), pt(r, c+1)})
		}
	}
	rowStride := max(1, (rows-1)/4)
	for r := range rows - 1 {
		for c := 0; c < cols; c += max(1, (cols-1)/12) {
			if isHole(r, c) && isHole(r, c-1) {
				continue
			}
			segs = append(segs, [2]box3d.Vec3{pt(r, c), pt(r+1, c)})
		}
		_ = rowStride
	}
	return segs
}

func (m *model) createDebugShape(ds box3d.DebugShape) any {
	switch ds.Type {
	case box3d.SphereShape:
		return &debugWireframe{kind: box3d.SphereShape, sphere: ds.Sphere}
	case box3d.CapsuleShape:
		return &debugWireframe{kind: box3d.CapsuleShape, capsule: ds.Capsule}
	case box3d.HullShape:
		snap, err := ds.Shape.HullSnapshot()
		if err != nil {
			return nil
		}
		return &debugWireframe{kind: box3d.HullShape, segs: hullSegmentsFromSnapshot(snap)}
	case box3d.MeshShape:
		snap, err := ds.Shape.MeshSnapshot()
		if err != nil {
			return nil
		}
		return &debugWireframe{kind: box3d.MeshShape, segs: meshSegmentsFromSnapshot(snap, ds.MeshScale)}
	case box3d.HeightFieldShape:
		snap, err := ds.Shape.HeightFieldSnapshot()
		if err != nil {
			return nil
		}
		return &debugWireframe{kind: box3d.HeightFieldShape, segs: heightFieldSegmentsFromSnapshot(snap)}
	case box3d.CompoundShape:
		if len(m.compoundWireCache) > 0 {
			cp := make([]debugChildWire, len(m.compoundWireCache))
			copy(cp, m.compoundWireCache)
			return &debugWireframe{kind: box3d.CompoundShape, children: cp}
		}
	}
	return nil
}

func buildCompoundWireCache(comp box3d.Compound) []debugChildWire {
	cnt, err := comp.ChildCount()
	if err != nil || cnt <= 0 {
		return nil
	}
	out := make([]debugChildWire, 0, cnt)
	for i := range cnt {
		ch, err := comp.Child(i)
		if err != nil {
			continue
		}
		cw := debugChildWire{kind: ch.Type, xf: ch.Transform}
		switch ch.Type {
		case box3d.SphereShape:
			cw.sphere = ch.Sphere
		case box3d.CapsuleShape:
			cw.capsule = ch.Capsule
		case box3d.HullShape:
			if ch.Hull != nil {
				cw.segs = hullSegmentsFromSnapshot(*ch.Hull)
			}
		case box3d.MeshShape:
			if ch.Mesh != nil {
				cw.segs = meshSegmentsFromSnapshot(*ch.Mesh, ch.Mesh.Scale)
			}
		}
		out = append(out, cw)
	}
	return out
}

func composeLocalTransform(xf box3d.Transform, local box3d.LocalTransform) box3d.Transform {
	wp := xf.TransformPoint(local.P)
	wq := xf.Q.Mul(local.Q).Normalize()
	return box3d.Transform{P: wp, Q: wq}
}

func (m *model) drawDebugWireframe(wf *debugWireframe, xf box3d.Transform, packedCol uint32) {
	if wf == nil {
		return
	}
	switch wf.kind {
	case box3d.SphereShape:
		c := xfPoint(xf, wf.sphere.Center)
		sxf := box3d.Transform{
			P: box3d.Pos{X: box3d.PosScalar(c.X), Y: box3d.PosScalar(c.Y), Z: box3d.PosScalar(c.Z)},
			Q: xf.Q,
		}
		m.drawSpherePacked(sxf, wf.sphere.Radius, packedCol)
	case box3d.CapsuleShape:
		p1 := xfPoint(xf, wf.capsule.Center1)
		p2 := xfPoint(xf, wf.capsule.Center2)
		m.drawSegmentCapsulePacked(p1, p2, wf.capsule.Radius, packedCol)
	case box3d.HullShape, box3d.MeshShape, box3d.HeightFieldShape:
		for _, seg := range wf.segs {
			m.drawLine3DPacked(xfPoint(xf, seg[0]), xfPoint(xf, seg[1]), packedCol)
		}
	case box3d.CompoundShape:
		for _, ch := range wf.children {
			cxf := composeLocalTransform(xf, ch.xf)
			switch ch.kind {
			case box3d.SphereShape:
				c := xfPoint(cxf, ch.sphere.Center)
				sxf := box3d.Transform{
					P: box3d.Pos{X: box3d.PosScalar(c.X), Y: box3d.PosScalar(c.Y), Z: box3d.PosScalar(c.Z)},
					Q: cxf.Q,
				}
				m.drawSpherePacked(sxf, ch.sphere.Radius, packedCol)
			case box3d.CapsuleShape:
				p1 := xfPoint(cxf, ch.capsule.Center1)
				p2 := xfPoint(cxf, ch.capsule.Center2)
				m.drawSegmentCapsulePacked(p1, p2, ch.capsule.Radius, packedCol)
			default:
				for _, seg := range ch.segs {
					m.drawLine3DPacked(xfPoint(cxf, seg[0]), xfPoint(cxf, seg[1]), packedCol)
				}
			}
		}
	}
}

func (m *model) drawSegmentCapsulePacked(c1, c2 box3d.Vec3, radius float32, packedCol uint32) {
	axis := c2.Sub(c1)
	axisLen := axis.Length()
	var perpX, perpY box3d.Vec3
	if axisLen > 1e-5 {
		dir := axis.Scale(1.0 / axisLen)
		up := box3d.Vec3{Y: 1}
		if math.Abs(float64(dir.Y)) > 0.9 {
			up = box3d.Vec3{X: 1}
		}
		perpX = normVec3(dir.Cross(up)).Scale(radius)
		perpY = normVec3(dir.Cross(perpX)).Scale(radius)
	} else {
		perpX = box3d.Vec3{X: radius}
		perpY = box3d.Vec3{Y: radius}
	}
	m.drawLine3DPacked(c1.Add(perpX), c2.Add(perpX), packedCol)
	m.drawLine3DPacked(c1.Sub(perpX), c2.Sub(perpX), packedCol)
	m.drawLine3DPacked(c1.Add(perpY), c2.Add(perpY), packedCol)
	m.drawLine3DPacked(c1.Sub(perpY), c2.Sub(perpY), packedCol)

	const segs = 12
	for _, center := range [2]box3d.Vec3{c1, c2} {
		for i := range segs {
			a0 := float64(i) * (2 * math.Pi / segs)
			a1 := float64(i+1) * (2 * math.Pi / segs)
			p0 := box3d.Vec3{X: center.X + float32(math.Cos(a0))*radius, Y: center.Y, Z: center.Z + float32(math.Sin(a0))*radius}
			p1 := box3d.Vec3{X: center.X + float32(math.Cos(a1))*radius, Y: center.Y, Z: center.Z + float32(math.Sin(a1))*radius}
			m.drawLine3DPacked(p0, p1, packedCol)
		}
	}
}

func (m *model) drawAABBPacked(b box3d.AABB, packedCol uint32) {
	lo, hi := b.LowerBound, b.UpperBound
	corners := [8]box3d.Vec3{
		{X: lo.X, Y: lo.Y, Z: lo.Z},
		{X: hi.X, Y: lo.Y, Z: lo.Z},
		{X: hi.X, Y: hi.Y, Z: lo.Z},
		{X: lo.X, Y: hi.Y, Z: lo.Z},
		{X: lo.X, Y: lo.Y, Z: hi.Z},
		{X: hi.X, Y: lo.Y, Z: hi.Z},
		{X: hi.X, Y: hi.Y, Z: hi.Z},
		{X: lo.X, Y: hi.Y, Z: hi.Z},
	}
	for _, e := range boxEdges {
		m.drawLine3DPacked(corners[e[0]], corners[e[1]], packedCol)
	}
}

func brightenHexColor(c box3d.HexColor) uint32 {
	rgb := uint32(c) & 0x00FFFFFF
	r := (rgb >> 16) & 0xFF
	g := (rgb >> 8) & 0xFF
	b := rgb & 0xFF
	if r+g+b < 150 {
		r = min(255, r+85)
		g = min(255, g+85)
		b = min(255, b+85)
	}
	return (r << 16) | (g << 8) | b
}

func (m *model) makeBrailleDebugDraw(drawShapes, drawJoints, drawContacts, drawAABBs, drawGraphColors bool) box3d.DebugDraw {
	dd := box3d.DefaultDebugDraw()
	dd.JointScale = 0.65
	dd.ForceScale = 0.015
	dd.DrawShapes = drawShapes
	dd.DrawJoints = drawJoints
	dd.DrawJointExtras = drawJoints
	dd.DrawContacts = drawContacts
	dd.DrawContactNormals = drawContacts
	dd.DrawAABBs = drawAABBs
	dd.DrawGraphColors = drawGraphColors

	dd.DrawShape = func(userShape any, xf box3d.Transform, color box3d.HexColor) bool {
		wf, _ := userShape.(*debugWireframe)
		prio := uint8(4)
		if wf != nil && (wf.kind == box3d.MeshShape || wf.kind == box3d.HeightFieldShape || wf.kind == box3d.CompoundShape) {
			prio = uint8(kindStatic)
		}
		m.drawDebugWireframe(wf, xf, packColor(prio, brightenHexColor(color)))
		return true
	}
	dd.DrawSegment = func(p1, p2 box3d.Pos, color box3d.HexColor) {
		m.drawLine3DPacked(p1.Vec3(), p2.Vec3(), packColor(12, brightenHexColor(color)))
	}
	dd.DrawPoint = func(p box3d.Pos, size float32, color box3d.HexColor) {
		v := p.Vec3()
		sx, sz := m.project(v.X, v.Y, v.Z)
		pc := packColor(14, brightenHexColor(color))
		m.plotDotPacked(sx, sz, pc)
		if size >= 4.0 {
			m.plotDotPacked(sx-1, sz, pc)
			m.plotDotPacked(sx+1, sz, pc)
			m.plotDotPacked(sx, sz-1, pc)
			m.plotDotPacked(sx, sz+1, pc)
		}
	}
	dd.DrawSphere = func(p box3d.Pos, radius float32, color box3d.HexColor, _ float32) {
		m.drawSpherePacked(box3d.Transform{P: p, Q: box3d.IdentityQuat()}, radius, packColor(11, brightenHexColor(color)))
	}
	dd.DrawCapsule = func(p1, p2 box3d.Pos, radius float32, color box3d.HexColor, _ float32) {
		m.drawSegmentCapsulePacked(p1.Vec3(), p2.Vec3(), radius, packColor(11, brightenHexColor(color)))
	}
	dd.DrawBox = func(extents box3d.Vec3, xf box3d.Transform, color box3d.HexColor) {
		m.drawOrientedBoxPacked(xf, extents, packColor(11, brightenHexColor(color)))
	}
	dd.DrawBounds = func(aabb box3d.AABB, color box3d.HexColor) {
		m.drawAABBPacked(aabb, packColor(2, brightenHexColor(color)))
	}
	dd.DrawTransform = func(xf box3d.Transform) {
		o := xf.P.Vec3()
		m.drawLine3DPacked(o, xfPoint(xf, box3d.Vec3{X: 0.45}), packColor(13, 0xFF5555))
		m.drawLine3DPacked(o, xfPoint(xf, box3d.Vec3{Y: 0.45}), packColor(13, 0x55FF55))
		m.drawLine3DPacked(o, xfPoint(xf, box3d.Vec3{Z: 0.45}), packColor(13, 0x5599FF))
	}
	return dd
}

// ---------------------------------------------------------------------------
// Deterministic 'B3RC' Recording & RecPlayer Time-Scrubbing
// ---------------------------------------------------------------------------

func (m *model) stopActiveRecording() {
	if m.recordingActive && !m.world.IsZero() && m.world.IsValid() {
		_ = m.world.StopRecording()
	}
	m.recordingActive = false
	if !m.rec.IsZero() && m.rec.IsValid() {
		_ = m.rec.Destroy()
	}
	m.rec = box3d.Recording{}
	m.recFrames = 0
}

func (m *model) stopReplay() {
	if !m.player.IsZero() && m.player.IsValid() {
		_ = m.player.Destroy()
	}
	m.player = box3d.RecPlayer{}
	m.replayActive = false
	m.replayPlaying = false
	m.replayValidated = false
	m.replayBytes = 0
}

func (m *model) toggleRecordingOrReplay() {
	if m.replayActive {
		m.stopReplay()
		m.paused = false
		m.refreshSnapshot()
		m.status = "exited RecPlayer · back to live simulation"
		return
	}
	if !m.recordingActive {
		rec, err := box3d.NewRecording(64 * 1024)
		if err != nil {
			m.status = fmt.Sprintf("NewRecording error: %v", err)
			return
		}
		if err := m.world.StartRecording(rec); err != nil {
			_ = rec.Destroy()
			m.status = fmt.Sprintf("StartRecording error: %v", err)
			return
		}
		m.rec = rec
		m.recordingActive = true
		m.recFrames = 0
		m.paused = false
		m.status = "recording 'B3RC' stream · interact, then press v to scrub replay"
		return
	}

	// Finalize recording, validate deterministic FNV-1a replay hashes, and enter RecPlayer.
	if m.recFrames == 0 {
		m.stepPhysics()
	}
	if err := m.world.StopRecording(); err != nil {
		m.status = fmt.Sprintf("StopRecording error: %v", err)
		return
	}
	m.recordingActive = false
	data, err := m.rec.Bytes()
	_ = m.rec.Destroy()
	m.rec = box3d.Recording{}
	if err != nil || len(data) == 0 {
		m.status = "empty recording"
		return
	}

	valid, valErr := box3d.ValidateReplay(data, 1)
	player, err := box3d.NewRecPlayer(data, 1)
	if err != nil {
		m.status = fmt.Sprintf("NewRecPlayer error: %v", err)
		return
	}
	_ = player.SetDebugShapeCallbacks(m.createDebugShape, nil)
	_ = player.SetKeyframePolicy(4*1024*1024, 10)
	fc, _ := player.FrameCount()
	if fc > 0 {
		_ = player.SeekFrame(fc)
	}

	m.player = player
	m.replayActive = true
	m.replayPlaying = false
	m.replayValidated = valErr == nil && valid
	m.replayBytes = len(data)
	hashBadge := "HASH OK"
	if !m.replayValidated {
		hashBadge = "hash mismatch"
	}
	m.status = fmt.Sprintf("RecPlayer (%d frames, %.1f KB, %s) · ,/. scrub · </> ±15 · a play · v live",
		fc, float64(len(data))/1024.0, hashBadge)
}

func (m *model) stepReplayTick() {
	if !m.replayActive || m.player.IsZero() {
		return
	}
	atEnd, _ := m.player.IsAtEnd()
	if atEnd {
		_ = m.player.Restart()
	}
	_, _ = m.player.StepFrame()
}

func (m *model) seekReplayDelta(delta int) {
	if !m.replayActive || m.player.IsZero() {
		return
	}
	m.replayPlaying = false
	cur, _ := m.player.Frame()
	total, _ := m.player.FrameCount()
	target := max(0, min(total, cur+delta))
	if err := m.player.SeekFrame(target); err == nil {
		qc, _ := m.player.FrameQueryCount()
		m.status = fmt.Sprintf("scrubbed to frame %d/%d (%d recorded queries)", target, total, qc)
	}
}

func (m *model) restartReplay() {
	if !m.replayActive || m.player.IsZero() {
		return
	}
	m.replayPlaying = false
	_ = m.player.Restart()
	total, _ := m.player.FrameCount()
	m.status = fmt.Sprintf("rewound to frame 0/%d", total)
}

func (m *model) renderReplayWorld() {
	pw, err := m.player.World()
	if err != nil || !pw.IsValid() {
		return
	}
	drawAABBs := m.debugOverlay == debugOverlayAABBs
	drawGraph := m.debugOverlay == debugOverlayWorldDraw
	dd := m.makeBrailleDebugDraw(true, true, true, drawAABBs, drawGraph)
	_ = pw.Draw(&dd, box3d.AllMaskBits)
	_ = m.player.DrawFrameQueries(&dd, -1, -1)
}

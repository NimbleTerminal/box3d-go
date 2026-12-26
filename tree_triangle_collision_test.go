package box3d_test

import (
	"encoding/binary"
	"errors"
	"math"
	"sort"
	"testing"

	box3d "nimbleterminal.dev/box3d-go"
)

func treeBox(cx, cy, cz, half float32) box3d.AABB {
	return box3d.AABB{
		LowerBound: box3d.Vec3{X: cx - half, Y: cy - half, Z: cz - half},
		UpperBound: box3d.Vec3{X: cx + half, Y: cy + half, Z: cz + half},
	}
}

func treeQueryUserData(t *testing.T, tree box3d.DynamicTree, aabb box3d.AABB) []uint64 {
	t.Helper()
	hits, _, err := tree.AppendQuery(nil, aabb, box3d.AllMaskBits, false)
	if err != nil {
		t.Fatalf("AppendQuery: %v", err)
	}
	out := make([]uint64, len(hits))
	for i, h := range hits {
		out[i] = h.UserData
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// TestDynamicTreeProxyPoolMovedFlagsAndSnapshot covers the split node/proxy tree layout: pool growth past the
// initial capacity, free sibling pairs and free proxies, 64-bit user data, moved flags, and snapshots.
func TestDynamicTreeProxyPoolMovedFlagsAndSnapshot(t *testing.T) {
	tree, err := box3d.NewDynamicTree(4)
	if err != nil {
		t.Fatalf("NewDynamicTree: %v", err)
	}
	defer tree.Destroy()

	if err := tree.Validate(); err != nil {
		t.Fatalf("Validate on empty tree: %v", err)
	}
	if h, err := tree.Height(); err != nil || h != 0 {
		t.Fatalf("empty Height = %d, %v", h, err)
	}

	// User data above 32 bits must survive: leaf nodes only keep the low 32 bits, the proxy keeps all 64.
	const userBase = uint64(0x0000_0007_0000_0000)
	const count = 40
	ids := make([]int, count)
	for i := range ids {
		id, err := tree.CreateProxy(treeBox(float32(i)*3, 0, 0, 1), uint64(1)<<(i%3), userBase+uint64(i))
		if err != nil {
			t.Fatalf("CreateProxy %d: %v", i, err)
		}
		ids[i] = id
	}
	if err := tree.Validate(); err != nil {
		t.Fatalf("Validate after growth: %v", err)
	}
	if err := tree.ValidateNoMoved(); err != nil {
		t.Fatalf("ValidateNoMoved after CreateProxy: %v", err)
	}
	if pc, err := tree.ProxyCount(); err != nil || pc != count {
		t.Fatalf("ProxyCount = %d, %v", pc, err)
	}
	if ud, err := tree.UserData(ids[7]); err != nil || ud != userBase+7 {
		t.Fatalf("UserData = %#x, %v", ud, err)
	}
	if bits, err := tree.CategoryBits(ids[7]); err != nil || bits != 2 {
		t.Fatalf("CategoryBits = %d, %v", bits, err)
	}
	if err := tree.SetCategoryBits(ids[7], 8); err != nil {
		t.Fatalf("SetCategoryBits: %v", err)
	}
	maskHits, _, err := tree.AppendQuery(nil, treeBox(60, 0, 0, 100), 8, true)
	if err != nil || len(maskHits) != 1 || maskHits[0].ProxyID != ids[7] || maskHits[0].UserData != userBase+7 {
		t.Fatalf("masked AppendQuery = %+v, %v", maskHits, err)
	}

	// Destroy every third proxy: leaves free sibling pairs and free proxies behind.
	live := map[int]bool{}
	for i, id := range ids {
		if i%3 == 1 {
			if err := tree.DestroyProxy(id); err != nil {
				t.Fatalf("DestroyProxy %d: %v", i, err)
			}
			continue
		}
		live[i] = true
	}
	if err := tree.DestroyProxy(ids[1]); !errors.Is(err, box3d.ErrInvalidDynamicTree) {
		t.Fatalf("double DestroyProxy err = %v, want ErrInvalidDynamicTree", err)
	}
	if _, err := tree.AABB(ids[1]); !errors.Is(err, box3d.ErrInvalidDynamicTree) {
		t.Fatalf("AABB on freed proxy err = %v, want ErrInvalidDynamicTree", err)
	}
	if err := tree.MoveProxy(ids[4], treeBox(0, 0, 0, 0.5)); !errors.Is(err, box3d.ErrInvalidDynamicTree) {
		t.Fatalf("MoveProxy on freed proxy err = %v, want ErrInvalidDynamicTree", err)
	}
	if _, err := tree.UserData(1 << 20); !errors.Is(err, box3d.ErrInvalidDynamicTree) {
		t.Fatalf("UserData out of range err = %v, want ErrInvalidDynamicTree", err)
	}
	if err := tree.Validate(); err != nil {
		t.Fatalf("Validate after destroys: %v", err)
	}

	// MoveProxy reinserts the leaf.
	if err := tree.MoveProxy(ids[0], treeBox(0, 50, 0, 1)); err != nil {
		t.Fatalf("MoveProxy: %v", err)
	}
	if got := treeQueryUserData(t, tree, treeBox(0, 50, 0, 2)); len(got) != 1 || got[0] != userBase {
		t.Fatalf("query after MoveProxy = %#x", got)
	}
	if err := tree.ValidateNoMoved(); err != nil {
		t.Fatalf("ValidateNoMoved after MoveProxy: %v", err)
	}

	// EnlargeProxy marks the leaf and its ancestors as moved until a partial rebuild.
	if err := tree.EnlargeProxy(ids[2], treeBox(6, 0, 0, 2)); err != nil {
		t.Fatalf("EnlargeProxy: %v", err)
	}
	if err := tree.Validate(); err != nil {
		t.Fatalf("Validate after EnlargeProxy: %v", err)
	}
	if err := tree.ValidateNoMoved(); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("ValidateNoMoved after EnlargeProxy err = %v, want ErrInvalidGeometry", err)
	}
	if box, err := tree.AABB(ids[2]); err != nil || box != treeBox(6, 0, 0, 2) {
		t.Fatalf("AABB after EnlargeProxy = %+v, %v", box, err)
	}
	// A box already inside the leaf shrinks it in place and leaves the tree valid.
	if err := tree.EnlargeProxy(ids[2], treeBox(6, 0, 0, 1.5)); err != nil {
		t.Fatalf("EnlargeProxy (contained): %v", err)
	}
	if box, err := tree.AABB(ids[2]); err != nil || box != treeBox(6, 0, 0, 1.5) {
		t.Fatalf("AABB after contained EnlargeProxy = %+v, %v", box, err)
	}
	if err := tree.Validate(); err != nil {
		t.Fatalf("Validate after contained EnlargeProxy: %v", err)
	}

	// Snapshot a tree that still carries moved flags, free pairs, and free proxies.
	dirty, err := tree.Bytes()
	if err != nil {
		t.Fatalf("Bytes (dirty): %v", err)
	}
	reloaded, err := box3d.LoadDynamicTreeFromBytes(dirty, 1)
	if err != nil {
		t.Fatalf("LoadDynamicTreeFromBytes (dirty): %v", err)
	}
	defer reloaded.Destroy()
	if err := reloaded.Validate(); err != nil {
		t.Fatalf("reloaded Validate: %v", err)
	}
	if err := reloaded.ValidateNoMoved(); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("reloaded ValidateNoMoved err = %v, want ErrInvalidGeometry", err)
	}

	if n, err := tree.Rebuild(false); err != nil || n <= 0 {
		t.Fatalf("Rebuild(false) = %d, %v", n, err)
	}
	if err := tree.ValidateNoMoved(); err != nil {
		t.Fatalf("ValidateNoMoved after Rebuild(false): %v", err)
	}
	if n, err := tree.Rebuild(true); err != nil || n != len(live) {
		t.Fatalf("Rebuild(true) = %d, %v, want %d", n, err, len(live))
	}
	if err := tree.Validate(); err != nil {
		t.Fatalf("Validate after Rebuild(true): %v", err)
	}

	wantAll := make([]uint64, 0, len(live))
	for i := range ids {
		if live[i] {
			wantAll = append(wantAll, userBase+uint64(i))
		}
	}
	everything := treeBox(60, 0, 0, 200)
	check := func(name string, tr box3d.DynamicTree) {
		t.Helper()
		got := treeQueryUserData(t, tr, everything)
		if len(got) != len(wantAll) {
			t.Fatalf("%s: query returned %d proxies, want %d", name, len(got), len(wantAll))
		}
		for i := range got {
			if got[i] != wantAll[i] {
				t.Fatalf("%s: query[%d] = %#x, want %#x", name, i, got[i], wantAll[i])
			}
		}
		if pc, err := tr.ProxyCount(); err != nil || pc != len(wantAll) {
			t.Fatalf("%s: ProxyCount = %d, %v", name, pc, err)
		}
	}
	check("rebuilt", tree)
	check("reloaded", reloaded)

	// A reloaded tree has no spare node capacity: it must still grow, rebuild, and take queries.
	extra, err := reloaded.CreateProxy(treeBox(0, -80, 0, 1), 1, 999)
	if err != nil {
		t.Fatalf("CreateProxy on reloaded tree: %v", err)
	}
	for i := 0; i < 30; i++ {
		if _, err := reloaded.CreateProxy(treeBox(float32(i)*3, -120, 0, 1), 1, uint64(2000+i)); err != nil {
			t.Fatalf("CreateProxy growth on reloaded tree %d: %v", i, err)
		}
	}
	if err := reloaded.Validate(); err != nil {
		t.Fatalf("reloaded Validate after growth: %v", err)
	}
	if n, err := reloaded.Rebuild(true); err != nil || n != len(wantAll)+31 {
		t.Fatalf("reloaded Rebuild(true) = %d, %v", n, err)
	}
	if ud, err := reloaded.UserData(extra); err != nil || ud != 999 {
		t.Fatalf("reloaded UserData = %d, %v", ud, err)
	}
	rayHits := 0
	if _, err := reloaded.RayCast(box3d.RayCastInput{Origin: box3d.Vec3{X: 0, Y: -80, Z: 10}, Translation: box3d.Vec3{Z: -20}, MaxFraction: 1},
		box3d.AllMaskBits, false, func(in box3d.RayCastInput, proxyID int, userData uint64) float32 {
			if proxyID == extra && userData == 999 {
				rayHits++
			}
			return in.MaxFraction
		}); err != nil || rayHits != 1 {
		t.Fatalf("reloaded RayCast hits = %d, %v", rayHits, err)
	}

	// Scaled load scales every proxy box.
	clean, err := tree.Bytes()
	if err != nil {
		t.Fatalf("Bytes (clean): %v", err)
	}
	scaled, err := box3d.LoadDynamicTreeFromBytes(clean, 2)
	if err != nil {
		t.Fatalf("LoadDynamicTreeFromBytes (scale 2): %v", err)
	}
	defer scaled.Destroy()
	if box, err := scaled.AABB(ids[2]); err != nil || box != (box3d.AABB{
		LowerBound: box3d.Vec3{X: 9, Y: -3, Z: -3}, UpperBound: box3d.Vec3{X: 15, Y: 3, Z: 3},
	}) {
		t.Fatalf("scaled AABB = %+v, %v", box, err)
	}

	// Malformed snapshots are rejected with an error rather than an assert or a wild read.
	corrupt := func(name string, mutate func(b []byte) []byte) {
		t.Helper()
		b := mutate(append([]byte(nil), clean...))
		tr, err := box3d.LoadDynamicTreeFromBytes(b, 1)
		if err == nil {
			tr.Destroy()
			t.Fatalf("corrupt snapshot %q loaded without error", name)
		}
		if !errors.Is(err, box3d.ErrInvalidGeometry) {
			t.Fatalf("corrupt snapshot %q err = %v, want ErrInvalidGeometry", name, err)
		}
	}
	const hdr = 32
	nodeEnd := int(int32(binary.LittleEndian.Uint32(clean[8:12])))
	proxyCap := int(int32(binary.LittleEndian.Uint32(clean[20:24])))
	if want := hdr + nodeEnd*36 + proxyCap*24; len(clean) != want {
		t.Fatalf("snapshot is %d bytes, want %d (nodeEnd=%d proxyCapacity=%d)", len(clean), want, nodeEnd, proxyCap)
	}
	put := func(b []byte, off int, v int32) { binary.LittleEndian.PutUint32(b[off:off+4], uint32(v)) }
	corrupt("truncated", func(b []byte) []byte { return b[:len(b)-4] })
	corrupt("header only", func(b []byte) []byte { return b[:hdr] })
	corrupt("bad version", func(b []byte) []byte { b[0] ^= 0xff; return b })
	corrupt("odd nodeEnd", func(b []byte) []byte { put(b, 8, int32(nodeEnd-1)); return b })
	corrupt("pair free list out of range", func(b []byte) []byte { put(b, 12, int32(nodeEnd+2)); return b })
	corrupt("pair free list odd", func(b []byte) []byte { put(b, 12, 3); return b })
	corrupt("proxy count mismatch", func(b []byte) []byte { put(b, 16, int32(len(live)+1)); return b })
	corrupt("proxy free list out of range", func(b []byte) []byte { put(b, 24, int32(proxyCap+5)); return b })
	corrupt("proxy free list self loop", func(b []byte) []byte {
		// Point the first free proxy's next link at itself.
		head := int(int32(binary.LittleEndian.Uint32(b[24:28])))
		if head < 0 {
			put(b, 16, -1) // no free proxy to loop: fall back to a negative proxy count
			return b
		}
		put(b, hdr+nodeEnd*36+head*24+20, int32(head))
		return b
	})
	corrupt("root child index out of range", func(b []byte) []byte {
		// Root node flagIndex lives after the 24-byte AABB; point its child pair past nodeEnd.
		put(b, hdr+24, int32(nodeEnd+64))
		return b
	})
	corrupt("root child index is itself", func(b []byte) []byte { put(b, hdr+24, 0); return b })
	corrupt("root parent set", func(b []byte) []byte { put(b, hdr+nodeEnd*32, 2); return b })
	corrupt("wrong root height", func(b []byte) []byte { put(b, hdr+28, 1); return b })
	corrupt("NaN root box", func(b []byte) []byte {
		binary.LittleEndian.PutUint32(b[hdr:hdr+4], math.Float32bits(float32(math.NaN())))
		return b
	})
	corrupt("leaf proxy id out of range", func(b []byte) []byte {
		for i := 2; i < nodeEnd; i++ {
			off := hdr + i*32 + 24
			fi := binary.LittleEndian.Uint32(b[off : off+4])
			if fi&(1<<31) != 0 && fi&0x3fffffff != 0x3fffffff {
				binary.LittleEndian.PutUint32(b[off:off+4], (fi&0xc0000000)|uint32(proxyCap+1))
				return b
			}
		}
		t.Fatal("no leaf found in snapshot")
		return b
	})
}

func TestCollideTriangleAndConvexShapes(t *testing.T) {
	// Counter-clockwise in the XY plane: the triangle normal is +Z.
	tri := [3]box3d.Vec3{{X: -2, Y: -2}, {X: 2, Y: -2}, {X: 0, Y: 3}}
	nearZ := func(v box3d.Vec3, z float32) bool {
		return math.Abs(float64(v.X)) < 1e-3 && math.Abs(float64(v.Y)) < 1e-3 && math.Abs(float64(v.Z-z)) < 1e-3
	}

	// Sphere resting 0.1 into the front face.
	m, err := box3d.CollideTriangleAndSphere(tri, box3d.Sphere{Center: box3d.Vec3{Z: 0.4}, Radius: 0.5})
	if err != nil || len(m.Points) != 1 {
		t.Fatalf("CollideTriangleAndSphere = %+v, %v", m, err)
	}
	if !nearZ(m.Normal, 1) || math.Abs(float64(m.Points[0].Separation+0.1)) > 1e-3 {
		t.Fatalf("CollideTriangleAndSphere normal=%+v separation=%v, want +Z and -0.1", m.Normal, m.Points[0].Separation)
	}
	if m.Feature != box3d.TriangleFeatureTriangleFace {
		t.Fatalf("CollideTriangleAndSphere feature = %v, want TriangleFeatureTriangleFace", m.Feature)
	}
	// Back side is culled.
	if m, err := box3d.CollideTriangleAndSphere(tri, box3d.Sphere{Center: box3d.Vec3{Z: -0.4}, Radius: 0.5}); err != nil || len(m.Points) != 0 {
		t.Fatalf("CollideTriangleAndSphere back side = %+v, %v", m, err)
	}
	if _, err := box3d.CollideTriangleAndSphere([3]box3d.Vec3{{}, {X: 1}, {X: 2}}, box3d.Sphere{Radius: 0.5}); !errors.Is(err, box3d.ErrInvalidGeometry) {
		t.Fatalf("degenerate triangle err = %v, want ErrInvalidGeometry", err)
	}

	// Capsule lying flat on the face gives a two-point manifold, also with a corrupted GJK cache.
	capsule := box3d.Capsule{Center1: box3d.Vec3{X: -0.5, Z: 0.25}, Center2: box3d.Vec3{X: 0.5, Z: 0.25}, Radius: 0.3}
	badSimplex := box3d.SimplexCache{Count: 77, IndexA: [4]uint8{9, 200, 201, 202}, IndexB: [4]uint8{9, 200, 201, 202}}
	for _, cache := range []*box3d.SimplexCache{nil, &badSimplex, &badSimplex} {
		m, err := box3d.CollideTriangleAndCapsule(tri, capsule, cache)
		if err != nil || len(m.Points) != 2 || !nearZ(m.Normal, 1) {
			t.Fatalf("CollideTriangleAndCapsule = %+v, %v", m, err)
		}
		for _, p := range m.Points {
			if math.Abs(float64(p.Separation+0.05)) > 1e-3 {
				t.Fatalf("CollideTriangleAndCapsule separation = %v, want -0.05", p.Separation)
			}
		}
	}
	if m, err := box3d.CollideTriangleAndCapsule(tri, box3d.Capsule{
		Center1: box3d.Vec3{X: -0.5, Z: -0.25}, Center2: box3d.Vec3{X: 0.5, Z: -0.25}, Radius: 0.3,
	}, nil); err != nil || len(m.Points) != 0 {
		t.Fatalf("CollideTriangleAndCapsule back side = %+v, %v", m, err)
	}

	// Hull: the triangle is given in the hull's local frame. A unit cube centred at the origin sits 0.05 into a
	// large triangle in the plane z = -0.45 whose normal faces the cube.
	cube, err := box3d.NewCubeHull(0.5)
	if err != nil {
		t.Fatalf("NewCubeHull: %v", err)
	}
	defer cube.Destroy()
	floor := [3]box3d.Vec3{{X: -4, Y: -4, Z: -0.45}, {X: 4, Y: -4, Z: -0.45}, {X: 0, Y: 6, Z: -0.45}}

	for _, speculative := range []bool{false, true} {
		var cache box3d.SATCache
		for pass := 0; pass < 3; pass++ {
			m, err := box3d.CollideTriangleAndHull(floor, cube, &cache, speculative)
			if err != nil || len(m.Points) != 4 || !nearZ(m.Normal, 1) {
				t.Fatalf("CollideTriangleAndHull(speculative=%v) pass %d = %+v, %v", speculative, pass, m, err)
			}
			for _, p := range m.Points {
				if math.Abs(float64(p.Separation+0.05)) > 1e-3 {
					t.Fatalf("CollideTriangleAndHull separation = %v, want -0.05", p.Separation)
				}
			}
			if m.Feature == box3d.TriangleFeatureNone {
				t.Fatalf("CollideTriangleAndHull feature unset: %+v", m)
			}
		}
	}

	// Every out-of-range cache entry must be sanitized instead of indexing past the hull or the triangle.
	for typ := 0; typ < 12; typ++ {
		bad := box3d.SATCache{Type: box3d.SeparatingFeature(typ), IndexA: 251, IndexB: 253, Separation: -0.01}
		m, err := box3d.CollideTriangleAndHull(floor, cube, &bad, true)
		if err != nil {
			t.Fatalf("CollideTriangleAndHull with cache type %d: %v", typ, err)
		}
		// A backside cache entry far from the real offset is discarded, so only manual edge mode may come back empty.
		if len(m.Points) == 0 && box3d.SeparatingFeature(typ) != box3d.SeparatingManualEdgePair {
			t.Fatalf("CollideTriangleAndHull with cache type %d produced no points", typ)
		}
	}
	nanCache := box3d.SATCache{Type: box3d.SeparatingFaceAxisA, Separation: float32(math.NaN())}
	if m, err := box3d.CollideTriangleAndHull(floor, cube, &nanCache, true); err != nil || len(m.Points) != 4 {
		t.Fatalf("CollideTriangleAndHull with NaN cache = %+v, %v", m, err)
	}

	// Reversed winding puts the cube behind the triangle: culled, and the cache records the backside axis.
	flipped := [3]box3d.Vec3{floor[0], floor[2], floor[1]}
	var backCache box3d.SATCache
	for pass := 0; pass < 2; pass++ {
		m, err := box3d.CollideTriangleAndHull(flipped, cube, &backCache, true)
		if err != nil || len(m.Points) != 0 {
			t.Fatalf("CollideTriangleAndHull back side pass %d = %+v, %v", pass, m, err)
		}
		if backCache.Type != box3d.SeparatingBacksideAxis {
			t.Fatalf("back side cache type = %v, want SeparatingBacksideAxis", backCache.Type)
		}
	}

	// A separated cube leaves a separating-axis cache and no points.
	high := [3]box3d.Vec3{{X: -4, Y: -4, Z: -3}, {X: 4, Y: -4, Z: -3}, {X: 0, Y: 6, Z: -3}}
	var sepCache box3d.SATCache
	if m, err := box3d.CollideTriangleAndHull(high, cube, &sepCache, true); err != nil || len(m.Points) != 0 || sepCache.Type == box3d.SeparatingInvalidAxis {
		t.Fatalf("CollideTriangleAndHull separated = %+v, cache %+v, %v", m, sepCache, err)
	}

	if _, err := box3d.CollideTriangleAndHull(floor, box3d.Hull{}, nil, true); !errors.Is(err, box3d.ErrInvalidHull) {
		t.Fatalf("CollideTriangleAndHull zero hull err = %v, want ErrInvalidHull", err)
	}
}

package box3d

import (
	"sync"
	"sync/atomic"
)

// worldMu serializes NewWorld and World.Destroy per Box3D's multithreading contract
// (docs/foundation.md: world creation and destruction are not thread-safe across threads).
var worldMu sync.Mutex

// liveWorlds tracks the packed uint32 handle (index1<<16 | generation) for each
// active 0-based world slot in [0, MaxWorlds). A slot value of 0 means unallocated.
var liveWorlds [MaxWorlds]atomic.Uint32

func registerLiveWorld(w World) {
	if w.index1 >= 1 && int(w.index1) <= MaxWorlds {
		liveWorlds[w.index1-1].Store(w.Store())
	}
}

func unregisterLiveWorld(w World) bool {
	if w.index1 < 1 || int(w.index1) > MaxWorlds {
		return false
	}
	packed := w.Store()
	if packed == 0 {
		return false
	}
	return liveWorlds[w.index1-1].CompareAndSwap(packed, 0)
}

func isWorldLive(w World) bool {
	if w.index1 < 1 || int(w.index1) > MaxWorlds {
		return false
	}
	packed := w.Store()
	return packed != 0 && liveWorlds[w.index1-1].Load() == packed
}

// World is an opaque by-value handle to a Box3D simulation world.
// The zero value is null (IsZero() == true).
type World struct {
	index1     uint16
	generation uint16
}

// IsZero reports whether w is the zero (null) handle.
func (w World) IsZero() bool {
	return w.index1 == 0
}

// Store packs w into a uint32 matching Box3D's b3StoreWorldId layout.
func (w World) Store() uint32 {
	return (uint32(w.index1) << 16) | uint32(w.generation)
}

// LoadWorld unpacks a uint32 created by World.Store (mirrors b3LoadWorldId).
func LoadWorld(v uint32) World {
	return World{
		index1:     uint16(v >> 16),
		generation: uint16(v),
	}
}

// Body is an opaque by-value handle to a rigid body in a World.
// The zero value is null (IsZero() == true).
type Body struct {
	index1     int32
	world0     uint16
	generation uint16
	worldGen   uint16
	pad        uint16
}

// IsZero reports whether b is the zero (null) handle.
func (b Body) IsZero() bool {
	return b.index1 == 0
}

// World returns the World handle associated with b (or the zero World if b is zero).
func (b Body) World() World {
	if b.index1 <= 0 {
		return World{}
	}
	return World{
		index1:     b.world0 + 1,
		generation: b.worldGen,
	}
}

func (b Body) packed() uint64 {
	return (uint64(uint32(b.index1)) << 32) | (uint64(b.world0) << 16) | uint64(b.generation)
}

// Store packs b into a uint64 matching Box3D's b3StoreBodyId layout.
func (b Body) Store() uint64 {
	if b.index1 <= 0 {
		return 0
	}
	return b.packed()
}

// LoadBody unpacks a uint64 created by Body.Store, binding it to w's generation.
func (w World) LoadBody(v uint64) Body {
	b := makeBody(v, w.generation)
	if !b.IsZero() && b.world0 != w.index1-1 {
		return Body{}
	}
	return b
}

// LoadBody unpacks a uint64 created by Body.Store using the currently live world
// generation in b's world slot (mirrors b3LoadBodyId). Prefer World.LoadBody when
// the owning World handle is known so stale cross-world packed IDs cannot alias.
func LoadBody(v uint64) Body {
	idx := int32(v >> 32)
	if idx <= 0 {
		return Body{}
	}
	w0 := uint16(v >> 16)
	var wGen uint16
	if int(w0) < MaxWorlds {
		if lw := liveWorlds[w0].Load(); lw != 0 {
			wGen = uint16(lw)
		}
	}
	return makeBody(v, wGen)
}

func makeBody(packed uint64, worldGen uint16) Body {
	idx := int32(packed >> 32)
	if idx == 0 {
		return Body{}
	}
	return Body{
		index1:     idx,
		world0:     uint16(packed >> 16),
		generation: uint16(packed),
		worldGen:   worldGen,
	}
}

// Shape is an opaque by-value handle to a collision shape attached to a Body.
// The zero value is null (IsZero() == true).
type Shape struct {
	index1     int32
	world0     uint16
	generation uint16
	worldGen   uint16
	pad        uint16
}

// IsZero reports whether s is the zero (null) handle.
func (s Shape) IsZero() bool {
	return s.index1 == 0
}

// World returns the World handle associated with s (or the zero World if s is zero).
func (s Shape) World() World {
	if s.index1 <= 0 {
		return World{}
	}
	return World{
		index1:     s.world0 + 1,
		generation: s.worldGen,
	}
}

func (s Shape) packed() uint64 {
	return (uint64(uint32(s.index1)) << 32) | (uint64(s.world0) << 16) | uint64(s.generation)
}

// Store packs s into a uint64 matching Box3D's b3StoreShapeId layout.
func (s Shape) Store() uint64 {
	if s.index1 <= 0 {
		return 0
	}
	return s.packed()
}

// LoadShape unpacks a uint64 created by Shape.Store, binding it to w's generation.
func (w World) LoadShape(v uint64) Shape {
	s := makeShape(v, w.generation)
	if !s.IsZero() && s.world0 != w.index1-1 {
		return Shape{}
	}
	return s
}

// LoadShape unpacks a uint64 created by Shape.Store using the currently live world
// generation in s's world slot (mirrors b3LoadShapeId).
func LoadShape(v uint64) Shape {
	idx := int32(v >> 32)
	if idx <= 0 {
		return Shape{}
	}
	w0 := uint16(v >> 16)
	var wGen uint16
	if int(w0) < MaxWorlds {
		if lw := liveWorlds[w0].Load(); lw != 0 {
			wGen = uint16(lw)
		}
	}
	return makeShape(v, wGen)
}

// Joint is an opaque by-value handle to a constraint joint in a World.
// The zero value is null (IsZero() == true).
type Joint struct {
	index1     int32
	world0     uint16
	generation uint16
	worldGen   uint16
	pad        uint16
}

// IsZero reports whether j is the zero (null) handle.
func (j Joint) IsZero() bool {
	return j.index1 == 0
}

// World returns the World handle associated with j (or the zero World if j is zero).
func (j Joint) World() World {
	if j.index1 <= 0 {
		return World{}
	}
	return World{
		index1:     j.world0 + 1,
		generation: j.worldGen,
	}
}

func (j Joint) packed() uint64 {
	return (uint64(uint32(j.index1)) << 32) | (uint64(j.world0) << 16) | uint64(j.generation)
}

func makeJoint(packed uint64, worldGen uint16) Joint {
	idx := int32(packed >> 32)
	if idx == 0 {
		return Joint{}
	}
	return Joint{
		index1:     idx,
		world0:     uint16(packed >> 16),
		generation: uint16(packed),
		worldGen:   worldGen,
	}
}

func (j Joint) checkWorldLive() bool {
	return j.index1 > 0 && isWorldLive(j.World())
}

// Store packs j into a uint64 matching Box3D's b3StoreJointId layout.
func (j Joint) Store() uint64 {
	if j.index1 <= 0 {
		return 0
	}
	return j.packed()
}

// LoadJoint unpacks a uint64 created by Joint.Store, binding it to w's generation.
func (w World) LoadJoint(v uint64) Joint {
	j := makeJoint(v, w.generation)
	if !j.IsZero() && j.world0 != w.index1-1 {
		return Joint{}
	}
	return j
}

// LoadJoint unpacks a uint64 created by Joint.Store using the currently live world
// generation in j's world slot (mirrors b3LoadJointId).
func LoadJoint(v uint64) Joint {
	idx := int32(v >> 32)
	if idx <= 0 {
		return Joint{}
	}
	w0 := uint16(v >> 16)
	var wGen uint16
	if int(w0) < MaxWorlds {
		if lw := liveWorlds[w0].Load(); lw != 0 {
			wGen = uint16(lw)
		}
	}
	return makeJoint(v, wGen)
}

func makeShape(packed uint64, worldGen uint16) Shape {
	idx := int32(packed >> 32)
	if idx == 0 {
		return Shape{}
	}
	return Shape{
		index1:     idx,
		world0:     uint16(packed >> 16),
		generation: uint16(packed),
		worldGen:   worldGen,
	}
}

// Contact is an opaque, comparable by-value handle to a transient contact between
// two non-sensor shapes in a World. Contacts are created and destroyed automatically
// during World.Step or world mutations; call Contact.IsValid before querying Contact.Data.
// The zero value is null (IsZero() == true).
type Contact struct {
	index1     int32
	world0     uint16
	worldGen   uint16
	generation uint32
}

// IsZero reports whether c is the zero (null) handle.
func (c Contact) IsZero() bool {
	return c.index1 == 0
}

// World returns the World handle associated with c (or the zero World if c is zero).
func (c Contact) World() World {
	if c.index1 <= 0 {
		return World{}
	}
	return World{
		index1:     c.world0 + 1,
		generation: c.worldGen,
	}
}

func (c Contact) checkWorldLive() bool {
	return c.index1 > 0 && isWorldLive(c.World())
}

// Store packs c into three uint32 words matching Box3D's b3StoreContactId layout.
func (c Contact) Store() [3]uint32 {
	if c.index1 <= 0 {
		return [3]uint32{}
	}
	return [3]uint32{uint32(c.index1), uint32(c.world0), c.generation}
}

// LoadContact unpacks three uint32 words created by Contact.Store, binding to w's generation.
func (w World) LoadContact(values [3]uint32) Contact {
	idx := int32(values[0])
	if idx <= 0 {
		return Contact{}
	}
	w0 := uint16(values[1])
	if w0 != w.index1-1 {
		return Contact{}
	}
	return Contact{
		index1:     idx,
		world0:     w0,
		worldGen:   w.generation,
		generation: values[2],
	}
}

// LoadContact unpacks three uint32 words created by Contact.Store (mirrors b3LoadContactId).
func LoadContact(values [3]uint32) Contact {
	idx := int32(values[0])
	if idx <= 0 {
		return Contact{}
	}
	w0 := uint16(values[1])
	var wGen uint16
	if int(w0) < MaxWorlds {
		if lw := liveWorlds[w0].Load(); lw != 0 {
			wGen = uint16(lw)
		}
	}
	return Contact{
		index1:     idx,
		world0:     w0,
		worldGen:   wGen,
		generation: values[2],
	}
}

func resizeSlice[T any](s []T, n int) []T {
	if n <= 0 {
		if s == nil {
			return nil
		}
		return s[:0]
	}
	if cap(s) >= n {
		return s[:n]
	}
	return make([]T, n)
}

// Hull is an opaque, pointer-free by-value handle to a reusable convex hull collision asset.
// The zero value is null (IsZero() == true). Call Hull.Destroy when no longer needed.
type Hull struct {
	index1     uint32
	generation uint32
}

// IsZero reports whether h is the zero (null) handle.
func (h Hull) IsZero() bool { return h.index1 == 0 }

// Store packs h into a uint64 value.
func (h Hull) Store() uint64 { return (uint64(h.index1) << 32) | uint64(h.generation) }

// LoadHull unpacks a uint64 created by Hull.Store.
func LoadHull(v uint64) Hull { return Hull{index1: uint32(v >> 32), generation: uint32(v)} }

// Mesh is an opaque, pointer-free by-value handle to a reusable triangle-mesh BVH asset
// for static collision geometry. The zero value is null (IsZero() == true).
// Call Mesh.Destroy when no longer needed; live shapes already referencing the mesh keep
// its underlying data alive until their Shape, Body, or World is destroyed.
type Mesh struct {
	index1     uint32
	generation uint32
}

// IsZero reports whether m is the zero (null) handle.
func (m Mesh) IsZero() bool { return m.index1 == 0 }

// Store packs m into a uint64 value.
func (m Mesh) Store() uint64 { return (uint64(m.index1) << 32) | uint64(m.generation) }

// LoadMesh unpacks a uint64 created by Mesh.Store.
func LoadMesh(v uint64) Mesh { return Mesh{index1: uint32(v >> 32), generation: uint32(v)} }

// HeightField is an opaque, pointer-free by-value handle to a compressed terrain
// height-field asset for static collision geometry. The zero value is null (IsZero() == true).
// Call HeightField.Destroy when no longer needed; live shapes already referencing it keep
// its underlying data alive until their Shape, Body, or World is destroyed.
type HeightField struct {
	index1     uint32
	generation uint32
}

// IsZero reports whether hf is the zero (null) handle.
func (hf HeightField) IsZero() bool { return hf.index1 == 0 }

// Store packs hf into a uint64 value.
func (hf HeightField) Store() uint64 { return (uint64(hf.index1) << 32) | uint64(hf.generation) }

// LoadHeightField unpacks a uint64 created by HeightField.Store.
func LoadHeightField(v uint64) HeightField {
	return HeightField{index1: uint32(v >> 32), generation: uint32(v)}
}

// Compound is an opaque, pointer-free by-value handle to a reusable static compound
// collision asset (b3CompoundData). The zero value is null (IsZero() == true).
// Call Compound.Destroy when no longer needed; live shapes already referencing it keep
// its underlying data alive until their Shape, Body, or World is destroyed.
type Compound struct {
	index1     uint32
	generation uint32
}

// IsZero reports whether c is the zero (null) handle.
func (c Compound) IsZero() bool { return c.index1 == 0 }

// Store packs c into a uint64 value.
func (c Compound) Store() uint64 { return (uint64(c.index1) << 32) | uint64(c.generation) }

// LoadCompound unpacks a uint64 created by Compound.Store.
func LoadCompound(v uint64) Compound {
	return Compound{index1: uint32(v >> 32), generation: uint32(v)}
}

package box3d

import "sync"

type assetKind uint8

const (
	assetMesh assetKind = iota + 1
	assetHeightField
	assetCompound
)

type assetSlot struct {
	generation uint32
	refCount   int
	userAlive  bool
}

type assetPool struct {
	slots  []assetSlot
	free   []uint32
	freeFn func(int32)
}

func (p *assetPool) alloc() (idx0 uint32, gen uint32) {
	if n := len(p.free); n > 0 {
		idx0 = p.free[n-1]
		p.free = p.free[:n-1]
		s := &p.slots[idx0]
		s.userAlive = true
		s.refCount = 1
		return idx0, s.generation
	}
	idx0 = uint32(len(p.slots))
	p.slots = append(p.slots, assetSlot{
		generation: 1,
		refCount:   1,
		userAlive:  true,
	})
	return idx0, 1
}

func (p *assetPool) bumpAndRecycle(idx0 uint32) {
	s := &p.slots[idx0]
	s.generation++
	if s.generation == 0 {
		s.generation = 1
	}
	p.free = append(p.free, idx0)
}

func (p *assetPool) abort(idx0 uint32) {
	s := &p.slots[idx0]
	s.userAlive = false
	s.refCount = 0
	p.bumpAndRecycle(idx0)
}

func (p *assetPool) isUserValid(index1, gen uint32) bool {
	if index1 == 0 || int(index1-1) >= len(p.slots) {
		return false
	}
	s := &p.slots[index1-1]
	return s.userAlive && s.generation == gen
}

func (p *assetPool) retainForShape(index1, gen uint32) bool {
	if !p.isUserValid(index1, gen) {
		return false
	}
	p.slots[index1-1].refCount++
	return true
}

func (p *assetPool) releaseUser(index1, gen uint32) bool {
	if !p.isUserValid(index1, gen) {
		return false
	}
	idx0 := index1 - 1
	s := &p.slots[idx0]
	s.userAlive = false
	s.refCount--
	if s.refCount == 0 {
		p.freeFn(int32(idx0))
		p.bumpAndRecycle(idx0)
	}
	return true
}

func (p *assetPool) releaseShapeRef(idx0 uint32) {
	if int(idx0) >= len(p.slots) {
		return
	}
	s := &p.slots[idx0]
	if s.refCount <= 0 {
		return
	}
	s.refCount--
	if s.refCount == 0 {
		p.freeFn(int32(idx0))
		p.bumpAndRecycle(idx0)
	}
}

type shapeAssetRef struct {
	bodyPacked uint64
	kind       assetKind
	slotIdx0   uint32
}

var (
	// assetMu serializes collision-asset slot tables and per-shape reference tracking.
	// Lock ordering: worldMu (when held, e.g. in World.Destroy) is always acquired before assetMu.
	assetMu sync.Mutex

	hullPool        = assetPool{freeFn: backendHullFreeAt}
	meshPool        = assetPool{freeFn: backendMeshFreeAt}
	heightFieldPool = assetPool{freeFn: backendHeightFieldFreeAt}
	compoundPool    = assetPool{freeFn: backendCompoundFreeAt}

	worldAssetRefs [MaxWorlds]map[uint64]shapeAssetRef
)

func recordShapeAssetRefLocked(world0 uint16, shapePacked, bodyPacked uint64, kind assetKind, slotIdx0 uint32) {
	if int(world0) >= MaxWorlds {
		return
	}
	m := worldAssetRefs[world0]
	if m == nil {
		m = make(map[uint64]shapeAssetRef)
		worldAssetRefs[world0] = m
	} else if prev, ok := m[shapePacked]; ok {
		releaseOneAssetRefLocked(prev)
	}
	m[shapePacked] = shapeAssetRef{
		bodyPacked: bodyPacked,
		kind:       kind,
		slotIdx0:   slotIdx0,
	}
}

func releaseOneAssetRefLocked(ref shapeAssetRef) {
	switch ref.kind {
	case assetMesh:
		meshPool.releaseShapeRef(ref.slotIdx0)
	case assetHeightField:
		heightFieldPool.releaseShapeRef(ref.slotIdx0)
	case assetCompound:
		compoundPool.releaseShapeRef(ref.slotIdx0)
	}
}

func releaseShapeAssetOnShapeDestroy(world0 uint16, shapePacked uint64) {
	if int(world0) >= MaxWorlds {
		return
	}
	assetMu.Lock()
	defer assetMu.Unlock()

	m := worldAssetRefs[world0]
	if ref, ok := m[shapePacked]; ok {
		delete(m, shapePacked)
		releaseOneAssetRefLocked(ref)
	}
}

func releaseShapeAssetsOnBodyDestroy(world0 uint16, bodyPacked uint64) {
	if int(world0) >= MaxWorlds {
		return
	}
	assetMu.Lock()
	defer assetMu.Unlock()

	m := worldAssetRefs[world0]
	for shapePacked, ref := range m {
		if ref.bodyPacked == bodyPacked {
			delete(m, shapePacked)
			releaseOneAssetRefLocked(ref)
		}
	}
}

func releaseShapeAssetsOnWorldDestroy(world0 uint16) {
	if int(world0) >= MaxWorlds {
		return
	}
	assetMu.Lock()
	defer assetMu.Unlock()

	m := worldAssetRefs[world0]
	if len(m) == 0 {
		return
	}
	worldAssetRefs[world0] = nil
	for _, ref := range m {
		releaseOneAssetRefLocked(ref)
	}
}

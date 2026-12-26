package box3d

import (
	"math"
	"sync"
	"sync/atomic"
)

// MaxRestitutionIterations is the largest restitution solver iteration count Box3D accepts
// (B3_MAX_RESTITUTION_ITERATIONS).
const MaxRestitutionIterations = 63

// GetMaxManifoldPoints returns the maximum number of points in a contact manifold that the
// underlying Box3D library was compiled with (b3GetMaxManifoldPoints).
func GetMaxManifoldPoints() int {
	return backendGetMaxManifoldPoints()
}

// IsAVX2Available reports whether Box3D detected AVX2 at runtime and can use its 8-wide solver
// (b3IsAVX2Available). It is always false on arm64 and WebAssembly.
func IsAVX2Available() bool {
	return backendIsAVX2Available()
}

// ---------------------------------------------------------------------------
// World
// ---------------------------------------------------------------------------

// RestitutionIterations returns the number of iterations used by w's restitution solver
// (b3World_GetRestitutionIterations).
func (w World) RestitutionIterations() (int, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	return backendWorldGetRestitutionIterations(w.Store())
}

// SetRestitutionIterations sets the number of iterations used by w's restitution solver, in
// [0, MaxRestitutionIterations] (b3World_SetRestitutionIterations).
func (w World) SetRestitutionIterations(iterations int) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if iterations < 0 || iterations > MaxRestitutionIterations {
		return ErrInvalidConfig
	}
	return backendWorldSetRestitutionIterations(w.Store(), iterations)
}

// EnableRestitutionPropagation enables or disables restitution propagation through stacked and
// chained contacts (b3World_EnableRestitutionPropagation).
func (w World) EnableRestitutionPropagation(flag bool) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldEnableRestitutionPropagation(w.Store(), flag)
}

// IsRestitutionPropagationEnabled reports whether restitution propagation is enabled
// (b3World_IsRestitutionPropagationEnabled).
func (w World) IsRestitutionPropagationEnabled() (bool, error) {
	if !isWorldLive(w) {
		return false, ErrInvalidWorld
	}
	return backendWorldIsRestitutionPropagationEnabled(w.Store())
}

// IsotropicInertiaTolerance returns w's tolerance for treating a body's inertia as isotropic and
// skipping gyroscopic torque (b3World_GetIsotropicInertiaTolerance).
func (w World) IsotropicInertiaTolerance() (float32, error) {
	if !isWorldLive(w) {
		return 0, ErrInvalidWorld
	}
	return backendWorldGetIsotropicInertiaTolerance(w.Store())
}

// SetIsotropicInertiaTolerance sets w's gyroscopic torque tolerance in [0, 1]. It only affects
// bodies created, or whose mass is updated, afterwards (b3World_SetIsotropicInertiaTolerance).
func (w World) SetIsotropicInertiaTolerance(tolerance float32) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	if !isFinite32(tolerance) {
		return ErrNonFinite
	}
	if tolerance < 0 || tolerance > 1 {
		return ErrInvalidConfig
	}
	return backendWorldSetIsotropicInertiaTolerance(w.Store(), tolerance)
}

// EnableSSE2Fallback makes w use the 4-wide solver even when AVX2 is available. Box3D provides it
// for testing; it has no effect where AVX2 is unavailable (b3World_EnableSSE2Fallback).
func (w World) EnableSSE2Fallback(flag bool) error {
	if !isWorldLive(w) {
		return ErrInvalidWorld
	}
	if isWorldMutationLocked(w.index1 - 1) {
		return ErrWorldLocked
	}
	return backendWorldEnableSSE2Fallback(w.Store(), flag)
}

// ---------------------------------------------------------------------------
// Pull-model stepping
// ---------------------------------------------------------------------------

// TaskType identifies the kind of work a step task performs (mirrors b3TaskType). It is
// informational.
type TaskType int32

const (
	// TaskPairs finds pairs of potentially colliding shapes (the broad-phase).
	TaskPairs TaskType = 0
	// TaskCollide computes contact manifolds (the narrow-phase).
	TaskCollide TaskType = 1
	// TaskTreeRebuild rebuilds the bounding volume hierarchy. It is the long-running deferred task.
	TaskTreeRebuild TaskType = 2
	// TaskIslandSplit splits an island so that part of it can sleep.
	TaskIslandSplit TaskType = 3
	// TaskSolver solves constraints.
	TaskSolver TaskType = 4
	// TaskFinalize updates body transforms and shape bounding boxes.
	TaskFinalize TaskType = 5
	// TaskContinuous performs continuous collision detection.
	TaskContinuous TaskType = 6
	// TaskSensors computes sensor overlaps and events.
	TaskSensors TaskType = 7
)

// String returns Box3D's short name for t (b3GetTaskTypeName), or "" for an unknown type.
func (t TaskType) String() string {
	switch t {
	case TaskPairs:
		return "pairs"
	case TaskCollide:
		return "collide"
	case TaskTreeRebuild:
		return "tree"
	case TaskIslandSplit:
		return "split"
	case TaskSolver:
		return "solve"
	case TaskFinalize:
		return "finalize"
	case TaskContinuous:
		return "continuous"
	case TaskSensors:
		return "sensors"
	default:
		return ""
	}
}

// StepTask is one unit of work handed out by World.BeginStep or World.ContinueStep. Call Run
// exactly once. Tasks of one batch may run concurrently on any goroutines.
type StepTask struct {
	// Type says what the task does. It is informational.
	Type TaskType
	// Deferred marks the task that may keep running across later ContinueStep calls. A later
	// batch lists it in StepBatch.JoinTasks, and it must have finished before the ContinueStep
	// that follows that batch. Running it with the rest of its batch is also correct.
	Deferred bool

	world0 uint16
	gen    uint32
	index  int32
}

// StepBatch is the set of tasks to run before the next World.ContinueStep. An empty batch (no
// Tasks and no JoinTasks) means the step is complete.
type StepBatch struct {
	// Tasks must all be run. Every task that is not Deferred must have finished before the next
	// ContinueStep.
	Tasks []StepTask
	// JoinTasks are deferred tasks from earlier batches that must have finished before the next
	// ContinueStep. They are the same tasks handed out earlier, not new work.
	JoinTasks []StepTask
}

// Done reports whether b is the empty batch that ends a step.
func (b StepBatch) Done() bool {
	return len(b.Tasks) == 0 && len(b.JoinTasks) == 0
}

const (
	pullTaskPending int32 = iota
	pullTaskRunning
	pullTaskDone
)

type pullTask struct {
	fn, ctx  uint64
	deferred bool
	state    atomic.Int32
}

type pullStepState struct {
	mu     sync.Mutex
	active bool
	gen    uint32
	tasks  []*pullTask
	// required holds the tasks that must be done before the next ContinueStep.
	required []int32
}

var pullSteps [MaxWorlds]pullStepState

// rawStepTask is a backend-neutral copy of one b3Task.
type rawStepTask struct {
	fn, ctx  uint64
	taskType int32
	deferred bool
}

// installBatch records a batch returned by Box3D and builds the public StepBatch. st.mu is held.
func (st *pullStepState) installBatch(world0 uint16, tasks, joins []rawStepTask) StepBatch {
	st.required = st.required[:0]
	var batch StepBatch
	if len(tasks) > 0 {
		batch.Tasks = make([]StepTask, 0, len(tasks))
	}
	for _, rt := range tasks {
		idx := int32(len(st.tasks))
		pt := &pullTask{fn: rt.fn, ctx: rt.ctx, deferred: rt.deferred}
		st.tasks = append(st.tasks, pt)
		if !rt.deferred {
			st.required = append(st.required, idx)
		}
		batch.Tasks = append(batch.Tasks, StepTask{Type: TaskType(rt.taskType), Deferred: rt.deferred, world0: world0, gen: st.gen, index: idx})
	}
	if len(joins) > 0 {
		batch.JoinTasks = make([]StepTask, 0, len(joins))
	}
	for _, rt := range joins {
		idx := int32(-1)
		for i := len(st.tasks) - 1; i >= 0; i-- {
			if st.tasks[i].fn == rt.fn && st.tasks[i].ctx == rt.ctx {
				idx = int32(i)
				break
			}
		}
		if idx < 0 {
			// Not handed out before: treat it as a task that still has to run.
			idx = int32(len(st.tasks))
			st.tasks = append(st.tasks, &pullTask{fn: rt.fn, ctx: rt.ctx, deferred: true})
		}
		st.required = append(st.required, idx)
		batch.JoinTasks = append(batch.JoinTasks, StepTask{Type: TaskType(rt.taskType), Deferred: true, world0: world0, gen: st.gen, index: idx})
	}
	return batch
}

// finish ends the pull-model step. st.mu is held.
func (st *pullStepState) finish(world0 uint16) {
	st.active = false
	st.tasks = nil
	st.required = st.required[:0]
	endWorldStep(world0)
}

// BeginStep starts a simulation step without blocking for its parallel work
// (b3World_BeginStep). Instead of running tasks itself as World.Step does, it returns the first
// batch of tasks for the caller to run; call World.ContinueStep after each batch until it returns
// an empty batch (StepBatch.Done). WorldDef.WorkerCount still sets the largest batch
// (WorkerCount + 2 tasks); EnqueueTask and FinishTask are not used.
//
// The world stays locked from BeginStep until the step completes: reads and writes of the world
// return ErrWorldLocked, including World.Destroy, so a step that is begun must be finished. The
// rules are Box3D's: run every task exactly once, and call ContinueStep only when no task of the
// current batch is still running, apart from a Deferred one that has not been listed in
// JoinTasks yet. Solver tasks wait on each other, so a solver task that has started must not be
// suspended indefinitely; running all tasks one after another on a single goroutine is fine.
func (w World) BeginStep(dt float32, substeps int) (StepBatch, error) {
	if !isWorldLive(w) {
		return StepBatch{}, ErrInvalidWorld
	}
	w0 := w.index1 - 1
	if err := validateStep(dt, substeps); err != nil {
		return StepBatch{}, err
	}
	st := &pullSteps[w0]
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.active || isWorldStepBlocked(w0) {
		return StepBatch{}, ErrWorldLocked
	}
	beginWorldStep(w0)
	tasks, joins, err := backendWorldBeginStep(w.Store(), dt, substeps)
	if err != nil {
		endWorldStep(w0)
		return StepBatch{}, err
	}
	st.active = true
	st.gen++
	st.tasks = st.tasks[:0]
	batch := st.installBatch(w0, tasks, joins)
	if batch.Done() {
		st.finish(w0)
	}
	return batch, nil
}

// ContinueStep runs the serial work between two phases of a step started with World.BeginStep and
// returns the next batch of tasks (b3World_ContinueStep). An empty batch means the step is
// complete and the world is unlocked again.
//
// It returns ErrInvalidStep if no BeginStep is in progress, and ErrStepTasksPending if a task of
// the current batch that must be finished has not completed Run; in both cases the step is left
// as it was.
func (w World) ContinueStep() (StepBatch, error) {
	if !isWorldLive(w) {
		return StepBatch{}, ErrInvalidWorld
	}
	w0 := w.index1 - 1
	st := &pullSteps[w0]
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.active {
		return StepBatch{}, ErrInvalidStep
	}
	for _, idx := range st.required {
		if st.tasks[idx].state.Load() != pullTaskDone {
			return StepBatch{}, ErrStepTasksPending
		}
	}
	tasks, joins, err := backendWorldContinueStep(w.Store())
	if err != nil {
		return StepBatch{}, err
	}
	batch := st.installBatch(w0, tasks, joins)
	if batch.Done() {
		st.finish(w0)
	}
	return batch, nil
}

// Run executes t on the calling goroutine and returns when it is finished. Callbacks registered
// on the world (pre-solve, custom filter, friction, restitution) are invoked from inside Run. A
// task runs at most once: Run returns ErrInvalidStep if t already ran or is running, or if its
// step is over.
func (t StepTask) Run() error {
	if int(t.world0) >= MaxWorlds {
		return ErrInvalidStep
	}
	st := &pullSteps[t.world0]
	st.mu.Lock()
	if !st.active || st.gen != t.gen || t.index < 0 || int(t.index) >= len(st.tasks) {
		st.mu.Unlock()
		return ErrInvalidStep
	}
	pt := st.tasks[t.index]
	st.mu.Unlock()
	if !pt.state.CompareAndSwap(pullTaskPending, pullTaskRunning) {
		return ErrInvalidStep
	}
	backendRunTask(pt.fn, pt.ctx)
	pt.state.Store(pullTaskDone)
	return nil
}

// ---------------------------------------------------------------------------
// Body
// ---------------------------------------------------------------------------

// SafetyFactor returns b's continuous collision safety factor (b3Body_GetSafetyFactor).
func (b Body) SafetyFactor() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	return backendBodyGetSafetyFactor(b.packed())
}

// SetSafetyFactor sets b's continuous collision safety factor (b3Body_SetSafetyFactor). A body
// that could tunnel after moving N meters is treated as fast, and gets continuous collision,
// once it moves more than safetyFactor * N in a step. Smaller is safer but can cause hitching;
// Box3D recommends [0.01, 0.5] and defaults to 0.5. It must be finite and in [0, 1e6].
func (b Body) SetSafetyFactor(safetyFactor float32) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	if err := validateSafetyFactor(safetyFactor); err != nil {
		return err
	}
	return backendBodySetSafetyFactor(b.packed(), safetyFactor)
}

// AllowFastRotation lets b bypass the rotation speed clamp Box3D applies to improve continuous
// collision (b3Body_AllowFastRotation). Use it for bodies that only spin fast about an axis of
// symmetry, such as wheels.
func (b Body) AllowFastRotation(flag bool) error {
	if !b.checkWorldLive() {
		return ErrInvalidBody
	}
	if isWorldMutationLocked(b.world0) {
		return ErrWorldLocked
	}
	return backendBodyAllowFastRotation(b.packed(), flag)
}

// IsFastRotationAllowed reports whether b bypasses the rotation speed clamp
// (b3Body_IsFastRotationAllowed).
func (b Body) IsFastRotationAllowed() (bool, error) {
	if !b.checkWorldLive() {
		return false, ErrInvalidBody
	}
	return backendBodyIsFastRotationAllowed(b.packed())
}

// MinExtent returns the smallest distance from the surface of any of b's shapes to that shape's
// centroid (b3Body_GetMinExtent).
func (b Body) MinExtent() (float32, error) {
	if !b.checkWorldLive() {
		return 0, ErrInvalidBody
	}
	return backendBodyGetMinExtent(b.packed())
}

// MaxExtent returns the per-axis maximum distance, in body-local axes, from b's center of mass to
// any point on its shapes (b3Body_GetMaxExtent).
func (b Body) MaxExtent() (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	return backendBodyGetMaxExtent(b.packed())
}

// MaxExtentOrigin returns a conservative per-axis maximum distance, in body-local axes, from b's
// origin to any point on its shapes (b3Body_GetMaxExtentOrigin).
func (b Body) MaxExtentOrigin() (Vec3, error) {
	if !b.checkWorldLive() {
		return Vec3{}, ErrInvalidBody
	}
	return backendBodyGetMaxExtentOrigin(b.packed())
}

// ---------------------------------------------------------------------------
// Shape
// ---------------------------------------------------------------------------

// MaxShapeNameLength is the longest shape name, in bytes, that SetName and ShapeDef.Name keep;
// longer names are truncated.
const MaxShapeNameLength = 63

// SetName sets s's debug name, truncated to MaxShapeNameLength bytes (b3Shape_SetName).
func (s Shape) SetName(name string) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return ErrWorldLocked
	}
	return backendShapeSetName(s.packed(), truncateShapeName(name))
}

// Name returns s's debug name, or "" if it has none (b3Shape_GetName).
func (s Shape) Name() (string, error) {
	if !s.checkWorldLive() {
		return "", ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return "", ErrWorldLocked
	}
	return backendShapeGetName(s.packed())
}

// ApplyBuoyancy applies Archimedes buoyancy and water drag to s's body for the part of s that
// lies below a water plane (b3Shape_ApplyBuoyancy). Call it once per step for each shape that
// should float.
//
// waterNormal points up out of the water and is normalized for you; waterPosition is any world
// point on the surface. density is the fluid density (about 1000 kg/m^3 for water; lower it to
// make the shape behave as porous). waterVelocity is the current, and linearDrag and angularDrag
// are drag coefficients in 1/s, clamped internally for stability.
//
// Only sphere, capsule, and hull shapes are supported; other shape types return
// ErrShapeTypeMismatch. Nothing is applied when the body is not an enabled DynamicBody, when it
// is asleep and wake is false, when the shape is entirely above the surface, or before the
// world's first step with a non-zero time step.
func (s Shape) ApplyBuoyancy(waterNormal Vec3, waterPosition Pos, density float32, waterVelocity Vec3, linearDrag, angularDrag float32, wake bool) error {
	if !s.checkWorldLive() {
		return ErrInvalidShape
	}
	if isWorldStepLocked(s.world0) {
		return ErrWorldLocked
	}
	if err := validateApplyBuoyancy(waterNormal, waterPosition, density, waterVelocity, linearDrag, angularDrag); err != nil {
		return err
	}
	return backendShapeApplyBuoyancy(s.packed(), waterNormal, waterPosition, density, waterVelocity, linearDrag, angularDrag, wake)
}

func truncateShapeName(name string) string {
	if len(name) > MaxShapeNameLength {
		return name[:MaxShapeNameLength]
	}
	return name
}

// applyShapeDefName gives a freshly created shape the name from its definition.
func applyShapeDefName(packed uint64, name string) {
	if name != "" {
		_ = backendShapeSetName(packed, truncateShapeName(name))
	}
}

func validateSafetyFactor(safetyFactor float32) error {
	if !isFinite32(safetyFactor) {
		return ErrNonFinite
	}
	if safetyFactor < 0 || safetyFactor > maxSafeDamping {
		return ErrInvalidConfig
	}
	return nil
}

func validateApplyBuoyancy(waterNormal Vec3, waterPosition Pos, density float32, waterVelocity Vec3, linearDrag, angularDrag float32) error {
	if !isFiniteVec3(waterNormal) || !isFinitePos(waterPosition) || !isFinite32(density) ||
		!isFiniteVec3(waterVelocity) || !isFinite32(linearDrag) || !isFinite32(angularDrag) {
		return ErrNonFinite
	}
	if err := isBoundedPos(waterPosition); err != nil {
		return err
	}
	lenSq := float64(waterNormal.X)*float64(waterNormal.X) + float64(waterNormal.Y)*float64(waterNormal.Y) + float64(waterNormal.Z)*float64(waterNormal.Z)
	if lenSq < 1.0e-12 || lenSq > 1.0e12 {
		return ErrInvalidConfig
	}
	maxSpeed := maxSafeLinearSpeed * currentLengthUnits()
	if math.Abs(float64(waterVelocity.X)) > maxSpeed ||
		math.Abs(float64(waterVelocity.Y)) > maxSpeed ||
		math.Abs(float64(waterVelocity.Z)) > maxSpeed {
		return ErrInvalidConfig
	}
	if density < 0 || density > 1.0e9 || linearDrag < 0 || linearDrag > maxSafeDamping ||
		angularDrag < 0 || angularDrag > maxSafeDamping {
		return ErrInvalidConfig
	}
	return nil
}

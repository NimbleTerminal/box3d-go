package box3d

import "errors"

var (
	// ErrInvalidWorld indicates a zero, forged, or already-destroyed World handle.
	ErrInvalidWorld = errors.New("box3d: invalid or destroyed world handle")

	// ErrInvalidBody indicates a zero, forged, destroyed, or cross-world Body handle.
	ErrInvalidBody = errors.New("box3d: invalid or destroyed body handle")

	// ErrInvalidShape indicates a zero, forged, or already-destroyed Shape handle.
	ErrInvalidShape = errors.New("box3d: invalid or destroyed shape handle")

	// ErrInvalidContact indicates a zero, forged, or already-destroyed Contact handle.
	ErrInvalidContact = errors.New("box3d: invalid or destroyed contact handle")

	// ErrInvalidHull indicates a zero, forged, or already-destroyed Hull handle.
	ErrInvalidHull = errors.New("box3d: invalid or destroyed hull handle")

	// ErrInvalidMesh indicates a zero, forged, or already-destroyed Mesh handle.
	ErrInvalidMesh = errors.New("box3d: invalid or destroyed mesh handle")

	// ErrInvalidHeightField indicates a zero, forged, or already-destroyed HeightField handle.
	ErrInvalidHeightField = errors.New("box3d: invalid or destroyed height field handle")

	// ErrInvalidCompound indicates a zero, forged, or already-destroyed Compound handle.
	ErrInvalidCompound = errors.New("box3d: invalid or destroyed compound handle")

	// ErrInvalidJoint indicates a zero, forged, destroyed, or cross-world Joint handle.
	ErrInvalidJoint = errors.New("box3d: invalid or destroyed joint handle")

	// ErrInvalidDynamicTree indicates a nil, uninitialized, or already-destroyed DynamicTree, or an invalid proxy ID.
	ErrInvalidDynamicTree = errors.New("box3d: invalid dynamic tree or proxy id")

	// ErrInvalidRecording indicates a nil or already-destroyed Recording.
	ErrInvalidRecording = errors.New("box3d: invalid or destroyed recording")

	// ErrInvalidRecPlayer indicates a nil or already-destroyed RecPlayer.
	ErrInvalidRecPlayer = errors.New("box3d: invalid or destroyed recording player")

	// ErrWorldLocked indicates a world mutation or unlocked-only call was attempted while World.Step or a callback was active.
	ErrWorldLocked = errors.New("box3d: world is locked during simulation step or callback")

	// ErrShapeTypeMismatch indicates a type-specific Shape operation was called on a different ShapeType.
	ErrShapeTypeMismatch = errors.New("box3d: operation not valid for this shape type")

	// ErrJointTypeMismatch indicates a type-specific Joint operation was called on a different JointType.
	ErrJointTypeMismatch = errors.New("box3d: operation not valid for this joint type")

	// ErrStaticBodyRequired indicates a static-only shape (Mesh or HeightField) was
	// attached to a Dynamic or Kinematic body.
	ErrStaticBodyRequired = errors.New("box3d: shape requires a static body")

	// ErrNonFinite indicates a NaN or ±Inf floating-point input.
	ErrNonFinite = errors.New("box3d: non-finite (NaN or Inf) input")

	// ErrInvalidRotation indicates a quaternion that is non-finite or not unit length.
	ErrInvalidRotation = errors.New("box3d: quaternion must be normalized to unit length")

	// ErrUninitializedDef indicates a WorldDef, BodyDef, or ShapeDef was not
	// created via DefaultWorldDef, DefaultBodyDef, or DefaultShapeDef.
	ErrUninitializedDef = errors.New("box3d: definition must be initialized with Default*Def()")

	// ErrInvalidConfig indicates out-of-range tuning or definition parameters.
	ErrInvalidConfig = errors.New("box3d: invalid definition parameter")

	// ErrInvalidStep indicates an invalid timestep or substep count passed to World.Step.
	ErrInvalidStep = errors.New("box3d: invalid step parameters")

	// ErrStepTasksPending indicates World.ContinueStep was called before every task that must be
	// finished in the current batch had completed StepTask.Run.
	ErrStepTasksPending = errors.New("box3d: step tasks of the current batch are still pending")

	// ErrInvalidGeometry indicates non-positive, out-of-bounds, or mass-overflowing shape geometry.
	ErrInvalidGeometry = errors.New("box3d: invalid shape geometry")

	// ErrBufferTooSmall indicates the destination slice passed to a batched read is shorter than the input slice.
	ErrBufferTooSmall = errors.New("box3d: output slice length is smaller than input slice length")

	// ErrWorldLimitReached indicates Box3D's simultaneous live world limit (128) is exhausted.
	ErrWorldLimitReached = errors.New("box3d: maximum simultaneous world count reached")
)

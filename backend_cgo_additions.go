//go:build cgo && !js

package box3d

import "nimbleterminal.dev/box3d-go/internal/box3dc"

func backendGetMaxManifoldPoints() int { return box3dc.GetMaxManifoldPoints() }
func backendIsAVX2Available() bool     { return box3dc.IsAVX2Available() }

func backendWorldSetRestitutionIterations(wid uint32, iterations int) error {
	if !box3dc.WorldSetRestitutionIterations(wid, int32(iterations)) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetRestitutionIterations(wid uint32) (int, error) {
	v, ok := box3dc.WorldGetRestitutionIterations(wid)
	if !ok {
		return 0, ErrInvalidWorld
	}
	return int(v), nil
}

func backendWorldEnableRestitutionPropagation(wid uint32, flag bool) error {
	if !box3dc.WorldEnableRestitutionPropagation(wid, flag) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldIsRestitutionPropagationEnabled(wid uint32) (bool, error) {
	v, ok := box3dc.WorldIsRestitutionPropagationEnabled(wid)
	if !ok {
		return false, ErrInvalidWorld
	}
	return v, nil
}

func backendWorldSetIsotropicInertiaTolerance(wid uint32, tolerance float32) error {
	if !box3dc.WorldSetIsotropicInertiaTolerance(wid, tolerance) {
		return ErrInvalidWorld
	}
	return nil
}

func backendWorldGetIsotropicInertiaTolerance(wid uint32) (float32, error) {
	v, ok := box3dc.WorldGetIsotropicInertiaTolerance(wid)
	if !ok {
		return 0, ErrInvalidWorld
	}
	return v, nil
}

func backendWorldEnableSSE2Fallback(wid uint32, flag bool) error {
	if !box3dc.WorldEnableSSE2Fallback(wid, flag) {
		return ErrInvalidWorld
	}
	return nil
}

func stepStatusError(status int32) error {
	switch status {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusInvalidID:
		return ErrInvalidWorld
	default:
		return ErrInvalidStep
	}
}

func splitStepTasks(buf *[box3dc.MaxStepTasks]box3dc.StepTask, count, joinCount int) (tasks, joins []rawStepTask) {
	conv := func(src []box3dc.StepTask) []rawStepTask {
		if len(src) == 0 {
			return nil
		}
		out := make([]rawStepTask, len(src))
		for i, t := range src {
			out[i] = rawStepTask{fn: t.Fn, ctx: t.Context, taskType: t.Type, deferred: t.Deferred != 0}
		}
		return out
	}
	return conv(buf[:count]), conv(buf[count : count+joinCount])
}

func backendWorldBeginStep(wid uint32, dt float32, substeps int) (tasks, joins []rawStepTask, err error) {
	var buf [box3dc.MaxStepTasks]box3dc.StepTask
	status, count, joinCount := box3dc.WorldBeginStep(wid, dt, int32(substeps), &buf)
	if err := stepStatusError(status); err != nil {
		return nil, nil, err
	}
	tasks, joins = splitStepTasks(&buf, count, joinCount)
	return tasks, joins, nil
}

func backendWorldContinueStep(wid uint32) (tasks, joins []rawStepTask, err error) {
	var buf [box3dc.MaxStepTasks]box3dc.StepTask
	status, count, joinCount := box3dc.WorldContinueStep(wid, &buf)
	if err := stepStatusError(status); err != nil {
		return nil, nil, err
	}
	tasks, joins = splitStepTasks(&buf, count, joinCount)
	return tasks, joins, nil
}

func backendBodySetSafetyFactor(packed uint64, safetyFactor float32) error {
	if !box3dc.BodySetSafetyFactor(packed, safetyFactor) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyGetSafetyFactor(packed uint64) (float32, error) {
	v, ok := box3dc.BodyGetSafetyFactor(packed)
	if !ok {
		return 0, ErrInvalidBody
	}
	return v, nil
}

func backendBodyAllowFastRotation(packed uint64, flag bool) error {
	if !box3dc.BodyAllowFastRotation(packed, flag) {
		return ErrInvalidBody
	}
	return nil
}

func backendBodyIsFastRotationAllowed(packed uint64) (bool, error) {
	v, ok := box3dc.BodyIsFastRotationAllowed(packed)
	if !ok {
		return false, ErrInvalidBody
	}
	return v, nil
}

func backendBodyGetMinExtent(packed uint64) (float32, error) {
	v, ok := box3dc.BodyGetMinExtent(packed)
	if !ok {
		return 0, ErrInvalidBody
	}
	return v, nil
}

func backendBodyGetMaxExtent(packed uint64) (Vec3, error) {
	v, ok := box3dc.BodyGetMaxExtent(packed)
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, nil
}

func backendBodyGetMaxExtentOrigin(packed uint64) (Vec3, error) {
	v, ok := box3dc.BodyGetMaxExtentOrigin(packed)
	if !ok {
		return Vec3{}, ErrInvalidBody
	}
	return Vec3{X: v.X, Y: v.Y, Z: v.Z}, nil
}

func backendShapeSetName(packed uint64, name string) error {
	if !box3dc.ShapeSetName(packed, name) {
		return ErrInvalidShape
	}
	return nil
}

func backendShapeGetName(packed uint64) (string, error) {
	s, ok := box3dc.ShapeGetName(packed)
	if !ok {
		return "", ErrInvalidShape
	}
	return s, nil
}

func backendShapeApplyBuoyancy(packed uint64, waterNormal Vec3, waterPosition Pos, density float32, waterVelocity Vec3, linearDrag, angularDrag float32, wake bool) error {
	switch box3dc.ShapeApplyBuoyancy(packed,
		waterNormal.X, waterNormal.Y, waterNormal.Z,
		waterPosition.X, waterPosition.Y, waterPosition.Z,
		density,
		waterVelocity.X, waterVelocity.Y, waterVelocity.Z,
		linearDrag, angularDrag, wake) {
	case box3dc.StatusOK:
		return nil
	case box3dc.StatusTypeMismatch:
		return ErrShapeTypeMismatch
	case box3dc.StatusInvalidConfig:
		return ErrInvalidConfig
	default:
		return ErrInvalidShape
	}
}

// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

#include "bridge.h"

#include <math.h>
#include <stdlib.h>
#include <string.h>

static int32_t jnt_fill_base_def(uint32_t packedWorldId, const box3d_joint_base_def* in, b3WorldId* outWid, b3JointDef* ioBase) {
	if (in == NULL || outWid == NULL || ioBase == NULL) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	b3BodyId bA = b3LoadBodyId(in->packedBodyA);
	b3BodyId bB = b3LoadBodyId(in->packedBodyB);
	if (!b3Body_IsValid(bA) || !b3Body_IsValid(bB)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	uint16_t w0 = (uint16_t)(wid.index1 - 1u);
	if (bA.world0 != w0 || bB.world0 != w0) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (bA.index1 == bB.index1) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}

	ioBase->bodyIdA = bA;
	ioBase->bodyIdB = bB;
	ioBase->localFrameA.p = (b3Vec3){ in->frameAPX, in->frameAPY, in->frameAPZ };
	ioBase->localFrameA.q = (b3Quat){ { in->frameAQX, in->frameAQY, in->frameAQZ }, in->frameAQW };
	ioBase->localFrameB.p = (b3Vec3){ in->frameBPX, in->frameBPY, in->frameBPZ };
	ioBase->localFrameB.q = (b3Quat){ { in->frameBQX, in->frameBQY, in->frameBQZ }, in->frameBQW };
	ioBase->forceThreshold = in->forceThreshold;
	ioBase->torqueThreshold = in->torqueThreshold;
	ioBase->constraintHertz = in->constraintHertz;
	ioBase->constraintDampingRatio = in->constraintDampingRatio;
	ioBase->drawScale = in->drawScale;
	ioBase->collideConnected = (in->collideConnected != 0);

	*outWid = wid;
	return BOX3D_STATUS_OK;
}

static int32_t jnt_check(uint64_t packedJointId, int32_t expectedType, b3JointId* outJid) {
	b3JointId jid = b3LoadJointId(packedJointId);
	if (!b3Joint_IsValid(jid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (expectedType >= 0 && (int32_t)b3Joint_GetType(jid) != expectedType) {
		return BOX3D_STATUS_TYPE_MISMATCH;
	}
	*outJid = jid;
	return BOX3D_STATUS_OK;
}

// Largest speed change a seeded (warm-start) joint impulse may cause on a dynamic body. Seeds are
// applied verbatim on the next step, so an oversized one would overflow float32 velocity math.
#define JNT_MAX_SEED_LINEAR_DV 1.0e6
#define JNT_MAX_SEED_ANGULAR_DV 1.0e9

static bool jnt_is_unit_vec3(float x, float y, float z) {
	b3Vec3 v = { x, y, z };
	return b3IsValidVec3(v) && b3IsNormalized(v);
}

static bool jnt_is_nonneg(float v) {
	return b3IsValidFloat(v) && v >= 0.0f;
}

// Checks that applying absImpulse to bid at localAnchor (plus extraArm of slack on the lever arm)
// keeps its linear and angular velocity change within the seed limits.
static bool jnt_is_safe_seed_impulse(b3BodyId bid, b3Vec3 localAnchor, double extraArm, double absImpulse) {
	if (!isfinite(absImpulse) || !isfinite(extraArm)) {
		return false;
	}
	if (absImpulse == 0.0 || b3Body_GetType(bid) != b3_dynamicBody) {
		return true;
	}
	double mass = (double)b3Body_GetMass(bid);
	if (mass > 0.0 && absImpulse > JNT_MAX_SEED_LINEAR_DV * (double)b3GetLengthUnitsPerMeter() * mass) {
		return false;
	}
	b3Matrix3 invI = b3Body_GetWorldInverseRotationalInertia(bid);
	const float m[9] = { invI.cx.x, invI.cx.y, invI.cx.z, invI.cy.x, invI.cy.y, invI.cy.z, invI.cz.x, invI.cz.y, invI.cz.z };
	double maxInvI = 0.0;
	for (int i = 0; i < 9; ++i) {
		double a = fabs((double)m[i]);
		if (!(a <= maxInvI)) maxInvI = a;
	}
	b3Vec3 c = b3Body_GetLocalCenter(bid);
	double dx = (double)localAnchor.x - (double)c.x;
	double dy = (double)localAnchor.y - (double)c.y;
	double dz = (double)localAnchor.z - (double)c.z;
	double arm = sqrt(dx * dx + dy * dy + dz * dz) + extraArm;
	double dw = 3.0 * maxInvI * arm * absImpulse;
	return isfinite(dw) && dw <= JNT_MAX_SEED_ANGULAR_DV;
}

static double jnt_world_anchor_distance(b3BodyId bA, b3Vec3 localA, b3BodyId bB, b3Vec3 localB) {
	b3Pos pA = b3Body_GetWorldPoint(bA, localA);
	b3Pos pB = b3Body_GetWorldPoint(bB, localB);
	double dx = (double)pB.x - (double)pA.x;
	double dy = (double)pB.y - (double)pA.y;
	double dz = (double)pB.z - (double)pA.z;
	return sqrt(dx * dx + dy * dy + dz * dz);
}

int32_t box3d_create_parallel_joint(uint32_t packedWorldId, const box3d_parallel_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3ParallelJointDef d = b3DefaultParallelJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.hertz = def->hertz;
	d.dampingRatio = def->dampingRatio;
	d.maxTorque = def->maxTorque;

	b3JointId jid = b3CreateParallelJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_distance_joint(uint32_t packedWorldId, const box3d_distance_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3DistanceJointDef d = b3DefaultDistanceJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.length = def->length;
	d.enableSpring = (def->enableSpring != 0);
	d.lowerSpringForce = def->lowerSpringForce;
	d.upperSpringForce = def->upperSpringForce;
	d.hertz = def->hertz;
	d.dampingRatio = def->dampingRatio;
	d.enableLimit = (def->enableLimit != 0);
	d.minLength = def->minLength;
	d.maxLength = def->maxLength;
	d.enableMotor = (def->enableMotor != 0);
	d.maxMotorForce = def->maxMotorForce;
	d.motorSpeed = def->motorSpeed;

	b3JointId jid = b3CreateDistanceJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_filter_joint(uint32_t packedWorldId, const box3d_joint_base_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3FilterJointDef d = b3DefaultFilterJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, def, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	b3JointId jid = b3CreateFilterJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_motor_joint(uint32_t packedWorldId, const box3d_motor_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3MotorJointDef d = b3DefaultMotorJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.linearVelocity = (b3Vec3){ def->linVelX, def->linVelY, def->linVelZ };
	d.maxVelocityForce = def->maxVelocityForce;
	d.angularVelocity = (b3Vec3){ def->angVelX, def->angVelY, def->angVelZ };
	d.maxVelocityTorque = def->maxVelocityTorque;
	d.linearHertz = def->linearHertz;
	d.linearDampingRatio = def->linearDampingRatio;
	d.maxSpringForce = def->maxSpringForce;
	d.angularHertz = def->angularHertz;
	d.angularDampingRatio = def->angularDampingRatio;
	d.maxSpringTorque = def->maxSpringTorque;

	b3JointId jid = b3CreateMotorJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_prismatic_joint(uint32_t packedWorldId, const box3d_prismatic_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3PrismaticJointDef d = b3DefaultPrismaticJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.enableSpring = (def->enableSpring != 0);
	d.hertz = def->hertz;
	d.dampingRatio = def->dampingRatio;
	d.targetTranslation = def->targetTranslation;
	d.enableLimit = (def->enableLimit != 0);
	d.lowerTranslation = def->lowerTranslation;
	d.upperTranslation = def->upperTranslation;
	d.enableMotor = (def->enableMotor != 0);
	d.maxMotorForce = def->maxMotorForce;
	d.motorSpeed = def->motorSpeed;

	b3JointId jid = b3CreatePrismaticJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_revolute_joint(uint32_t packedWorldId, const box3d_revolute_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3RevoluteJointDef d = b3DefaultRevoluteJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.targetAngle = def->targetAngle;
	d.enableSpring = (def->enableSpring != 0);
	d.hertz = def->hertz;
	d.dampingRatio = def->dampingRatio;
	d.enableLimit = (def->enableLimit != 0);
	d.lowerAngle = def->lowerAngle;
	d.upperAngle = def->upperAngle;
	d.enableMotor = (def->enableMotor != 0);
	d.maxMotorTorque = def->maxMotorTorque;
	d.motorSpeed = def->motorSpeed;
	d.maxSpringTorque = def->maxSpringTorque;
	if (!jnt_is_nonneg(d.maxSpringTorque)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}

	b3JointId jid = b3CreateRevoluteJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_spherical_joint(uint32_t packedWorldId, const box3d_spherical_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3SphericalJointDef d = b3DefaultSphericalJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.enableSpring = (def->enableSpring != 0);
	d.hertz = def->hertz;
	d.dampingRatio = def->dampingRatio;
	d.targetRotation = (b3Quat){ { def->targetRotX, def->targetRotY, def->targetRotZ }, def->targetRotW };
	d.enableConeLimit = (def->enableConeLimit != 0);
	d.coneAngle = def->coneAngle;
	d.enableTwistLimit = (def->enableTwistLimit != 0);
	d.lowerTwistAngle = def->lowerTwistAngle;
	d.upperTwistAngle = def->upperTwistAngle;
	d.enableMotor = (def->enableMotor != 0);
	d.maxMotorTorque = def->maxMotorTorque;
	d.motorVelocity = (b3Vec3){ def->motorVelX, def->motorVelY, def->motorVelZ };

	b3JointId jid = b3CreateSphericalJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_weld_joint(uint32_t packedWorldId, const box3d_weld_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3WeldJointDef d = b3DefaultWeldJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.linearHertz = def->linearHertz;
	d.angularHertz = def->angularHertz;
	d.linearDampingRatio = def->linearDampingRatio;
	d.angularDampingRatio = def->angularDampingRatio;

	b3JointId jid = b3CreateWeldJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_wheel_joint(uint32_t packedWorldId, const box3d_wheel_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3WheelJointDef d = b3DefaultWheelJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.enableSuspensionSpring = (def->enableSuspensionSpring != 0);
	d.suspensionHertz = def->suspensionHertz;
	d.suspensionDampingRatio = def->suspensionDampingRatio;
	d.enableSuspensionLimit = (def->enableSuspensionLimit != 0);
	d.lowerSuspensionLimit = def->lowerSuspensionLimit;
	d.upperSuspensionLimit = def->upperSuspensionLimit;
	d.enableSpinMotor = (def->enableSpinMotor != 0);
	d.maxSpinTorque = def->maxSpinTorque;
	d.spinSpeed = def->spinSpeed;
	d.enableSteering = (def->enableSteering != 0);
	d.steeringHertz = def->steeringHertz;
	d.steeringDampingRatio = def->steeringDampingRatio;
	d.targetSteeringAngle = def->targetSteeringAngle;
	d.maxSteeringTorque = def->maxSteeringTorque;
	d.enableSteeringLimit = (def->enableSteeringLimit != 0);
	d.lowerSteeringLimit = def->lowerSteeringLimit;
	d.upperSteeringLimit = def->upperSteeringLimit;

	b3JointId jid = b3CreateWheelJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_motion_lock_joint(uint32_t packedWorldId, const box3d_motion_lock_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3MotionLockJointDef d = b3DefaultMotionLockJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.lockLinearX = (def->lockLinearX != 0);
	d.lockLinearY = (def->lockLinearY != 0);
	d.lockLinearZ = (def->lockLinearZ != 0);
	d.lockAngularXY = (def->lockAngularXY != 0);

	b3JointId jid = b3CreateMotionLockJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_mover_joint(uint32_t packedWorldId, const box3d_mover_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3MoverJointDef d = b3DefaultMoverJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.linearVelocity = (b3Vec3){ def->linVelX, def->linVelY, def->linVelZ };
	d.maxForce = def->maxForce;
	if (!b3IsValidVec3(d.linearVelocity) || !jnt_is_nonneg(d.maxForce)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}

	b3JointId jid = b3CreateMoverJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_pogo_joint(uint32_t packedWorldId, const box3d_pogo_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3PogoJointDef d = b3DefaultPogoJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.normal = (b3Vec3){ def->normalX, def->normalY, def->normalZ };
	d.hertz = def->hertz;
	d.dampingRatio = def->dampingRatio;
	d.restLength = def->restLength;
	d.maxTensionForce = def->maxTensionForce;
	d.maxCompressionForce = def->maxCompressionForce;
	d.impulse = def->impulse;
	d.velocity = def->velocity;
	if (!jnt_is_unit_vec3(d.normal.x, d.normal.y, d.normal.z) ||
	    !jnt_is_nonneg(d.hertz) || !jnt_is_nonneg(d.dampingRatio) || !jnt_is_nonneg(d.restLength) ||
	    !jnt_is_nonneg(d.maxTensionForce) || !jnt_is_nonneg(d.maxCompressionForce) ||
	    !b3IsValidFloat(d.impulse) || !b3IsValidFloat(d.velocity)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	double absImpulse = fabs((double)d.impulse);
	if (!jnt_is_safe_seed_impulse(d.base.bodyIdA, d.base.localFrameA.p, 0.0, absImpulse) ||
	    !jnt_is_safe_seed_impulse(d.base.bodyIdB, d.base.localFrameB.p, 0.0, absImpulse)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}

	b3JointId jid = b3CreatePogoJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_tire_joint(uint32_t packedWorldId, const box3d_tire_joint_def* def, uint64_t* outPackedJointId) {
	if (def == NULL || outPackedJointId == NULL) return BOX3D_STATUS_INVALID_CONFIG;
	b3TireJointDef d = b3DefaultTireJointDef();
	b3WorldId wid;
	int32_t st = jnt_fill_base_def(packedWorldId, &def->base, &wid, &d.base);
	if (st != BOX3D_STATUS_OK) return st;

	d.normal = (b3Vec3){ def->normalX, def->normalY, def->normalZ };
	d.radius = def->radius;
	d.halfWidth = def->halfWidth;
	d.maxSuspensionLength = def->maxSuspensionLength;
	d.restLength = def->restLength;
	d.suspensionHertz = def->suspensionHertz;
	d.suspensionDampingRatio = def->suspensionDampingRatio;
	d.bumpDampingRatio = def->bumpDampingRatio;
	d.maxSuspensionForce = def->maxSuspensionForce;
	d.bumpStopHertz = def->bumpStopHertz;
	d.bumpStopDampingRatio = def->bumpStopDampingRatio;
	d.lateralFriction = def->lateralFriction;
	d.rollingFriction = def->rollingFriction;
	d.rollingResistance = def->rollingResistance;
	d.brakeForce = def->brakeForce;
	d.tireForceHeight = def->tireForceHeight;
	d.suspensionImpulse = def->suspensionImpulse;
	d.stopImpulse = def->stopImpulse;
	d.lateralImpulse = def->lateralImpulse;
	d.rollingImpulse = def->rollingImpulse;
	if (!jnt_is_unit_vec3(d.normal.x, d.normal.y, d.normal.z) ||
	    !jnt_is_nonneg(d.radius) || !jnt_is_nonneg(d.halfWidth) || d.halfWidth > d.radius ||
	    !jnt_is_nonneg(d.maxSuspensionLength) || !jnt_is_nonneg(d.restLength) ||
	    !jnt_is_nonneg(d.suspensionHertz) || !jnt_is_nonneg(d.suspensionDampingRatio) ||
	    !jnt_is_nonneg(d.bumpDampingRatio) || !jnt_is_nonneg(d.maxSuspensionForce) ||
	    !jnt_is_nonneg(d.bumpStopHertz) || !jnt_is_nonneg(d.bumpStopDampingRatio) ||
	    !jnt_is_nonneg(d.lateralFriction) || !jnt_is_nonneg(d.rollingFriction) ||
	    !jnt_is_nonneg(d.rollingResistance) || !jnt_is_nonneg(d.brakeForce) ||
	    !b3IsValidFloat(d.tireForceHeight) || !b3IsValidFloat(d.suspensionImpulse) ||
	    !b3IsValidFloat(d.stopImpulse) || !b3IsValidFloat(d.lateralImpulse) || !b3IsValidFloat(d.rollingImpulse)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	double absImpulse = fabs((double)d.suspensionImpulse) + fabs((double)d.stopImpulse) +
	                    fabs((double)d.lateralImpulse) + fabs((double)d.rollingImpulse);
	if (absImpulse != 0.0) {
		// The solver applies the seeds at the wheel contact, which sits within the mount-to-contact
		// distance plus the suspension travel, wheel radius, and force height of either anchor.
		double slack = jnt_world_anchor_distance(d.base.bodyIdA, d.base.localFrameA.p, d.base.bodyIdB, d.base.localFrameB.p) +
		               (double)d.maxSuspensionLength + (double)d.radius + fabs((double)d.tireForceHeight);
		if (!jnt_is_safe_seed_impulse(d.base.bodyIdA, d.base.localFrameA.p, slack, absImpulse) ||
		    !jnt_is_safe_seed_impulse(d.base.bodyIdB, d.base.localFrameB.p, slack, absImpulse)) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}

	b3JointId jid = b3CreateTireJoint(wid, &d);
	if (jid.index1 == 0) return BOX3D_STATUS_INVALID_ID;
	*outPackedJointId = b3StoreJointId(jid);
	return BOX3D_STATUS_OK;
}

// ---------------------------------------------------------------------------
// Common Joint operations
// ---------------------------------------------------------------------------

bool box3d_destroy_joint(uint64_t packedJointId, bool wakeAttached) {
	b3JointId jid = b3LoadJointId(packedJointId);
	if (!b3Joint_IsValid(jid)) return false;
	b3DestroyJoint(jid, wakeAttached);
	return true;
}

bool box3d_joint_is_valid(uint64_t packedJointId) {
	return b3Joint_IsValid(b3LoadJointId(packedJointId));
}

int32_t box3d_joint_get_type(uint64_t packedJointId, int32_t* outType) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, -1, &jid);
	if (st != BOX3D_STATUS_OK) return st;
	*outType = (int32_t)b3Joint_GetType(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_joint_get_body_a(uint64_t packedJointId, uint64_t* outPackedBody) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, -1, &jid);
	if (st != BOX3D_STATUS_OK) return st;
	*outPackedBody = b3StoreBodyId(b3Joint_GetBodyA(jid));
	return BOX3D_STATUS_OK;
}

int32_t box3d_joint_get_body_b(uint64_t packedJointId, uint64_t* outPackedBody) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, -1, &jid);
	if (st != BOX3D_STATUS_OK) return st;
	*outPackedBody = b3StoreBodyId(b3Joint_GetBodyB(jid));
	return BOX3D_STATUS_OK;
}

int32_t box3d_joint_get_local_frame(uint64_t packedJointId, bool isB, float* px, float* py, float* pz, float* qx, float* qy, float* qz, float* qw) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, -1, &jid);
	if (st != BOX3D_STATUS_OK) return st;
	b3Transform xf = isB ? b3Joint_GetLocalFrameB(jid) : b3Joint_GetLocalFrameA(jid);
	*px = xf.p.x; *py = xf.p.y; *pz = xf.p.z;
	*qx = xf.q.v.x; *qy = xf.q.v.y; *qz = xf.q.v.z; *qw = xf.q.s;
	return BOX3D_STATUS_OK;
}

int32_t box3d_joint_set_local_frame(uint64_t packedJointId, bool isB, float px, float py, float pz, float qx, float qy, float qz, float qw) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, -1, &jid);
	if (st != BOX3D_STATUS_OK) return st;
	b3Transform xf = { { px, py, pz }, { { qx, qy, qz }, qw } };
	if (isB) {
		b3Joint_SetLocalFrameB(jid, xf);
	} else {
		b3Joint_SetLocalFrameA(jid, xf);
	}
	return BOX3D_STATUS_OK;
}

int32_t box3d_joint_wake_bodies(uint64_t packedJointId) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, -1, &jid);
	if (st != BOX3D_STATUS_OK) return st;
	b3Joint_WakeBodies(jid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_joint_tire_set_contact(uint64_t packedJointId, float px, float py, float pz, float nx, float ny, float nz) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, (int32_t)b3_tireJoint, &jid);
	if (st != BOX3D_STATUS_OK) return st;
	b3Vec3 p = { px, py, pz };
	if (!b3IsValidVec3(p) || !jnt_is_unit_vec3(nx, ny, nz)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3TireJoint_SetContact(jid, p, (b3Vec3){ nx, ny, nz });
	return BOX3D_STATUS_OK;
}

// ---------------------------------------------------------------------------
// Unified type-checked Joint property accessors
// ---------------------------------------------------------------------------

int32_t box3d_joint_get_bool(uint64_t packedJointId, int32_t expectedType, int32_t op, bool* out) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	switch (op) {
	case BOX3D_JOP_BOOL_COLLIDE_CONNECTED:      *out = b3Joint_GetCollideConnected(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_IS_AWAKE:               *out = b3Joint_IsAwake(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_TIRE_SATURATED:         *out = b3TireJoint_IsSaturated(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_DIST_SPRING:            *out = b3DistanceJoint_IsSpringEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_DIST_LIMIT:             *out = b3DistanceJoint_IsLimitEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_DIST_MOTOR:             *out = b3DistanceJoint_IsMotorEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_PRIS_SPRING:            *out = b3PrismaticJoint_IsSpringEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_PRIS_LIMIT:             *out = b3PrismaticJoint_IsLimitEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_PRIS_MOTOR:             *out = b3PrismaticJoint_IsMotorEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_REV_SPRING:             *out = b3RevoluteJoint_IsSpringEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_REV_LIMIT:              *out = b3RevoluteJoint_IsLimitEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_REV_MOTOR:              *out = b3RevoluteJoint_IsMotorEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_SPH_CONE_LIMIT:         *out = b3SphericalJoint_IsConeLimitEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_SPH_TWIST_LIMIT:        *out = b3SphericalJoint_IsTwistLimitEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_SPH_SPRING:             *out = b3SphericalJoint_IsSpringEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_SPH_MOTOR:              *out = b3SphericalJoint_IsMotorEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_SUSPENSION:       *out = b3WheelJoint_IsSuspensionEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_SUSPENSION_LIMIT: *out = b3WheelJoint_IsSuspensionLimitEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_SPIN_MOTOR:       *out = b3WheelJoint_IsSpinMotorEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_STEERING:         *out = b3WheelJoint_IsSteeringEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_STEERING_LIMIT:   *out = b3WheelJoint_IsSteeringLimitEnabled(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_MLOCK_LINEAR_X:         *out = b3MotionLockJoint_IsLinearLockEnabled(jid, 0); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_MLOCK_LINEAR_Y:         *out = b3MotionLockJoint_IsLinearLockEnabled(jid, 1); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_MLOCK_LINEAR_Z:         *out = b3MotionLockJoint_IsLinearLockEnabled(jid, 2); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_MLOCK_ANGULAR_XY:       *out = b3MotionLockJoint_IsAngularLockEnabled(jid); return BOX3D_STATUS_OK;
	default: return BOX3D_STATUS_INVALID_CONFIG;
	}
}

int32_t box3d_joint_set_bool(uint64_t packedJointId, int32_t expectedType, int32_t op, bool val) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	switch (op) {
	case BOX3D_JOP_BOOL_COLLIDE_CONNECTED:      b3Joint_SetCollideConnected(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_DIST_SPRING:            b3DistanceJoint_EnableSpring(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_DIST_LIMIT:             b3DistanceJoint_EnableLimit(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_DIST_MOTOR:             b3DistanceJoint_EnableMotor(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_PRIS_SPRING:            b3PrismaticJoint_EnableSpring(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_PRIS_LIMIT:             b3PrismaticJoint_EnableLimit(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_PRIS_MOTOR:             b3PrismaticJoint_EnableMotor(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_REV_SPRING:             b3RevoluteJoint_EnableSpring(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_REV_LIMIT:              b3RevoluteJoint_EnableLimit(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_REV_MOTOR:              b3RevoluteJoint_EnableMotor(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_SPH_CONE_LIMIT:         b3SphericalJoint_EnableConeLimit(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_SPH_TWIST_LIMIT:        b3SphericalJoint_EnableTwistLimit(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_SPH_SPRING:             b3SphericalJoint_EnableSpring(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_SPH_MOTOR:              b3SphericalJoint_EnableMotor(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_SUSPENSION:       b3WheelJoint_EnableSuspension(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_SUSPENSION_LIMIT: b3WheelJoint_EnableSuspensionLimit(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_SPIN_MOTOR:       b3WheelJoint_EnableSpinMotor(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_STEERING:         b3WheelJoint_EnableSteering(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_WHEEL_STEERING_LIMIT:   b3WheelJoint_EnableSteeringLimit(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_MLOCK_LINEAR_X:         b3MotionLockJoint_EnableLinearLock(jid, 0, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_MLOCK_LINEAR_Y:         b3MotionLockJoint_EnableLinearLock(jid, 1, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_MLOCK_LINEAR_Z:         b3MotionLockJoint_EnableLinearLock(jid, 2, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_BOOL_MLOCK_ANGULAR_XY:       b3MotionLockJoint_EnableAngularLock(jid, val); return BOX3D_STATUS_OK;
	default: return BOX3D_STATUS_INVALID_CONFIG;
	}
}

int32_t box3d_joint_get_f32(uint64_t packedJointId, int32_t expectedType, int32_t op, float* out) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	switch (op) {
	case BOX3D_JOP_F32_LINEAR_SEPARATION:  *out = b3Joint_GetLinearSeparation(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_ANGULAR_SEPARATION:
		// Upstream b3Joint_GetAngularSeparation still executes B3_ASSERT(false) for b3_wheelJoint (804557e).
		if (b3Joint_GetType(jid) == b3_wheelJoint) {
			return BOX3D_STATUS_TYPE_MISMATCH;
		}
		*out = b3Joint_GetAngularSeparation(jid);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_FORCE_THRESHOLD:         *out = b3Joint_GetForceThreshold(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TORQUE_THRESHOLD:        *out = b3Joint_GetTorqueThreshold(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PARALLEL_HERTZ:          *out = b3ParallelJoint_GetSpringHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PARALLEL_DAMPING:        *out = b3ParallelJoint_GetSpringDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PARALLEL_MAX_TORQUE:     *out = b3ParallelJoint_GetMaxTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_LENGTH:             *out = b3DistanceJoint_GetLength(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_HERTZ:              *out = b3DistanceJoint_GetSpringHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_DAMPING:            *out = b3DistanceJoint_GetSpringDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_MIN_LENGTH:         *out = b3DistanceJoint_GetMinLength(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_MAX_LENGTH:         *out = b3DistanceJoint_GetMaxLength(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_CURRENT_LENGTH:     *out = b3DistanceJoint_GetCurrentLength(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_MOTOR_SPEED:        *out = b3DistanceJoint_GetMotorSpeed(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_MAX_MOTOR_FORCE:    *out = b3DistanceJoint_GetMaxMotorForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_MOTOR_FORCE:        *out = b3DistanceJoint_GetMotorForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_MAX_VEL_FORCE:     *out = b3MotorJoint_GetMaxVelocityForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_MAX_VEL_TORQUE:    *out = b3MotorJoint_GetMaxVelocityTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_LIN_HERTZ:         *out = b3MotorJoint_GetLinearHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_LIN_DAMPING:       *out = b3MotorJoint_GetLinearDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_ANG_HERTZ:         *out = b3MotorJoint_GetAngularHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_ANG_DAMPING:       *out = b3MotorJoint_GetAngularDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_MAX_SPRING_FORCE:  *out = b3MotorJoint_GetMaxSpringForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_MAX_SPRING_TORQUE: *out = b3MotorJoint_GetMaxSpringTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_HERTZ:              *out = b3PrismaticJoint_GetSpringHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_DAMPING:            *out = b3PrismaticJoint_GetSpringDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_TARGET_TRANS:       *out = b3PrismaticJoint_GetTargetTranslation(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_LOWER_LIMIT:        *out = b3PrismaticJoint_GetLowerLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_UPPER_LIMIT:        *out = b3PrismaticJoint_GetUpperLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_MOTOR_SPEED:        *out = b3PrismaticJoint_GetMotorSpeed(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_MAX_MOTOR_FORCE:    *out = b3PrismaticJoint_GetMaxMotorForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_MOTOR_FORCE:        *out = b3PrismaticJoint_GetMotorForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_TRANSLATION:        *out = b3PrismaticJoint_GetTranslation(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_SPEED:              *out = b3PrismaticJoint_GetSpeed(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_HERTZ:               *out = b3RevoluteJoint_GetSpringHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_DAMPING:             *out = b3RevoluteJoint_GetSpringDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_TARGET_ANGLE:        *out = b3RevoluteJoint_GetTargetAngle(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_ANGLE:               *out = b3RevoluteJoint_GetAngle(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_LOWER_LIMIT:         *out = b3RevoluteJoint_GetLowerLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_UPPER_LIMIT:         *out = b3RevoluteJoint_GetUpperLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_MOTOR_SPEED:         *out = b3RevoluteJoint_GetMotorSpeed(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_MOTOR_TORQUE:        *out = b3RevoluteJoint_GetMotorTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_MAX_MOTOR_TORQUE:    *out = b3RevoluteJoint_GetMaxMotorTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_MAX_SPRING_TORQUE:   *out = b3RevoluteJoint_GetMaxSpringTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOVER_MAX_VEL_FORCE:     *out = b3MoverJoint_GetMaxVelocityForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_POGO_REST_LENGTH:        *out = b3PogoJoint_GetRestLength(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_POGO_HERTZ:              *out = b3PogoJoint_GetSpringHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_POGO_DAMPING:            *out = b3PogoJoint_GetSpringDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_POGO_MAX_TENSION:        *out = b3PogoJoint_GetMaxTensionForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_POGO_MAX_COMPRESSION:    *out = b3PogoJoint_GetMaxCompressionForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_POGO_CURRENT_LENGTH:     *out = b3PogoJoint_GetCurrentLength(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_POGO_CURRENT_SPEED:      *out = b3PogoJoint_GetCurrentSpeed(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_POGO_IMPULSE:            *out = b3PogoJoint_GetImpulse(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_BRAKE_FORCE:        *out = b3TireJoint_GetBrakeForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_SUSP_LENGTH:        *out = b3TireJoint_GetSuspensionLength(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_NORMAL_FORCE:       *out = b3TireJoint_GetNormalForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_LATERAL_FORCE:      *out = b3TireJoint_GetLateralForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_ROLLING_FORCE:      *out = b3TireJoint_GetRollingForce(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_SUSP_IMPULSE:       *out = b3TireJoint_GetSuspensionImpulse(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_STOP_IMPULSE:       *out = b3TireJoint_GetStopImpulse(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_LATERAL_IMPULSE:    *out = b3TireJoint_GetLateralImpulse(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TIRE_ROLLING_IMPULSE:    *out = b3TireJoint_GetRollingImpulse(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_CONE_LIMIT:          *out = b3SphericalJoint_GetConeLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_CONE_ANGLE:          *out = b3SphericalJoint_GetConeAngle(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_LOWER_TWIST:         *out = b3SphericalJoint_GetLowerTwistLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_UPPER_TWIST:         *out = b3SphericalJoint_GetUpperTwistLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_TWIST_ANGLE:         *out = b3SphericalJoint_GetTwistAngle(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_HERTZ:               *out = b3SphericalJoint_GetSpringHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_DAMPING:             *out = b3SphericalJoint_GetSpringDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_MAX_MOTOR_TORQUE:    *out = b3SphericalJoint_GetMaxMotorTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WELD_LIN_HERTZ:          *out = b3WeldJoint_GetLinearHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WELD_LIN_DAMPING:        *out = b3WeldJoint_GetLinearDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WELD_ANG_HERTZ:          *out = b3WeldJoint_GetAngularHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WELD_ANG_DAMPING:        *out = b3WeldJoint_GetAngularDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_SUSP_HERTZ:        *out = b3WheelJoint_GetSuspensionHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_SUSP_DAMPING:      *out = b3WheelJoint_GetSuspensionDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_LOWER_SUSP:        *out = b3WheelJoint_GetLowerSuspensionLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_UPPER_SUSP:        *out = b3WheelJoint_GetUpperSuspensionLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_SPIN_MOTOR_SPEED:  *out = b3WheelJoint_GetSpinMotorSpeed(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_MAX_SPIN_TORQUE:   *out = b3WheelJoint_GetMaxSpinTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_SPIN_SPEED:        *out = b3WheelJoint_GetSpinSpeed(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_SPIN_TORQUE:       *out = b3WheelJoint_GetSpinTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_STEER_HERTZ:       *out = b3WheelJoint_GetSteeringHertz(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_STEER_DAMPING:     *out = b3WheelJoint_GetSteeringDampingRatio(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_MAX_STEER_TORQUE:  *out = b3WheelJoint_GetMaxSteeringTorque(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_LOWER_STEER:       *out = b3WheelJoint_GetLowerSteeringLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_UPPER_STEER:       *out = b3WheelJoint_GetUpperSteeringLimit(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_TARGET_STEER:      *out = b3WheelJoint_GetTargetSteeringAngle(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_STEER_ANGLE:       *out = b3WheelJoint_GetSteeringAngle(jid); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_STEER_TORQUE:      *out = b3WheelJoint_GetSteeringTorque(jid); return BOX3D_STATUS_OK;
	default: return BOX3D_STATUS_INVALID_CONFIG;
	}
}

int32_t box3d_joint_set_f32(uint64_t packedJointId, int32_t expectedType, int32_t op, float val) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	switch (op) {
	case BOX3D_JOP_F32_FORCE_THRESHOLD:         b3Joint_SetForceThreshold(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_TORQUE_THRESHOLD:        b3Joint_SetTorqueThreshold(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PARALLEL_HERTZ:          b3ParallelJoint_SetSpringHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PARALLEL_DAMPING:        b3ParallelJoint_SetSpringDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PARALLEL_MAX_TORQUE:     b3ParallelJoint_SetMaxTorque(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_LENGTH:             b3DistanceJoint_SetLength(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_HERTZ:              b3DistanceJoint_SetSpringHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_DAMPING:            b3DistanceJoint_SetSpringDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_MOTOR_SPEED:        b3DistanceJoint_SetMotorSpeed(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_DIST_MAX_MOTOR_FORCE:    b3DistanceJoint_SetMaxMotorForce(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_MAX_VEL_FORCE:     b3MotorJoint_SetMaxVelocityForce(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_MAX_VEL_TORQUE:    b3MotorJoint_SetMaxVelocityTorque(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_LIN_HERTZ:         b3MotorJoint_SetLinearHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_LIN_DAMPING:       b3MotorJoint_SetLinearDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_ANG_HERTZ:         b3MotorJoint_SetAngularHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_ANG_DAMPING:       b3MotorJoint_SetAngularDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_MAX_SPRING_FORCE:  b3MotorJoint_SetMaxSpringForce(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_MOTOR_MAX_SPRING_TORQUE: b3MotorJoint_SetMaxSpringTorque(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_HERTZ:              b3PrismaticJoint_SetSpringHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_DAMPING:            b3PrismaticJoint_SetSpringDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_TARGET_TRANS:       b3PrismaticJoint_SetTargetTranslation(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_MOTOR_SPEED:        b3PrismaticJoint_SetMotorSpeed(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_PRIS_MAX_MOTOR_FORCE:    b3PrismaticJoint_SetMaxMotorForce(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_HERTZ:               b3RevoluteJoint_SetSpringHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_DAMPING:             b3RevoluteJoint_SetSpringDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_TARGET_ANGLE:        b3RevoluteJoint_SetTargetAngle(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_MOTOR_SPEED:         b3RevoluteJoint_SetMotorSpeed(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_REV_MAX_MOTOR_TORQUE:    b3RevoluteJoint_SetMaxMotorTorque(jid, val); return BOX3D_STATUS_OK;
	// The ops below all require a finite, non-negative value upstream (B3_CHECK_INPUT).
	case BOX3D_JOP_F32_REV_MAX_SPRING_TORQUE:
	case BOX3D_JOP_F32_MOVER_MAX_VEL_FORCE:
	case BOX3D_JOP_F32_POGO_REST_LENGTH:
	case BOX3D_JOP_F32_POGO_HERTZ:
	case BOX3D_JOP_F32_POGO_DAMPING:
	case BOX3D_JOP_F32_POGO_MAX_TENSION:
	case BOX3D_JOP_F32_POGO_MAX_COMPRESSION:
	case BOX3D_JOP_F32_TIRE_BRAKE_FORCE:
		if (!jnt_is_nonneg(val)) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
		switch (op) {
		case BOX3D_JOP_F32_REV_MAX_SPRING_TORQUE: b3RevoluteJoint_SetMaxSpringTorque(jid, val); break;
		case BOX3D_JOP_F32_MOVER_MAX_VEL_FORCE:   b3MoverJoint_SetMaxVelocityForce(jid, val); break;
		case BOX3D_JOP_F32_POGO_REST_LENGTH:      b3PogoJoint_SetRestLength(jid, val); break;
		case BOX3D_JOP_F32_POGO_HERTZ:            b3PogoJoint_SetSpringHertz(jid, val); break;
		case BOX3D_JOP_F32_POGO_DAMPING:          b3PogoJoint_SetSpringDampingRatio(jid, val); break;
		case BOX3D_JOP_F32_POGO_MAX_TENSION:      b3PogoJoint_SetMaxTensionForce(jid, val); break;
		case BOX3D_JOP_F32_POGO_MAX_COMPRESSION:  b3PogoJoint_SetMaxCompressionForce(jid, val); break;
		default:                                  b3TireJoint_SetBrakeForce(jid, val); break;
		}
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_CONE_LIMIT:          b3SphericalJoint_SetConeLimit(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_HERTZ:               b3SphericalJoint_SetSpringHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_DAMPING:             b3SphericalJoint_SetSpringDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_SPH_MAX_MOTOR_TORQUE:    b3SphericalJoint_SetMaxMotorTorque(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WELD_LIN_HERTZ:          b3WeldJoint_SetLinearHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WELD_LIN_DAMPING:        b3WeldJoint_SetLinearDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WELD_ANG_HERTZ:          b3WeldJoint_SetAngularHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WELD_ANG_DAMPING:        b3WeldJoint_SetAngularDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_SUSP_HERTZ:        b3WheelJoint_SetSuspensionHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_SUSP_DAMPING:      b3WheelJoint_SetSuspensionDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_SPIN_MOTOR_SPEED:  b3WheelJoint_SetSpinMotorSpeed(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_MAX_SPIN_TORQUE:   b3WheelJoint_SetMaxSpinTorque(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_STEER_HERTZ:       b3WheelJoint_SetSteeringHertz(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_STEER_DAMPING:     b3WheelJoint_SetSteeringDampingRatio(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_MAX_STEER_TORQUE:  b3WheelJoint_SetMaxSteeringTorque(jid, val); return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32_WHEEL_TARGET_STEER:      b3WheelJoint_SetTargetSteeringAngle(jid, val); return BOX3D_STATUS_OK;
	default: return BOX3D_STATUS_INVALID_CONFIG;
	}
}

int32_t box3d_joint_get_f32x2(uint64_t packedJointId, int32_t expectedType, int32_t op, float* outA, float* outB) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	switch (op) {
	case BOX3D_JOP_F32X2_CONSTRAINT_TUNING:
		b3Joint_GetConstraintTuning(jid, outA, outB);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32X2_DIST_SPRING_FORCE_RANGE:
		b3DistanceJoint_GetSpringForceRange(jid, outA, outB);
		return BOX3D_STATUS_OK;
	default:
		return BOX3D_STATUS_INVALID_CONFIG;
	}
}

int32_t box3d_joint_set_f32x2(uint64_t packedJointId, int32_t expectedType, int32_t op, float a, float b) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	switch (op) {
	case BOX3D_JOP_F32X2_CONSTRAINT_TUNING:
		b3Joint_SetConstraintTuning(jid, a, b);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32X2_DIST_SPRING_FORCE_RANGE:
		b3DistanceJoint_SetSpringForceRange(jid, a, b);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32X2_DIST_LENGTH_RANGE:
		b3DistanceJoint_SetLengthRange(jid, a, b);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32X2_PRIS_LIMITS:
		b3PrismaticJoint_SetLimits(jid, a, b);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32X2_REV_LIMITS:
		b3RevoluteJoint_SetLimits(jid, a, b);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32X2_SPH_TWIST_LIMITS:
		b3SphericalJoint_SetTwistLimits(jid, a, b);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32X2_WHEEL_SUSP_LIMITS:
		b3WheelJoint_SetSuspensionLimits(jid, a, b);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_F32X2_WHEEL_STEER_LIMITS:
		b3WheelJoint_SetSteeringLimits(jid, a, b);
		return BOX3D_STATUS_OK;
	default:
		return BOX3D_STATUS_INVALID_CONFIG;
	}
}

int32_t box3d_joint_get_vec3(uint64_t packedJointId, int32_t expectedType, int32_t op, box3d_vec3* out) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	b3Vec3 v;
	switch (op) {
	case BOX3D_JOP_VEC3_CONSTRAINT_FORCE: v = b3Joint_GetConstraintForce(jid); break;
	case BOX3D_JOP_VEC3_CONSTRAINT_TORQUE: v = b3Joint_GetConstraintTorque(jid); break;
	case BOX3D_JOP_VEC3_MOTOR_LIN_VEL: v = b3MotorJoint_GetLinearVelocity(jid); break;
	case BOX3D_JOP_VEC3_MOTOR_ANG_VEL: v = b3MotorJoint_GetAngularVelocity(jid); break;
	case BOX3D_JOP_VEC3_SPH_MOTOR_VEL: v = b3SphericalJoint_GetMotorVelocity(jid); break;
	case BOX3D_JOP_VEC3_SPH_MOTOR_TORQUE: v = b3SphericalJoint_GetMotorTorque(jid); break;
	case BOX3D_JOP_VEC3_MOVER_LIN_VEL: v = b3MoverJoint_GetLinearVelocity(jid); break;
	case BOX3D_JOP_VEC3_POGO_NORMAL: v = b3PogoJoint_GetNormal(jid); break;
	case BOX3D_JOP_VEC3_TIRE_NORMAL: v = b3TireJoint_GetNormal(jid); break;
	default: return BOX3D_STATUS_INVALID_CONFIG;
	}
	out->x = v.x; out->y = v.y; out->z = v.z;
	return BOX3D_STATUS_OK;
}

int32_t box3d_joint_set_vec3(uint64_t packedJointId, int32_t expectedType, int32_t op, float x, float y, float z) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	b3Vec3 v = { x, y, z };
	switch (op) {
	case BOX3D_JOP_VEC3_MOTOR_LIN_VEL: b3MotorJoint_SetLinearVelocity(jid, v); return BOX3D_STATUS_OK;
	case BOX3D_JOP_VEC3_MOTOR_ANG_VEL: b3MotorJoint_SetAngularVelocity(jid, v); return BOX3D_STATUS_OK;
	case BOX3D_JOP_VEC3_SPH_MOTOR_VEL: b3SphericalJoint_SetMotorVelocity(jid, v); return BOX3D_STATUS_OK;
	case BOX3D_JOP_VEC3_MOVER_LIN_VEL:
		if (!b3IsValidVec3(v)) return BOX3D_STATUS_INVALID_CONFIG;
		b3MoverJoint_SetLinearVelocity(jid, v);
		return BOX3D_STATUS_OK;
	case BOX3D_JOP_VEC3_POGO_NORMAL:
		if (!jnt_is_unit_vec3(x, y, z)) return BOX3D_STATUS_INVALID_CONFIG;
		b3PogoJoint_SetNormal(jid, v);
		return BOX3D_STATUS_OK;
	default: return BOX3D_STATUS_INVALID_CONFIG;
	}
}

int32_t box3d_joint_get_quat(uint64_t packedJointId, int32_t expectedType, int32_t op, float* ox, float* oy, float* oz, float* ow) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	if (op != BOX3D_JOP_QUAT_SPH_TARGET_ROT) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3Quat q = b3SphericalJoint_GetTargetRotation(jid);
	*ox = q.v.x; *oy = q.v.y; *oz = q.v.z; *ow = q.s;
	return BOX3D_STATUS_OK;
}

int32_t box3d_joint_set_quat(uint64_t packedJointId, int32_t expectedType, int32_t op, float x, float y, float z, float w) {
	b3JointId jid;
	int32_t st = jnt_check(packedJointId, expectedType, &jid);
	if (st != BOX3D_STATUS_OK) return st;

	if (op != BOX3D_JOP_QUAT_SPH_TARGET_ROT) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3SphericalJoint_SetTargetRotation(jid, (b3Quat){ { x, y, z }, w });
	return BOX3D_STATUS_OK;
}

// ---------------------------------------------------------------------------
// World JointEvents & Body Joints enumeration
// ---------------------------------------------------------------------------

bool box3d_world_get_joint_event_count(uint32_t packedWorldId, int32_t* outCount) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return false;
	b3JointEvents ev = b3World_GetJointEvents(wid);
	*outCount = (int32_t)ev.count;
	return true;
}

int32_t box3d_world_read_joint_events(uint32_t packedWorldId, uint64_t* dstPackedJointIds, int32_t maxCount) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) return -1;
	b3JointEvents ev = b3World_GetJointEvents(wid);
	int32_t n = (int32_t)ev.count;
	if (n > maxCount) n = maxCount;
	for (int32_t i = 0; i < n; ++i) {
		dstPackedJointIds[i] = b3StoreJointId(ev.jointEvents[i].jointId);
	}
	return n;
}

bool box3d_body_get_joint_count(uint64_t packedBodyId, int32_t* outCount) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return false;
	*outCount = (int32_t)b3Body_GetJointCount(bid);
	return true;
}

int32_t box3d_body_get_joints(uint64_t packedBodyId, uint64_t* dstPackedJointIds, int32_t maxCount) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) return -1;
	if (maxCount <= 0 || dstPackedJointIds == NULL) return 0;

	b3JointId stackIds[32];
	b3JointId* tmp = stackIds;
	if (maxCount > 32) {
		tmp = (b3JointId*)malloc((size_t)maxCount * sizeof(b3JointId));
		if (tmp == NULL) return 0;
	}
	int32_t got = (int32_t)b3Body_GetJoints(bid, tmp, (int)maxCount);
	for (int32_t i = 0; i < got; ++i) {
		dstPackedJointIds[i] = b3StoreJointId(tmp[i]);
	}
	if (tmp != stackIds) free(tmp);
	return got;
}

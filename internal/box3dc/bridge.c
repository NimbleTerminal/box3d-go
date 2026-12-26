// SPDX-License-Identifier: MIT
#if defined(__GNUC__) && !defined(__clang__)
#pragma GCC optimize ("fp-contract=off")
#else
#pragma STDC FP_CONTRACT OFF
#endif

#include "bridge.h"

#include "box3d/collision.h"
#include "box3d/constants.h"

#include <float.h>
#include <math.h>
#include <stdlib.h>
#include <string.h>

_Static_assert(sizeof(box3d_vec3) == sizeof(b3Vec3), "box3d_vec3 / b3Vec3 layout mismatch");

void box3d_get_version(int32_t* major, int32_t* minor, int32_t* revision) {
	b3Version v = b3GetVersion();
	*major = (int32_t)v.major;
	*minor = (int32_t)v.minor;
	*revision = (int32_t)v.revision;
}

bool box3d_is_double_precision(void) {
	return b3IsDoublePrecision();
}

int64_t box3d_get_byte_count(void) {
	return b3GetByteCount();
}

int32_t box3d_get_world_count(void) {
	return (int32_t)b3GetWorldCount();
}

float box3d_min_box_half_extent(void) {
	return 0.2f * B3_LINEAR_SLOP;
}

uint32_t box3d_create_world(const box3d_world_def* in) {
	if (b3GetWorldCount() >= B3_MAX_WORLDS) {
		return 0;
	}
	b3WorldDef def = b3DefaultWorldDef();
	def.gravity = (b3Vec3){ in->gravityX, in->gravityY, in->gravityZ };
	def.restitutionThreshold = in->restitutionThreshold;
	def.hitEventThreshold = in->hitEventThreshold;
	def.contactHertz = in->contactHertz;
	def.contactDampingRatio = in->contactDampingRatio;
	def.contactSpeed = in->contactSpeed;
	def.maximumLinearSpeed = in->maximumLinearSpeed;
	def.isotropicInertiaTolerance = in->isotropicInertiaTolerance;
	def.restitutionIterations = (int)in->restitutionIterations;
	def.enableRestitutionPropagation = in->enableRestitutionPropagation;
	def.workerCount = in->workerCount;
	def.enableSleep = in->enableSleep;
	def.enableContinuous = in->enableContinuous;
	def.capacity.staticShapeCount = (int)in->staticShapeCap;
	def.capacity.dynamicShapeCount = (int)in->dynamicShapeCap;
	def.capacity.staticBodyCount = (int)in->staticBodyCap;
	def.capacity.dynamicBodyCount = (int)in->dynamicBodyCap;
	def.capacity.contactCount = (int)in->contactCap;

	box3d_configure_world_def_callbacks(&def, in->expectedWorld0, in->hasFrictionCallback, in->hasRestitutionCallback, in->hasTaskCallbacks, in->hasDebugShapeCallbacks);
	b3WorldId id = b3CreateWorld(&def);
	if (id.index1 != 0) {
		int32_t w0 = (int32_t)(id.index1 - 1);
		if (in->hasFrictionCallback) {
			box3d_world_set_friction_callback_enabled(b3StoreWorldId(id), true);
		}
		if (in->hasRestitutionCallback) {
			box3d_world_set_restitution_callback_enabled(b3StoreWorldId(id), true);
		}
		(void)w0;
	}
	return b3StoreWorldId(id);
}

void box3d_destroy_world(uint32_t packedWorldId) {
	b3WorldId id = b3LoadWorldId(packedWorldId);
	b3DestroyWorld(id);
}

bool box3d_world_step(uint32_t packedWorldId, float dt, int32_t substeps) {
	b3WorldId id = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(id)) {
		return false;
	}
	b3World_Step(id, dt, (int)substeps);
	return true;
}

bool box3d_world_get_gravity(uint32_t packedWorldId, float* gx, float* gy, float* gz) {
	b3WorldId id = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(id)) {
		return false;
	}
	b3Vec3 g = b3World_GetGravity(id);
	*gx = g.x;
	*gy = g.y;
	*gz = g.z;
	return true;
}

bool box3d_world_set_gravity(uint32_t packedWorldId, float gx, float gy, float gz) {
	b3WorldId id = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(id)) {
		return false;
	}
	b3World_SetGravity(id, (b3Vec3){ gx, gy, gz });
	return true;
}

bool box3d_world_get_awake_body_count(uint32_t packedWorldId, int32_t* outCount) {
	b3WorldId id = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(id)) {
		return false;
	}
	*outCount = (int32_t)b3World_GetAwakeBodyCount(id);
	return true;
}

int32_t box3d_world_get_transforms(uint32_t packedWorldId, const box3d_body_handle* bodies, box3d_transform* out, int32_t count) {
	b3WorldId worldId = b3LoadWorldId(packedWorldId);
	uint16_t expectedWorld0 = worldId.index1 - 1;
	uint16_t expectedWorldGen = worldId.generation;

	// Validate every body ID before writing to out so a failure leaves out untouched.
	for (int32_t i = 0; i < count; ++i) {
		const box3d_body_handle h = bodies[i];
		if (h.index1 <= 0 || h.world0 != expectedWorld0 || h.worldGen != expectedWorldGen) {
			return i;
		}
		b3BodyId bid = { h.index1, h.world0, h.generation };
		if (!b3Body_IsValid(bid)) {
			return i;
		}
	}

	for (int32_t i = 0; i < count; ++i) {
		const box3d_body_handle h = bodies[i];
		b3BodyId bid = { h.index1, h.world0, h.generation };
		b3WorldTransform xf = b3Body_GetTransform(bid);
		out[i].px = xf.p.x;
		out[i].py = xf.p.y;
		out[i].pz = xf.p.z;
		out[i].qx = xf.q.v.x;
		out[i].qy = xf.q.v.y;
		out[i].qz = xf.q.v.z;
		out[i].qw = xf.q.s;
	}
	return -1;
}

bool box3d_world_cast_ray_closest(
	uint32_t packedWorldId,
	box3d_pos_scalar ox, box3d_pos_scalar oy, box3d_pos_scalar oz,
	float tx, float ty, float tz,
	uint64_t categoryBits, uint64_t maskBits,
	box3d_ray_result* out
) {
	b3WorldId worldId = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(worldId)) {
		return false;
	}
	b3QueryFilter filter = b3DefaultQueryFilter();
	filter.categoryBits = categoryBits;
	filter.maskBits = maskBits;
	b3RayResult res = b3World_CastRayClosest(worldId, (b3Pos){ ox, oy, oz }, (b3Vec3){ tx, ty, tz }, filter);
	out->shapeIndex1 = res.shapeId.index1;
	out->shapeWorld0 = res.shapeId.world0;
	out->shapeGeneration = res.shapeId.generation;
	out->pointX = res.point.x;
	out->pointY = res.point.y;
	out->pointZ = res.point.z;
	out->normalX = res.normal.x;
	out->normalY = res.normal.y;
	out->normalZ = res.normal.z;
	out->userMaterialId = res.userMaterialId;
	out->fraction = res.fraction;
	out->triangleIndex = (int32_t)res.triangleIndex;
	out->childIndex = (int32_t)res.childIndex;
	out->nodeVisits = (int32_t)res.nodeVisits;
	out->leafVisits = (int32_t)res.leafVisits;
	out->hit = res.hit;
	return true;
}

uint64_t box3d_create_body(uint32_t packedWorldId, const box3d_body_def* in) {
	b3WorldId worldId = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(worldId)) {
		return 0;
	}
	b3BodyDef def = b3DefaultBodyDef();
	def.type = (b3BodyType)in->type;
	def.position = (b3Pos){ in->posX, in->posY, in->posZ };
	def.rotation = (b3Quat){ { in->rotX, in->rotY, in->rotZ }, in->rotW };
	def.linearVelocity = (b3Vec3){ in->linVelX, in->linVelY, in->linVelZ };
	def.angularVelocity = (b3Vec3){ in->angVelX, in->angVelY, in->angVelZ };
	def.linearDamping = in->linearDamping;
	def.angularDamping = in->angularDamping;
	def.gravityScale = in->gravityScale;
	def.sleepThreshold = in->sleepThreshold;
	def.safetyFactor = in->safetyFactor;
	def.fixedRotation = in->fixedRotation;
	def.enableSleep = in->enableSleep;
	def.isAwake = in->isAwake;
	def.isBullet = in->isBullet;
	def.isEnabled = in->isEnabled;
	def.allowFastRotation = in->allowFastRotation;
	def.enableContactRecycling = in->enableContactRecycling;

	b3BodyId bid = b3CreateBody(worldId, &def);
	return b3StoreBodyId(bid);
}

bool box3d_destroy_body(uint64_t packedBodyId) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3DestroyBody(bid);
	return true;
}

bool box3d_body_is_valid(uint64_t packedBodyId) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	return b3Body_IsValid(bid);
}

bool box3d_body_get_type(uint64_t packedBodyId, int32_t* outType) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	*outType = (int32_t)b3Body_GetType(bid);
	return true;
}

bool box3d_body_get_transform(uint64_t packedBodyId, box3d_transform* out) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3WorldTransform xf = b3Body_GetTransform(bid);
	out->px = xf.p.x;
	out->py = xf.p.y;
	out->pz = xf.p.z;
	out->qx = xf.q.v.x;
	out->qy = xf.q.v.y;
	out->qz = xf.q.v.z;
	out->qw = xf.q.s;
	return true;
}

bool box3d_body_set_transform(uint64_t packedBodyId, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, float qx, float qy, float qz, float qw) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3Body_SetTransform(bid, (b3Pos){ px, py, pz }, (b3Quat){ { qx, qy, qz }, qw });
	return true;
}

bool box3d_body_set_target_transform(uint64_t packedBodyId, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, float qx, float qy, float qz, float qw, float dt, bool wake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3WorldTransform target = {
		.p = { px, py, pz },
		.q = { { qx, qy, qz }, qw },
	};
	b3Body_SetTargetTransform(bid, target, dt, wake);
	return true;
}

bool box3d_body_get_world_center(uint64_t packedBodyId, box3d_pos_scalar* px, box3d_pos_scalar* py, box3d_pos_scalar* pz) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3Pos com = b3Body_GetWorldCenter(bid);
	*px = com.x;
	*py = com.y;
	*pz = com.z;
	return true;
}

bool box3d_body_get_linear_velocity(uint64_t packedBodyId, float* vx, float* vy, float* vz) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3Vec3 v = b3Body_GetLinearVelocity(bid);
	*vx = v.x;
	*vy = v.y;
	*vz = v.z;
	return true;
}

bool box3d_body_set_linear_velocity(uint64_t packedBodyId, float vx, float vy, float vz) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3Body_SetLinearVelocity(bid, (b3Vec3){ vx, vy, vz });
	return true;
}

bool box3d_body_get_angular_velocity(uint64_t packedBodyId, float* wx, float* wy, float* wz) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3Vec3 w = b3Body_GetAngularVelocity(bid);
	*wx = w.x;
	*wy = w.y;
	*wz = w.z;
	return true;
}

// Checks that angular velocity w (rad/s) will not overflow b3IntegratePositionsTask's
// b3Dot(w, w) or b3SolveGyro's residual w x (I*w) and 3x3 Jacobian determinant b3Det(J).
static bool box3d_is_safe_body_angvel(b3BodyId bid, b3Vec3 w) {
	if (!b3IsValidFloat(w.x) || !b3IsValidFloat(w.y) || !b3IsValidFloat(w.z)) {
		return false;
	}
	double wSq = (double)w.x * (double)w.x + (double)w.y * (double)w.y + (double)w.z * (double)w.z;
	if (!isfinite(wSq) || wSq > 3.0e36) {
		return false;
	}
	if (b3Body_GetType(bid) != b3_dynamicBody) {
		return true;
	}
	b3Matrix3 I = b3Body_GetLocalRotationalInertia(bid);
	double maxI = fabs((double)I.cx.x);
	if (fabs((double)I.cy.y) > maxI) maxI = fabs((double)I.cy.y);
	if (fabs((double)I.cz.z) > maxI) maxI = fabs((double)I.cz.z);
	if (!isfinite(maxI * wSq) || maxI * wSq > 1.0e37) {
		return false;
	}
	double wNorm = sqrt(wSq);
	double effH = (maxI > 1.0e11 && wNorm <= 10.0) ? (1.0 / 15.0) : 1.0;
	double jScale = maxI * (1.0 + 2.0 * effH * wNorm);
	return isfinite(jScale) && (jScale <= 6.8e12);
}

static bool box3d_is_safe_linear_vel_delta(b3BodyId bid, b3Vec3 delta) {
	b3Vec3 cur = b3Body_GetLinearVelocity(bid);
	double nx = (double)cur.x + (double)delta.x;
	double ny = (double)cur.y + (double)delta.y;
	double nz = (double)cur.z + (double)delta.z;
	double lenSq = nx * nx + ny * ny + nz * nz;
	return isfinite(lenSq) && lenSq <= 1.0e35;
}

int32_t box3d_body_set_angular_velocity(uint64_t packedBodyId, float wx, float wy, float wz) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	b3Vec3 w = { wx, wy, wz };
	if (!box3d_is_safe_body_angvel(bid, w)) {
		return BOX3D_STATUS_INVALID_CONFIG;
	}
	b3Body_SetAngularVelocity(bid, w);
	return BOX3D_STATUS_OK;
}

int32_t box3d_body_apply_force(uint64_t packedBodyId, float fx, float fy, float fz, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, bool wake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	b3Vec3 f = { fx, fy, fz };
	b3Pos pt = { px, py, pz };
	if (b3Body_GetType(bid) == b3_dynamicBody) {
		float invM = b3Body_GetInverseMass(bid);
		double ax = (double)invM * (double)fx;
		double ay = (double)invM * (double)fy;
		double az = (double)invM * (double)fz;
		if (!isfinite(ax) || !isfinite(ay) || !isfinite(az) ||
		    fabs(ax) > 1.0e12 || fabs(ay) > 1.0e12 || fabs(az) > 1.0e12) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
		b3Pos com = b3Body_GetWorldCenter(bid);
		double rx = (double)pt.x - (double)com.x;
		double ry = (double)pt.y - (double)com.y;
		double rz = (double)pt.z - (double)com.z;
		double tx = ry * (double)fz - rz * (double)fy;
		double ty = rz * (double)fx - rx * (double)fz;
		double tz = rx * (double)fy - ry * (double)fx;
		if (!isfinite(tx) || !isfinite(ty) || !isfinite(tz) ||
		    fabs(tx) > (double)FLT_MAX * 0.25 || fabs(ty) > (double)FLT_MAX * 0.25 || fabs(tz) > (double)FLT_MAX * 0.25) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
		b3Vec3 torque = { (float)tx, (float)ty, (float)tz };
		b3Matrix3 invIW = b3Body_GetWorldInverseRotationalInertia(bid);
		b3Vec3 alpha = b3MulMV(invIW, torque);
		if (!b3IsValidFloat(alpha.x) || !b3IsValidFloat(alpha.y) || !b3IsValidFloat(alpha.z) ||
		    fabsf(alpha.x) > 1.0e8f || fabsf(alpha.y) > 1.0e8f || fabsf(alpha.z) > 1.0e8f) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}
	b3Body_ApplyForce(bid, f, pt, wake);
	return BOX3D_STATUS_OK;
}

int32_t box3d_body_apply_force_to_center(uint64_t packedBodyId, float fx, float fy, float fz, bool wake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (b3Body_GetType(bid) == b3_dynamicBody) {
		float invM = b3Body_GetInverseMass(bid);
		double ax = (double)invM * (double)fx;
		double ay = (double)invM * (double)fy;
		double az = (double)invM * (double)fz;
		if (!isfinite(ax) || !isfinite(ay) || !isfinite(az) ||
		    fabs(ax) > 1.0e12 || fabs(ay) > 1.0e12 || fabs(az) > 1.0e12) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}
	b3Body_ApplyForceToCenter(bid, (b3Vec3){ fx, fy, fz }, wake);
	return BOX3D_STATUS_OK;
}

int32_t box3d_body_apply_torque(uint64_t packedBodyId, float tx, float ty, float tz, bool wake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	b3Vec3 torque = { tx, ty, tz };
	if (b3Body_GetType(bid) == b3_dynamicBody) {
		b3Matrix3 invIW = b3Body_GetWorldInverseRotationalInertia(bid);
		b3Vec3 alpha = b3MulMV(invIW, torque);
		if (!b3IsValidFloat(alpha.x) || !b3IsValidFloat(alpha.y) || !b3IsValidFloat(alpha.z) ||
		    fabsf(alpha.x) > 1.0e8f || fabsf(alpha.y) > 1.0e8f || fabsf(alpha.z) > 1.0e8f) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}
	b3Body_ApplyTorque(bid, torque, wake);
	return BOX3D_STATUS_OK;
}

int32_t box3d_body_apply_linear_impulse(uint64_t packedBodyId, float ix, float iy, float iz, box3d_pos_scalar px, box3d_pos_scalar py, box3d_pos_scalar pz, bool wake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	b3Vec3 imp = { ix, iy, iz };
	b3Pos pt = { px, py, pz };
	if (b3Body_GetType(bid) == b3_dynamicBody) {
		float invM = b3Body_GetInverseMass(bid);
		double dvx = (double)invM * (double)ix;
		double dvy = (double)invM * (double)iy;
		double dvz = (double)invM * (double)iz;
		if (!isfinite(dvx) || !isfinite(dvy) || !isfinite(dvz) ||
		    fabs(dvx) > 1.0e17 || fabs(dvy) > 1.0e17 || fabs(dvz) > 1.0e17) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
		if (!box3d_is_safe_linear_vel_delta(bid, (b3Vec3){ (float)dvx, (float)dvy, (float)dvz })) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
		b3Pos com = b3Body_GetWorldCenter(bid);
		double rx = (double)pt.x - (double)com.x;
		double ry = (double)pt.y - (double)com.y;
		double rz = (double)pt.z - (double)com.z;
		double lx = ry * (double)iz - rz * (double)iy;
		double ly = rz * (double)ix - rx * (double)iz;
		double lz = rx * (double)iy - ry * (double)ix;
		if (!isfinite(lx) || !isfinite(ly) || !isfinite(lz) ||
		    fabs(lx) > (double)FLT_MAX * 0.25 || fabs(ly) > (double)FLT_MAX * 0.25 || fabs(lz) > (double)FLT_MAX * 0.25) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
		b3Matrix3 invIW = b3Body_GetWorldInverseRotationalInertia(bid);
		b3Vec3 dw = b3MulMV(invIW, (b3Vec3){ (float)lx, (float)ly, (float)lz });
		b3Vec3 curW = b3Body_GetAngularVelocity(bid);
		if (!box3d_is_safe_body_angvel(bid, b3Add(curW, dw))) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}
	b3Body_ApplyLinearImpulse(bid, imp, pt, wake);
	return BOX3D_STATUS_OK;
}

int32_t box3d_body_apply_linear_impulse_to_center(uint64_t packedBodyId, float ix, float iy, float iz, bool wake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	b3Vec3 imp = { ix, iy, iz };
	if (b3Body_GetType(bid) == b3_dynamicBody) {
		float invM = b3Body_GetInverseMass(bid);
		double dvx = (double)invM * (double)ix;
		double dvy = (double)invM * (double)iy;
		double dvz = (double)invM * (double)iz;
		if (!isfinite(dvx) || !isfinite(dvy) || !isfinite(dvz) ||
		    fabs(dvx) > 1.0e17 || fabs(dvy) > 1.0e17 || fabs(dvz) > 1.0e17) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
		if (!box3d_is_safe_linear_vel_delta(bid, (b3Vec3){ (float)dvx, (float)dvy, (float)dvz })) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}
	b3Body_ApplyLinearImpulseToCenter(bid, imp, wake);
	return BOX3D_STATUS_OK;
}

int32_t box3d_body_apply_angular_impulse(uint64_t packedBodyId, float ix, float iy, float iz, bool wake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	b3Vec3 imp = { ix, iy, iz };
	if (b3Body_GetType(bid) == b3_dynamicBody) {
		b3Matrix3 invIW = b3Body_GetWorldInverseRotationalInertia(bid);
		b3Vec3 dw = b3MulMV(invIW, imp);
		b3Vec3 curW = b3Body_GetAngularVelocity(bid);
		if (!box3d_is_safe_body_angvel(bid, b3Add(curW, dw))) {
			return BOX3D_STATUS_INVALID_CONFIG;
		}
	}
	b3Body_ApplyAngularImpulse(bid, imp, wake);
	return BOX3D_STATUS_OK;
}

bool box3d_body_is_awake(uint64_t packedBodyId, bool* outAwake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	*outAwake = b3Body_IsAwake(bid);
	return true;
}

bool box3d_body_set_awake(uint64_t packedBodyId, bool awake) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3Body_SetAwake(bid, awake);
	return true;
}

bool box3d_body_get_mass(uint64_t packedBodyId, float* outMass) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	*outMass = b3Body_GetMass(bid);
	return true;
}

static bool box3d_is_valid_vec3(b3Vec3 v) {
	return b3IsValidFloat(v.x) && b3IsValidFloat(v.y) && b3IsValidFloat(v.z);
}

static bool box3d_is_valid_matrix3(b3Matrix3 m) {
	return box3d_is_valid_vec3(m.cx) && box3d_is_valid_vec3(m.cy) && box3d_is_valid_vec3(m.cz);
}

// Mirrors Box3D's internal b3Steiner (src/math_functions.c:586) operation-for-operation in float32.
static b3Matrix3 box3d_steiner(float mass, b3Vec3 origin) {
	float ixx = mass * (origin.y * origin.y + origin.z * origin.z);
	float iyy = mass * (origin.x * origin.x + origin.z * origin.z);
	float izz = mass * (origin.x * origin.x + origin.y * origin.y);
	float ixy = -mass * origin.x * origin.y;
	float ixz = -mass * origin.x * origin.z;
	float iyz = -mass * origin.y * origin.z;

	b3Matrix3 out;
	out.cx = (b3Vec3){ ixx, ixy, ixz };
	out.cy = (b3Vec3){ ixy, iyy, iyz };
	out.cz = (b3Vec3){ ixz, iyz, izz };
	return out;
}

// Checks Sylvester's criterion (all principal minors > 0) and float32 finiteness on a symmetric 3x3 matrix.
static bool box3d_is_positive_definite_matrix3(b3Matrix3 m) {
	if (!box3d_is_valid_matrix3(m)) {
		return false;
	}
	if (!(m.cx.x > 0.0f && m.cy.y > 0.0f && m.cz.z > 0.0f)) {
		return false;
	}
	float minorXY = m.cx.x * m.cy.y - m.cy.x * m.cx.y;
	float minorXZ = m.cx.x * m.cz.z - m.cz.x * m.cx.z;
	float minorYZ = m.cy.y * m.cz.z - m.cz.y * m.cy.z;
	if (!b3IsValidFloat(minorXY) || !b3IsValidFloat(minorXZ) || !b3IsValidFloat(minorYZ)) {
		return false;
	}
	if (!(minorXY > 0.0f && minorXZ > 0.0f && minorYZ > 0.0f)) {
		return false;
	}
	float det = b3Det(m);
	return b3IsValidFloat(det) && det > 0.0f;
}

static bool box3d_is_invertible_inertia_float(b3Matrix3 inertia, b3Quat bodyRotation) {
	if (!box3d_is_valid_matrix3(inertia)) {
		return false;
	}
	float fDet = b3Det(inertia);
	if (!b3IsValidFloat(fDet) || !(fDet > 1000.0f * FLT_MIN)) {
		return false;
	}
	b3Matrix3 invLocal = b3InvertT(inertia);
	if (!box3d_is_positive_definite_matrix3(invLocal)) {
		return false;
	}
	b3Matrix3 rot = b3MakeMatrixFromQuat(bodyRotation);
	b3Matrix3 invWorld = b3MulMM(b3MulMM(rot, invLocal), b3Transpose(rot));
	return box3d_is_positive_definite_matrix3(invWorld);
}

// Validates that all shapes attached to a dynamic body (excluding an optional
// excludeShape when destroying a shape, and including any shapes attached with
// updateBodyMass == false) plus an optional candidate shape produce a finite,
// positive inverse mass and positive-definite inverse inertia tensor using
// Box3D's exact float32 arithmetic and linked-list accumulation order
// (new shape prepended at headShapeId, followed by existing shapes in
// b3Body_GetShapes order; see src/shape.c:233,440-463 and src/body.c:848-907).
static bool box3d_validate_dynamic_body_mass_ex(
	b3BodyId bid,
	const b3MassData* extra,
	bool extraHasPositiveDensity,
	b3ShapeId excludeShape
) {
	if (b3Body_GetType(bid) != b3_dynamicBody) {
		return true;
	}

	if (extra != NULL) {
		if (!b3IsValidFloat(extra->mass) || extra->mass < 0.0f ||
		    !box3d_is_valid_vec3(extra->center) ||
		    !box3d_is_valid_matrix3(extra->inertia)) {
			return false;
		}
	}

	int existingCount = b3Body_GetShapeCount(bid);
	int totalCount = existingCount + (extra != NULL ? 1 : 0);
	if (totalCount == 0) {
		return true;
	}

	b3ShapeId stackShapes[64];
	b3ShapeId* shapes = stackShapes;
	if (existingCount > 64) {
		shapes = (b3ShapeId*)malloc((size_t)existingCount * sizeof(b3ShapeId));
		if (shapes == NULL) {
			return false;
		}
	}
	int got = 0;
	if (existingCount > 0) {
		got = b3Body_GetShapes(bid, shapes, existingCount);
	}

	int massCount = got + (extra != NULL ? 1 : 0);
	b3MassData stackMasses[65];
	b3MassData* masses = stackMasses;
	if (massCount > 65) {
		masses = (b3MassData*)malloc((size_t)massCount * sizeof(b3MassData));
		if (masses == NULL) {
			if (shapes != stackShapes) {
				free(shapes);
			}
			return false;
		}
	}

	bool anyPositiveDensity = false;
	float bodyMass = 0.0f;
	b3Vec3 localCenter = b3Vec3_zero;
	int idx = 0;

	// Candidate shape will be prepended at body->headShapeId, so b3UpdateBodyMassData
	// visits it first.
	if (extra != NULL) {
		if (!extraHasPositiveDensity) {
			masses[idx++] = (b3MassData){ 0 };
		} else {
			anyPositiveDensity = true;
			bodyMass += extra->mass;
			localCenter = b3MulAdd(localCenter, extra->mass, extra->center);
			masses[idx++] = *extra;
		}
	}

	for (int i = 0; i < got; ++i) {
		if (excludeShape.index1 != 0 &&
		    shapes[i].index1 == excludeShape.index1 &&
		    shapes[i].world0 == excludeShape.world0 &&
		    shapes[i].generation == excludeShape.generation) {
			continue;
		}
		float density = b3Shape_GetDensity(shapes[i]);
		if (density == 0.0f) {
			masses[idx++] = (b3MassData){ 0 };
			continue;
		}
		anyPositiveDensity = true;
		b3MassData md = b3Shape_ComputeMassData(shapes[i]);
		if (!b3IsValidFloat(md.mass) || md.mass < 0.0f ||
		    !box3d_is_valid_vec3(md.center) ||
		    !box3d_is_valid_matrix3(md.inertia)) {
			if (masses != stackMasses) {
				free(masses);
			}
			if (shapes != stackShapes) {
				free(shapes);
			}
			return false;
		}
		bodyMass += md.mass;
		localCenter = b3MulAdd(localCenter, md.mass, md.center);
		masses[idx++] = md;
	}

	if (shapes != stackShapes) {
		free(shapes);
	}

	if (!anyPositiveDensity) {
		if (masses != stackMasses) {
			free(masses);
		}
		return true;
	}

	if (!b3IsValidFloat(bodyMass) || !(bodyMass > 0.0f)) {
		if (masses != stackMasses) {
			free(masses);
		}
		return false;
	}
	float invMass = 1.0f / bodyMass;
	if (!b3IsValidFloat(invMass) || !(invMass > 0.0f)) {
		if (masses != stackMasses) {
			free(masses);
		}
		return false;
	}
	localCenter = b3MulSV(invMass, localCenter);
	if (!box3d_is_valid_vec3(localCenter)) {
		if (masses != stackMasses) {
			free(masses);
		}
		return false;
	}

	b3Matrix3 bodyInertia = b3Mat3_zero;
	for (int k = 0; k < idx; ++k) {
		b3MassData massData = masses[k];
		if (massData.mass == 0.0f) {
			continue;
		}
		b3Vec3 offset = b3Sub(localCenter, massData.center);
		b3Matrix3 inertia = b3AddMM(massData.inertia, box3d_steiner(massData.mass, offset));
		bodyInertia = b3AddMM(bodyInertia, inertia);
	}

	if (masses != stackMasses) {
		free(masses);
	}

	b3Quat bodyRot = b3Body_GetRotation(bid);
	return box3d_is_invertible_inertia_float(bodyInertia, bodyRot);
}

static bool box3d_validate_dynamic_body_mass(b3BodyId bid, const b3MassData* extra, bool extraHasPositiveDensity) {
	return box3d_validate_dynamic_body_mass_ex(bid, extra, extraHasPositiveDensity, (b3ShapeId){ 0 });
}

int32_t box3d_body_apply_mass_from_shapes(uint64_t packedBodyId) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (!box3d_validate_dynamic_body_mass(bid, NULL, false)) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	b3Body_ApplyMassFromShapes(bid);
	return BOX3D_STATUS_OK;
}

b3ShapeDef box3d_make_shape_def_full(const box3d_shape_def* in, const box3d_surface_material* mats, int32_t matCount, b3SurfaceMaterial* stackBuf256) {
	b3ShapeDef def = b3DefaultShapeDef();
	def.baseMaterial.friction = in->friction;
	def.baseMaterial.restitution = in->restitution;
	def.baseMaterial.rollingResistance = in->rollingResistance;
	def.baseMaterial.tangentVelocity = (b3Vec3){ in->tangentVelX, in->tangentVelY, in->tangentVelZ };
	def.baseMaterial.userMaterialId = in->userMaterialId;
	def.baseMaterial.customColor = in->customColor;
	if (mats != NULL && matCount > 0 && stackBuf256 != NULL) {
		int32_t n = matCount <= 256 ? matCount : 256;
		for (int32_t i = 0; i < n; ++i) {
			stackBuf256[i].friction = mats[i].friction;
			stackBuf256[i].restitution = mats[i].restitution;
			stackBuf256[i].rollingResistance = mats[i].rollingResistance;
			stackBuf256[i].tangentVelocity = (b3Vec3){ mats[i].tangentVelX, mats[i].tangentVelY, mats[i].tangentVelZ };
			stackBuf256[i].userMaterialId = mats[i].userMaterialId;
			stackBuf256[i].customColor = mats[i].customColor;
		}
		def.materials = stackBuf256;
		def.materialCount = (int)n;
		def.baseMaterial = stackBuf256[0];
	}
	def.density = in->density;
	def.explosionScale = in->explosionScale;
	def.filter.categoryBits = in->categoryBits;
	def.filter.maskBits = in->maskBits;
	def.filter.groupIndex = (int)in->groupIndex;
	def.isSensor = in->isSensor;
	def.enableSensorEvents = in->enableSensorEvents;
	def.enableContactEvents = in->enableContactEvents;
	def.enableHitEvents = in->enableHitEvents;
	def.enableCustomFiltering = in->enableCustomFiltering;
	def.enablePreSolveEvents = in->enablePreSolveEvents;
	def.invokeContactCreation = in->invokeContactCreation;
	def.updateBodyMass = in->updateBodyMass;
	def.enableSpeculativeContact = in->enableSpeculativeContact;
	return def;
}

int32_t box3d_create_box_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* in,
	const box3d_surface_material* mats,
	int32_t matCount,
	float hx, float hy, float hz,
	float cx, float cy, float cz,
	float qx, float qy, float qz, float qw,
	uint64_t* outPackedShapeId
) {
	*outPackedShapeId = 0;
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}

	if (hx < box3d_min_box_half_extent() || hy < box3d_min_box_half_extent() || hz < box3d_min_box_half_extent()) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}

	// Pre-check volume and central inertia in double so b3MakeTransformedBoxHull
	// and b3ComputeHullMass cannot overflow float32 before validation runs.
	double dhx = (double)hx, dhy = (double)hy, dhz = (double)hz;
	double vol = 8.0 * dhx * dhy * dhz;
	double unitI = vol * (dhx * dhx + dhy * dhy + dhz * dhz) / 3.0;
	if (!isfinite(vol) || !isfinite(unitI) || vol > (double)FLT_MAX * 0.25 || unitI > (double)FLT_MAX * 0.25) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}

	b3Transform xf = {
		.p = { cx, cy, cz },
		.q = { { qx, qy, qz }, qw },
	};
	b3BoxHull box = b3MakeTransformedBoxHull(hx, hy, hz, xf);

	if (b3Body_GetType(bid) == b3_dynamicBody) {
		b3MassData extra = { 0 };
		bool hasPosDensity = in->density > 0.0f;
		if (hasPosDensity) {
			double dm = (double)in->density * vol;
			double dBoundI = (double)in->density * unitI;
			if (!isfinite(dm) || !isfinite(dBoundI) ||
			    dm > (double)FLT_MAX * 0.25 ||
			    dBoundI > (double)FLT_MAX * 0.25) {
				return BOX3D_STATUS_INVALID_GEOMETRY;
			}
			extra = b3ComputeHullMass(&box.base, in->density);
		}
		if (!box3d_validate_dynamic_body_mass(bid, &extra, hasPosDensity)) {
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}

	b3SurfaceMaterial matBuf[256];
	b3ShapeDef def = box3d_make_shape_def_full(in, mats, matCount, matBuf);
	b3ShapeId sid = b3CreateHullShape(bid, &def, &box.base);
	if (sid.index1 == 0) {
		return BOX3D_STATUS_INVALID_ID;
	}
	*outPackedShapeId = b3StoreShapeId(sid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_sphere_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* in,
	const box3d_surface_material* mats,
	int32_t matCount,
	float cx, float cy, float cz,
	float radius,
	uint64_t* outPackedShapeId
) {
	*outPackedShapeId = 0;
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}

	b3Sphere sphere = {
		.center = { cx, cy, cz },
		.radius = radius,
	};

	if (b3Body_GetType(bid) == b3_dynamicBody) {
		b3MassData extra = { 0 };
		bool hasPosDensity = in->density > 0.0f;
		if (hasPosDensity) {
			double dr = (double)radius;
			double vol = (4.0 / 3.0) * 3.14159265358979323846 * dr * dr * dr;
			double dm = (double)in->density * vol;
			double dI = 0.4 * dm * dr * dr;
			if (!isfinite(dm) || !isfinite(dI) ||
			    dm > (double)FLT_MAX * 0.25 ||
			    dI > (double)FLT_MAX * 0.25) {
				return BOX3D_STATUS_INVALID_GEOMETRY;
			}
			extra = b3ComputeSphereMass(&sphere, in->density);
		}
		if (!box3d_validate_dynamic_body_mass(bid, &extra, hasPosDensity)) {
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}

	b3SurfaceMaterial matBuf[256];
	b3ShapeDef def = box3d_make_shape_def_full(in, mats, matCount, matBuf);
	b3ShapeId sid = b3CreateSphereShape(bid, &def, &sphere);
	if (sid.index1 == 0) {
		return BOX3D_STATUS_INVALID_ID;
	}
	*outPackedShapeId = b3StoreShapeId(sid);
	return BOX3D_STATUS_OK;
}

static b3HullData** g_hulls = NULL;
static int32_t g_hullCap = 0;

static b3MeshData** g_meshes = NULL;
static int32_t g_meshCap = 0;

static b3HeightFieldData** g_heightFields = NULL;
static int32_t g_heightFieldCap = 0;

static bool box3d_grow_ptr_table(void*** table, int32_t* cap, int32_t minIndex) {
	if (minIndex < *cap) {
		return true;
	}
	int32_t nextCap = (*cap > 0) ? (*cap * 2) : 64;
	while (nextCap <= minIndex) {
		if (nextCap > INT32_MAX / 2) {
			return false;
		}
		nextCap *= 2;
	}
	void** grown = (void**)realloc(*table, (size_t)nextCap * sizeof(void*));
	if (grown == NULL) {
		return false;
	}
	memset(grown + *cap, 0, (size_t)(nextCap - *cap) * sizeof(void*));
	*table = grown;
	*cap = nextCap;
	return true;
}

static bool box3d_check_hull_mass_bounds(const b3HullData* hull, float density) {
	double dm = (double)density * (double)hull->volume;
	double traceI = (double)hull->centralInertia.cx.x +
	                (double)hull->centralInertia.cy.y +
	                (double)hull->centralInertia.cz.z;
	double dI = (double)density * traceI;
	return isfinite(dm) && isfinite(dI) && dm <= (double)FLT_MAX * 0.25 && dI <= (double)FLT_MAX * 0.25;
}

// Always validate built/transformed hulls even when Box3D is compiled with
// B3_ENABLE_VALIDATION == 0 (where b3IsValidHull is a no-op).
static bool box3d_validate_built_hull(const b3HullData* hull) {
	if (hull == NULL || hull->version != B3_HULL_VERSION) {
		return false;
	}
	int v = hull->vertexCount;
	int f = hull->faceCount;
	int he = hull->edgeCount;
	if (v < 4 || f < 4 || he < 12 || (he & 1) != 0) {
		return false;
	}
	if (v - (he / 2) + f != 2) {
		return false;
	}
	if (!b3IsValidFloat(hull->volume) || !(hull->volume > 0.0f) ||
	    !b3IsValidFloat(hull->surfaceArea) || !(hull->surfaceArea > 0.0f) ||
	    !b3IsValidFloat(hull->innerRadius) || !(hull->innerRadius >= 1.0e-4f) ||
	    !box3d_is_valid_vec3(hull->center) ||
	    !box3d_is_valid_matrix3(hull->centralInertia)) {
		return false;
	}
	const b3Plane* planes = b3GetHullPlanes(hull);
	if (planes == NULL) {
		return false;
	}
	for (int i = 0; i < f; ++i) {
		if (!box3d_is_valid_vec3(planes[i].normal) || !b3IsValidFloat(planes[i].offset)) {
			return false;
		}
		float sep = b3Dot(planes[i].normal, hull->center) - planes[i].offset;
		if (!b3IsValidFloat(sep) || !(sep < 0.0f)) {
			return false;
		}
	}
	return true;
}

int32_t box3d_create_capsule_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* in,
	const box3d_surface_material* mats,
	int32_t matCount,
	float c1x, float c1y, float c1z,
	float c2x, float c2y, float c2z,
	float radius,
	uint64_t* outPackedShapeId
) {
	*outPackedShapeId = 0;
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}

	b3Capsule cap = {
		.center1 = { c1x, c1y, c1z },
		.center2 = { c2x, c2y, c2z },
		.radius = radius,
	};

	if (b3Body_GetType(bid) == b3_dynamicBody) {
		b3MassData extra = { 0 };
		bool hasPosDensity = in->density > 0.0f;
		if (hasPosDensity) {
			double dr = (double)radius;
			double dx = (double)c2x - (double)c1x;
			double dy = (double)c2y - (double)c1y;
			double dz = (double)c2z - (double)c1z;
			double dh = sqrt(dx * dx + dy * dy + dz * dz);
			double pi = 3.14159265358979323846;
			double vol = (4.0 / 3.0) * pi * dr * dr * dr + pi * dr * dr * dh;
			double dm = (double)in->density * vol;
			double span = dh + 2.0 * dr;
			double dBoundI = dm * span * span;
			if (!isfinite(dm) || !isfinite(dBoundI) ||
			    dm > (double)FLT_MAX * 0.25 ||
			    dBoundI > (double)FLT_MAX * 0.25) {
				return BOX3D_STATUS_INVALID_GEOMETRY;
			}
			float lengthSqr = b3DistanceSquared(cap.center1, cap.center2);
			if (lengthSqr <= B3_LINEAR_SLOP * B3_LINEAR_SLOP) {
				b3Sphere sphere = { b3Lerp(cap.center1, cap.center2, 0.5f), cap.radius };
				extra = b3ComputeSphereMass(&sphere, in->density);
			} else {
				extra = b3ComputeCapsuleMass(&cap, in->density);
			}
		}
		if (!box3d_validate_dynamic_body_mass(bid, &extra, hasPosDensity)) {
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}

	b3SurfaceMaterial matBuf[256];
	b3ShapeDef def = box3d_make_shape_def_full(in, mats, matCount, matBuf);
	b3ShapeId sid = b3CreateCapsuleShape(bid, &def, &cap);
	if (sid.index1 == 0) {
		return BOX3D_STATUS_INVALID_ID;
	}
	*outPackedShapeId = b3StoreShapeId(sid);
	return BOX3D_STATUS_OK;
}

bool box3d_hull_build_at(int32_t slot, const box3d_vec3* points, int32_t pointCount, int32_t maxVertices) {
	if (slot < 0 || points == NULL || pointCount < 4 || maxVertices < 4) {
		return false;
	}
	if (!box3d_grow_ptr_table((void***)&g_hulls, &g_hullCap, slot)) {
		return false;
	}
	b3HullData* hull = b3CreateHull((const b3Vec3*)points, (int)pointCount, (int)maxVertices);
	if (!box3d_validate_built_hull(hull)) {
		if (hull != NULL) {
			b3DestroyHull(hull);
		}
		return false;
	}
	if (g_hulls[slot] != NULL) {
		b3DestroyHull(g_hulls[slot]);
	}
	g_hulls[slot] = hull;
	return true;
}

void box3d_hull_free_at(int32_t slot) {
	if (slot >= 0 && slot < g_hullCap && g_hulls[slot] != NULL) {
		b3DestroyHull(g_hulls[slot]);
		g_hulls[slot] = NULL;
	}
}

bool box3d_hull_get_stats(int32_t slot, int32_t* outVertexCount, int32_t* outFaceCount, float* outVolume) {
	if (slot < 0 || slot >= g_hullCap || g_hulls[slot] == NULL) {
		return false;
	}
	const b3HullData* h = g_hulls[slot];
	*outVertexCount = (int32_t)h->vertexCount;
	*outFaceCount = (int32_t)h->faceCount;
	*outVolume = h->volume;
	return true;
}

int32_t box3d_create_hull_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* in,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t hullSlot,
	uint64_t* outPackedShapeId
) {
	*outPackedShapeId = 0;
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (hullSlot < 0 || hullSlot >= g_hullCap || g_hulls[hullSlot] == NULL) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	const b3HullData* hull = g_hulls[hullSlot];

	if (b3Body_GetType(bid) == b3_dynamicBody) {
		b3MassData extra = { 0 };
		bool hasPosDensity = in->density > 0.0f;
		if (hasPosDensity) {
			if (!box3d_check_hull_mass_bounds(hull, in->density)) {
				return BOX3D_STATUS_INVALID_GEOMETRY;
			}
			extra = b3ComputeHullMass(hull, in->density);
		}
		if (!box3d_validate_dynamic_body_mass(bid, &extra, hasPosDensity)) {
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}

	b3SurfaceMaterial matBuf[256];
	b3ShapeDef def = box3d_make_shape_def_full(in, mats, matCount, matBuf);
	b3ShapeId sid = b3CreateHullShape(bid, &def, hull);
	if (sid.index1 == 0) {
		return BOX3D_STATUS_INVALID_ID;
	}
	*outPackedShapeId = b3StoreShapeId(sid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_create_transformed_hull_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* in,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t hullSlot,
	float ox, float oy, float oz,
	float qx, float qy, float qz, float qw,
	float sx, float sy, float sz,
	uint64_t* outPackedShapeId
) {
	*outPackedShapeId = 0;
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (hullSlot < 0 || hullSlot >= g_hullCap || g_hulls[hullSlot] == NULL) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}

	b3Transform xf = {
		.p = { ox, oy, oz },
		.q = { { qx, qy, qz }, qw },
	};
	b3Vec3 scale = { sx, sy, sz };
	b3HullData* baked = b3CloneAndTransformHull(g_hulls[hullSlot], xf, scale);
	if (!box3d_validate_built_hull(baked)) {
		if (baked != NULL) {
			b3DestroyHull(baked);
		}
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	{
		float localLimit = 1.0e5f * b3GetLengthUnitsPerMeter();
		b3AABB aabb = b3ComputeHullAABB(baked, b3Transform_identity);
		if (!box3d_is_valid_vec3(aabb.lowerBound) || !box3d_is_valid_vec3(aabb.upperBound) ||
		    fabsf(aabb.lowerBound.x) > localLimit || fabsf(aabb.lowerBound.y) > localLimit || fabsf(aabb.lowerBound.z) > localLimit ||
		    fabsf(aabb.upperBound.x) > localLimit || fabsf(aabb.upperBound.y) > localLimit || fabsf(aabb.upperBound.z) > localLimit) {
			b3DestroyHull(baked);
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}

	if (b3Body_GetType(bid) == b3_dynamicBody) {
		b3MassData extra = { 0 };
		bool hasPosDensity = in->density > 0.0f;
		if (hasPosDensity) {
			if (!box3d_check_hull_mass_bounds(baked, in->density)) {
				b3DestroyHull(baked);
				return BOX3D_STATUS_INVALID_GEOMETRY;
			}
			extra = b3ComputeHullMass(baked, in->density);
		}
		if (!box3d_validate_dynamic_body_mass(bid, &extra, hasPosDensity)) {
			b3DestroyHull(baked);
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}

	b3SurfaceMaterial matBuf[256];
	b3ShapeDef def = box3d_make_shape_def_full(in, mats, matCount, matBuf);
	b3ShapeId sid = b3CreateHullShape(bid, &def, baked);
	b3DestroyHull(baked);
	if (sid.index1 == 0) {
		return BOX3D_STATUS_INVALID_ID;
	}
	*outPackedShapeId = b3StoreShapeId(sid);
	return BOX3D_STATUS_OK;
}

bool box3d_mesh_build_at(
	int32_t slot,
	const box3d_vec3* vertices,
	int32_t vertexCount,
	const int32_t* indices,
	int32_t triangleCount,
	const uint8_t* materialIndices,
	float weldTolerance,
	bool weldVertices,
	bool useMedianSplit,
	bool identifyEdges,
	bool clockWiseWinding
) {
	if (slot < 0 || vertices == NULL || vertexCount < 3 || indices == NULL || triangleCount < 1) {
		return false;
	}
	for (int32_t i = 0; i < 3 * triangleCount; ++i) {
		if (indices[i] < 0 || indices[i] >= vertexCount) {
			return false;
		}
	}
	if (weldVertices && weldTolerance > 0.0f) {
		double cellSize = 2.0 * (double)weldTolerance;
		if (!(cellSize > 0.0) || !isfinite(cellSize)) {
			return false;
		}
		const double maxGrid = (double)(1LL << 50);
		if ((1.0 / cellSize) > maxGrid) {
			return false;
		}
		for (int32_t i = 0; i < vertexCount; ++i) {
			double gx = fabs((double)vertices[i].x) / cellSize;
			double gy = fabs((double)vertices[i].y) / cellSize;
			double gz = fabs((double)vertices[i].z) / cellSize;
			if (!isfinite(gx) || !isfinite(gy) || !isfinite(gz) ||
			    gx > maxGrid || gy > maxGrid || gz > maxGrid) {
				return false;
			}
		}
	}
	if (!box3d_grow_ptr_table((void***)&g_meshes, &g_meshCap, slot)) {
		return false;
	}
	b3MeshDef def = { 0 };
	def.vertices = (b3Vec3*)vertices;
	def.vertexCount = (int)vertexCount;
	def.indices = (int32_t*)indices;
	def.triangleCount = (int)triangleCount;
	def.materialIndices = (uint8_t*)materialIndices;
	def.weldTolerance = weldTolerance;
	def.weldVertices = weldVertices;
	def.useMedianSplit = useMedianSplit;
	def.identifyEdges = identifyEdges;
	def.clockWiseWinding = clockWiseWinding;

	b3MeshData* mesh = b3CreateMesh(&def, NULL, 0);
	if (mesh == NULL) {
		return false;
	}
	if (g_meshes[slot] != NULL) {
		b3DestroyMesh(g_meshes[slot]);
	}
	g_meshes[slot] = mesh;
	return true;
}

void box3d_mesh_free_at(int32_t slot) {
	if (slot >= 0 && slot < g_meshCap && g_meshes[slot] != NULL) {
		b3DestroyMesh(g_meshes[slot]);
		g_meshes[slot] = NULL;
	}
}

bool box3d_mesh_get_stats(int32_t slot, int32_t* outVertexCount, int32_t* outTriangleCount) {
	if (slot < 0 || slot >= g_meshCap || g_meshes[slot] == NULL) {
		return false;
	}
	const b3MeshData* m = g_meshes[slot];
	*outVertexCount = (int32_t)m->vertexCount;
	*outTriangleCount = (int32_t)m->triangleCount;
	return true;
}

int32_t box3d_create_mesh_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* in,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t meshSlot,
	float sx, float sy, float sz,
	uint64_t* outPackedShapeId
) {
	*outPackedShapeId = 0;
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (b3Body_GetType(bid) != b3_staticBody) {
		return BOX3D_STATUS_STATIC_REQUIRED;
	}
	if (meshSlot < 0 || meshSlot >= g_meshCap || g_meshes[meshSlot] == NULL) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	{
		const b3MeshData* m = g_meshes[meshSlot];
		double localLimit = 1.0e5 * (double)b3GetLengthUnitsPerMeter();
		double lx = fabs((double)m->bounds.lowerBound.x * (double)sx);
		double ly = fabs((double)m->bounds.lowerBound.y * (double)sy);
		double lz = fabs((double)m->bounds.lowerBound.z * (double)sz);
		double ux = fabs((double)m->bounds.upperBound.x * (double)sx);
		double uy = fabs((double)m->bounds.upperBound.y * (double)sy);
		double uz = fabs((double)m->bounds.upperBound.z * (double)sz);
		if (!isfinite(lx) || !isfinite(ly) || !isfinite(lz) ||
		    !isfinite(ux) || !isfinite(uy) || !isfinite(uz) ||
		    lx > localLimit || ly > localLimit || lz > localLimit ||
		    ux > localLimit || uy > localLimit || uz > localLimit) {
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}
	b3SurfaceMaterial matBuf[256];
	b3ShapeDef def = box3d_make_shape_def_full(in, mats, matCount, matBuf);
	b3ShapeId sid = b3CreateMeshShape(bid, &def, g_meshes[meshSlot], (b3Vec3){ sx, sy, sz });
	if (sid.index1 == 0) {
		return BOX3D_STATUS_INVALID_ID;
	}
	*outPackedShapeId = b3StoreShapeId(sid);
	return BOX3D_STATUS_OK;
}

bool box3d_height_field_build_at(
	int32_t slot,
	int32_t countX,
	int32_t countZ,
	const float* heights,
	const uint8_t* materialIndices,
	float sx, float sy, float sz,
	float minHeight,
	float maxHeight,
	bool clockwiseWinding
) {
	if (slot < 0 || countX < 2 || countZ < 2 || heights == NULL || minHeight > maxHeight) {
		return false;
	}
	if (!box3d_grow_ptr_table((void***)&g_heightFields, &g_heightFieldCap, slot)) {
		return false;
	}
	b3HeightFieldDef def = { 0 };
	def.heights = (float*)heights;
	def.materialIndices = (uint8_t*)materialIndices;
	def.scale = (b3Vec3){ sx, sy, sz };
	def.countX = (int)countX;
	def.countZ = (int)countZ;
	def.globalMinimumHeight = minHeight;
	def.globalMaximumHeight = maxHeight;
	def.clockwiseWinding = clockwiseWinding;

	b3HeightFieldData* hf = b3CreateHeightField(&def);
	if (hf == NULL) {
		return false;
	}
	if (g_heightFields[slot] != NULL) {
		b3DestroyHeightField(g_heightFields[slot]);
	}
	g_heightFields[slot] = hf;
	return true;
}

void box3d_height_field_free_at(int32_t slot) {
	if (slot >= 0 && slot < g_heightFieldCap && g_heightFields[slot] != NULL) {
		b3DestroyHeightField(g_heightFields[slot]);
		g_heightFields[slot] = NULL;
	}
}

bool box3d_height_field_get_counts(int32_t slot, int32_t* outCountX, int32_t* outCountZ) {
	if (slot < 0 || slot >= g_heightFieldCap || g_heightFields[slot] == NULL) {
		return false;
	}
	const b3HeightFieldData* hf = g_heightFields[slot];
	*outCountX = (int32_t)hf->columnCount;
	*outCountZ = (int32_t)hf->rowCount;
	return true;
}

int32_t box3d_create_height_field_shape(
	uint64_t packedBodyId,
	const box3d_shape_def* in,
	const box3d_surface_material* mats,
	int32_t matCount,
	int32_t hfSlot,
	uint64_t* outPackedShapeId
) {
	*outPackedShapeId = 0;
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (b3Body_GetType(bid) != b3_staticBody) {
		return BOX3D_STATUS_STATIC_REQUIRED;
	}
	if (hfSlot < 0 || hfSlot >= g_heightFieldCap || g_heightFields[hfSlot] == NULL) {
		return BOX3D_STATUS_INVALID_GEOMETRY;
	}
	b3SurfaceMaterial matBuf[256];
	b3ShapeDef def = box3d_make_shape_def_full(in, mats, matCount, matBuf);
	b3ShapeId sid = b3CreateHeightFieldShape(bid, &def, g_heightFields[hfSlot]);
	if (sid.index1 == 0) {
		return BOX3D_STATUS_INVALID_ID;
	}
	*outPackedShapeId = b3StoreShapeId(sid);
	return BOX3D_STATUS_OK;
}

int32_t box3d_destroy_shape(uint64_t packedShapeId, bool updateBodyMass) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return BOX3D_STATUS_INVALID_ID;
	}
	if (updateBodyMass) {
		b3BodyId bid = b3Shape_GetBody(sid);
		if (!b3Body_IsValid(bid)) {
			return BOX3D_STATUS_INVALID_ID;
		}
		if (!box3d_validate_dynamic_body_mass_ex(bid, NULL, false, sid)) {
			return BOX3D_STATUS_INVALID_GEOMETRY;
		}
	}
	b3DestroyShape(sid, updateBodyMass);
	return BOX3D_STATUS_OK;
}

bool box3d_shape_is_valid(uint64_t packedShapeId) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	return b3Shape_IsValid(sid);
}

bool box3d_shape_get_type(uint64_t packedShapeId, int32_t* outType) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outType = (int32_t)b3Shape_GetType(sid);
	return true;
}

bool box3d_shape_get_body(uint64_t packedShapeId, uint64_t* outPackedBodyId) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	b3BodyId bid = b3Shape_GetBody(sid);
	*outPackedBodyId = b3StoreBodyId(bid);
	return true;
}

bool box3d_shape_get_density(uint64_t packedShapeId, float* outDensity) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outDensity = b3Shape_GetDensity(sid);
	return true;
}

bool box3d_shape_get_friction(uint64_t packedShapeId, float* outFriction) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outFriction = b3Shape_GetFriction(sid);
	return true;
}

bool box3d_shape_set_friction(uint64_t packedShapeId, float friction) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	b3Shape_SetFriction(sid, friction);
	return true;
}

bool box3d_shape_get_restitution(uint64_t packedShapeId, float* outRestitution) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outRestitution = b3Shape_GetRestitution(sid);
	return true;
}

bool box3d_shape_set_restitution(uint64_t packedShapeId, float restitution) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	b3Shape_SetRestitution(sid, restitution);
	return true;
}

static inline box3d_body_handle box3d_make_body_handle(b3BodyId id, uint16_t worldGen) {
	if (id.index1 == 0) {
		return (box3d_body_handle){ 0 };
	}
	return (box3d_body_handle){
		.index1 = id.index1,
		.world0 = id.world0,
		.generation = id.generation,
		.worldGen = worldGen,
		.pad = 0,
	};
}

static inline box3d_shape_handle box3d_make_shape_handle(b3ShapeId id, uint16_t worldGen) {
	if (id.index1 == 0) {
		return (box3d_shape_handle){ 0 };
	}
	return (box3d_shape_handle){
		.index1 = id.index1,
		.world0 = id.world0,
		.generation = id.generation,
		.worldGen = worldGen,
		.pad = 0,
	};
}

static inline box3d_contact_handle box3d_make_contact_handle(b3ContactId id, uint16_t worldGen) {
	if (id.index1 == 0) {
		return (box3d_contact_handle){ 0 };
	}
	return (box3d_contact_handle){
		.index1 = id.index1,
		.world0 = id.world0,
		.worldGen = worldGen,
		.generation = id.generation,
	};
}

static void box3d_copy_manifold(box3d_manifold* dst, const b3Manifold* src) {
	memset(dst, 0, sizeof(*dst));
	int pc = src->pointCount;
	if (pc < 0) {
		pc = 0;
	} else if (pc > B3_MAX_MANIFOLD_POINTS) {
		pc = B3_MAX_MANIFOLD_POINTS;
	}
	for (int j = 0; j < pc; ++j) {
		const b3ManifoldPoint* sp = &src->points[j];
		box3d_manifold_point* dp = &dst->points[j];
		dp->anchorA = (box3d_vec3){ sp->anchorA.x, sp->anchorA.y, sp->anchorA.z };
		dp->anchorB = (box3d_vec3){ sp->anchorB.x, sp->anchorB.y, sp->anchorB.z };
		dp->separation = sp->separation;
		dp->baseSeparation = sp->baseSeparation;
		dp->normalImpulse = sp->normalImpulse;
		dp->totalNormalImpulse = sp->totalNormalImpulse;
		dp->normalVelocity = sp->normalVelocity;
		dp->featureId = sp->featureId;
		dp->triangleIndex = (int32_t)sp->triangleIndex;
		dp->persisted = sp->persisted ? 1u : 0u;
		dp->triangleFeature = sp->triangleFeature;
		dp->meshFlags = sp->meshFlags;
	}
	dst->normal = (box3d_vec3){ src->normal.x, src->normal.y, src->normal.z };
	dst->twistImpulse = src->twistImpulse;
	dst->frictionImpulse = (box3d_vec3){ src->frictionImpulse.x, src->frictionImpulse.y, src->frictionImpulse.z };
	dst->rollingImpulse = (box3d_vec3){ src->rollingImpulse.x, src->rollingImpulse.y, src->rollingImpulse.z };
	dst->pointCount = (int32_t)pc;
}

static void box3d_pack_contact_data_batch(
	const b3ContactData* contacts,
	int contactCount,
	uint16_t worldGen,
	box3d_contact_header* outHeaders, int32_t headerCap,
	box3d_manifold* outManifolds, int32_t manifoldCap,
	int32_t* outTotalContacts, int32_t* outTotalManifolds
) {
	int32_t totalManifolds = 0;
	for (int i = 0; i < contactCount; ++i) {
		const b3ContactData* cd = &contacts[i];
		int32_t mc = (cd->manifolds != NULL && cd->manifoldCount > 0) ? (int32_t)cd->manifoldCount : 0;
		if (outHeaders != NULL && i < headerCap) {
			outHeaders[i].contact = box3d_make_contact_handle(cd->contactId, worldGen);
			outHeaders[i].shapeA = box3d_make_shape_handle(cd->shapeIdA, worldGen);
			outHeaders[i].shapeB = box3d_make_shape_handle(cd->shapeIdB, worldGen);
			outHeaders[i].manifoldStart = totalManifolds;
			outHeaders[i].manifoldCount = mc;
		}
		if (outManifolds != NULL && mc > 0 && totalManifolds + mc <= manifoldCap) {
			for (int32_t m = 0; m < mc; ++m) {
				box3d_copy_manifold(&outManifolds[totalManifolds + m], &cd->manifolds[m]);
			}
		}
		totalManifolds += mc;
	}
	*outTotalContacts = (int32_t)contactCount;
	*outTotalManifolds = totalManifolds;
}

bool box3d_world_get_hit_event_threshold(uint32_t packedWorldId, float* outValue) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) {
		return false;
	}
	*outValue = b3World_GetHitEventThreshold(wid);
	return true;
}

bool box3d_world_set_hit_event_threshold(uint32_t packedWorldId, float value) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) {
		return false;
	}
	b3World_SetHitEventThreshold(wid, value);
	return true;
}

int32_t box3d_world_read_body_events(uint32_t packedWorldId, box3d_body_move_event* outEvents, int32_t capacity) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) {
		return -1;
	}
	b3BodyEvents ev = b3World_GetBodyEvents(wid);
	int32_t total = ev.moveCount > 0 ? (int32_t)ev.moveCount : 0;
	if (outEvents != NULL && capacity > 0 && total > 0) {
		int32_t n = total < capacity ? total : capacity;
		uint16_t worldGen = wid.generation;
		for (int32_t i = 0; i < n; ++i) {
			const b3BodyMoveEvent* src = &ev.moveEvents[i];
			box3d_body_move_event* dst = &outEvents[i];
			dst->transform.px = src->transform.p.x;
			dst->transform.py = src->transform.p.y;
			dst->transform.pz = src->transform.p.z;
			dst->transform.qx = src->transform.q.v.x;
			dst->transform.qy = src->transform.q.v.y;
			dst->transform.qz = src->transform.q.v.z;
			dst->transform.qw = src->transform.q.s;
			dst->body = box3d_make_body_handle(src->bodyId, worldGen);
			dst->fellAsleep = src->fellAsleep ? 1u : 0u;
			dst->pad[0] = 0;
			dst->pad[1] = 0;
			dst->pad[2] = 0;
		}
	}
	return total;
}

int64_t box3d_world_read_sensor_events(
	uint32_t packedWorldId,
	box3d_sensor_touch_event* outBegin, int32_t beginCap,
	box3d_sensor_touch_event* outEnd, int32_t endCap
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) {
		return -1;
	}
	b3SensorEvents ev = b3World_GetSensorEvents(wid);
	int32_t bTotal = ev.beginCount > 0 ? (int32_t)ev.beginCount : 0;
	int32_t eTotal = ev.endCount > 0 ? (int32_t)ev.endCount : 0;
	uint16_t worldGen = wid.generation;

	if (outBegin != NULL && beginCap > 0 && bTotal > 0) {
		int32_t n = bTotal < beginCap ? bTotal : beginCap;
		for (int32_t i = 0; i < n; ++i) {
			outBegin[i].sensorShape = box3d_make_shape_handle(ev.beginEvents[i].sensorShapeId, worldGen);
			outBegin[i].visitorShape = box3d_make_shape_handle(ev.beginEvents[i].visitorShapeId, worldGen);
		}
	}
	if (outEnd != NULL && endCap > 0 && eTotal > 0) {
		int32_t n = eTotal < endCap ? eTotal : endCap;
		for (int32_t i = 0; i < n; ++i) {
			outEnd[i].sensorShape = box3d_make_shape_handle(ev.endEvents[i].sensorShapeId, worldGen);
			outEnd[i].visitorShape = box3d_make_shape_handle(ev.endEvents[i].visitorShapeId, worldGen);
		}
	}
	return ((int64_t)bTotal << 32) | (int64_t)(uint32_t)eTotal;
}

box3d_contact_event_counts box3d_world_read_contact_events(
	uint32_t packedWorldId,
	box3d_contact_touch_event* outBegin, int32_t beginCap,
	box3d_contact_touch_event* outEnd, int32_t endCap,
	box3d_contact_hit_event* outHit, int32_t hitCap
) {
	b3WorldId wid = b3LoadWorldId(packedWorldId);
	if (!b3World_IsValid(wid)) {
		return (box3d_contact_event_counts){ 0 };
	}
	b3ContactEvents ev = b3World_GetContactEvents(wid);
	int32_t bTotal = ev.beginCount > 0 ? (int32_t)ev.beginCount : 0;
	int32_t eTotal = ev.endCount > 0 ? (int32_t)ev.endCount : 0;
	int32_t hTotal = ev.hitCount > 0 ? (int32_t)ev.hitCount : 0;
	uint16_t worldGen = wid.generation;

	if (outBegin != NULL && beginCap > 0 && bTotal > 0) {
		int32_t n = bTotal < beginCap ? bTotal : beginCap;
		for (int32_t i = 0; i < n; ++i) {
			outBegin[i].shapeA = box3d_make_shape_handle(ev.beginEvents[i].shapeIdA, worldGen);
			outBegin[i].shapeB = box3d_make_shape_handle(ev.beginEvents[i].shapeIdB, worldGen);
			outBegin[i].contact = box3d_make_contact_handle(ev.beginEvents[i].contactId, worldGen);
		}
	}
	if (outEnd != NULL && endCap > 0 && eTotal > 0) {
		int32_t n = eTotal < endCap ? eTotal : endCap;
		for (int32_t i = 0; i < n; ++i) {
			outEnd[i].shapeA = box3d_make_shape_handle(ev.endEvents[i].shapeIdA, worldGen);
			outEnd[i].shapeB = box3d_make_shape_handle(ev.endEvents[i].shapeIdB, worldGen);
			outEnd[i].contact = box3d_make_contact_handle(ev.endEvents[i].contactId, worldGen);
		}
	}
	if (outHit != NULL && hitCap > 0 && hTotal > 0) {
		int32_t n = hTotal < hitCap ? hTotal : hitCap;
		for (int32_t i = 0; i < n; ++i) {
			const b3ContactHitEvent* src = &ev.hitEvents[i];
			box3d_contact_hit_event* dst = &outHit[i];
			dst->shapeA = box3d_make_shape_handle(src->shapeIdA, worldGen);
			dst->shapeB = box3d_make_shape_handle(src->shapeIdB, worldGen);
			dst->contact = box3d_make_contact_handle(src->contactId, worldGen);
			dst->pointX = src->point.x;
			dst->pointY = src->point.y;
			dst->pointZ = src->point.z;
			dst->normalX = src->normal.x;
			dst->normalY = src->normal.y;
			dst->normalZ = src->normal.z;
			dst->approachSpeed = src->approachSpeed;
			dst->linVelAX = src->linearVelocityA.x;
			dst->linVelAY = src->linearVelocityA.y;
			dst->linVelAZ = src->linearVelocityA.z;
			dst->angVelAX = src->angularVelocityA.x;
			dst->angVelAY = src->angularVelocityA.y;
			dst->angVelAZ = src->angularVelocityA.z;
			dst->linVelBX = src->linearVelocityB.x;
			dst->linVelBY = src->linearVelocityB.y;
			dst->linVelBZ = src->linearVelocityB.z;
			dst->angVelBX = src->angularVelocityB.x;
			dst->angVelBY = src->angularVelocityB.y;
			dst->angVelBZ = src->angularVelocityB.z;
			dst->userMaterialIdA = src->userMaterialIdA;
			dst->userMaterialIdB = src->userMaterialIdB;
		}
	}
	return (box3d_contact_event_counts){
		.beginTotal = bTotal,
		.endTotal = eTotal,
		.hitTotal = hTotal,
		.ok = 1,
	};
}

bool box3d_body_enable_hit_events(uint64_t packedBodyId, bool enable) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	b3Body_EnableHitEvents(bid, enable);
	return true;
}

bool box3d_body_get_shape_count(uint64_t packedBodyId, int32_t* outCount) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	*outCount = (int32_t)b3Body_GetShapeCount(bid);
	return true;
}

int32_t box3d_body_read_shapes(uint64_t packedBodyId, uint16_t worldGen, box3d_shape_handle* outShapes, int32_t capacity) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return -1;
	}
	int count = b3Body_GetShapeCount(bid);
	if (count <= 0) {
		return 0;
	}
	if (outShapes == NULL || capacity <= 0) {
		return (int32_t)count;
	}
	int want = count < (int)capacity ? count : (int)capacity;
	b3ShapeId stackIds[32];
	b3ShapeId* ids = stackIds;
	if (want > 32) {
		ids = (b3ShapeId*)malloc((size_t)want * sizeof(b3ShapeId));
		if (ids == NULL) {
			return -1;
		}
	}
	int got = b3Body_GetShapes(bid, ids, want);
	for (int i = 0; i < got; ++i) {
		outShapes[i] = box3d_make_shape_handle(ids[i], worldGen);
	}
	if (ids != stackIds) {
		free(ids);
	}
	return (int32_t)count;
}

bool box3d_body_get_contact_capacity(uint64_t packedBodyId, int32_t* outCapacity) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return false;
	}
	*outCapacity = (int32_t)b3Body_GetContactCapacity(bid);
	return true;
}

int64_t box3d_body_read_contact_data(
	uint64_t packedBodyId,
	uint16_t worldGen,
	box3d_contact_header* outHeaders, int32_t headerCap,
	box3d_manifold* outManifolds, int32_t manifoldCap
) {
	b3BodyId bid = b3LoadBodyId(packedBodyId);
	if (!b3Body_IsValid(bid)) {
		return -1;
	}
	int cap = b3Body_GetContactCapacity(bid);
	if (cap <= 0) {
		return 0;
	}
	b3ContactData stackBuf[16];
	b3ContactData* buf = stackBuf;
	if (cap > 16) {
		buf = (b3ContactData*)malloc((size_t)cap * sizeof(b3ContactData));
		if (buf == NULL) {
			return -1;
		}
	}
	int got = b3Body_GetContactData(bid, buf, cap);
	int32_t totalContacts = 0, totalManifolds = 0;
	box3d_pack_contact_data_batch(buf, got, worldGen, outHeaders, headerCap, outManifolds, manifoldCap, &totalContacts, &totalManifolds);
	if (buf != stackBuf) {
		free(buf);
	}
	return ((int64_t)totalContacts << 32) | (int64_t)(uint32_t)totalManifolds;
}

bool box3d_shape_is_sensor(uint64_t packedShapeId, bool* outIsSensor) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outIsSensor = b3Shape_IsSensor(sid);
	return true;
}

bool box3d_shape_enable_sensor_events(uint64_t packedShapeId, bool enable) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	b3Shape_EnableSensorEvents(sid, enable);
	return true;
}

bool box3d_shape_are_sensor_events_enabled(uint64_t packedShapeId, bool* outEnabled) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outEnabled = b3Shape_AreSensorEventsEnabled(sid);
	return true;
}

bool box3d_shape_enable_contact_events(uint64_t packedShapeId, bool enable) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	b3Shape_EnableContactEvents(sid, enable);
	return true;
}

bool box3d_shape_are_contact_events_enabled(uint64_t packedShapeId, bool* outEnabled) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outEnabled = b3Shape_AreContactEventsEnabled(sid);
	return true;
}

bool box3d_shape_enable_hit_events(uint64_t packedShapeId, bool enable) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	b3Shape_EnableHitEvents(sid, enable);
	return true;
}

bool box3d_shape_are_hit_events_enabled(uint64_t packedShapeId, bool* outEnabled) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outEnabled = b3Shape_AreHitEventsEnabled(sid);
	return true;
}

bool box3d_shape_get_sensor_capacity(uint64_t packedShapeId, int32_t* outCapacity) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outCapacity = (int32_t)b3Shape_GetSensorCapacity(sid);
	return true;
}

int32_t box3d_shape_read_sensor_overlaps(uint64_t packedShapeId, uint16_t worldGen, box3d_shape_handle* outVisitors, int32_t capacity) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return -1;
	}
	int count = b3Shape_GetSensorCapacity(sid);
	if (count <= 0) {
		return 0;
	}
	if (outVisitors == NULL || capacity <= 0) {
		return (int32_t)count;
	}
	int want = count < (int)capacity ? count : (int)capacity;
	b3ShapeId stackIds[32];
	b3ShapeId* ids = stackIds;
	if (want > 32) {
		ids = (b3ShapeId*)malloc((size_t)want * sizeof(b3ShapeId));
		if (ids == NULL) {
			return -1;
		}
	}
	int got = b3Shape_GetSensorData(sid, ids, want);
	for (int i = 0; i < got; ++i) {
		outVisitors[i] = box3d_make_shape_handle(ids[i], worldGen);
	}
	if (ids != stackIds) {
		free(ids);
	}
	return (int32_t)count;
}

bool box3d_shape_get_contact_capacity(uint64_t packedShapeId, int32_t* outCapacity) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return false;
	}
	*outCapacity = (int32_t)b3Shape_GetContactCapacity(sid);
	return true;
}

int64_t box3d_shape_read_contact_data(
	uint64_t packedShapeId,
	uint16_t worldGen,
	box3d_contact_header* outHeaders, int32_t headerCap,
	box3d_manifold* outManifolds, int32_t manifoldCap
) {
	b3ShapeId sid = b3LoadShapeId(packedShapeId);
	if (!b3Shape_IsValid(sid)) {
		return -1;
	}
	int cap = b3Shape_GetContactCapacity(sid);
	if (cap <= 0) {
		return 0;
	}
	b3ContactData stackBuf[16];
	b3ContactData* buf = stackBuf;
	if (cap > 16) {
		buf = (b3ContactData*)malloc((size_t)cap * sizeof(b3ContactData));
		if (buf == NULL) {
			return -1;
		}
	}
	int got = b3Shape_GetContactData(sid, buf, cap);
	int32_t totalContacts = 0, totalManifolds = 0;
	box3d_pack_contact_data_batch(buf, got, worldGen, outHeaders, headerCap, outManifolds, manifoldCap, &totalContacts, &totalManifolds);
	if (buf != stackBuf) {
		free(buf);
	}
	return ((int64_t)totalContacts << 32) | (int64_t)(uint32_t)totalManifolds;
}

bool box3d_contact_is_valid(int32_t index1, uint16_t world0, uint32_t generation) {
	if (index1 <= 0) {
		return false;
	}
	b3ContactId cid = {
		.index1 = index1,
		.world0 = world0,
		.padding = 0,
		.generation = generation,
	};
	return b3Contact_IsValid(cid);
}

box3d_contact_data_result box3d_contact_read_data(
	int32_t index1, uint16_t world0, uint32_t generation,
	uint16_t worldGen,
	box3d_manifold* outManifolds, int32_t manifoldCap
) {
	if (index1 <= 0) {
		return (box3d_contact_data_result){ 0 };
	}
	b3ContactId cid = {
		.index1 = index1,
		.world0 = world0,
		.padding = 0,
		.generation = generation,
	};
	if (!b3Contact_IsValid(cid)) {
		return (box3d_contact_data_result){ 0 };
	}
	b3ContactData cd = b3Contact_GetData(cid);
	int32_t mc = (cd.manifolds != NULL && cd.manifoldCount > 0) ? (int32_t)cd.manifoldCount : 0;
	if (outManifolds != NULL && manifoldCap > 0 && mc > 0) {
		int32_t n = mc < manifoldCap ? mc : manifoldCap;
		for (int32_t i = 0; i < n; ++i) {
			box3d_copy_manifold(&outManifolds[i], &cd.manifolds[i]);
		}
	}
	return (box3d_contact_data_result){
		.shapeA = box3d_make_shape_handle(cd.shapeIdA, worldGen),
		.shapeB = box3d_make_shape_handle(cd.shapeIdB, worldGen),
		.totalManifolds = mc,
		.ok = 1,
	};
}

const b3HullData* box3d_get_hull_slot(int32_t slot) {
	if (slot < 0 || slot >= g_hullCap) {
		return NULL;
	}
	return g_hulls[slot];
}

bool box3d_put_hull_slot(int32_t slot, b3HullData* hull) {
	if (slot < 0 || hull == NULL || !box3d_validate_built_hull(hull)) {
		if (hull != NULL) {
			b3DestroyHull(hull);
		}
		return false;
	}
	if (!box3d_grow_ptr_table((void***)&g_hulls, &g_hullCap, slot)) {
		b3DestroyHull(hull);
		return false;
	}
	if (g_hulls[slot] != NULL) {
		b3DestroyHull(g_hulls[slot]);
	}
	g_hulls[slot] = hull;
	return true;
}

const b3MeshData* box3d_get_mesh_slot(int32_t slot) {
	if (slot < 0 || slot >= g_meshCap) {
		return NULL;
	}
	return g_meshes[slot];
}

bool box3d_put_mesh_slot(int32_t slot, b3MeshData* mesh) {
	if (slot < 0 || mesh == NULL) {
		return false;
	}
	if (!box3d_grow_ptr_table((void***)&g_meshes, &g_meshCap, slot)) {
		b3DestroyMesh(mesh);
		return false;
	}
	if (g_meshes[slot] != NULL) {
		b3DestroyMesh(g_meshes[slot]);
	}
	g_meshes[slot] = mesh;
	return true;
}

const b3HeightFieldData* box3d_get_hf_slot(int32_t slot) {
	if (slot < 0 || slot >= g_heightFieldCap) {
		return NULL;
	}
	return g_heightFields[slot];
}

bool box3d_put_hf_slot(int32_t slot, b3HeightFieldData* hf) {
	if (slot < 0 || hf == NULL) {
		return false;
	}
	if (!box3d_grow_ptr_table((void***)&g_heightFields, &g_heightFieldCap, slot)) {
		b3DestroyHeightField(hf);
		return false;
	}
	if (g_heightFields[slot] != NULL) {
		b3DestroyHeightField(g_heightFields[slot]);
	}
	g_heightFields[slot] = hf;
	return true;
}

bool box3d_validate_built_hull_data(const b3HullData* hull) {
	return box3d_validate_built_hull(hull);
}

bool box3d_check_hull_mass_bounds_public(const b3HullData* hull, float density) {
	return box3d_check_hull_mass_bounds(hull, density);
}

bool box3d_validate_dynamic_body_mass_public(b3BodyId bid, const b3MassData* extra, bool extraHasPosDensity, b3ShapeId excludeShape) {
	return box3d_validate_dynamic_body_mass_ex(bid, extra, extraHasPosDensity, excludeShape);
}

bool box3d_is_invertible_inertia_public(b3Matrix3 inertia, b3Quat bodyRot) {
	return box3d_is_invertible_inertia_float(inertia, bodyRot);
}

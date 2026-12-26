// SPDX-License-Identifier: MIT
#pragma once

#include <stdbool.h>
#include <stdint.h>

// Property operation codes for box3d_joint_{get,set}_{bool,f32,f32x2,vec3,quat}.
enum {
	// BOOL ops
	BOX3D_JOP_BOOL_COLLIDE_CONNECTED      = 1,
	BOX3D_JOP_BOOL_IS_AWAKE               = 2, // read-only
	BOX3D_JOP_BOOL_DIST_SPRING            = 10,
	BOX3D_JOP_BOOL_DIST_LIMIT             = 11,
	BOX3D_JOP_BOOL_DIST_MOTOR             = 12,
	BOX3D_JOP_BOOL_PRIS_SPRING            = 20,
	BOX3D_JOP_BOOL_PRIS_LIMIT             = 21,
	BOX3D_JOP_BOOL_PRIS_MOTOR             = 22,
	BOX3D_JOP_BOOL_REV_SPRING             = 30,
	BOX3D_JOP_BOOL_REV_LIMIT              = 31,
	BOX3D_JOP_BOOL_REV_MOTOR              = 32,
	BOX3D_JOP_BOOL_SPH_CONE_LIMIT         = 40,
	BOX3D_JOP_BOOL_SPH_TWIST_LIMIT        = 41,
	BOX3D_JOP_BOOL_SPH_SPRING             = 42,
	BOX3D_JOP_BOOL_SPH_MOTOR              = 43,
	BOX3D_JOP_BOOL_WHEEL_SUSPENSION       = 50,
	BOX3D_JOP_BOOL_WHEEL_SUSPENSION_LIMIT = 51,
	BOX3D_JOP_BOOL_WHEEL_SPIN_MOTOR       = 52,
	BOX3D_JOP_BOOL_WHEEL_STEERING         = 53,
	BOX3D_JOP_BOOL_WHEEL_STEERING_LIMIT   = 54,
	BOX3D_JOP_BOOL_MLOCK_LINEAR_X         = 60,
	BOX3D_JOP_BOOL_MLOCK_LINEAR_Y         = 61,
	BOX3D_JOP_BOOL_MLOCK_LINEAR_Z         = 62,
	BOX3D_JOP_BOOL_MLOCK_ANGULAR_XY       = 63,
	BOX3D_JOP_BOOL_TIRE_SATURATED         = 70, // read-only

	// F32 ops
	BOX3D_JOP_F32_LINEAR_SEPARATION       = 1,
	BOX3D_JOP_F32_ANGULAR_SEPARATION      = 2,
	BOX3D_JOP_F32_FORCE_THRESHOLD         = 3,
	BOX3D_JOP_F32_TORQUE_THRESHOLD        = 4,
	BOX3D_JOP_F32_PARALLEL_HERTZ          = 10,
	BOX3D_JOP_F32_PARALLEL_DAMPING        = 11,
	BOX3D_JOP_F32_PARALLEL_MAX_TORQUE     = 12,
	BOX3D_JOP_F32_DIST_LENGTH             = 20,
	BOX3D_JOP_F32_DIST_HERTZ              = 21,
	BOX3D_JOP_F32_DIST_DAMPING            = 22,
	BOX3D_JOP_F32_DIST_MIN_LENGTH         = 23,
	BOX3D_JOP_F32_DIST_MAX_LENGTH         = 24,
	BOX3D_JOP_F32_DIST_CURRENT_LENGTH     = 25,
	BOX3D_JOP_F32_DIST_MOTOR_SPEED        = 26,
	BOX3D_JOP_F32_DIST_MAX_MOTOR_FORCE    = 27,
	BOX3D_JOP_F32_DIST_MOTOR_FORCE        = 28,
	BOX3D_JOP_F32_MOTOR_MAX_VEL_FORCE     = 30,
	BOX3D_JOP_F32_MOTOR_MAX_VEL_TORQUE    = 31,
	BOX3D_JOP_F32_MOTOR_LIN_HERTZ         = 32,
	BOX3D_JOP_F32_MOTOR_LIN_DAMPING       = 33,
	BOX3D_JOP_F32_MOTOR_ANG_HERTZ         = 34,
	BOX3D_JOP_F32_MOTOR_ANG_DAMPING       = 35,
	BOX3D_JOP_F32_MOTOR_MAX_SPRING_FORCE  = 36,
	BOX3D_JOP_F32_MOTOR_MAX_SPRING_TORQUE = 37,
	BOX3D_JOP_F32_PRIS_HERTZ              = 40,
	BOX3D_JOP_F32_PRIS_DAMPING            = 41,
	BOX3D_JOP_F32_PRIS_TARGET_TRANS       = 42,
	BOX3D_JOP_F32_PRIS_LOWER_LIMIT        = 43,
	BOX3D_JOP_F32_PRIS_UPPER_LIMIT        = 44,
	BOX3D_JOP_F32_PRIS_MOTOR_SPEED        = 45,
	BOX3D_JOP_F32_PRIS_MAX_MOTOR_FORCE    = 46,
	BOX3D_JOP_F32_PRIS_MOTOR_FORCE        = 47,
	BOX3D_JOP_F32_PRIS_TRANSLATION        = 48,
	BOX3D_JOP_F32_PRIS_SPEED              = 49,
	BOX3D_JOP_F32_REV_HERTZ               = 50,
	BOX3D_JOP_F32_REV_DAMPING             = 51,
	BOX3D_JOP_F32_REV_TARGET_ANGLE        = 52,
	BOX3D_JOP_F32_REV_ANGLE               = 53,
	BOX3D_JOP_F32_REV_LOWER_LIMIT         = 54,
	BOX3D_JOP_F32_REV_UPPER_LIMIT         = 55,
	BOX3D_JOP_F32_REV_MOTOR_SPEED         = 56,
	BOX3D_JOP_F32_REV_MOTOR_TORQUE        = 57,
	BOX3D_JOP_F32_REV_MAX_MOTOR_TORQUE    = 58,
	BOX3D_JOP_F32_REV_MAX_SPRING_TORQUE   = 59,
	BOX3D_JOP_F32_SPH_CONE_LIMIT          = 60,
	BOX3D_JOP_F32_SPH_CONE_ANGLE          = 61,
	BOX3D_JOP_F32_SPH_LOWER_TWIST         = 62,
	BOX3D_JOP_F32_SPH_UPPER_TWIST         = 63,
	BOX3D_JOP_F32_SPH_TWIST_ANGLE         = 64,
	BOX3D_JOP_F32_SPH_HERTZ               = 65,
	BOX3D_JOP_F32_SPH_DAMPING             = 66,
	BOX3D_JOP_F32_SPH_MAX_MOTOR_TORQUE    = 67,
	BOX3D_JOP_F32_WELD_LIN_HERTZ          = 70,
	BOX3D_JOP_F32_WELD_LIN_DAMPING        = 71,
	BOX3D_JOP_F32_WELD_ANG_HERTZ          = 72,
	BOX3D_JOP_F32_WELD_ANG_DAMPING        = 73,
	BOX3D_JOP_F32_WHEEL_SUSP_HERTZ        = 80,
	BOX3D_JOP_F32_WHEEL_SUSP_DAMPING      = 81,
	BOX3D_JOP_F32_WHEEL_LOWER_SUSP        = 82,
	BOX3D_JOP_F32_WHEEL_UPPER_SUSP        = 83,
	BOX3D_JOP_F32_WHEEL_SPIN_MOTOR_SPEED  = 84,
	BOX3D_JOP_F32_WHEEL_MAX_SPIN_TORQUE   = 85,
	BOX3D_JOP_F32_WHEEL_SPIN_SPEED        = 86,
	BOX3D_JOP_F32_WHEEL_SPIN_TORQUE       = 87,
	BOX3D_JOP_F32_WHEEL_STEER_HERTZ       = 88,
	BOX3D_JOP_F32_WHEEL_STEER_DAMPING     = 89,
	BOX3D_JOP_F32_WHEEL_MAX_STEER_TORQUE  = 90,
	BOX3D_JOP_F32_WHEEL_LOWER_STEER       = 91,
	BOX3D_JOP_F32_WHEEL_UPPER_STEER       = 92,
	BOX3D_JOP_F32_WHEEL_TARGET_STEER      = 93,
	BOX3D_JOP_F32_WHEEL_STEER_ANGLE       = 94,
	BOX3D_JOP_F32_WHEEL_STEER_TORQUE      = 95,
	BOX3D_JOP_F32_MOVER_MAX_VEL_FORCE     = 100,
	BOX3D_JOP_F32_POGO_REST_LENGTH        = 110,
	BOX3D_JOP_F32_POGO_HERTZ              = 111,
	BOX3D_JOP_F32_POGO_DAMPING            = 112,
	BOX3D_JOP_F32_POGO_MAX_TENSION        = 113,
	BOX3D_JOP_F32_POGO_MAX_COMPRESSION    = 114,
	BOX3D_JOP_F32_POGO_CURRENT_LENGTH     = 115, // read-only
	BOX3D_JOP_F32_POGO_CURRENT_SPEED      = 116, // read-only
	BOX3D_JOP_F32_POGO_IMPULSE            = 117, // read-only
	BOX3D_JOP_F32_TIRE_BRAKE_FORCE        = 120,
	BOX3D_JOP_F32_TIRE_SUSP_LENGTH        = 121, // read-only
	BOX3D_JOP_F32_TIRE_NORMAL_FORCE       = 122, // read-only
	BOX3D_JOP_F32_TIRE_LATERAL_FORCE      = 123, // read-only
	BOX3D_JOP_F32_TIRE_ROLLING_FORCE      = 124, // read-only
	BOX3D_JOP_F32_TIRE_SUSP_IMPULSE       = 125, // read-only
	BOX3D_JOP_F32_TIRE_STOP_IMPULSE       = 126, // read-only
	BOX3D_JOP_F32_TIRE_LATERAL_IMPULSE    = 127, // read-only
	BOX3D_JOP_F32_TIRE_ROLLING_IMPULSE    = 128, // read-only

	// F32X2 ops
	BOX3D_JOP_F32X2_CONSTRAINT_TUNING       = 1,
	BOX3D_JOP_F32X2_DIST_SPRING_FORCE_RANGE = 10,
	BOX3D_JOP_F32X2_DIST_LENGTH_RANGE       = 11,
	BOX3D_JOP_F32X2_PRIS_LIMITS             = 20,
	BOX3D_JOP_F32X2_REV_LIMITS              = 30,
	BOX3D_JOP_F32X2_SPH_TWIST_LIMITS        = 40,
	BOX3D_JOP_F32X2_WHEEL_SUSP_LIMITS       = 50,
	BOX3D_JOP_F32X2_WHEEL_STEER_LIMITS      = 51,

	// VEC3 ops
	BOX3D_JOP_VEC3_CONSTRAINT_FORCE   = 1,
	BOX3D_JOP_VEC3_CONSTRAINT_TORQUE  = 2,
	BOX3D_JOP_VEC3_MOTOR_LIN_VEL      = 10,
	BOX3D_JOP_VEC3_MOTOR_ANG_VEL      = 11,
	BOX3D_JOP_VEC3_SPH_MOTOR_VEL      = 20,
	BOX3D_JOP_VEC3_SPH_MOTOR_TORQUE   = 21,
	BOX3D_JOP_VEC3_MOVER_LIN_VEL      = 30,
	BOX3D_JOP_VEC3_POGO_NORMAL        = 40,
	BOX3D_JOP_VEC3_TIRE_NORMAL        = 50, // read-only

	// QUAT ops
	BOX3D_JOP_QUAT_SPH_TARGET_ROT = 1,
};

typedef struct box3d_joint_base_def {
	uint64_t packedBodyA;
	uint64_t packedBodyB;
	float frameAPX, frameAPY, frameAPZ;
	float frameAQX, frameAQY, frameAQZ, frameAQW;
	float frameBPX, frameBPY, frameBPZ;
	float frameBQX, frameBQY, frameBQZ, frameBQW;
	float forceThreshold;
	float torqueThreshold;
	float constraintHertz;
	float constraintDampingRatio;
	float drawScale;
	int32_t collideConnected;
} box3d_joint_base_def;

_Static_assert(sizeof(box3d_joint_base_def) == 96, "box3d_joint_base_def size mismatch");

typedef struct box3d_parallel_joint_def {
	box3d_joint_base_def base;
	float hertz;
	float dampingRatio;
	float maxTorque;
	float pad;
} box3d_parallel_joint_def;

_Static_assert(sizeof(box3d_parallel_joint_def) == 112, "box3d_parallel_joint_def size mismatch");

typedef struct box3d_distance_joint_def {
	box3d_joint_base_def base;
	float length;
	float lowerSpringForce;
	float upperSpringForce;
	float hertz;
	float dampingRatio;
	float minLength;
	float maxLength;
	float maxMotorForce;
	float motorSpeed;
	int32_t enableSpring;
	int32_t enableLimit;
	int32_t enableMotor;
} box3d_distance_joint_def;

_Static_assert(sizeof(box3d_distance_joint_def) == 144, "box3d_distance_joint_def size mismatch");

typedef struct box3d_motor_joint_def {
	box3d_joint_base_def base;
	float linVelX, linVelY, linVelZ;
	float maxVelocityForce;
	float angVelX, angVelY, angVelZ;
	float maxVelocityTorque;
	float linearHertz;
	float linearDampingRatio;
	float maxSpringForce;
	float angularHertz;
	float angularDampingRatio;
	float maxSpringTorque;
} box3d_motor_joint_def;

_Static_assert(sizeof(box3d_motor_joint_def) == 152, "box3d_motor_joint_def size mismatch");

typedef struct box3d_prismatic_joint_def {
	box3d_joint_base_def base;
	float hertz;
	float dampingRatio;
	float targetTranslation;
	float lowerTranslation;
	float upperTranslation;
	float maxMotorForce;
	float motorSpeed;
	int32_t enableSpring;
	int32_t enableLimit;
	int32_t enableMotor;
} box3d_prismatic_joint_def;

_Static_assert(sizeof(box3d_prismatic_joint_def) == 136, "box3d_prismatic_joint_def size mismatch");

typedef struct box3d_revolute_joint_def {
	box3d_joint_base_def base;
	float targetAngle;
	float hertz;
	float dampingRatio;
	float lowerAngle;
	float upperAngle;
	float maxMotorTorque;
	float motorSpeed;
	int32_t enableSpring;
	int32_t enableLimit;
	int32_t enableMotor;
	float maxSpringTorque;
	int32_t pad;
} box3d_revolute_joint_def;

_Static_assert(sizeof(box3d_revolute_joint_def) == 144, "box3d_revolute_joint_def size mismatch");

typedef struct box3d_spherical_joint_def {
	box3d_joint_base_def base;
	float hertz;
	float dampingRatio;
	float targetRotX, targetRotY, targetRotZ, targetRotW;
	float coneAngle;
	float lowerTwistAngle;
	float upperTwistAngle;
	float maxMotorTorque;
	float motorVelX, motorVelY, motorVelZ;
	int32_t enableSpring;
	int32_t enableConeLimit;
	int32_t enableTwistLimit;
	int32_t enableMotor;
	int32_t pad;
} box3d_spherical_joint_def;

_Static_assert(sizeof(box3d_spherical_joint_def) == 168, "box3d_spherical_joint_def size mismatch");

typedef struct box3d_weld_joint_def {
	box3d_joint_base_def base;
	float linearHertz;
	float angularHertz;
	float linearDampingRatio;
	float angularDampingRatio;
} box3d_weld_joint_def;

_Static_assert(sizeof(box3d_weld_joint_def) == 112, "box3d_weld_joint_def size mismatch");

typedef struct box3d_wheel_joint_def {
	box3d_joint_base_def base;
	float suspensionHertz;
	float suspensionDampingRatio;
	float lowerSuspensionLimit;
	float upperSuspensionLimit;
	float maxSpinTorque;
	float spinSpeed;
	float steeringHertz;
	float steeringDampingRatio;
	float targetSteeringAngle;
	float maxSteeringTorque;
	float lowerSteeringLimit;
	float upperSteeringLimit;
	int32_t enableSuspensionSpring;
	int32_t enableSuspensionLimit;
	int32_t enableSpinMotor;
	int32_t enableSteering;
	int32_t enableSteeringLimit;
	int32_t pad;
} box3d_wheel_joint_def;

_Static_assert(sizeof(box3d_wheel_joint_def) == 168, "box3d_wheel_joint_def size mismatch");

typedef struct box3d_motion_lock_joint_def {
	box3d_joint_base_def base;
	int32_t lockLinearX;
	int32_t lockLinearY;
	int32_t lockLinearZ;
	int32_t lockAngularXY;
} box3d_motion_lock_joint_def;

_Static_assert(sizeof(box3d_motion_lock_joint_def) == 112, "box3d_motion_lock_joint_def size mismatch");

typedef struct box3d_mover_joint_def {
	box3d_joint_base_def base;
	float linVelX, linVelY, linVelZ;
	float maxForce;
} box3d_mover_joint_def;

_Static_assert(sizeof(box3d_mover_joint_def) == 112, "box3d_mover_joint_def size mismatch");

typedef struct box3d_pogo_joint_def {
	box3d_joint_base_def base;
	float normalX, normalY, normalZ;
	float hertz;
	float dampingRatio;
	float restLength;
	float maxTensionForce;
	float maxCompressionForce;
	float impulse;
	float velocity;
} box3d_pogo_joint_def;

_Static_assert(sizeof(box3d_pogo_joint_def) == 136, "box3d_pogo_joint_def size mismatch");

typedef struct box3d_tire_joint_def {
	box3d_joint_base_def base;
	float normalX, normalY, normalZ;
	float radius;
	float halfWidth;
	float maxSuspensionLength;
	float restLength;
	float suspensionHertz;
	float suspensionDampingRatio;
	float bumpDampingRatio;
	float maxSuspensionForce;
	float bumpStopHertz;
	float bumpStopDampingRatio;
	float lateralFriction;
	float rollingFriction;
	float rollingResistance;
	float brakeForce;
	float tireForceHeight;
	float suspensionImpulse;
	float stopImpulse;
	float lateralImpulse;
	float rollingImpulse;
} box3d_tire_joint_def;

_Static_assert(sizeof(box3d_tire_joint_def) == 184, "box3d_tire_joint_def size mismatch");

// Joint creation (status == BOX3D_STATUS_OK on success)
int32_t box3d_create_parallel_joint(uint32_t packedWorldId, const box3d_parallel_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_distance_joint(uint32_t packedWorldId, const box3d_distance_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_filter_joint(uint32_t packedWorldId, const box3d_joint_base_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_motor_joint(uint32_t packedWorldId, const box3d_motor_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_prismatic_joint(uint32_t packedWorldId, const box3d_prismatic_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_revolute_joint(uint32_t packedWorldId, const box3d_revolute_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_spherical_joint(uint32_t packedWorldId, const box3d_spherical_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_weld_joint(uint32_t packedWorldId, const box3d_weld_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_wheel_joint(uint32_t packedWorldId, const box3d_wheel_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_motion_lock_joint(uint32_t packedWorldId, const box3d_motion_lock_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_mover_joint(uint32_t packedWorldId, const box3d_mover_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_pogo_joint(uint32_t packedWorldId, const box3d_pogo_joint_def* def, uint64_t* outPackedJointId);
int32_t box3d_create_tire_joint(uint32_t packedWorldId, const box3d_tire_joint_def* def, uint64_t* outPackedJointId);

// Common Joint operations
bool box3d_destroy_joint(uint64_t packedJointId, bool wakeAttached);
bool box3d_joint_is_valid(uint64_t packedJointId);
int32_t box3d_joint_get_type(uint64_t packedJointId, int32_t* outType);
int32_t box3d_joint_get_body_a(uint64_t packedJointId, uint64_t* outPackedBody);
int32_t box3d_joint_get_body_b(uint64_t packedJointId, uint64_t* outPackedBody);
int32_t box3d_joint_get_local_frame(uint64_t packedJointId, bool isB, float* px, float* py, float* pz, float* qx, float* qy, float* qz, float* qw);
int32_t box3d_joint_set_local_frame(uint64_t packedJointId, bool isB, float px, float py, float pz, float qx, float qy, float qz, float qw);
int32_t box3d_joint_wake_bodies(uint64_t packedJointId);

// TireJoint contact update: (px, py, pz) is the contact point in bodyA's local frame and (nx, ny, nz) the
// unit contact normal in world space (b3TireJoint_SetContact).
int32_t box3d_joint_tire_set_contact(uint64_t packedJointId, float px, float py, float pz, float nx, float ny, float nz);

// Unified type-checked Joint property accessors (pass expectedType < 0 for common Joint properties)
int32_t box3d_joint_get_bool(uint64_t packedJointId, int32_t expectedType, int32_t op, bool* out);
int32_t box3d_joint_set_bool(uint64_t packedJointId, int32_t expectedType, int32_t op, bool val);
int32_t box3d_joint_get_f32(uint64_t packedJointId, int32_t expectedType, int32_t op, float* out);
int32_t box3d_joint_set_f32(uint64_t packedJointId, int32_t expectedType, int32_t op, float val);
int32_t box3d_joint_get_f32x2(uint64_t packedJointId, int32_t expectedType, int32_t op, float* outA, float* outB);
int32_t box3d_joint_set_f32x2(uint64_t packedJointId, int32_t expectedType, int32_t op, float a, float b);
int32_t box3d_joint_get_vec3(uint64_t packedJointId, int32_t expectedType, int32_t op, box3d_vec3* out);
int32_t box3d_joint_set_vec3(uint64_t packedJointId, int32_t expectedType, int32_t op, float x, float y, float z);
int32_t box3d_joint_get_quat(uint64_t packedJointId, int32_t expectedType, int32_t op, float* ox, float* oy, float* oz, float* ow);
int32_t box3d_joint_set_quat(uint64_t packedJointId, int32_t expectedType, int32_t op, float x, float y, float z, float w);

// World JointEvents & Body Joints enumeration
bool box3d_world_get_joint_event_count(uint32_t packedWorldId, int32_t* outCount);
int32_t box3d_world_read_joint_events(uint32_t packedWorldId, uint64_t* dstPackedJointIds, int32_t maxCount);
bool box3d_body_get_joint_count(uint64_t packedBodyId, int32_t* outCount);
int32_t box3d_body_get_joints(uint64_t packedBodyId, uint64_t* dstPackedJointIds, int32_t maxCount);

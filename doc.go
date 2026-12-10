// Package box3d provides an idiomatic Go binding to Erin Catto's Box3D C17
// rigid-body physics engine.
//
// Units and coordinate conventions follow Box3D: meters, kilograms, seconds,
// and radians in a right-handed coordinate system with no hard-coded up axis.
// Set WorldDef.Gravity to Vec3{Z: -9.81} for Z-up worlds or Vec3{Y: -9.81} for
// Y-up worlds.
//
// World, Body, Shape, Joint, and Contact are small, pointer-free value handles
// carrying generation counters. All handle validity and floating-point bounds
// checks happen at the Go boundary and return Go errors rather than relying on
// C assertions. Worlds must be explicitly released with World.Destroy when no
// longer needed.
//
// Concurrency: NewWorld, World.Destroy, and reusable collision asset pools
// (Hull, Mesh, HeightField, Compound) are safe for concurrent use across
// goroutines, and distinct World instances may be stepped concurrently on
// separate goroutines. A single World instance (and its bodies, shapes, and
// joints) must not be mutated or stepped concurrently from multiple goroutines;
// read-only spatial queries on the same World are safe concurrently only when
// World.Step and world mutations are not running on it.
//
// Large-world double precision: build with -tags=box3d_double to widen PosScalar
// (Pos and world Transform.P) to float64 and HugeCoord to 1.0e9 m (matching
// Box3D's BOX3D_DOUBLE_PRECISION mode).
package box3d

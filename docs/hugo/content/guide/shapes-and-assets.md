---
title: "Shapes, hulls, meshes & height fields"
weight: 30
---

# Shapes, hulls, meshes & height fields

Every collision shape is attached to a `Body` using a `ShapeDef` initialized from `box3d.DefaultShapeDef()`.

## Materials and collision filtering

`ShapeDef` configures surface response, density, filtering, and opt-in events:

| Field | Default | Valid range & notes |
| :--- | :--- | :--- |
| `Friction` | `0.6` | `[0, 1e6]` Coulomb dry friction |
| `Restitution` | `0.0` | `[0, 1]` bounce coefficient (`1.0` = perfectly elastic) |
| `RollingResistance` | `0.0` | `[0, 1e6]` rolling resistance for spheres and capsules |
| `TangentVelocity` | `(0, 0, 0)` | Local conveyor-belt surface velocity projected onto contacts |
| `UserMaterialID` | `0` | Arbitrary `uint64` surfaced on ray hits and `ContactHitEvent`s |
| `Density` | `1000.0` | `[0, 1e12]` kg/m³ (`0` contributes zero mass on dynamic bodies) |
| `Filter` | `DefaultFilter()` | `CategoryBits`, `MaskBits` (`uint64`), and `GroupIndex` (`int32`) |
| `IsSensor` | `false` | Non-solid overlap detector (generates no contact impulses) |

`Shape.Friction` / `SetFriction` and `Shape.Restitution` / `SetRestitution` can inspect or adjust material coefficients on live shapes at runtime.

## Analytic primitives: `Box`, `Sphere`, `Capsule`

```go
// Axis-aligned or locally rotated/offset box (half-extents >= box3d.MinBoxHalfExtent = 0.001 m).
crateShape, err := body.CreateBoxShape(sdef, box3d.Box{
	HalfExtents: box3d.Vec3{X: 0.6, Y: 0.4, Z: 0.3},
	Center:      box3d.Vec3{Z: 0.3},
	Rotation:    box3d.IdentityQuat(), // zero Quat also defaults to IdentityQuat()
})

// Sphere (radius >= 1e-4 m).
ballShape, err := body.CreateSphereShape(sdef, box3d.Sphere{
	Center: box3d.Vec3{},
	Radius: 0.5,
})

// Capsule defined by two segment endpoints (halfSegment = 0.6 m) and radius = 0.25 m (>= 1e-4 m).
pillShape, err := body.CreateCapsuleShape(sdef, box3d.NewCapsuleZ(0.6, 0.25))
```

> [!NOTE]
> Box half-extents strictly below `box3d.MinBoxHalfExtent` (`0.2 * LinearSlop = 0.001 m`) return `ErrInvalidGeometry` rather than silently clamping to a larger collision volume.

## Convex hulls (`Hull`)

`box3d.NewHull(points, maxVertices)` computes a 3D convex polyhedron from an arbitrary point cloud using Box3D's Quickhull builder:

- Pass `maxVertices = 0` for `DefaultMaxHullVertices` (`40`), or an explicit cap in `[4, MaxHullVertices]` (`254`).
- Coincident vertices are deduplicated, and planar, collinear, or zero-thickness point clouds fail cleanly with `ErrInvalidGeometry`.
- Because `Body.CreateHullShape` and `Body.CreateTransformedHullShape` clone the hull into the `World`'s internal hull database, one `Hull` asset can be stamped onto many bodies (even across different worlds) with distinct per-instance offsets, rotations, and non-uniform or negative (mirroring) scales:

```go
hull, err := box3d.NewHull(pointCloud, 0)
if err != nil {
	return err
}
defer hull.Destroy()

// Non-uniformly scaled and rotated instance on a dynamic body:
shape, err := body.CreateTransformedHullShape(
	sdef,
	hull,
	box3d.Vec3{Z: 0.2},                  // localOffset
	box3d.IdentityQuat(),                // localRotation
	box3d.Vec3{X: 1.5, Y: 0.8, Z: 1.0},  // per-instance scale (|s| >= MinShapeScale = 0.01)
)
```

## Static triangle meshes (`Mesh`)

`box3d.NewMesh(def)` builds a BVH-accelerated static triangle soup with optional spatial vertex welding and internal concave/convex edge classification (eliminating ghost catches as bodies slide across triangle seams):

```go
mdef := box3d.DefaultMeshDef()
mdef.Vertices = vertices
mdef.Indices = indices           // length must be a multiple of 3
mdef.IdentifyEdges = true        // smooth internal triangle edges (default: true)
mdef.WeldVertices = false        // optional spatial vertex welding

mesh, err := box3d.NewMesh(mdef)
if err != nil {
	return err
}
defer mesh.Destroy()

// Must be attached to a StaticBody (returns ErrStaticBodyRequired otherwise).
meshShape, err := staticBody.CreateMeshShape(sdef, mesh, box3d.Vec3{X: 1, Y: 1, Z: 1})
```

`Mesh` assets are reference-counted inside `box3d-go`: calling `mesh.Destroy()` invalidates the user handle immediately, while the underlying native BVH memory stays alive until every referencing `Shape` (or its `Body` / `World`) is destroyed.

## Static terrain height fields (`HeightField`)

`box3d.NewHeightField(def)` builds a compressed grid terrain (`CountX * CountZ` samples, each at least `2` and up to `MaxHeightFieldDim = 4096`). Setting a cell's `(CountX-1)*(CountZ-1)` entry in `MaterialIndices` to `box3d.HeightFieldHole` (`0xFF`) punches an open hole through that quad cell:

```go
hfDef := box3d.DefaultHeightFieldDef()
hfDef.CountX = 65
hfDef.CountZ = 65
hfDef.Scale = box3d.Vec3{X: 1.0, Y: 1.0, Z: 1.0}
hfDef.Heights = heights // row-major along X columns: Heights[row*CountX + col]

hf, err := box3d.NewHeightField(hfDef)
if err != nil {
	return err
}
defer hf.Destroy()
```

Box3D height fields define local `(X = column, Y = height, Z = row)`. For **Z-up** worlds, rotate the static terrain `Body` by the exact cyclic axis permutation quaternion `Quat{X: 0.5, Y: 0.5, Z: 0.5, W: 0.5}` so local `(col, height, row)` maps to world `(X = row, Y = col, Z = height)` with `+Z` surface normals—or use [`ntbox3d.BindHeightField`](https://nimbleterminal.github.io/ntbox3d/docs/guide/geometry-and-terrain/), which handles the axis mapping and origin centering automatically.

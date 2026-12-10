# Vendored Box3D

- **Upstream:** https://github.com/erincatto/box3d
- **Version / Tag:** `v0.1.0`
- **Commit:** `8441b4a06d6d09dcfb0b0f704df4d847d1437b92`
- **License:** MIT (see `LICENSE`)

Only the pure-C17 library headers (`include/`) and sources (`src/`), along with `LICENSE`, `README.md`, and `CMakeLists.txt`, are vendored here. Non-library directories (`samples/`, `extern/`, `data/`, `test/`, `benchmark/`, `shared/`, `docs/`) are omitted to keep the Go module small and C++-free.

## Local Patches

1. **`src/mesh.c` (spatial-hash 64-bit grid coordinates & error-path cleanup):**
   - Widened `b3SpatialHash` grid cell coordinates from `int32_t`/`float` to `int64_t`/`double` so small positive `weldTolerance` values cannot overflow 32-bit signed integers.
   - Freed temporary allocations (`b3Alloc` buffers) on `b3CreateMesh` and `b3SortMeshTriangles` early-error return paths so failed mesh builds leak zero bytes.

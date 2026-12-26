# Vendored Box3D

- **Upstream:** https://github.com/erincatto/box3d
- **Version / Tag:** untagged `main` after `v0.1.0` (`b3GetVersion()` reports `0.2.0`), committed 2026-12-15
- **Commit:** `804557eb957ae77454c33f09b34a23bd4ffb0708`
- **License:** MIT (see `LICENSE`)

Only the pure-C17 library headers (`include/`) and sources (`src/`), along with `LICENSE`, `README.md`, and `CMakeLists.txt`, are vendored here. Non-library directories (`samples/`, `extern/`, `data/`, `test/`, `benchmark/`, `shared/`, `docs/`) are omitted to keep the Go module small and C++-free.

## Local Patches

1. **`src/mesh.c` (spatial-hash 64-bit grid coordinates & error-path cleanup):**
   - Widened `b3SpatialHash` grid cell coordinates from `int32_t`/`float` to `int64_t`/`double` so small positive `weldTolerance` values cannot overflow 32-bit signed integers.
   - Freed the temporary triangle and material-index arrays on the `b3SortMeshTriangles` stack-overflow early return. Upstream now frees the remaining `b3CreateMesh` error-path allocations itself, so those parts of the v0.1.0 patch are no longer carried.

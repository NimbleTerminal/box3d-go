# Changelog

## v0.1.0 — 2026-12-13

Initial release of `box3d-go`.

- Go bindings for Box3D v0.1.0 share one API across native CGo and WebAssembly.
  The root module bundles the C sources and has no external Go dependencies.
- The `box3d_double` build tag enables double-precision world positions on both platforms.
- The Box3D Physics Suite runs in the terminal and browser. Its separate demo
  module uses Booba v0.14.0 and upstream Bubble Tea v2.3.0, replacing the pinned fork.

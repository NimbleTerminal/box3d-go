// Command box3d-wasm-assets copies the precompiled Box3D WebAssembly reactor
// (box3d.wasm) and its JavaScript WASI loader (box3d-shim.js) into
// <out-dir>/box3d/ for browser deployments built with GOOS=js GOARCH=wasm.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed assets/box3d.wasm assets/box3d_double.wasm assets/box3d-shim.js
var embeddedAssets embed.FS

func main() {
	quiet := flag.Bool("quiet", false, "suppress per-file output")
	doubleMode := flag.Bool("double", false, "stage large-world double-precision box3d_double.wasm (as box3d_double.wasm)")
	allMode := flag.Bool("all", false, "stage both box3d.wasm and box3d_double.wasm")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: box3d-wasm-assets [--quiet] [--double] [--all] <web-dir>")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	dstDir := filepath.Join(flag.Arg(0), "box3d")
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "box3d-wasm-assets: %v\n", err)
		os.Exit(1)
	}

	entries, err := fs.ReadDir(embeddedAssets, "assets")
	if err != nil {
		fmt.Fprintf(os.Stderr, "box3d-wasm-assets: %v\n", err)
		os.Exit(1)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !*allMode {
			if *doubleMode && name == "box3d.wasm" {
				continue
			}
			if !*doubleMode && name == "box3d_double.wasm" {
				continue
			}
		}
		data, err := fs.ReadFile(embeddedAssets, filepath.ToSlash(filepath.Join("assets", name)))
		if err != nil {
			fmt.Fprintf(os.Stderr, "box3d-wasm-assets: %v\n", err)
			os.Exit(1)
		}
		outPath := filepath.Join(dstDir, name)
		if err := os.WriteFile(outPath, data, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "box3d-wasm-assets: %v\n", err)
			os.Exit(1)
		}
		if !*quiet {
			fmt.Printf("wrote %s (%d bytes)\n", outPath, len(data))
		}
	}
}

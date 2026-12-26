//go:build !js

package box3d_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func copyModuleTree(t *testing.T, srcRoot, dstRoot string) {
	t.Helper()
	err := filepath.WalkDir(srcRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(srcRoot, path)
		if err != nil {
			return err
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(filepath.Separator)) ||
			rel == "dist" || strings.HasPrefix(rel, "dist"+string(filepath.Separator)) {
			return filepath.SkipDir
		}
		target := filepath.Join(dstRoot, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copyModuleTree(%s -> %s): %v", srcRoot, dstRoot, err)
	}
}

func runGoCmd(t *testing.T, dir string, extraEnv []string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), extraEnv...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s (in %s) failed: %v\n%s", strings.Join(args, " "), dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestConsumerModuleGoModVendor(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping downstream go mod vendor build check in -short mode")
	}

	// Nest under a directory whose name contains spaces so paths with spaces
	// (e.g. TMPDIR="/.../temp with spaces") are always exercised.
	tmp := filepath.Join(t.TempDir(), "temp with spaces")
	depCopy := filepath.Join(tmp, "box3d-go-src")
	copyModuleTree(t, ".", depCopy)

	consumerDir := filepath.Join(tmp, "consumer")
	if err := os.MkdirAll(consumerDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(consumer): %v", err)
	}

	goMod := "module example.com/consumer\n\ngo 1.26.8\n\nrequire nimbleterminal.dev/box3d-go v0.0.0\n\nreplace nimbleterminal.dev/box3d-go => ../box3d-go-src\n"
	if err := os.WriteFile(filepath.Join(consumerDir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatalf("WriteFile(go.mod): %v", err)
	}

	consumerMain := `package main

import (
	"fmt"
	"log"

	box3d "nimbleterminal.dev/box3d-go"
)

func main() {
	wdef := box3d.DefaultWorldDef()
	wdef.Gravity = box3d.Vec3{Z: -9.81}
	w, err := box3d.NewWorld(wdef)
	if err != nil {
		log.Fatal(err)
	}
	defer w.Destroy()

	gdef := box3d.DefaultBodyDef()
	gdef.Position = box3d.Pos{Z: -10}
	g, err := w.CreateBody(gdef)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := g.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewBox(50, 50, 10)); err != nil {
		log.Fatal(err)
	}

	bdef := box3d.DefaultBodyDef()
	bdef.Type = box3d.DynamicBody
	bdef.Position = box3d.Pos{Z: 2}
	b, err := w.CreateBody(bdef)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := b.CreateBoxShape(box3d.DefaultShapeDef(), box3d.NewCube(0.5)); err != nil {
		log.Fatal(err)
	}
	for i := 0; i < 60; i++ {
		if err := w.Step(1.0/60.0, 4); err != nil {
			log.Fatal(err)
		}
	}
	xf, err := b.Transform()
	if err != nil {
		log.Fatal(err)
	}
	v := box3d.GetVersion()
	fmt.Printf("v%d.%d.%d z=%.2f\n", v.Major, v.Minor, v.Revision, xf.P.Z)
}
`
	if err := os.WriteFile(filepath.Join(consumerDir, "main.go"), []byte(consumerMain), 0o644); err != nil {
		t.Fatalf("WriteFile(main.go): %v", err)
	}

	runGoCmd(t, consumerDir, nil, "mod", "vendor")

	vendoredHeader := filepath.Join(consumerDir, "vendor", "nimbleterminal.dev", "box3d-go", "internal", "box3dc", "box3d_vendor", "include", "box3d", "box3d.h")
	if _, err := os.Stat(vendoredHeader); err != nil {
		t.Fatalf("expected vendored Box3D header at %s: %v", vendoredHeader, err)
	}

	// Delete the upstream replacement module entirely so `go build -mod=vendor`
	// can ONLY succeed using files copied into consumer/vendor/.
	if err := os.RemoveAll(depCopy); err != nil {
		t.Fatalf("RemoveAll(depCopy): %v", err)
	}

	binPath := filepath.Join(consumerDir, "consumer.bin")
	runGoCmd(t, consumerDir, nil, "build", "-mod=vendor", "-o", binPath, ".")

	out, err := exec.Command(binPath).CombinedOutput()
	if err != nil {
		t.Fatalf("consumer binary failed: %v\n%s", err, out)
	}
	got := strings.TrimSpace(string(out))
	if !strings.HasPrefix(got, "v0.1.0 z=0.5") {
		t.Fatalf("unexpected consumer binary output: %q", got)
	}
}

func TestVendoredCSourcesInvalidateBuildCache(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping CGo build-cache invalidation check in -short mode")
	}

	tmp := filepath.Join(t.TempDir(), "temp with spaces")
	depCopy := filepath.Join(tmp, "box3d-go-edit")
	copyModuleTree(t, ".", depCopy)

	goCache := filepath.Join(tmp, "gocache")
	env := []string{"GOCACHE=" + goCache}

	probeDir := filepath.Join(tmp, "probe")
	if err := os.MkdirAll(probeDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(probe): %v", err)
	}
	goMod := "module example.com/probe\n\ngo 1.26.8\n\nrequire nimbleterminal.dev/box3d-go v0.0.0\n\nreplace nimbleterminal.dev/box3d-go => ../box3d-go-edit\n"
	if err := os.WriteFile(filepath.Join(probeDir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatalf("WriteFile(go.mod): %v", err)
	}
	probeMain := `package main

import (
	"fmt"
	box3d "nimbleterminal.dev/box3d-go"
)

func main() {
	v := box3d.GetVersion()
	fmt.Printf("%d.%d.%d\n", v.Major, v.Minor, v.Revision)
}
`
	if err := os.WriteFile(filepath.Join(probeDir, "main.go"), []byte(probeMain), 0o644); err != nil {
		t.Fatalf("WriteFile(main.go): %v", err)
	}

	// 1. Initial build populates GOCACHE.
	if got := runGoCmd(t, probeDir, env, "run", "."); got != "0.1.0" {
		t.Fatalf("initial version: got %q, want 0.1.0", got)
	}

	// 2. Edit vendored src/core.c to reference a macro from include/box3d/base.h;
	// verify changing src/core.c invalidates the warm GOCACHE.
	baseHPath := filepath.Join(depCopy, "internal", "box3dc", "box3d_vendor", "include", "box3d", "base.h")
	baseHBytes, err := os.ReadFile(baseHPath)
	if err != nil {
		t.Fatalf("ReadFile(base.h): %v", err)
	}
	if err := os.WriteFile(baseHPath, append(baseHBytes, []byte("\n#define B3_CACHE_TEST_REV 77\n")...), 0o644); err != nil {
		t.Fatalf("WriteFile(base.h): %v", err)
	}

	coreCPath := filepath.Join(depCopy, "internal", "box3dc", "box3d_vendor", "src", "core.c")
	coreCBytes, err := os.ReadFile(coreCPath)
	if err != nil {
		t.Fatalf("ReadFile(core.c): %v", err)
	}
	const origVer = "return (b3Version){ 0, 1, 0 };"
	if !strings.Contains(string(coreCBytes), origVer) {
		t.Fatalf("expected %q in core.c", origVer)
	}
	updatedCoreC := strings.Replace(string(coreCBytes), origVer, "return (b3Version){ 0, 1, B3_CACHE_TEST_REV };", 1)
	if err := os.WriteFile(coreCPath, []byte(updatedCoreC), 0o644); err != nil {
		t.Fatalf("WriteFile(core.c): %v", err)
	}
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(baseHPath, future, future)
	_ = os.Chtimes(coreCPath, future, future)

	if got := runGoCmd(t, probeDir, env, "run", "."); got != "0.1.77" {
		t.Fatalf("after editing vendored core.c: got %q, want 0.1.77 (stale cache?)", got)
	}

	// 3. Now edit ONLY vendored include/box3d/base.h (leaving core.c and tu_core.c untouched)
	// and verify header edits also invalidate the warm GOCACHE.
	if err := os.WriteFile(baseHPath, append(baseHBytes, []byte("\n#define B3_CACHE_TEST_REV 99\n")...), 0o644); err != nil {
		t.Fatalf("WriteFile(base.h 99): %v", err)
	}
	future2 := future.Add(2 * time.Second)
	_ = os.Chtimes(baseHPath, future2, future2)

	if got := runGoCmd(t, probeDir, env, "run", "."); got != "0.1.99" {
		t.Fatalf("after editing vendored base.h only: got %q, want 0.1.99 (stale cache?)", got)
	}
}

func findRealGCC() string {
	candidates := []string{"gcc-16", "gcc-15", "gcc-14", "gcc-13", "gcc"}
	for _, name := range candidates {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		out, err := exec.Command(path, "--version").CombinedOutput()
		if err != nil {
			continue
		}
		// macOS /usr/bin/gcc is an Apple Clang wrapper; check for real GNU GCC.
		if strings.Contains(string(out), "Free Software Foundation") {
			return path
		}
	}
	return ""
}

func TestCrossCompilerGCCGoldenParity(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping GCC cross-compiler build check in -short mode")
	}
	gccPath := findRealGCC()
	if gccPath == "" {
		t.Skip("no GNU GCC compiler found on PATH; skipping GCC cross-compiler parity test")
	}
	goCache := filepath.Join(t.TempDir(), "temp with spaces", "gcc-gocache")
	env := []string{
		"CC=" + gccPath,
		"CGO_ENABLED=1",
		"GOCACHE=" + goCache,
	}
	out := runGoCmd(t, ".", env, "test", "-short", "-count=1", "-v", "-run", "^TestCrossCompilerGoldenTrace$", ".")
	if !strings.Contains(out, "PASS: TestCrossCompilerGoldenTrace") {
		t.Fatalf("expected TestCrossCompilerGoldenTrace to pass under %s:\n%s", gccPath, out)
	}
}

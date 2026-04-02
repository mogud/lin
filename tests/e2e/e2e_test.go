package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("repo root not found from %q (missing go.mod)", dir)
		}
		dir = parent
	}
}

func TestE2E_HelloWorld(t *testing.T) {
	repoRoot := findRepoRoot(t)
	tempDir := t.TempDir()

	linPath := filepath.Join(repoRoot, "test_main.lin")
	outGoPath := filepath.Join(tempDir, "out.go")

	// Skeleton only (Task 1). The end-to-end pipeline will be implemented later.
	t.Skip("Task 1: e2e skeleton only; compiler/CLI not implemented yet")

	// 1) go run ./cmd/lin <path/to/test_main.lin>  (stdout is Go source)
	linCmd := exec.Command("go", "run", "./cmd/lin", linPath)
	linCmd.Dir = repoRoot
	var linOut bytes.Buffer
	linCmd.Stdout = &linOut
	linCmd.Stderr = &linOut
	if err := linCmd.Run(); err != nil {
		t.Fatalf("lin run failed: %v\n%s", err, linOut.String())
	}
	if err := os.WriteFile(outGoPath, linOut.Bytes(), 0o600); err != nil {
		t.Fatalf("write out.go: %v", err)
	}

	// 2) go run <tempdir>/out.go
	goCmd := exec.Command("go", "run", outGoPath)
	goCmd.Dir = repoRoot
	var outBuf bytes.Buffer
	goCmd.Stdout = &outBuf
	goCmd.Stderr = &outBuf
	if err := goCmd.Run(); err != nil {
		t.Fatalf("go run failed: %v\n%s", err, outBuf.String())
	}

	// 3) stdout assertion (to be enabled when compiler exists)
	if !strings.Contains(outBuf.String(), "Hello, World!") {
		t.Fatalf("expected stdout to contain %q, got: %q", "Hello, World!", outBuf.String())
	}
}


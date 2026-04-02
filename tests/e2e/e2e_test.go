package e2e

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

	// 1) go run ./cmd/lin --out <tempdir>/out.go test_main.lin
	linCtx, linCancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer linCancel()
	linCmd := exec.CommandContext(linCtx, "go", "run", "./cmd/lin", "--out", outGoPath, linPath)
	linCmd.Dir = repoRoot
	var linOut bytes.Buffer
	linCmd.Stdout = &linOut
	linCmd.Stderr = &linOut
	if err := linCmd.Run(); err != nil {
		t.Fatalf("lin run failed: %v\n%s", err, linOut.String())
	}

	// 2) go run <tempdir>/out.go
	runCtx, runCancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer runCancel()
	goCmd := exec.CommandContext(runCtx, "go", "run", outGoPath)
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

	t.Run("RelativeOutWithRunUsesAbsPath", func(t *testing.T) {
		workDir, err := os.MkdirTemp(repoRoot, "e2e-work-*")
		if err != nil {
			t.Fatalf("mkdtemp workDir: %v", err)
		}
		defer func() { _ = os.RemoveAll(workDir) }()

		if err := os.MkdirAll(filepath.Join(workDir, "tmp"), 0o755); err != nil {
			t.Fatalf("mkdir tmp: %v", err)
		}

		linCtx, linCancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer linCancel()
		linCmd := exec.CommandContext(linCtx, "go", "run", filepath.Join("..", "cmd", "lin"), "--run", "--out", filepath.Join("tmp", "out.go"), linPath)
		linCmd.Dir = workDir
		var linOut bytes.Buffer
		linCmd.Stdout = &linOut
		linCmd.Stderr = &linOut
		if err := linCmd.Run(); err != nil {
			t.Fatalf("lin --run failed: %v\n%s", err, linOut.String())
		}

		absOut := filepath.Join(workDir, "tmp", "out.go")
		if _, err := os.Stat(absOut); err != nil {
			t.Fatalf("expected out.go at %q: %v", absOut, err)
		}
		if !strings.Contains(linOut.String(), "Hello, World!") {
			t.Fatalf("expected stdout to contain %q, got: %q", "Hello, World!", linOut.String())
		}
	})
}


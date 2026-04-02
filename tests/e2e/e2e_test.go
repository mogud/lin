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

	linPath := filepath.Join(tempDir, "main.lin")
	if err := os.WriteFile(linPath, []byte(`func main(): Int {
    println("Hello, World!")
    return 0
}
`), 0o644); err != nil {
		t.Fatalf("write main.lin: %v", err)
	}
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

	t.Run("AbsOutWithRunUsesRepoRootModuleContext", func(t *testing.T) {
		workDir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(workDir, "tmp"), 0o755); err != nil {
			t.Fatalf("mkdir tmp: %v", err)
		}

		linPath := filepath.Join(workDir, "main.lin")
		if err := os.WriteFile(linPath, []byte(`func main(): Int {
    println("Hello, World!")
    return 0
}
`), 0o644); err != nil {
			t.Fatalf("write main.lin: %v", err)
		}
		absOut := filepath.Join(workDir, "tmp", "out.go")
		linCtx, linCancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer linCancel()
		linCmd := exec.CommandContext(
			linCtx,
			"go",
			"run",
			"./cmd/lin",
			"--run",
			"--out",
			absOut,
			linPath,
		)
		linCmd.Dir = repoRoot
		var linOut bytes.Buffer
		linCmd.Stdout = &linOut
		linCmd.Stderr = &linOut
		if err := linCmd.Run(); err != nil {
			t.Fatalf("lin --run failed: %v\n%s", err, linOut.String())
		}

		if _, err := os.Stat(absOut); err != nil {
			t.Fatalf("expected out.go at %q: %v", absOut, err)
		}

		// `--run` should already execute `go run <absOut>` under module context.
		if !strings.Contains(linOut.String(), "Hello, World!") {
			t.Fatalf("expected stdout to contain %q, got: %q", "Hello, World!", linOut.String())
		}
	})
}

func TestE2E_IfElse_PrintlnBranch(t *testing.T) {
	repoRoot := findRepoRoot(t)
	tempDir := t.TempDir()

	linPath := filepath.Join(tempDir, "main.lin")
	if err := os.WriteFile(linPath, []byte(`func main(): Int {
    if true {
        println("yes")
    } else {
        println("no")
    }
    return 0
}
`), 0o644); err != nil {
		t.Fatalf("write main.lin: %v", err)
	}
	outGoPath := filepath.Join(tempDir, "out.go")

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

	if !strings.Contains(outBuf.String(), "yes") {
		t.Fatalf("expected stdout to contain %q, got: %q", "yes", outBuf.String())
	}
}


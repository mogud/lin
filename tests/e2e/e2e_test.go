package e2e

import (
	"bytes"
	"os/exec"
	"testing"
)

func TestE2E_HelloWorld(t *testing.T) {
	t.Skip("Task 1: e2e skeleton only; compiler/CLI not implemented yet")

	// Intended flow (will be implemented in later tasks):
	// 1) run: lin test_main.lin -> out.go
	// 2) run: go run out.go
	// 3) assert stdout contains "Hello, World!"
	linCmd := exec.Command("go", "run", "./cmd/lin", "test_main.lin")
	var linOut bytes.Buffer
	linCmd.Stdout = &linOut
	linCmd.Stderr = &linOut
	if err := linCmd.Run(); err != nil {
		t.Fatalf("lin run failed: %v\n%s", err, linOut.String())
	}

	goCmd := exec.Command("go", "run", "out.go")
	var out bytes.Buffer
	goCmd.Stdout = &out
	goCmd.Stderr = &out
	if err := goCmd.Run(); err != nil {
		t.Fatalf("go run failed: %v\n%s", err, out.String())
	}
}


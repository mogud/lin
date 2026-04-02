package goemit

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"lin/internal/diag"
	"lin/internal/ir/tir"
)

func TestEmitModule_GoRun_StdoutContainsHelloWorld(t *testing.T) {
	// This test is the acceptance test. It will fail until EmitModule is implemented.
	sp := diag.Span{}

	vHello := tir.ValueID(1)
	vRet := tir.ValueID(2)
	mod := &tir.Module{
		Functions: []*tir.Function{{
			Name: "main",
			Blocks: []*tir.Block{{
				ID: 0,
				Instrs: []tir.Instr{
					&tir.ConstString{Result: vHello, Value: "Hello, World!", Ty: tir.TypeString, S: sp},
					&tir.Call{Result: 0, Callee: "println", Args: []tir.ValueID{vHello}, RetTy: tir.TypeVoid, S: sp},
					&tir.ConstInt{Result: vRet, Value: 0, Ty: tir.TypeInt, S: sp},
					&tir.Return{Value: &vRet, Ty: tir.TypeInt, S: sp},
				},
			}},
		}},
	}

	src, err := EmitModule(mod)
	if err != nil {
		t.Fatalf("EmitModule error: %v", err)
	}

	tmp := t.TempDir()
	mainPath := filepath.Join(tmp, "main.go")
	if err := os.WriteFile(mainPath, []byte(src), 0o600); err != nil {
		t.Fatalf("write main.go: %v", err)
	}

	cmd := exec.Command("go", "run", mainPath)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go run failed: %v\nstderr:\n%s\nsrc:\n%s", err, stderr.String(), src)
	}

	out := stdout.String()
	if !strings.Contains(out, "Hello, World!") {
		t.Fatalf("expected stdout to contain Hello, World!, got:\n%s\nstderr:\n%s\nsrc:\n%s", out, stderr.String(), src)
	}
}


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

func TestEmitModule_ReturnNonZero_IgnoredToExit0(t *testing.T) {
	sp := diag.Span{}

	vRet := tir.ValueID(1)
	mod := &tir.Module{
		Functions: []*tir.Function{{
			Name: "main",
			Blocks: []*tir.Block{{
				ID: 0,
				Instrs: []tir.Instr{
					&tir.ConstInt{Result: vRet, Value: 7, Ty: tir.TypeInt, S: sp},
					&tir.Return{Value: &vRet, Ty: tir.TypeInt, S: sp},
				},
			}},
		}},
	}

	src, err := EmitModule(mod)
	if err != nil {
		t.Fatalf("EmitModule error: %v", err)
	}

	if !strings.Contains(src, "os.Exit(0)") {
		t.Fatalf("expected emitted source to contain os.Exit(0)\nsrc:\n%s", src)
	}
	if strings.Contains(src, "os.Exit(int(") {
		t.Fatalf("expected emitted source not to contain os.Exit(int(...))\nsrc:\n%s", src)
	}
}

func TestEmitModule_DoesNotDropUsedDefs_GoRunCompiles(t *testing.T) {
	sp := diag.Span{}

	v1 := tir.ValueID(1)
	v2 := tir.ValueID(2)
	v3 := tir.ValueID(3)
	vRet := tir.ValueID(4)

	mod := &tir.Module{
		Functions: []*tir.Function{{
			Name: "main",
			Blocks: []*tir.Block{{
				ID: 0,
				Instrs: []tir.Instr{
					&tir.ConstInt{Result: v1, Value: 1, Ty: tir.TypeInt, S: sp},
					&tir.ConstInt{Result: v2, Value: 2, Ty: tir.TypeInt, S: sp},
					&tir.BinOp{Result: v3, Op: "+", Left: v1, Right: v2, Ty: tir.TypeInt, S: sp},
					&tir.Call{Result: 0, Callee: "println", Args: []tir.ValueID{v3}, RetTy: tir.TypeVoid, S: sp},
					&tir.ConstInt{Result: vRet, Value: 7, Ty: tir.TypeInt, S: sp},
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

	if got := stdout.String(); !strings.Contains(got, "3") {
		t.Fatalf("expected stdout to contain 3, got:\n%s\nstderr:\n%s\nsrc:\n%s", got, stderr.String(), src)
	}
}

func TestEmitModule_DeadBinOp_DoesNotBreakGoRun(t *testing.T) {
	sp := diag.Span{}

	v1 := tir.ValueID(1)
	v2 := tir.ValueID(2)
	vDead := tir.ValueID(3)
	vHello := tir.ValueID(4)
	vRet := tir.ValueID(5)

	mod := &tir.Module{
		Functions: []*tir.Function{{
			Name: "main",
			Blocks: []*tir.Block{{
				ID: 0,
				Instrs: []tir.Instr{
					&tir.ConstInt{Result: v1, Value: 1, Ty: tir.TypeInt, S: sp},
					&tir.ConstInt{Result: v2, Value: 2, Ty: tir.TypeInt, S: sp},
					&tir.BinOp{Result: vDead, Op: "+", Left: v1, Right: v2, Ty: tir.TypeInt, S: sp}, // dead
					&tir.ConstString{Result: vHello, Value: "ok", Ty: tir.TypeString, S: sp},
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

	if got := stdout.String(); !strings.Contains(got, "ok") {
		t.Fatalf("expected stdout to contain ok, got:\n%s\nstderr:\n%s\nsrc:\n%s", got, stderr.String(), src)
	}
}

func TestEmitModule_CFG_IfElse_PrintlnBranches(t *testing.T) {
	sp := diag.Span{}

	vCond := tir.ValueID(1)
	vYes := tir.ValueID(2)
	vNo := tir.ValueID(4)
	vU1 := tir.ValueID(3)
	vU2 := tir.ValueID(5)
	vRet := tir.ValueID(7)
	vJoin := tir.ValueID(6)

	mod := &tir.Module{
		Functions: []*tir.Function{{
			Name: "main",
			Blocks: []*tir.Block{
				{
					ID: 0,
					Instrs: []tir.Instr{
						&tir.ConstBool{Result: vCond, Value: true, Ty: tir.TypeBool, S: sp},
						&tir.CondBr{Cond: vCond, Then: 1, Else: 2, S: sp},
					},
				},
				{
					ID: 1,
					Instrs: []tir.Instr{
						&tir.ConstString{Result: vYes, Value: "yes", Ty: tir.TypeString, S: sp},
						&tir.Call{Result: 0, Callee: "println", Args: []tir.ValueID{vYes}, RetTy: tir.TypeVoid, S: sp},
						&tir.ConstUnit{Result: vU1, Ty: tir.TypeUnit, S: sp},
						&tir.Br{Target: 3, Args: []tir.ValueID{vU1}, S: sp},
					},
				},
				{
					ID: 2,
					Instrs: []tir.Instr{
						&tir.ConstString{Result: vNo, Value: "no", Ty: tir.TypeString, S: sp},
						&tir.Call{Result: 0, Callee: "println", Args: []tir.ValueID{vNo}, RetTy: tir.TypeVoid, S: sp},
						&tir.ConstUnit{Result: vU2, Ty: tir.TypeUnit, S: sp},
						&tir.Br{Target: 3, Args: []tir.ValueID{vU2}, S: sp},
					},
				},
				{
					ID:     3,
					Params: []tir.ValueID{vJoin},
					Instrs: []tir.Instr{
						&tir.ConstInt{Result: vRet, Value: 0, Ty: tir.TypeInt, S: sp},
						&tir.Return{Value: &vRet, Ty: tir.TypeInt, S: sp},
					},
				},
			},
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

	if !strings.Contains(stdout.String(), "yes") {
		t.Fatalf("expected stdout to contain yes, got:\n%s\nstderr:\n%s\nsrc:\n%s", stdout.String(), stderr.String(), src)
	}
}


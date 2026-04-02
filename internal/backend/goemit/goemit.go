package goemit

import (
	"bytes"
	"fmt"
	"go/format"
	"sort"
	"strings"

	"lin/internal/ir/tir"
)

func EmitModule(m *tir.Module) (string, error) {
	if m == nil {
		return "", fmt.Errorf("nil module")
	}
	if len(m.Functions) == 0 {
		return "", fmt.Errorf("module has no functions")
	}

	// MVP: emit first function named "main" if present, else first function.
	var fn *tir.Function
	for _, f := range m.Functions {
		if f != nil && f.Name == "main" {
			fn = f
			break
		}
	}
	if fn == nil {
		fn = m.Functions[0]
	}
	if fn == nil {
		return "", fmt.Errorf("nil function")
	}

	src, usedImports, err := emitMainFromFunc(fn)
	if err != nil {
		return "", err
	}

	var b bytes.Buffer
	b.WriteString("package main\n\n")

	if len(usedImports) != 0 {
		b.WriteString("import (\n")
		var imps []string
		for imp := range usedImports {
			imps = append(imps, imp)
		}
		sort.Strings(imps)
		for _, imp := range imps {
			fmt.Fprintf(&b, "\t%q\n", imp)
		}
		b.WriteString(")\n\n")
	}

	b.WriteString("func main() {\n")
	b.WriteString(src)
	if !strings.HasSuffix(src, "\n") {
		b.WriteString("\n")
	}
	b.WriteString("}\n")

	formatted, err := format.Source(b.Bytes())
	if err != nil {
		// Return unformatted source to aid debugging.
		return b.String(), fmt.Errorf("format source: %w", err)
	}
	return string(formatted), nil
}

func emitMainFromFunc(fn *tir.Function) (body string, usedImports map[string]bool, err error) {
	if fn == nil {
		return "", nil, fmt.Errorf("nil function")
	}
	if len(fn.Blocks) != 1 {
		return "", nil, fmt.Errorf("unsupported control flow (MVP expects one block), got %d blocks", len(fn.Blocks))
	}
	b0 := fn.Blocks[0]
	if b0 == nil {
		return "", nil, fmt.Errorf("nil block")
	}

	usedImports = map[string]bool{}

	// Build definitions for values that can be emitted as SSA locals.
	def := map[tir.ValueID]tir.Instr{}
	for _, ins := range b0.Instrs {
		switch i := ins.(type) {
		case *tir.ConstInt:
			if i.Result != 0 {
				def[i.Result] = ins
			}
		case *tir.ConstString:
			if i.Result != 0 {
				def[i.Result] = ins
			}
		case *tir.BinOp:
			if i.Result != 0 {
				def[i.Result] = ins
			}
		case *tir.Ref:
			if i.Result != 0 {
				def[i.Result] = ins
			}
		case *tir.Call:
			if i.Result != 0 && i.RetTy != tir.TypeVoid {
				def[i.Result] = ins
			}
		}
	}

	// Live analysis (backward reachability) to decide which `vN := ...` defs to emit.
	live := map[tir.ValueID]bool{}
	var work []tir.ValueID
	push := func(v tir.ValueID) {
		if v == 0 || live[v] {
			return
		}
		live[v] = true
		work = append(work, v)
	}

	// Roots: args of side-effect calls we emit as statements.
	for _, ins := range b0.Instrs {
		c, ok := ins.(*tir.Call)
		if !ok || c == nil {
			continue
		}
		// MVP: println is side-effecting; other calls are conservatively treated
		// as side-effecting when emitted as a statement (result not used).
		isStmt := c.Callee == "println" || c.RetTy == tir.TypeVoid || c.Result == 0
		if !isStmt {
			continue
		}
		for _, a := range c.Args {
			push(a)
		}
	}

	// Propagate liveness through defs.
	for len(work) != 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		ins, ok := def[v]
		if !ok || ins == nil {
			continue
		}
		switch i := ins.(type) {
		case *tir.BinOp:
			push(i.Left)
			push(i.Right)
		case *tir.Call:
			for _, a := range i.Args {
				push(a)
			}
		}
	}

	var out bytes.Buffer
	for _, ins := range b0.Instrs {
		switch i := ins.(type) {
		case *tir.ConstInt:
			if i.Result == 0 || !live[i.Result] {
				continue
			}
			fmt.Fprintf(&out, "\tv%d := int64(%d)\n", i.Result, i.Value)
		case *tir.ConstString:
			if i.Result == 0 || !live[i.Result] {
				continue
			}
			fmt.Fprintf(&out, "\tv%d := %q\n", i.Result, i.Value)
		case *tir.BinOp:
			if i.Result == 0 || !live[i.Result] {
				continue
			}
			switch i.Op {
			case "+", "-", "*", "/":
				fmt.Fprintf(&out, "\tv%d := v%d %s v%d\n", i.Result, i.Left, i.Op, i.Right)
			default:
				return "", nil, fmt.Errorf("unsupported binop %q", i.Op)
			}
		case *tir.Call:
			if i.Callee == "println" {
				usedImports["fmt"] = true
				if len(i.Args) != 1 {
					return "", nil, fmt.Errorf("println expects 1 arg, got %d", len(i.Args))
				}
				fmt.Fprintf(&out, "\tfmt.Println(v%d)\n", i.Args[0])
				continue
			}

			var args []string
			for _, a := range i.Args {
				args = append(args, fmt.Sprintf("v%d", a))
			}
			callExpr := fmt.Sprintf("%s(%s)", i.Callee, strings.Join(args, ", "))

			if i.RetTy != tir.TypeVoid && i.Result != 0 && live[i.Result] {
				fmt.Fprintf(&out, "\tv%d := %s\n", i.Result, callExpr)
			} else {
				fmt.Fprintf(&out, "\t%s\n", callExpr)
			}
		case *tir.Return:
			usedImports["os"] = true
			// Plan constraint: main's return value is ignored in MVP.
			out.WriteString("\tos.Exit(0)\n")
		case *tir.Ref:
			// Sem MVP doesn't produce Refs, but keep a reasonable fallback.
			if i.Result == 0 || !live[i.Result] {
				continue
			}
			fmt.Fprintf(&out, "\tv%d := %s\n", i.Result, i.Name)
		default:
			if ins == nil {
				return "", nil, fmt.Errorf("nil instruction")
			}
			return "", nil, fmt.Errorf("unsupported tir instr %T", ins)
		}
	}

	return out.String(), usedImports, nil
}


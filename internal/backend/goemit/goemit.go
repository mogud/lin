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
	uses := map[tir.ValueID]int{}
	constIntVal := map[tir.ValueID]int64{}

	// Prepass: count SSA uses and record const-int values.
	for _, ins := range b0.Instrs {
		switch i := ins.(type) {
		case *tir.ConstInt:
			constIntVal[i.Result] = i.Value
		case *tir.BinOp:
			uses[i.Left]++
			uses[i.Right]++
		case *tir.Call:
			for _, a := range i.Args {
				uses[a]++
			}
		case *tir.Return:
			if i.Value != nil {
				uses[*i.Value]++
			}
		}
	}

	skipConst := map[tir.ValueID]bool{}
	for _, ins := range b0.Instrs {
		r, ok := ins.(*tir.Return)
		if !ok || r.Value == nil || *r.Value == 0 {
			continue
		}
		v := *r.Value
		if uses[v] == 1 && constIntVal[v] == 0 {
			skipConst[v] = true
		}
	}

	var out bytes.Buffer
	for _, ins := range b0.Instrs {
		switch i := ins.(type) {
		case *tir.ConstInt:
			if skipConst[i.Result] {
				continue
			}
			fmt.Fprintf(&out, "\tv%d := int64(%d)\n", i.Result, i.Value)
		case *tir.ConstString:
			fmt.Fprintf(&out, "\tv%d := %q\n", i.Result, i.Value)
		case *tir.BinOp:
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

			if i.RetTy != tir.TypeVoid && i.Result != 0 {
				fmt.Fprintf(&out, "\tv%d := %s\n", i.Result, callExpr)
			} else {
				fmt.Fprintf(&out, "\t%s\n", callExpr)
			}
		case *tir.Return:
			usedImports["os"] = true

			if i.Value == nil || *i.Value == 0 {
				out.WriteString("\tos.Exit(0)\n")
				continue
			}

			if skipConst[*i.Value] {
				out.WriteString("\tos.Exit(0)\n")
				continue
			}

			fmt.Fprintf(&out, "\tos.Exit(int(v%d))\n", *i.Value)
		case *tir.Ref:
			// Sem MVP doesn't produce Refs, but keep a reasonable fallback.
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


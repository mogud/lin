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
	if len(fn.Blocks) == 0 {
		return "", nil, fmt.Errorf("function has no blocks")
	}
	if len(fn.Blocks) == 1 {
		return emitMainSingleBlock(fn)
	}
	return emitMainCFG(fn)
}

func emitMainSingleBlock(fn *tir.Function) (body string, usedImports map[string]bool, err error) {
	b0 := fn.Blocks[0]
	if b0 == nil {
		return "", nil, fmt.Errorf("nil block")
	}

	usedImports = map[string]bool{}

	// Build definitions for values that can be emitted as SSA locals.
	def := map[tir.ValueID]tir.Instr{}
	for _, ins := range b0.Instrs {
		if rid, ok := tirInstrResult(ins); ok && rid != 0 {
			def[rid] = ins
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
		if err := emitInstr(&out, ins, live, usedImports, true); err != nil {
			return "", nil, err
		}
	}

	return out.String(), usedImports, nil
}

// --- CFG (multi-block) emission ---

type brEdge struct {
	from int
	args []tir.ValueID
}

func buildDefMapAll(fn *tir.Function) map[tir.ValueID]tir.Instr {
	def := map[tir.ValueID]tir.Instr{}
	for _, b := range fn.Blocks {
		if b == nil {
			continue
		}
		for _, ins := range b.Instrs {
			if rid, ok := tirInstrResult(ins); ok && rid != 0 {
				def[rid] = ins
			}
		}
	}
	return def
}

func buildPredBrMap(fn *tir.Function) map[int][]brEdge {
	m := map[int][]brEdge{}
	for bid, b := range fn.Blocks {
		if b == nil {
			continue
		}
		for _, ins := range b.Instrs {
			br, ok := ins.(*tir.Br)
			if !ok {
				continue
			}
			m[br.Target] = append(m[br.Target], brEdge{from: bid, args: br.Args})
		}
	}
	return m
}

func tirInstrResult(ins tir.Instr) (tir.ValueID, bool) {
	switch i := ins.(type) {
	case *tir.ConstInt:
		if i.Result != 0 {
			return i.Result, true
		}
	case *tir.ConstString:
		if i.Result != 0 {
			return i.Result, true
		}
	case *tir.ConstBool:
		if i.Result != 0 {
			return i.Result, true
		}
	case *tir.ConstUnit:
		if i.Result != 0 {
			return i.Result, true
		}
	case *tir.ConstNever:
		if i.Result != 0 {
			return i.Result, true
		}
	case *tir.BinOp:
		if i.Result != 0 {
			return i.Result, true
		}
	case *tir.Ref:
		if i.Result != 0 {
			return i.Result, true
		}
	case *tir.Call:
		if i.Result != 0 && i.RetTy != tir.TypeVoid {
			return i.Result, true
		}
	}
	return 0, false
}

func tirInstrOperandsForLive(ins tir.Instr) []tir.ValueID {
	switch i := ins.(type) {
	case *tir.BinOp:
		return []tir.ValueID{i.Left, i.Right}
	case *tir.Call:
		return i.Args
	case *tir.Return:
		if i.Value != nil {
			return []tir.ValueID{*i.Value}
		}
	case *tir.Br:
		return i.Args
	case *tir.CondBr:
		return []tir.ValueID{i.Cond}
	}
	return nil
}

// computeLiveCFG mirrors single-block root policy (println/void call args) and adds
// Cond/Br operands so branches and join edges stay consistent.
func computeLiveCFG(fn *tir.Function) (map[tir.ValueID]bool, map[tir.ValueID]tir.Instr) {
	def := buildDefMapAll(fn)
	preds := buildPredBrMap(fn)

	live := map[tir.ValueID]bool{}
	var work []tir.ValueID
	push := func(v tir.ValueID) {
		if v == 0 {
			return
		}
		work = append(work, v)
	}

	for _, b := range fn.Blocks {
		if b == nil {
			continue
		}
		for _, ins := range b.Instrs {
			if c, ok := ins.(*tir.Call); ok && c != nil {
				isStmt := c.Callee == "println" || c.RetTy == tir.TypeVoid || c.Result == 0
				if isStmt {
					for _, a := range c.Args {
						push(a)
					}
				}
			}
			if cb, ok := ins.(*tir.CondBr); ok {
				push(cb.Cond)
			}
			// Do not seed Br args here: they are pulled in only when a target block
			// param is live (join), avoiding unused temporaries (e.g. ConstUnit arms).
		}
	}

	for len(work) != 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		if live[v] {
			continue
		}
		live[v] = true

		if ins, ok := def[v]; ok && ins != nil {
			for _, op := range tirInstrOperandsForLive(ins) {
				if op != 0 {
					push(op)
				}
			}
		}

		for bid, bb := range fn.Blocks {
			if bb == nil {
				continue
			}
			for pi, pv := range bb.Params {
				if pv != v {
					continue
				}
				for _, edge := range preds[bid] {
					if pi < len(edge.args) && edge.args[pi] != 0 {
						push(edge.args[pi])
					}
				}
			}
		}
	}

	return live, def
}

func goTypeForTirType(t tir.Type) string {
	switch t {
	case tir.TypeInt:
		return "int64"
	case tir.TypeString:
		return "string"
	case tir.TypeBool:
		return "bool"
	case tir.TypeUnit:
		return "struct{}"
	case tir.TypeNever:
		return "int64"
	default:
		return "int64"
	}
}

func goTypeForValue(v tir.ValueID, def map[tir.ValueID]tir.Instr, fn *tir.Function) string {
	if ins, ok := def[v]; ok && ins != nil {
		switch i := ins.(type) {
		case *tir.ConstInt:
			return goTypeForTirType(i.Ty)
		case *tir.ConstString:
			return goTypeForTirType(i.Ty)
		case *tir.ConstBool:
			return goTypeForTirType(i.Ty)
		case *tir.ConstUnit:
			return goTypeForTirType(i.Ty)
		case *tir.ConstNever:
			return goTypeForTirType(i.Ty)
		case *tir.BinOp:
			return goTypeForTirType(i.Ty)
		case *tir.Ref:
			return goTypeForTirType(i.Ty)
		case *tir.Call:
			return goTypeForTirType(i.RetTy)
		}
	}
	for _, b := range fn.Blocks {
		if b == nil {
			continue
		}
		for _, ins := range b.Instrs {
			br, ok := ins.(*tir.Br)
			if !ok {
				continue
			}
			tgt := fn.Blocks[br.Target]
			if tgt == nil {
				continue
			}
			for pi, pv := range tgt.Params {
				if pv == v && pi < len(br.Args) {
					return goTypeForValue(br.Args[pi], def, fn)
				}
			}
		}
	}
	return "int64"
}

func sortedLiveIDs(live map[tir.ValueID]bool) []tir.ValueID {
	var ids []tir.ValueID
	for v, ok := range live {
		if ok && v != 0 {
			ids = append(ids, v)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func emitMainCFG(fn *tir.Function) (body string, usedImports map[string]bool, err error) {
	usedImports = map[string]bool{}
	live, def := computeLiveCFG(fn)

	var out bytes.Buffer
	// Hoist SSA locals so goto does not jump over declarations (Go restriction).
	for _, vid := range sortedLiveIDs(live) {
		fmt.Fprintf(&out, "\tvar v%d %s\n", vid, goTypeForValue(vid, def, fn))
	}

	for bid, b := range fn.Blocks {
		if b == nil {
			return "", nil, fmt.Errorf("nil block %d", bid)
		}
		// Entry block has no label — avoids unused L0 and matches "fall into" entry.
		if bid > 0 {
			fmt.Fprintf(&out, "L%d:\n", bid)
		}
		for _, ins := range b.Instrs {
			switch t := ins.(type) {
			case *tir.Br:
				tgt := fn.Blocks[t.Target]
				if tgt == nil {
					return "", nil, fmt.Errorf("br target block %d missing", t.Target)
				}
				if len(tgt.Params) != len(t.Args) {
					return "", nil, fmt.Errorf("br to block %d: want %d args, got %d", t.Target, len(tgt.Params), len(t.Args))
				}
				for i, pv := range tgt.Params {
					if live[pv] {
						fmt.Fprintf(&out, "\tv%d = v%d\n", pv, t.Args[i])
					}
				}
				fmt.Fprintf(&out, "\tgoto L%d\n", t.Target)
			case *tir.CondBr:
				fmt.Fprintf(&out, "\tif v%d {\n\t\tgoto L%d\n\t} else {\n\t\tgoto L%d\n\t}\n", t.Cond, t.Then, t.Else)
			default:
				if err := emitInstr(&out, ins, live, usedImports, false); err != nil {
					return "", nil, err
				}
			}
		}
	}

	return out.String(), usedImports, nil
}

func emitInstr(out *bytes.Buffer, ins tir.Instr, live map[tir.ValueID]bool, usedImports map[string]bool, shortDecl bool) error {
	op := ":="
	if !shortDecl {
		op = "="
	}
	switch i := ins.(type) {
	case *tir.ConstInt:
		if i.Result == 0 || !live[i.Result] {
			return nil
		}
		fmt.Fprintf(out, "\tv%d %s int64(%d)\n", i.Result, op, i.Value)
	case *tir.ConstString:
		if i.Result == 0 || !live[i.Result] {
			return nil
		}
		fmt.Fprintf(out, "\tv%d %s %q\n", i.Result, op, i.Value)
	case *tir.ConstBool:
		if i.Result == 0 || !live[i.Result] {
			return nil
		}
		fmt.Fprintf(out, "\tv%d %s %v\n", i.Result, op, i.Value)
	case *tir.ConstUnit:
		if i.Result == 0 || !live[i.Result] {
			return nil
		}
		fmt.Fprintf(out, "\tv%d %s struct{}{}\n", i.Result, op)
	case *tir.ConstNever:
		if i.Result == 0 || !live[i.Result] {
			return nil
		}
		// Zero-runtime token; emit a typed zero usable as join operand (meet lowered type).
		fmt.Fprintf(out, "\tv%d %s %s\n", i.Result, op, neverPlaceholder())
	case *tir.BinOp:
		if i.Result == 0 || !live[i.Result] {
			return nil
		}
		switch i.Op {
		case "+", "-", "*", "/":
			fmt.Fprintf(out, "\tv%d %s v%d %s v%d\n", i.Result, op, i.Left, i.Op, i.Right)
		default:
			return fmt.Errorf("unsupported binop %q", i.Op)
		}
	case *tir.Call:
		if i.Callee == "println" {
			usedImports["fmt"] = true
			if len(i.Args) != 1 {
				return fmt.Errorf("println expects 1 arg, got %d", len(i.Args))
			}
			fmt.Fprintf(out, "\tfmt.Println(v%d)\n", i.Args[0])
			return nil
		}

		var args []string
		for _, a := range i.Args {
			args = append(args, fmt.Sprintf("v%d", a))
		}
		callExpr := fmt.Sprintf("%s(%s)", i.Callee, strings.Join(args, ", "))

		if i.RetTy != tir.TypeVoid && i.Result != 0 && live[i.Result] {
			fmt.Fprintf(out, "\tv%d %s %s\n", i.Result, op, callExpr)
		} else {
			fmt.Fprintf(out, "\t%s\n", callExpr)
		}
	case *tir.Return:
		usedImports["os"] = true
		out.WriteString("\tos.Exit(0)\n")
	case *tir.Ref:
		if i.Result == 0 || !live[i.Result] {
			return nil
		}
		fmt.Fprintf(out, "\tv%d %s %s\n", i.Result, op, i.Name)
	default:
		if ins == nil {
			return fmt.Errorf("nil instruction")
		}
		return fmt.Errorf("unsupported tir instr %T", ins)
	}
	return nil
}

func neverPlaceholder() string {
	// MVP: Int zero; expand if Bool/String joins with Never appear in tests.
	return "int64(0)"
}

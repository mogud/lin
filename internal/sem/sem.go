package sem

import (
	"fmt"
	"math"

	"lin/internal/diag"
	"lin/internal/ir/lir"
	"lin/internal/ir/tir"
)

type FuncSig struct {
	Params []tir.Type
	Ret    tir.Type
}

type Options struct {
	// ExternFuncs declares available external functions (e.g. now(): Int).
	ExternFuncs map[string]FuncSig
	// Builtins optionally overrides/extends builtin function signatures.
	// If nil, MVP builtins are injected.
	Builtins map[string]FuncSig
	// DeclaredFuncs declares additional known functions (useful for tests, e.g. foo(Int)->Void).
	DeclaredFuncs map[string]FuncSig
}

func Analyze(m *lir.Module, opts Options) (*tir.Module, diag.Diags) {
	if m == nil {
		return nil, diag.Diags{{Code: "SemNilModule", Message: "nil module"}}
	}

	syms := map[string]FuncSig{}
	for k, v := range opts.DeclaredFuncs {
		syms[k] = v
	}
	for k, v := range opts.ExternFuncs {
		syms[k] = v
	}

	if opts.Builtins != nil {
		for k, v := range opts.Builtins {
			syms[k] = v
		}
	} else {
		// MVP builtin: println(string) -> Void
		syms["println"] = FuncSig{Params: []tir.Type{tir.TypeString}, Ret: tir.TypeVoid}
	}

	out := &tir.Module{}
	for _, f := range m.Functions {
		tf, ds := analyzeFunc(f, syms)
		if len(ds) != 0 {
			return nil, ds
		}
		tf = dceSingleBlock(tf)
		out.Functions = append(out.Functions, tf)
	}
	return out, nil
}

func instrOperands(ins tir.Instr) []tir.ValueID {
	switch i := ins.(type) {
	case *tir.ConstInt:
		return nil
	case *tir.ConstString:
		return nil
	case *tir.ConstBool:
		return nil
	case *tir.ConstUnit:
		return nil
	case *tir.ConstNever:
		return nil
	case *tir.BinOp:
		return []tir.ValueID{i.Left, i.Right}
	case *tir.Ref:
		// MVP: Ref represents a symbolic value. It has no SSA operands; name resolution
		// happens during analysis, before reaching TIR DCE.
		return nil
	case *tir.Call:
		return i.Args
	case *tir.Return:
		if i.Value == nil {
			return nil
		}
		return []tir.ValueID{*i.Value}
	case *tir.Br:
		return i.Args
	case *tir.CondBr:
		return []tir.ValueID{i.Cond}
	default:
		return nil
	}
}

// dceSingleBlock removes unused SSA value definitions (MVP: single function, single block).
// It performs a backwards-reachability analysis from roots:
// - Return.Value (if any)
// - all Call args (calls are always kept for potential side effects)
func dceSingleBlock(fn *tir.Function) *tir.Function {
	if fn == nil || len(fn.Blocks) != 1 {
		return fn
	}
	b := fn.Blocks[0]
	if b == nil {
		return fn
	}

	def := map[tir.ValueID]tir.Instr{}
	for _, ins := range b.Instrs {
		switch i := ins.(type) {
		case *tir.ConstInt:
			def[i.Result] = ins
		case *tir.ConstString:
			def[i.Result] = ins
		case *tir.ConstBool:
			def[i.Result] = ins
		case *tir.ConstUnit:
			def[i.Result] = ins
		case *tir.ConstNever:
			def[i.Result] = ins
		case *tir.BinOp:
			def[i.Result] = ins
		case *tir.Ref:
			def[i.Result] = ins
		case *tir.Call:
			def[i.Result] = ins
		}
	}

	used := map[tir.ValueID]bool{}
	var work []tir.ValueID
	push := func(v tir.ValueID) {
		if v != 0 {
			work = append(work, v)
		}
	}

	// Roots
	for _, ins := range b.Instrs {
		switch i := ins.(type) {
		case *tir.Return:
			for _, v := range instrOperands(i) {
				push(v)
			}
		case *tir.Call:
			for _, v := range instrOperands(i) {
				push(v)
			}
		}
	}

	// Propagate used -> operands via def map.
	for len(work) != 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		if used[v] {
			continue
		}
		used[v] = true

		ins := def[v]
		for _, op := range instrOperands(ins) {
			push(op)
		}
	}

	var out []tir.Instr
	for _, ins := range b.Instrs {
		switch i := ins.(type) {
		case *tir.ConstInt:
			if used[i.Result] {
				out = append(out, ins)
			}
		case *tir.ConstString:
			if used[i.Result] {
				out = append(out, ins)
			}
		case *tir.ConstBool:
			if used[i.Result] {
				out = append(out, ins)
			}
		case *tir.ConstUnit:
			if used[i.Result] {
				out = append(out, ins)
			}
		case *tir.ConstNever:
			if used[i.Result] {
				out = append(out, ins)
			}
		case *tir.BinOp:
			if used[i.Result] {
				out = append(out, ins)
			}
		case *tir.Ref:
			if used[i.Result] {
				out = append(out, ins)
			}
		case *tir.Call:
			// Calls may have side effects; keep them even if their result is unused.
			out = append(out, ins)
		case *tir.Return:
			out = append(out, ins)
		default:
			// Keep unknown instructions to avoid altering semantics.
			out = append(out, ins)
		}
	}
	b.Instrs = out
	return fn
}

// findReturnTerm scans all basic blocks and finds the unique *lir.Return terminator.
// Other terminator kinds are ignored. It is used so single-block analysis does not
// assume the return lives in Blocks[0].
func findReturnTerm(f *lir.Function) (*lir.Return, diag.Diags) {
	if f == nil {
		return nil, diag.Diags{{Code: "SemNilFunc", Message: "nil function"}}
	}
	var ret *lir.Return
	for _, b := range f.Blocks {
		if b == nil {
			continue
		}
		if r, ok := b.Term.(*lir.Return); ok {
			if ret != nil {
				return nil, diag.Diags{{
					Code:    "SemMultipleReturns",
					Message: "multiple return terminators",
				}}
			}
			ret = r
		}
	}
	if ret == nil {
		return nil, diag.Diags{{
			Code:    "SemMissingReturn",
			Message: "missing return terminator",
		}}
	}
	return ret, nil
}

type funcCtx struct {
	syms map[string]FuncSig

	// LIR lookup
	def map[lir.ValueID]lir.Instr

	// TIR building
	fn        *tir.Function
	cur       *tir.Block
	nextValue tir.ValueID

	// LIR->TIR value mapping for non-folded defs.
	valMap map[lir.ValueID]tir.ValueID

	// TIR types for produced values.
	ty map[tir.ValueID]tir.Type
}

// TerminatingIfExpr implements: Terminating(if) = Terminating(then) && Terminating(else);
// without else, the implicit else arm is Unit with Terminating false, so the result is false.
func TerminatingIfExpr(hasElse bool, thenTy, elseTy tir.Type) bool {
	if !hasElse {
		return false
	}
	return thenTy == tir.TypeNever && elseTy == tir.TypeNever
}

func meetTypes(a, b tir.Type) (tir.Type, bool) {
	if a == b {
		return a, true
	}
	if a == tir.TypeNever {
		return b, true
	}
	if b == tir.TypeNever {
		return a, true
	}
	if a == tir.TypeUnit || b == tir.TypeUnit {
		return tir.TypeUnit, true
	}
	return tir.TypeInvalid, false
}

func meetTypesN(ts []tir.Type) (tir.Type, bool) {
	if len(ts) == 0 {
		return tir.TypeInvalid, false
	}
	m := ts[0]
	for _, t := range ts[1:] {
		var ok bool
		m, ok = meetTypes(m, t)
		if !ok {
			return tir.TypeInvalid, false
		}
	}
	return m, true
}

func topoOrderBlocks(f *lir.Function) ([]int, diag.Diags) {
	n := len(f.Blocks)
	indeg := make([]int, n)
	adj := make([][]int, n)
	for bi, b := range f.Blocks {
		if b == nil {
			return nil, diag.Diags{{Code: "SemNilBlock", Message: "nil block", Span: diag.Span{}}}
		}
		if b.Term == nil {
			return nil, diag.Diags{{Code: "SemMissingTerm", Message: "block has no terminator", Span: diag.Span{}}}
		}
		switch t := b.Term.(type) {
		case *lir.Br:
			if t.Target < 0 || t.Target >= n {
				return nil, diag.Diags{{Code: "SemBadTarget", Message: "br target out of range", Span: t.S}}
			}
			adj[bi] = append(adj[bi], t.Target)
			indeg[t.Target]++
		case *lir.CondBr:
			if t.Then < 0 || t.Then >= n || t.Else < 0 || t.Else >= n {
				return nil, diag.Diags{{Code: "SemBadTarget", Message: "condbr target out of range", Span: t.S}}
			}
			adj[bi] = append(adj[bi], t.Then, t.Else)
			indeg[t.Then]++
			indeg[t.Else]++
		case *lir.Return:
		default:
			return nil, diag.Diags{{Code: "SemUnsupportedTerm", Message: fmt.Sprintf("unsupported terminator %T", b.Term), Span: b.Term.Span()}}
		}
	}
	var q []int
	for i := 0; i < n; i++ {
		if indeg[i] == 0 {
			q = append(q, i)
		}
	}
	var order []int
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		order = append(order, u)
		for _, v := range adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				q = append(q, v)
			}
		}
	}
	if len(order) != n {
		return nil, diag.Diags{{Code: "SemCFGCycle", Message: "CFG has a cycle (not supported)"}}
	}
	return order, nil
}

type predBrEdge struct {
	from int
	args []lir.ValueID
	s    diag.Span
}

func collectPredBrEdges(f *lir.Function) [][]predBrEdge {
	n := len(f.Blocks)
	out := make([][]predBrEdge, n)
	for bi, b := range f.Blocks {
		if br, ok := b.Term.(*lir.Br); ok {
			t := br.Target
			if t >= 0 && t < n {
				out[t] = append(out[t], predBrEdge{from: bi, args: br.Args, s: br.S})
			}
		}
	}
	return out
}

func lirInstrOperands(ins lir.Instr) []lir.ValueID {
	switch x := ins.(type) {
	case *lir.BinOp:
		return []lir.ValueID{x.Left, x.Right}
	case *lir.Call:
		return x.Args
	default:
		return nil
	}
}

func defIndexInBlockInstrs(lb *lir.Block, id lir.ValueID) int {
	for i, ins := range lb.Instrs {
		switch v := ins.(type) {
		case *lir.ConstInt:
			if v.Result == id {
				return i
			}
		case *lir.ConstString:
			if v.Result == id {
				return i
			}
		case *lir.ConstBool:
			if v.Result == id {
				return i
			}
		case *lir.ConstUnit:
			if v.Result == id {
				return i
			}
		case *lir.ConstNever:
			if v.Result == id {
				return i
			}
		case *lir.Ref:
			if v.Result == id {
				return i
			}
		case *lir.BinOp:
			if v.Result == id {
				return i
			}
		case *lir.Call:
			if v.Result == id {
				return i
			}
		}
	}
	for _, p := range lb.Params {
		if p == id {
			return -1
		}
	}
	return -2
}

func (c *funcCtx) maxLiveInstrIndex(lb *lir.Block, retVal lir.ValueID) int {
	marked := map[lir.ValueID]bool{}
	maxIdx := -1
	var visit func(lir.ValueID)
	visit = func(v lir.ValueID) {
		if v == 0 || marked[v] {
			return
		}
		marked[v] = true
		idx := defIndexInBlockInstrs(lb, v)
		if idx >= 0 && idx > maxIdx {
			maxIdx = idx
		}
		ins := c.def[v]
		if ins == nil {
			return
		}
		for _, op := range lirInstrOperands(ins) {
			visit(op)
		}
	}
	visit(retVal)
	for _, ins := range lb.Instrs {
		if call, ok := ins.(*lir.Call); ok {
			for _, a := range call.Args {
				visit(a)
			}
		}
	}
	return maxIdx
}

func analyzeFunc(f *lir.Function, syms map[string]FuncSig) (*tir.Function, diag.Diags) {
	if f == nil {
		return nil, diag.Diags{{Code: "SemNilFunc", Message: "nil function"}}
	}
	if len(f.Blocks) == 0 {
		return nil, diag.Diags{{Code: "SemNoBlocks", Message: "function has no blocks"}}
	}

	c := &funcCtx{
		syms:      syms,
		def:       map[lir.ValueID]lir.Instr{},
		fn:        &tir.Function{Name: f.Name},
		nextValue: 1,
		valMap:    map[lir.ValueID]tir.ValueID{},
		ty:        map[tir.ValueID]tir.Type{},
	}
	c.fn.Blocks = make([]*tir.Block, len(f.Blocks))

	// Index definitions across all blocks.
	for _, block := range f.Blocks {
		for _, ins := range block.Instrs {
			switch i := ins.(type) {
			case *lir.ConstInt:
				c.def[i.Result] = ins
			case *lir.ConstString:
				c.def[i.Result] = ins
			case *lir.Ref:
				c.def[i.Result] = ins
			case *lir.BinOp:
				c.def[i.Result] = ins
			case *lir.Call:
				c.def[i.Result] = ins
			case *lir.ConstBool:
				c.def[i.Result] = ins
			case *lir.ConstUnit:
				c.def[i.Result] = ins
			case *lir.ConstNever:
				c.def[i.Result] = ins
			default:
				if ins == nil {
					return nil, diag.Diags{{Code: "SemNilInstr", Message: "nil instruction"}}
				}
				return nil, diag.Diags{{
					Code:    "SemUnsupportedInstr",
					Message: fmt.Sprintf("unsupported LIR instr %T", ins),
					Span:    ins.Span(),
				}}
			}
		}
	}

	order, ds := topoOrderBlocks(f)
	if len(ds) != 0 {
		return nil, ds
	}
	preds := collectPredBrEdges(f)

	for _, bid := range order {
		lb := f.Blocks[bid]
		if lb.Term == nil {
			return nil, diag.Diags{{Code: "SemMissingTerm", Message: "block has no terminator"}}
		}
		tb := &tir.Block{ID: bid}
		c.fn.Blocks[bid] = tb
		c.cur = tb

		// Block parameters: join types = meet of incoming Br args.
		if len(lb.Params) != 0 {
			edges := preds[bid]
			if len(edges) == 0 {
				return nil, diag.Diags{{
					Code:    "SemBlockParamsWithoutPred",
					Message: "block has parameters but no Br predecessors",
					Span:    diag.Span{},
				}}
			}
			wantLen := len(lb.Params)
			for _, e := range edges {
				if len(e.args) != wantLen {
					return nil, diag.Diags{{
						Code:    "SemJoinArityMismatch",
						Message: fmt.Sprintf("br to block %d passes %d args, want %d", bid, len(e.args), wantLen),
						Span:    e.s,
					}}
				}
			}
			tb.Params = make([]tir.ValueID, wantLen)
			for pi := range lb.Params {
				var ts []tir.Type
				for _, e := range edges {
					_, tty, ds2 := c.requireValue(e.args[pi], e.s)
					if len(ds2) != 0 {
						return nil, ds2
					}
					ts = append(ts, tty)
				}
				mt, ok := meetTypesN(ts)
				if !ok {
					return nil, diag.Diags{{
						Code:    "SemMeetError",
						Message: fmt.Sprintf("cannot meet types for block %d param %d", bid, pi),
						Span:    edges[0].s,
					}}
				}
				lp := lb.Params[pi]
				tv := c.newValue()
				c.valMap[lp] = tv
				c.ty[tv] = mt
				tb.Params[pi] = tv
			}
		}

		if r, ok := lb.Term.(*lir.Return); ok {
			maxIdx := c.maxLiveInstrIndex(lb, r.Value)
			for j, ins := range lb.Instrs {
				if j > maxIdx {
					return nil, diag.Diags{{
						Code:    "SemUnreachableCode",
						Message: "unreachable code after terminating expression",
						Span:    ins.Span(),
					}}
				}
			}
		}

		terminating := false
		for _, ins := range lb.Instrs {
			if terminating {
				return nil, diag.Diags{{
					Code:    "SemUnreachableCode",
					Message: "unreachable code after terminating expression",
					Span:    ins.Span(),
				}}
			}
			_, term, ds2 := c.lowerLirInstr(ins)
			if len(ds2) != 0 {
				return nil, ds2
			}
			if term {
				terminating = true
			}
		}

		if ds3 := c.lowerLirTerminator(lb); len(ds3) != 0 {
			return nil, ds3
		}
	}

	if _, ds := findReturnTerm(f); len(ds) != 0 {
		return nil, ds
	}

	tf := dceSingleBlock(c.fn)
	return tf, nil
}

// lowerLirInstr returns (result type if any, produces unreachable continuation, diags).
func (c *funcCtx) lowerLirInstr(ins lir.Instr) (tir.Type, bool, diag.Diags) {
	switch i := ins.(type) {
	case *lir.ConstInt:
		tv := c.newValue()
		c.emit(&tir.ConstInt{Result: tv, Value: i.Value, Ty: tir.TypeInt, S: i.S})
		c.valMap[i.Result] = tv
		c.ty[tv] = tir.TypeInt
		return tir.TypeInt, false, nil
	case *lir.ConstString:
		tv := c.newValue()
		c.emit(&tir.ConstString{Result: tv, Value: i.Value, Ty: tir.TypeString, S: i.S})
		c.valMap[i.Result] = tv
		c.ty[tv] = tir.TypeString
		return tir.TypeString, false, nil
	case *lir.Ref:
		return tir.TypeInvalid, false, diag.Diags{{
			Code:    "UndefinedSymbol",
			Message: fmt.Sprintf("undefined symbol %q", i.Name),
			Span:    i.S,
		}}
	case *lir.BinOp:
		lv, lty, ds := c.requireValue(i.Left, i.S)
		if len(ds) != 0 {
			return tir.TypeInvalid, false, ds
		}
		rv, rty, ds := c.requireValue(i.Right, i.S)
		if len(ds) != 0 {
			return tir.TypeInvalid, false, ds
		}
		if lty != tir.TypeInt || rty != tir.TypeInt {
			return tir.TypeInvalid, false, diag.Diags{{
				Code:    "TypeMismatch",
				Message: "binary op expects Int operands",
				Span:    i.S,
			}}
		}
		tv := c.newValue()
		c.emit(&tir.BinOp{Result: tv, Op: i.Op, Left: lv, Right: rv, Ty: tir.TypeInt, S: i.S})
		c.valMap[i.Result] = tv
		c.ty[tv] = tir.TypeInt
		return tir.TypeInt, false, nil
	case *lir.Call:
		sig, ok := c.syms[i.Callee]
		if !ok {
			return tir.TypeInvalid, false, diag.Diags{{
				Code:    "UndefinedSymbol",
				Message: fmt.Sprintf("undefined function %q", i.Callee),
				Span:    i.S,
			}}
		}
		if len(sig.Params) != len(i.Args) {
			return tir.TypeInvalid, false, diag.Diags{{
				Code:    "ArityMismatch",
				Message: fmt.Sprintf("function %q expects %d args, got %d", i.Callee, len(sig.Params), len(i.Args)),
				Span:    i.S,
			}}
		}
		var targs []tir.ValueID
		for ai, a := range i.Args {
			want := sig.Params[ai]
			tv, ty, ds := c.lowerArg(i, a, want)
			if len(ds) != 0 {
				return tir.TypeInvalid, false, ds
			}
			targs = append(targs, tv)
			if want != tir.TypeInvalid && ty != want {
				return tir.TypeInvalid, false, diag.Diags{{
					Code:    "TypeMismatch",
					Message: fmt.Sprintf("arg %d to %q expects %s", ai, i.Callee, typeName(want)),
					Span:    i.S,
				}}
			}
		}
		tv := c.newValue()
		c.emit(&tir.Call{
			Result:        tv,
			Callee:        i.Callee,
			Args:          targs,
			RetTy:         sig.Ret,
			IsBracketCall: i.IsBracketCall,
			S:             i.S,
		})
		c.valMap[i.Result] = tv
		c.ty[tv] = sig.Ret
		return sig.Ret, false, nil
	case *lir.ConstBool:
		tv := c.newValue()
		c.emit(&tir.ConstBool{Result: tv, Value: i.Value, Ty: tir.TypeBool, S: i.S})
		c.valMap[i.Result] = tv
		c.ty[tv] = tir.TypeBool
		return tir.TypeBool, false, nil
	case *lir.ConstUnit:
		tv := c.newValue()
		c.emit(&tir.ConstUnit{Result: tv, Ty: tir.TypeUnit, S: i.S})
		c.valMap[i.Result] = tv
		c.ty[tv] = tir.TypeUnit
		return tir.TypeUnit, false, nil
	case *lir.ConstNever:
		tv := c.newValue()
		c.emit(&tir.ConstNever{Result: tv, Ty: tir.TypeNever, S: i.S})
		c.valMap[i.Result] = tv
		c.ty[tv] = tir.TypeNever
		return tir.TypeNever, true, nil
	default:
		if ins == nil {
			return tir.TypeInvalid, false, diag.Diags{{Code: "SemNilInstr", Message: "nil instruction"}}
		}
		return tir.TypeInvalid, false, diag.Diags{{
			Code:    "SemUnsupportedInstr",
			Message: fmt.Sprintf("unsupported LIR instr %T", ins),
			Span:    ins.Span(),
		}}
	}
}

func (c *funcCtx) lowerLirTerminator(lb *lir.Block) diag.Diags {
	switch t := lb.Term.(type) {
	case *lir.Return:
		tv, ty, ds := c.requireValue(t.Value, t.S)
		if len(ds) != 0 {
			return ds
		}
		c.emit(&tir.Return{Value: &tv, Ty: ty, S: t.S})
	case *lir.Br:
		args := make([]tir.ValueID, len(t.Args))
		for i, a := range t.Args {
			tv, _, ds := c.requireValue(a, t.S)
			if len(ds) != 0 {
				return ds
			}
			args[i] = tv
		}
		c.emit(&tir.Br{Target: t.Target, Args: args, S: t.S})
	case *lir.CondBr:
		cv, cty, ds := c.requireValue(t.Cond, t.S)
		if len(ds) != 0 {
			return ds
		}
		if cty != tir.TypeBool {
			at := t.S
			if spanNonEmpty(t.CondSpan) {
				at = t.CondSpan
			}
			return diag.Diags{{
				Code:    "TypeMismatch",
				Message: "condition must be Bool",
				Span:    at,
			}}
		}
		c.emit(&tir.CondBr{Cond: cv, Then: t.Then, Else: t.Else, S: t.S})
	default:
		return diag.Diags{{Code: "SemUnsupportedTerm", Message: fmt.Sprintf("unsupported terminator %T", lb.Term), Span: lb.Term.Span()}}
	}
	return nil
}

func (c *funcCtx) newValue() tir.ValueID {
	v := c.nextValue
	c.nextValue++
	return v
}

func (c *funcCtx) emit(i tir.Instr) {
	c.cur.Instrs = append(c.cur.Instrs, i)
}

func spanNonEmpty(s diag.Span) bool {
	return s.File != "" || s.StartLine != 0 || s.StartCol != 0 || s.EndLine != 0 || s.EndCol != 0
}

func typeName(t tir.Type) string {
	switch t {
	case tir.TypeInt:
		return "Int"
	case tir.TypeString:
		return "String"
	case tir.TypeVoid:
		return "Void"
	case tir.TypeBool:
		return "Bool"
	case tir.TypeUnit:
		return "Unit"
	case tir.TypeNever:
		return "Never"
	default:
		return "<invalid>"
	}
}

func (c *funcCtx) requireValue(v lir.ValueID, at diag.Span) (tir.ValueID, tir.Type, diag.Diags) {
	if v == 0 {
		return 0, tir.TypeInvalid, diag.Diags{{Code: "ValueExpected", Message: "expected value", Span: at}}
	}
	tv, ok := c.valMap[v]
	if !ok {
		ins, ok := c.def[v]
		if !ok || ins == nil {
			return 0, tir.TypeInvalid, diag.Diags{{Code: "UnknownValue", Message: "unknown value", Span: at}}
		}
		// If we reach here, the value exists in LIR but hasn't been lowered yet.
		// In MVP's sequential SSA, this indicates malformed input.
		return 0, tir.TypeInvalid, diag.Diags{{Code: "UseBeforeDef", Message: "use before definition", Span: ins.Span()}}
	}
	return tv, c.ty[tv], nil
}

// lowerArg lowers a call argument. For bracket-calls, it tries best-effort constant folding.
func (c *funcCtx) lowerArg(call *lir.Call, arg lir.ValueID, want tir.Type) (tir.ValueID, tir.Type, diag.Diags) {
	// Best-effort comptime folding for bracket-call args only.
	if call.IsBracketCall {
		if ci, ok, ds := c.tryFoldInt(arg); len(ds) != 0 {
			return 0, tir.TypeInvalid, ds
		} else if ok {
			tv := c.newValue()
			c.emit(&tir.ConstInt{Result: tv, Value: ci, Ty: tir.TypeInt, S: call.S})
			c.ty[tv] = tir.TypeInt
			return tv, tir.TypeInt, nil
		}
	}

	// Fallback: lower as runtime value (but still must pass name resolution/type checks).
	tv, ty, ds := c.requireValue(arg, call.S)
	if len(ds) != 0 {
		return 0, tir.TypeInvalid, ds
	}
	_ = want
	return tv, ty, nil
}

func (c *funcCtx) tryFoldInt(v lir.ValueID) (int64, bool, diag.Diags) {
	ins := c.def[v]
	switch i := ins.(type) {
	case *lir.ConstInt:
		return i.Value, true, nil
	case *lir.BinOp:
		lv, ok, ds := c.tryFoldInt(i.Left)
		if len(ds) != 0 {
			return 0, false, ds
		}
		if !ok {
			return 0, false, nil
		}
		rv, ok, ds := c.tryFoldInt(i.Right)
		if len(ds) != 0 {
			return 0, false, ds
		}
		if !ok {
			return 0, false, nil
		}
		out, ds := evalIntBinOp(i.Op, lv, rv, i.S)
		if len(ds) != 0 {
			return 0, false, ds
		}
		return out, true, nil
	case *lir.Call:
		// Calls are never foldable (impure/unknown), but undefined-symbol must be
		// reported elsewhere during lowering (callee is checked in analyzeFunc).
		return 0, false, nil
	case *lir.ConstBool, *lir.ConstUnit, *lir.ConstNever:
		return 0, false, nil
	case *lir.Ref:
		// Identifiers require runtime info, but MUST be undefined-checked. In MVP,
		// any Ref is undefined (no locals), so report here to avoid fallback.
		return 0, false, diag.Diags{{
			Code:    "UndefinedSymbol",
			Message: fmt.Sprintf("undefined symbol %q", i.Name),
			Span:    i.S,
		}}
	default:
		// Unknown node kinds: not foldable; fallback.
		return 0, false, nil
	}
}

func evalIntBinOp(op string, a, b int64, sp diag.Span) (int64, diag.Diags) {
	switch op {
	case "+":
		if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
			return 0, diag.Diags{{Code: "IntOverflow", Message: "integer overflow", Span: sp}}
		}
		return a + b, nil
	case "-":
		if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
			return 0, diag.Diags{{Code: "IntOverflow", Message: "integer overflow", Span: sp}}
		}
		return a - b, nil
	case "*":
		if a != 0 && b != 0 {
			if a == math.MinInt64 && b == -1 {
				return 0, diag.Diags{{Code: "IntOverflow", Message: "integer overflow", Span: sp}}
			}
			if b == math.MinInt64 && a == -1 {
				return 0, diag.Diags{{Code: "IntOverflow", Message: "integer overflow", Span: sp}}
			}
			if a > math.MaxInt64/b || a < math.MinInt64/b {
				return 0, diag.Diags{{Code: "IntOverflow", Message: "integer overflow", Span: sp}}
			}
		}
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, diag.Diags{{Code: "DivByZero", Message: "division by zero", Span: sp}}
		}
		if a == math.MinInt64 && b == -1 {
			return 0, diag.Diags{{Code: "IntOverflow", Message: "integer overflow", Span: sp}}
		}
		return a / b, nil
	default:
		return 0, diag.Diags{{Code: "UnsupportedOp", Message: fmt.Sprintf("unsupported op %q", op), Span: sp}}
	}
}


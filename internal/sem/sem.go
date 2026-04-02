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

func analyzeFunc(f *lir.Function, syms map[string]FuncSig) (*tir.Function, diag.Diags) {
	if f == nil {
		return nil, diag.Diags{{Code: "SemNilFunc", Message: "nil function"}}
	}
	// MVP: only supports single-block sequential flow.
	if len(f.Blocks) != 1 {
		return nil, diag.Diags{{
			Code:    "SemUnsupportedCFG",
			Message: "unsupported control flow (MVP expects one block)",
		}}
	}

	var block *lir.Block
	for _, b := range f.Blocks {
		block = b
		break
	}

	c := &funcCtx{
		syms:      syms,
		def:       map[lir.ValueID]lir.Instr{},
		fn:        &tir.Function{Name: f.Name},
		cur:       &tir.Block{ID: 0},
		nextValue: 1,
		valMap:    map[lir.ValueID]tir.ValueID{},
		ty:        map[tir.ValueID]tir.Type{},
	}
	c.fn.Blocks = []*tir.Block{c.cur}

	// Index definitions.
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

	// Lower instructions in order.
	for _, ins := range block.Instrs {
		switch i := ins.(type) {
		case *lir.ConstInt:
			tv := c.newValue()
			c.emit(&tir.ConstInt{Result: tv, Value: i.Value, Ty: tir.TypeInt, S: i.S})
			c.valMap[i.Result] = tv
			c.ty[tv] = tir.TypeInt
		case *lir.ConstString:
			tv := c.newValue()
			c.emit(&tir.ConstString{Result: tv, Value: i.Value, Ty: tir.TypeString, S: i.S})
			c.valMap[i.Result] = tv
			c.ty[tv] = tir.TypeString
		case *lir.Ref:
			// Any symbolic value must be defined as a value symbol (MVP: no locals),
			// so this is an undefined symbol error.
			return nil, diag.Diags{{
				Code:    "UndefinedSymbol",
				Message: fmt.Sprintf("undefined symbol %q", i.Name),
				Span:    i.S,
			}}
		case *lir.BinOp:
			// Materialize as runtime expression unless it gets folded at a use site.
			lv, lty, ds := c.requireValue(i.Left, i.S)
			if len(ds) != 0 {
				return nil, ds
			}
			rv, rty, ds := c.requireValue(i.Right, i.S)
			if len(ds) != 0 {
				return nil, ds
			}
			if lty != tir.TypeInt || rty != tir.TypeInt {
				return nil, diag.Diags{{
					Code:    "TypeMismatch",
					Message: "binary op expects Int operands",
					Span:    i.S,
				}}
			}
			tv := c.newValue()
			c.emit(&tir.BinOp{Result: tv, Op: i.Op, Left: lv, Right: rv, Ty: tir.TypeInt, S: i.S})
			c.valMap[i.Result] = tv
			c.ty[tv] = tir.TypeInt
		case *lir.Call:
			sig, ok := c.syms[i.Callee]
			if !ok {
				return nil, diag.Diags{{
					Code:    "UndefinedSymbol",
					Message: fmt.Sprintf("undefined function %q", i.Callee),
					Span:    i.S,
				}}
			}
			if len(sig.Params) != len(i.Args) {
				return nil, diag.Diags{{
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
					return nil, ds
				}
				targs = append(targs, tv)
				if want != tir.TypeInvalid && ty != want {
					return nil, diag.Diags{{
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
		case *lir.ConstBool:
			tv := c.newValue()
			var n int64
			if i.Value {
				n = 1
			}
			c.emit(&tir.ConstInt{Result: tv, Value: n, Ty: tir.TypeInt, S: i.S})
			c.valMap[i.Result] = tv
			c.ty[tv] = tir.TypeInt
		case *lir.ConstUnit:
			tv := c.newValue()
			c.emit(&tir.ConstInt{Result: tv, Value: 0, Ty: tir.TypeInt, S: i.S})
			c.valMap[i.Result] = tv
			c.ty[tv] = tir.TypeInt
		default:
			return nil, diag.Diags{{
				Code:    "SemUnsupportedInstr",
				Message: fmt.Sprintf("unsupported LIR instr %T", ins),
				Span:    ins.Span(),
			}}
		}
	}

	rt, ds := findReturnTerm(f)
	if len(ds) != 0 {
		return nil, ds
	}
	v := rt.Value
	tv, ty, ds2 := c.requireValue(v, rt.S)
	if len(ds2) != 0 {
		return nil, ds2
	}
	c.emit(&tir.Return{Value: &tv, Ty: ty, S: rt.S})
	return c.fn, nil
}

func (c *funcCtx) newValue() tir.ValueID {
	v := c.nextValue
	c.nextValue++
	return v
}

func (c *funcCtx) emit(i tir.Instr) {
	c.cur.Instrs = append(c.cur.Instrs, i)
}

func typeName(t tir.Type) string {
	switch t {
	case tir.TypeInt:
		return "Int"
	case tir.TypeString:
		return "String"
	case tir.TypeVoid:
		return "Void"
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


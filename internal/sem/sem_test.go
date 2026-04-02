package sem

import (
	"testing"

	"lin/internal/diag"
	"lin/internal/ir/lir"
	"lin/internal/ir/tir"
	"lin/internal/lexer"
	"lin/internal/parser"
)

func sp() diag.Span { return diag.Span{File: "test.lin", StartLine: 1, StartCol: 1, EndLine: 1, EndCol: 1} }

func TestFindReturnTerm_FindsReturnNotOnlyInFirstBlock(t *testing.T) {
	s := sp()
	// Return sits on block 1; block 0 has a non-return terminator (ignored by finder).
	f := &lir.Function{
		Name: "f",
		Blocks: []*lir.Block{
			{ID: 0, Term: &lir.Br{Target: 1, S: s}},
			{ID: 1, Instrs: []lir.Instr{&lir.ConstInt{Result: 1, Value: 42, S: s}}, Term: &lir.Return{Value: 1, S: s}},
		},
	}
	ret, ds := findReturnTerm(f)
	if len(ds) != 0 {
		t.Fatalf("unexpected diags: %s", ds.Error())
	}
	if ret == nil || ret.Value != 1 {
		t.Fatalf("expected Return referencing value 1, got %#v", ret)
	}
}

func TestFindReturnTerm_NoReturn(t *testing.T) {
	s := sp()
	f := &lir.Function{
		Name: "f",
		Blocks: []*lir.Block{
			{ID: 0, Term: &lir.Br{Target: 1, S: s}},
		},
	}
	_, ds := findReturnTerm(f)
	if len(ds) != 1 || ds[0].Code != "SemMissingReturn" {
		t.Fatalf("expected SemMissingReturn, got %#v", ds)
	}
}

func TestFindReturnTerm_MultipleReturns(t *testing.T) {
	s := sp()
	f := &lir.Function{
		Name: "f",
		Blocks: []*lir.Block{
			{ID: 0, Term: &lir.Return{Value: 1, S: s}},
			{ID: 1, Term: &lir.Return{Value: 2, S: s}},
		},
	}
	_, ds := findReturnTerm(f)
	if len(ds) != 1 || ds[0].Code != "SemMultipleReturns" {
		t.Fatalf("expected SemMultipleReturns, got %#v", ds)
	}
}

func TestSem_MultiBlock_BrToReturnOk(t *testing.T) {
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{
			{ID: 0, Instrs: []lir.Instr{&lir.ConstInt{Result: 1, Value: 1, S: s}}, Term: &lir.Br{Target: 1, S: s}},
			{ID: 1, Instrs: []lir.Instr{&lir.ConstInt{Result: 2, Value: 0, S: s}}, Term: &lir.Return{Value: 2, S: s}},
		},
	}}}
	_ = mustAnalyze(t, m, Options{})
}

func TestSem_CondMustBeBool(t *testing.T) {
	s := sp()
	condSpan := diag.Span{File: "test.lin", StartLine: 9, StartCol: 7, EndLine: 9, EndCol: 8}
	ifSpan := diag.Span{File: "test.lin", StartLine: 9, StartCol: 1, EndLine: 9, EndCol: 40}
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{
			{ID: 0, Instrs: []lir.Instr{&lir.ConstInt{Result: 1, Value: 42, S: s}}, Term: &lir.CondBr{Cond: 1, Then: 1, Else: 2, CondSpan: condSpan, S: ifSpan}},
			{ID: 1, Instrs: []lir.Instr{&lir.ConstInt{Result: 2, Value: 0, S: s}}, Term: &lir.Return{Value: 2, S: s}},
			{ID: 2, Instrs: []lir.Instr{&lir.ConstInt{Result: 3, Value: 0, S: s}}, Term: &lir.Return{Value: 3, S: s}},
		},
	}}}
	_, ds := Analyze(m, Options{})
	if len(ds) != 1 || ds[0].Code != "TypeMismatch" || ds[0].Message == "" {
		t.Fatalf("expected TypeMismatch(cond not Bool), got %#v", ds)
	}
	if ds[0].Span != condSpan {
		t.Fatalf("expected diag span on cond, got %#v want %#v", ds[0].Span, condSpan)
	}
}

func TestSem_IfWithoutElse_ExprIsUnit(t *testing.T) {
	src := `func main(): Int {
  if true { 1 }
  return 0
}`
	toks, err := lexer.Lex("ifunit.lin", src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	p := parser.NewParser(toks, parser.ParserOptions{})
	prog := p.ParseProgram()
	if len(p.Diags()) != 0 {
		t.Fatalf("parse: %s", p.Diags().Error())
	}
	lm, ds := lir.LowerProgram(prog)
	if len(ds) != 0 {
		t.Fatalf("lower: %s", ds.Error())
	}
	out := mustAnalyze(t, lm, Options{})
	found := false
	for _, b := range out.Functions[0].Blocks {
		for _, ins := range b.Instrs {
			if u, ok := ins.(*tir.ConstUnit); ok && u.Ty == tir.TypeUnit {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("expected tir.ConstUnit (Unit) from if without else")
	}
}

func TestSem_MeetNeverInt_YieldsInt(t *testing.T) {
	s := sp()
	// join param 4 := meet(Never, Int) = Int
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{
			{ID: 0, Instrs: []lir.Instr{&lir.ConstBool{Result: 1, Value: true, S: s}}, Term: &lir.CondBr{Cond: 1, Then: 1, Else: 2, S: s}},
			{ID: 1, Instrs: []lir.Instr{&lir.ConstNever{Result: 2, S: s}}, Term: &lir.Br{Target: 3, Args: []lir.ValueID{2}, S: s}},
			{ID: 2, Instrs: []lir.Instr{&lir.ConstInt{Result: 3, Value: 2, S: s}}, Term: &lir.Br{Target: 3, Args: []lir.ValueID{3}, S: s}},
			{ID: 3, Params: []lir.ValueID{4}, Instrs: nil, Term: &lir.Return{Value: 4, S: s}},
		},
	}}}
	out := mustAnalyze(t, m, Options{})
	var ret *tir.Return
	for _, b := range out.Functions[0].Blocks {
		for _, ins := range b.Instrs {
			if r, ok := ins.(*tir.Return); ok {
				ret = r
			}
		}
	}
	if ret == nil || ret.Value == nil {
		t.Fatalf("expected tir.Return in join block")
	}
	if ret.Ty != tir.TypeInt {
		t.Fatalf("expected join/meet type Int, got %v", ret.Ty)
	}
	if TerminatingIfExpr(true, tir.TypeNever, tir.TypeInt) {
		t.Fatalf("expected Terminating(if)=false for Never^Int arms")
	}
}

func TestSem_MeetNeverNever_YieldsNever(t *testing.T) {
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{
			{ID: 0, Instrs: []lir.Instr{&lir.ConstBool{Result: 1, Value: true, S: s}}, Term: &lir.CondBr{Cond: 1, Then: 1, Else: 2, S: s}},
			{ID: 1, Instrs: []lir.Instr{&lir.ConstNever{Result: 2, S: s}}, Term: &lir.Br{Target: 3, Args: []lir.ValueID{2}, S: s}},
			{ID: 2, Instrs: []lir.Instr{&lir.ConstNever{Result: 3, S: s}}, Term: &lir.Br{Target: 3, Args: []lir.ValueID{3}, S: s}},
			{ID: 3, Params: []lir.ValueID{4}, Instrs: nil, Term: &lir.Return{Value: 4, S: s}},
		},
	}}}
	out := mustAnalyze(t, m, Options{})
	var ret *tir.Return
	for _, b := range out.Functions[0].Blocks {
		for _, ins := range b.Instrs {
			if r, ok := ins.(*tir.Return); ok {
				ret = r
			}
		}
	}
	if ret == nil || ret.Ty != tir.TypeNever {
		t.Fatalf("expected Never join type, got %#v", ret)
	}
	if !TerminatingIfExpr(true, tir.TypeNever, tir.TypeNever) {
		t.Fatalf("expected Terminating(if)=true when both arms are Never")
	}
}

func TestSem_UnreachableAfterReturnValue(t *testing.T) {
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{{
			ID: 0,
			Instrs: []lir.Instr{
				&lir.ConstInt{Result: 1, Value: 0, S: s},
				&lir.ConstInt{Result: 2, Value: 1, S: s},
			},
			Term: &lir.Return{Value: 1, S: s},
		}},
	}}}
	_, ds := Analyze(m, Options{})
	if len(ds) != 1 || ds[0].Code != "SemUnreachableCode" {
		t.Fatalf("expected SemUnreachableCode, got %#v", ds)
	}
}

func mustAnalyze(t *testing.T, m *lir.Module, opts Options) *tir.Module {
	t.Helper()
	out, ds := Analyze(m, opts)
	if len(ds) != 0 {
		t.Fatalf("unexpected diagnostics:\n%s", ds.Error())
	}
	return out
}

func TestSem_BracketCall_FoldsConstExpr(t *testing.T) {
	// foo[1+2] -> arg const 3
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{{
			ID: 0,
			Instrs: []lir.Instr{
				&lir.ConstInt{Result: 1, Value: 1, S: s},
				&lir.ConstInt{Result: 2, Value: 2, S: s},
				&lir.BinOp{Result: 3, Op: "+", Left: 1, Right: 2, S: s},
				&lir.Call{Result: 4, Callee: "foo", Args: []lir.ValueID{3}, IsBracketCall: true, S: s},
				&lir.ConstInt{Result: 5, Value: 0, S: s},
			},
			Term: &lir.Return{Value: 5, S: s},
		}},
	}}}

	out := mustAnalyze(t, m, Options{
		DeclaredFuncs: map[string]FuncSig{
			"foo": {Params: []tir.Type{tir.TypeInt}, Ret: tir.TypeVoid},
		},
	})

	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if ci, ok := ins.(*tir.ConstInt); ok && (ci.Value == 1 || ci.Value == 2) {
			t.Fatalf("expected no leftover ConstInt(1/2) after DCE, got %d", ci.Value)
		}
	}
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if _, ok := ins.(*tir.BinOp); ok {
			t.Fatalf("expected no BinOp after DCE, got %T", ins)
		}
	}

	var call *tir.Call
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if c, ok := ins.(*tir.Call); ok && c.Callee == "foo" && c.IsBracketCall {
			call = c
		}
	}
	if call == nil {
		t.Fatalf("expected tir.Call to foo")
	}
	if len(call.Args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(call.Args))
	}

	// Find the defining instruction for the arg and ensure it's ConstInt(3).
	arg := call.Args[0]
	var def tir.Instr
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		switch v := ins.(type) {
		case *tir.ConstInt:
			if v.Result == arg {
				def = ins
			}
		}
	}
	ci, ok := def.(*tir.ConstInt)
	if !ok {
		t.Fatalf("expected folded arg to be ConstInt, got %T", def)
	}
	if ci.Value != 3 {
		t.Fatalf("expected folded const 3, got %d", ci.Value)
	}
}

func TestSem_BracketCall_FoldsLongerChain_AndCleansIntermediates(t *testing.T) {
	// foo[(1+2)+3] -> arg const 6; no intermediate consts/binops remain.
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{{
			ID: 0,
			Instrs: []lir.Instr{
				&lir.ConstInt{Result: 1, Value: 1, S: s},
				&lir.ConstInt{Result: 2, Value: 2, S: s},
				&lir.BinOp{Result: 3, Op: "+", Left: 1, Right: 2, S: s}, // 1+2
				&lir.ConstInt{Result: 4, Value: 3, S: s},
				&lir.BinOp{Result: 5, Op: "+", Left: 3, Right: 4, S: s}, // (1+2)+3
				&lir.Call{Result: 6, Callee: "foo", Args: []lir.ValueID{5}, IsBracketCall: true, S: s},
				&lir.ConstInt{Result: 7, Value: 0, S: s},
			},
			Term: &lir.Return{Value: 7, S: s},
		}},
	}}}

	out := mustAnalyze(t, m, Options{
		DeclaredFuncs: map[string]FuncSig{
			"foo": {Params: []tir.Type{tir.TypeInt}, Ret: tir.TypeVoid},
		},
	})

	// No BinOp should survive.
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if _, ok := ins.(*tir.BinOp); ok {
			t.Fatalf("expected no BinOp after DCE, got %T", ins)
		}
	}
	// No ConstInt(1/2/3) should survive (only folded const + return const + etc).
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if ci, ok := ins.(*tir.ConstInt); ok && (ci.Value == 1 || ci.Value == 2 || ci.Value == 3) {
			t.Fatalf("expected no leftover ConstInt(1/2/3) after DCE, got %d", ci.Value)
		}
	}

	// Ensure foo arg is folded to 6.
	var foo *tir.Call
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if c, ok := ins.(*tir.Call); ok && c.Callee == "foo" && c.IsBracketCall {
			foo = c
		}
	}
	if foo == nil || len(foo.Args) != 1 {
		t.Fatalf("expected tir.Call foo with 1 arg")
	}
	arg := foo.Args[0]
	var folded *tir.ConstInt
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if ci, ok := ins.(*tir.ConstInt); ok && ci.Result == arg {
			folded = ci
		}
	}
	if folded == nil || folded.Value != 6 {
		t.Fatalf("expected folded const 6, got %#v", folded)
	}
}

func TestSem_BracketCall_UndefinedIdent_IsError(t *testing.T) {
	// foo[x] where x is undefined -> error (must not fallback).
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{{
			ID: 0,
			Instrs: []lir.Instr{
				&lir.Ref{Result: 1, Name: "x", S: s},
				&lir.Call{Result: 2, Callee: "foo", Args: []lir.ValueID{1}, IsBracketCall: true, S: s},
				&lir.ConstInt{Result: 3, Value: 0, S: s},
			},
			Term: &lir.Return{Value: 3, S: s},
		}},
	}}}

	_, ds := Analyze(m, Options{
		DeclaredFuncs: map[string]FuncSig{
			"foo": {Params: []tir.Type{tir.TypeInt}, Ret: tir.TypeVoid},
		},
	})
	if len(ds) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if ds[0].Code != "UndefinedSymbol" {
		t.Fatalf("expected UndefinedSymbol, got %#v", ds[0])
	}
}

func TestSem_BracketCall_ExternNow_AllowsFallback(t *testing.T) {
	// extern func now(): Int; foo[now()] -> allow fallback (arg is call result, not const).
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{{
			ID: 0,
			Instrs: []lir.Instr{
				&lir.Call{Result: 1, Callee: "now", Args: nil, IsBracketCall: false, S: s},
				&lir.Call{Result: 2, Callee: "foo", Args: []lir.ValueID{1}, IsBracketCall: true, S: s},
				&lir.ConstInt{Result: 3, Value: 0, S: s},
			},
			Term: &lir.Return{Value: 3, S: s},
		}},
	}}}

	out := mustAnalyze(t, m, Options{
		ExternFuncs: map[string]FuncSig{
			"now": {Params: nil, Ret: tir.TypeInt},
		},
		DeclaredFuncs: map[string]FuncSig{
			"foo": {Params: []tir.Type{tir.TypeInt}, Ret: tir.TypeVoid},
		},
	})

	// Find foo's arg def; it should be a tir.Call to now (not a tir.ConstInt).
	var foo *tir.Call
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if c, ok := ins.(*tir.Call); ok && c.Callee == "foo" && c.IsBracketCall {
			foo = c
		}
	}
	if foo == nil || len(foo.Args) != 1 {
		t.Fatalf("expected tir.Call foo with 1 arg")
	}
	arg := foo.Args[0]
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if ci, ok := ins.(*tir.ConstInt); ok && ci.Result == arg {
			t.Fatalf("expected arg not to be const-folded")
		}
	}
	var nowCall *tir.Call
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if c, ok := ins.(*tir.Call); ok && c.Callee == "now" && c.Result == arg {
			nowCall = c
		}
	}
	if nowCall == nil {
		t.Fatalf("expected arg to be result of call now()")
	}
}

func TestSem_BracketCall_BarUndefined_MustError(t *testing.T) {
	// foo[bar()] where bar is not declared -> must error UndefinedSymbol(bar), not fallback.
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{{
			ID: 0,
			Instrs: []lir.Instr{
				&lir.Call{Result: 1, Callee: "bar", Args: nil, IsBracketCall: false, S: s},
				&lir.Call{Result: 2, Callee: "foo", Args: []lir.ValueID{1}, IsBracketCall: true, S: s},
				&lir.ConstInt{Result: 3, Value: 0, S: s},
			},
			Term: &lir.Return{Value: 3, S: s},
		}},
	}}}

	_, ds := Analyze(m, Options{
		DeclaredFuncs: map[string]FuncSig{
			"foo": {Params: []tir.Type{tir.TypeInt}, Ret: tir.TypeVoid},
		},
	})
	if len(ds) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if ds[0].Code != "UndefinedSymbol" || ds[0].Message == "" {
		t.Fatalf("expected UndefinedSymbol(bar), got %#v", ds[0])
	}
}

func TestSem_DCE_KeepsCallEvenIfResultUnused(t *testing.T) {
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{{
			ID: 0,
			Instrs: []lir.Instr{
				&lir.Call{Result: 1, Callee: "now", Args: nil, IsBracketCall: false, S: s},
				&lir.ConstInt{Result: 2, Value: 0, S: s},
			},
			Term: &lir.Return{Value: 2, S: s},
		}},
	}}}

	out := mustAnalyze(t, m, Options{
		ExternFuncs: map[string]FuncSig{
			"now": {Params: nil, Ret: tir.TypeInt},
		},
	})

	found := false
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if c, ok := ins.(*tir.Call); ok && c.Callee == "now" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected now() call to be kept even if result is unused")
	}
}

func TestSem_DCE_DoesNotDropCallArgChain(t *testing.T) {
	// Control: foo(now()) is not a bracket-call, so no folding. DCE must keep the now()
	// call and the foo call, and must not drop the now() result since it is used as an arg.
	s := sp()
	m := &lir.Module{Functions: []*lir.Function{{
		Name: "main",
		Blocks: []*lir.Block{{
			ID: 0,
			Instrs: []lir.Instr{
				&lir.Call{Result: 1, Callee: "now", Args: nil, IsBracketCall: false, S: s},
				&lir.Call{Result: 2, Callee: "foo", Args: []lir.ValueID{1}, IsBracketCall: false, S: s},
				&lir.ConstInt{Result: 3, Value: 0, S: s},
			},
			Term: &lir.Return{Value: 3, S: s},
		}},
	}}}

	out := mustAnalyze(t, m, Options{
		ExternFuncs: map[string]FuncSig{
			"now": {Params: nil, Ret: tir.TypeInt},
		},
		DeclaredFuncs: map[string]FuncSig{
			"foo": {Params: []tir.Type{tir.TypeInt}, Ret: tir.TypeVoid},
		},
	})

	var nowCall *tir.Call
	var fooCall *tir.Call
	for _, ins := range out.Functions[0].Blocks[0].Instrs {
		if c, ok := ins.(*tir.Call); ok && c.Callee == "now" {
			nowCall = c
		}
		if c, ok := ins.(*tir.Call); ok && c.Callee == "foo" && !c.IsBracketCall {
			fooCall = c
		}
	}
	if nowCall == nil || fooCall == nil {
		t.Fatalf("expected both now() and foo(...) calls to be present")
	}
	if len(fooCall.Args) != 1 || fooCall.Args[0] != nowCall.Result {
		t.Fatalf("expected foo arg to be now() result; got foo args=%v now=%v", fooCall.Args, nowCall.Result)
	}
}


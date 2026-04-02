package lir

import (
	"fmt"
	"strconv"

	"lin/internal/diag"
	"lin/internal/parser"
)

type lowerCtx struct {
	fn        *Function
	cur       *Block
	nextValue ValueID
}

func diagf(code string, sp diag.Span, format string, args ...any) diag.Diags {
	return diag.Diags{{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
		Span:    sp,
	}}
}

func LowerProgram(p *parser.Program) (*Module, diag.Diags) {
	if p == nil {
		return nil, diag.Diags{{Code: "LowerNilProgram", Message: "nil program"}}
	}
	m := &Module{}
	for _, f := range p.Funcs {
		lfn, ds := lowerFunc(&f)
		if len(ds) != 0 {
			return nil, ds
		}
		m.Functions = append(m.Functions, lfn)
	}
	return m, nil
}

func lowerFunc(f *parser.FuncDecl) (*Function, diag.Diags) {
	fn := &Function{Name: f.Name}
	entry := &Block{ID: 0}
	fn.Blocks = []*Block{entry}
	c := &lowerCtx{
		fn:        fn,
		cur:       entry,
		nextValue: 1,
	}

	for _, s := range f.Body.Stmts {
		done, ds := c.lowerStmt(s)
		if len(ds) != 0 {
			return nil, ds
		}
		if done {
			return fn, nil
		}
	}

	// If no explicit return, return 0 (keeps MVP robust).
	z := c.emitConstInt(0, f.S)
	c.emitTerm(&Return{Value: z, S: f.S})
	return fn, nil
}

func (c *lowerCtx) lowerStmt(s parser.Stmt) (done bool, ds diag.Diags) {
	if s == nil {
		return false, diagf("LowerUnsupportedStmt", diag.Span{}, "unsupported stmt <nil>")
	}
	switch st := s.(type) {
	case *parser.ExprStmt:
		_, ds := c.lowerExprAt(st.Expr, st.S)
		return false, ds
	case *parser.ReturnStmt:
		v, ds := c.lowerExprAt(st.Value, st.S)
		if len(ds) != 0 {
			return false, ds
		}
		c.emitTerm(&Return{Value: v, S: st.S})
		return true, nil
	default:
		return false, diagf("LowerUnsupportedStmt", s.Span(), "unsupported stmt %T", s)
	}
}

func (c *lowerCtx) newValue() ValueID {
	v := c.nextValue
	c.nextValue++
	return v
}

func (c *lowerCtx) addBlock(params []ValueID) *Block {
	id := len(c.fn.Blocks)
	b := &Block{ID: id, Params: params}
	c.fn.Blocks = append(c.fn.Blocks, b)
	return b
}

func (c *lowerCtx) emit(i Instr) {
	c.cur.Instrs = append(c.cur.Instrs, i)
}

func (c *lowerCtx) emitTerm(t Terminator) {
	if c.cur.Term != nil {
		panic("lir: block already has a terminator")
	}
	c.cur.Term = t
}

func (c *lowerCtx) emitConstInt(n int64, s diag.Span) ValueID {
	id := c.newValue()
	c.emit(&ConstInt{Result: id, Value: n, S: s})
	return id
}

func (c *lowerCtx) emitConstString(v string, s diag.Span) ValueID {
	id := c.newValue()
	c.emit(&ConstString{Result: id, Value: v, S: s})
	return id
}

func (c *lowerCtx) emitConstBool(v bool, s diag.Span) ValueID {
	id := c.newValue()
	c.emit(&ConstBool{Result: id, Value: v, S: s})
	return id
}

func (c *lowerCtx) emitConstUnit(s diag.Span) ValueID {
	id := c.newValue()
	c.emit(&ConstUnit{Result: id, S: s})
	return id
}

func (c *lowerCtx) lowerExpr(e parser.Expr) (ValueID, diag.Diags) {
	if e == nil {
		return 0, diag.Diags{{Code: "LowerExprExpected", Message: "expected expression"}}
	}
	switch ex := e.(type) {
	case *parser.IntLitExpr:
		n, err := strconv.ParseInt(ex.Value, 10, 64)
		if err != nil {
			return 0, diag.Diags{{
				Code:    "LowerInvalidIntLit",
				Message: "invalid int literal",
				Span:    ex.S,
			}}
		}
		return c.emitConstInt(n, ex.S), nil
	case *parser.StringLitExpr:
		return c.emitConstString(ex.Value, ex.S), nil
	case *parser.BoolLitExpr:
		return c.emitConstBool(ex.Value, ex.S), nil
	case *parser.IdentExpr:
		id := c.newValue()
		c.emit(&Ref{Result: id, Name: ex.Name, S: ex.S})
		return id, nil
	case *parser.CallExpr:
		return c.lowerCall(ex.Callee, ex.Args, false)
	case *parser.BracketCallExpr:
		return c.lowerCall(ex.Callee, ex.Args, true)
	case *parser.InfixExpr:
		lv, ds := c.lowerExpr(ex.Left)
		if len(ds) != 0 {
			return 0, ds
		}
		rv, ds := c.lowerExpr(ex.Right)
		if len(ds) != 0 {
			return 0, ds
		}
		res := c.newValue()
		c.emit(&BinOp{Result: res, Op: ex.Op, Left: lv, Right: rv, S: ex.S})
		return res, nil
	case *parser.IfExpr:
		return c.lowerIfExpr(ex)
	default:
		return 0, diag.Diags{{
			Code:    "LowerUnsupportedExpr",
			Message: "unsupported expr",
			Span:    e.Span(),
		}}
	}
}

func (c *lowerCtx) lowerIfExpr(ex *parser.IfExpr) (ValueID, diag.Diags) {
	condV, ds := c.lowerExpr(ex.Cond)
	if len(ds) != 0 {
		return 0, ds
	}

	thenB := c.addBlock(nil)
	elseB := c.addBlock(nil)

	if ex.Else != nil {
		joinParam := c.newValue()
		joinB := c.addBlock([]ValueID{joinParam})

		c.emitTerm(&CondBr{Cond: condV, Then: thenB.ID, Else: elseB.ID, CondSpan: ex.Cond.Span(), S: ex.S})

		c.cur = thenB
		vThen, ds := c.lowerBlockExprValue(ex.Then)
		if len(ds) != 0 {
			return 0, ds
		}
		c.emitTerm(&Br{Target: joinB.ID, Args: []ValueID{vThen}, S: ex.Then.S})

		c.cur = elseB
		vElse, ds := c.lowerBlockExprValue(*ex.Else)
		if len(ds) != 0 {
			return 0, ds
		}
		c.emitTerm(&Br{Target: joinB.ID, Args: []ValueID{vElse}, S: ex.Else.S})

		c.cur = joinB
		return joinParam, nil
	}

	joinB := c.addBlock(nil)
	c.emitTerm(&CondBr{Cond: condV, Then: thenB.ID, Else: elseB.ID, CondSpan: ex.Cond.Span(), S: ex.S})

	c.cur = thenB
	if ds := c.lowerBlockStmts(ex.Then); len(ds) != 0 {
		return 0, ds
	}
	c.emitTerm(&Br{Target: joinB.ID, Args: nil, S: ex.Then.S})

	c.cur = elseB
	c.emitTerm(&Br{Target: joinB.ID, Args: nil, S: ex.S})

	c.cur = joinB
	u := c.emitConstUnit(ex.S)
	return u, nil
}

func (c *lowerCtx) lowerBlockStmts(bl parser.Block) diag.Diags {
	for _, s := range bl.Stmts {
		done, ds := c.lowerStmt(s)
		if len(ds) != 0 {
			return ds
		}
		if done {
			return diagf("LowerUnsupportedStmt", bl.S, "return not allowed here (MVP)")
		}
	}
	return nil
}

func (c *lowerCtx) lowerBlockExprValue(bl parser.Block) (ValueID, diag.Diags) {
	if len(bl.Stmts) == 0 {
		return 0, diagf("LowerEmptyBlock", bl.S, "empty block in if branch")
	}
	for i := 0; i < len(bl.Stmts)-1; i++ {
		done, ds := c.lowerStmt(bl.Stmts[i])
		if len(ds) != 0 {
			return 0, ds
		}
		if done {
			return 0, diagf("LowerUnsupportedStmt", bl.S, "return not allowed mid-branch (MVP)")
		}
	}
	last := bl.Stmts[len(bl.Stmts)-1]
	es, ok := last.(*parser.ExprStmt)
	if !ok {
		return 0, diagf("LowerBlockValueExpected", last.Span(), "expected trailing expression in block, got %T", last)
	}
	return c.lowerExpr(es.Expr)
}

func (c *lowerCtx) lowerExprAt(e parser.Expr, at diag.Span) (ValueID, diag.Diags) {
	if e == nil {
		return 0, diagf("LowerExprExpected", at, "expected expression")
	}
	return c.lowerExpr(e)
}

func (c *lowerCtx) lowerCall(callee parser.Expr, args []parser.Expr, isBracket bool) (ValueID, diag.Diags) {
	id, ok := callee.(*parser.IdentExpr)
	if !ok {
		return 0, diag.Diags{{
			Code:    "LowerUnsupportedCallee",
			Message: "unsupported callee (MVP expects identifier)",
			Span:    callee.Span(),
		}}
	}
	var av []ValueID
	for _, a := range args {
		v, ds := c.lowerExpr(a)
		if len(ds) != 0 {
			return 0, ds
		}
		av = append(av, v)
	}
	res := c.newValue()
	c.emit(&Call{
		Result:        res,
		Callee:        id.Name,
		Args:          av,
		IsBracketCall: isBracket,
		S:             callee.Span(),
	})
	return res, nil
}

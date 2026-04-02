package lir

import (
	"fmt"
	"strconv"

	"lin/internal/parser"
)

type lowerCtx struct {
	fn        *Function
	cur       *Block
	nextValue ValueID
}

func LowerProgram(p *parser.Program) (*Module, error) {
	if p == nil {
		return nil, fmt.Errorf("nil program")
	}
	m := &Module{}
	for _, f := range p.Funcs {
		lfn, err := lowerFunc(&f)
		if err != nil {
			return nil, err
		}
		m.Functions = append(m.Functions, lfn)
	}
	return m, nil
}

func lowerFunc(f *parser.FuncDecl) (*Function, error) {
	fn := &Function{Name: f.Name}
	entry := &Block{ID: 0}
	fn.Blocks = []*Block{entry}
	c := &lowerCtx{
		fn:        fn,
		cur:       entry,
		nextValue: 1,
	}

	for _, s := range f.Body.Stmts {
		switch st := s.(type) {
		case *parser.ExprStmt:
			_, err := c.lowerExpr(st.Expr)
			if err != nil {
				return nil, err
			}
		case *parser.ReturnStmt:
			v, err := c.lowerExpr(st.Value)
			if err != nil {
				return nil, err
			}
			c.emit(&Return{Value: v})
			// MVP: ignore any statements after return.
			return fn, nil
		default:
			return nil, fmt.Errorf("unsupported stmt %T", s)
		}
	}

	// If no explicit return, return 0 (keeps MVP robust).
	z := c.emitConstInt(0)
	c.emit(&Return{Value: z})
	return fn, nil
}

func (c *lowerCtx) newValue() ValueID {
	v := c.nextValue
	c.nextValue++
	return v
}

func (c *lowerCtx) emit(i Instr) {
	c.cur.Instrs = append(c.cur.Instrs, i)
}

func (c *lowerCtx) emitConstInt(n int64) ValueID {
	id := c.newValue()
	c.emit(&ConstInt{Result: id, Value: n})
	return id
}

func (c *lowerCtx) emitConstString(s string) ValueID {
	id := c.newValue()
	c.emit(&ConstString{Result: id, Value: s})
	return id
}

func (c *lowerCtx) lowerExpr(e parser.Expr) (ValueID, error) {
	switch ex := e.(type) {
	case *parser.IntLitExpr:
		n, err := strconv.ParseInt(ex.Value, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid int literal %q", ex.Value)
		}
		return c.emitConstInt(n), nil
	case *parser.StringLitExpr:
		return c.emitConstString(ex.Value), nil
	case *parser.IdentExpr:
		// For MVP we don't have variables; identifiers only appear as callees.
		return 0, fmt.Errorf("unsupported bare identifier %q", ex.Name)
	case *parser.CallExpr:
		return c.lowerCall(ex.Callee, ex.Args, false)
	case *parser.BracketCallExpr:
		return c.lowerCall(ex.Callee, ex.Args, true)
	default:
		return 0, fmt.Errorf("unsupported expr %T", e)
	}
}

func (c *lowerCtx) lowerCall(callee parser.Expr, args []parser.Expr, isBracket bool) (ValueID, error) {
	id, ok := callee.(*parser.IdentExpr)
	if !ok {
		return 0, fmt.Errorf("unsupported callee %T (MVP expects identifier)", callee)
	}
	var av []ValueID
	for _, a := range args {
		v, err := c.lowerExpr(a)
		if err != nil {
			return 0, err
		}
		av = append(av, v)
	}
	res := c.newValue()
	c.emit(&Call{
		Result:        res,
		Callee:        id.Name,
		Args:          av,
		IsBracketCall: isBracket,
	})
	return res, nil
}


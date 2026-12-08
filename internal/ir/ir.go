package ir

import (
	"fmt"

	"lin/internal/ast"
	"lin/internal/sem"
)

// Program is the single-layer typed IR consumed by cgen.
type Program struct {
	Structs []*sem.StructType
	Consts  []*ConstDecl
	Funcs   []*Func
}

type ConstDecl struct {
	Name  string
	Type  sem.Type
	Value Expr
}

type Param struct {
	Name  string
	Type  sem.Type
	IsVar bool // Passed by C pointer when true.
}

type Func struct {
	Name        string
	MangledName string
	Params      []Param
	Return      sem.Type
	Body        []Stmt
}

// --- Statements ---

type Stmt interface{ irStmt() }

type VarDeclStmt struct {
	Name  string
	Type  sem.Type
	Value Expr
}

func (*VarDeclStmt) irStmt() {}

type AssignStmt struct {
	Op    string // "=", "+=", "-=", "*=", "/=", "%="
	Left  Expr
	Right Expr
}

func (*AssignStmt) irStmt() {}

type ReturnStmt struct {
	Value Expr // Optional
}

func (*ReturnStmt) irStmt() {}

type BreakStmt struct{}

func (*BreakStmt) irStmt() {}

type ContinueStmt struct{}

func (*ContinueStmt) irStmt() {}

type DeferStmt struct {
	Expr Expr
}

func (*DeferStmt) irStmt() {}

type ExprStmt struct {
	Expr Expr
}

func (*ExprStmt) irStmt() {}

type BlockStmt struct {
	Stmts []Stmt
}

func (*BlockStmt) irStmt() {}

type IfStmt struct {
	Cond Expr
	Then []Stmt
	Else []Stmt
}

func (*IfStmt) irStmt() {}

type WhileStmt struct {
	Cond Expr // Nil for infinite `for { ... }`
	Body []Stmt
}

func (*WhileStmt) irStmt() {}

type ForRangeStmt struct {
	VarName   string
	ElemType  sem.Type
	Start     Expr
	End       Expr
	Inclusive bool
	Body      []Stmt
}

func (*ForRangeStmt) irStmt() {}

// --- Expressions ---

type Expr interface {
	Type() sem.Type
	irExpr()
}

type IntLit struct {
	Value string
	T     sem.Type
}

func (e *IntLit) Type() sem.Type { return e.T }
func (*IntLit) irExpr()          {}

type FloatLit struct {
	Value string
	T     sem.Type
}

func (e *FloatLit) Type() sem.Type { return e.T }
func (*FloatLit) irExpr()          {}

type StringLit struct {
	Value string
}

func (*StringLit) Type() sem.Type { return sem.TypString }
func (*StringLit) irExpr()        {}

type CharLit struct {
	Value string
}

func (*CharLit) Type() sem.Type { return sem.TypChar }
func (*CharLit) irExpr()        {}

type BoolLit struct {
	Value bool
}

func (*BoolLit) Type() sem.Type { return sem.TypBool }
func (*BoolLit) irExpr()        {}

type VarRef struct {
	Name    string
	T       sem.Type
	IsVar   bool // True if referring to a `var` param (passed as C pointer).
	IsConst bool
}

func (e *VarRef) Type() sem.Type { return e.T }
func (*VarRef) irExpr()          {}

type Unary struct {
	Op      string // "-", "!", "~", "*"
	Operand Expr
	T       sem.Type
}

func (e *Unary) Type() sem.Type { return e.T }
func (*Unary) irExpr()          {}

// HeapAlloc allocates a GC-managed object of ElemType initialized with Value, returning *ElemType.
type HeapAlloc struct {
	Value Expr
	T     *sem.PointerType
}

func (e *HeapAlloc) Type() sem.Type { return e.T }
func (*HeapAlloc) irExpr()          {}

type Binary struct {
	Op    string
	Left  Expr
	Right Expr
	T     sem.Type
}

func (e *Binary) Type() sem.Type { return e.T }
func (*Binary) irExpr()          {}

type Cast struct {
	Expr Expr
	T    sem.Type
}

func (e *Cast) Type() sem.Type { return e.T }
func (*Cast) irExpr()          {}

type FieldInit struct {
	Name  string
	Value Expr
}

type StructLit struct {
	Struct *sem.StructType
	Fields []FieldInit
}

func (e *StructLit) Type() sem.Type { return e.Struct }
func (*StructLit) irExpr()          {}

type FieldAccess struct {
	Base      Expr
	Field     string
	ViaPtr    bool // Base is *StructType
	T         sem.Type
}

func (e *FieldAccess) Type() sem.Type { return e.T }
func (*FieldAccess) irExpr()          {}

type Call struct {
	Target   string // Mangled C function name
	Args     []Expr
	VarFlags []bool // Which args are passed as `var` (C pointer to lvalue)
	T        sem.Type
}

func (e *Call) Type() sem.Type { return e.T }
func (*Call) irExpr()          {}

type BuiltinCall struct {
	Name string // "Print" or "Println"
	Arg  Expr
}

func (*BuiltinCall) Type() sem.Type { return sem.TypUnit }
func (*BuiltinCall) irExpr()        {}

// --- Lowering ---

// Lower converts a typechecked sem.Program into single-layer Typed IR.
func Lower(prog *sem.Program) *Program {
	l := &lowerer{sem: prog}
	out := &Program{
		Structs: prog.StructOrder,
	}
	for _, decl := range prog.File.Decls {
		if cd, ok := decl.(*ast.ConstDecl); ok {
			var preamble []Stmt
			val := l.lowerExpr(cd.Value, &preamble)
			out.Consts = append(out.Consts, &ConstDecl{
				Name:  cd.Name,
				Type:  prog.Consts[cd.Name].Type,
				Value: val,
			})
		}
	}
	for _, sig := range prog.FuncOrder {
		if sig.Decl.Body == nil {
			continue
		}
		out.Funcs = append(out.Funcs, l.lowerFunc(sig))
	}
	return out
}

type lowerer struct {
	sem     *sem.Program
	tmpSeq  int
	varParams map[string]bool
}

func (l *lowerer) nextTemp() string {
	l.tmpSeq++
	return fmt.Sprintf("_lin_t%d", l.tmpSeq)
}

func MangleFunc(sig *sem.FuncSig) string {
	if sig.Receiver != nil {
		return fmt.Sprintf("lin_m_%s_%s", sig.Receiver.Name, sig.Name)
	}
	return fmt.Sprintf("lin_fn_%s", sig.Name)
}

func (l *lowerer) lowerFunc(sig *sem.FuncSig) *Func {
	l.varParams = map[string]bool{}
	fn := &Func{
		Name:        sig.Name,
		MangledName: MangleFunc(sig),
		Return:      sig.Return,
	}
	for _, p := range sig.Params {
		// Note: `var self` already has Type `*StructType` in sem, so it is passed directly as pointer,
		// whereas non-self `var x: T` has Type `T` and is passed as C `T*`.
		passByCPtr := p.IsVar && !p.IsSelf
		if passByCPtr {
			l.varParams[p.Name] = true
		}
		fn.Params = append(fn.Params, Param{
			Name:  p.Name,
			Type:  p.Type,
			IsVar: passByCPtr,
		})
	}
	fn.Body = l.lowerBlockStmts(sig.Decl.Body, sig.Return != sem.TypUnit)
	return fn
}

func (l *lowerer) lowerBlockStmts(b *ast.BlockExpr, returnTail bool) []Stmt {
	var out []Stmt
	for _, s := range b.Stmts {
		l.lowerStmt(s, &out)
	}
	if b.Tail != nil {
		val := l.lowerExpr(b.Tail, &out)
		if returnTail {
			out = append(out, &ReturnStmt{Value: val})
		} else {
			out = append(out, &ExprStmt{Expr: val})
		}
	}
	return out
}

func (l *lowerer) lowerStmt(s ast.Stmt, out *[]Stmt) {
	switch st := s.(type) {
	case *ast.BindingStmt:
		val := l.lowerExpr(st.Value, out)
		*out = append(*out, &VarDeclStmt{
			Name:  st.Name,
			Type:  val.Type(),
			Value: val,
		})
	case *ast.AssignStmt:
		lhs := l.lowerExpr(st.Left, out)
		rhs := l.lowerExpr(st.Right, out)
		*out = append(*out, &AssignStmt{Op: st.Op, Left: lhs, Right: rhs})
	case *ast.ReturnStmt:
		var val Expr
		if st.Value != nil {
			val = l.lowerExpr(st.Value, out)
		}
		*out = append(*out, &ReturnStmt{Value: val})
	case *ast.BreakStmt:
		*out = append(*out, &BreakStmt{})
	case *ast.ContinueStmt:
		*out = append(*out, &ContinueStmt{})
	case *ast.DeferStmt:
		expr := l.lowerExpr(st.Expr, out)
		*out = append(*out, &DeferStmt{Expr: expr})
	case *ast.ExprStmt:
		// Lower statement-level if/for/block directly without temp variables.
		switch e := st.Expr.(type) {
		case *ast.IfExpr:
			l.lowerIfStmt(e, out)
			return
		case *ast.ForExpr:
			l.lowerForStmt(e, out)
			return
		case *ast.BlockExpr:
			*out = append(*out, &BlockStmt{Stmts: l.lowerBlockStmts(e, false)})
			return
		}
		val := l.lowerExpr(st.Expr, out)
		*out = append(*out, &ExprStmt{Expr: val})
	}
}

func (l *lowerer) lowerIfStmt(e *ast.IfExpr, out *[]Stmt) {
	cond := l.lowerExpr(e.Cond, out)
	thenStmts := l.lowerBlockStmts(e.Then, false)
	var elseStmts []Stmt
	if e.Else != nil {
		switch el := e.Else.(type) {
		case *ast.BlockExpr:
			elseStmts = l.lowerBlockStmts(el, false)
		case *ast.IfExpr:
			l.lowerIfStmt(el, &elseStmts)
		}
	}
	*out = append(*out, &IfStmt{Cond: cond, Then: thenStmts, Else: elseStmts})
}

func (l *lowerer) lowerForStmt(e *ast.ForExpr, out *[]Stmt) {
	if e.Iter != nil {
		bin := e.Iter.(*ast.BinaryExpr)
		start := l.lowerExpr(bin.Left, out)
		end := l.lowerExpr(bin.Right, out)
		*out = append(*out, &ForRangeStmt{
			VarName:   e.VarName,
			ElemType:  start.Type(),
			Start:     start,
			End:       end,
			Inclusive: bin.Op == "..=",
			Body:      l.lowerBlockStmts(e.Body, false),
		})
		return
	}
	var cond Expr
	if e.Cond != nil {
		cond = l.lowerExpr(e.Cond, out)
	}
	*out = append(*out, &WhileStmt{
		Cond: cond,
		Body: l.lowerBlockStmts(e.Body, false),
	})
}

func (l *lowerer) lowerExpr(e ast.Expr, out *[]Stmt) Expr {
	t := l.sem.ExprTypes[e]
	switch v := e.(type) {
	case *ast.IntLitExpr:
		return &IntLit{Value: v.Value, T: t}
	case *ast.FloatLitExpr:
		return &FloatLit{Value: v.Value, T: t}
	case *ast.StringLitExpr:
		return &StringLit{Value: v.Value}
	case *ast.CharLitExpr:
		return &CharLit{Value: v.Value}
	case *ast.BoolLitExpr:
		return &BoolLit{Value: v.Value}
	case *ast.IdentExpr:
		b := l.sem.IdentBindings[v]
		isConst := b != nil && b.IsConst
		isVar := b != nil && b.IsParam && l.varParams[v.Name]
		return &VarRef{Name: v.Name, T: t, IsVar: isVar, IsConst: isConst}
	case *ast.UnaryExpr:
		op := l.lowerExpr(v.Operand, out)
		if v.Op == "&" {
			return &HeapAlloc{Value: op, T: t.(*sem.PointerType)}
		}
		return &Unary{Op: v.Op, Operand: op, T: t}
	case *ast.BinaryExpr:
		lhs := l.lowerExpr(v.Left, out)
		rhs := l.lowerExpr(v.Right, out)
		return &Binary{Op: v.Op, Left: lhs, Right: rhs, T: t}
	case *ast.CastExpr:
		return &Cast{Expr: l.lowerExpr(v.Expr, out), T: t}
	case *ast.FieldExpr:
		base := l.lowerExpr(v.Base, out)
		_, viaPtr := base.Type().(*sem.PointerType)
		return &FieldAccess{Base: base, Field: v.Field, ViaPtr: viaPtr, T: t}
	case *ast.StructLitExpr:
		st := t.(*sem.StructType)
		// Order fields in declaration order for clean C compound literals.
		byName := map[string]Expr{}
		for _, f := range v.Fields {
			byName[f.Name] = l.lowerExpr(f.Value, out)
		}
		fields := make([]FieldInit, 0, len(st.Fields))
		for _, sf := range st.Fields {
			fields = append(fields, FieldInit{Name: sf.Name, Value: byName[sf.Name]})
		}
		return &StructLit{Struct: st, Fields: fields}
	case *ast.CallExpr:
		return l.lowerCall(v, out)
	case *ast.BlockExpr:
		tmp := l.nextTemp()
		*out = append(*out, &VarDeclStmt{Name: tmp, Type: t})
		body := l.lowerBlockAssign(v, tmp)
		*out = append(*out, &BlockStmt{Stmts: body})
		return &VarRef{Name: tmp, T: t}
	case *ast.IfExpr:
		tmp := l.nextTemp()
		*out = append(*out, &VarDeclStmt{Name: tmp, Type: t})
		l.lowerIfValue(v, tmp, out)
		return &VarRef{Name: tmp, T: t}
	default:
		return &IntLit{Value: "0", T: sem.TypI64}
	}
}

func (l *lowerer) lowerBlockAssign(b *ast.BlockExpr, target string) []Stmt {
	var stmts []Stmt
	for _, s := range b.Stmts {
		l.lowerStmt(s, &stmts)
	}
	if b.Tail != nil {
		val := l.lowerExpr(b.Tail, &stmts)
		stmts = append(stmts, &AssignStmt{
			Op:    "=",
			Left:  &VarRef{Name: target, T: val.Type()},
			Right: val,
		})
	}
	return stmts
}

func (l *lowerer) lowerIfValue(e *ast.IfExpr, target string, out *[]Stmt) {
	cond := l.lowerExpr(e.Cond, out)
	thenStmts := l.lowerBlockAssign(e.Then, target)
	var elseStmts []Stmt
	if e.Else != nil {
		switch el := e.Else.(type) {
		case *ast.BlockExpr:
			elseStmts = l.lowerBlockAssign(el, target)
		case *ast.IfExpr:
			l.lowerIfValue(el, target, &elseStmts)
		}
	}
	*out = append(*out, &IfStmt{Cond: cond, Then: thenStmts, Else: elseStmts})
}

func (l *lowerer) lowerCall(call *ast.CallExpr, out *[]Stmt) Expr {
	if builtin, ok := l.sem.BuiltinCalls[call]; ok {
		arg := l.lowerExpr(call.Args[0], out)
		return &BuiltinCall{Name: builtin, Arg: arg}
	}
	if sig, ok := l.sem.MethodCalls[call]; ok {
		field := call.Callee.(*ast.FieldExpr)
		recv := l.lowerExpr(field.Base, out)
		var args []Expr
		var varFlags []bool
		_, recvIsPtr := recv.Type().(*sem.PointerType)
		if sig.Params[0].IsVar {
			// `var self` expects `*Struct` in C.
			args = append(args, recv)
			varFlags = append(varFlags, !recvIsPtr)
		} else {
			// value `self` expects `Struct` in C.
			if recvIsPtr {
				recv = &Unary{Op: "*", Operand: recv, T: sig.Receiver}
			}
			args = append(args, recv)
			varFlags = append(varFlags, false)
		}
		for i, a := range call.Args {
			args = append(args, l.lowerExpr(a, out))
			varFlags = append(varFlags, sig.Params[i+1].IsVar)
		}
		return &Call{
			Target:   MangleFunc(sig),
			Args:     args,
			VarFlags: varFlags,
			T:        sig.Return,
		}
	}
	ident := call.Callee.(*ast.IdentExpr)
	sig := l.sem.Funcs[ident.Name]
	args := make([]Expr, 0, len(call.Args))
	varFlags := make([]bool, 0, len(call.Args))
	for i, a := range call.Args {
		args = append(args, l.lowerExpr(a, out))
		varFlags = append(varFlags, sig.Params[i].IsVar)
	}
	return &Call{
		Target:   MangleFunc(sig),
		Args:     args,
		VarFlags: varFlags,
		T:        sig.Return,
	}
}

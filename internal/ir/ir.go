package ir

import (
	"fmt"
	"strings"

	"lin/internal/ast"
	"lin/internal/sem"
)

// Program is the single-layer typed IR consumed by cgen.
type Program struct {
	Structs    []*sem.StructType
	Enums      []*sem.EnumType
	Traits     []*sem.TraitType
	TraitImpls []*sem.TraitImpl
	Consts     []*ConstDecl
	Funcs      []*Func
	Closures   []*ClosureDecl
}

type ClosureCapture struct {
	Name string
	Type sem.Type
}

type ClosureDecl struct {
	ID       int
	FnName   string
	EnvName  string // Empty if no captures
	Captures []ClosureCapture
	Params   []Param
	Return   sem.Type
	Body     []Stmt
	FuncType *sem.FuncType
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

type ForEachStmt struct {
	VarName  string
	ElemType sem.Type
	Iter     Expr // *ListType or *SliceType
	Body     []Stmt
}

func (*ForEachStmt) irStmt() {}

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

type EnumConstruct struct {
	Enum    *sem.EnumType
	Variant int
	Args    []Expr
}

func (e *EnumConstruct) Type() sem.Type { return e.Enum }
func (*EnumConstruct) irExpr()          {}

type EnumTag struct {
	Value Expr
}

func (*EnumTag) Type() sem.Type { return sem.TypI32 }
func (*EnumTag) irExpr()        {}

type EnumField struct {
	Value   Expr
	Enum    *sem.EnumType
	Variant int
	Index   int
	T       sem.Type
}

func (e *EnumField) Type() sem.Type { return e.T }
func (*EnumField) irExpr()          {}

type DynBox struct {
	Value Expr
	Impl  *sem.TraitImpl
	T     *sem.DynType
}

func (e *DynBox) Type() sem.Type { return e.T }
func (*DynBox) irExpr()          {}

type DynCall struct {
	Receiver Expr
	Trait    *sem.TraitType
	Method   string
	Args     []Expr
	VarFlags []bool
	T        sem.Type
}

func (e *DynCall) Type() sem.Type { return e.T }
func (*DynCall) irExpr()          {}

type ClosureMake struct {
	Decl         *ClosureDecl
	CaptureExprs []Expr
	T            *sem.FuncType
}

func (e *ClosureMake) Type() sem.Type { return e.T }
func (*ClosureMake) irExpr()          {}

type ClosureCall struct {
	Callee Expr
	Args   []Expr
	T      sem.Type
}

func (e *ClosureCall) Type() sem.Type { return e.T }
func (*ClosureCall) irExpr()          {}

type ListLit struct {
	Elements []Expr
	T        *sem.ListType
}

func (e *ListLit) Type() sem.Type { return e.T }
func (*ListLit) irExpr()          {}

type Index struct {
	Base  Expr
	Index Expr
	T     sem.Type
}

func (e *Index) Type() sem.Type { return e.T }
func (*Index) irExpr()          {}

type Slice struct {
	Base      Expr
	Start     Expr // Optional
	End       Expr // Optional
	Inclusive bool
	T         *sem.SliceType
}

func (e *Slice) Type() sem.Type { return e.T }
func (*Slice) irExpr()          {}

type RuntimeCall struct {
	Kind     string
	Recv     Expr   // Optional (for method calls)
	RecvType sem.Type
	Args     []Expr
	T        sem.Type
}

func (e *RuntimeCall) Type() sem.Type { return e.T }
func (*RuntimeCall) irExpr()          {}

type BuiltinCall struct {
	Name string // "Print", "Println", or "Assert"
	Arg  Expr
	Arg2 Expr // Used by Assert(cond, msg)
}

func (*BuiltinCall) Type() sem.Type { return sem.TypUnit }
func (*BuiltinCall) irExpr()        {}

// --- Lowering ---

// Lower converts a typechecked sem.Program into single-layer Typed IR.
func Lower(prog *sem.Program) *Program {
	l := &lowerer{sem: prog}
	out := &Program{
		Traits:     prog.TraitOrder,
		TraitImpls: prog.TraitImpls,
	}
	for _, st := range prog.StructOrder {
		if len(st.TypeParams) == 0 {
			out.Structs = append(out.Structs, st)
		}
	}
	for _, en := range prog.EnumOrder {
		if len(en.TypeParams) == 0 {
			out.Enums = append(out.Enums, en)
		}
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
		if sig.Decl.Body == nil || len(sig.TypeParams) > 0 {
			continue
		}
		out.Funcs = append(out.Funcs, l.lowerFunc(sig, nil, MangleFunc(sig)))
	}
	for _, inst := range prog.FuncInsts {
		if inst.Sig.Decl.Body == nil {
			continue
		}
		env := map[*sem.TypeParamType]sem.Type{}
		for i, tp := range inst.Sig.TypeParams {
			if i < len(inst.TypeArgs) {
				env[tp] = inst.TypeArgs[i]
			}
		}
		out.Funcs = append(out.Funcs, l.lowerFunc(inst.Sig, env, MangleFuncInst(inst)))
	}
	out.Closures = l.closures
	return out
}

type lowerer struct {
	sem        *sem.Program
	tmpSeq     int
	closureSeq int
	closures   []*ClosureDecl
	varParams  map[string]bool
	typeEnv    map[*sem.TypeParamType]sem.Type
}

func (l *lowerer) nextTemp() string {
	l.tmpSeq++
	return fmt.Sprintf("_lin_t%d", l.tmpSeq)
}

func (l *lowerer) subst(t sem.Type) sem.Type {
	if t == nil || len(l.typeEnv) == 0 {
		return t
	}
	switch v := t.(type) {
	case *sem.TypeParamType:
		if rep, ok := l.typeEnv[v]; ok {
			return rep
		}
		return v
	case *sem.PointerType:
		return &sem.PointerType{Elem: l.subst(v.Elem)}
	case *sem.ListType:
		return &sem.ListType{Elem: l.subst(v.Elem)}
	case *sem.SliceType:
		return &sem.SliceType{Elem: l.subst(v.Elem)}
	case *sem.MapType:
		return &sem.MapType{Key: l.subst(v.Key), Val: l.subst(v.Val)}
	case *sem.SetType:
		return &sem.SetType{Elem: l.subst(v.Elem)}
	case *sem.ChannelType:
		return &sem.ChannelType{Elem: l.subst(v.Elem)}
	case *sem.MutexType:
		return &sem.MutexType{Elem: l.subst(v.Elem)}
	case *sem.StructType:
		if v.Origin != nil && len(v.TypeArgs) > 0 {
			key := instKey(v.Origin.Name, l.substSlice(v.TypeArgs))
			if inst, ok := l.sem.InstStructs[key]; ok {
				return inst
			}
		}
		return v
	case *sem.EnumType:
		if v.Origin != nil && len(v.TypeArgs) > 0 {
			key := instKey(v.Origin.Name, l.substSlice(v.TypeArgs))
			if inst, ok := l.sem.InstEnums[key]; ok {
				return inst
			}
		}
		return v
	default:
		return t
	}
}

func (l *lowerer) substSlice(ts []sem.Type) []sem.Type {
	out := make([]sem.Type, len(ts))
	for i, t := range ts {
		out[i] = l.subst(t)
	}
	return out
}

func instKey(base string, args []sem.Type) string {
	if len(args) == 0 {
		return base
	}
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = sem.TypeKey(a)
	}
	return base + "__" + strings.Join(parts, "_")
}

func MangleFuncInst(inst *sem.FuncInst) string {
	return "lin_g_" + inst.Key
}

func MangleFunc(sig *sem.FuncSig) string {
	if sig.Trait != nil && sig.Receiver != nil {
		return fmt.Sprintf("lin_tm_%s_%s_%s", sig.Trait.Name, sig.Receiver.String(), sig.Name)
	}
	if sig.Receiver != nil {
		return fmt.Sprintf("lin_m_%s_%s", sig.Receiver.String(), sig.Name)
	}
	return fmt.Sprintf("lin_fn_%s", sig.Name)
}

func (l *lowerer) lowerFunc(sig *sem.FuncSig, env map[*sem.TypeParamType]sem.Type, mangled string) *Func {
	l.varParams = map[string]bool{}
	l.typeEnv = env
	retType := l.subst(sig.Return)
	fn := &Func{
		Name:        sig.Name,
		MangledName: mangled,
		Return:      retType,
	}
	for _, p := range sig.Params {
		passByCPtr := p.IsVar && !p.IsSelf
		if passByCPtr {
			l.varParams[p.Name] = true
		}
		fn.Params = append(fn.Params, Param{
			Name:  p.Name,
			Type:  l.subst(p.Type),
			IsVar: passByCPtr,
		})
	}
	fn.Body = l.lowerBlockStmts(sig.Decl.Body, retType != sem.TypUnit)
	l.typeEnv = nil
	return fn
}

func (l *lowerer) lowerBlockStmts(b *ast.BlockExpr, returnTail bool) []Stmt {
	var out []Stmt
	for _, s := range b.Stmts {
		l.lowerStmt(s, &out)
	}
	if b.Tail != nil {
		if returnTail {
			val := l.lowerExpr(b.Tail, &out)
			out = append(out, &ReturnStmt{Value: val})
		} else {
			l.lowerStmt(&ast.ExprStmt{Expr: b.Tail}, &out)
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
		case *ast.MatchExpr:
			l.lowerMatch(e, "", out)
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
		if bin, ok := e.Iter.(*ast.BinaryExpr); ok && (bin.Op == ".." || bin.Op == "..=") {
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
		iter := l.lowerExpr(e.Iter, out)
		var elemType sem.Type
		switch it := iter.Type().(type) {
		case *sem.ListType:
			elemType = it.Elem
		case *sem.SliceType:
			elemType = it.Elem
		}
		*out = append(*out, &ForEachStmt{
			VarName:  e.VarName,
			ElemType: elemType,
			Iter:     iter,
			Body:     l.lowerBlockStmts(e.Body, false),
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

func needsGCRoot(t sem.Type) bool {
	switch v := t.(type) {
	case *sem.PointerType, *sem.ListType, *sem.MapType, *sem.SetType, *sem.ChannelType, *sem.MutexType, *sem.StructType, *sem.EnumType, *sem.DynType, *sem.FuncType:
		return true
	case *sem.BasicType:
		return v.Kind == sem.BasicString || v.Kind == sem.BasicStringBuilder || v.Kind == sem.BasicTask
	}
	return false
}

func (l *lowerer) spillGC(e Expr, out *[]Stmt) Expr {
	if e == nil {
		return nil
	}
	switch e.(type) {
	case *VarRef, *IntLit, *FloatLit, *BoolLit, *CharLit, *StringLit:
		return e
	}
	t := e.Type()
	if !needsGCRoot(t) {
		return e
	}
	tmp := l.nextTemp()
	*out = append(*out, &VarDeclStmt{Name: tmp, Type: t, Value: e})
	return &VarRef{Name: tmp, T: t}
}

func (l *lowerer) lowerExpr(e ast.Expr, out *[]Stmt) Expr {
	res := l.lowerExprInner(e, out)
	if impl, ok := l.sem.DynBoxes[e]; ok {
		return &DynBox{Value: res, Impl: impl, T: &sem.DynType{Trait: impl.Trait}}
	}
	return res
}

func (l *lowerer) lowerExprInner(e ast.Expr, out *[]Stmt) Expr {
	t := l.subst(l.sem.ExprTypes[e])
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
		lhs := l.spillGC(l.lowerExpr(v.Left, out), out)
		rhs := l.spillGC(l.lowerExpr(v.Right, out), out)
		return &Binary{Op: v.Op, Left: lhs, Right: rhs, T: t}
	case *ast.CastExpr:
		return &Cast{Expr: l.lowerExpr(v.Expr, out), T: t}
	case *ast.FieldExpr:
		if ref, ok := l.sem.EnumVariants[v]; ok {
			return &EnumConstruct{Enum: ref.Enum, Variant: ref.Variant}
		}
		// Imported package constant access
		if ident, ok := v.Base.(*ast.IdentExpr); ok {
			if b, ok := l.sem.IdentBindings[ident]; ok && b.IsConst {
				return &VarRef{Name: b.Name, T: t, IsConst: true}
			}
		}
		base := l.lowerExpr(v.Base, out)
		_, viaPtr := base.Type().(*sem.PointerType)
		return &FieldAccess{Base: base, Field: v.Field, ViaPtr: viaPtr, T: t}
	case *ast.StructLitExpr:
		st := t.(*sem.StructType)
		// Order fields in declaration order for clean C compound literals.
		byName := map[string]Expr{}
		for _, f := range v.Fields {
			byName[f.Name] = l.spillGC(l.lowerExpr(f.Value, out), out)
		}
		fields := make([]FieldInit, 0, len(st.Fields))
		for _, sf := range st.Fields {
			fields = append(fields, FieldInit{Name: sf.Name, Value: byName[sf.Name]})
		}
		return &StructLit{Struct: st, Fields: fields}
	case *ast.ListLitExpr:
		elems := make([]Expr, len(v.Elements))
		for i, el := range v.Elements {
			elems[i] = l.spillGC(l.lowerExpr(el, out), out)
		}
		return &ListLit{Elements: elems, T: t.(*sem.ListType)}
	case *ast.IndexExpr:
		base := l.lowerExpr(v.Base, out)
		idx := l.lowerExpr(v.Index, out)
		return &Index{Base: base, Index: idx, T: t}
	case *ast.SliceExpr:
		base := l.lowerExpr(v.Base, out)
		var start, end Expr
		if v.Start != nil {
			start = l.lowerExpr(v.Start, out)
		}
		if v.End != nil {
			end = l.lowerExpr(v.End, out)
		}
		return &Slice{Base: base, Start: start, End: end, Inclusive: v.Inclusive, T: t.(*sem.SliceType)}
	case *ast.CallExpr:
		return l.lowerCall(v, out)
	case *ast.BlockExpr:
		tmp := l.nextTemp()
		*out = append(*out, &VarDeclStmt{Name: tmp, Type: t})
		body := l.lowerBlockAssign(v, tmp)
		*out = append(*out, &BlockStmt{Stmts: body})
		return &VarRef{Name: tmp, T: t}
	case *ast.IfExpr:
		if t == sem.TypUnit {
			l.lowerIfStmt(v, out)
			return &IntLit{Value: "0", T: sem.TypUnit}
		}
		tmp := l.nextTemp()
		*out = append(*out, &VarDeclStmt{Name: tmp, Type: t})
		l.lowerIfValue(v, tmp, out)
		return &VarRef{Name: tmp, T: t}
	case *ast.MatchExpr:
		if t == sem.TypUnit {
			l.lowerMatch(v, "", out)
			return &IntLit{Value: "0", T: sem.TypUnit}
		}
		tmp := l.nextTemp()
		*out = append(*out, &VarDeclStmt{Name: tmp, Type: t})
		l.lowerMatch(v, tmp, out)
		return &VarRef{Name: tmp, T: t}
	case *ast.LambdaExpr:
		return l.lowerLambda(v, out)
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

func (l *lowerer) lowerMatch(m *ast.MatchExpr, target string, out *[]Stmt) {
	val := l.lowerExpr(m.Value, out)
	scrutName := l.nextTemp()
	*out = append(*out, &VarDeclStmt{Name: scrutName, Type: val.Type(), Value: val})
	scrut := &VarRef{Name: scrutName, T: val.Type()}

	// Build nested if-else chain from last arm backwards.
	var chain []Stmt
	for i := len(m.Arms) - 1; i >= 0; i-- {
		arm := m.Arms[i]
		cond, bindings := l.lowerPattern(arm.Pattern, scrut)
		var armStmts []Stmt
		armStmts = append(armStmts, bindings...)
		if target != "" {
			bodyVal := l.lowerExpr(arm.Body, &armStmts)
			armStmts = append(armStmts, &AssignStmt{
				Op:    "=",
				Left:  &VarRef{Name: target, T: bodyVal.Type()},
				Right: bodyVal,
			})
		} else {
			if blk, ok := arm.Body.(*ast.BlockExpr); ok {
				armStmts = append(armStmts, l.lowerBlockStmts(blk, false)...)
			} else {
				bodyVal := l.lowerExpr(arm.Body, &armStmts)
				armStmts = append(armStmts, &ExprStmt{Expr: bodyVal})
			}
		}
		if cond == nil {
			chain = []Stmt{&BlockStmt{Stmts: armStmts}}
		} else {
			chain = []Stmt{&IfStmt{Cond: cond, Then: armStmts, Else: chain}}
		}
	}
	*out = append(*out, chain...)
}

func (l *lowerer) lowerPattern(pat ast.Pattern, val Expr) (Expr, []Stmt) {
	switch p := pat.(type) {
	case *ast.WildcardPattern:
		return nil, nil
	case *ast.IdentPattern:
		return nil, []Stmt{&VarDeclStmt{Name: p.Name, Type: val.Type(), Value: val}}
	case *ast.LiteralPattern:
		var pre []Stmt
		lit := l.lowerExpr(p.Expr, &pre)
		return &Binary{Op: "==", Left: val, Right: lit, T: sem.TypBool}, pre
	case *ast.VariantPattern:
		ref := l.sem.EnumVariants[p]
		var cond Expr = &Binary{
			Op:    "==",
			Left:  &EnumTag{Value: val},
			Right: &IntLit{Value: fmt.Sprintf("%d", ref.Variant), T: sem.TypI32},
			T:     sem.TypBool,
		}
		var binds []Stmt
		variant := ref.Enum.Variants[ref.Variant]
		for i, sub := range p.Args {
			fieldExpr := &EnumField{
				Value:   val,
				Enum:    ref.Enum,
				Variant: ref.Variant,
				Index:   i,
				T:       variant.Fields[i],
			}
			subCond, subBinds := l.lowerPattern(sub, fieldExpr)
			if subCond != nil {
				cond = &Binary{Op: "&&", Left: cond, Right: subCond, T: sem.TypBool}
			}
			binds = append(binds, subBinds...)
		}
		return cond, binds
	default:
		return nil, nil
	}
}

func (l *lowerer) lowerLambda(lam *ast.LambdaExpr, out *[]Stmt) Expr {
	info := l.sem.Lambdas[lam]
	l.closureSeq++
	id := l.closureSeq

	ft := l.subst(info.FuncType).(*sem.FuncType)
	var capExprs []Expr
	var capFields []ClosureCapture
	for _, cap := range info.Captures {
		ct := l.subst(cap.Type)
		capFields = append(capFields, ClosureCapture{Name: cap.Name, Type: ct})
		if cap.Init != nil {
			capExprs = append(capExprs, l.lowerExpr(cap.Init, out))
		} else {
			capExprs = append(capExprs, &VarRef{
				Name:  cap.Name,
				T:     ct,
				IsVar: l.varParams[cap.Name],
			})
		}
	}

	var envName string
	if len(capFields) > 0 {
		envName = fmt.Sprintf("lin_Env_%d", id)
	}
	decl := &ClosureDecl{
		ID:       id,
		FnName:   fmt.Sprintf("lin_cl_%d", id),
		EnvName:  envName,
		Captures: capFields,
		Return:   ft.Return,
		FuncType: ft,
	}
	for i, p := range info.Params {
		decl.Params = append(decl.Params, Param{
			Name:  p.Name,
			Type:  ft.Params[i],
			IsVar: p.IsVar,
		})
	}

	// Lower lambda body in isolated varParams map.
	prevVarParams := l.varParams
	l.varParams = map[string]bool{}
	var bodyStmts []Stmt
	// Unpack captures from `_env` into local variables at start of closure function.
	if envName != "" {
		for _, cf := range capFields {
			bodyStmts = append(bodyStmts, &VarDeclStmt{
				Name:  cf.Name,
				Type:  cf.Type,
				Value: &FieldAccess{Base: &VarRef{Name: "_lin_env_typed", T: &sem.PointerType{Elem: sem.TypInvalid}}, Field: cf.Name, ViaPtr: true, T: cf.Type},
			})
		}
	}
	if blk, ok := lam.Body.(*ast.BlockExpr); ok {
		bodyStmts = append(bodyStmts, l.lowerBlockStmts(blk, ft.Return != sem.TypUnit)...)
	} else {
		val := l.lowerExpr(lam.Body, &bodyStmts)
		if ft.Return != sem.TypUnit {
			bodyStmts = append(bodyStmts, &ReturnStmt{Value: val})
		} else {
			bodyStmts = append(bodyStmts, &ExprStmt{Expr: val})
		}
	}
	l.varParams = prevVarParams

	decl.Body = bodyStmts
	l.closures = append(l.closures, decl)
	return &ClosureMake{Decl: decl, CaptureExprs: capExprs, T: ft}
}

func (l *lowerer) lowerCall(call *ast.CallExpr, out *[]Stmt) Expr {
	if rc, ok := l.sem.RuntimeCalls[call]; ok {
		var recv Expr
		if field, isField := call.Callee.(*ast.FieldExpr); isField {
			recv = l.spillGC(l.lowerExpr(field.Base, out), out)
		}
		args := make([]Expr, len(call.Args))
		for i, a := range call.Args {
			args[i] = l.spillGC(l.lowerExpr(a, out), out)
		}
		return &RuntimeCall{
			Kind:     rc.Kind,
			Recv:     recv,
			RecvType: l.subst(rc.RecvType),
			Args:     args,
			T:        l.subst(l.sem.ExprTypes[call]),
		}
	}
	if ft, ok := l.sem.ClosureCalls[call]; ok {
		callee := l.spillGC(l.lowerExpr(call.Callee, out), out)
		args := make([]Expr, 0, len(call.Args))
		for _, a := range call.Args {
			args = append(args, l.spillGC(l.lowerExpr(a, out), out))
		}
		return &ClosureCall{
			Callee: callee,
			Args:   args,
			T:      l.subst(ft.Return),
		}
	}
	if ref, ok := l.sem.EnumVariants[call]; ok {
		args := make([]Expr, 0, len(call.Args))
		for _, a := range call.Args {
			args = append(args, l.spillGC(l.lowerExpr(a, out), out))
		}
		return &EnumConstruct{Enum: ref.Enum, Variant: ref.Variant, Args: args}
	}
	if builtin, ok := l.sem.BuiltinCalls[call]; ok {
		arg := l.lowerExpr(call.Args[0], out)
		var arg2 Expr
		if len(call.Args) > 1 {
			arg2 = l.lowerExpr(call.Args[1], out)
		}
		return &BuiltinCall{Name: builtin, Arg: arg, Arg2: arg2}
	}
	if genericTrait, ok := l.sem.GenericTraitCalls[call]; ok {
		field := call.Callee.(*ast.FieldExpr)
		recv := l.lowerExpr(field.Base, out)
		concreteRecv := recv.Type()
		if ptr, isPtr := concreteRecv.(*sem.PointerType); isPtr {
			concreteRecv = ptr.Elem
		}
		var targetSig *sem.FuncSig
		for _, impl := range l.sem.TraitImpls {
			if impl.Trait == genericTrait.Trait && sem.Equal(impl.Target, concreteRecv) {
				targetSig = impl.Methods[genericTrait.Method.Name]
				break
			}
		}
		args := []Expr{recv}
		varFlags := []bool{false}
		if targetSig != nil && targetSig.Params[0].IsVar {
			_, isPtr := recv.Type().(*sem.PointerType)
			varFlags[0] = !isPtr
		} else if _, isPtr := recv.Type().(*sem.PointerType); isPtr {
			args[0] = &Unary{Op: "*", Operand: recv, T: concreteRecv}
		}
		for i, a := range call.Args {
			args = append(args, l.lowerExpr(a, out))
			varFlags = append(varFlags, genericTrait.Method.Params[i+1].IsVar)
		}
		mangled := ""
		if targetSig != nil {
			mangled = MangleFunc(targetSig)
		}
		return &Call{
			Target:   mangled,
			Args:     args,
			VarFlags: varFlags,
			T:        l.subst(genericTrait.Method.Return),
		}
	}
	if dynInfo, ok := l.sem.DynCalls[call]; ok {
		field := call.Callee.(*ast.FieldExpr)
		recv := l.lowerExpr(field.Base, out)
		args := make([]Expr, 0, len(call.Args))
		varFlags := make([]bool, 0, len(call.Args))
		for i, a := range call.Args {
			args = append(args, l.lowerExpr(a, out))
			varFlags = append(varFlags, dynInfo.Method.Params[i+1].IsVar)
		}
		return &DynCall{
			Receiver: recv,
			Trait:    dynInfo.Trait,
			Method:   dynInfo.Method.Name,
			Args:     args,
			VarFlags: varFlags,
			T:        dynInfo.Method.Return,
		}
	}
	if sig, ok := l.sem.MethodCalls[call]; ok {
		if sig.Receiver == nil {
			// Qualified imported package function call: alias.Func(args...)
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
				T:        l.subst(l.sem.ExprTypes[call]),
			}
		}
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
				recv = &Unary{Op: "*", Operand: recv, T: l.subst(sig.Receiver)}
			}
			args = append(args, recv)
			varFlags = append(varFlags, false)
		}
		for i, a := range call.Args {
			argExpr := l.lowerExpr(a, out)
			if !sig.Params[i+1].IsVar {
				argExpr = l.spillGC(argExpr, out)
			}
			args = append(args, argExpr)
			varFlags = append(varFlags, sig.Params[i+1].IsVar)
		}
		targetName := MangleFunc(sig)
		if inst, isGen := l.sem.GenericCalls[call]; isGen {
			targetName = MangleFuncInst(inst)
		}
		return &Call{
			Target:   targetName,
			Args:     args,
			VarFlags: varFlags,
			T:        l.subst(l.sem.ExprTypes[call]),
		}
	}
	if inst, isGen := l.sem.GenericCalls[call]; isGen {
		args := make([]Expr, 0, len(call.Args))
		varFlags := make([]bool, 0, len(call.Args))
		for i, a := range call.Args {
			argExpr := l.lowerExpr(a, out)
			if !inst.Sig.Params[i].IsVar {
				argExpr = l.spillGC(argExpr, out)
			}
			args = append(args, argExpr)
			varFlags = append(varFlags, inst.Sig.Params[i].IsVar)
		}
		return &Call{
			Target:   MangleFuncInst(inst),
			Args:     args,
			VarFlags: varFlags,
			T:        l.subst(l.sem.ExprTypes[call]),
		}
	}
	ident := call.Callee.(*ast.IdentExpr)
	sig := l.sem.Funcs[ident.Name]
	args := make([]Expr, 0, len(call.Args))
	varFlags := make([]bool, 0, len(call.Args))
	for i, a := range call.Args {
		argExpr := l.lowerExpr(a, out)
		if !sig.Params[i].IsVar {
			argExpr = l.spillGC(argExpr, out)
		}
		args = append(args, argExpr)
		varFlags = append(varFlags, sig.Params[i].IsVar)
	}
	return &Call{
		Target:   MangleFunc(sig),
		Args:     args,
		VarFlags: varFlags,
		T:        sig.Return,
	}
}

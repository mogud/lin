package sem

import (
	"lin/internal/ast"
	"lin/internal/diag"
)

// Binding describes a resolved local variable, parameter, or constant.
type Binding struct {
	Name    string
	Type    Type
	IsVar   bool
	IsParam bool
	IsConst bool
}

// Program holds the typed semantic model for a checked file.
type Program struct {
	File          *ast.File
	Structs       map[string]*StructType
	StructOrder   []*StructType
	Funcs         map[string]*FuncSig
	FuncOrder     []*FuncSig
	Consts        map[string]*Binding
	ExprTypes     map[ast.Expr]Type
	IdentBindings map[*ast.IdentExpr]*Binding
	MethodCalls   map[*ast.CallExpr]*FuncSig
	BuiltinCalls  map[*ast.CallExpr]string
}

// Check performs single-pass declaration resolution and type checking on file.
func Check(file *ast.File) (*Program, diag.List) {
	prog := &Program{
		File:          file,
		Structs:       map[string]*StructType{},
		Funcs:         map[string]*FuncSig{},
		Consts:        map[string]*Binding{},
		ExprTypes:     map[ast.Expr]Type{},
		IdentBindings: map[*ast.IdentExpr]*Binding{},
		MethodCalls:   map[*ast.CallExpr]*FuncSig{},
		BuiltinCalls:  map[*ast.CallExpr]string{},
	}
	c := &checker{prog: prog}
	c.collectDecls()
	c.checkBodies()
	return prog, c.diags
}

type scope struct {
	parent   *scope
	bindings map[string]*Binding
}

func (s *scope) lookup(name string) *Binding {
	for cur := s; cur != nil; cur = cur.parent {
		if b, ok := cur.bindings[name]; ok {
			return b
		}
	}
	return nil
}

func (s *scope) define(b *Binding) bool {
	if _, exists := s.bindings[b.Name]; exists {
		return false
	}
	s.bindings[b.Name] = b
	return true
}

type checker struct {
	prog       *Program
	diags      diag.List
	curFunc    *FuncSig
	curScope   *scope
	loopDepth  int
	globalScope *scope
}

func (c *checker) pushScope() {
	c.curScope = &scope{parent: c.curScope, bindings: map[string]*Binding{}}
}

func (c *checker) popScope() {
	c.curScope = c.curScope.parent
}

func (c *checker) collectDecls() {
	c.globalScope = &scope{bindings: map[string]*Binding{}}
	c.curScope = c.globalScope

	// 1. Register struct type names first (enables recursive pointers like `*Node`).
	for _, decl := range c.prog.File.Decls {
		st, ok := decl.(*ast.StructDecl)
		if !ok {
			continue
		}
		if _, exists := c.prog.Structs[st.Name]; exists {
			c.diags.Errorf(st.Span(), "SEM001", "重复定义的 struct %q", st.Name)
			continue
		}
		info := &StructType{
			Name:    st.Name,
			Methods: map[string]*FuncSig{},
			Decl:    st,
		}
		c.prog.Structs[st.Name] = info
		c.prog.StructOrder = append(c.prog.StructOrder, info)
	}

	// 2. Resolve struct fields.
	for _, info := range c.prog.StructOrder {
		seen := map[string]bool{}
		for _, f := range info.Decl.Fields {
			if seen[f.Name] {
				c.diags.Errorf(f.S, "SEM002", "struct %q 中重复定义字段 %q", info.Name, f.Name)
				continue
			}
			seen[f.Name] = true
			ft := c.resolveType(f.Type)
			info.Fields = append(info.Fields, FieldInfo{
				Name: f.Name,
				Type: ft,
				Pub:  f.Pub,
			})
		}
	}

	// 3. Collect top-level consts, funcs, and inherent impl methods.
	for _, decl := range c.prog.File.Decls {
		switch d := decl.(type) {
		case *ast.ConstDecl:
			var declared Type
			if d.Type != nil {
				declared = c.resolveType(d.Type)
			}
			valType := c.checkExpr(d.Value, declared)
			if declared != nil && !Equal(declared, valType) {
				c.diags.Errorf(d.Span(), "SEM003", "常量 %q 类型不匹配：期望 %s，实际 %s", d.Name, declared, valType)
			}
			finalType := valType
			if declared != nil {
				finalType = declared
			}
			b := &Binding{Name: d.Name, Type: finalType, IsConst: true}
			if !c.globalScope.define(b) {
				c.diags.Errorf(d.Span(), "SEM001", "重复定义的常量 %q", d.Name)
			} else {
				c.prog.Consts[d.Name] = b
			}

		case *ast.FuncDecl:
			sig := c.resolveFuncSig(d, nil)
			if _, exists := c.prog.Funcs[d.Name]; exists {
				c.diags.Errorf(d.Span(), "SEM001", "重复定义的函数 %q", d.Name)
				continue
			}
			c.prog.Funcs[d.Name] = sig
			c.prog.FuncOrder = append(c.prog.FuncOrder, sig)

		case *ast.ImplDecl:
			if d.Trait != nil {
				continue // Trait impls arrive in M2.
			}
			target := c.resolveType(d.Target)
			st, ok := target.(*StructType)
			if !ok {
				if target != TypInvalid {
					c.diags.Errorf(d.Target.Span(), "SEM004", "impl 目标必须是已定义的 struct，实际为 %s", target)
				}
				continue
			}
			for _, m := range d.Methods {
				sig := c.resolveFuncSig(m, st)
				if _, exists := st.Methods[m.Name]; exists {
					c.diags.Errorf(m.Span(), "SEM001", "struct %q 中重复定义方法 %q", st.Name, m.Name)
					continue
				}
				st.Methods[m.Name] = sig
				c.prog.FuncOrder = append(c.prog.FuncOrder, sig)
			}
		}
	}
}

func (c *checker) resolveFuncSig(d *ast.FuncDecl, recv *StructType) *FuncSig {
	sig := &FuncSig{
		Name:     d.Name,
		Receiver: recv,
		Return:   TypUnit,
		Decl:     d,
	}
	if d.ReturnType != nil {
		sig.Return = c.resolveType(d.ReturnType)
	}
	for _, p := range d.Params {
		if p.IsSelf {
			if recv == nil {
				c.diags.Errorf(p.S, "SEM005", "顶层函数不能使用 self 参数")
				continue
			}
			var selfType Type = recv
			if p.IsVar {
				selfType = &PointerType{Elem: recv}
			}
			sig.Params = append(sig.Params, ParamInfo{
				Name:   "self",
				Type:   selfType,
				IsVar:  p.IsVar,
				IsSelf: true,
			})
			continue
		}
		pt := c.resolveType(p.Type)
		sig.Params = append(sig.Params, ParamInfo{
			Name:  p.Name,
			Type:  pt,
			IsVar: p.IsVar,
		})
	}
	return sig
}

func (c *checker) checkBodies() {
	for _, sig := range c.prog.FuncOrder {
		if sig.Decl.Body == nil {
			continue
		}
		c.curFunc = sig
		c.pushScope()
		for _, p := range sig.Params {
			b := &Binding{
				Name:    p.Name,
				Type:    p.Type,
				IsVar:   p.IsVar,
				IsParam: true,
			}
			if !c.curScope.define(b) {
				c.diags.Errorf(sig.Decl.Span(), "SEM006", "函数 %q 中重复定义参数 %q", sig.Name, p.Name)
			}
		}
		bodyType := c.checkBlock(sig.Decl.Body, sig.Return)
		if sig.Return != TypUnit && sig.Decl.Body.Tail != nil && !Equal(sig.Return, bodyType) {
			c.diags.Errorf(sig.Decl.Body.Tail.Span(), "SEM007", "函数 %q 返回值类型不匹配：期望 %s，实际 %s", sig.Name, sig.Return, bodyType)
		}
		c.popScope()
		c.curFunc = nil
	}
}

func (c *checker) resolveType(te ast.TypeExpr) Type {
	if te == nil {
		return TypInvalid
	}
	switch t := te.(type) {
	case *ast.NamedType:
		if len(t.Path) == 1 {
			if b, ok := builtinTypes[t.Path[0]]; ok {
				return b
			}
			if st, ok := c.prog.Structs[t.Path[0]]; ok {
				return st
			}
		}
		c.diags.Errorf(t.Span(), "SEM008", "未定义的类型 %q", t.Path[0])
		return TypInvalid
	case *ast.PointerType:
		elem := c.resolveType(t.Elem)
		if elem == TypInvalid {
			return TypInvalid
		}
		return &PointerType{Elem: elem}
	default:
		c.diags.Errorf(te.Span(), "SEM009", "当前阶段尚不支持该类型语法")
		return TypInvalid
	}
}

func (c *checker) checkBlock(b *ast.BlockExpr, expected Type) Type {
	c.pushScope()
	for _, s := range b.Stmts {
		c.checkStmt(s)
	}
	var res Type = TypUnit
	if b.Tail != nil {
		res = c.checkExpr(b.Tail, expected)
	}
	c.popScope()
	c.prog.ExprTypes[b] = res
	return res
}

func (c *checker) checkStmt(s ast.Stmt) {
	switch st := s.(type) {
	case *ast.BindingStmt:
		var declared Type
		if st.Type != nil {
			declared = c.resolveType(st.Type)
		}
		valType := c.checkExpr(st.Value, declared)
		if declared != nil && !Equal(declared, valType) {
			c.diags.Errorf(st.Span(), "SEM010", "变量 %q 初始化类型不匹配：期望 %s，实际 %s", st.Name, declared, valType)
		}
		finalType := valType
		if declared != nil {
			finalType = declared
		}
		b := &Binding{Name: st.Name, Type: finalType, IsVar: st.IsVar}
		if !c.curScope.define(b) {
			c.diags.Errorf(st.Span(), "SEM001", "同一作用域内重复定义变量 %q", st.Name)
		}

	case *ast.AssignStmt:
		lt := c.checkExpr(st.Left, nil)
		if !c.isAssignable(st.Left) {
			c.diags.Errorf(st.Left.Span(), "SEM011", "不能对不可变位置赋值")
		}
		rt := c.checkExpr(st.Right, lt)
		if st.Op == "=" {
			if !Equal(lt, rt) {
				c.diags.Errorf(st.Span(), "SEM012", "赋值类型不匹配：左侧为 %s，右侧为 %s", lt, rt)
			}
		} else {
			if !IsNumeric(lt) || !Equal(lt, rt) {
				c.diags.Errorf(st.Span(), "SEM012", "复合赋值 %s 要求相同数值类型，实际为 %s 与 %s", st.Op, lt, rt)
			}
		}

	case *ast.ReturnStmt:
		if c.curFunc == nil {
			c.diags.Errorf(st.Span(), "SEM013", "return 只能出现在函数体内")
			return
		}
		if st.Value == nil {
			if !Equal(c.curFunc.Return, TypUnit) {
				c.diags.Errorf(st.Span(), "SEM007", "函数 %q 期望返回 %s，但 return 未提供值", c.curFunc.Name, c.curFunc.Return)
			}
			return
		}
		vt := c.checkExpr(st.Value, c.curFunc.Return)
		if !Equal(c.curFunc.Return, vt) {
			c.diags.Errorf(st.Value.Span(), "SEM007", "return 类型不匹配：期望 %s，实际 %s", c.curFunc.Return, vt)
		}

	case *ast.BreakStmt:
		if c.loopDepth == 0 {
			c.diags.Errorf(st.Span(), "SEM014", "break 只能出现在循环体内")
		}
		if st.Value != nil {
			c.checkExpr(st.Value, nil)
		}

	case *ast.ContinueStmt:
		if c.loopDepth == 0 {
			c.diags.Errorf(st.Span(), "SEM014", "continue 只能出现在循环体内")
		}

	case *ast.DeferStmt:
		c.checkExpr(st.Expr, nil)

	case *ast.ExprStmt:
		c.checkExpr(st.Expr, nil)
	}
}

func (c *checker) isAssignable(e ast.Expr) bool {
	switch v := e.(type) {
	case *ast.IdentExpr:
		if b := c.prog.IdentBindings[v]; b != nil {
			return b.IsVar
		}
		return false
	case *ast.UnaryExpr:
		return v.Op == "*"
	case *ast.FieldExpr:
		bt := c.prog.ExprTypes[v.Base]
		if _, isPtr := bt.(*PointerType); isPtr {
			return true
		}
		return c.isAssignable(v.Base)
	default:
		return false
	}
}

func (c *checker) checkExpr(e ast.Expr, expected Type) Type {
	if e == nil {
		return TypInvalid
	}
	t := c.checkExprInner(e, expected)
	c.prog.ExprTypes[e] = t
	return t
}

func (c *checker) checkExprInner(e ast.Expr, expected Type) Type {
	switch v := e.(type) {
	case *ast.IntLitExpr:
		if v.Suffix == "" && expected != nil && IsInteger(expected) {
			return expected
		}
		return numericSuffixType(v.Suffix, false)

	case *ast.FloatLitExpr:
		if v.Suffix == "" && expected != nil && IsFloat(expected) {
			return expected
		}
		return numericSuffixType(v.Suffix, true)

	case *ast.StringLitExpr:
		return TypString

	case *ast.CharLitExpr:
		return TypChar

	case *ast.BoolLitExpr:
		return TypBool

	case *ast.IdentExpr:
		if b := c.curScope.lookup(v.Name); b != nil {
			c.prog.IdentBindings[v] = b
			return b.Type
		}
		c.diags.Errorf(v.Span(), "SEM015", "未定义的标识符 %q", v.Name)
		return TypInvalid

	case *ast.UnaryExpr:
		switch v.Op {
		case "-":
			ot := c.checkExpr(v.Operand, expected)
			if ot != TypInvalid && !IsNumeric(ot) {
				c.diags.Errorf(v.Span(), "SEM016", "一元 '-' 要求数值类型，实际为 %s", ot)
				return TypInvalid
			}
			return ot
		case "!":
			ot := c.checkExpr(v.Operand, TypBool)
			if !Equal(ot, TypBool) {
				c.diags.Errorf(v.Span(), "SEM016", "一元 '!' 要求 Bool，实际为 %s", ot)
				return TypInvalid
			}
			return TypBool
		case "~":
			ot := c.checkExpr(v.Operand, expected)
			if ot != TypInvalid && !IsInteger(ot) {
				c.diags.Errorf(v.Span(), "SEM016", "一元 '~' 要求整数类型，实际为 %s", ot)
				return TypInvalid
			}
			return ot
		case "&":
			var elemHint Type
			if ptr, ok := expected.(*PointerType); ok {
				elemHint = ptr.Elem
			}
			ot := c.checkExpr(v.Operand, elemHint)
			if ot == TypInvalid {
				return TypInvalid
			}
			return &PointerType{Elem: ot}
		case "*":
			ot := c.checkExpr(v.Operand, nil)
			if ot == TypInvalid {
				return TypInvalid
			}
			ptr, ok := ot.(*PointerType)
			if !ok {
				c.diags.Errorf(v.Span(), "SEM017", "不能对非指针类型 %s 解引用", ot)
				return TypInvalid
			}
			return ptr.Elem
		default:
			c.diags.Errorf(v.Span(), "SEM016", "未知一元运算符 %q", v.Op)
			return TypInvalid
		}

	case *ast.BinaryExpr:
		switch v.Op {
		case "+", "-", "*", "/", "%":
			lt := c.checkExpr(v.Left, expected)
			rt := c.checkExpr(v.Right, lt)
			if lt == TypInvalid || rt == TypInvalid {
				return TypInvalid
			}
			if v.Op == "+" && Equal(lt, TypString) && Equal(rt, TypString) {
				return TypString
			}
			if !IsNumeric(lt) || !Equal(lt, rt) {
				c.diags.Errorf(v.Span(), "SEM018", "运算符 %q 要求相同数值类型，实际为 %s 与 %s", v.Op, lt, rt)
				return TypInvalid
			}
			return lt
		case "&", "|", "^", "<<", ">>":
			lt := c.checkExpr(v.Left, expected)
			rt := c.checkExpr(v.Right, lt)
			if lt == TypInvalid || rt == TypInvalid {
				return TypInvalid
			}
			if !IsInteger(lt) || !Equal(lt, rt) {
				c.diags.Errorf(v.Span(), "SEM018", "位运算符 %q 要求相同整数类型，实际为 %s 与 %s", v.Op, lt, rt)
				return TypInvalid
			}
			return lt
		case "==", "!=":
			lt := c.checkExpr(v.Left, nil)
			rt := c.checkExpr(v.Right, lt)
			if lt == TypInvalid || rt == TypInvalid {
				return TypInvalid
			}
			if !Equal(lt, rt) {
				c.diags.Errorf(v.Span(), "SEM018", "比较运算符 %q 两侧类型不一致：%s 与 %s", v.Op, lt, rt)
				return TypInvalid
			}
			if !IsComparable(lt) {
				c.diags.Errorf(v.Span(), "SEM018", "类型 %s 不支持默认相等比较", lt)
				return TypInvalid
			}
			return TypBool
		case "<", "<=", ">", ">=":
			lt := c.checkExpr(v.Left, nil)
			rt := c.checkExpr(v.Right, lt)
			if lt == TypInvalid || rt == TypInvalid {
				return TypInvalid
			}
			if !IsNumeric(lt) || !Equal(lt, rt) {
				c.diags.Errorf(v.Span(), "SEM018", "关系运算符 %q 要求相同数值类型，实际为 %s 与 %s", v.Op, lt, rt)
				return TypInvalid
			}
			return TypBool
		case "&&", "||":
			lt := c.checkExpr(v.Left, TypBool)
			rt := c.checkExpr(v.Right, TypBool)
			if !Equal(lt, TypBool) || !Equal(rt, TypBool) {
				c.diags.Errorf(v.Span(), "SEM018", "逻辑运算符 %q 要求 Bool，实际为 %s 与 %s", v.Op, lt, rt)
				return TypInvalid
			}
			return TypBool
		case "..", "..=":
			lt := c.checkExpr(v.Left, TypI64)
			rt := c.checkExpr(v.Right, lt)
			if !IsInteger(lt) || !Equal(lt, rt) {
				c.diags.Errorf(v.Span(), "SEM018", "范围运算符 %q 要求相同整数类型，实际为 %s 与 %s", v.Op, lt, rt)
				return TypInvalid
			}
			return lt
		default:
			c.diags.Errorf(v.Span(), "SEM018", "未知二元运算符 %q", v.Op)
			return TypInvalid
		}

	case *ast.FieldExpr:
		bt := c.checkExpr(v.Base, nil)
		if bt == TypInvalid {
			return TypInvalid
		}
		target := bt
		if ptr, ok := bt.(*PointerType); ok {
			target = ptr.Elem
		}
		st, ok := target.(*StructType)
		if !ok {
			c.diags.Errorf(v.Span(), "SEM019", "类型 %s 没有字段 %q", bt, v.Field)
			return TypInvalid
		}
		idx := st.FieldIndex(v.Field)
		if idx < 0 {
			c.diags.Errorf(v.Span(), "SEM019", "struct %q 没有字段 %q", st.Name, v.Field)
			return TypInvalid
		}
		return st.Fields[idx].Type

	case *ast.StructLitExpr:
		if v.Type == nil {
			c.diags.Errorf(v.Span(), "SEM009", "匿名结构字面量将在后续里程碑支持")
			return TypInvalid
		}
		typ := c.resolveType(v.Type)
		st, ok := typ.(*StructType)
		if !ok {
			if typ != TypInvalid {
				c.diags.Errorf(v.Span(), "SEM020", "类型 %s 不是 struct", typ)
			}
			return TypInvalid
		}
		provided := map[string]bool{}
		for _, f := range v.Fields {
			idx := st.FieldIndex(f.Name)
			if idx < 0 {
				c.diags.Errorf(f.S, "SEM020", "struct %q 没有字段 %q", st.Name, f.Name)
				c.checkExpr(f.Value, nil)
				continue
			}
			if provided[f.Name] {
				c.diags.Errorf(f.S, "SEM020", "struct %q 字段 %q 重复初始化", st.Name, f.Name)
			}
			provided[f.Name] = true
			ft := st.Fields[idx].Type
			vt := c.checkExpr(f.Value, ft)
			if !Equal(ft, vt) {
				c.diags.Errorf(f.S, "SEM020", "字段 %q 类型不匹配：期望 %s，实际 %s", f.Name, ft, vt)
			}
		}
		for _, f := range st.Fields {
			if !provided[f.Name] {
				c.diags.Errorf(v.Span(), "SEM020", "struct %q 缺少字段 %q 的初始化", st.Name, f.Name)
			}
		}
		return st

	case *ast.CallExpr:
		return c.checkCall(v)

	case *ast.BlockExpr:
		return c.checkBlock(v, expected)

	case *ast.IfExpr:
		ct := c.checkExpr(v.Cond, TypBool)
		if !Equal(ct, TypBool) {
			c.diags.Errorf(v.Cond.Span(), "SEM021", "if 条件必须为 Bool，实际为 %s", ct)
		}
		thenType := c.checkBlock(v.Then, expected)
		if v.Else == nil {
			return TypUnit
		}
		elseType := c.checkExpr(v.Else, thenType)
		if Equal(thenType, elseType) {
			return thenType
		}
		if expected != nil && expected != TypUnit {
			c.diags.Errorf(v.Span(), "SEM021", "if/else 分支类型不一致：%s 与 %s", thenType, elseType)
			return TypInvalid
		}
		return TypUnit

	case *ast.ForExpr:
		c.pushScope()
		if v.Iter != nil {
			bin, ok := v.Iter.(*ast.BinaryExpr)
			if !ok || (bin.Op != ".." && bin.Op != "..=") {
				c.diags.Errorf(v.Iter.Span(), "SEM022", "M1 阶段 for-in 暂仅支持整数范围表达式 a..b / a..=b")
			} else {
				elemType := c.checkExpr(v.Iter, TypI64)
				c.curScope.define(&Binding{Name: v.VarName, Type: elemType})
			}
		} else if v.Cond != nil {
			ct := c.checkExpr(v.Cond, TypBool)
			if !Equal(ct, TypBool) {
				c.diags.Errorf(v.Cond.Span(), "SEM022", "for 条件必须为 Bool，实际为 %s", ct)
			}
		}
		c.loopDepth++
		c.checkBlock(v.Body, TypUnit)
		c.loopDepth--
		c.popScope()
		return TypUnit

	case *ast.CastExpr:
		srcType := c.checkExpr(v.Expr, nil)
		dstType := c.resolveType(v.Type)
		if srcType == TypInvalid || dstType == TypInvalid {
			return TypInvalid
		}
		if !(IsNumeric(srcType) && IsNumeric(dstType)) {
			c.diags.Errorf(v.Span(), "SEM023", "暂仅支持数值类型之间的 as 转换：%s -> %s", srcType, dstType)
			return TypInvalid
		}
		return dstType

	default:
		c.diags.Errorf(e.Span(), "SEM009", "当前阶段尚不支持该表达式")
		return TypInvalid
	}
}

func (c *checker) checkCall(call *ast.CallExpr) Type {
	// Method call: receiver.Method(args...)
	if field, ok := call.Callee.(*ast.FieldExpr); ok {
		recvType := c.checkExpr(field.Base, nil)
		if recvType == TypInvalid {
			return TypInvalid
		}
		target := recvType
		if ptr, isPtr := recvType.(*PointerType); isPtr {
			target = ptr.Elem
		}
		st, ok := target.(*StructType)
		if !ok {
			c.diags.Errorf(field.Span(), "SEM024", "类型 %s 没有方法 %q", recvType, field.Field)
			return TypInvalid
		}
		sig := st.Methods[field.Field]
		if sig == nil {
			c.diags.Errorf(field.Span(), "SEM024", "struct %q 没有方法 %q", st.Name, field.Field)
			return TypInvalid
		}
		if len(sig.Params) == 0 || !sig.Params[0].IsSelf {
			c.diags.Errorf(field.Span(), "SEM024", "方法 %q 缺少 self 接收者", sig.Name)
			return TypInvalid
		}
		if sig.Params[0].IsVar {
			_, isPtr := recvType.(*PointerType)
			if !isPtr && !c.isAssignable(field.Base) {
				c.diags.Errorf(field.Base.Span(), "SEM011", "调用可变方法 %q 需要可变的接收者或指针", sig.Name)
			}
		}
		c.prog.MethodCalls[call] = sig
		c.checkCallArgs(call, sig.Params[1:])
		return sig.Return
	}

	// Direct function or builtin call: Name(args...)
	ident, ok := call.Callee.(*ast.IdentExpr)
	if !ok {
		c.diags.Errorf(call.Callee.Span(), "SEM025", "当前阶段仅支持具名函数或方法调用")
		return TypInvalid
	}
	if ident.Name == "Print" || ident.Name == "Println" {
		if len(call.Args) != 1 {
			c.diags.Errorf(call.Span(), "SEM026", "内置函数 %s 期望 1 个参数，实际 %d 个", ident.Name, len(call.Args))
			return TypUnit
		}
		at := c.checkExpr(call.Args[0], nil)
		if at != TypInvalid && !IsNumeric(at) && !Equal(at, TypBool) && !Equal(at, TypString) && !Equal(at, TypChar) {
			c.diags.Errorf(call.Args[0].Span(), "SEM026", "内置函数 %s 暂不支持类型 %s", ident.Name, at)
		}
		c.prog.BuiltinCalls[call] = ident.Name
		return TypUnit
	}
	sig := c.prog.Funcs[ident.Name]
	if sig == nil {
		c.diags.Errorf(ident.Span(), "SEM015", "未定义的函数 %q", ident.Name)
		return TypInvalid
	}
	c.checkCallArgs(call, sig.Params)
	return sig.Return
}

func (c *checker) checkCallArgs(call *ast.CallExpr, params []ParamInfo) {
	if len(call.Args) != len(params) {
		c.diags.Errorf(call.Span(), "SEM026", "参数数量不匹配：期望 %d 个，实际 %d 个", len(params), len(call.Args))
		for _, arg := range call.Args {
			c.checkExpr(arg, nil)
		}
		return
	}
	for i, p := range params {
		arg := call.Args[i]
		at := c.checkExpr(arg, p.Type)
		if !Equal(p.Type, at) {
			c.diags.Errorf(arg.Span(), "SEM026", "第 %d 个参数类型不匹配：期望 %s，实际 %s", i+1, p.Type, at)
		}
		if p.IsVar && !c.isAssignable(arg) {
			c.diags.Errorf(arg.Span(), "SEM011", "var 参数 %q 必须传入可修改的变量或字段", p.Name)
		}
	}
}

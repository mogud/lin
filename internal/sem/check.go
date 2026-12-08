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

// EnumVariantRef links a variant construction expression or pattern to its enum variant.
type EnumVariantRef struct {
	Enum    *EnumType
	Variant int
}

// DynCallInfo records a method call dispatched through a `dyn Trait` receiver.
type DynCallInfo struct {
	Trait  *TraitType
	Method *FuncSig
}

// CaptureInfo describes one variable captured by a lambda.
type CaptureInfo struct {
	Name  string
	Type  Type
	Init  ast.Expr // Non-nil for explicit `with(x = expr)`
	Outer *Binding // Non-nil when capturing an outer local/param by name
}

// LambdaInfo records resolved signature and captures for one LambdaExpr.
type LambdaInfo struct {
	Params   []ParamInfo
	Captures []CaptureInfo
	Return   Type
	FuncType *FuncType
}

// Program holds the typed semantic model for a checked file.
type Program struct {
	File              *ast.File
	Structs           map[string]*StructType
	StructOrder       []*StructType
	InstStructs       map[string]*StructType
	Enums             map[string]*EnumType
	EnumOrder         []*EnumType
	InstEnums         map[string]*EnumType
	Traits            map[string]*TraitType
	TraitOrder        []*TraitType
	TraitImpls        []*TraitImpl
	Funcs             map[string]*FuncSig
	FuncOrder         []*FuncSig
	FuncInsts         []*FuncInst
	FuncInstMap       map[string]*FuncInst
	Consts            map[string]*Binding
	ExprTypes         map[ast.Expr]Type
	IdentBindings     map[*ast.IdentExpr]*Binding
	MethodCalls       map[*ast.CallExpr]*FuncSig
	GenericCalls      map[*ast.CallExpr]*FuncInst
	GenericTraitCalls map[*ast.CallExpr]*DynCallInfo
	DynCalls          map[*ast.CallExpr]*DynCallInfo
	DynBoxes          map[ast.Expr]*TraitImpl
	Lambdas           map[*ast.LambdaExpr]*LambdaInfo
	ClosureCalls      map[*ast.CallExpr]*FuncType
	BuiltinCalls      map[*ast.CallExpr]string
	RuntimeCalls      map[*ast.CallExpr]*RuntimeCallInfo
	EnumVariants      map[ast.Node]*EnumVariantRef
}

// Check performs single-pass declaration resolution and type checking on file.
func Check(file *ast.File) (*Program, diag.List) {
	prog := &Program{
		File:              file,
		Structs:           map[string]*StructType{},
		InstStructs:       map[string]*StructType{},
		Enums:             map[string]*EnumType{},
		InstEnums:         map[string]*EnumType{},
		Traits:            map[string]*TraitType{},
		Funcs:             map[string]*FuncSig{},
		FuncInstMap:       map[string]*FuncInst{},
		Consts:            map[string]*Binding{},
		ExprTypes:         map[ast.Expr]Type{},
		IdentBindings:     map[*ast.IdentExpr]*Binding{},
		MethodCalls:       map[*ast.CallExpr]*FuncSig{},
		GenericCalls:      map[*ast.CallExpr]*FuncInst{},
		GenericTraitCalls: map[*ast.CallExpr]*DynCallInfo{},
		DynCalls:          map[*ast.CallExpr]*DynCallInfo{},
		DynBoxes:          map[ast.Expr]*TraitImpl{},
		Lambdas:           map[*ast.LambdaExpr]*LambdaInfo{},
		ClosureCalls:      map[*ast.CallExpr]*FuncType{},
		BuiltinCalls:      map[*ast.CallExpr]string{},
		RuntimeCalls:      map[*ast.CallExpr]*RuntimeCallInfo{},
		EnumVariants:      map[ast.Node]*EnumVariantRef{},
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
	prog        *Program
	diags       diag.List
	curFunc     *FuncSig
	curScope    *scope
	loopDepth   int
	globalScope *scope
	typeParams  map[string]*TypeParamType
	imports     map[string]*pkgExports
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

	// 1. Register struct and enum type names first (enables recursive pointers like `*Node`).
	for _, decl := range c.prog.File.Decls {
		switch d := decl.(type) {
		case *ast.StructDecl:
			if _, exists := c.prog.Structs[d.Name]; exists {
				c.diags.Errorf(d.Span(), "SEM001", "重复定义的 struct %q", d.Name)
				continue
			}
			info := &StructType{
				Name:    d.Name,
				Methods: map[string]*FuncSig{},
				Decl:    d,
			}
			c.prog.Structs[d.Name] = info
			c.prog.StructOrder = append(c.prog.StructOrder, info)
		case *ast.EnumDecl:
			if _, exists := c.prog.Enums[d.Name]; exists || c.prog.Structs[d.Name] != nil {
				c.diags.Errorf(d.Span(), "SEM001", "重复定义的类型 %q", d.Name)
				continue
			}
			info := &EnumType{
				Name:    d.Name,
				Methods: map[string]*FuncSig{},
				Decl:    d,
			}
			c.prog.Enums[d.Name] = info
			c.prog.EnumOrder = append(c.prog.EnumOrder, info)
		case *ast.TraitDecl:
			if _, exists := c.prog.Traits[d.Name]; exists || c.prog.Structs[d.Name] != nil || c.prog.Enums[d.Name] != nil {
				c.diags.Errorf(d.Span(), "SEM001", "重复定义的类型或 trait %q", d.Name)
				continue
			}
			info := &TraitType{
				Name:      d.Name,
				MethodMap: map[string]*FuncSig{},
				Decl:      d,
			}
			c.prog.Traits[d.Name] = info
			c.prog.TraitOrder = append(c.prog.TraitOrder, info)
		}
	}

	// 2. Resolve struct fields and enum variants (single-pass with type params in scope).
	for _, info := range c.prog.StructOrder {
		params, prev := c.pushTypeParams(info.Decl.TypeParams, info.Decl.Where)
		info.TypeParams = params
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
		c.typeParams = prev
	}
	for _, info := range c.prog.EnumOrder {
		params, prev := c.pushTypeParams(info.Decl.TypeParams, info.Decl.Where)
		info.TypeParams = params
		seen := map[string]bool{}
		for tag, v := range info.Decl.Variants {
			if seen[v.Name] {
				c.diags.Errorf(v.S, "SEM002", "enum %q 中重复定义变体 %q", info.Name, v.Name)
				continue
			}
			seen[v.Name] = true
			var fields []Type
			for _, ft := range v.Fields {
				fields = append(fields, c.resolveType(ft))
			}
			info.Variants = append(info.Variants, VariantInfo{
				Name:   v.Name,
				Tag:    tag,
				Fields: fields,
			})
		}
		c.typeParams = prev
	}
	for _, tr := range c.prog.TraitOrder {
		for _, m := range tr.Decl.Methods {
			sig := c.resolveFuncSig(m, tr)
			if _, exists := tr.MethodMap[m.Name]; exists {
				c.diags.Errorf(m.Span(), "SEM001", "trait %q 中重复定义方法 %q", tr.Name, m.Name)
				continue
			}
			tr.MethodMap[m.Name] = sig
			tr.Methods = append(tr.Methods, sig)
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
				c.collectTraitImpl(d)
				continue
			}
			implParams, prevTP := c.pushTypeParams(d.TypeParams, d.Where)
			target := c.resolveType(d.Target)
			var methodMap map[string]*FuncSig
			var targetName string
			switch tv := target.(type) {
			case *StructType:
				if tv.Origin != nil {
					methodMap = tv.Origin.Methods
					targetName = tv.Origin.Name
				} else {
					methodMap = tv.Methods
					targetName = tv.Name
				}
			case *EnumType:
				if tv.Origin != nil {
					methodMap = tv.Origin.Methods
					targetName = tv.Origin.Name
				} else {
					methodMap = tv.Methods
					targetName = tv.Name
				}
			default:
				if target != TypInvalid {
					c.diags.Errorf(d.Target.Span(), "SEM004", "impl 目标必须是已定义的 struct 或 enum，实际为 %s", target)
				}
				c.typeParams = prevTP
				continue
			}
			for _, m := range d.Methods {
				sig := c.resolveFuncSigWithOuter(m, target, implParams)
				if _, exists := methodMap[m.Name]; exists {
					c.diags.Errorf(m.Span(), "SEM001", "类型 %q 中重复定义方法 %q", targetName, m.Name)
					continue
				}
				methodMap[m.Name] = sig
				c.prog.FuncOrder = append(c.prog.FuncOrder, sig)
			}
			c.typeParams = prevTP
		}
	}
}

func (c *checker) resolveFuncSig(d *ast.FuncDecl, recv Type) *FuncSig {
	return c.resolveFuncSigWithOuter(d, recv, nil)
}

func (c *checker) resolveFuncSigWithOuter(d *ast.FuncDecl, recv Type, outerParams []*TypeParamType) *FuncSig {
	fnParams, prevTP := c.pushTypeParams(d.TypeParams, d.Where)
	allParams := make([]*TypeParamType, 0, len(outerParams)+len(fnParams))
	allParams = append(allParams, outerParams...)
	allParams = append(allParams, fnParams...)
	sig := &FuncSig{
		Name:       d.Name,
		TypeParams: allParams,
		Receiver:   recv,
		Return:     TypUnit,
		Decl:       d,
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
	c.typeParams = prevTP
	return sig
}

func (c *checker) checkBodies() {
	for _, sig := range c.prog.FuncOrder {
		if sig.Decl.Body == nil {
			continue
		}
		prevTP := c.typeParams
		if len(sig.TypeParams) > 0 {
			tpMap := map[string]*TypeParamType{}
			for _, tp := range sig.TypeParams {
				tpMap[tp.Name] = tp
			}
			c.typeParams = tpMap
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
		if sig.Return != TypUnit && sig.Decl.Body.Tail != nil && !c.checkAssignable(sig.Return, bodyType, sig.Decl.Body.Tail) {
			c.diags.Errorf(sig.Decl.Body.Tail.Span(), "SEM007", "函数 %q 返回值类型不匹配：期望 %s，实际 %s", sig.Name, sig.Return, bodyType)
		}
		c.popScope()
		c.curFunc = nil
		c.typeParams = prevTP
	}
}

func (c *checker) resolveType(te ast.TypeExpr) Type {
	if te == nil {
		return TypInvalid
	}
	switch t := te.(type) {
	case *ast.NamedType:
		if len(t.Path) == 2 {
			if exp, ok := c.imports[t.Path[0]]; ok {
				if !exp.AllDecl[t.Path[1]] {
					c.diags.Errorf(t.Span(), "SEM008", "包 %q 中未定义类型 %q", t.Path[0], t.Path[1])
					return TypInvalid
				}
				if !exp.PubType[t.Path[1]] {
					c.diags.Errorf(t.Span(), "SEM031", "类型 %s.%s 不是 pub，无法跨包访问", t.Path[0], t.Path[1])
					return TypInvalid
				}
				qn := qualName(t.Path[0], t.Path[1])
				if st, ok := c.prog.Structs[qn]; ok {
					if len(st.TypeParams) > 0 {
						args := make([]Type, len(t.TypeArgs))
						for i, a := range t.TypeArgs {
							args[i] = c.resolveType(a)
						}
						return c.instantiateStruct(st, args, t.Span())
					}
					return st
				}
				if en, ok := c.prog.Enums[qn]; ok {
					return en
				}
				if tr, ok := c.prog.Traits[qn]; ok {
					return tr
				}
			}
		}
		if len(t.Path) == 1 {
			switch t.Path[0] {
			case "List":
				if len(t.TypeArgs) != 1 {
					c.diags.Errorf(t.Span(), "SEM029", "List[T] 期望 1 个类型参数")
					return TypInvalid
				}
				return &ListType{Elem: c.resolveType(t.TypeArgs[0])}
			case "Slice":
				if len(t.TypeArgs) != 1 {
					c.diags.Errorf(t.Span(), "SEM029", "Slice[T] 期望 1 个类型参数")
					return TypInvalid
				}
				return &SliceType{Elem: c.resolveType(t.TypeArgs[0])}
			case "Map":
				if len(t.TypeArgs) != 2 {
					c.diags.Errorf(t.Span(), "SEM029", "Map[K, V] 期望 2 个类型参数")
					return TypInvalid
				}
				return &MapType{Key: c.resolveType(t.TypeArgs[0]), Val: c.resolveType(t.TypeArgs[1])}
			case "Set":
				if len(t.TypeArgs) != 1 {
					c.diags.Errorf(t.Span(), "SEM029", "Set[T] 期望 1 个类型参数")
					return TypInvalid
				}
				return &SetType{Elem: c.resolveType(t.TypeArgs[0])}
			case "Channel":
				if len(t.TypeArgs) != 1 {
					c.diags.Errorf(t.Span(), "SEM029", "Channel[T] 期望 1 个类型参数")
					return TypInvalid
				}
				return &ChannelType{Elem: c.resolveType(t.TypeArgs[0])}
			case "Mutex":
				if len(t.TypeArgs) != 1 {
					c.diags.Errorf(t.Span(), "SEM029", "Mutex[T] 期望 1 个类型参数")
					return TypInvalid
				}
				return &MutexType{Elem: c.resolveType(t.TypeArgs[0])}
			}
			if tp, ok := c.typeParams[t.Path[0]]; ok {
				return tp
			}
			if b, ok := builtinTypes[t.Path[0]]; ok {
				return b
			}
			if st, ok := c.prog.Structs[t.Path[0]]; ok {
				if len(st.TypeParams) > 0 {
					args := make([]Type, len(t.TypeArgs))
					for i, a := range t.TypeArgs {
						args[i] = c.resolveType(a)
					}
					return c.instantiateStruct(st, args, t.Span())
				}
				return st
			}
			if en, ok := c.prog.Enums[t.Path[0]]; ok {
				if len(en.TypeParams) > 0 {
					args := make([]Type, len(t.TypeArgs))
					for i, a := range t.TypeArgs {
						args[i] = c.resolveType(a)
					}
					return c.instantiateEnum(en, args, t.Span())
				}
				return en
			}
			if tr, ok := c.prog.Traits[t.Path[0]]; ok {
				return tr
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
	case *ast.DynType:
		inner := c.resolveType(t.Trait)
		tr, ok := inner.(*TraitType)
		if !ok {
			if inner != TypInvalid {
				c.diags.Errorf(t.Span(), "SEM008", "dyn 目标必须是 trait，实际为 %s", inner)
			}
			return TypInvalid
		}
		return &DynType{Trait: tr}
	case *ast.FuncType:
		params := make([]Type, len(t.Params))
		for i, pt := range t.Params {
			params[i] = c.resolveType(pt)
		}
		ret := Type(TypUnit)
		if t.ReturnType != nil {
			ret = c.resolveType(t.ReturnType)
		}
		return &FuncType{Params: params, Return: ret}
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
		if declared != nil && !c.checkAssignable(declared, valType, st.Value) {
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
			if !c.checkAssignable(lt, rt, st.Right) {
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
		if !c.checkAssignable(c.curFunc.Return, vt, st.Value) {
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
	case *ast.IndexExpr:
		bt := c.prog.ExprTypes[v.Base]
		_, isList := bt.(*ListType)
		_, isSlice := bt.(*SliceType)
		return isList || isSlice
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
		// Imported package constant access: alias.ConstName
		if ident, ok := v.Base.(*ast.IdentExpr); ok && c.curScope.lookup(ident.Name) == nil {
			if exp, ok := c.imports[ident.Name]; ok {
				if !exp.AllDecl[v.Field] {
					c.diags.Errorf(v.Span(), "SEM015", "包 %q 中未定义符号 %q", ident.Name, v.Field)
					return TypInvalid
				}
				if !exp.PubVar[v.Field] {
					c.diags.Errorf(v.Span(), "SEM031", "常量 %s.%s 不是 pub，无法跨包访问", ident.Name, v.Field)
					return TypInvalid
				}
				qn := qualName(ident.Name, v.Field)
				if b, ok := c.prog.Consts[qn]; ok {
					c.prog.IdentBindings[ident] = b
					return b.Type
				}
			}
		}
		// Generic enum unit variant construction: Option[I64].None
		if gref, ok := v.Base.(*ast.GenericRefExpr); ok {
			if en := c.resolveGenericEnumRef(gref); en != nil {
				vi := en.VariantIndex(v.Field)
				if vi < 0 {
					c.diags.Errorf(v.Span(), "SEM019", "enum %q 没有变体 %q", en.Name, v.Field)
					return TypInvalid
				}
				if len(en.Variants[vi].Fields) != 0 {
					c.diags.Errorf(v.Span(), "SEM026", "enum 变体 %s.%s 需要 %d 个载荷参数", en.Name, v.Field, len(en.Variants[vi].Fields))
					return TypInvalid
				}
				c.prog.EnumVariants[v] = &EnumVariantRef{Enum: en, Variant: vi}
				return en
			}
		}
		// Enum unit variant construction: EnumName.Variant
		if ident, ok := v.Base.(*ast.IdentExpr); ok && c.curScope.lookup(ident.Name) == nil {
			if en, ok := c.prog.Enums[ident.Name]; ok {
				vi := en.VariantIndex(v.Field)
				if vi < 0 {
					c.diags.Errorf(v.Span(), "SEM019", "enum %q 没有变体 %q", en.Name, v.Field)
					return TypInvalid
				}
				if len(en.Variants[vi].Fields) != 0 {
					c.diags.Errorf(v.Span(), "SEM026", "enum 变体 %s.%s 需要 %d 个载荷参数", en.Name, v.Field, len(en.Variants[vi].Fields))
					return TypInvalid
				}
				c.prog.EnumVariants[v] = &EnumVariantRef{Enum: en, Variant: vi}
				return en
			}
		}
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
			if bin, ok := v.Iter.(*ast.BinaryExpr); ok && (bin.Op == ".." || bin.Op == "..=") {
				elemType := c.checkExpr(v.Iter, TypI64)
				c.curScope.define(&Binding{Name: v.VarName, Type: elemType})
			} else {
				iterType := c.checkExpr(v.Iter, nil)
				switch it := iterType.(type) {
				case *ListType:
					c.curScope.define(&Binding{Name: v.VarName, Type: it.Elem})
				case *SliceType:
					c.curScope.define(&Binding{Name: v.VarName, Type: it.Elem})
				default:
					if iterType != TypInvalid {
						c.diags.Errorf(v.Iter.Span(), "SEM022", "for-in 期望范围、List 或 Slice，实际为 %s", iterType)
					}
				}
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

	case *ast.ListLitExpr:
		var elemHint Type
		if lt, ok := expected.(*ListType); ok {
			elemHint = lt.Elem
		}
		if len(v.Elements) == 0 {
			if elemHint == nil {
				c.diags.Errorf(v.Span(), "SEM020", "空列表字面量 [] 需要类型标注或使用 NewList[T]()")
				return TypInvalid
			}
			return &ListType{Elem: elemHint}
		}
		firstType := c.checkExpr(v.Elements[0], elemHint)
		for i := 1; i < len(v.Elements); i++ {
			et := c.checkExpr(v.Elements[i], firstType)
			if !c.checkAssignable(firstType, et, v.Elements[i]) {
				c.diags.Errorf(v.Elements[i].Span(), "SEM020", "列表元素类型不一致：期望 %s，实际 %s", firstType, et)
			}
		}
		return &ListType{Elem: firstType}

	case *ast.IndexExpr:
		bt := c.checkExpr(v.Base, nil)
		it := c.checkExpr(v.Index, TypI64)
		if !IsInteger(it) && it != TypInvalid {
			c.diags.Errorf(v.Index.Span(), "SEM019", "下标必须是整数类型，实际为 %s", it)
		}
		switch b := bt.(type) {
		case *ListType:
			return b.Elem
		case *SliceType:
			return b.Elem
		default:
			if bt != TypInvalid {
				c.diags.Errorf(v.Span(), "SEM019", "类型 %s 不支持下标访问", bt)
			}
			return TypInvalid
		}

	case *ast.SliceExpr:
		bt := c.checkExpr(v.Base, nil)
		if v.Start != nil {
			st := c.checkExpr(v.Start, TypI64)
			if !IsInteger(st) && st != TypInvalid {
				c.diags.Errorf(v.Start.Span(), "SEM019", "切片起点必须是整数，实际为 %s", st)
			}
		}
		if v.End != nil {
			et := c.checkExpr(v.End, TypI64)
			if !IsInteger(et) && et != TypInvalid {
				c.diags.Errorf(v.End.Span(), "SEM019", "切片终点必须是整数，实际为 %s", et)
			}
		}
		switch b := bt.(type) {
		case *ListType:
			return &SliceType{Elem: b.Elem}
		case *SliceType:
			return &SliceType{Elem: b.Elem}
		default:
			if bt != TypInvalid {
				c.diags.Errorf(v.Span(), "SEM019", "类型 %s 不支持切片操作", bt)
			}
			return TypInvalid
		}

	case *ast.MatchExpr:
		return c.checkMatch(v, expected)

	case *ast.LambdaExpr:
		return c.checkLambda(v, expected)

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
	// Imported package function call: alias.FuncName(args...)
	if field, ok := call.Callee.(*ast.FieldExpr); ok {
		if ident, ok := field.Base.(*ast.IdentExpr); ok && c.curScope.lookup(ident.Name) == nil {
			if exp, ok := c.imports[ident.Name]; ok {
				if !exp.AllDecl[field.Field] {
					c.diags.Errorf(field.Span(), "SEM015", "包 %q 中未定义函数 %q", ident.Name, field.Field)
					return TypInvalid
				}
				if !exp.PubFunc[field.Field] {
					c.diags.Errorf(field.Span(), "SEM031", "函数 %s.%s 不是 pub，无法跨包访问", ident.Name, field.Field)
					return TypInvalid
				}
				qn := qualName(ident.Name, field.Field)
				sig := c.prog.Funcs[qn]
				if sig == nil {
					c.diags.Errorf(field.Span(), "SEM015", "包 %q 中 %q 不是函数", ident.Name, field.Field)
					return TypInvalid
				}
				if len(sig.TypeParams) > 0 {
					return c.checkGenericFuncCall(call, sig)
				}
				c.prog.MethodCalls[call] = sig // Reuse MethodCalls slot for resolved direct target (sig.Receiver == nil)
				c.checkCallArgs(call, sig.Params)
				return sig.Return
			}
		}
		// Generic enum payload variant construction: Option[I64].Some(42)
		if gref, ok := field.Base.(*ast.GenericRefExpr); ok {
			if en := c.resolveGenericEnumRef(gref); en != nil {
				vi := en.VariantIndex(field.Field)
				if vi < 0 {
					c.diags.Errorf(field.Span(), "SEM019", "enum %q 没有变体 %q", en.Name, field.Field)
					return TypInvalid
				}
				variant := en.Variants[vi]
				if len(call.Args) != len(variant.Fields) {
					c.diags.Errorf(call.Span(), "SEM026", "enum 变体 %s.%s 期望 %d 个参数，实际 %d 个", en.Name, variant.Name, len(variant.Fields), len(call.Args))
					for _, a := range call.Args {
						c.checkExpr(a, nil)
					}
					return en
				}
				for i, ft := range variant.Fields {
					at := c.checkExpr(call.Args[i], ft)
					if !c.checkAssignable(ft, at, call.Args[i]) {
						c.diags.Errorf(call.Args[i].Span(), "SEM026", "变体 %s.%s 第 %d 个载荷类型不匹配：期望 %s，实际 %s", en.Name, variant.Name, i+1, ft, at)
					}
				}
				c.prog.EnumVariants[call] = &EnumVariantRef{Enum: en, Variant: vi}
				return en
			}
		}
		// Enum payload variant construction: EnumName.Variant(args...)
		if ident, ok := field.Base.(*ast.IdentExpr); ok && c.curScope.lookup(ident.Name) == nil {
			if en, ok := c.prog.Enums[ident.Name]; ok {
				vi := en.VariantIndex(field.Field)
				if vi < 0 {
					c.diags.Errorf(field.Span(), "SEM019", "enum %q 没有变体 %q", en.Name, field.Field)
					return TypInvalid
				}
				variant := en.Variants[vi]
				if len(call.Args) != len(variant.Fields) {
					c.diags.Errorf(call.Span(), "SEM026", "enum 变体 %s.%s 期望 %d 个参数，实际 %d 个", en.Name, variant.Name, len(variant.Fields), len(call.Args))
					for _, a := range call.Args {
						c.checkExpr(a, nil)
					}
					return en
				}
				for i, ft := range variant.Fields {
					at := c.checkExpr(call.Args[i], ft)
					if !Equal(ft, at) {
						c.diags.Errorf(call.Args[i].Span(), "SEM026", "变体 %s.%s 第 %d 个载荷类型不匹配：期望 %s，实际 %s", en.Name, variant.Name, i+1, ft, at)
					}
				}
				c.prog.EnumVariants[call] = &EnumVariantRef{Enum: en, Variant: vi}
				return en
			}
		}
		recvType := c.checkExpr(field.Base, nil)
		if recvType == TypInvalid {
			return TypInvalid
		}
		// Built-in container / String / StringBuilder / Mutex methods
		if rt, ok := c.checkBuiltinMethodCall(call, recvType, field.Field); ok {
			return rt
		}
		// Dynamic dispatch on `dyn Trait`
		if dt, ok := recvType.(*DynType); ok {
			sig := dt.Trait.MethodMap[field.Field]
			if sig == nil {
				c.diags.Errorf(field.Span(), "SEM024", "trait %q 没有方法 %q", dt.Trait.Name, field.Field)
				return TypInvalid
			}
			c.prog.DynCalls[call] = &DynCallInfo{Trait: dt.Trait, Method: sig}
			c.checkCallArgs(call, sig.Params[1:])
			return sig.Return
		}
		// Method call on a constrained generic type parameter `T: Trait`
		if tp, ok := recvType.(*TypeParamType); ok {
			for _, tr := range tp.Constraints {
				if sig := tr.MethodMap[field.Field]; sig != nil {
					c.prog.GenericTraitCalls[call] = &DynCallInfo{Trait: tr, Method: sig}
					c.checkCallArgs(call, sig.Params[1:])
					return sig.Return
				}
			}
			c.diags.Errorf(field.Span(), "SEM024", "类型参数 %s 的约束中不包含方法 %q", tp.Name, field.Field)
			return TypInvalid
		}
		target := recvType
		if ptr, isPtr := recvType.(*PointerType); isPtr {
			target = ptr.Elem
		}
		// Method on an instantiated generic struct/enum
		var implTypeArgs []Type
		if st, ok := target.(*StructType); ok && st.Origin != nil {
			if sig := st.Origin.Methods[field.Field]; sig != nil {
				implTypeArgs = st.TypeArgs
				return c.checkGenericMethodCall(call, field, recvType, sig, implTypeArgs)
			}
		}
		if en, ok := target.(*EnumType); ok && en.Origin != nil {
			if sig := en.Origin.Methods[field.Field]; sig != nil {
				implTypeArgs = en.TypeArgs
				return c.checkGenericMethodCall(call, field, recvType, sig, implTypeArgs)
			}
		}
		sig := c.lookupMethod(target, field.Field)
		if sig == nil {
			c.diags.Errorf(field.Span(), "SEM024", "类型 %s 没有方法 %q", recvType, field.Field)
			return TypInvalid
		}
		if len(sig.TypeParams) > 0 {
			return c.checkGenericMethodCall(call, field, recvType, sig, nil)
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

	// Direct function, closure variable, or builtin call: Name(args...)
	if ident, ok := call.Callee.(*ast.IdentExpr); ok {
		if rt, ok := c.checkBuiltinFuncCall(call, ident.Name); ok {
			return rt
		}
		if ident.Name == "Assert" {
			if len(call.Args) != 1 && len(call.Args) != 2 {
				c.diags.Errorf(call.Span(), "SEM026", "内置函数 Assert 期望 1 或 2 个参数 (Bool[, String])，实际 %d 个", len(call.Args))
				return TypUnit
			}
			ct := c.checkExpr(call.Args[0], TypBool)
			if !Equal(ct, TypBool) {
				c.diags.Errorf(call.Args[0].Span(), "SEM026", "Assert 第 1 个参数必须是 Bool，实际为 %s", ct)
			}
			if len(call.Args) == 2 {
				mt := c.checkExpr(call.Args[1], TypString)
				if !Equal(mt, TypString) {
					c.diags.Errorf(call.Args[1].Span(), "SEM026", "Assert 第 2 个参数必须是 String，实际为 %s", mt)
				}
			}
			c.prog.BuiltinCalls[call] = "Assert"
			return TypUnit
		}
		if ident.Name == "AssertEq" || ident.Name == "AssertNe" {
			if len(call.Args) != 2 {
				c.diags.Errorf(call.Span(), "SEM026", "内置函数 %s 期望 2 个参数，实际 %d 个", ident.Name, len(call.Args))
				return TypUnit
			}
			at := c.checkExpr(call.Args[0], nil)
			bt := c.checkExpr(call.Args[1], at)
			if at != TypInvalid && bt != TypInvalid {
				if !Equal(at, bt) {
					c.diags.Errorf(call.Span(), "SEM026", "%s 两侧类型不一致: %s vs %s", ident.Name, at, bt)
				} else if !IsNumeric(at) && !Equal(at, TypBool) && !Equal(at, TypString) {
					c.diags.Errorf(call.Span(), "SEM026", "%s 暂不支持类型 %s", ident.Name, at)
				}
			}
			c.prog.BuiltinCalls[call] = ident.Name
			return TypUnit
		}
		if ident.Name == "Fail" {
			if len(call.Args) != 1 {
				c.diags.Errorf(call.Span(), "SEM026", "内置函数 Fail 期望 1 个参数 (String)，实际 %d 个", len(call.Args))
				return TypUnit
			}
			mt := c.checkExpr(call.Args[0], TypString)
			if !Equal(mt, TypString) {
				c.diags.Errorf(call.Args[0].Span(), "SEM026", "Fail 参数必须是 String，实际为 %s", mt)
			}
			c.prog.BuiltinCalls[call] = "Fail"
			return TypUnit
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
		if b := c.curScope.lookup(ident.Name); b != nil {
			c.prog.IdentBindings[ident] = b
			c.prog.ExprTypes[ident] = b.Type
			if ft, isFn := b.Type.(*FuncType); isFn {
				return c.checkClosureCall(call, ft)
			}
		}
		sig := c.prog.Funcs[ident.Name]
		if sig == nil {
			c.diags.Errorf(ident.Span(), "SEM015", "未定义的函数 %q", ident.Name)
			return TypInvalid
		}
		if len(sig.TypeParams) > 0 {
			return c.checkGenericFuncCall(call, sig)
		}
		c.checkCallArgs(call, sig.Params)
		return sig.Return
	}
	calleeType := c.checkExpr(call.Callee, nil)
	if ft, isFn := calleeType.(*FuncType); isFn {
		return c.checkClosureCall(call, ft)
	}
	if calleeType != TypInvalid {
		c.diags.Errorf(call.Callee.Span(), "SEM025", "类型 %s 不可调用", calleeType)
	}
	return TypInvalid
}

func (c *checker) checkClosureCall(call *ast.CallExpr, ft *FuncType) Type {
	if len(call.Args) != len(ft.Params) {
		c.diags.Errorf(call.Span(), "SEM026", "参数数量不匹配：期望 %d 个，实际 %d 个", len(ft.Params), len(call.Args))
		for _, a := range call.Args {
			c.checkExpr(a, nil)
		}
		return ft.Return
	}
	for i, pt := range ft.Params {
		at := c.checkExpr(call.Args[i], pt)
		if !c.checkAssignable(pt, at, call.Args[i]) {
			c.diags.Errorf(call.Args[i].Span(), "SEM026", "第 %d 个参数类型不匹配：期望 %s，实际 %s", i+1, pt, at)
		}
	}
	c.prog.ClosureCalls[call] = ft
	return ft.Return
}

func (c *checker) checkLambda(lam *ast.LambdaExpr, expected Type) Type {
	var expFT *FuncType
	if ft, ok := expected.(*FuncType); ok {
		expFT = ft
	}

	outerScope := c.curScope
	var captures []CaptureInfo
	captureMap := map[string]bool{}

	// 1. Resolve lambda parameters (inferring from expected FuncType when omitted).
	var params []ParamInfo
	var paramTypes []Type
	for i, ap := range lam.Params {
		var pt Type
		if ap.Type != nil {
			pt = c.resolveType(ap.Type)
		} else if expFT != nil && i < len(expFT.Params) {
			pt = expFT.Params[i]
		} else {
			c.diags.Errorf(ap.S, "SEM030", "无法推导 lambda 参数 %q 的类型，请显式标注类型", ap.Name)
			pt = TypInvalid
		}
		params = append(params, ParamInfo{Name: ap.Name, Type: pt, IsVar: ap.IsVar})
		paramTypes = append(paramTypes, pt)
	}

	// 3. Create isolated lambda scope containing captures + params; also record implicit outer captures.
	prevScope := c.curScope
	prevFunc := c.curFunc
	prevLoop := c.loopDepth

	lambdaRoot := &scope{parent: c.globalScope, bindings: map[string]*Binding{}}
	for _, cap := range captures {
		lambdaRoot.define(&Binding{Name: cap.Name, Type: cap.Type})
	}
	for _, p := range params {
		lambdaRoot.define(&Binding{Name: p.Name, Type: p.Type, IsVar: p.IsVar, IsParam: true})
	}

	// Also allow implicit capture of outer locals when not shadowed.
	c.curScope = &scope{parent: lambdaRoot, bindings: map[string]*Binding{}}
	// Attach outerScope fallback for free-variable discovery by pre-scanning outer locals referenced in body.
	c.collectImplicitCaptures(lam.Body, lambdaRoot, outerScope, captureMap, &captures)

	var retHint Type
	if expFT != nil {
		retHint = expFT.Return
	}
	c.curFunc = &FuncSig{Name: "<lambda>", Params: params, Return: retHint}
	c.loopDepth = 0

	var bodyType Type
	if blk, ok := lam.Body.(*ast.BlockExpr); ok {
		bodyType = c.checkBlock(blk, retHint)
	} else {
		bodyType = c.checkExpr(lam.Body, retHint)
	}
	if retHint != nil && retHint != TypInvalid && !c.checkAssignable(retHint, bodyType, lam.Body) {
		c.diags.Errorf(lam.Body.Span(), "SEM007", "lambda 返回值类型不匹配：期望 %s，实际 %s", retHint, bodyType)
	}
	finalRet := bodyType
	if retHint != nil && retHint != TypInvalid {
		finalRet = retHint
	}

	c.curScope = prevScope
	c.curFunc = prevFunc
	c.loopDepth = prevLoop

	ft := &FuncType{Params: paramTypes, Return: finalRet}
	c.prog.Lambdas[lam] = &LambdaInfo{
		Params:   params,
		Captures: captures,
		Return:   finalRet,
		FuncType: ft,
	}
	return ft
}

func (c *checker) collectImplicitCaptures(node ast.Node, lambdaRoot, outerScope *scope, captured map[string]bool, out *[]CaptureInfo) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.IdentExpr:
		if captured[n.Name] || lambdaRoot.lookup(n.Name) != nil {
			return
		}
		if b := outerScope.lookup(n.Name); b != nil && !b.IsConst {
			captured[n.Name] = true
			*out = append(*out, CaptureInfo{Name: n.Name, Type: b.Type, Outer: b})
			lambdaRoot.define(&Binding{Name: n.Name, Type: b.Type})
		}
	case *ast.BlockExpr:
		for _, s := range n.Stmts {
			c.collectImplicitCaptures(s, lambdaRoot, outerScope, captured, out)
		}
		c.collectImplicitCaptures(n.Tail, lambdaRoot, outerScope, captured, out)
	case *ast.BindingStmt:
		c.collectImplicitCaptures(n.Value, lambdaRoot, outerScope, captured, out)
	case *ast.AssignStmt:
		c.collectImplicitCaptures(n.Left, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.Right, lambdaRoot, outerScope, captured, out)
	case *ast.ReturnStmt:
		c.collectImplicitCaptures(n.Value, lambdaRoot, outerScope, captured, out)
	case *ast.DeferStmt:
		c.collectImplicitCaptures(n.Expr, lambdaRoot, outerScope, captured, out)
	case *ast.ExprStmt:
		c.collectImplicitCaptures(n.Expr, lambdaRoot, outerScope, captured, out)
	case *ast.UnaryExpr:
		c.collectImplicitCaptures(n.Operand, lambdaRoot, outerScope, captured, out)
	case *ast.BinaryExpr:
		c.collectImplicitCaptures(n.Left, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.Right, lambdaRoot, outerScope, captured, out)
	case *ast.CallExpr:
		c.collectImplicitCaptures(n.Callee, lambdaRoot, outerScope, captured, out)
		for _, a := range n.Args {
			c.collectImplicitCaptures(a, lambdaRoot, outerScope, captured, out)
		}
	case *ast.FieldExpr:
		c.collectImplicitCaptures(n.Base, lambdaRoot, outerScope, captured, out)
	case *ast.StructLitExpr:
		for _, f := range n.Fields {
			c.collectImplicitCaptures(f.Value, lambdaRoot, outerScope, captured, out)
		}
	case *ast.IfExpr:
		c.collectImplicitCaptures(n.Cond, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.Then, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.Else, lambdaRoot, outerScope, captured, out)
	case *ast.ForExpr:
		c.collectImplicitCaptures(n.Iter, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.Cond, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.Body, lambdaRoot, outerScope, captured, out)
	case *ast.ListLitExpr:
		for _, el := range n.Elements {
			c.collectImplicitCaptures(el, lambdaRoot, outerScope, captured, out)
		}
	case *ast.IndexExpr:
		c.collectImplicitCaptures(n.Base, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.Index, lambdaRoot, outerScope, captured, out)
	case *ast.SliceExpr:
		c.collectImplicitCaptures(n.Base, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.Start, lambdaRoot, outerScope, captured, out)
		c.collectImplicitCaptures(n.End, lambdaRoot, outerScope, captured, out)
	case *ast.MatchExpr:
		c.collectImplicitCaptures(n.Value, lambdaRoot, outerScope, captured, out)
		for _, arm := range n.Arms {
			c.collectImplicitCaptures(arm.Body, lambdaRoot, outerScope, captured, out)
		}
	case *ast.CastExpr:
		c.collectImplicitCaptures(n.Expr, lambdaRoot, outerScope, captured, out)
	}
}

func (c *checker) checkGenericFuncCall(call *ast.CallExpr, sig *FuncSig) Type {
	if len(call.Args) != len(sig.Params) {
		c.diags.Errorf(call.Span(), "SEM026", "参数数量不匹配：期望 %d 个，实际 %d 个", len(sig.Params), len(call.Args))
		for _, a := range call.Args {
			c.checkExpr(a, nil)
		}
		return TypInvalid
	}
	inferred := map[*TypeParamType]Type{}
	if len(call.TypeArgs) > 0 {
		if len(call.TypeArgs) != len(sig.TypeParams) {
			c.diags.Errorf(call.Span(), "SEM029", "泛型函数 %s 期望 %d 个类型实参，实际 %d 个", sig.Name, len(sig.TypeParams), len(call.TypeArgs))
			return TypInvalid
		}
		for i, ta := range call.TypeArgs {
			inferred[sig.TypeParams[i]] = c.resolveType(ta)
		}
	}
	argTypes := make([]Type, len(call.Args))
	for i, arg := range call.Args {
		hint := c.substitute(sig.Params[i].Type, inferred, arg.Span())
		if containsTypeParam(hint) {
			hint = nil
		}
		argTypes[i] = c.checkExpr(arg, hint)
		inferTypeArg(sig.Params[i].Type, argTypes[i], inferred)
	}
	typeArgs := make([]Type, len(sig.TypeParams))
	for i, tp := range sig.TypeParams {
		t, ok := inferred[tp]
		if !ok {
			c.diags.Errorf(call.Span(), "SEM029", "无法推导泛型函数 %s 的类型参数 %s", sig.Name, tp.Name)
			return TypInvalid
		}
		typeArgs[i] = t
	}
	c.checkTypeParamConstraints(sig.TypeParams, typeArgs, call.Span())
	env := makeTypeEnv(sig.TypeParams, typeArgs)
	for i, p := range sig.Params {
		expectedParam := c.substitute(p.Type, env, call.Args[i].Span())
		if !c.checkAssignable(expectedParam, argTypes[i], call.Args[i]) {
			c.diags.Errorf(call.Args[i].Span(), "SEM026", "第 %d 个参数类型不匹配：期望 %s，实际 %s", i+1, expectedParam, argTypes[i])
		}
		if p.IsVar && !c.isAssignable(call.Args[i]) {
			c.diags.Errorf(call.Args[i].Span(), "SEM011", "var 参数 %q 必须传入可修改的变量或字段", p.Name)
		}
	}
	inst := c.recordFuncInst(sig, typeArgs)
	c.prog.GenericCalls[call] = inst
	return c.substitute(sig.Return, env, call.Span())
}

func (c *checker) checkGenericMethodCall(call *ast.CallExpr, field *ast.FieldExpr, recvType Type, sig *FuncSig, implTypeArgs []Type) Type {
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
	params := sig.Params[1:]
	if len(call.Args) != len(params) {
		c.diags.Errorf(call.Span(), "SEM026", "参数数量不匹配：期望 %d 个，实际 %d 个", len(params), len(call.Args))
		for _, a := range call.Args {
			c.checkExpr(a, nil)
		}
		return TypInvalid
	}
	inferred := map[*TypeParamType]Type{}
	for i, a := range implTypeArgs {
		if i < len(sig.TypeParams) {
			inferred[sig.TypeParams[i]] = a
		}
	}
	methodParamStart := len(implTypeArgs)
	if len(call.TypeArgs) > 0 {
		for i, ta := range call.TypeArgs {
			if methodParamStart+i < len(sig.TypeParams) {
				inferred[sig.TypeParams[methodParamStart+i]] = c.resolveType(ta)
			}
		}
	}
	argTypes := make([]Type, len(call.Args))
	for i, arg := range call.Args {
		hint := c.substitute(params[i].Type, inferred, arg.Span())
		if containsTypeParam(hint) {
			hint = nil
		}
		argTypes[i] = c.checkExpr(arg, hint)
		inferTypeArg(params[i].Type, argTypes[i], inferred)
	}
	typeArgs := make([]Type, len(sig.TypeParams))
	for i, tp := range sig.TypeParams {
		t, ok := inferred[tp]
		if !ok {
			c.diags.Errorf(call.Span(), "SEM029", "无法推导泛型方法 %s 的类型参数 %s", sig.Name, tp.Name)
			return TypInvalid
		}
		typeArgs[i] = t
	}
	c.checkTypeParamConstraints(sig.TypeParams, typeArgs, call.Span())
	env := makeTypeEnv(sig.TypeParams, typeArgs)
	for i, p := range params {
		expectedParam := c.substitute(p.Type, env, call.Args[i].Span())
		if !c.checkAssignable(expectedParam, argTypes[i], call.Args[i]) {
			c.diags.Errorf(call.Args[i].Span(), "SEM026", "第 %d 个参数类型不匹配：期望 %s，实际 %s", i+1, expectedParam, argTypes[i])
		}
		if p.IsVar && !c.isAssignable(call.Args[i]) {
			c.diags.Errorf(call.Args[i].Span(), "SEM011", "var 参数 %q 必须传入可修改的变量或字段", p.Name)
		}
	}
	inst := c.recordFuncInst(sig, typeArgs)
	c.prog.GenericCalls[call] = inst
	c.prog.MethodCalls[call] = sig
	return c.substitute(sig.Return, env, call.Span())
}

func (c *checker) checkMatch(m *ast.MatchExpr, expected Type) Type {
	valType := c.checkExpr(m.Value, nil)
	var resultType Type
	hasWildcard := false
	coveredVariants := map[int]bool{}

	for _, arm := range m.Arms {
		c.pushScope()
		isCatchAll, variantTag := c.checkPattern(arm.Pattern, valType)
		if isCatchAll {
			hasWildcard = true
		}
		if variantTag >= 0 {
			coveredVariants[variantTag] = true
		}
		armHint := expected
		if resultType != nil {
			armHint = resultType
		}
		armType := c.checkExpr(arm.Body, armHint)
		if resultType == nil {
			resultType = armType
		} else if !Equal(resultType, armType) {
			c.diags.Errorf(arm.Body.Span(), "SEM027", "match 分支结果类型不一致：期望 %s，实际 %s", resultType, armType)
		}
		c.popScope()
	}

	if en, ok := valType.(*EnumType); ok && !hasWildcard {
		for _, v := range en.Variants {
			if !coveredVariants[v.Tag] {
				c.diags.Errorf(m.Span(), "SEM027", "match 未穷尽 enum %s 的变体 %q", en.Name, v.Name)
			}
		}
	} else if !hasWildcard && valType != TypInvalid {
		if _, isEnum := valType.(*EnumType); !isEnum {
			c.diags.Errorf(m.Span(), "SEM027", "非 enum 类型的 match 必须包含 '_' 或变量通配分支")
		}
	}

	if resultType == nil {
		return TypUnit
	}
	return resultType
}

// checkPattern validates a pattern against expectedType and binds any pattern variables in curScope.
// Returns (isCatchAll, variantTagOrNeg1).
func (c *checker) checkPattern(pat ast.Pattern, expectedType Type) (bool, int) {
	if pat == nil {
		return false, -1
	}
	switch p := pat.(type) {
	case *ast.WildcardPattern:
		return true, -1
	case *ast.IdentPattern:
		c.curScope.define(&Binding{Name: p.Name, Type: expectedType})
		return true, -1
	case *ast.LiteralPattern:
		lt := c.checkExpr(p.Expr, expectedType)
		if !Equal(expectedType, lt) {
			c.diags.Errorf(p.Span(), "SEM027", "模式字面量类型不匹配：期望 %s，实际 %s", expectedType, lt)
		}
		return false, -1
	case *ast.VariantPattern:
		en, ok := expectedType.(*EnumType)
		if !ok {
			if expectedType != TypInvalid {
				c.diags.Errorf(p.Span(), "SEM027", "变体模式只能匹配 enum 类型，实际为 %s", expectedType)
			}
			return false, -1
		}
		var varName string
		if len(p.Path) == 2 {
			matchOrigin := en.Origin != nil && p.Path[0] == en.Origin.Name
			if p.Path[0] != en.Name && !matchOrigin {
				c.diags.Errorf(p.Span(), "SEM027", "模式 enum 类型不匹配：期望 %s，实际 %s", en.Name, p.Path[0])
				return false, -1
			}
			varName = p.Path[1]
		} else if len(p.Path) == 1 {
			varName = p.Path[0]
		} else {
			c.diags.Errorf(p.Span(), "SEM027", "无效的变体模式路径")
			return false, -1
		}
		vi := en.VariantIndex(varName)
		if vi < 0 {
			c.diags.Errorf(p.Span(), "SEM027", "enum %s 没有变体 %q", en.Name, varName)
			return false, -1
		}
		variant := en.Variants[vi]
		c.prog.EnumVariants[p] = &EnumVariantRef{Enum: en, Variant: vi}
		if len(p.Args) != len(variant.Fields) {
			c.diags.Errorf(p.Span(), "SEM027", "变体模式 %s.%s 期望 %d 个子模式，实际 %d 个", en.Name, variant.Name, len(variant.Fields), len(p.Args))
			return false, vi
		}
		allArgsCatchAll := true
		for i, sub := range p.Args {
			subCatch, _ := c.checkPattern(sub, variant.Fields[i])
			if !subCatch {
				allArgsCatchAll = false
			}
		}
		if allArgsCatchAll {
			return false, vi
		}
		return false, -1
	default:
		return false, -1
	}
}

func (c *checker) collectTraitImpl(d *ast.ImplDecl) {
	traitType := c.resolveType(d.Trait)
	tr, ok := traitType.(*TraitType)
	if !ok {
		if traitType != TypInvalid {
			c.diags.Errorf(d.Trait.Span(), "SEM028", "impl 的左侧必须是 trait，实际为 %s", traitType)
		}
		return
	}
	target := c.resolveType(d.Target)
	if target == TypInvalid {
		return
	}
	impl := &TraitImpl{
		Trait:   tr,
		Target:  target,
		Methods: map[string]*FuncSig{},
		Decl:    d,
	}
	for _, m := range d.Methods {
		req := tr.MethodMap[m.Name]
		if req == nil {
			c.diags.Errorf(m.Span(), "SEM028", "trait %q 中未声明方法 %q", tr.Name, m.Name)
			continue
		}
		sig := c.resolveFuncSig(m, target)
		sig.Trait = tr
		if len(sig.Params) != len(req.Params) || !Equal(sig.Return, req.Return) {
			c.diags.Errorf(m.Span(), "SEM028", "方法 %q 签名与 trait %q 不匹配", m.Name, tr.Name)
		} else {
			for i := 1; i < len(sig.Params); i++ {
				if !Equal(sig.Params[i].Type, req.Params[i].Type) || sig.Params[i].IsVar != req.Params[i].IsVar {
					c.diags.Errorf(m.Span(), "SEM028", "方法 %q 第 %d 个参数与 trait %q 不匹配", m.Name, i, tr.Name)
				}
			}
		}
		impl.Methods[m.Name] = sig
		c.prog.FuncOrder = append(c.prog.FuncOrder, sig)
	}
	for _, req := range tr.Methods {
		if impl.Methods[req.Name] == nil {
			c.diags.Errorf(d.Span(), "SEM028", "impl %s for %s 缺少必需方法 %q", tr.Name, target, req.Name)
		}
	}
	c.prog.TraitImpls = append(c.prog.TraitImpls, impl)
}

func (c *checker) findTraitImpl(target Type, tr *TraitType) *TraitImpl {
	for _, impl := range c.prog.TraitImpls {
		if impl.Trait == tr && Equal(impl.Target, target) {
			return impl
		}
	}
	return nil
}

func (c *checker) lookupMethod(target Type, name string) *FuncSig {
	switch tv := target.(type) {
	case *StructType:
		if sig := tv.Methods[name]; sig != nil {
			return sig
		}
	case *EnumType:
		if sig := tv.Methods[name]; sig != nil {
			return sig
		}
	}
	for _, impl := range c.prog.TraitImpls {
		if Equal(impl.Target, target) {
			if sig := impl.Methods[name]; sig != nil {
				return sig
			}
		}
	}
	return nil
}

func (c *checker) checkAssignable(dst, src Type, expr ast.Expr) bool {
	if Equal(dst, src) {
		return true
	}
	if dt, ok := dst.(*DynType); ok {
		if impl := c.findTraitImpl(src, dt.Trait); impl != nil {
			if expr != nil {
				c.prog.DynBoxes[expr] = impl
			}
			return true
		}
	}
	return false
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
		if !c.checkAssignable(p.Type, at, arg) {
			c.diags.Errorf(arg.Span(), "SEM026", "第 %d 个参数类型不匹配：期望 %s，实际 %s", i+1, p.Type, at)
		}
		if p.IsVar && !c.isAssignable(arg) {
			c.diags.Errorf(arg.Span(), "SEM011", "var 参数 %q 必须传入可修改的变量或字段", p.Name)
		}
	}
}

package sem

import (
	"fmt"
	"strings"

	"lin/internal/ast"
	"lin/internal/diag"
)

// FuncInst records one concrete specialization of a generic function or method.
type FuncInst struct {
	Sig      *FuncSig
	TypeArgs []Type
	Key      string
}

// TypeKey returns a C-identifier-safe unique key for a concrete type.
func TypeKey(t Type) string {
	switch v := t.(type) {
	case *BasicType:
		return v.Name
	case *PointerType:
		return "P_" + TypeKey(v.Elem)
	case *ListType:
		return "List_" + TypeKey(v.Elem)
	case *SliceType:
		return "Slice_" + TypeKey(v.Elem)
	case *MapType:
		return "Map_" + TypeKey(v.Key) + "_" + TypeKey(v.Val)
	case *SetType:
		return "Set_" + TypeKey(v.Elem)
	case *ChannelType:
		return "Channel_" + TypeKey(v.Elem)
	case *MutexType:
		return "Mutex_" + TypeKey(v.Elem)
	case *StructType:
		return v.Name
	case *EnumType:
		return v.Name
	case *DynType:
		return "Dyn_" + v.Trait.Name
	case *TypeParamType:
		return "TP_" + v.Name
	case *FuncType:
		parts := make([]string, len(v.Params))
		for i, p := range v.Params {
			parts[i] = TypeKey(p)
		}
		return "Fn_" + strings.Join(parts, "_") + "__" + TypeKey(v.Return)
	default:
		return "Unknown"
	}
}

func (c *checker) pushTypeParams(astParams []ast.TypeParam, where []ast.WherePredicate) ([]*TypeParamType, map[string]*TypeParamType) {
	prev := c.typeParams
	next := map[string]*TypeParamType{}
	for k, v := range prev {
		next[k] = v
	}
	var params []*TypeParamType
	for i, ap := range astParams {
		tp := &TypeParamType{Name: ap.Name, Index: i}
		for _, ct := range ap.Constraints {
			resolved := c.resolveType(ct)
			if tr, ok := resolved.(*TraitType); ok {
				tp.Constraints = append(tp.Constraints, tr)
			} else if resolved != TypInvalid {
				c.diags.Errorf(ct.Span(), "SEM029", "泛型约束必须是 trait，实际为 %s", resolved)
			}
		}
		params = append(params, tp)
		next[ap.Name] = tp
	}
	c.typeParams = next
	for _, wp := range where {
		if nt, ok := wp.Type.(*ast.NamedType); ok && len(nt.Path) == 1 {
			if tp, ok := next[nt.Path[0]]; ok {
				for _, ct := range wp.Constraints {
					resolved := c.resolveType(ct)
					if tr, ok := resolved.(*TraitType); ok {
						tp.Constraints = append(tp.Constraints, tr)
					} else if resolved != TypInvalid {
						c.diags.Errorf(ct.Span(), "SEM029", "where 约束必须是 trait，实际为 %s", resolved)
					}
				}
			}
		}
	}
	return params, prev
}

func (c *checker) instantiateStruct(base *StructType, args []Type, span diag.Span) *StructType {
	if len(args) != len(base.TypeParams) {
		c.diags.Errorf(span, "SEM029", "泛型 struct %s 期望 %d 个类型实参，实际 %d 个", base.Name, len(base.TypeParams), len(args))
		return base
	}
	c.checkTypeParamConstraints(base.TypeParams, args, span)
	key := makeInstKey(base.Name, args)
	if cached, ok := c.prog.InstStructs[key]; ok {
		return cached
	}
	env := makeTypeEnv(base.TypeParams, args)
	inst := &StructType{
		Name:     key,
		Origin:   base,
		TypeArgs: append([]Type(nil), args...),
		Methods:  map[string]*FuncSig{},
		Decl:     base.Decl,
	}
	// Cache before substituting fields so recursive pointers (`*Node[T]`) terminate cleanly.
	c.prog.InstStructs[key] = inst
	if !hasTypeParam(args) {
		c.prog.StructOrder = append(c.prog.StructOrder, inst)
	}
	for _, f := range base.Fields {
		inst.Fields = append(inst.Fields, FieldInfo{
			Name: f.Name,
			Type: c.substitute(f.Type, env, span),
			Pub:  f.Pub,
		})
	}
	return inst
}

func (c *checker) instantiateEnum(base *EnumType, args []Type, span diag.Span) *EnumType {
	if len(args) != len(base.TypeParams) {
		c.diags.Errorf(span, "SEM029", "泛型 enum %s 期望 %d 个类型实参，实际 %d 个", base.Name, len(base.TypeParams), len(args))
		return base
	}
	c.checkTypeParamConstraints(base.TypeParams, args, span)
	key := makeInstKey(base.Name, args)
	if cached, ok := c.prog.InstEnums[key]; ok {
		return cached
	}
	env := makeTypeEnv(base.TypeParams, args)
	inst := &EnumType{
		Name:     key,
		Origin:   base,
		TypeArgs: append([]Type(nil), args...),
		Methods:  map[string]*FuncSig{},
		Decl:     base.Decl,
	}
	c.prog.InstEnums[key] = inst
	if !hasTypeParam(args) {
		c.prog.EnumOrder = append(c.prog.EnumOrder, inst)
	}
	for _, v := range base.Variants {
		fields := make([]Type, len(v.Fields))
		for i, ft := range v.Fields {
			fields[i] = c.substitute(ft, env, span)
		}
		inst.Variants = append(inst.Variants, VariantInfo{
			Name:   v.Name,
			Tag:    v.Tag,
			Fields: fields,
		})
	}
	return inst
}

func (c *checker) substitute(t Type, env map[*TypeParamType]Type, span diag.Span) Type {
	if t == nil || len(env) == 0 {
		return t
	}
	switch v := t.(type) {
	case *TypeParamType:
		if rep, ok := env[v]; ok {
			return rep
		}
		return v
	case *PointerType:
		return &PointerType{Elem: c.substitute(v.Elem, env, span)}
	case *ListType:
		return &ListType{Elem: c.substitute(v.Elem, env, span)}
	case *SliceType:
		return &SliceType{Elem: c.substitute(v.Elem, env, span)}
	case *MapType:
		return &MapType{Key: c.substitute(v.Key, env, span), Val: c.substitute(v.Val, env, span)}
	case *SetType:
		return &SetType{Elem: c.substitute(v.Elem, env, span)}
	case *ChannelType:
		return &ChannelType{Elem: c.substitute(v.Elem, env, span)}
	case *MutexType:
		return &MutexType{Elem: c.substitute(v.Elem, env, span)}
	case *StructType:
		if v.Origin != nil && len(v.TypeArgs) > 0 {
			newArgs := make([]Type, len(v.TypeArgs))
			for i, a := range v.TypeArgs {
				newArgs[i] = c.substitute(a, env, span)
			}
			return c.instantiateStruct(v.Origin, newArgs, span)
		}
		return v
	case *EnumType:
		if v.Origin != nil && len(v.TypeArgs) > 0 {
			newArgs := make([]Type, len(v.TypeArgs))
			for i, a := range v.TypeArgs {
				newArgs[i] = c.substitute(a, env, span)
			}
			return c.instantiateEnum(v.Origin, newArgs, span)
		}
		return v
	case *FuncType:
		params := make([]Type, len(v.Params))
		for i, p := range v.Params {
			params[i] = c.substitute(p, env, span)
		}
		return &FuncType{Params: params, Return: c.substitute(v.Return, env, span)}
	default:
		return t
	}
}

func (c *checker) checkTypeParamConstraints(params []*TypeParamType, args []Type, span diag.Span) {
	for i, p := range params {
		if i >= len(args) {
			break
		}
		arg := args[i]
		if arg == TypInvalid {
			continue
		}
		if tp, isTP := arg.(*TypeParamType); isTP {
			for _, req := range p.Constraints {
				if !typeParamHasConstraint(tp, req) {
					c.diags.Errorf(span, "SEM029", "类型参数 %s 未满足 trait 约束 %s", tp.Name, req.Name)
				}
			}
			continue
		}
		for _, req := range p.Constraints {
			if c.findTraitImpl(arg, req) == nil {
				c.diags.Errorf(span, "SEM029", "类型 %s 未实现必需的 trait 约束 %s", arg, req.Name)
			}
		}
	}
}

func (c *checker) recordFuncInst(sig *FuncSig, args []Type) *FuncInst {
	key := makeInstKey(sig.Name, args)
	if sig.Receiver != nil {
		key = makeInstKey(sig.Receiver.String()+"_"+sig.Name, args)
	}
	if existing, ok := c.prog.FuncInstMap[key]; ok {
		return existing
	}
	inst := &FuncInst{
		Sig:      sig,
		TypeArgs: append([]Type(nil), args...),
		Key:      key,
	}
	c.prog.FuncInstMap[key] = inst
	if !hasTypeParam(args) {
		c.prog.FuncInsts = append(c.prog.FuncInsts, inst)
	}
	return inst
}

func inferTypeArg(paramType, argType Type, inferred map[*TypeParamType]Type) {
	if paramType == nil || argType == nil || argType == TypInvalid {
		return
	}
	switch pt := paramType.(type) {
	case *TypeParamType:
		if _, exists := inferred[pt]; !exists {
			inferred[pt] = argType
		}
	case *PointerType:
		if at, ok := argType.(*PointerType); ok {
			inferTypeArg(pt.Elem, at.Elem, inferred)
		}
	case *ListType:
		if at, ok := argType.(*ListType); ok {
			inferTypeArg(pt.Elem, at.Elem, inferred)
		}
	case *SliceType:
		if at, ok := argType.(*SliceType); ok {
			inferTypeArg(pt.Elem, at.Elem, inferred)
		}
	case *MapType:
		if at, ok := argType.(*MapType); ok {
			inferTypeArg(pt.Key, at.Key, inferred)
			inferTypeArg(pt.Val, at.Val, inferred)
		}
	case *SetType:
		if at, ok := argType.(*SetType); ok {
			inferTypeArg(pt.Elem, at.Elem, inferred)
		}
	case *ChannelType:
		if at, ok := argType.(*ChannelType); ok {
			inferTypeArg(pt.Elem, at.Elem, inferred)
		}
	case *MutexType:
		if at, ok := argType.(*MutexType); ok {
			inferTypeArg(pt.Elem, at.Elem, inferred)
		}
	case *StructType:
		if at, ok := argType.(*StructType); ok && pt.Origin != nil && at.Origin == pt.Origin {
			for i := 0; i < len(pt.TypeArgs) && i < len(at.TypeArgs); i++ {
				inferTypeArg(pt.TypeArgs[i], at.TypeArgs[i], inferred)
			}
		}
	case *EnumType:
		if at, ok := argType.(*EnumType); ok && pt.Origin != nil && at.Origin == pt.Origin {
			for i := 0; i < len(pt.TypeArgs) && i < len(at.TypeArgs); i++ {
				inferTypeArg(pt.TypeArgs[i], at.TypeArgs[i], inferred)
			}
		}
	}
}

func (c *checker) resolveGenericEnumRef(gref *ast.GenericRefExpr) *EnumType {
	ident, ok := gref.Base.(*ast.IdentExpr)
	if !ok {
		return nil
	}
	en, ok := c.prog.Enums[ident.Name]
	if !ok || len(en.TypeParams) == 0 {
		return nil
	}
	args := make([]Type, len(gref.TypeArgs))
	for i, ta := range gref.TypeArgs {
		args[i] = c.resolveType(ta)
	}
	return c.instantiateEnum(en, args, gref.Span())
}

func makeInstKey(base string, args []Type) string {
	if len(args) == 0 {
		return base
	}
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = TypeKey(a)
	}
	return fmt.Sprintf("%s__%s", base, strings.Join(parts, "_"))
}

func makeTypeEnv(params []*TypeParamType, args []Type) map[*TypeParamType]Type {
	env := make(map[*TypeParamType]Type, len(params))
	for i, p := range params {
		if i < len(args) {
			env[p] = args[i]
		}
	}
	return env
}

func typeParamHasConstraint(tp *TypeParamType, tr *TraitType) bool {
	for _, c := range tp.Constraints {
		if c == tr {
			return true
		}
	}
	return false
}

func hasTypeParam(args []Type) bool {
	for _, a := range args {
		if containsTypeParam(a) {
			return true
		}
	}
	return false
}

func containsTypeParam(t Type) bool {
	switch v := t.(type) {
	case *TypeParamType:
		return true
	case *PointerType:
		return containsTypeParam(v.Elem)
	case *ListType:
		return containsTypeParam(v.Elem)
	case *SliceType:
		return containsTypeParam(v.Elem)
	case *MapType:
		return containsTypeParam(v.Key) || containsTypeParam(v.Val)
	case *SetType:
		return containsTypeParam(v.Elem)
	case *ChannelType:
		return containsTypeParam(v.Elem)
	case *MutexType:
		return containsTypeParam(v.Elem)
	case *StructType:
		return hasTypeParam(v.TypeArgs)
	case *EnumType:
		return hasTypeParam(v.TypeArgs)
	default:
		return false
	}
}

package cgen

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"lin/internal/ir"
	"lin/internal/sem"
)

// Emit generates standard C17 source code for a lowered ir.Program.
func Emit(prog *ir.Program) string {
	g := &emitter{
		prog:       prog,
		allocTypes: map[string]sem.Type{},
		funcTypes:  map[string]*sem.FuncType{},
		listTypes:  map[string]sem.Type{},
		mapTypes:   map[string]*sem.MapType{},
		setTypes:   map[string]sem.Type{},
		chanTypes:  map[string]sem.Type{},
		mutexTypes: map[string]sem.Type{},
	}
	g.collectTypes()
	return g.emitProgram()
}

type emitter struct {
	prog       *ir.Program
	b          strings.Builder
	indent     int
	allocTypes map[string]sem.Type
	funcTypes  map[string]*sem.FuncType
	listTypes  map[string]sem.Type
	mapTypes   map[string]*sem.MapType
	setTypes   map[string]sem.Type
	chanTypes  map[string]sem.Type
	mutexTypes map[string]sem.Type
	usesSpawn  bool
	curFunc    *ir.Func
	defers     []deferEntry
	deferSeq   int
	rootSeq    int
}

type deferEntry struct {
	flag string
	expr ir.Expr
}

func (g *emitter) collectTypes() {
	for _, st := range g.prog.Structs {
		for _, f := range st.Fields {
			g.registerFuncType(f.Type)
		}
	}
	for _, en := range g.prog.Enums {
		for _, v := range en.Variants {
			for _, ft := range v.Fields {
				g.registerFuncType(ft)
			}
		}
	}
	for _, fn := range g.prog.Funcs {
		g.registerFuncType(fn.Return)
		for _, p := range fn.Params {
			g.registerFuncType(p.Type)
		}
		g.scanStmts(fn.Body)
	}
	for _, cl := range g.prog.Closures {
		g.registerFuncType(cl.FuncType)
		g.scanStmts(cl.Body)
	}
}

func (g *emitter) registerFuncType(t sem.Type) {
	switch v := t.(type) {
	case *sem.FuncType:
		key := sem.TypeKey(v)
		if _, exists := g.funcTypes[key]; !exists {
			g.funcTypes[key] = v
			for _, p := range v.Params {
				g.registerFuncType(p)
			}
			g.registerFuncType(v.Return)
		}
	case *sem.PointerType:
		g.registerFuncType(v.Elem)
	case *sem.ListType:
		g.listTypes[sem.TypeKey(v.Elem)] = v.Elem
		g.registerFuncType(v.Elem)
	case *sem.SliceType:
		g.listTypes[sem.TypeKey(v.Elem)] = v.Elem
		g.registerFuncType(v.Elem)
	case *sem.MapType:
		g.mapTypes[sem.TypeKey(v)] = v
		g.registerFuncType(v.Key)
		g.registerFuncType(v.Val)
	case *sem.SetType:
		g.setTypes[sem.TypeKey(v.Elem)] = v.Elem
		g.registerFuncType(v.Elem)
	case *sem.ChannelType:
		g.chanTypes[sem.TypeKey(v.Elem)] = v.Elem
		g.registerFuncType(v.Elem)
	case *sem.MutexType:
		g.mutexTypes[sem.TypeKey(v.Elem)] = v.Elem
		g.registerFuncType(v.Elem)
		g.registerFuncType(&sem.FuncType{Params: []sem.Type{&sem.PointerType{Elem: v.Elem}}, Return: sem.TypUnit})
	}
}

func (g *emitter) scanStmts(stmts []ir.Stmt) {
	for _, s := range stmts {
		switch st := s.(type) {
		case *ir.VarDeclStmt:
			g.scanExpr(st.Value)
		case *ir.AssignStmt:
			g.scanExpr(st.Left)
			g.scanExpr(st.Right)
		case *ir.ReturnStmt:
			g.scanExpr(st.Value)
		case *ir.DeferStmt:
			g.scanExpr(st.Expr)
		case *ir.ExprStmt:
			g.scanExpr(st.Expr)
		case *ir.BlockStmt:
			g.scanStmts(st.Stmts)
		case *ir.IfStmt:
			g.scanExpr(st.Cond)
			g.scanStmts(st.Then)
			g.scanStmts(st.Else)
		case *ir.WhileStmt:
			g.scanExpr(st.Cond)
			g.scanStmts(st.Body)
		case *ir.ForRangeStmt:
			g.scanExpr(st.Start)
			g.scanExpr(st.End)
			g.scanStmts(st.Body)
		case *ir.ForEachStmt:
			g.registerFuncType(st.Iter.Type())
			g.scanExpr(st.Iter)
			g.scanStmts(st.Body)
		}
	}
}

func (g *emitter) scanExpr(e ir.Expr) {
	if e == nil {
		return
	}
	switch v := e.(type) {
	case *ir.HeapAlloc:
		key := typeKey(v.T.Elem)
		g.allocTypes[key] = v.T.Elem
		g.scanExpr(v.Value)
	case *ir.Unary:
		g.scanExpr(v.Operand)
	case *ir.Binary:
		g.scanExpr(v.Left)
		g.scanExpr(v.Right)
	case *ir.Cast:
		g.scanExpr(v.Expr)
	case *ir.StructLit:
		for _, f := range v.Fields {
			g.scanExpr(f.Value)
		}
	case *ir.FieldAccess:
		g.scanExpr(v.Base)
	case *ir.Call:
		for _, a := range v.Args {
			g.scanExpr(a)
		}
	case *ir.BuiltinCall:
		g.scanExpr(v.Arg)
		g.scanExpr(v.Arg2)
	case *ir.EnumConstruct:
		for _, a := range v.Args {
			g.scanExpr(a)
		}
	case *ir.EnumTag:
		g.scanExpr(v.Value)
	case *ir.EnumField:
		g.scanExpr(v.Value)
	case *ir.DynBox:
		key := typeKey(v.Impl.Target)
		g.allocTypes[key] = v.Impl.Target
		g.scanExpr(v.Value)
	case *ir.DynCall:
		g.scanExpr(v.Receiver)
		for _, a := range v.Args {
			g.scanExpr(a)
		}
	case *ir.ClosureMake:
		g.registerFuncType(v.T)
		for _, a := range v.CaptureExprs {
			g.scanExpr(a)
		}
	case *ir.ClosureCall:
		g.scanExpr(v.Callee)
		for _, a := range v.Args {
			g.scanExpr(a)
		}
	case *ir.ListLit:
		g.registerFuncType(v.T)
		for _, el := range v.Elements {
			g.scanExpr(el)
		}
	case *ir.Index:
		g.registerFuncType(v.Base.Type())
		g.scanExpr(v.Base)
		g.scanExpr(v.Index)
	case *ir.Slice:
		g.registerFuncType(v.Base.Type())
		g.scanExpr(v.Base)
		g.scanExpr(v.Start)
		g.scanExpr(v.End)
	case *ir.RuntimeCall:
		if v.Kind == "Spawn" {
			g.usesSpawn = true
		}
		g.registerFuncType(v.RecvType)
		g.registerFuncType(v.T)
		g.scanExpr(v.Recv)
		for _, a := range v.Args {
			g.scanExpr(a)
		}
	}
}

func (g *emitter) emitProgram() string {
	g.line("#include \"lin_runtime.h\"")
	g.line("")

	// 1. Forward-declare all structs and enums.
	for _, st := range g.prog.Structs {
		g.linef("typedef struct lin_T_%s lin_T_%s;", st.Name, st.Name)
	}
	for _, en := range g.prog.Enums {
		g.linef("typedef struct lin_E_%s lin_E_%s;", en.Name, en.Name)
	}
	for _, tr := range g.prog.Traits {
		g.linef("typedef struct lin_VT_%s lin_VT_%s;", tr.Name, tr.Name)
		g.linef("typedef struct lin_D_%s lin_D_%s;", tr.Name, tr.Name)
	}
	g.emitFuncTypeDefs()
	if len(g.prog.Structs) > 0 || len(g.prog.Enums) > 0 || len(g.prog.Traits) > 0 {
		g.line("")
	}

	// 2. Define structs and enums.
	for _, st := range g.prog.Structs {
		g.linef("struct lin_T_%s {", st.Name)
		g.indent++
		if len(st.Fields) == 0 {
			g.line("uint8_t _empty;")
		} else {
			for _, f := range st.Fields {
				g.linef("%s f_%s;", cType(f.Type), f.Name)
			}
		}
		g.indent--
		g.line("};")
		g.line("")
	}
	for _, en := range g.prog.Enums {
		g.emitEnumDef(en)
	}
	for _, tr := range g.prog.Traits {
		g.emitTraitDef(tr)
	}

	// 3. Emit exact GC tracers, type descriptors & typed allocation helpers.
	g.emitAllTracersAndDescs()
	g.emitTypeDescsAndAllocators()

	// 4. Emit structural equality & DebugString helpers for structs and enums, plus container helpers.
	for _, st := range g.prog.Structs {
		g.emitStructEq(st)
		g.emitStructDebug(st)
	}
	for _, en := range g.prog.Enums {
		g.emitEnumEq(en)
		g.emitEnumDebug(en)
	}
	g.emitContainerHelpers()

	// 5. Emit constants.
	for _, cd := range g.prog.Consts {
		if sl, ok := cd.Value.(*ir.StringLit); ok {
			g.linef("static const LinString lin_c_%s = { %s, %d, 0 };", cd.Name, strconv.Quote(sl.Value), len(sl.Value))
		} else {
			g.linef("static const %s lin_c_%s = %s;", cType(cd.Type), cd.Name, g.emitExpr(cd.Value))
		}
	}
	if len(g.prog.Consts) > 0 {
		g.line("")
	}

	// 6. Forward-declare all functions and closures.
	for _, fn := range g.prog.Funcs {
		g.linef("static %s;", g.funcHeader(fn))
	}
	for _, cl := range g.prog.Closures {
		g.emitClosureEnvAndProto(cl)
	}
	if len(g.prog.Funcs) > 0 || len(g.prog.Closures) > 0 {
		g.line("")
	}

	// 6b. Emit trait vtables & boxing helpers (after function prototypes).
	for _, impl := range g.prog.TraitImpls {
		g.emitTraitImplVTable(impl)
	}

	// 7. Emit function and closure bodies.
	for _, cl := range g.prog.Closures {
		g.emitClosureBody(cl)
	}
	for _, fn := range g.prog.Funcs {
		g.emitFunc(fn)
	}

	// 8. Emit C main entry point.
	g.emitMain()

	return g.b.String()
}

func (g *emitter) emitTypeDescsAndAllocators() {
	keys := make([]string, 0, len(g.allocTypes))
	for k := range g.allocTypes {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		t := g.allocTypes[k]
		ct := cType(t)
		traceFn := "NULL"
		switch v := t.(type) {
		case *sem.StructType:
			traceFn = "lin_trace_S_" + v.Name
		case *sem.EnumType:
			traceFn = "lin_trace_E_" + v.Name
		}
		g.linef("static const LinTypeDesc lin_desc_%s = { %q, sizeof(%s), 0, NULL, %s };", k, t.String(), ct, traceFn)
		g.linef("static %s *lin_alloc_%s(%s val) {", ct, k, ct)
		g.indent++
		g.linef("%s *p = (%s *)lin_gc_alloc(&lin_desc_%s);", ct, ct, k)
		g.line("*p = val;")
		g.line("return p;")
		g.indent--
		g.line("}")
		g.line("")
	}
}

func (g *emitter) emitAllTracersAndDescs() {
	for _, st := range g.prog.Structs {
		g.linef("static void lin_trace_S_%s(void *raw);", st.Name)
	}
	for _, en := range g.prog.Enums {
		g.linef("static void lin_trace_E_%s(void *raw);", en.Name)
	}
	for _, st := range g.prog.Structs {
		g.linef("static void lin_trace_S_%s(void *raw) {", st.Name)
		g.indent++
		g.linef("lin_T_%s *v = (lin_T_%s *)raw;", st.Name, st.Name)
		g.line("(void)v;")
		for _, f := range st.Fields {
			g.emitTraceField(f.Type, "v->f_"+f.Name)
		}
		g.indent--
		g.line("}")
		g.linef("static const LinTypeDesc lin_td_S_%s = { %q, sizeof(lin_T_%s), 0, NULL, lin_trace_S_%s };", st.Name, st.Name, st.Name, st.Name)
	}
	for _, en := range g.prog.Enums {
		g.linef("static void lin_trace_E_%s(void *raw) {", en.Name)
		g.indent++
		g.linef("lin_E_%s *v = (lin_E_%s *)raw;", en.Name, en.Name)
		g.line("switch (v->tag) {")
		for _, variant := range en.Variants {
			if len(variant.Fields) == 0 {
				continue
			}
			g.linef("case %d:", variant.Tag)
			g.indent++
			for i, ft := range variant.Fields {
				g.emitTraceField(ft, fmt.Sprintf("v->payload.v_%s.f_%d", variant.Name, i))
			}
			g.line("break;")
			g.indent--
		}
		g.line("default: break;")
		g.line("}")
		g.indent--
		g.line("}")
		g.linef("static const LinTypeDesc lin_td_E_%s = { %q, sizeof(lin_E_%s), 0, NULL, lin_trace_E_%s };", en.Name, en.Name, en.Name, en.Name)
	}
	if len(g.prog.Structs) > 0 || len(g.prog.Enums) > 0 {
		g.line("")
	}
}

func (g *emitter) emitTraceField(t sem.Type, expr string) {
	switch v := t.(type) {
	case *sem.PointerType, *sem.ListType, *sem.MapType, *sem.SetType, *sem.ChannelType, *sem.MutexType:
		g.linef("lin_gc_mark((void *)(%s));", expr)
	case *sem.BasicType:
		if v.Kind == sem.BasicString {
			g.linef("lin_gc_mark_str(%s);", expr)
		} else if v.Kind == sem.BasicStringBuilder || v.Kind == sem.BasicTask {
			g.linef("lin_gc_mark((void *)(%s));", expr)
		}
	case *sem.DynType:
		g.linef("lin_gc_mark((%s).data);", expr)
	case *sem.FuncType:
		g.linef("lin_gc_mark((%s).env);", expr)
	case *sem.StructType:
		g.linef("lin_trace_S_%s(&(%s));", v.Name, expr)
	case *sem.EnumType:
		g.linef("lin_trace_E_%s(&(%s));", v.Name, expr)
	}
}

func collectPointerOffsets(t sem.Type, prefix string) []string {
	switch v := t.(type) {
	case *sem.PointerType:
		if prefix == "" {
			return nil // Top-level pointer-to-pointer not common in M1; handled if needed.
		}
		return []string{prefix}
	case *sem.StructType:
		var out []string
		for _, f := range v.Fields {
			path := "f_" + f.Name
			if prefix != "" {
				path = prefix + "." + path
			}
			if _, isPtr := f.Type.(*sem.PointerType); isPtr {
				out = append(out, path)
			} else if _, isStruct := f.Type.(*sem.StructType); isStruct {
				out = append(out, collectPointerOffsets(f.Type, path)...)
			}
		}
		return out
	default:
		return nil
	}
}

func (g *emitter) emitFuncTypeDefs() {
	keys := make([]string, 0, len(g.funcTypes))
	for k := range g.funcTypes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		ft := g.funcTypes[k]
		params := []string{"void *"}
		for _, p := range ft.Params {
			params = append(params, cType(p))
		}
		g.linef("typedef struct lin_F_%s { void *env; %s (*fn)(%s); } lin_F_%s;",
			k, cType(ft.Return), strings.Join(params, ", "), k)
	}
}

func (g *emitter) emitClosureEnvAndProto(cl *ir.ClosureDecl) {
	if cl.EnvName != "" {
		g.linef("typedef struct %s {", cl.EnvName)
		g.indent++
		for _, cap := range cl.Captures {
			g.linef("%s f_%s;", cType(cap.Type), cap.Name)
		}
		g.indent--
		g.linef("} %s;", cl.EnvName)
		var ptrOffs []string
		for _, cap := range cl.Captures {
			if _, isPtr := cap.Type.(*sem.PointerType); isPtr {
				ptrOffs = append(ptrOffs, fmt.Sprintf("offsetof(%s, f_%s)", cl.EnvName, cap.Name))
			} else if _, isFn := cap.Type.(*sem.FuncType); isFn {
				ptrOffs = append(ptrOffs, fmt.Sprintf("offsetof(%s, f_%s.env)", cl.EnvName, cap.Name))
			} else if _, isDyn := cap.Type.(*sem.DynType); isDyn {
				ptrOffs = append(ptrOffs, fmt.Sprintf("offsetof(%s, f_%s.data)", cl.EnvName, cap.Name))
			}
		}
		if len(ptrOffs) > 0 {
			g.linef("static const size_t lin_ptrs_%s[] = { %s };", cl.EnvName, strings.Join(ptrOffs, ", "))
			g.linef("static const LinTypeDesc lin_desc_%s = { %q, sizeof(%s), %d, lin_ptrs_%s, NULL };",
				cl.EnvName, cl.EnvName, cl.EnvName, len(ptrOffs), cl.EnvName)
		} else {
			g.linef("static const LinTypeDesc lin_desc_%s = { %q, sizeof(%s), 0, NULL, NULL };",
				cl.EnvName, cl.EnvName, cl.EnvName)
		}
		g.linef("static %s *lin_alloc_%s(%s val) {", cl.EnvName, cl.EnvName, cl.EnvName)
		g.indent++
		g.linef("%s *p = (%s *)lin_gc_alloc(&lin_desc_%s);", cl.EnvName, cl.EnvName, cl.EnvName)
		g.line("*p = val;")
		g.line("return p;")
		g.indent--
		g.line("}")
	}
	g.linef("static %s;", g.closureHeader(cl))
}

func (g *emitter) closureHeader(cl *ir.ClosureDecl) string {
	params := []string{"void *_lin_env_raw"}
	for _, p := range cl.Params {
		params = append(params, fmt.Sprintf("%s v_%s", cType(p.Type), p.Name))
	}
	return fmt.Sprintf("%s %s(%s)", cType(cl.Return), cl.FnName, strings.Join(params, ", "))
}

func (g *emitter) emitClosureBody(cl *ir.ClosureDecl) {
	fn := &ir.Func{
		Name:        cl.FnName,
		MangledName: cl.FnName,
		Params:      cl.Params,
		Return:      cl.Return,
		Body:        cl.Body,
	}
	g.curFunc = fn
	g.defers = nil
	g.deferSeq = 0
	g.rootSeq = 0

	deferFlags := map[*ir.DeferStmt]string{}
	g.collectDefers(cl.Body, deferFlags)

	g.linef("static %s {", g.closureHeader(cl))
	g.indent++
	g.line("LinGcRootFrame *_lin_entry_frame = lin_gc_top_frame;")
	g.line("(void)_lin_entry_frame;")
	if cl.EnvName != "" {
		g.linef("%s *v__lin_env_typed = (%s *)_lin_env_raw;", cl.EnvName, cl.EnvName)
		g.emitRootPush("v__lin_env_typed")
	} else {
		g.line("(void)_lin_env_raw;")
	}
	for _, d := range g.defers {
		g.linef("bool %s = false;", d.flag)
	}
	g.emitStmts(cl.Body, deferFlags)
	if cl.Return == sem.TypUnit {
		g.emitRunDefers()
		g.line("lin_gc_top_frame = _lin_entry_frame;")
	}
	g.indent--
	g.line("}")
	g.line("")
	g.curFunc = nil
}

func (g *emitter) emitTraitDef(tr *sem.TraitType) {
	g.linef("struct lin_VT_%s {", tr.Name)
	g.indent++
	if len(tr.Methods) == 0 {
		g.line("uint8_t _empty;")
	} else {
		for _, m := range tr.Methods {
			params := []string{"void *"}
			for i := 1; i < len(m.Params); i++ {
				pt := cType(m.Params[i].Type)
				if m.Params[i].IsVar {
					pt += " *"
				}
				params = append(params, pt)
			}
			g.linef("%s (*m_%s)(%s);", cType(m.Return), m.Name, strings.Join(params, ", "))
		}
	}
	g.indent--
	g.line("};")
	g.linef("struct lin_D_%s {", tr.Name)
	g.indent++
	g.line("void *data;")
	g.linef("const lin_VT_%s *vtable;", tr.Name)
	g.indent--
	g.line("};")
	g.line("")
}

func (g *emitter) emitTraitImplVTable(impl *sem.TraitImpl) {
	tKey := typeKey(impl.Target)
	ct := cType(impl.Target)
	for _, req := range impl.Trait.Methods {
		sig := impl.Methods[req.Name]
		if sig == nil {
			continue
		}
		thunkName := fmt.Sprintf("lin_thunk_%s_%s_%s", impl.Trait.Name, tKey, req.Name)
		params := []string{"void *_raw"}
		callArgs := []string{}
		if sig.Params[0].IsVar {
			callArgs = append(callArgs, fmt.Sprintf("(%s *)_raw", ct))
		} else {
			callArgs = append(callArgs, fmt.Sprintf("*(%s *)_raw", ct))
		}
		for i := 1; i < len(sig.Params); i++ {
			pt := cType(sig.Params[i].Type)
			if sig.Params[i].IsVar {
				params = append(params, fmt.Sprintf("%s *v_%s", pt, sig.Params[i].Name))
			} else {
				params = append(params, fmt.Sprintf("%s v_%s", pt, sig.Params[i].Name))
			}
			callArgs = append(callArgs, "v_"+sig.Params[i].Name)
		}
		g.linef("static %s %s(%s) {", cType(sig.Return), thunkName, strings.Join(params, ", "))
		g.indent++
		if sig.Return == sem.TypUnit {
			g.linef("%s(%s);", ir.MangleFunc(sig), strings.Join(callArgs, ", "))
		} else {
			g.linef("return %s(%s);", ir.MangleFunc(sig), strings.Join(callArgs, ", "))
		}
		g.indent--
		g.line("}")
	}
	g.linef("static const lin_VT_%s lin_vt_%s_%s = {", impl.Trait.Name, impl.Trait.Name, tKey)
	g.indent++
	for _, req := range impl.Trait.Methods {
		g.linef(".m_%s = lin_thunk_%s_%s_%s,", req.Name, impl.Trait.Name, tKey, req.Name)
	}
	g.indent--
	g.line("};")
	if _, ok := g.allocTypes[tKey]; ok {
		g.linef("static lin_D_%s lin_box_%s_%s(%s val) {", impl.Trait.Name, impl.Trait.Name, tKey, ct)
		g.indent++
		g.linef("%s *p = lin_alloc_%s(val);", ct, tKey)
		g.linef("return (lin_D_%s){ .data = (void *)p, .vtable = &lin_vt_%s_%s };", impl.Trait.Name, impl.Trait.Name, tKey)
		g.indent--
		g.line("}")
	}
	g.line("")
}

func (g *emitter) emitEnumDef(en *sem.EnumType) {
	g.linef("struct lin_E_%s {", en.Name)
	g.indent++
	g.line("int32_t tag;")
	hasPayload := false
	for _, v := range en.Variants {
		if len(v.Fields) > 0 {
			hasPayload = true
			break
		}
	}
	if hasPayload {
		g.line("union {")
		g.indent++
		for _, v := range en.Variants {
			if len(v.Fields) == 0 {
				continue
			}
			g.line("struct {")
			g.indent++
			for i, ft := range v.Fields {
				g.linef("%s f_%d;", cType(ft), i)
			}
			g.indent--
			g.linef("} v_%s;", v.Name)
		}
		g.indent--
		g.line("} payload;")
	}
	g.indent--
	g.line("};")
	g.line("")
}

func (g *emitter) emitEnumEq(en *sem.EnumType) {
	g.linef("static bool lin_eq_E_%s(lin_E_%s a, lin_E_%s b) {", en.Name, en.Name, en.Name)
	g.indent++
	g.line("if (a.tag != b.tag) { return false; }")
	g.line("switch (a.tag) {")
	for _, v := range en.Variants {
		g.linef("case %d:", v.Tag)
		g.indent++
		if len(v.Fields) == 0 {
			g.line("return true;")
		} else {
			var checks []string
			for i, ft := range v.Fields {
				aExpr := fmt.Sprintf("a.payload.v_%s.f_%d", v.Name, i)
				bExpr := fmt.Sprintf("b.payload.v_%s.f_%d", v.Name, i)
				checks = append(checks, emitEqExpr(ft, aExpr, bExpr))
			}
			g.linef("return %s;", strings.Join(checks, " && "))
		}
		g.indent--
	}
	g.line("default: return false;")
	g.line("}")
	g.indent--
	g.line("}")
	g.line("")
}

func (g *emitter) emitStructEq(st *sem.StructType) {
	g.linef("static bool lin_eq_%s(lin_T_%s a, lin_T_%s b) {", st.Name, st.Name, st.Name)
	g.indent++
	if len(st.Fields) == 0 {
		g.line("(void)a; (void)b;")
		g.line("return true;")
	} else {
		var checks []string
		for _, f := range st.Fields {
			checks = append(checks, emitEqExpr(f.Type, "a.f_"+f.Name, "b.f_"+f.Name))
		}
		g.linef("return %s;", strings.Join(checks, " && "))
	}
	g.indent--
	g.line("}")
	g.line("")
}

func (g *emitter) funcHeader(fn *ir.Func) string {
	ret := cType(fn.Return)
	if len(fn.Params) == 0 {
		return fmt.Sprintf("%s %s(void)", ret, fn.MangledName)
	}
	parts := make([]string, 0, len(fn.Params))
	for _, p := range fn.Params {
		pt := cType(p.Type)
		if p.IsVar {
			parts = append(parts, fmt.Sprintf("%s *v_%s", pt, p.Name))
		} else {
			parts = append(parts, fmt.Sprintf("%s v_%s", pt, p.Name))
		}
	}
	return fmt.Sprintf("%s %s(%s)", ret, fn.MangledName, strings.Join(parts, ", "))
}

func (g *emitter) emitFunc(fn *ir.Func) {
	g.curFunc = fn
	g.defers = nil
	g.deferSeq = 0
	g.rootSeq = 0

	// Pre-scan defers in this function so flags are declared at function top.
	deferFlags := map[*ir.DeferStmt]string{}
	g.collectDefers(fn.Body, deferFlags)

	g.linef("static %s {", g.funcHeader(fn))
	g.indent++
	g.line("LinGcRootFrame *_lin_entry_frame = lin_gc_top_frame;")
	g.line("(void)_lin_entry_frame;")

	// Register GC-managed pointer/container parameters as GC roots.
	// Skip `self` pointer receivers since `var self` may point to a caller stack struct (already rooted by caller).
	for _, p := range fn.Params {
		if !p.IsVar && p.Name != "self" {
			g.emitRootForType("v_"+p.Name, p.Type)
		}
	}

	// Declare defer activation flags.
	for _, d := range g.defers {
		g.linef("bool %s = false;", d.flag)
	}

	g.emitStmts(fn.Body, deferFlags)

	// Emit fallthrough defers & frame pop for void functions.
	if fn.Return == sem.TypUnit {
		g.emitRunDefers()
		g.line("lin_gc_top_frame = _lin_entry_frame;")
	}
	g.indent--
	g.line("}")
	g.line("")
	g.curFunc = nil
}

func (g *emitter) collectDefers(stmts []ir.Stmt, flags map[*ir.DeferStmt]string) {
	for _, s := range stmts {
		switch st := s.(type) {
		case *ir.DeferStmt:
			g.deferSeq++
			flag := fmt.Sprintf("_lin_defer_%d", g.deferSeq)
			flags[st] = flag
			g.defers = append(g.defers, deferEntry{flag: flag, expr: st.Expr})
		case *ir.BlockStmt:
			g.collectDefers(st.Stmts, flags)
		case *ir.IfStmt:
			g.collectDefers(st.Then, flags)
			g.collectDefers(st.Else, flags)
		case *ir.WhileStmt:
			g.collectDefers(st.Body, flags)
		case *ir.ForRangeStmt:
			g.collectDefers(st.Body, flags)
		}
	}
}

func (g *emitter) emitRunDefers() {
	for i := len(g.defers) - 1; i >= 0; i-- {
		d := g.defers[i]
		g.linef("if (%s) { %s; }", d.flag, g.emitExpr(d.expr))
	}
}

func (g *emitter) emitRootPush(varName string) {
	g.rootSeq++
	id := g.rootSeq
	g.linef("void **_lin_rs_%d[] = { (void **)&%s };", id, varName)
	g.linef("LinGcRootFrame _lin_rf_%d;", id)
	g.linef("lin_gc_push_frame(&_lin_rf_%d, _lin_rs_%d, 1);", id, id)
}

func (g *emitter) emitStmts(stmts []ir.Stmt, deferFlags map[*ir.DeferStmt]string) {
	for _, s := range stmts {
		switch st := s.(type) {
		case *ir.VarDeclStmt:
			if st.Value != nil {
				g.linef("%s v_%s = %s;", cType(st.Type), st.Name, g.emitExpr(st.Value))
			} else {
				g.linef("%s v_%s = {0};", cType(st.Type), st.Name)
			}
			g.emitRootForType("v_"+st.Name, st.Type)
		case *ir.AssignStmt:
			g.linef("%s %s %s;", g.emitExpr(st.Left), st.Op, g.emitExpr(st.Right))
		case *ir.ReturnStmt:
			if st.Value != nil && g.curFunc.Return != sem.TypUnit {
				g.linef("%s _lin_ret = %s;", cType(g.curFunc.Return), g.emitExpr(st.Value))
				g.emitRunDefers()
				g.line("lin_gc_top_frame = _lin_entry_frame;")
				g.line("return _lin_ret;")
			} else {
				g.emitRunDefers()
				g.line("lin_gc_top_frame = _lin_entry_frame;")
				g.line("return;")
			}
		case *ir.BreakStmt:
			g.line("lin_gc_top_frame = _lin_loop_frame;")
			g.line("break;")
		case *ir.ContinueStmt:
			g.line("lin_gc_top_frame = _lin_loop_frame;")
			g.line("continue;")
		case *ir.DeferStmt:
			g.linef("%s = true;", deferFlags[st])
		case *ir.ExprStmt:
			g.linef("%s;", g.emitExpr(st.Expr))
		case *ir.BlockStmt:
			g.line("{")
			g.indent++
			g.line("LinGcRootFrame *_lin_blk_frame = lin_gc_top_frame;")
			g.emitStmts(st.Stmts, deferFlags)
			g.line("lin_gc_top_frame = _lin_blk_frame;")
			g.indent--
			g.line("}")
		case *ir.IfStmt:
			g.linef("if (%s) {", g.emitExpr(st.Cond))
			g.indent++
			g.line("LinGcRootFrame *_lin_blk_frame = lin_gc_top_frame;")
			g.emitStmts(st.Then, deferFlags)
			g.line("lin_gc_top_frame = _lin_blk_frame;")
			g.indent--
			if len(st.Else) > 0 {
				g.line("} else {")
				g.indent++
				g.line("LinGcRootFrame *_lin_blk_frame = lin_gc_top_frame;")
				g.emitStmts(st.Else, deferFlags)
				g.line("lin_gc_top_frame = _lin_blk_frame;")
				g.indent--
			}
			g.line("}")
		case *ir.WhileStmt:
			if st.Cond == nil {
				g.line("for (;;) {")
			} else {
				g.linef("while (%s) {", g.emitExpr(st.Cond))
			}
			g.indent++
			g.line("LinGcRootFrame *_lin_loop_frame = lin_gc_top_frame;")
			g.line("(void)_lin_loop_frame;")
			g.emitStmts(st.Body, deferFlags)
			g.line("lin_gc_top_frame = _lin_loop_frame;")
			g.indent--
			g.line("}")
		case *ir.ForRangeStmt:
			cmp := "<"
			if st.Inclusive {
				cmp = "<="
			}
			ct := cType(st.ElemType)
			g.linef("for (%s v_%s = %s, _lin_end_%s = %s; v_%s %s _lin_end_%s; v_%s++) {",
				ct, st.VarName, g.emitExpr(st.Start), st.VarName, g.emitExpr(st.End),
				st.VarName, cmp, st.VarName, st.VarName)
			g.indent++
			g.line("LinGcRootFrame *_lin_loop_frame = lin_gc_top_frame;")
			g.line("(void)_lin_loop_frame;")
			g.emitStmts(st.Body, deferFlags)
			g.line("lin_gc_top_frame = _lin_loop_frame;")
			g.indent--
			g.line("}")
		case *ir.ForEachStmt:
			iterExpr := g.emitExpr(st.Iter)
			itVar := fmt.Sprintf("_lin_it_%s", st.VarName)
			idxVar := fmt.Sprintf("_lin_idx_%s", st.VarName)
			elemCT := cType(st.ElemType)
			g.line("{")
			g.indent++
			g.linef("%s %s = %s;", cType(st.Iter.Type()), itVar, iterExpr)
			if _, isList := st.Iter.Type().(*sem.ListType); isList {
				g.linef("for (int64_t %s = 0; %s < %s->len; %s++) {", idxVar, idxVar, itVar, idxVar)
				g.indent++
				g.linef("%s v_%s = ((%s *)%s->data)[%s];", elemCT, st.VarName, elemCT, itVar, idxVar)
			} else {
				g.linef("for (int64_t %s = 0; %s < %s.len; %s++) {", idxVar, idxVar, itVar, idxVar)
				g.indent++
				g.linef("%s v_%s = ((%s *)%s.data)[%s];", elemCT, st.VarName, elemCT, itVar, idxVar)
			}
			g.line("LinGcRootFrame *_lin_loop_frame = lin_gc_top_frame;")
			g.line("(void)_lin_loop_frame;")
			g.emitStmts(st.Body, deferFlags)
			g.line("lin_gc_top_frame = _lin_loop_frame;")
			g.indent--
			g.line("}")
			g.indent--
			g.line("}")
		}
	}
}

func (g *emitter) emitExpr(e ir.Expr) string {
	switch v := e.(type) {
	case *ir.IntLit:
		return fmt.Sprintf("((%s)%s)", cType(v.T), v.Value)
	case *ir.FloatLit:
		return fmt.Sprintf("((%s)%s)", cType(v.T), v.Value)
	case *ir.StringLit:
		return fmt.Sprintf("lin_str_lit(%s, %d)", strconv.Quote(v.Value), len(v.Value))
	case *ir.CharLit:
		runes := []rune(v.Value)
		if len(runes) == 0 {
			return "((uint32_t)0)"
		}
		return fmt.Sprintf("((uint32_t)%d)", runes[0])
	case *ir.BoolLit:
		if v.Value {
			return "true"
		}
		return "false"
	case *ir.VarRef:
		if v.IsConst {
			return "lin_c_" + v.Name
		}
		if v.IsVar {
			return "(*v_" + v.Name + ")"
		}
		return "v_" + v.Name
	case *ir.Unary:
		return fmt.Sprintf("(%s(%s))", v.Op, g.emitExpr(v.Operand))
	case *ir.HeapAlloc:
		return fmt.Sprintf("lin_alloc_%s(%s)", typeKey(v.T.Elem), g.emitExpr(v.Value))
	case *ir.Binary:
		ls := g.emitExpr(v.Left)
		rs := g.emitExpr(v.Right)
		if v.Op == "+" && sem.Equal(v.T, sem.TypString) {
			return fmt.Sprintf("lin_str_concat(%s, %s)", ls, rs)
		}
		if v.Op == "==" {
			return emitEqExpr(v.Left.Type(), ls, rs)
		}
		if v.Op == "!=" {
			return "(!(" + emitEqExpr(v.Left.Type(), ls, rs) + "))"
		}
		return fmt.Sprintf("(%s %s %s)", ls, v.Op, rs)
	case *ir.Cast:
		return fmt.Sprintf("((%s)(%s))", cType(v.T), g.emitExpr(v.Expr))
	case *ir.StructLit:
		if len(v.Fields) == 0 {
			return fmt.Sprintf("((lin_T_%s){0})", v.Struct.Name)
		}
		parts := make([]string, 0, len(v.Fields))
		for _, f := range v.Fields {
			parts = append(parts, fmt.Sprintf(".f_%s = %s", f.Name, g.emitExpr(f.Value)))
		}
		return fmt.Sprintf("((lin_T_%s){ %s })", v.Struct.Name, strings.Join(parts, ", "))
	case *ir.FieldAccess:
		if v.ViaPtr {
			return fmt.Sprintf("(%s)->f_%s", g.emitExpr(v.Base), v.Field)
		}
		return fmt.Sprintf("(%s).f_%s", g.emitExpr(v.Base), v.Field)
	case *ir.Call:
		parts := make([]string, 0, len(v.Args))
		for i, a := range v.Args {
			as := g.emitExpr(a)
			if i < len(v.VarFlags) && v.VarFlags[i] {
				as = "&(" + as + ")"
			}
			parts = append(parts, as)
		}
		return fmt.Sprintf("%s(%s)", v.Target, strings.Join(parts, ", "))
	case *ir.EnumConstruct:
		variant := v.Enum.Variants[v.Variant]
		if len(v.Args) == 0 {
			return fmt.Sprintf("((lin_E_%s){ .tag = %d })", v.Enum.Name, variant.Tag)
		}
		parts := make([]string, 0, len(v.Args))
		for i, a := range v.Args {
			parts = append(parts, fmt.Sprintf(".f_%d = %s", i, g.emitExpr(a)))
		}
		return fmt.Sprintf("((lin_E_%s){ .tag = %d, .payload.v_%s = { %s } })",
			v.Enum.Name, variant.Tag, variant.Name, strings.Join(parts, ", "))
	case *ir.EnumTag:
		return fmt.Sprintf("((%s).tag)", g.emitExpr(v.Value))
	case *ir.EnumField:
		variant := v.Enum.Variants[v.Variant]
		return fmt.Sprintf("((%s).payload.v_%s.f_%d)", g.emitExpr(v.Value), variant.Name, v.Index)
	case *ir.DynBox:
		return fmt.Sprintf("lin_box_%s_%s(%s)", v.Impl.Trait.Name, typeKey(v.Impl.Target), g.emitExpr(v.Value))
	case *ir.DynCall:
		recv := g.emitExpr(v.Receiver)
		parts := []string{"(" + recv + ").data"}
		for i, a := range v.Args {
			as := g.emitExpr(a)
			if i < len(v.VarFlags) && v.VarFlags[i] {
				as = "&(" + as + ")"
			}
			parts = append(parts, as)
		}
		return fmt.Sprintf("(%s).vtable->m_%s(%s)", recv, v.Method, strings.Join(parts, ", "))
	case *ir.ClosureMake:
		ftName := "lin_F_" + sem.TypeKey(v.T)
		if v.Decl.EnvName == "" {
			return fmt.Sprintf("((%s){ .env = NULL, .fn = %s })", ftName, v.Decl.FnName)
		}
		parts := make([]string, len(v.CaptureExprs))
		for i, ce := range v.CaptureExprs {
			parts[i] = fmt.Sprintf(".f_%s = %s", v.Decl.Captures[i].Name, g.emitExpr(ce))
		}
		return fmt.Sprintf("((%s){ .env = (void *)lin_alloc_%s((%s){ %s }), .fn = %s })",
			ftName, v.Decl.EnvName, v.Decl.EnvName, strings.Join(parts, ", "), v.Decl.FnName)
	case *ir.ClosureCall:
		callee := g.emitExpr(v.Callee)
		parts := []string{"(" + callee + ").env"}
		for _, a := range v.Args {
			parts = append(parts, g.emitExpr(a))
		}
		return fmt.Sprintf("(%s).fn(%s)", callee, strings.Join(parts, ", "))
	case *ir.ListLit:
		k := sem.TypeKey(v.T.Elem)
		ct := cType(v.T.Elem)
		if len(v.Elements) == 0 {
			return fmt.Sprintf("lin_list_new_%s(4)", k)
		}
		parts := make([]string, len(v.Elements))
		for i, el := range v.Elements {
			parts[i] = g.emitExpr(el)
		}
		return fmt.Sprintf("lin_list_from_%s((%s[]){ %s }, %d)", k, ct, strings.Join(parts, ", "), len(v.Elements))
	case *ir.Index:
		k := sem.TypeKey(v.T)
		if _, isList := v.Base.Type().(*sem.ListType); isList {
			return fmt.Sprintf("(*lin_list_at_%s(%s, %s))", k, g.emitExpr(v.Base), g.emitExpr(v.Index))
		}
		return fmt.Sprintf("(*lin_slice_at_%s(%s, %s))", k, g.emitExpr(v.Base), g.emitExpr(v.Index))
	case *ir.Slice:
		baseStr := g.emitExpr(v.Base)
		startStr := "0"
		if v.Start != nil {
			startStr = g.emitExpr(v.Start)
		}
		var endStr string
		if v.End != nil {
			endStr = g.emitExpr(v.End)
			if v.Inclusive {
				endStr = "((" + endStr + ") + 1)"
			}
		} else {
			if _, isList := v.Base.Type().(*sem.ListType); isList {
				endStr = "lin_list_len(" + baseStr + ")"
			} else {
				endStr = "(" + baseStr + ").len"
			}
		}
		if _, isList := v.Base.Type().(*sem.ListType); isList {
			return fmt.Sprintf("lin_list_slice(%s, %s, %s)", baseStr, startStr, endStr)
		}
		return fmt.Sprintf("lin_slice_sub(%s, %s, %s, sizeof(%s))", baseStr, startStr, endStr, cType(v.T.Elem))
	case *ir.RuntimeCall:
		return g.emitRuntimeCall(v)
	case *ir.BuiltinCall:
		switch v.Name {
		case "Assert":
			msgExpr := `lin_str_lit("assertion failed", 16)`
			if v.Arg2 != nil {
				msgExpr = g.emitExpr(v.Arg2)
			}
			return fmt.Sprintf("lin_assert(%s, %s)", g.emitExpr(v.Arg), msgExpr)
		case "Fail":
			return fmt.Sprintf("lin_test_fail(%s)", g.emitExpr(v.Arg))
		case "AssertEq", "AssertNe":
			fnPrefix := "lin_assert_eq_"
			if v.Name == "AssertNe" {
				fnPrefix = "lin_assert_ne_"
			}
			aStr := g.emitExpr(v.Arg)
			bStr := g.emitExpr(v.Arg2)
			if bt, ok := v.Arg.Type().(*sem.BasicType); ok {
				switch bt.Kind {
				case sem.BasicI8, sem.BasicI16, sem.BasicI32, sem.BasicI64,
					sem.BasicU8, sem.BasicU16, sem.BasicU32, sem.BasicU64:
					return fmt.Sprintf("%si64((int64_t)(%s), (int64_t)(%s))", fnPrefix, aStr, bStr)
				case sem.BasicF32, sem.BasicF64:
					return fmt.Sprintf("%sf64((double)(%s), (double)(%s))", fnPrefix, aStr, bStr)
				case sem.BasicBool:
					return fmt.Sprintf("%sbool(%s, %s)", fnPrefix, aStr, bStr)
				case sem.BasicString:
					return fmt.Sprintf("%sstr(%s, %s)", fnPrefix, aStr, bStr)
				}
			}
			return "(void)0"
		case "TestRun":
			nameLit := v.Arg.(*ir.StringLit).Value
			fnLit := v.Arg2.(*ir.StringLit).Value
			return fmt.Sprintf("lin_test_run(%s, %s)", strconv.Quote(nameLit), fnLit)
		case "TestSummary":
			return "lin_test_summary()"
		}
		nl := "false"
		if v.Name == "Println" {
			nl = "true"
		}
		as := g.emitExpr(v.Arg)
		switch t := v.Arg.Type().(type) {
		case *sem.BasicType:
			switch t.Kind {
			case sem.BasicI8, sem.BasicI16, sem.BasicI32, sem.BasicI64:
				return fmt.Sprintf("lin_print_i64((int64_t)(%s), %s)", as, nl)
			case sem.BasicU8, sem.BasicU16, sem.BasicU32, sem.BasicU64:
				return fmt.Sprintf("lin_print_u64((uint64_t)(%s), %s)", as, nl)
			case sem.BasicF32, sem.BasicF64:
				return fmt.Sprintf("lin_print_f64((double)(%s), %s)", as, nl)
			case sem.BasicBool:
				return fmt.Sprintf("lin_print_bool(%s, %s)", as, nl)
			case sem.BasicChar:
				return fmt.Sprintf("lin_print_char(%s, %s)", as, nl)
			case sem.BasicString:
				return fmt.Sprintf("lin_print_str(%s, %s)", as, nl)
			}
		}
		return "(void)0"
	default:
		return "0"
	}
}

func emitEqExpr(t sem.Type, a, b string) string {
	switch v := t.(type) {
	case *sem.BasicType:
		if v.Kind == sem.BasicString {
			return fmt.Sprintf("lin_str_eq(%s, %s)", a, b)
		}
		return fmt.Sprintf("((%s) == (%s))", a, b)
	case *sem.StructType:
		return fmt.Sprintf("lin_eq_%s(%s, %s)", v.Name, a, b)
	case *sem.EnumType:
		return fmt.Sprintf("lin_eq_E_%s(%s, %s)", v.Name, a, b)
	default:
		return fmt.Sprintf("((%s) == (%s))", a, b)
	}
}

func (g *emitter) emitMain() {
	var mainFn *ir.Func
	for _, fn := range g.prog.Funcs {
		if fn.Name == "Main" || fn.Name == "main" {
			mainFn = fn
			break
		}
	}
	if mainFn == nil {
		return
	}
	g.line("int main(int argc, char **argv) {")
	g.indent++
	g.line("lin_set_args(argc, argv);")
	if sem.IsInteger(mainFn.Return) {
		g.linef("int _code = (int)%s();", mainFn.MangledName)
		g.line("lin_gc_shutdown();")
		g.line("return _code;")
	} else {
		g.linef("%s();", mainFn.MangledName)
		g.line("lin_gc_shutdown();")
		g.line("return 0;")
	}
	g.indent--
	g.line("}")
}

func cType(t sem.Type) string {
	switch v := t.(type) {
	case *sem.BasicType:
		switch v.Kind {
		case sem.BasicUnit:
			return "void"
		case sem.BasicBool:
			return "bool"
		case sem.BasicI8:
			return "int8_t"
		case sem.BasicI16:
			return "int16_t"
		case sem.BasicI32:
			return "int32_t"
		case sem.BasicI64:
			return "int64_t"
		case sem.BasicU8:
			return "uint8_t"
		case sem.BasicU16:
			return "uint16_t"
		case sem.BasicU32:
			return "uint32_t"
		case sem.BasicU64:
			return "uint64_t"
		case sem.BasicF32:
			return "float"
		case sem.BasicF64:
			return "double"
		case sem.BasicChar:
			return "uint32_t"
		case sem.BasicString:
			return "LinString"
		case sem.BasicStringBuilder:
			return "LinStringBuilder *"
		case sem.BasicTask:
			return "LinTask *"
		}
	case *sem.PointerType:
		return cType(v.Elem) + " *"
	case *sem.ListType:
		return "LinList *"
	case *sem.SliceType:
		return "LinSlice"
	case *sem.MapType:
		return "LinMap *"
	case *sem.SetType:
		return "LinMap *"
	case *sem.ChannelType:
		return "LinChannel *"
	case *sem.MutexType:
		return "LinMutex *"
	case *sem.StructType:
		return "lin_T_" + v.Name
	case *sem.EnumType:
		return "lin_E_" + v.Name
	case *sem.DynType:
		return "lin_D_" + v.Trait.Name
	case *sem.FuncType:
		return "lin_F_" + sem.TypeKey(v)
	}
	return "int64_t"
}

func typeKey(t sem.Type) string {
	switch v := t.(type) {
	case *sem.BasicType:
		return v.Name
	case *sem.PointerType:
		return "P_" + typeKey(v.Elem)
	case *sem.StructType:
		return "S_" + v.Name
	case *sem.EnumType:
		return "E_" + v.Name
	case *sem.DynType:
		return "D_" + v.Trait.Name
	default:
		return "Unknown"
	}
}

func (g *emitter) line(s string) {
	if s == "" {
		g.b.WriteByte('\n')
		return
	}
	for range g.indent {
		g.b.WriteString("    ")
	}
	g.b.WriteString(s)
	g.b.WriteByte('\n')
}

func (g *emitter) linef(format string, args ...any) {
	g.line(fmt.Sprintf(format, args...))
}

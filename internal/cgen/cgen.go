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
	}
	g.collectAllocTypes()
	return g.emitProgram()
}

type emitter struct {
	prog       *ir.Program
	b          strings.Builder
	indent     int
	allocTypes map[string]sem.Type
	curFunc    *ir.Func
	defers     []deferEntry
	deferSeq   int
	rootSeq    int
}

type deferEntry struct {
	flag string
	expr ir.Expr
}

func (g *emitter) collectAllocTypes() {
	for _, fn := range g.prog.Funcs {
		g.scanStmts(fn.Body)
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
	}
}

func (g *emitter) emitProgram() string {
	g.line("#include \"lin_runtime.h\"")
	g.line("")

	// 1. Forward-declare all structs.
	for _, st := range g.prog.Structs {
		g.linef("typedef struct lin_T_%s lin_T_%s;", st.Name, st.Name)
	}
	if len(g.prog.Structs) > 0 {
		g.line("")
	}

	// 2. Define structs.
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

	// 3. Emit GC type descriptors & typed allocation helpers.
	g.emitTypeDescsAndAllocators()

	// 4. Emit structural equality helpers for structs.
	for _, st := range g.prog.Structs {
		g.emitStructEq(st)
	}

	// 5. Emit constants.
	for _, cd := range g.prog.Consts {
		g.linef("static const %s lin_c_%s = %s;", cType(cd.Type), cd.Name, g.emitExpr(cd.Value))
	}
	if len(g.prog.Consts) > 0 {
		g.line("")
	}

	// 6. Forward-declare all functions.
	for _, fn := range g.prog.Funcs {
		g.linef("static %s;", g.funcHeader(fn))
	}
	if len(g.prog.Funcs) > 0 {
		g.line("")
	}

	// 7. Emit function bodies.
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
		offsets := collectPointerOffsets(t, "")
		if len(offsets) > 0 {
			g.linef("static const size_t lin_ptrs_%s[] = {", k)
			g.indent++
			for _, off := range offsets {
				g.linef("offsetof(%s, %s),", ct, off)
			}
			g.indent--
			g.line("};")
			g.linef("static const LinTypeDesc lin_desc_%s = { %q, sizeof(%s), %d, lin_ptrs_%s };", k, t.String(), ct, len(offsets), k)
		} else {
			g.linef("static const LinTypeDesc lin_desc_%s = { %q, sizeof(%s), 0, NULL };", k, t.String(), ct)
		}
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

	// Register pointer parameters as GC roots.
	for _, p := range fn.Params {
		if _, isPtr := p.Type.(*sem.PointerType); isPtr && !p.IsVar {
			g.emitRootPush("v_" + p.Name)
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
			if _, isPtr := st.Type.(*sem.PointerType); isPtr {
				g.emitRootPush("v_" + st.Name)
			}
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
			g.line("break;")
		case *ir.ContinueStmt:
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
			g.line("LinGcRootFrame *_lin_blk_frame = lin_gc_top_frame;")
			g.emitStmts(st.Body, deferFlags)
			g.line("lin_gc_top_frame = _lin_blk_frame;")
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
			g.line("LinGcRootFrame *_lin_blk_frame = lin_gc_top_frame;")
			g.emitStmts(st.Body, deferFlags)
			g.line("lin_gc_top_frame = _lin_blk_frame;")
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
	case *ir.BuiltinCall:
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
	g.line("int main(void) {")
	g.indent++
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
		}
	case *sem.PointerType:
		return cType(v.Elem) + " *"
	case *sem.StructType:
		return "lin_T_" + v.Name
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

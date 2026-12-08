package linfmt

import (
	"fmt"
	"strconv"
	"strings"

	"lin/internal/ast"
	"lin/internal/diag"
	"lin/internal/parser"
	"lin/internal/source"
)

// Format parses and formats a Lin source file using canonical style (tabs, LF).
func Format(file *source.File) (string, diag.List) {
	parsed, diags := parser.ParseFile(file)
	if diags.HasErrors() {
		return "", diags
	}
	f := &formatter{}
	f.formatFile(parsed)
	return f.b.String(), nil
}

type formatter struct {
	b      strings.Builder
	indent int
}

func (f *formatter) writeIndent() {
	for range f.indent {
		f.b.WriteByte('\t')
	}
}

func (f *formatter) line(s string) {
	if s == "" {
		f.b.WriteByte('\n')
		return
	}
	f.writeIndent()
	f.b.WriteString(s)
	f.b.WriteByte('\n')
}

func (f *formatter) formatFile(file *ast.File) {
	if file.Package != "" {
		f.line("package " + file.Package)
		if len(file.Decls) > 0 {
			f.line("")
		}
	}
	for i, d := range file.Decls {
		if i > 0 {
			f.line("")
		}
		f.formatDecl(d)
	}
}

func (f *formatter) formatAttrs(attrs []*ast.Attribute) {
	for _, a := range attrs {
		if len(a.Args) == 0 {
			f.line("@" + a.Name)
		} else {
			parts := make([]string, len(a.Args))
			for i, arg := range a.Args {
				parts[i] = f.exprStr(arg)
			}
			f.line(fmt.Sprintf("@%s(%s)", a.Name, strings.Join(parts, ", ")))
		}
	}
}

func (f *formatter) formatDecl(d ast.Decl) {
	switch decl := d.(type) {
	case *ast.ImportDecl:
		s := "import " + strings.Join(decl.Path, ".")
		if decl.Alias != "" {
			s += " as " + decl.Alias
		}
		f.line(s)
	case *ast.ConstDecl:
		f.formatAttrs(decl.Attrs)
		prefix := ""
		if decl.Pub {
			prefix = "pub "
		}
		typ := ""
		if decl.Type != nil {
			typ = ": " + f.typeStr(decl.Type)
		}
		f.line(fmt.Sprintf("%sconst %s%s = %s", prefix, decl.Name, typ, f.exprStr(decl.Value)))
	case *ast.StructDecl:
		f.formatAttrs(decl.Attrs)
		prefix := ""
		if decl.Pub {
			prefix = "pub "
		}
		f.line(fmt.Sprintf("%sstruct %s%s%s {", prefix, decl.Name, f.typeParamsStr(decl.TypeParams), f.whereStr(decl.Where)))
		f.indent++
		for _, field := range decl.Fields {
			f.formatAttrs(field.Attrs)
			fp := ""
			if field.Pub {
				fp = "pub "
			}
			f.line(fmt.Sprintf("%s%s: %s,", fp, field.Name, f.typeStr(field.Type)))
		}
		f.indent--
		f.line("}")
	case *ast.EnumDecl:
		f.formatAttrs(decl.Attrs)
		prefix := ""
		if decl.Pub {
			prefix = "pub "
		}
		f.line(fmt.Sprintf("%senum %s%s%s {", prefix, decl.Name, f.typeParamsStr(decl.TypeParams), f.whereStr(decl.Where)))
		f.indent++
		for _, v := range decl.Variants {
			f.formatAttrs(v.Attrs)
			if len(v.Fields) == 0 {
				f.line(v.Name + ",")
			} else {
				parts := make([]string, len(v.Fields))
				for i, ft := range v.Fields {
					parts[i] = f.typeStr(ft)
				}
				f.line(fmt.Sprintf("%s(%s),", v.Name, strings.Join(parts, ", ")))
			}
		}
		f.indent--
		f.line("}")
	case *ast.TraitDecl:
		f.formatAttrs(decl.Attrs)
		prefix := ""
		if decl.Pub {
			prefix = "pub "
		}
		f.line(fmt.Sprintf("%strait %s%s%s {", prefix, decl.Name, f.typeParamsStr(decl.TypeParams), f.whereStr(decl.Where)))
		f.indent++
		for i, m := range decl.Methods {
			if i > 0 {
				f.line("")
			}
			f.formatFunc(m)
		}
		f.indent--
		f.line("}")
	case *ast.ImplDecl:
		f.formatAttrs(decl.Attrs)
		head := "impl" + f.typeParamsStr(decl.TypeParams) + " "
		if decl.Trait != nil {
			head += f.typeStr(decl.Trait) + " for "
		}
		head += f.typeStr(decl.Target) + f.whereStr(decl.Where) + " {"
		f.line(head)
		f.indent++
		for i, m := range decl.Methods {
			if i > 0 {
				f.line("")
			}
			f.formatFunc(m)
		}
		f.indent--
		f.line("}")
	case *ast.FuncDecl:
		f.formatFunc(decl)
	}
}

func (f *formatter) formatFunc(fn *ast.FuncDecl) {
	f.formatAttrs(fn.Attrs)
	prefix := ""
	if fn.Pub {
		prefix = "pub "
	}
	ret := ""
	if fn.ReturnType != nil {
		ret = " -> " + f.typeStr(fn.ReturnType)
	}
	header := fmt.Sprintf("%sfunc %s%s(%s)%s%s",
		prefix, fn.Name, f.typeParamsStr(fn.TypeParams), f.paramsStr(fn.Params), ret, f.whereStr(fn.Where))
	if fn.Body == nil {
		f.line(header)
		return
	}
	f.line(header + " {")
	f.indent++
	f.formatBlockInner(fn.Body)
	f.indent--
	f.line("}")
}

func (f *formatter) formatBlockInner(b *ast.BlockExpr) {
	for _, s := range b.Stmts {
		f.formatStmt(s)
	}
	if b.Tail != nil {
		f.line(f.exprStr(b.Tail))
	}
}

func (f *formatter) formatStmt(s ast.Stmt) {
	switch st := s.(type) {
	case *ast.BindingStmt:
		kw := "let"
		if st.IsVar {
			kw = "var"
		}
		typ := ""
		if st.Type != nil {
			typ = ": " + f.typeStr(st.Type)
		}
		f.line(fmt.Sprintf("%s %s%s = %s", kw, st.Name, typ, f.exprStr(st.Value)))
	case *ast.AssignStmt:
		f.line(fmt.Sprintf("%s %s %s", f.exprStr(st.Left), st.Op, f.exprStr(st.Right)))
	case *ast.ReturnStmt:
		if st.Value == nil {
			f.line("return")
		} else {
			f.line("return " + f.exprStr(st.Value))
		}
	case *ast.BreakStmt:
		if st.Value == nil {
			f.line("break")
		} else {
			f.line("break " + f.exprStr(st.Value))
		}
	case *ast.ContinueStmt:
		f.line("continue")
	case *ast.DeferStmt:
		f.line("defer " + f.exprStr(st.Expr))
	case *ast.ExprStmt:
		if ife, ok := st.Expr.(*ast.IfExpr); ok {
			f.formatIfStmt(ife)
			return
		}
		if fe, ok := st.Expr.(*ast.ForExpr); ok {
			f.formatForStmt(fe)
			return
		}
		f.line(f.exprStr(st.Expr))
	}
}

func (f *formatter) formatIfStmt(e *ast.IfExpr) {
	f.line("if " + f.exprStr(e.Cond) + " {")
	f.indent++
	f.formatBlockInner(e.Then)
	f.indent--
	if e.Else == nil {
		f.line("}")
		return
	}
	switch el := e.Else.(type) {
	case *ast.BlockExpr:
		f.line("} else {")
		f.indent++
		f.formatBlockInner(el)
		f.indent--
		f.line("}")
	case *ast.IfExpr:
		f.writeIndent()
		f.b.WriteString("} else ")
		f.formatIfTail(el)
	}
}

func (f *formatter) formatIfTail(e *ast.IfExpr) {
	f.b.WriteString("if " + f.exprStr(e.Cond) + " {\n")
	f.indent++
	f.formatBlockInner(e.Then)
	f.indent--
	if e.Else == nil {
		f.line("}")
		return
	}
	if blk, ok := e.Else.(*ast.BlockExpr); ok {
		f.line("} else {")
		f.indent++
		f.formatBlockInner(blk)
		f.indent--
		f.line("}")
	} else if nested, ok := e.Else.(*ast.IfExpr); ok {
		f.writeIndent()
		f.b.WriteString("} else ")
		f.formatIfTail(nested)
	}
}

func (f *formatter) formatForStmt(e *ast.ForExpr) {
	head := "for {"
	if e.Iter != nil {
		head = fmt.Sprintf("for %s in %s {", e.VarName, f.exprStr(e.Iter))
	} else if e.Cond != nil {
		head = fmt.Sprintf("for %s {", f.exprStr(e.Cond))
	}
	f.line(head)
	f.indent++
	f.formatBlockInner(e.Body)
	f.indent--
	f.line("}")
}

func (f *formatter) typeParamsStr(params []ast.TypeParam) string {
	if len(params) == 0 {
		return ""
	}
	parts := make([]string, len(params))
	for i, p := range params {
		if len(p.Constraints) == 0 {
			parts[i] = p.Name
		} else {
			cs := make([]string, len(p.Constraints))
			for j, c := range p.Constraints {
				cs[j] = f.typeStr(c)
			}
			parts[i] = fmt.Sprintf("%s: %s", p.Name, strings.Join(cs, " + "))
		}
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func (f *formatter) whereStr(preds []ast.WherePredicate) string {
	if len(preds) == 0 {
		return ""
	}
	parts := make([]string, len(preds))
	for i, p := range preds {
		cs := make([]string, len(p.Constraints))
		for j, c := range p.Constraints {
			cs[j] = f.typeStr(c)
		}
		parts[i] = fmt.Sprintf("%s: %s", f.typeStr(p.Type), strings.Join(cs, " + "))
	}
	return " where " + strings.Join(parts, ", ")
}

func (f *formatter) paramsStr(params []ast.Param) string {
	parts := make([]string, len(params))
	for i, p := range params {
		prefix := ""
		if p.IsVar {
			prefix = "var "
		}
		if p.IsSelf {
			parts[i] = prefix + "self"
		} else if p.Type != nil {
			parts[i] = fmt.Sprintf("%s%s: %s", prefix, p.Name, f.typeStr(p.Type))
		} else {
			parts[i] = prefix + p.Name
		}
	}
	return strings.Join(parts, ", ")
}

func (f *formatter) typeStr(t ast.TypeExpr) string {
	switch v := t.(type) {
	case *ast.NamedType:
		s := strings.Join(v.Path, ".")
		if len(v.TypeArgs) > 0 {
			args := make([]string, len(v.TypeArgs))
			for i, a := range v.TypeArgs {
				args[i] = f.typeStr(a)
			}
			s += "[" + strings.Join(args, ", ") + "]"
		}
		return s
	case *ast.PointerType:
		return "*" + f.typeStr(v.Elem)
	case *ast.OptionalType:
		return f.typeStr(v.Elem) + "?"
	case *ast.DynType:
		return "dyn " + f.typeStr(v.Trait)
	case *ast.FuncType:
		ps := make([]string, len(v.Params))
		for i, p := range v.Params {
			ps[i] = f.typeStr(p)
		}
		return fmt.Sprintf("(%s) -> %s", strings.Join(ps, ", "), f.typeStr(v.ReturnType))
	default:
		return ""
	}
}

func (f *formatter) exprStr(e ast.Expr) string {
	if e == nil {
		return ""
	}
	switch v := e.(type) {
	case *ast.IdentExpr:
		return v.Name
	case *ast.IntLitExpr:
		return v.Value + v.Suffix
	case *ast.FloatLitExpr:
		return v.Value + v.Suffix
	case *ast.StringLitExpr:
		return strconv.Quote(v.Value)
	case *ast.CharLitExpr:
		return strconv.QuoteRune([]rune(v.Value)[0])
	case *ast.BoolLitExpr:
		if v.Value {
			return "true"
		}
		return "false"
	case *ast.UnaryExpr:
		return v.Op + f.exprStr(v.Operand)
	case *ast.BinaryExpr:
		return fmt.Sprintf("%s %s %s", f.exprStr(v.Left), v.Op, f.exprStr(v.Right))
	case *ast.CastExpr:
		return fmt.Sprintf("%s as %s", f.exprStr(v.Expr), f.typeStr(v.Type))
	case *ast.TryExpr:
		return f.exprStr(v.Expr) + "?"
	case *ast.FieldExpr:
		return fmt.Sprintf("%s.%s", f.exprStr(v.Base), v.Field)
	case *ast.IndexExpr:
		return fmt.Sprintf("%s[%s]", f.exprStr(v.Base), f.exprStr(v.Index))
	case *ast.SliceExpr:
		op := ".."
		if v.Inclusive {
			op = "..="
		}
		return fmt.Sprintf("%s[%s%s%s]", f.exprStr(v.Base), f.exprStr(v.Start), op, f.exprStr(v.End))
	case *ast.CallExpr:
		ta := ""
		if len(v.TypeArgs) > 0 {
			parts := make([]string, len(v.TypeArgs))
			for i, t := range v.TypeArgs {
				parts[i] = f.typeStr(t)
			}
			ta = "[" + strings.Join(parts, ", ") + "]"
		}
		args := make([]string, len(v.Args))
		for i, a := range v.Args {
			args[i] = f.exprStr(a)
		}
		return fmt.Sprintf("%s%s(%s)", f.exprStr(v.Callee), ta, strings.Join(args, ", "))
	case *ast.StructLitExpr:
		parts := make([]string, len(v.Fields))
		for i, fi := range v.Fields {
			parts[i] = fmt.Sprintf("%s: %s", fi.Name, f.exprStr(fi.Value))
		}
		if v.Type == nil {
			return fmt.Sprintf("struct { %s }", strings.Join(parts, ", "))
		}
		return fmt.Sprintf("%s{ %s }", f.typeStr(v.Type), strings.Join(parts, ", "))
	case *ast.ListLitExpr:
		parts := make([]string, len(v.Elements))
		for i, el := range v.Elements {
			parts[i] = f.exprStr(el)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *ast.LambdaExpr:
		head := ""
		if len(v.Params) == 1 && v.Params[0].Type == nil && !v.Params[0].IsVar {
			head = v.Params[0].Name
		} else if len(v.Params) > 0 {
			head = "(" + f.paramsStr(v.Params) + ")"
		}
		if head != "" {
			return fmt.Sprintf("%s => %s", head, f.exprStr(v.Body))
		}
		return "=> " + f.exprStr(v.Body)
	case *ast.IfExpr:
		s := fmt.Sprintf("if %s { %s }", f.exprStr(v.Cond), f.exprStr(v.Then.Tail))
		if blk, ok := v.Else.(*ast.BlockExpr); ok {
			s += fmt.Sprintf(" else { %s }", f.exprStr(blk.Tail))
		}
		return s
	case *ast.MatchExpr:
		arms := make([]string, len(v.Arms))
		for i, a := range v.Arms {
			arms[i] = fmt.Sprintf("%s => %s", f.patStr(a.Pattern), f.exprStr(a.Body))
		}
		return fmt.Sprintf("match %s { %s }", f.exprStr(v.Value), strings.Join(arms, ", "))
	case *ast.BlockExpr:
		if len(v.Stmts) == 0 && v.Tail != nil {
			return "{ " + f.exprStr(v.Tail) + " }"
		}
		return "{ ... }"
	default:
		return ""
	}
}

func (f *formatter) patStr(p ast.Pattern) string {
	switch v := p.(type) {
	case *ast.WildcardPattern:
		return "_"
	case *ast.IdentPattern:
		return v.Name
	case *ast.LiteralPattern:
		return f.exprStr(v.Expr)
	case *ast.VariantPattern:
		s := strings.Join(v.Path, ".")
		if len(v.Args) > 0 {
			args := make([]string, len(v.Args))
			for i, a := range v.Args {
				args[i] = f.patStr(a)
			}
			s += "(" + strings.Join(args, ", ") + ")"
		}
		return s
	default:
		return "_"
	}
}

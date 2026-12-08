package parser

import (
	"lin/internal/ast"
	"lin/internal/diag"
	"lin/internal/lexer"
	"lin/internal/source"
	"lin/internal/token"
)

// ParseFile lexes and parses a single Lin source file.
func ParseFile(file *source.File) (*ast.File, diag.List) {
	toks, diags := lexer.Lex(file)
	p := &parser{
		toks:  toks,
		diags: diags,
	}
	parsed := p.parseFile()
	return parsed, p.diags
}

type parser struct {
	toks                  []token.Token
	pos                   int
	diags                 diag.List
	suppressStructLiteral bool
}

func (p *parser) parseFile() *ast.File {
	file := &ast.File{}
	p.skipSeps()
	if p.pos < len(p.toks) {
		file.S = p.peek().Span
	}

	if p.peekIsKeyword("package") {
		p.next()
		name := p.expectIdent("期望包名")
		file.Package = name.Text
		p.skipSeps()
	}

	for !p.atEOF() {
		decl := p.parseDecl()
		if decl != nil {
			file.Decls = append(file.Decls, decl)
			file.S = file.S.Merge(decl.Span())
		} else {
			p.syncDecl()
		}
		p.skipSeps()
	}
	return file
}

func (p *parser) parseDecl() ast.Decl {
	attrs := p.parseAttributes()
	pub := false
	start := p.peek().Span
	if len(attrs) > 0 {
		start = attrs[0].Span()
	}

	if p.peekIsKeyword("pub") {
		p.next()
		pub = true
	}

	switch {
	case p.peekIsKeyword("import"):
		if len(attrs) > 0 || pub {
			p.errorAt(p.peek(), "PARSE001", "import 声明不能带有注解或 pub")
		}
		return p.parseImportDecl()
	case p.peekIsKeyword("const"):
		return p.parseConstDecl(attrs, pub, start)
	case p.peekIsKeyword("struct"):
		return p.parseStructDecl(attrs, pub, start)
	case p.peekIsKeyword("enum"):
		return p.parseEnumDecl(attrs, pub, start)
	case p.peekIsKeyword("trait"):
		return p.parseTraitDecl(attrs, pub, start)
	case p.peekIsKeyword("impl"):
		if pub {
			p.errorAt(p.peek(), "PARSE001", "impl 块不能声明为 pub")
		}
		return p.parseImplDecl(attrs, start)
	case p.peekIsKeyword("func"):
		return p.parseFuncDecl(attrs, pub, start, true)
	default:
		p.errorAt(p.peek(), "PARSE002", "期望顶层声明，实际为 %s", p.peek().String())
		return nil
	}
}

func (p *parser) parseAttributes() []*ast.Attribute {
	var attrs []*ast.Attribute
	for p.peekIsPunct("@") {
		at := p.next()
		name := p.expectIdent("期望注解名称")
		end := name.Span
		var args []ast.Expr
		if p.peekIsPunct("(") {
			p.next()
			for !p.peekIsPunct(")") && !p.atEOF() {
				p.skipSeps()
				if p.peekIsPunct(")") {
					break
				}
				arg := p.parseExpr(0)
				if arg != nil {
					args = append(args, arg)
				}
				if !p.matchPunct(",") {
					break
				}
			}
			rp := p.expectPunct(")", "期望 ')' 结束注解参数")
			end = rp.Span
		}
		attrs = append(attrs, &ast.Attribute{
			Name: name.Text,
			Args: args,
			S:    at.Span.Merge(end),
		})
		p.skipSeps()
	}
	return attrs
}

func (p *parser) parseImportDecl() *ast.ImportDecl {
	kw := p.next() // import
	var path []string
	first := p.expectIdent("期望导入路径")
	path = append(path, first.Text)
	end := first.Span
	for p.matchOp(".") {
		seg := p.expectIdent("期望导入路径段")
		path = append(path, seg.Text)
		end = seg.Span
	}
	var alias string
	if p.peekIsIdent("as") {
		p.next()
		al := p.expectIdent("期望导入别名")
		alias = al.Text
		end = al.Span
	}
	return &ast.ImportDecl{Path: path, Alias: alias, S: kw.Span.Merge(end)}
}

func (p *parser) parseConstDecl(attrs []*ast.Attribute, pub bool, start diag.Span) *ast.ConstDecl {
	p.next() // const
	name := p.expectIdent("期望常量名称")
	var typ ast.TypeExpr
	if p.matchPunct(":") {
		typ = p.parseType()
	}
	p.expectOp("=", "const 声明必须包含 '=' 初始化表达式")
	val := p.parseExpr(0)
	end := name.Span
	if val != nil {
		end = val.Span()
	}
	return &ast.ConstDecl{
		Attrs: attrs,
		Pub:   pub,
		Name:  name.Text,
		Type:  typ,
		Value: val,
		S:     start.Merge(end),
	}
}

func (p *parser) parseStructDecl(attrs []*ast.Attribute, pub bool, start diag.Span) *ast.StructDecl {
	p.next() // struct
	name := p.expectIdent("期望 struct 名称")
	typeParams := p.parseTypeParams()
	where := p.parseWhereClause()
	p.expectPunct("{", "期望 '{' 开始 struct 定义")
	fields := p.parseFieldDecls()
	rb := p.expectPunct("}", "期望 '}' 结束 struct 定义")
	return &ast.StructDecl{
		Attrs:      attrs,
		Pub:        pub,
		Name:       name.Text,
		TypeParams: typeParams,
		Where:      where,
		Fields:     fields,
		S:          start.Merge(rb.Span),
	}
}

func (p *parser) parseFieldDecls() []ast.FieldDecl {
	var fields []ast.FieldDecl
	p.skipSeps()
	for !p.peekIsPunct("}") && !p.atEOF() {
		fAttrs := p.parseAttributes()
		fStart := p.peek().Span
		if len(fAttrs) > 0 {
			fStart = fAttrs[0].Span()
		}
		fPub := false
		if p.peekIsKeyword("pub") {
			p.next()
			fPub = true
		}
		fName := p.expectIdent("期望字段名称")
		p.expectPunct(":", "期望 ':' 分隔字段名与类型")
		fType := p.parseType()
		end := fName.Span
		if fType != nil {
			end = fType.Span()
		}
		fields = append(fields, ast.FieldDecl{
			Attrs: fAttrs,
			Pub:   fPub,
			Name:  fName.Text,
			Type:  fType,
			S:     fStart.Merge(end),
		})
		if p.matchPunct(",") {
			p.skipSeps()
		} else {
			p.skipSeps()
		}
	}
	return fields
}

func (p *parser) parseEnumDecl(attrs []*ast.Attribute, pub bool, start diag.Span) *ast.EnumDecl {
	p.next() // enum
	name := p.expectIdent("期望 enum 名称")
	typeParams := p.parseTypeParams()
	where := p.parseWhereClause()
	p.expectPunct("{", "期望 '{' 开始 enum 定义")
	var variants []ast.VariantDecl
	p.skipSeps()
	for !p.peekIsPunct("}") && !p.atEOF() {
		vAttrs := p.parseAttributes()
		vStart := p.peek().Span
		if len(vAttrs) > 0 {
			vStart = vAttrs[0].Span()
		}
		vName := p.expectIdent("期望 enum 变体名称")
		end := vName.Span
		var vFields []ast.TypeExpr
		if p.matchPunct("(") {
			for !p.peekIsPunct(")") && !p.atEOF() {
				p.skipSeps()
				if p.peekIsPunct(")") {
					break
				}
				ft := p.parseType()
				if ft != nil {
					vFields = append(vFields, ft)
				}
				if !p.matchPunct(",") {
					break
				}
			}
			rp := p.expectPunct(")", "期望 ')' 结束 enum 变体载荷")
			end = rp.Span
		}
		variants = append(variants, ast.VariantDecl{
			Attrs:  vAttrs,
			Name:   vName.Text,
			Fields: vFields,
			S:      vStart.Merge(end),
		})
		p.matchPunct(",")
		p.skipSeps()
	}
	rb := p.expectPunct("}", "期望 '}' 结束 enum 定义")
	return &ast.EnumDecl{
		Attrs:      attrs,
		Pub:        pub,
		Name:       name.Text,
		TypeParams: typeParams,
		Where:      where,
		Variants:   variants,
		S:          start.Merge(rb.Span),
	}
}

func (p *parser) parseTraitDecl(attrs []*ast.Attribute, pub bool, start diag.Span) *ast.TraitDecl {
	p.next() // trait
	name := p.expectIdent("期望 trait 名称")
	typeParams := p.parseTypeParams()
	where := p.parseWhereClause()
	p.expectPunct("{", "期望 '{' 开始 trait 定义")
	var methods []*ast.FuncDecl
	p.skipSeps()
	for !p.peekIsPunct("}") && !p.atEOF() {
		mAttrs := p.parseAttributes()
		mStart := p.peek().Span
		if len(mAttrs) > 0 {
			mStart = mAttrs[0].Span()
		}
		mPub := false
		if p.peekIsKeyword("pub") {
			p.next()
			mPub = true
		}
		if p.peekIsKeyword("func") {
			fn := p.parseFuncDecl(mAttrs, mPub, mStart, false)
			if fn != nil {
				methods = append(methods, fn)
			}
		} else {
			p.errorAt(p.peek(), "PARSE003", "trait 块内只允许 func 声明")
			p.next()
		}
		p.skipSeps()
	}
	rb := p.expectPunct("}", "期望 '}' 结束 trait 定义")
	return &ast.TraitDecl{
		Attrs:      attrs,
		Pub:        pub,
		Name:       name.Text,
		TypeParams: typeParams,
		Where:      where,
		Methods:    methods,
		S:          start.Merge(rb.Span),
	}
}

func (p *parser) parseImplDecl(attrs []*ast.Attribute, start diag.Span) *ast.ImplDecl {
	p.next() // impl
	typeParams := p.parseTypeParams()
	first := p.parseType()
	var traitType, targetType ast.TypeExpr
	if p.peekIsKeyword("for") {
		p.next()
		traitType = first
		targetType = p.parseType()
	} else {
		targetType = first
	}
	where := p.parseWhereClause()
	p.expectPunct("{", "期望 '{' 开始 impl 块")
	var methods []*ast.FuncDecl
	p.skipSeps()
	for !p.peekIsPunct("}") && !p.atEOF() {
		mAttrs := p.parseAttributes()
		mStart := p.peek().Span
		if len(mAttrs) > 0 {
			mStart = mAttrs[0].Span()
		}
		mPub := false
		if p.peekIsKeyword("pub") {
			p.next()
			mPub = true
		}
		if p.peekIsKeyword("func") {
			fn := p.parseFuncDecl(mAttrs, mPub, mStart, true)
			if fn != nil {
				methods = append(methods, fn)
			}
		} else {
			p.errorAt(p.peek(), "PARSE004", "impl 块内只允许 func 声明")
			p.next()
		}
		p.skipSeps()
	}
	rb := p.expectPunct("}", "期望 '}' 结束 impl 块")
	return &ast.ImplDecl{
		Attrs:      attrs,
		TypeParams: typeParams,
		Trait:      traitType,
		Target:     targetType,
		Where:      where,
		Methods:    methods,
		S:          start.Merge(rb.Span),
	}
}

func (p *parser) parseFuncDecl(attrs []*ast.Attribute, pub bool, start diag.Span, requireBody bool) *ast.FuncDecl {
	p.next() // func
	name := p.expectIdent("期望函数名称")
	typeParams := p.parseTypeParams()
	params := p.parseParamList(true)
	var retType ast.TypeExpr
	if p.matchOp("->") {
		retType = p.parseType()
	}
	where := p.parseWhereClause()
	end := name.Span
	if retType != nil {
		end = retType.Span()
	}
	var body *ast.BlockExpr
	if p.peekIsPunct("{") {
		body = p.parseBlock()
		if body != nil {
			end = body.Span()
		}
	} else if requireBody {
		p.errorAt(p.peek(), "PARSE005", "函数声明缺少函数体 '{ ... }'")
	}
	return &ast.FuncDecl{
		Attrs:      attrs,
		Pub:        pub,
		Name:       name.Text,
		TypeParams: typeParams,
		Params:     params,
		ReturnType: retType,
		Where:      where,
		Body:       body,
		S:          start.Merge(end),
	}
}

func (p *parser) parseTypeParams() []ast.TypeParam {
	if !p.matchPunct("[") {
		return nil
	}
	var params []ast.TypeParam
	for !p.peekIsPunct("]") && !p.atEOF() {
		p.skipSeps()
		if p.peekIsPunct("]") {
			break
		}
		name := p.expectIdent("期望泛型类型参数名")
		end := name.Span
		var constraints []ast.TypeExpr
		if p.matchPunct(":") {
			for {
				c := p.parseType()
				if c != nil {
					constraints = append(constraints, c)
					end = c.Span()
				}
				if !p.matchOp("+") {
					break
				}
			}
		}
		params = append(params, ast.TypeParam{
			Name:        name.Text,
			Constraints: constraints,
			S:           name.Span.Merge(end),
		})
		if !p.matchPunct(",") {
			break
		}
	}
	p.expectPunct("]", "期望 ']' 结束泛型参数列表")
	return params
}

func (p *parser) parseWhereClause() []ast.WherePredicate {
	if !p.peekIsIdent("where") {
		return nil
	}
	p.next() // where
	var preds []ast.WherePredicate
	for !p.peekIsPunct("{") && !p.peekIsStmtSep() && !p.atEOF() {
		target := p.parseType()
		if target == nil {
			break
		}
		p.expectPunct(":", "where 约束期望 ':'")
		var constraints []ast.TypeExpr
		end := target.Span()
		for {
			c := p.parseType()
			if c != nil {
				constraints = append(constraints, c)
				end = c.Span()
			}
			if !p.matchOp("+") {
				break
			}
		}
		preds = append(preds, ast.WherePredicate{
			Type:        target,
			Constraints: constraints,
			S:           target.Span().Merge(end),
		})
		if !p.matchPunct(",") {
			break
		}
	}
	return preds
}

func (p *parser) parseParamList(requireTypes bool) []ast.Param {
	p.expectPunct("(", "期望 '(' 开始参数列表")
	var params []ast.Param
	for !p.peekIsPunct(")") && !p.atEOF() {
		p.skipSeps()
		if p.peekIsPunct(")") {
			break
		}
		start := p.peek().Span
		isVar := false
		if p.peekIsKeyword("var") {
			p.next()
			isVar = true
		}
		if p.peekIsKeyword("self") {
			tok := p.next()
			params = append(params, ast.Param{
				Name:   "self",
				IsVar:  isVar,
				IsSelf: true,
				S:      start.Merge(tok.Span),
			})
		} else {
			name := p.expectIdent("期望参数名称")
			end := name.Span
			var typ ast.TypeExpr
			if p.matchPunct(":") {
				typ = p.parseType()
				if typ != nil {
					end = typ.Span()
				}
			} else if requireTypes {
				p.errorAt(p.peek(), "PARSE006", "参数 %q 必须声明类型", name.Text)
			}
			params = append(params, ast.Param{
				Name:  name.Text,
				Type:  typ,
				IsVar: isVar,
				S:     start.Merge(end),
			})
		}
		if !p.matchPunct(",") {
			break
		}
	}
	p.expectPunct(")", "期望 ')' 结束参数列表")
	return params
}

// --- Type Expressions ---

func (p *parser) parseType() ast.TypeExpr {
	var base ast.TypeExpr
	switch {
	case p.peekIsOp("*"):
		star := p.next()
		elem := p.parseType()
		end := star.Span
		if elem != nil {
			end = elem.Span()
		}
		base = &ast.PointerType{Elem: elem, S: star.Span.Merge(end)}
	case p.peekIsIdent("dyn"):
		dyn := p.next()
		tr := p.parseType()
		end := dyn.Span
		if tr != nil {
			end = tr.Span()
		}
		base = &ast.DynType{Trait: tr, S: dyn.Span.Merge(end)}
	case p.peekIsKeyword("struct"):
		kw := p.next()
		p.expectPunct("{", "匿名结构类型期望 '{'")
		fields := p.parseFieldDecls()
		rb := p.expectPunct("}", "匿名结构类型期望 '}'")
		base = &ast.AnonStructType{Fields: fields, S: kw.Span.Merge(rb.Span)}
	case p.peekIsPunct("("):
		lp := p.next()
		var params []ast.TypeExpr
		for !p.peekIsPunct(")") && !p.atEOF() {
			t := p.parseType()
			if t != nil {
				params = append(params, t)
			}
			if !p.matchPunct(",") {
				break
			}
		}
		rp := p.expectPunct(")", "函数类型参数列表期望 ')'")
		p.expectOp("->", "函数类型期望 '->'")
		ret := p.parseType()
		end := rp.Span
		if ret != nil {
			end = ret.Span()
		}
		base = &ast.FuncType{Params: params, ReturnType: ret, S: lp.Span.Merge(end)}
	case p.peek().Kind == token.Ident:
		first := p.next()
		path := []string{first.Text}
		end := first.Span
		for p.matchOp(".") {
			seg := p.expectIdent("期望类型路径段")
			path = append(path, seg.Text)
			end = seg.Span
		}
		var typeArgs []ast.TypeExpr
		if p.matchPunct("[") {
			for !p.peekIsPunct("]") && !p.atEOF() {
				arg := p.parseType()
				if arg != nil {
					typeArgs = append(typeArgs, arg)
				}
				if !p.matchPunct(",") {
					break
				}
			}
			rb := p.expectPunct("]", "泛型类型实参期望 ']'")
			end = rb.Span
		}
		base = &ast.NamedType{Path: path, TypeArgs: typeArgs, S: first.Span.Merge(end)}
	default:
		p.errorAt(p.peek(), "PARSE007", "期望类型表达式，实际为 %s", p.peek().String())
		return nil
	}

	// Postfix optional shorthand: T?
	for p.peekIsOp("?") {
		q := p.next()
		base = &ast.OptionalType{Elem: base, S: base.Span().Merge(q.Span)}
	}
	return base
}

// --- Token helpers ---

func (p *parser) peek() token.Token {
	if p.pos >= len(p.toks) {
		return token.Token{Kind: token.EOF}
	}
	return p.toks[p.pos]
}

func (p *parser) peekN(n int) token.Token {
	idx := p.pos + n
	if idx < 0 || idx >= len(p.toks) {
		return token.Token{Kind: token.EOF}
	}
	return p.toks[idx]
}

func (p *parser) next() token.Token {
	tok := p.peek()
	if p.pos < len(p.toks) {
		p.pos++
	}
	return tok
}

func (p *parser) atEOF() bool {
	return p.peek().Kind == token.EOF
}

func (p *parser) skipSeps() {
	for p.peek().Kind == token.StmtSep {
		p.next()
	}
}

func (p *parser) peekIsStmtSep() bool { return p.peek().Kind == token.StmtSep }

func (p *parser) peekIsKeyword(kw string) bool {
	t := p.peek()
	return t.Kind == token.Keyword && t.Text == kw
}

func (p *parser) peekIsIdent(name string) bool {
	t := p.peek()
	return t.Kind == token.Ident && t.Text == name
}

func (p *parser) peekIsPunct(s string) bool {
	t := p.peek()
	return t.Kind == token.Punct && t.Text == s
}

func (p *parser) peekIsOp(s string) bool {
	t := p.peek()
	return t.Kind == token.Operator && t.Text == s
}

func (p *parser) matchPunct(s string) bool {
	if p.peekIsPunct(s) {
		p.next()
		return true
	}
	return false
}

func (p *parser) matchOp(s string) bool {
	if p.peekIsOp(s) {
		p.next()
		return true
	}
	return false
}

func (p *parser) expectIdent(msg string) token.Token {
	if p.peek().Kind == token.Ident {
		return p.next()
	}
	p.errorAt(p.peek(), "PARSE008", "%s，实际为 %s", msg, p.peek().String())
	return token.Token{Kind: token.Ident, Span: p.peek().Span}
}

func (p *parser) expectPunct(s, msg string) token.Token {
	if p.peekIsPunct(s) {
		return p.next()
	}
	p.errorAt(p.peek(), "PARSE009", "%s，实际为 %s", msg, p.peek().String())
	return token.Token{Kind: token.Punct, Text: s, Span: p.peek().Span}
}

func (p *parser) expectOp(s, msg string) token.Token {
	if p.peekIsOp(s) {
		return p.next()
	}
	p.errorAt(p.peek(), "PARSE010", "%s，实际为 %s", msg, p.peek().String())
	return token.Token{Kind: token.Operator, Text: s, Span: p.peek().Span}
}

func (p *parser) errorAt(tok token.Token, code, format string, args ...any) {
	p.diags.Errorf(tok.Span, code, format, args...)
}

func (p *parser) syncDecl() {
	for !p.atEOF() {
		if p.peekIsStmtSep() {
			p.next()
			return
		}
		if p.peek().Kind == token.Keyword {
			switch p.peek().Text {
			case "pub", "func", "struct", "enum", "trait", "impl", "const", "import":
				return
			}
		}
		p.next()
	}
}

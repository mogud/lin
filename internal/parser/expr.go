package parser

import (
	"lin/internal/ast"
	"lin/internal/diag"
	"lin/internal/token"
)

// --- Blocks & Statements ---

func (p *parser) parseBlock() *ast.BlockExpr {
	lb := p.expectPunct("{", "期望 '{'")
	var stmts []ast.Stmt
	var tail ast.Expr

	p.skipSeps()
	for !p.peekIsPunct("}") && !p.atEOF() {
		stmt := p.parseStmt()
		if stmt == nil {
			p.syncStmt()
			p.skipSeps()
			continue
		}
		hadSep := p.peekIsStmtSep()
		p.skipSeps()
		if p.peekIsPunct("}") {
			// Final expression without trailing ';' becomes block's tail value.
			if exprStmt, ok := stmt.(*ast.ExprStmt); ok && (!hadSep || p.prevWasNewline()) {
				tail = exprStmt.Expr
				break
			}
		}
		stmts = append(stmts, stmt)
	}
	rb := p.expectPunct("}", "期望 '}'")
	return &ast.BlockExpr{
		Stmts: stmts,
		Tail:  tail,
		S:     lb.Span.Merge(rb.Span),
	}
}

func (p *parser) prevWasNewline() bool {
	if p.pos > 0 && p.toks[p.pos-1].Kind == token.StmtSep {
		return p.toks[p.pos-1].Text != ";"
	}
	return true
}

func (p *parser) parseStmt() ast.Stmt {
	switch {
	case p.peekIsKeyword("let"), p.peekIsKeyword("var"):
		return p.parseBindingStmt()
	case p.peekIsKeyword("return"):
		kw := p.next()
		var val ast.Expr
		if !p.peekIsStmtSep() && !p.peekIsPunct("}") && !p.atEOF() {
			val = p.parseExpr(0)
		}
		end := kw.Span
		if val != nil {
			end = val.Span()
		}
		return &ast.ReturnStmt{Value: val, S: kw.Span.Merge(end)}
	case p.peekIsKeyword("break"):
		kw := p.next()
		var val ast.Expr
		if !p.peekIsStmtSep() && !p.peekIsPunct("}") && !p.atEOF() {
			val = p.parseExpr(0)
		}
		end := kw.Span
		if val != nil {
			end = val.Span()
		}
		return &ast.BreakStmt{Value: val, S: kw.Span.Merge(end)}
	case p.peekIsKeyword("continue"):
		kw := p.next()
		return &ast.ContinueStmt{S: kw.Span}
	case p.peekIsKeyword("defer"):
		kw := p.next()
		expr := p.parseExpr(0)
		end := kw.Span
		if expr != nil {
			end = expr.Span()
		}
		return &ast.DeferStmt{Expr: expr, S: kw.Span.Merge(end)}
	default:
		expr := p.parseExpr(0)
		if expr == nil {
			return nil
		}
		if isAssignOp(p.peek()) {
			op := p.next()
			rhs := p.parseExpr(0)
			end := op.Span
			if rhs != nil {
				end = rhs.Span()
			}
			return &ast.AssignStmt{Op: op.Text, Left: expr, Right: rhs, S: expr.Span().Merge(end)}
		}
		return &ast.ExprStmt{Expr: expr, S: expr.Span()}
	}
}

func (p *parser) parseBindingStmt() *ast.BindingStmt {
	kw := p.next()
	isVar := kw.Text == "var"
	name := p.expectIdent("期望变量名称")
	var typ ast.TypeExpr
	if p.matchPunct(":") {
		typ = p.parseType()
	}
	p.expectOp("=", "变量声明期望 '='")
	val := p.parseExpr(0)
	end := name.Span
	if val != nil {
		end = val.Span()
	}
	return &ast.BindingStmt{
		IsVar: isVar,
		Name:  name.Text,
		Type:  typ,
		Value: val,
		S:     kw.Span.Merge(end),
	}
}

func (p *parser) syncStmt() {
	for !p.atEOF() {
		if p.peekIsStmtSep() || p.peekIsPunct("}") {
			return
		}
		p.next()
	}
}

// --- Expressions (Pratt Parser) ---

func (p *parser) parseExpr(minPrec int) ast.Expr {
	left := p.parsePrefix()
	if left == nil {
		return nil
	}

	for {
		// Postfix operators
		if p.peekIsOp(".") {
			p.next()
			field := p.expectIdent("期望字段或方法名称")
			left = &ast.FieldExpr{Base: left, Field: field.Text, S: left.Span().Merge(field.Span)}
			continue
		}
		if p.peekIsPunct("(") {
			left = p.parseCallSuffix(left, nil)
			continue
		}
		if p.peekIsPunct("[") {
			left = p.parseBracketSuffix(left)
			continue
		}
		if p.peekIsOp("?") {
			q := p.next()
			left = &ast.TryExpr{Expr: left, S: left.Span().Merge(q.Span)}
			continue
		}
		if p.peekIsIdent("as") && minPrec <= 105 {
			p.next()
			typ := p.parseType()
			end := left.Span()
			if typ != nil {
				end = typ.Span()
			}
			left = &ast.CastExpr{Expr: left, Type: typ, S: left.Span().Merge(end)}
			continue
		}
		// Struct literal: TypeName{ field: expr, ... }
		if !p.suppressStructLiteral && p.peekIsPunct("{") {
			if named := exprAsNamedType(left); named != nil && p.looksLikeStructLiteral() {
				left = p.parseStructLiteral(named, left.Span())
				continue
			}
			// Trailing lambda on callee: items.Map { x => x + 1 }
			if canTakeTrailingLambda(left) {
				lambda := p.parseTrailingLambda()
				if call, ok := left.(*ast.CallExpr); ok {
					call.Args = append(call.Args, lambda)
					call.S = call.S.Merge(lambda.Span())
				} else {
					left = &ast.CallExpr{Callee: left, Args: []ast.Expr{lambda}, S: left.Span().Merge(lambda.Span())}
				}
				continue
			}
		}

		// Infix binary operators
		prec, ok := binaryPrecedence(p.peek())
		if !ok || prec < minPrec {
			break
		}
		op := p.next()
		right := p.parseExpr(prec + 1)
		end := op.Span
		if right != nil {
			end = right.Span()
		}
		left = &ast.BinaryExpr{Op: op.Text, Left: left, Right: right, S: left.Span().Merge(end)}
	}
	return left
}

func (p *parser) parsePrefix() ast.Expr {
	// Lambda forms checked before ordinary expressions:
	//   => expr
	//   with(a, b) => expr
	//   x => expr
	//   x with(a, b) => expr
	//   (params) [with(a, b)] => expr
	if p.peekIsOp("=>") {
		arrow := p.next()
		body := p.parseExpr(0)
		end := arrow.Span
		if body != nil {
			end = body.Span()
		}
		return &ast.LambdaExpr{Body: body, S: arrow.Span.Merge(end)}
	}
	if p.peekIsIdent("with") && p.withCapturesAhead(0) {
		start := p.peek().Span
		captures := p.parseWithCaptures()
		p.expectOp("=>", "lambda 捕获列表后期望 '=>'")
		body := p.parseExpr(0)
		end := start
		if body != nil {
			end = body.Span()
		}
		return &ast.LambdaExpr{Captures: captures, Body: body, S: start.Merge(end)}
	}
	if p.peek().Kind == token.Ident && (p.peekN(1).Kind == token.Operator && p.peekN(1).Text == "=>" ||
		(p.peekN(1).Kind == token.Ident && p.peekN(1).Text == "with" && p.withCapturesAhead(1))) {
		name := p.next()
		param := ast.Param{Name: name.Text, S: name.Span}
		var captures []ast.LambdaCapture
		if p.peekIsIdent("with") {
			captures = p.parseWithCaptures()
		}
		p.expectOp("=>", "lambda 参数后期望 '=>'")
		body := p.parseExpr(0)
		end := name.Span
		if body != nil {
			end = body.Span()
		}
		return &ast.LambdaExpr{Params: []ast.Param{param}, Captures: captures, Body: body, S: name.Span.Merge(end)}
	}
	if p.peekIsPunct("(") && p.parenthesizedLambdaAhead() {
		start := p.peek().Span
		params := p.parseParamList(false)
		var captures []ast.LambdaCapture
		if p.peekIsIdent("with") {
			captures = p.parseWithCaptures()
		}
		p.expectOp("=>", "lambda 参数列表后期望 '=>'")
		body := p.parseExpr(0)
		end := start
		if body != nil {
			end = body.Span()
		}
		return &ast.LambdaExpr{Params: params, Captures: captures, Body: body, S: start.Merge(end)}
	}

	tok := p.peek()
	switch tok.Kind {
	case token.IntLit:
		p.next()
		return &ast.IntLitExpr{Value: tok.Value, Suffix: tok.Suffix, S: tok.Span}
	case token.FloatLit:
		p.next()
		return &ast.FloatLitExpr{Value: tok.Value, Suffix: tok.Suffix, S: tok.Span}
	case token.StringLit:
		p.next()
		return &ast.StringLitExpr{Value: tok.Value, S: tok.Span}
	case token.CharLit:
		p.next()
		return &ast.CharLitExpr{Value: tok.Value, S: tok.Span}
	case token.BoolLit:
		p.next()
		return &ast.BoolLitExpr{Value: tok.Value == "true", S: tok.Span}
	case token.Ident:
		p.next()
		return &ast.IdentExpr{Name: tok.Text, S: tok.Span}
	case token.Keyword:
		switch tok.Text {
		case "self":
			p.next()
			return &ast.IdentExpr{Name: "self", S: tok.Span}
		case "if":
			return p.parseIfExpr()
		case "for":
			return p.parseForExpr()
		case "match":
			return p.parseMatchExpr()
		case "struct":
			kw := p.next()
			return p.parseStructLiteral(nil, kw.Span)
		}
	case token.Punct:
		switch tok.Text {
		case "(":
			p.next()
			inner := p.parseExpr(0)
			p.expectPunct(")", "期望 ')'")
			return inner
		case "[":
			return p.parseListLiteral()
		case "{":
			return p.parseBlock()
		}
	case token.Operator:
		switch tok.Text {
		case "-", "!", "~", "&", "*":
			op := p.next()
			operand := p.parseExpr(100)
			end := op.Span
			if operand != nil {
				end = operand.Span()
			}
			return &ast.UnaryExpr{Op: op.Text, Operand: operand, S: op.Span.Merge(end)}
		}
	}

	p.errorAt(tok, "PARSE011", "期望表达式，实际为 %s", tok.String())
	p.next()
	return nil
}

func (p *parser) parseExprNoStructLit() ast.Expr {
	prev := p.suppressStructLiteral
	p.suppressStructLiteral = true
	expr := p.parseExpr(0)
	p.suppressStructLiteral = prev
	return expr
}

func (p *parser) parseIfExpr() *ast.IfExpr {
	kw := p.next() // if
	cond := p.parseExprNoStructLit()
	thenBlock := p.parseBlock()
	end := kw.Span
	if thenBlock != nil {
		end = thenBlock.Span()
	}
	var elseExpr ast.Expr
	if p.peekIsKeyword("else") {
		p.next()
		if p.peekIsKeyword("if") {
			elseExpr = p.parseIfExpr()
		} else {
			elseExpr = p.parseBlock()
		}
		if elseExpr != nil {
			end = elseExpr.Span()
		}
	}
	return &ast.IfExpr{Cond: cond, Then: thenBlock, Else: elseExpr, S: kw.Span.Merge(end)}
}

func (p *parser) parseForExpr() *ast.ForExpr {
	kw := p.next() // for
	var varName string
	var iter, cond ast.Expr

	if !p.peekIsPunct("{") {
		if p.peek().Kind == token.Ident && p.peekN(1).Kind == token.Keyword && p.peekN(1).Text == "in" {
			varName = p.next().Text
			p.next() // in
			iter = p.parseExprNoStructLit()
		} else {
			cond = p.parseExprNoStructLit()
		}
	}
	body := p.parseBlock()
	end := kw.Span
	if body != nil {
		end = body.Span()
	}
	return &ast.ForExpr{VarName: varName, Iter: iter, Cond: cond, Body: body, S: kw.Span.Merge(end)}
}

func (p *parser) parseMatchExpr() *ast.MatchExpr {
	kw := p.next() // match
	val := p.parseExprNoStructLit()
	p.expectPunct("{", "match 表达式期望 '{'")
	var arms []ast.MatchArm
	p.skipSeps()
	for !p.peekIsPunct("}") && !p.atEOF() {
		pat := p.parsePattern()
		p.expectOp("=>", "match 分支期望 '=>'")
		body := p.parseExpr(0)
		var armSpan diag.Span
		if pat != nil {
			armSpan = pat.Span()
		}
		if body != nil {
			armSpan = armSpan.Merge(body.Span())
		}
		arms = append(arms, ast.MatchArm{Pattern: pat, Body: body, S: armSpan})
		p.matchPunct(",")
		p.skipSeps()
	}
	rb := p.expectPunct("}", "match 表达式期望 '}'")
	return &ast.MatchExpr{Value: val, Arms: arms, S: kw.Span.Merge(rb.Span)}
}

func (p *parser) parsePattern() ast.Pattern {
	tok := p.peek()
	switch tok.Kind {
	case token.IntLit, token.FloatLit, token.StringLit, token.CharLit, token.BoolLit:
		lit := p.parsePrefix()
		return &ast.LiteralPattern{Expr: lit, S: lit.Span()}
	case token.Operator:
		if tok.Text == "-" {
			lit := p.parsePrefix()
			return &ast.LiteralPattern{Expr: lit, S: lit.Span()}
		}
	case token.Ident:
		if tok.Text == "_" {
			p.next()
			return &ast.WildcardPattern{S: tok.Span}
		}
		first := p.next()
		path := []string{first.Text}
		end := first.Span
		for p.matchOp(".") {
			seg := p.expectIdent("期望变体路径段")
			path = append(path, seg.Text)
			end = seg.Span
		}
		if len(path) == 1 && !p.peekIsPunct("(") {
			return &ast.IdentPattern{Name: first.Text, S: first.Span}
		}
		var args []ast.Pattern
		if p.matchPunct("(") {
			for !p.peekIsPunct(")") && !p.atEOF() {
				arg := p.parsePattern()
				if arg != nil {
					args = append(args, arg)
				}
				if !p.matchPunct(",") {
					break
				}
			}
			rp := p.expectPunct(")", "期望 ')' 结束变体模式")
			end = rp.Span
		}
		return &ast.VariantPattern{Path: path, Args: args, S: first.Span.Merge(end)}
	}
	p.errorAt(tok, "PARSE012", "期望模式，实际为 %s", tok.String())
	p.next()
	return nil
}

func (p *parser) parseListLiteral() *ast.ListLitExpr {
	lb := p.next() // [
	var elems []ast.Expr
	for !p.peekIsPunct("]") && !p.atEOF() {
		p.skipSeps()
		if p.peekIsPunct("]") {
			break
		}
		e := p.parseExpr(0)
		if e != nil {
			elems = append(elems, e)
		}
		if !p.matchPunct(",") {
			break
		}
	}
	rb := p.expectPunct("]", "期望 ']' 结束列表字面量")
	return &ast.ListLitExpr{Elements: elems, S: lb.Span.Merge(rb.Span)}
}

func (p *parser) parseStructLiteral(typ ast.TypeExpr, start diag.Span) *ast.StructLitExpr {
	p.expectPunct("{", "期望 '{' 开始结构字面量")
	var fields []ast.FieldInit
	p.skipSeps()
	for !p.peekIsPunct("}") && !p.atEOF() {
		name := p.expectIdent("期望字段名")
		p.expectPunct(":", "结构字面量期望 ':'")
		val := p.parseExpr(0)
		end := name.Span
		if val != nil {
			end = val.Span()
		}
		fields = append(fields, ast.FieldInit{Name: name.Text, Value: val, S: name.Span.Merge(end)})
		p.matchPunct(",")
		p.skipSeps()
	}
	rb := p.expectPunct("}", "期望 '}' 结束结构字面量")
	return &ast.StructLitExpr{Type: typ, Fields: fields, S: start.Merge(rb.Span)}
}

func (p *parser) parseCallSuffix(callee ast.Expr, typeArgs []ast.TypeExpr) *ast.CallExpr {
	p.expectPunct("(", "期望 '('")
	var args []ast.Expr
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
	rp := p.expectPunct(")", "期望 ')' 结束调用参数")
	return &ast.CallExpr{
		Callee:   callee,
		TypeArgs: typeArgs,
		Args:     args,
		S:        callee.Span().Merge(rp.Span),
	}
}

func (p *parser) parseBracketSuffix(base ast.Expr) ast.Expr {
	// If `[T, U](...)` is followed immediately by `(`, parse as explicit generic call.
	if p.genericCallArgsAhead() {
		p.next() // [
		var typeArgs []ast.TypeExpr
		for !p.peekIsPunct("]") && !p.atEOF() {
			t := p.parseType()
			if t != nil {
				typeArgs = append(typeArgs, t)
			}
			if !p.matchPunct(",") {
				break
			}
		}
		p.expectPunct("]", "期望 ']'")
		return p.parseCallSuffix(base, typeArgs)
	}

	p.next() // [
	if p.peekIsOp("..") || p.peekIsOp("..=") {
		op := p.next()
		var endExpr ast.Expr
		if !p.peekIsPunct("]") {
			endExpr = p.parseExpr(0)
		}
		rb := p.expectPunct("]", "期望 ']'")
		return &ast.SliceExpr{Base: base, End: endExpr, Inclusive: op.Text == "..=", S: base.Span().Merge(rb.Span)}
	}
	// Parse start expression above range precedence (45) so `..` / `..=`
	// is always handled here, including open-ended slices like `list[2..]`.
	first := p.parseExpr(46)
	if p.peekIsOp("..") || p.peekIsOp("..=") {
		op := p.next()
		var endExpr ast.Expr
		if !p.peekIsPunct("]") {
			endExpr = p.parseExpr(0)
		}
		rb := p.expectPunct("]", "期望 ']'")
		return &ast.SliceExpr{Base: base, Start: first, End: endExpr, Inclusive: op.Text == "..=", S: base.Span().Merge(rb.Span)}
	}
	rb := p.expectPunct("]", "期望 ']'")
	return &ast.IndexExpr{Base: base, Index: first, S: base.Span().Merge(rb.Span)}
}

// --- Lambda & Trailing Lambda Helpers ---

func (p *parser) parseTrailingLambda() *ast.LambdaExpr {
	lb := p.expectPunct("{", "期望 '{'")
	p.skipSeps()

	var params []ast.Param
	var captures []ast.LambdaCapture

	switch {
	case p.peekIsOp("=>"):
		p.next()
	case p.peekIsIdent("with") && p.withCapturesAhead(0):
		captures = p.parseWithCaptures()
		p.expectOp("=>", "期望 '=>'")
	case p.peek().Kind == token.Ident && (p.peekN(1).Kind == token.Operator && p.peekN(1).Text == "=>" ||
		(p.peekN(1).Kind == token.Ident && p.peekN(1).Text == "with" && p.withCapturesAhead(1))):
		name := p.next()
		params = []ast.Param{{Name: name.Text, S: name.Span}}
		if p.peekIsIdent("with") {
			captures = p.parseWithCaptures()
		}
		p.expectOp("=>", "期望 '=>'")
	case p.peekIsPunct("(") && p.parenthesizedLambdaAhead():
		params = p.parseParamList(false)
		if p.peekIsIdent("with") {
			captures = p.parseWithCaptures()
		}
		p.expectOp("=>", "期望 '=>'")
	}

	var stmts []ast.Stmt
	var tail ast.Expr
	p.skipSeps()
	for !p.peekIsPunct("}") && !p.atEOF() {
		stmt := p.parseStmt()
		if stmt == nil {
			p.syncStmt()
			p.skipSeps()
			continue
		}
		hadSep := p.peekIsStmtSep()
		p.skipSeps()
		if p.peekIsPunct("}") {
			if exprStmt, ok := stmt.(*ast.ExprStmt); ok && (!hadSep || p.prevWasNewline()) {
				tail = exprStmt.Expr
				break
			}
		}
		stmts = append(stmts, stmt)
	}
	rb := p.expectPunct("}", "期望 '}'")
	body := &ast.BlockExpr{Stmts: stmts, Tail: tail, S: lb.Span.Merge(rb.Span)}
	return &ast.LambdaExpr{
		Params:   params,
		Captures: captures,
		Body:     body,
		Trailing: true,
		S:        body.S,
	}
}

func (p *parser) parseWithCaptures() []ast.LambdaCapture {
	p.next() // with
	p.expectPunct("(", "with 捕获列表期望 '('")
	var captures []ast.LambdaCapture
	for !p.peekIsPunct(")") && !p.atEOF() {
		p.skipSeps()
		if p.peekIsPunct(")") {
			break
		}
		name := p.expectIdent("期望捕获变量名")
		end := name.Span
		var val ast.Expr
		if p.matchOp("=") {
			val = p.parseExpr(0)
			if val != nil {
				end = val.Span()
			}
		}
		captures = append(captures, ast.LambdaCapture{
			Name:  name.Text,
			Value: val,
			S:     name.Span.Merge(end),
		})
		if !p.matchPunct(",") {
			break
		}
	}
	if len(captures) == 0 {
		p.errorAt(p.peek(), "PARSE013", "with() 捕获列表不能为空")
	}
	p.expectPunct(")", "with 捕获列表期望 ')'")
	return captures
}

func (p *parser) withCapturesAhead(offset int) bool {
	if p.peekN(offset).Kind != token.Ident || p.peekN(offset).Text != "with" {
		return false
	}
	if p.peekN(offset+1).Kind != token.Punct || p.peekN(offset+1).Text != "(" {
		return false
	}
	end, ok := p.findMatching(offset+1, "(", ")")
	if !ok {
		return false
	}
	next := p.peekN(end + 1)
	return next.Kind == token.Operator && next.Text == "=>"
}

func (p *parser) parenthesizedLambdaAhead() bool {
	end, ok := p.findMatching(0, "(", ")")
	if !ok {
		return false
	}
	next := p.peekN(end + 1)
	if next.Kind == token.Operator && next.Text == "=>" {
		return true
	}
	return p.withCapturesAhead(end + 1)
}

func (p *parser) genericCallArgsAhead() bool {
	end, ok := p.findMatching(0, "[", "]")
	if !ok {
		return false
	}
	next := p.peekN(end + 1)
	return next.Kind == token.Punct && next.Text == "("
}

func (p *parser) findMatching(offset int, open, close string) (int, bool) {
	if p.peekN(offset).Kind != token.Punct || p.peekN(offset).Text != open {
		return 0, false
	}
	depth := 0
	for i := offset; p.pos+i < len(p.toks); i++ {
		t := p.peekN(i)
		if t.Kind == token.EOF {
			return 0, false
		}
		if t.Kind == token.Punct {
			if t.Text == open {
				depth++
			} else if t.Text == close {
				depth--
				if depth == 0 {
					return i, true
				}
			}
		}
	}
	return 0, false
}

func (p *parser) looksLikeStructLiteral() bool {
	// Empty `{}` or `{ ident : ... }`
	i := 1
	for p.peekN(i).Kind == token.StmtSep {
		i++
	}
	t := p.peekN(i)
	if t.Kind == token.Punct && t.Text == "}" {
		return true
	}
	return t.Kind == token.Ident && p.peekN(i+1).Kind == token.Punct && p.peekN(i+1).Text == ":"
}

func exprAsNamedType(e ast.Expr) *ast.NamedType {
	switch v := e.(type) {
	case *ast.IdentExpr:
		return &ast.NamedType{Path: []string{v.Name}, S: v.S}
	case *ast.FieldExpr:
		base := exprAsNamedType(v.Base)
		if base == nil {
			return nil
		}
		return &ast.NamedType{Path: append(base.Path, v.Field), S: v.S}
	default:
		return nil
	}
}

func canTakeTrailingLambda(e ast.Expr) bool {
	switch e.(type) {
	case *ast.IdentExpr, *ast.FieldExpr, *ast.CallExpr:
		return true
	default:
		return false
	}
}

func isAssignOp(t token.Token) bool {
	if t.Kind != token.Operator {
		return false
	}
	switch t.Text {
	case "=", "+=", "-=", "*=", "/=", "%=":
		return true
	default:
		return false
	}
}

func binaryPrecedence(t token.Token) (int, bool) {
	if t.Kind != token.Operator {
		return 0, false
	}
	switch t.Text {
	case "||":
		return 10, true
	case "&&":
		return 20, true
	case "==", "!=":
		return 30, true
	case "<", "<=", ">", ">=":
		return 40, true
	case "..", "..=":
		return 45, true
	case "|":
		return 50, true
	case "^":
		return 60, true
	case "&":
		return 70, true
	case "<<", ">>":
		return 80, true
	case "+", "-":
		return 90, true
	case "*", "/", "%":
		return 100, true
	default:
		return 0, false
	}
}

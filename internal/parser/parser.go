package parser

import (
	"fmt"
	"strconv"

	"lin/internal/diag"
	"lin/internal/pratt"
	"lin/internal/token"
)

type ParserOptions struct {
	ImportedPublicOperators pratt.Table
}

type Parser struct {
	toks []token.Token
	i    int

	opts ParserOptions

	builtins pratt.Table
	localOps pratt.Table
	ops      pratt.Table

	diags diag.Diags
}

func NewParser(tokens []token.Token, opts ParserOptions) *Parser {
	p := &Parser{
		toks:     tokens,
		opts:     opts,
		builtins: pratt.Builtins(),
		localOps: pratt.Table{},
	}
	return p
}

func (p *Parser) Diags() diag.Diags { return p.diags }

func (p *Parser) ParseFile() *File {
	f := &File{}
	p.scanHeader(f)
	p.scanForLateOperator()

	if p.ops == nil {
		ops, err := pratt.MergeOperatorTables(p.builtins, p.opts.ImportedPublicOperators, p.localOps)
		if err != nil {
			p.addErrUnknown(err)
		} else {
			p.ops = ops
		}
	}

	return f
}

func (p *Parser) ParseExpr() Expr {
	if p.ops == nil {
		_, _ = p.ParseFile(), true
		if p.ops == nil {
			p.ops = p.builtins
		}
	}
	return p.parseExpr(0)
}

// ParseProgram parses header + top-level declarations into a minimal AST.
// MVP only requires: `func main(): Int { <expr-stmt>* return <expr> }`.
func (p *Parser) ParseProgram() *Program {
	h := p.ParseFile()
	prog := &Program{Header: *h}

	for {
		t := p.peek()
		if t.Kind == token.EOF {
			return prog
		}
		if t.Kind == token.Punct && t.Text == ";" {
			p.next()
			continue
		}
		if t.Kind == token.StmtSep {
			p.next()
			continue
		}

		if t.Kind == token.Keyword && t.Text == "func" {
			fd := p.parseFuncDecl()
			if fd != nil {
				prog.Funcs = append(prog.Funcs, *fd)
			} else {
				p.syncToSemiOrTopLevel()
			}
			continue
		}

		p.errorAt(t, "TopLevelExpected", "expected top-level declaration (func)")
		p.syncToSemiOrTopLevel()
	}
}

func (p *Parser) parseFuncDecl() *FuncDecl {
	funcTok := p.next() // func
	nameTok := p.next()
	if nameTok.Kind != token.Identifier {
		p.errorAt(nameTok, "FuncNameExpected", "expected function name identifier")
		return nil
	}

	p.expectPunct("(")
	p.expectPunct(")")

	var retType string
	if p.peekIsPunct(":") {
		p.next()
		tyTok := p.next()
		if tyTok.Kind != token.Identifier && tyTok.Kind != token.Keyword {
			p.errorAt(tyTok, "ReturnTypeExpected", "expected return type identifier")
		} else {
			retType = tyTok.Text
		}
	}

	lbrace := p.expectPunct("{")
	body := p.parseBlockContents(lbrace)

	return &FuncDecl{
		Name:       nameTok.Text,
		ReturnType: retType,
		Body:       body,
		S:          mergeSpan(funcTok.Span, body.S),
	}
}

// parseBlockContents parses `{ <stmts> }` after the opening `{` token has been consumed.
func (p *Parser) parseBlockContents(lbrace token.Token) Block {
	var stmts []Stmt
	for {
		p.skipStmtSeparators()
		t := p.peek()
		if t.Kind == token.EOF {
			p.errorAt(t, "BlockUnterminated", "expected '}' to close block")
			break
		}
		if t.Kind == token.Punct && t.Text == "}" {
			break
		}

		if t.Kind == token.Keyword && t.Text == "return" {
			rtok := p.next()
			// Avoid nil-panic and avoid consuming '}' when the return expression is missing.
			if p.isExprStop(p.peek()) {
				p.errorAt(rtok, "ExprExpected", "expected expression after return")
				stmts = append(stmts, &ReturnStmt{
					Value: nil,
					S:     rtok.Span,
				})
				p.skipStmtSeparators()
				continue
			}

			val := p.parseExpr(0)
			if val == nil {
				p.errorAt(rtok, "ExprExpected", "expected expression after return")
				stmts = append(stmts, &ReturnStmt{
					Value: nil,
					S:     rtok.Span,
				})
				p.skipStmtSeparators()
				continue
			}
			stmts = append(stmts, &ReturnStmt{
				Value: val,
				S:     mergeSpan(rtok.Span, val.Span()),
			})
			p.skipStmtSeparators()
			continue
		}

		e := p.parseExpr(0)
		if e == nil {
			p.syncToSemiOrTopLevel()
			continue
		}
		stmts = append(stmts, &ExprStmt{Expr: e, S: e.Span()})
		p.skipStmtSeparators()
	}
	rbrace := p.expectPunct("}")

	return Block{
		Stmts: stmts,
		S:     mergeSpan(lbrace.Span, rbrace.Span),
	}
}

func (p *Parser) scanForLateOperator() {
	for j := p.i; j < len(p.toks); j++ {
		t := p.toks[j]
		if t.Kind == token.Keyword && t.Text == "operator" {
			p.errorAt(t, "OperatorAfterHeader", "operator declarations are only allowed in the header (before top-level declarations)")
			return
		}
	}
}

func (p *Parser) scanHeader(f *File) {
	headerEnded := false
	seenPackage := false
	seenOperator := false

	for {
		tok := p.peek()
		if tok.Kind == token.EOF {
			return
		}
		if tok.Kind == token.Keyword && (tok.Text == "public" || tok.Text == "internal" || tok.Text == "private") && !p.visibilityIsForHeaderDecl() {
			// Header only allows package/import/operator. If we see a visibility keyword
			// that isn't prefixing one of those, the header ends here, and we must not
			// consume the visibility token.
			return
		}
		vis := p.tryParseVisibilityForHeaderDecl()
		tok = p.peek()

		if tok.Kind == token.Keyword && tok.Text == "package" {
			if headerEnded {
				p.errorAt(tok, "HeaderAfterTopLevel", "package declaration must appear before top-level declarations")
				return
			}
			if seenPackage {
				p.errorAt(tok, "PackageDuplicate", "duplicate package declaration")
				p.syncToSemiOrTopLevel()
				continue
			}
			if seenOperator {
				p.errorAt(tok, "PackageAfterOperator", "package must appear before operator declarations")
				p.syncToSemiOrTopLevel()
				continue
			}
			p.next() // consume 'package'
			nameTok := p.next()
			if nameTok.Kind != token.Identifier {
				p.errorAt(nameTok, "PackageNameExpected", "expected package name identifier")
			} else {
				f.PackageName = nameTok.Text
				seenPackage = true
			}
			p.maybeSemi()
			continue
		}

		if tok.Kind == token.Keyword && tok.Text == "import" {
			if headerEnded {
				p.errorAt(tok, "HeaderAfterTopLevel", "import must appear before top-level declarations")
				return
			}
			if !seenPackage {
				p.errorAt(tok, "ImportBeforePackage", "import declarations must appear after the package declaration")
				p.syncToSemiOrTopLevel()
				continue
			}
			if seenOperator {
				p.errorAt(tok, "ImportAfterOperator", "import declarations must appear before any operator declaration")
				p.syncToSemiOrTopLevel()
				continue
			}
			p.next() // consume 'import'
			pathTok := p.next()
			if pathTok.Kind != token.StringLit {
				p.errorAt(pathTok, "ImportPathExpected", "expected string literal import path")
			} else {
				f.Imports = append(f.Imports, ImportDecl{Visibility: vis, Path: pathTok.Text, Span: tok.Span})
			}
			p.maybeSemi()
			continue
		}

		if tok.Kind == token.Keyword && tok.Text == "operator" {
			if headerEnded {
				p.errorAt(tok, "OperatorAfterHeader", "operator declarations are only allowed in the header (before top-level declarations)")
				p.syncToSemiOrTopLevel()
				continue
			}
			if !seenPackage {
				p.errorAt(tok, "OperatorBeforePackage", "operator declarations must appear after the package declaration")
				p.syncToSemiOrTopLevel()
				continue
			}
			seenOperator = true
			p.next() // consume 'operator'

			fixTok := p.next()
			if fixTok.Text != "infixl" && fixTok.Text != "infixr" && fixTok.Text != "infix" {
				p.errorAt(fixTok, "OperatorFixityExpected", "expected operator fixity (infixl/infixr/infix)")
				p.syncToSemiOrTopLevel()
				continue
			}

			precTok := p.next()
			prec, err := strconv.Atoi(precTok.Text)
			if precTok.Kind != token.IntLit || err != nil {
				p.errorAt(precTok, "OperatorPrecExpected", "expected integer precedence")
				p.syncToSemiOrTopLevel()
				continue
			}

			txtTok := p.next()
			if txtTok.Kind != token.StringLit {
				p.errorAt(txtTok, "OperatorTextExpected", "expected string literal operator text")
				p.syncToSemiOrTopLevel()
				continue
			}

			if p.builtins.Has(txtTok.Text) {
				p.errorAt(txtTok, "BuiltinOperatorOverride", fmt.Sprintf("cannot override builtin operator %q", txtTok.Text))
				p.syncToSemiOrTopLevel()
				continue
			}
			if _, ok := p.localOps[txtTok.Text]; ok {
				p.errorAt(txtTok, "OperatorDuplicate", fmt.Sprintf("duplicate operator declaration %q", txtTok.Text))
				p.syncToSemiOrTopLevel()
				continue
			}

			f.Operators = append(f.Operators, OperatorDecl{
				Visibility: vis,
				Fixity:     fixTok.Text,
				Prec:       prec,
				Text:       txtTok.Text,
				Span:       tok.Span,
			})

			spec := pratt.OperatorSpec{
				Text:   txtTok.Text,
				Prec:   prec,
				Assoc:  pratt.AssocNone,
				Fixity: pratt.FixityInfix,
				Span:   txtTok.Span,
			}
			switch fixTok.Text {
			case "infixl":
				spec.Assoc = pratt.AssocLeft
			case "infixr":
				spec.Assoc = pratt.AssocRight
			case "infix":
				spec.Assoc = pratt.AssocNone
			}
			p.localOps[txtTok.Text] = spec

			p.maybeSemi()
			continue
		}

		// Not a header decl; header ends here.
		if tok.Kind == token.Keyword && tok.Text == "func" {
			headerEnded = true
			return
		}
		// Unknown top-level construct also ends header.
		headerEnded = true
		return
	}
}

func (p *Parser) parseExpr(rbp int) Expr {
	tok := p.next()
	left := p.nud(tok)
	for {
		if left == nil {
			return nil
		}
		t := p.peek()
		if p.isExprStop(t) {
			return left
		}
		// Postfix call: (...)
		if t.Kind == token.Punct && t.Text == "(" {
			if 1000 <= rbp {
				return left
			}
			left = p.parseCallSuffix(left)
			continue
		}
		// Postfix bracket-call: [...]
		if t.Kind == token.Punct && t.Text == "[" {
			if 1000 <= rbp {
				return left
			}
			left = p.parseBracketCallSuffix(left)
			continue
		}
		// Infix operators.
		if t.Kind == token.Operator {
			spec, ok := p.ops.Lookup(t.Text)
			if !ok {
				p.errorAt(t, "UnknownOperator", fmt.Sprintf("unknown operator %q (declare in header or import)", t.Text))
				return left
			}
			lbp := spec.Prec
			if lbp <= rbp {
				return left
			}
			opTok := p.next()

			rightBP := lbp
			if spec.Assoc == pratt.AssocRight {
				rightBP = lbp - 1
			}
			right := p.parseExpr(rightBP)
			left = &InfixExpr{
				Op:    opTok.Text,
				Left:  left,
				Right: right,
				S:     mergeSpan(left.Span(), right.Span()),
			}
			continue
		}
		return left
	}
}

func (p *Parser) nud(tok token.Token) Expr {
	switch tok.Kind {
	case token.Keyword:
		if tok.Text == "if" {
			return p.parseIfExpr(tok)
		}
	case token.IntLit:
		return &IntLitExpr{Value: tok.Text, S: tok.Span}
	case token.StringLit:
		return &StringLitExpr{Value: tok.Text, S: tok.Span}
	case token.Identifier:
		if tok.Text == "true" {
			return &BoolLitExpr{Value: true, S: tok.Span}
		}
		if tok.Text == "false" {
			return &BoolLitExpr{Value: false, S: tok.Span}
		}
		return &IdentExpr{Name: tok.Text, S: tok.Span}
	case token.Punct:
		if tok.Text == "(" {
			e := p.parseExpr(0)
			p.expectPunct(")")
			return e
		}
	}
	p.errorAt(tok, "ExprExpected", fmt.Sprintf("expected expression, got %s(%q)", tok.Kind.String(), tok.Text))
	return nil
}

func (p *Parser) parseIfExpr(ifTok token.Token) Expr {
	cond := p.parseExpr(0)
	if cond == nil {
		return nil
	}
	if !p.peekIsPunct("{") {
		p.errorAt(ifTok, "IfRequiresBraces", "`if` branch must be a block `{ ... }`")
		return nil
	}
	lbrace := p.expectPunct("{")
	thenBlk := p.parseBlockContents(lbrace)

	p.skipStmtSeparators()
	t := p.peek()
	if t.Kind != token.Keyword || t.Text != "else" {
		return &IfExpr{
			Cond: cond,
			Then: thenBlk,
			Else: nil,
			S:    mergeSpan(ifTok.Span, thenBlk.S),
		}
	}
	elseTok := p.next()
	p.skipStmtSeparators()
	if p.peek().Kind == token.Keyword && p.peek().Text == "if" {
		p.errorAt(elseTok, "ElseIfNotSupported", "`else if` is not supported; nest `if` inside `else { ... }`")
		return &IfExpr{
			Cond: cond,
			Then: thenBlk,
			Else: nil,
			S:    mergeSpan(ifTok.Span, thenBlk.S),
		}
	}
	if !p.peekIsPunct("{") {
		p.errorAt(elseTok, "ElseRequiresBraces", "`else` branch must be a block `{ ... }`")
		return &IfExpr{
			Cond: cond,
			Then: thenBlk,
			Else: nil,
			S:    mergeSpan(ifTok.Span, thenBlk.S),
		}
	}
	lbrace2 := p.expectPunct("{")
	elseBlk := p.parseBlockContents(lbrace2)
	return &IfExpr{
		Cond: cond,
		Then: thenBlk,
		Else: &elseBlk,
		S:    mergeSpan(ifTok.Span, elseBlk.S),
	}
}

func (p *Parser) parseCallSuffix(callee Expr) Expr {
	lparen := p.expectPunct("(")
	var args []Expr
	if !p.peekIsPunct(")") {
		for {
			args = append(args, p.parseExpr(0))
			if p.peekIsPunct(",") {
				p.next()
				continue
			}
			break
		}
	}
	rparen := p.expectPunct(")")
	return &CallExpr{
		Callee: callee,
		Args:   args,
		S:      mergeSpan(lparen.Span, rparen.Span),
	}
}

func (p *Parser) parseBracketCallSuffix(callee Expr) Expr {
	lbr := p.expectPunct("[")
	var args []Expr
	if !p.peekIsPunct("]") {
		for {
			args = append(args, p.parseExpr(0))
			if p.peekIsPunct(",") {
				p.next()
				continue
			}
			break
		}
	}
	rbr := p.expectPunct("]")
	return &BracketCallExpr{
		Callee: callee,
		Args:   args,
		S:      mergeSpan(lbr.Span, rbr.Span),
	}
}

func (p *Parser) visibilityIsForHeaderDecl() bool {
	t := p.peek()
	if t.Kind != token.Keyword {
		return false
	}
	if t.Text != "public" && t.Text != "internal" && t.Text != "private" {
		return false
	}
	t2 := p.peekN(1)
	return t2.Kind == token.Keyword && (t2.Text == "package" || t2.Text == "import" || t2.Text == "operator")
}

func (p *Parser) tryParseVisibilityForHeaderDecl() Visibility {
	t := p.peek()
	if t.Kind != token.Keyword {
		return VisDefault
	}
	switch t.Text {
	case "public":
		if !p.visibilityIsForHeaderDecl() {
			return VisDefault
		}
		p.next()
		return VisPublic
	case "internal":
		if !p.visibilityIsForHeaderDecl() {
			return VisDefault
		}
		p.next()
		return VisInternal
	case "private":
		if !p.visibilityIsForHeaderDecl() {
			return VisDefault
		}
		p.next()
		return VisPrivate
	default:
		return VisDefault
	}
}

func (p *Parser) maybeSemi() {
	p.skipStmtSeparators()
}

func (p *Parser) skipStmtSeparators() {
	for {
		t := p.peek()
		if t.Kind == token.Punct && t.Text == ";" {
			p.next()
			continue
		}
		if t.Kind == token.StmtSep {
			p.next()
			continue
		}
		break
	}
}

func (p *Parser) syncToSemiOrTopLevel() {
	for {
		t := p.peek()
		if t.Kind == token.EOF {
			return
		}
		if t.Kind == token.Punct && t.Text == ";" {
			p.next()
			return
		}
		if t.Kind == token.StmtSep {
			p.next()
			return
		}
		if t.Kind == token.Keyword && t.Text == "func" {
			return
		}
		p.next()
	}
}

func (p *Parser) isExprStop(t token.Token) bool {
	if t.Kind == token.EOF {
		return true
	}
	if t.Kind == token.StmtSep {
		return true
	}
	if t.Kind == token.Punct {
		switch t.Text {
		case ")", "]", "}", ",", ";":
			return true
		}
	}
	return false
}

func (p *Parser) peek() token.Token {
	if p.i < 0 {
		p.i = 0
	}
	if p.i >= len(p.toks) {
		return token.Token{Kind: token.EOF}
	}
	return p.toks[p.i]
}

func (p *Parser) peekN(n int) token.Token {
	idx := p.i + n
	if idx < 0 {
		idx = 0
	}
	if idx >= len(p.toks) {
		return token.Token{Kind: token.EOF}
	}
	return p.toks[idx]
}

func (p *Parser) next() token.Token {
	t := p.peek()
	if p.i < len(p.toks) {
		p.i++
	}
	return t
}

func (p *Parser) peekIsPunct(s string) bool {
	t := p.peek()
	return t.Kind == token.Punct && t.Text == s
}

func (p *Parser) expectPunct(s string) token.Token {
	t := p.next()
	if t.Kind != token.Punct || t.Text != s {
		p.errorAt(t, "PunctExpected", fmt.Sprintf("expected %q", s))
		return token.Token{Kind: token.Punct, Text: s, Span: t.Span}
	}
	return t
}

func (p *Parser) errorAt(tok token.Token, code, msg string) {
	p.diags = append(p.diags, diag.Diag{Code: code, Message: msg, Span: tok.Span})
}

func (p *Parser) addErrUnknown(err error) {
	if ds, ok := err.(diag.Diags); ok {
		p.diags = append(p.diags, ds...)
		return
	}
	p.diags = append(p.diags, diag.Diag{Code: "Error", Message: err.Error()})
}

func mergeSpan(a, b diag.Span) diag.Span {
	if a.File == "" {
		return b
	}
	if b.File == "" {
		return a
	}
	if a.File != b.File {
		return a
	}
	out := a
	if b.StartOffset < out.StartOffset {
		out.StartOffset = b.StartOffset
		out.StartLine = b.StartLine
		out.StartCol = b.StartCol
	}
	if b.EndOffset > out.EndOffset {
		out.EndOffset = b.EndOffset
		out.EndLine = b.EndLine
		out.EndCol = b.EndCol
	}
	return out
}


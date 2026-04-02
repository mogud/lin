package parser

import "lin/internal/diag"

type File struct {
	PackageName string
	Imports     []ImportDecl
	Operators   []OperatorDecl
}

// Program is a minimal AST root that includes top-level declarations.
// For MVP we only need a single `func main(): Int { ... }`.
type Program struct {
	Header File
	Funcs  []FuncDecl
}

type FuncDecl struct {
	Name       string
	ReturnType string
	Body       Block
	S          diag.Span
}

type Block struct {
	Stmts []Stmt
	S     diag.Span
}

type Stmt interface {
	stmtNode()
	Span() diag.Span
}

type ExprStmt struct {
	Expr Expr
	S    diag.Span
}

func (*ExprStmt) stmtNode() {}
func (s *ExprStmt) Span() diag.Span {
	return s.S
}

type ReturnStmt struct {
	Value Expr
	S     diag.Span
}

func (*ReturnStmt) stmtNode() {}
func (s *ReturnStmt) Span() diag.Span {
	return s.S
}

// InvalidStmt is a placeholder statement node used for error recovery and tests.
// The parser does not currently construct it in normal parsing.
type InvalidStmt struct {
	S diag.Span
}

func (*InvalidStmt) stmtNode() {}
func (s *InvalidStmt) Span() diag.Span {
	return s.S
}

type Visibility uint8

const (
	VisDefault Visibility = iota
	VisPublic
	VisInternal
	VisPrivate
)

type ImportDecl struct {
	Visibility Visibility
	Path       string
	Span       diag.Span
}

type OperatorDecl struct {
	Visibility Visibility
	Fixity     string
	Prec       int
	Text       string
	Span       diag.Span
}

type Expr interface {
	exprNode()
	Span() diag.Span
}

type IntLitExpr struct {
	Value string
	S     diag.Span
}

func (*IntLitExpr) exprNode() {}
func (e *IntLitExpr) Span() diag.Span {
	return e.S
}

type StringLitExpr struct {
	Value string
	S     diag.Span
}

func (*StringLitExpr) exprNode() {}
func (e *StringLitExpr) Span() diag.Span {
	return e.S
}

type IdentExpr struct {
	Name string
	S    diag.Span
}

func (*IdentExpr) exprNode() {}
func (e *IdentExpr) Span() diag.Span {
	return e.S
}

type CallExpr struct {
	Callee Expr
	Args   []Expr
	S      diag.Span
}

func (*CallExpr) exprNode() {}
func (e *CallExpr) Span() diag.Span {
	return e.S
}

type BracketCallExpr struct {
	Callee Expr
	Args   []Expr
	S      diag.Span
}

func (*BracketCallExpr) exprNode() {}
func (e *BracketCallExpr) Span() diag.Span {
	return e.S
}

type InfixExpr struct {
	Op    string
	Left  Expr
	Right Expr
	S     diag.Span
}

func (*InfixExpr) exprNode() {}
func (e *InfixExpr) Span() diag.Span {
	return e.S
}

// BoolLitExpr is the AST for boolean literals true/false (lexed as identifiers).
type BoolLitExpr struct {
	Value bool
	S     diag.Span
}

func (*BoolLitExpr) exprNode() {}
func (e *BoolLitExpr) Span() diag.Span {
	return e.S
}

// IfExpr is `if cond { then }` or `if cond { then } else { els }` (no parens around cond).
type IfExpr struct {
	Cond Expr
	Then Block
	Else *Block // nil when there is no else branch
	S    diag.Span
}

func (*IfExpr) exprNode() {}
func (e *IfExpr) Span() diag.Span {
	return e.S
}


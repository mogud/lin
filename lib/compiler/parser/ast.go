package parser

import (
	"github.com/mogud/lin/lib/compiler/common"
	"github.com/mogud/lin/lib/compiler/types"
)

// Node represents a node in the Abstract Syntax Tree.
type Node interface {
	// Location returns the source location of this node.
	Location() *common.Location
}

// Expr represents an expression node in the AST.
type Expr interface {
	Node
	exprNode()
}

// BinaryExpr represents a binary operation expression (e.g., a + b, x * y).
type BinaryExpr struct {
	Left     Expr
	Operator string // "+", "-", "*", "/"
	Right    Expr
	loc      *common.Location
}

func (e *BinaryExpr) exprNode() {}
func (e *BinaryExpr) Location() *common.Location {
	return e.loc
}

// IntegerLiteral represents an integer literal expression.
type IntegerLiteral struct {
	Value int64
	Type  types.Type // The integer type (Int8, Int16, Int32, Int64, Int128, Int, UInt8, UInt16, UInt32, UInt64, UInt128, UInt)
	loc   *common.Location
}

func (e *IntegerLiteral) exprNode() {}
func (e *IntegerLiteral) Location() *common.Location {
	return e.loc
}

// ParenExpr represents a parenthesized expression (e.g., (a + b)).
type ParenExpr struct {
	Expr Expr
	loc  *common.Location
}

func (e *ParenExpr) exprNode() {}
func (e *ParenExpr) Location() *common.Location {
	return e.loc
}

// CallExpr represents a function call expression (e.g., add(1, 2)).
type CallExpr struct {
	Callee string // Function name
	Args   []Expr // Function arguments
	loc    *common.Location
}

func (e *CallExpr) exprNode() {}
func (e *CallExpr) Location() *common.Location {
	return e.loc
}

// StringLiteral represents a string literal expression (e.g., "hello", "world\n").
type StringLiteral struct {
	Value string // The string value with escape sequences processed
	loc   *common.Location
}

func (e *StringLiteral) exprNode() {}
func (e *StringLiteral) Location() *common.Location {
	return e.loc
}

// ReturnExpr represents a return expression.
// Syntax: return expression
// The return type of ReturnExpr is Never.
type ReturnExpr struct {
	Value Expr // The expression to return
	loc   *common.Location
}

func (e *ReturnExpr) exprNode() {}
func (e *ReturnExpr) Location() *common.Location {
	return e.loc
}

// BlockExpr represents a block of expressions.
// In Lin, a function body can contain multiple expressions.
// The last expression's value is the return value.
type BlockExpr struct {
	Expressions []Expr // Expressions in the block
	loc         *common.Location
}

func (e *BlockExpr) exprNode() {}
func (e *BlockExpr) Location() *common.Location {
	return e.loc
}

// Parameter represents a function parameter.
type Parameter struct {
	Name string
	Type types.Type
	loc  *common.Location
}

func (p *Parameter) Location() *common.Location {
	return p.loc
}

// Decl represents a declaration node in the AST.
type Decl interface {
	Node
	declNode()
}

// FunctionDecl represents a function declaration.
type FunctionDecl struct {
	Name       string
	Parameters []*Parameter
	ReturnType types.Type
	Body       Expr // Function body (can be a block expression or statement)
	loc        *common.Location
}

func (f *FunctionDecl) declNode() {}
func (f *FunctionDecl) Location() *common.Location {
	return f.loc
}

// AST represents the Abstract Syntax Tree.
// A Lin source file consists of:
// 1. Operator precedence directives (infix/prefix/postfix)
// 2. Function declarations
// The main function (if present) is the entry point, has no parameters, and returns Int.
type AST struct {
	Declarations []Decl // All declarations in the source file (operator directives and functions)
}

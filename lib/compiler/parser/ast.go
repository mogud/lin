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

// AST represents the Abstract Syntax Tree.
type AST struct {
	Root Expr // Root expression of the AST
}

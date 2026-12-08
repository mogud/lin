package ast

import "lin/internal/diag"

// Node is implemented by every AST node.
type Node interface {
	Span() diag.Span
}

// Decl is a top-level or impl/trait member declaration.
type Decl interface {
	Node
	declNode()
}

// Stmt is a statement inside a block.
type Stmt interface {
	Node
	stmtNode()
}

// Expr is an expression.
type Expr interface {
	Node
	exprNode()
}

// TypeExpr is a syntactic type expression.
type TypeExpr interface {
	Node
	typeNode()
}

// Pattern is a match arm pattern.
type Pattern interface {
	Node
	patternNode()
}

// File is the root AST node for one .lin source file.
type File struct {
	Package string
	Decls   []Decl
	S       diag.Span
}

func (f *File) Span() diag.Span { return f.S }

// Attribute represents @Name or @Name(args...).
type Attribute struct {
	Name string
	Args []Expr
	S    diag.Span
}

func (a *Attribute) Span() diag.Span { return a.S }

// TypeParam represents a generic type parameter: T or T: Eq + Hash.
type TypeParam struct {
	Name        string
	Constraints []TypeExpr
	S           diag.Span
}

// WherePredicate represents one predicate in a where clause: T: Eq + Hash.
type WherePredicate struct {
	Type        TypeExpr
	Constraints []TypeExpr
	S           diag.Span
}

// Param represents a function or lambda parameter.
type Param struct {
	Name   string
	Type   TypeExpr // Optional in lambda parameters and self.
	IsVar  bool     // var x: T (in-place mutable parameter)
	IsSelf bool     // self receiver
	S      diag.Span
}

// FieldDecl represents a struct field: pub name: Type.
type FieldDecl struct {
	Attrs []*Attribute
	Pub   bool
	Name  string
	Type  TypeExpr
	S     diag.Span
}

// VariantDecl represents one enum variant: Name or Name(T, U).
type VariantDecl struct {
	Attrs  []*Attribute
	Name   string
	Fields []TypeExpr
	S      diag.Span
}

// --- Declarations ---

type ImportDecl struct {
	Path  []string
	Alias string
	S     diag.Span
}

func (d *ImportDecl) Span() diag.Span { return d.S }
func (*ImportDecl) declNode()         {}

type ConstDecl struct {
	Attrs []*Attribute
	Pub   bool
	Name  string
	Type  TypeExpr // Optional
	Value Expr
	S     diag.Span
}

func (d *ConstDecl) Span() diag.Span { return d.S }
func (*ConstDecl) declNode()         {}

type StructDecl struct {
	Attrs      []*Attribute
	Pub        bool
	Name       string
	TypeParams []TypeParam
	Where      []WherePredicate
	Fields     []FieldDecl
	S          diag.Span
}

func (d *StructDecl) Span() diag.Span { return d.S }
func (*StructDecl) declNode()         {}

type EnumDecl struct {
	Attrs      []*Attribute
	Pub        bool
	Name       string
	TypeParams []TypeParam
	Where      []WherePredicate
	Variants   []VariantDecl
	S          diag.Span
}

func (d *EnumDecl) Span() diag.Span { return d.S }
func (*EnumDecl) declNode()         {}

type TraitDecl struct {
	Attrs      []*Attribute
	Pub        bool
	Name       string
	TypeParams []TypeParam
	Where      []WherePredicate
	Methods    []*FuncDecl
	S          diag.Span
}

func (d *TraitDecl) Span() diag.Span { return d.S }
func (*TraitDecl) declNode()         {}

type ImplDecl struct {
	Attrs      []*Attribute
	TypeParams []TypeParam
	Trait      TypeExpr // Nil for inherent impls (`impl User { ... }`)
	Target     TypeExpr
	Where      []WherePredicate
	Methods    []*FuncDecl
	S          diag.Span
}

func (d *ImplDecl) Span() diag.Span { return d.S }
func (*ImplDecl) declNode()         {}

type FuncDecl struct {
	Attrs      []*Attribute
	Pub        bool
	Name       string
	TypeParams []TypeParam
	Params     []Param
	ReturnType TypeExpr // Optional (defaults to Unit)
	Where      []WherePredicate
	Body       *BlockExpr // Nil for trait method signatures
	S          diag.Span
}

func (d *FuncDecl) Span() diag.Span { return d.S }
func (*FuncDecl) declNode()         {}

// --- Type Expressions ---

type NamedType struct {
	Path     []string
	TypeArgs []TypeExpr
	S        diag.Span
}

func (t *NamedType) Span() diag.Span { return t.S }
func (*NamedType) typeNode()         {}

type PointerType struct {
	Elem TypeExpr
	S    diag.Span
}

func (t *PointerType) Span() diag.Span { return t.S }
func (*PointerType) typeNode()         {}

type OptionalType struct {
	Elem TypeExpr
	S    diag.Span
}

func (t *OptionalType) Span() diag.Span { return t.S }
func (*OptionalType) typeNode()         {}

type DynType struct {
	Trait TypeExpr
	S     diag.Span
}

func (t *DynType) Span() diag.Span { return t.S }
func (*DynType) typeNode()         {}

type FuncType struct {
	Params     []TypeExpr
	ReturnType TypeExpr
	S          diag.Span
}

func (t *FuncType) Span() diag.Span { return t.S }
func (*FuncType) typeNode()         {}

type AnonStructType struct {
	Fields []FieldDecl
	S      diag.Span
}

func (t *AnonStructType) Span() diag.Span { return t.S }
func (*AnonStructType) typeNode()         {}

// --- Statements ---

type BindingStmt struct {
	IsVar bool // false = let, true = var
	Name  string
	Type  TypeExpr // Optional
	Value Expr
	S     diag.Span
}

func (s *BindingStmt) Span() diag.Span { return s.S }
func (*BindingStmt) stmtNode()         {}

type AssignStmt struct {
	Op    string // "=", "+=", "-=", "*=", "/=", "%="
	Left  Expr
	Right Expr
	S     diag.Span
}

func (s *AssignStmt) Span() diag.Span { return s.S }
func (*AssignStmt) stmtNode()         {}

type ReturnStmt struct {
	Value Expr // Optional
	S     diag.Span
}

func (s *ReturnStmt) Span() diag.Span { return s.S }
func (*ReturnStmt) stmtNode()         {}

type BreakStmt struct {
	Value Expr // Optional
	S     diag.Span
}

func (s *BreakStmt) Span() diag.Span { return s.S }
func (*BreakStmt) stmtNode()         {}

type ContinueStmt struct {
	S diag.Span
}

func (s *ContinueStmt) Span() diag.Span { return s.S }
func (*ContinueStmt) stmtNode()         {}

type DeferStmt struct {
	Expr Expr
	S    diag.Span
}

func (s *DeferStmt) Span() diag.Span { return s.S }
func (*DeferStmt) stmtNode()         {}

type ExprStmt struct {
	Expr Expr
	S    diag.Span
}

func (s *ExprStmt) Span() diag.Span { return s.S }
func (*ExprStmt) stmtNode()         {}

// --- Expressions ---

type IdentExpr struct {
	Name string
	S    diag.Span
}

func (e *IdentExpr) Span() diag.Span { return e.S }
func (*IdentExpr) exprNode()         {}

type IntLitExpr struct {
	Value  string
	Suffix string
	S      diag.Span
}

func (e *IntLitExpr) Span() diag.Span { return e.S }
func (*IntLitExpr) exprNode()         {}

type FloatLitExpr struct {
	Value  string
	Suffix string
	S      diag.Span
}

func (e *FloatLitExpr) Span() diag.Span { return e.S }
func (*FloatLitExpr) exprNode()         {}

type StringLitExpr struct {
	Value string
	S     diag.Span
}

func (e *StringLitExpr) Span() diag.Span { return e.S }
func (*StringLitExpr) exprNode()         {}

type CharLitExpr struct {
	Value string
	S     diag.Span
}

func (e *CharLitExpr) Span() diag.Span { return e.S }
func (*CharLitExpr) exprNode()         {}

type BoolLitExpr struct {
	Value bool
	S     diag.Span
}

func (e *BoolLitExpr) Span() diag.Span { return e.S }
func (*BoolLitExpr) exprNode()         {}

type UnaryExpr struct {
	Op      string
	Operand Expr
	S       diag.Span
}

func (e *UnaryExpr) Span() diag.Span { return e.S }
func (*UnaryExpr) exprNode()         {}

type BinaryExpr struct {
	Op    string
	Left  Expr
	Right Expr
	S     diag.Span
}

func (e *BinaryExpr) Span() diag.Span { return e.S }
func (*BinaryExpr) exprNode()         {}

type CastExpr struct {
	Expr Expr
	Type TypeExpr
	S    diag.Span
}

func (e *CastExpr) Span() diag.Span { return e.S }
func (*CastExpr) exprNode()         {}

type TryExpr struct {
	Expr Expr
	S    diag.Span
}

func (e *TryExpr) Span() diag.Span { return e.S }
func (*TryExpr) exprNode()         {}

type CallExpr struct {
	Callee   Expr
	TypeArgs []TypeExpr // Optional explicit generic args: f[I64](x)
	Args     []Expr
	S        diag.Span
}

func (e *CallExpr) Span() diag.Span { return e.S }
func (*CallExpr) exprNode()         {}

type FieldExpr struct {
	Base  Expr
	Field string
	S     diag.Span
}

func (e *FieldExpr) Span() diag.Span { return e.S }
func (*FieldExpr) exprNode()         {}

// GenericRefExpr represents a type/symbol with explicit type args before `.`, e.g. `Option[I64].Some(1)`.
type GenericRefExpr struct {
	Base     Expr
	TypeArgs []TypeExpr
	S        diag.Span
}

func (e *GenericRefExpr) Span() diag.Span { return e.S }
func (*GenericRefExpr) exprNode()         {}

type IndexExpr struct {
	Base  Expr
	Index Expr
	S     diag.Span
}

func (e *IndexExpr) Span() diag.Span { return e.S }
func (*IndexExpr) exprNode()         {}

type SliceExpr struct {
	Base      Expr
	Start     Expr // Optional
	End       Expr // Optional
	Inclusive bool
	S         diag.Span
}

func (e *SliceExpr) Span() diag.Span { return e.S }
func (*SliceExpr) exprNode()         {}

type FieldInit struct {
	Name  string
	Value Expr
	S     diag.Span
}

type StructLitExpr struct {
	Type   TypeExpr // Nil for anonymous struct literal `struct { ... }`
	Fields []FieldInit
	S      diag.Span
}

func (e *StructLitExpr) Span() diag.Span { return e.S }
func (*StructLitExpr) exprNode()         {}

type ListLitExpr struct {
	Elements []Expr
	S        diag.Span
}

func (e *ListLitExpr) Span() diag.Span { return e.S }
func (*ListLitExpr) exprNode()         {}

type BlockExpr struct {
	Stmts []Stmt
	Tail  Expr // Optional final value expression
	S     diag.Span
}

func (e *BlockExpr) Span() diag.Span { return e.S }
func (*BlockExpr) exprNode()         {}

type IfExpr struct {
	Cond Expr
	Then *BlockExpr
	Else Expr // *IfExpr, *BlockExpr, or nil
	S    diag.Span
}

func (e *IfExpr) Span() diag.Span { return e.S }
func (*IfExpr) exprNode()         {}

type ForExpr struct {
	// Infinite loop: Cond == nil && Iter == nil
	// While loop:    Cond != nil
	// For-in loop:   Iter != nil (VarName holds loop binding)
	VarName string
	Iter    Expr
	Cond    Expr
	Body    *BlockExpr
	S       diag.Span
}

func (e *ForExpr) Span() diag.Span { return e.S }
func (*ForExpr) exprNode()         {}

type MatchArm struct {
	Pattern Pattern
	Body    Expr
	S       diag.Span
}

type MatchExpr struct {
	Value Expr
	Arms  []MatchArm
	S     diag.Span
}

func (e *MatchExpr) Span() diag.Span { return e.S }
func (*MatchExpr) exprNode()         {}

type LambdaExpr struct {
	Params   []Param
	Body     Expr
	Trailing bool
	S        diag.Span
}

func (e *LambdaExpr) Span() diag.Span { return e.S }
func (*LambdaExpr) exprNode()         {}

// --- Patterns ---

type WildcardPattern struct {
	S diag.Span
}

func (p *WildcardPattern) Span() diag.Span { return p.S }
func (*WildcardPattern) patternNode()      {}

type LiteralPattern struct {
	Expr Expr
	S    diag.Span
}

func (p *LiteralPattern) Span() diag.Span { return p.S }
func (*LiteralPattern) patternNode()      {}

type IdentPattern struct {
	Name string
	S    diag.Span
}

func (p *IdentPattern) Span() diag.Span { return p.S }
func (*IdentPattern) patternNode()      {}

type VariantPattern struct {
	Path []string
	Args []Pattern
	S    diag.Span
}

func (p *VariantPattern) Span() diag.Span { return p.S }
func (*VariantPattern) patternNode()      {}

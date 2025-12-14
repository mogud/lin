package operator

import "strings"

// Associativity represents operator associativity
type Associativity uint8

const (
	AssocLeft  Associativity = iota // Left-associative: a + b + c = (a + b) + c
	AssocRight                      // Right-associative: a = b = c = a = (b = c)
	AssocNone                       // Non-associative: a < b < c is invalid
)

// Fixity represents operator fixity (position)
type Fixity uint8

const (
	FixityInfix   Fixity = iota // Binary operator: a + b
	FixityPrefix                // Prefix operator: !a
	FixityPostfix               // Postfix operator: a++
)

// PrecedenceLevel represents a predefined precedence level
type PrecedenceLevel uint8

const (
	// Precedence levels from lowest to highest
	PrecedenceAssignment     PrecedenceLevel = iota // =, +=, -=, etc.
	PrecedenceConditional                           // ?:
	PrecedenceLogicalOr                             // ||
	PrecedenceLogicalAnd                            // &&
	PrecedenceBitwiseOr                             // |
	PrecedenceBitwiseXor                            // ^
	PrecedenceBitwiseAnd                            // &
	PrecedenceEquality                              // ==, !=
	PrecedenceComparison                            // <, >, <=, >=
	PrecedenceShift                                 // <<, >>
	PrecedenceAdditive                              // +, -
	PrecedenceMultiplicative                        // *, /, %
	PrecedenceExponentiation                        // **
	PrecedenceUnary                                 // !, ~, +, -
	PrecedencePostfix                               // ++, --
	PrecedencePrimary                               // Highest precedence (function calls, member access)
)

// OperatorInfo stores information about an operator
type OperatorInfo struct {
	Operator      string
	Fixity        Fixity
	Precedence    PrecedenceLevel
	Associativity Associativity
}

// Registry manages operator information
type Registry struct {
	operators map[string]*OperatorInfo
	// Reserved operators that cannot be redefined
	reserved map[string]bool
}

// NewRegistry creates a new operator registry with default operators
func NewRegistry() *Registry {
	reg := &Registry{
		operators: make(map[string]*OperatorInfo),
		reserved:  make(map[string]bool),
	}
	reg.initDefaults()
	return reg
}

// initDefaults initializes default operator definitions
func (r *Registry) initDefaults() {
	// Reserved operators (cannot be redefined)
	reservedOps := []string{
		"+", "-", "*", "/", "%",
		"<", ">", "<=", ">=", "==", "!=",
		"&&", "||", "!", "~",
		"&", "|", "^",
		"<<", ">>",
		"=", "+=", "-=", "*=", "/=", "%=",
		"++", "--",
	}
	for _, op := range reservedOps {
		r.reserved[op] = true
	}

	// Assignment operators (lowest precedence, right-associative)
	r.Register("=", FixityInfix, PrecedenceAssignment, AssocRight)
	r.Register("+=", FixityInfix, PrecedenceAssignment, AssocRight)
	r.Register("-=", FixityInfix, PrecedenceAssignment, AssocRight)
	r.Register("*=", FixityInfix, PrecedenceAssignment, AssocRight)
	r.Register("/=", FixityInfix, PrecedenceAssignment, AssocRight)
	r.Register("%=", FixityInfix, PrecedenceAssignment, AssocRight)

	// Logical OR (left-associative)
	r.Register("||", FixityInfix, PrecedenceLogicalOr, AssocLeft)

	// Logical AND (left-associative)
	r.Register("&&", FixityInfix, PrecedenceLogicalAnd, AssocLeft)

	// Bitwise OR (left-associative)
	r.Register("|", FixityInfix, PrecedenceBitwiseOr, AssocLeft)

	// Bitwise XOR (left-associative)
	r.Register("^", FixityInfix, PrecedenceBitwiseXor, AssocLeft)

	// Bitwise AND (left-associative)
	r.Register("&", FixityInfix, PrecedenceBitwiseAnd, AssocLeft)

	// Equality (non-associative)
	r.Register("==", FixityInfix, PrecedenceEquality, AssocNone)
	r.Register("!=", FixityInfix, PrecedenceEquality, AssocNone)

	// Comparison (non-associative)
	r.Register("<", FixityInfix, PrecedenceComparison, AssocNone)
	r.Register(">", FixityInfix, PrecedenceComparison, AssocNone)
	r.Register("<=", FixityInfix, PrecedenceComparison, AssocNone)
	r.Register(">=", FixityInfix, PrecedenceComparison, AssocNone)

	// Shift (left-associative)
	r.Register("<<", FixityInfix, PrecedenceShift, AssocLeft)
	r.Register(">>", FixityInfix, PrecedenceShift, AssocLeft)

	// Additive (left-associative)
	r.Register("+", FixityInfix, PrecedenceAdditive, AssocLeft)
	r.Register("-", FixityInfix, PrecedenceAdditive, AssocLeft)

	// Multiplicative (left-associative)
	r.Register("*", FixityInfix, PrecedenceMultiplicative, AssocLeft)
	r.Register("/", FixityInfix, PrecedenceMultiplicative, AssocLeft)
	r.Register("%", FixityInfix, PrecedenceMultiplicative, AssocLeft)

	// Exponentiation (right-associative)
	r.Register("**", FixityInfix, PrecedenceExponentiation, AssocRight)

	// Unary prefix (right-associative)
	r.Register("+", FixityPrefix, PrecedenceUnary, AssocRight)
	r.Register("-", FixityPrefix, PrecedenceUnary, AssocRight)
	r.Register("!", FixityPrefix, PrecedenceUnary, AssocRight)
	r.Register("~", FixityPrefix, PrecedenceUnary, AssocRight)

	// Postfix (left-associative)
	r.Register("++", FixityPostfix, PrecedencePostfix, AssocLeft)
	r.Register("--", FixityPostfix, PrecedencePostfix, AssocLeft)
}

// Register registers or updates an operator
func (r *Registry) Register(op string, fixity Fixity, precedence PrecedenceLevel, associativity Associativity) error {
	// Check if operator is reserved
	if r.reserved[op] {
		// Allow redefinition of precedence/associativity for reserved operators
		// but only if the fixity matches
		if existing, ok := r.operators[op]; ok && existing.Fixity != fixity {
			return &ErrReservedOperator{Operator: op}
		}
	}

	// Normalize operator (remove whitespace)
	op = strings.ReplaceAll(op, " ", "")

	r.operators[op] = &OperatorInfo{
		Operator:      op,
		Fixity:        fixity,
		Precedence:    precedence,
		Associativity: associativity,
	}
	return nil
}

// Get returns operator information, or nil if not found
func (r *Registry) Get(op string) *OperatorInfo {
	// Normalize operator (remove whitespace)
	op = strings.ReplaceAll(op, " ", "")
	return r.operators[op]
}

// IsReserved checks if an operator is reserved
func (r *Registry) IsReserved(op string) bool {
	op = strings.ReplaceAll(op, " ", "")
	return r.reserved[op]
}

// ComparePrecedence compares precedence of two operators
// Returns: -1 if op1 < op2, 0 if op1 == op2, 1 if op1 > op2
func (r *Registry) ComparePrecedence(op1, op2 string) int {
	info1 := r.Get(op1)
	info2 := r.Get(op2)

	if info1 == nil || info2 == nil {
		return 0 // Unknown operators have equal precedence
	}

	if info1.Precedence < info2.Precedence {
		return -1
	} else if info1.Precedence > info2.Precedence {
		return 1
	}
	return 0
}

// ErrReservedOperator is returned when trying to redefine a reserved operator with wrong fixity
type ErrReservedOperator struct {
	Operator string
}

func (e *ErrReservedOperator) Error() string {
	return "cannot redefine reserved operator: " + e.Operator
}

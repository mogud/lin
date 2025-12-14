package operator

import (
	"testing"
)

func TestRegistry_DefaultOperators(t *testing.T) {
	reg := NewRegistry()

	// Test additive operators
	info := reg.Get("+")
	if info == nil {
		t.Fatal("operator + not found")
	}
	if info.Fixity != FixityInfix {
		t.Errorf("expected FixityInfix, got %v", info.Fixity)
	}
	if info.Precedence != PrecedenceAdditive {
		t.Errorf("expected PrecedenceAdditive, got %v", info.Precedence)
	}
	if info.Associativity != AssocLeft {
		t.Errorf("expected AssocLeft, got %v", info.Associativity)
	}

	// Test multiplicative operators
	info = reg.Get("*")
	if info == nil {
		t.Fatal("operator * not found")
	}
	if info.Precedence != PrecedenceMultiplicative {
		t.Errorf("expected PrecedenceMultiplicative, got %v", info.Precedence)
	}

	// Test precedence comparison
	if reg.ComparePrecedence("*", "+") <= 0 {
		t.Error("expected * to have higher precedence than +")
	}
	if reg.ComparePrecedence("+", "*") >= 0 {
		t.Error("expected + to have lower precedence than *")
	}
}

func TestRegistry_RegisterCustomOperator(t *testing.T) {
	reg := NewRegistry()

	// Register a custom operator
	err := reg.Register("+++", FixityInfix, PrecedenceAdditive, AssocLeft)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info := reg.Get("+++")
	if info == nil {
		t.Fatal("custom operator +++ not found")
	}
	if info.Fixity != FixityInfix {
		t.Errorf("expected FixityInfix, got %v", info.Fixity)
	}
}

func TestRegistry_ReservedOperators(t *testing.T) {
	reg := NewRegistry()

	// Reserved operators should be registered
	if !reg.IsReserved("+") {
		t.Error("+ should be reserved")
	}
	if !reg.IsReserved("*") {
		t.Error("* should be reserved")
	}

	// Can update precedence of reserved operators with same fixity
	err := reg.Register("+", FixityInfix, PrecedenceMultiplicative, AssocLeft)
	if err != nil {
		t.Fatalf("should be able to update reserved operator precedence: %v", err)
	}

	// Cannot change fixity of reserved operators
	err = reg.Register("+", FixityPrefix, PrecedenceUnary, AssocRight)
	if err == nil {
		t.Error("should not be able to change fixity of reserved operator")
	}
}

package tokenizer

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTypeNames tests that all type names are correctly parsed as identifiers
func TestTypeNames(t *testing.T) {
	// All type names that should be parsed as identifiers
	typeNames := []string{
		"Bool",
		"Int8", "Int16", "Int32", "Int64", "Int128", "Int",
		"UInt8", "UInt16", "UInt32", "UInt64", "UInt128", "UInt",
		"Float16", "Float32", "Float64",
		"Char",
		"String",
		"Any", "Never", "Unit",
	}

	for _, typeName := range typeNames {
		t.Run(typeName, func(t *testing.T) {
			tkn := NewTokenizer("", []byte(typeName))
			tk, err := tkn.Peek(0)
			require.Nil(t, err)
			require.NotNil(t, tk)
			assert.Equal(t, token.TypeIdentifier, tk.TokenType())
			assert.Equal(t, typeName, tkn.String(tk))
		})
	}
}

// TestTypeNamesInContext tests type names in various contexts
func TestTypeNamesInContext(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Type annotation",
			input:    "x: Int64",
			expected: []string{"x", ":", "Int64"},
		},
		{
			name:     "Multiple types",
			input:    "Bool Int String Char",
			expected: []string{"Bool", "Int", "String", "Char"},
		},
		{
			name:     "All integer types",
			input:    "Int8 Int16 Int32 Int64 Int128 Int UInt8 UInt16 UInt32 UInt64 UInt128 UInt",
			expected: []string{"Int8", "Int16", "Int32", "Int64", "Int128", "Int", "UInt8", "UInt16", "UInt32", "UInt64", "UInt128", "UInt"},
		},
		{
			name:     "All float types",
			input:    "Float16 Float32 Float64",
			expected: []string{"Float16", "Float32", "Float64"},
		},
		{
			name:     "Special types",
			input:    "Any Never Unit",
			expected: []string{"Any", "Never", "Unit"},
		},
		{
			name:     "Type in function signature",
			input:    "func(x: Int64, y: String) -> Bool",
			expected: []string{"func", "(", "x", ":", "Int64", ",", "y", ":", "String", ")", "->", "Bool"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tkn := NewTokenizer("", []byte(test.input))
			for i, expected := range test.expected {
				tk, err := tkn.Peek(i)
				require.Nil(t, err, "Error at token %d: %v", i, err)
				require.NotNil(t, tk, "Token %d is nil", i)

				// Check if it's an identifier or operator or sign
				if tk.TokenType() == token.TypeIdentifier ||
					tk.TokenType() == token.TypeOperator ||
					tk.TokenType() == token.TypeSign {
					actual := tkn.String(tk)
					assert.Equal(t, expected, actual, "Token %d mismatch", i)
				} else {
					t.Errorf("Token %d has unexpected type: %v", i, tk.TokenType())
				}
			}
		})
	}
}

// TestTypeNamesNotConfusedWithKeywords tests that type names are not treated as keywords
func TestTypeNamesNotConfusedWithKeywords(t *testing.T) {
	// Type names should be parsed as regular identifiers, not keywords
	typeNames := []string{
		"Bool", "Int", "String", "Any", "Never", "Unit",
	}

	for _, typeName := range typeNames {
		t.Run(typeName, func(t *testing.T) {
			tkn := NewTokenizer("", []byte(typeName))
			tk, err := tkn.Peek(0)
			require.Nil(t, err)
			require.NotNil(t, tk)
			assert.Equal(t, token.TypeIdentifier, tk.TokenType())
			// Type names should not be marked as keywords
			assert.False(t, tk.IsKeywordIdentifier(), "Type name %s should not be a keyword", typeName)
		})
	}
}

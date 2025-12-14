package parser

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/tokenizer"
	"github.com/mogud/lin/lib/compiler/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseIntegerLiteralTypes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected types.Type
		value    int64
	}{
		// Signed integer types
		{"Int8", "42i8", types.TypeInt8, 42},
		{"Int16", "42i16", types.TypeInt16, 42},
		{"Int32", "42i32", types.TypeInt32, 42},
		{"Int64", "42i64", types.TypeInt64, 42},
		{"Int128", "42i128", types.TypeInt128, 42},
		{"Int (platform)", "42in", types.TypeInt, 42},
		
		// Unsigned integer types
		{"UInt8", "42u8", types.TypeUInt8, 42},
		{"UInt16", "42u16", types.TypeUInt16, 42},
		{"UInt32", "42u32", types.TypeUInt32, 42},
		{"UInt64", "42u64", types.TypeUInt64, 42},
		{"UInt128", "42u128", types.TypeUInt128, 42},
		{"UInt (platform)", "42un", types.TypeUInt, 42},
		
		// Default (no suffix)
		{"Default (no suffix)", "42", types.TypeInt64, 42},
		
		// Negative values
		{"Negative Int64", "-42i64", types.TypeInt64, -42},
		{"Negative Int32", "-42i32", types.TypeInt32, -42},
		
		// Different bases
		{"Hex Int64", "0xFFi64", types.TypeInt64, 255},
		{"Octal Int32", "0o77i32", types.TypeInt32, 63},
		{"Binary Int16", "0b1010i16", types.TypeInt16, 10},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tkn := tokenizer.NewTokenizer("test.lin", []byte(test.input))
			tokens := collectTokens(t, tkn)
			
			p := NewParser(tkn, tokens)
			ast, err := p.Parse()
			require.NoError(t, err)
			require.NotNil(t, ast)
			require.NotNil(t, ast.Root)
			
			lit, ok := ast.Root.(*IntegerLiteral)
			require.True(t, ok, "Expected IntegerLiteral, got %T", ast.Root)
			assert.Equal(t, test.value, lit.Value, "Value mismatch")
			assert.Equal(t, test.expected, lit.Type, "Type mismatch")
		})
	}
}

func TestParseIntegerLiteralWithUnderscores(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int64
		typ      types.Type
	}{
		{"Decimal with underscores", "1_000_000i64", 1000000, types.TypeInt64},
		{"Hex with underscores", "0xFF_FFi32", 65535, types.TypeInt32},
		{"Binary with underscores", "0b1010_1010i16", 170, types.TypeInt16},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tkn := tokenizer.NewTokenizer("test.lin", []byte(test.input))
			tokens := collectTokens(t, tkn)
			
			p := NewParser(tkn, tokens)
			ast, err := p.Parse()
			require.NoError(t, err)
			require.NotNil(t, ast.Root)
			
			lit, ok := ast.Root.(*IntegerLiteral)
			require.True(t, ok)
			assert.Equal(t, test.expected, lit.Value)
			assert.Equal(t, test.typ, lit.Type)
		})
	}
}


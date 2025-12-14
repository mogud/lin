package lir

import (
	"fmt"
)

// ExampleLIR demonstrates how to build a simple LIR function.
func ExampleLIR() {
	// Create a new LIR instance
	lir := NewLIR()

	// Create a function: fn add(x: i64, y: i64) -> i64
	fn := NewFunction("add", TypeInt64)
	fn.AddParameter("x", TypeInt64)
	fn.AddParameter("y", TypeInt64)

	// Build the function body using Builder
	builder := NewBuilder(fn, fn.EntryBlock)

	// Get parameter values
	x := NewValueRef(fn.Params[0].ID, TypeInt64)
	y := NewValueRef(fn.Params[1].ID, TypeInt64)

	// Add them: v0 = add x, y
	result := builder.Add(x, y, TypeInt64)

	// Return the result: return v0
	builder.Return(result)

	// Add function to LIR
	lir.AddFunction(fn)

	// Print the LIR
	fmt.Println(lir.String())

	// Output:
	// fn add(x: Int64, y: Int64) -> Int64 {
	// bb0 entry:
	//   v2 = add v0, v1
	//   return v2
	// }
}

// ExampleFunction_controlFlow demonstrates LIR with control flow (if-else).
func ExampleFunction_controlFlow() {
	lir := NewLIR()

	// fn max(x: i64, y: i64) -> i64
	fn := NewFunction("max", TypeInt64)
	fn.AddParameter("x", TypeInt64)
	fn.AddParameter("y", TypeInt64)

	// Entry block: compare x > y
	entry := fn.EntryBlock
	builder := NewBuilder(fn, entry)

	x := NewValueRef(fn.Params[0].ID, TypeInt64)
	y := NewValueRef(fn.Params[1].ID, TypeInt64)

	// v0 = gt x, y
	cond := builder.Gt(x, y, TypeBool)

	// Create then and else blocks
	thenBlock := fn.NewBlock("then")
	elseBlock := fn.NewBlock("else")
	mergeBlock := fn.NewBlock("merge")

	// Jump if condition
	builder.JumpIf(cond, thenBlock, elseBlock)

	// Then block: return x
	thenBuilder := NewBuilder(fn, thenBlock)
	thenBuilder.Jump(mergeBlock)

	// Else block: return y
	elseBuilder := NewBuilder(fn, elseBlock)
	elseBuilder.Jump(mergeBlock)

	// Merge block: phi node
	mergeBuilder := NewBuilder(fn, mergeBlock)
	phiResult := mergeBuilder.Phi(TypeInt64, []*ValueRef{x, y}, []*BasicBlock{thenBlock, elseBlock})
	mergeBuilder.Return(phiResult)

	lir.AddFunction(fn)
	fmt.Println(lir.String())
}

// ExampleFunction_arithmetic demonstrates arithmetic operations.
func ExampleFunction_arithmetic() {
	lir := NewLIR()

	// fn compute(a: i64, b: i64, c: i64) -> i64
	fn := NewFunction("compute", TypeInt64)
	fn.AddParameter("a", TypeInt64)
	fn.AddParameter("b", TypeInt64)
	fn.AddParameter("c", TypeInt64)

	builder := NewBuilder(fn, fn.EntryBlock)

	a := NewValueRef(fn.Params[0].ID, TypeInt64)
	b := NewValueRef(fn.Params[1].ID, TypeInt64)
	c := NewValueRef(fn.Params[2].ID, TypeInt64)

	// v0 = mul a, b    (a * b)
	mulResult := builder.Mul(a, b, TypeInt64)

	// v1 = add v0, c   (a * b + c)
	addResult := builder.Add(mulResult, c, TypeInt64)

	// return v1
	builder.Return(addResult)

	lir.AddFunction(fn)
	fmt.Println(lir.String())
}

package env

import (
	"fmt"
)

// Env represents a compilation environment that manages symbol bindings and scopes.
// It supports nested scopes for proper variable shadowing and name resolution.
type Env struct {
	parent   *Env
	bindings map[string]interface{}
}

// NewEnv creates a new top-level environment.
func NewEnv() *Env {
	return &Env{
		parent:   nil,
		bindings: make(map[string]interface{}),
	}
}

// NewChildEnv creates a new child environment with the given parent.
// This is used for nested scopes (e.g., inside functions, blocks).
func NewChildEnv(parent *Env) *Env {
	return &Env{
		parent:   parent,
		bindings: make(map[string]interface{}),
	}
}

// Bind binds a name to a value in the current environment.
// If the name already exists in the current scope, it will be shadowed.
func (e *Env) Bind(name string, value interface{}) {
	e.bindings[name] = value
}

// Lookup looks up a name in the environment, starting from the current scope
// and walking up through parent scopes until found or the top level is reached.
// Returns the value and true if found, nil and false otherwise.
func (e *Env) Lookup(name string) (interface{}, bool) {
	// Check current scope
	if value, ok := e.bindings[name]; ok {
		return value, true
	}

	// Check parent scopes
	if e.parent != nil {
		return e.parent.Lookup(name)
	}

	// Not found
	return nil, false
}

// LookupLocal looks up a name only in the current scope, without checking parent scopes.
// Returns the value and true if found in current scope, nil and false otherwise.
func (e *Env) LookupLocal(name string) (interface{}, bool) {
	value, ok := e.bindings[name]
	return value, ok
}

// Has checks if a name exists in the current environment (including parent scopes).
func (e *Env) Has(name string) bool {
	_, ok := e.Lookup(name)
	return ok
}

// HasLocal checks if a name exists only in the current scope.
func (e *Env) HasLocal(name string) bool {
	_, ok := e.bindings[name]
	return ok
}

// Remove removes a binding from the current scope.
// Note: This only removes from the current scope, not from parent scopes.
func (e *Env) Remove(name string) {
	delete(e.bindings, name)
}

// Clear clears all bindings in the current scope.
func (e *Env) Clear() {
	e.bindings = make(map[string]interface{})
}

// Parent returns the parent environment, or nil if this is a top-level environment.
func (e *Env) Parent() *Env {
	return e.parent
}

// IsTopLevel returns true if this is a top-level environment (no parent).
func (e *Env) IsTopLevel() bool {
	return e.parent == nil
}

// Depth returns the depth of the environment hierarchy.
// Top-level environment has depth 0.
func (e *Env) Depth() int {
	if e.parent == nil {
		return 0
	}
	return e.parent.Depth() + 1
}

// Count returns the number of bindings in the current scope.
func (e *Env) Count() int {
	return len(e.bindings)
}

// Keys returns all binding names in the current scope.
func (e *Env) Keys() []string {
	keys := make([]string, 0, len(e.bindings))
	for k := range e.bindings {
		keys = append(keys, k)
	}
	return keys
}

// String returns a string representation of the environment for debugging.
func (e *Env) String() string {
	if e.IsTopLevel() {
		return fmt.Sprintf("Env{top-level, bindings: %d}", len(e.bindings))
	}
	return fmt.Sprintf("Env{depth: %d, bindings: %d}", e.Depth(), len(e.bindings))
}

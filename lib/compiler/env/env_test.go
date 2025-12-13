package env

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEnv(t *testing.T) {
	env := NewEnv()
	require.NotNil(t, env)
	assert.True(t, env.IsTopLevel())
	assert.Equal(t, 0, env.Depth())
	assert.Equal(t, 0, env.Count())
	assert.Nil(t, env.Parent())
}

func TestBindAndLookup(t *testing.T) {
	env := NewEnv()
	
	// Bind a value
	env.Bind("x", 42)
	
	// Lookup should find it
	value, ok := env.Lookup("x")
	require.True(t, ok)
	assert.Equal(t, 42, value)
	
	// LookupLocal should also find it
	value, ok = env.LookupLocal("x")
	require.True(t, ok)
	assert.Equal(t, 42, value)
	
	// Has should return true
	assert.True(t, env.Has("x"))
	assert.True(t, env.HasLocal("x"))
}

func TestLookupNotFound(t *testing.T) {
	env := NewEnv()
	
	// Lookup non-existent name
	value, ok := env.Lookup("nonexistent")
	assert.False(t, ok)
	assert.Nil(t, value)
	
	assert.False(t, env.Has("nonexistent"))
	assert.False(t, env.HasLocal("nonexistent"))
}

func TestNestedScopes(t *testing.T) {
	// Create parent environment
	parent := NewEnv()
	parent.Bind("x", 10)
	parent.Bind("y", 20)
	
	// Create child environment
	child := NewChildEnv(parent)
	child.Bind("z", 30)
	
	// Child should see parent's bindings
	value, ok := child.Lookup("x")
	require.True(t, ok)
	assert.Equal(t, 10, value)
	
	value, ok = child.Lookup("y")
	require.True(t, ok)
	assert.Equal(t, 20, value)
	
	// Child should see its own bindings
	value, ok = child.Lookup("z")
	require.True(t, ok)
	assert.Equal(t, 30, value)
	
	// Parent should not see child's bindings
	value, ok = parent.Lookup("z")
	assert.False(t, ok)
	assert.Nil(t, value)
}

func TestVariableShadowing(t *testing.T) {
	// Create parent environment
	parent := NewEnv()
	parent.Bind("x", 10)
	
	// Create child environment
	child := NewChildEnv(parent)
	child.Bind("x", 20) // Shadow parent's x
	
	// Child should see its own value
	value, ok := child.Lookup("x")
	require.True(t, ok)
	assert.Equal(t, 20, value)
	
	// Child's LookupLocal should see its own value
	value, ok = child.LookupLocal("x")
	require.True(t, ok)
	assert.Equal(t, 20, value)
	
	// Parent should still see its own value
	value, ok = parent.Lookup("x")
	require.True(t, ok)
	assert.Equal(t, 10, value)
}

func TestLookupLocal(t *testing.T) {
	// Create parent environment
	parent := NewEnv()
	parent.Bind("x", 10)
	
	// Create child environment
	child := NewChildEnv(parent)
	
	// LookupLocal should not find parent's bindings
	value, ok := child.LookupLocal("x")
	assert.False(t, ok)
	assert.Nil(t, value)
	
	// But Lookup should find it
	value, ok = child.Lookup("x")
	require.True(t, ok)
	assert.Equal(t, 10, value)
}

func TestRemove(t *testing.T) {
	env := NewEnv()
	env.Bind("x", 10)
	env.Bind("y", 20)
	
	// Remove x
	env.Remove("x")
	
	// x should not be found
	assert.False(t, env.Has("x"))
	
	// y should still be there
	assert.True(t, env.Has("y"))
}

func TestClear(t *testing.T) {
	env := NewEnv()
	env.Bind("x", 10)
	env.Bind("y", 20)
	
	assert.Equal(t, 2, env.Count())
	
	env.Clear()
	
	assert.Equal(t, 0, env.Count())
	assert.False(t, env.Has("x"))
	assert.False(t, env.Has("y"))
}

func TestDepth(t *testing.T) {
	// Top level
	env0 := NewEnv()
	assert.Equal(t, 0, env0.Depth())
	
	// First level
	env1 := NewChildEnv(env0)
	assert.Equal(t, 1, env1.Depth())
	
	// Second level
	env2 := NewChildEnv(env1)
	assert.Equal(t, 2, env2.Depth())
	
	// Third level
	env3 := NewChildEnv(env2)
	assert.Equal(t, 3, env3.Depth())
}

func TestKeys(t *testing.T) {
	env := NewEnv()
	env.Bind("x", 10)
	env.Bind("y", 20)
	env.Bind("z", 30)
	
	keys := env.Keys()
	assert.Len(t, keys, 3)
	
	// Check that all keys are present
	keyMap := make(map[string]bool)
	for _, k := range keys {
		keyMap[k] = true
	}
	
	assert.True(t, keyMap["x"])
	assert.True(t, keyMap["y"])
	assert.True(t, keyMap["z"])
}

func TestString(t *testing.T) {
	env := NewEnv()
	str := env.String()
	assert.Contains(t, str, "top-level")
	
	child := NewChildEnv(env)
	str = child.String()
	assert.Contains(t, str, "depth: 1")
}

func TestMultipleNestedScopes(t *testing.T) {
	// Create a chain of environments
	env0 := NewEnv()
	env0.Bind("a", 1)
	
	env1 := NewChildEnv(env0)
	env1.Bind("b", 2)
	
	env2 := NewChildEnv(env1)
	env2.Bind("c", 3)
	
	// Each level should see all previous levels
	assert.True(t, env2.Has("a"))
	assert.True(t, env2.Has("b"))
	assert.True(t, env2.Has("c"))
	
	// But only its own in local scope
	assert.False(t, env2.HasLocal("a"))
	assert.False(t, env2.HasLocal("b"))
	assert.True(t, env2.HasLocal("c"))
}


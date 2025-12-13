package container_test

import (
	"github.com/mogud/lin/lib/container"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewLinkedList(t *testing.T) {
	list := container.NewLinkedList[int]()
	assert.NotNil(t, list, "NewLinkedList should return a non-nil LinkedList")
	assert.Zero(t, list.GetLength(), "NewLinkedList should initialize length to 0")
	assert.Nil(t, list.GetFirst(), "NewLinkedList should initialize head to nil")
	assert.Nil(t, list.GetLast(), "NewLinkedList should initialize tail to nil")
}

func TestGetLength_EmptyList(t *testing.T) {
	list := container.NewLinkedList[int]()
	assert.Equal(t, 0, list.GetLength(), "Empty list should have length 0")
}

func TestGetLength_NonEmptyList(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(2)
	assert.Equal(t, 2, list.GetLength(), "GetLength should return the correct length")
}

func TestGetFirst_EmptyList(t *testing.T) {
	list := container.NewLinkedList[int]()
	assert.Nil(t, list.GetFirst(), "GetFirst should return nil for empty list")
}

func TestGetFirst_NonEmptyList(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(2)
	list.AddFirst(1)
	firstNode := list.GetFirst()
	assert.NotNil(t, firstNode, "GetFirst should return a non-nil node")
	assert.Equal(t, 1, firstNode.Get(), "GetFirst should return the first node with the correct value")
}

func TestGetLast_EmptyList(t *testing.T) {
	list := container.NewLinkedList[int]()
	assert.Nil(t, list.GetLast(), "GetLast should return nil for empty list")
}

func TestGetLast_NonEmptyList(t *testing.T) {
	list := container.NewLinkedList[int]()
	last := list.AddLast(2)
	list.AddBefore(last, 1)
	lastNode := list.GetLast()
	assert.NotNil(t, lastNode, "GetLast should return a non-nil node")
	assert.Equal(t, 2, lastNode.Get(), "GetLast should return the last node with the correct value")
	assert.Equal(t, 1, lastNode.GetPrev().Get())
}

func TestAddLast_FirstElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	node := list.AddLast(5)
	assert.NotNil(t, node, "AddLast should return a non-nil node")
	assert.Equal(t, 5, node.Get(), "AddLast should return the node with the correct value")
	assert.Equal(t, 1, list.GetLength(), "AddLast should increase the length by 1")
	assert.Same(t, node, list.GetFirst(), "First node should be the newly added node")
	assert.Same(t, node, list.GetLast(), "Last node should be the newly added node")
}

func TestAddLast_MultipleElements(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(2)
	list.AddLast(3)
	
	assert.Equal(t, 3, list.GetLength(), "List should have 3 elements")
	assert.Equal(t, 1, list.GetFirst().Get(), "First element should be 1")
	assert.Equal(t, 3, list.GetLast().Get(), "Last element should be 3")
	
	// Check the order of elements
	assert.Equal(t, 1, list.GetFirst().Get())
	assert.Equal(t, 2, list.GetFirst().GetNext().Get())
	assert.Equal(t, 3, list.GetFirst().GetNext().GetNext().Get())
}

func TestAddFirst_FirstElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	node := list.AddFirst(5)
	assert.NotNil(t, node, "AddFirst should return a non-nil node")
	assert.Equal(t, 5, node.Get(), "AddFirst should return the node with the correct value")
	assert.Equal(t, 1, list.GetLength(), "AddFirst should increase the length by 1")
	assert.Same(t, node, list.GetFirst(), "First node should be the newly added node")
	assert.Same(t, node, list.GetLast(), "Last node should be the newly added node")
}

func TestAddFirst_MultipleElements(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddFirst(1)
	list.AddFirst(2)
	list.AddFirst(3)
	
	assert.Equal(t, 3, list.GetLength(), "List should have 3 elements")
	assert.Equal(t, 3, list.GetFirst().Get(), "First element should be 3")
	assert.Equal(t, 1, list.GetLast().Get(), "Last element should be 1")
	
	// Check the order of elements
	assert.Equal(t, 3, list.GetFirst().Get())
	assert.Equal(t, 2, list.GetFirst().GetNext().Get())
	assert.Equal(t, 1, list.GetFirst().GetNext().GetNext().Get())
}

func TestAddBefore_FirstElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	initialNode := list.AddLast(1)
	newNode := list.AddBefore(initialNode, 0)
	
	assert.Equal(t, 2, list.GetLength(), "List should have 2 elements")
	assert.Equal(t, 0, list.GetFirst().Get(), "First element should be 0")
	assert.Equal(t, 1, list.GetLast().Get(), "Last element should be 1")
	assert.Same(t, newNode, list.GetFirst(), "New node should be the first node")
}

func TestAddBefore_MiddleElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(3)
	middleNode := list.GetLast()
	
	newNode := list.AddBefore(middleNode, 2)
	
	assert.Equal(t, 3, list.GetLength(), "List should have 3 elements")
	assert.Equal(t, 1, list.GetFirst().Get(), "First element should be 1")
	assert.Equal(t, 3, list.GetLast().Get(), "Last element should be 3")
	assert.Equal(t, 2, newNode.Get(), "New node should have value 2")
	
	// Check the order of elements
	assert.Equal(t, 1, list.GetFirst().Get())
	assert.Equal(t, 2, list.GetFirst().GetNext().Get())
	assert.Equal(t, 3, list.GetFirst().GetNext().GetNext().Get())
}

func TestAddAfter_LastElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	initialNode := list.AddLast(1)
	newNode := list.AddAfter(initialNode, 2)
	
	assert.Equal(t, 2, list.GetLength(), "List should have 2 elements")
	assert.Equal(t, 1, list.GetFirst().Get(), "First element should be 1")
	assert.Equal(t, 2, list.GetLast().Get(), "Last element should be 2")
	assert.Same(t, newNode, list.GetLast(), "New node should be the last node")
}

func TestAddAfter_MiddleElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(3)
	middleNode := list.GetFirst()
	
	newNode := list.AddAfter(middleNode, 2)
	
	assert.Equal(t, 3, list.GetLength(), "List should have 3 elements")
	assert.Equal(t, 1, list.GetFirst().Get(), "First element should be 1")
	assert.Equal(t, 3, list.GetLast().Get(), "Last element should be 3")
	assert.Equal(t, 2, newNode.Get(), "New node should have value 2")
	
	// Check the order of elements
	assert.Equal(t, 1, list.GetFirst().Get())
	assert.Equal(t, 2, list.GetFirst().GetNext().Get())
	assert.Equal(t, 3, list.GetFirst().GetNext().GetNext().Get())
}

func TestRemove_FirstElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(2)
	list.AddLast(3)
	
	list.Remove(list.GetFirst())
	
	assert.Equal(t, 2, list.GetLength(), "List should have 2 elements after removal")
	assert.Equal(t, 2, list.GetFirst().Get(), "First element should be 2")
	assert.Equal(t, 3, list.GetLast().Get(), "Last element should be 3")
}

func TestRemove_LastElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(2)
	list.AddLast(3)
	
	list.Remove(list.GetLast())
	
	assert.Equal(t, 2, list.GetLength(), "List should have 2 elements after removal")
	assert.Equal(t, 1, list.GetFirst().Get(), "First element should be 1")
	assert.Equal(t, 2, list.GetLast().Get(), "Last element should be 2")
}

func TestRemove_MiddleElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(2)
	list.AddLast(3)
	middleNode := list.GetFirst().GetNext()
	
	list.Remove(middleNode)
	
	assert.Equal(t, 2, list.GetLength(), "List should have 2 elements after removal")
	assert.Equal(t, 1, list.GetFirst().Get(), "First element should be 1")
	assert.Equal(t, 3, list.GetLast().Get(), "Last element should be 3")
	assert.Equal(t, 3, list.GetFirst().GetNext().Get(), "Second element should be 3")
}

func TestRemove_SoleElement(t *testing.T) {
	list := container.NewLinkedList[int]()
	soleNode := list.AddLast(1)
	
	list.Remove(soleNode)
	
	assert.Equal(t, 0, list.GetLength(), "List should be empty after removing the sole element")
	assert.Nil(t, list.GetFirst(), "First should be nil for empty list")
	assert.Nil(t, list.GetLast(), "Last should be nil for empty list")
}

func TestClear(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(2)
	list.AddLast(3)
	
	list.Clear()
	
	assert.Equal(t, 0, list.GetLength(), "List should be empty after clearing")
	assert.Nil(t, list.GetFirst(), "First should be nil for empty list")
	assert.Nil(t, list.GetLast(), "Last should be nil for empty list")
}


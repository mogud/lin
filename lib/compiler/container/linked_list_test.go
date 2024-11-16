package container_test

import (
	"lin/lib/compiler/container"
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

func TestGetLength(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(2)
	assert.Equal(t, 2, list.GetLength(), "GetLength should return the correct length")
}

func TestGetFirst(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(2)
	list.AddFirst(1)
	firstNode := list.GetFirst()
	assert.NotNil(t, firstNode, "GetFirst should return a non-nil node")
	assert.Equal(t, 1, firstNode.Get(), "GetFirst should return the first node with the correct value")
}

func TestGetLast(t *testing.T) {
	list := container.NewLinkedList[int]()
	last := list.AddLast(2)
	list.AddBefore(last, 1)
	lastNode := list.GetLast()
	assert.NotNil(t, lastNode, "GetLast should return a non-nil node")
	assert.Equal(t, 2, lastNode.Get(), "GetLast should return the last node with the correct value")
	assert.Equal(t, 1, lastNode.GetPrev().Get())
}

func TestAddLast(t *testing.T) {
	list := container.NewLinkedList[int]()
	node := list.AddLast(5)
	assert.NotNil(t, node, "AddLast should return a non-nil node")
	assert.Equal(t, 5, node.Get(), "AddLast should return the node with the correct value")
	assert.Equal(t, 1, list.GetLength(), "AddLast should increase the length by 1")
}

func TestAddFirst(t *testing.T) {
	list := container.NewLinkedList[int]()
	node := list.AddFirst(5)
	assert.NotNil(t, node, "AddFirst should return a non-nil node")
	assert.Equal(t, 5, node.Get(), "AddFirst should return the node with the correct value")
	assert.Equal(t, 1, list.GetLength(), "AddFirst should increase the length by 1")
}

func TestAddBefore(t *testing.T) {
	list := container.NewLinkedList[int]()
	last := list.AddLast(1)
	list.AddAfter(last, 2)
	node := list.GetFirst().GetNext()
	newNode := list.AddBefore(node, 3)
	assert.NotNil(t, newNode, "AddBefore should return a non-nil node")
	assert.Equal(t, 3, newNode.Get(), "AddBefore should return the node with the correct value")
	assert.Equal(t, 3, list.GetLength(), "AddBefore should increase the length by 1")
	assert.Equal(t, 3, list.GetFirst().GetNext().Get(), "AddBefore should insert the node before the specified node")
}

func TestAddAfter(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddFirst(1)
	list.AddLast(2)
	node := list.GetFirst()
	newNode := list.AddAfter(node, 3)
	assert.NotNil(t, newNode, "AddAfter should return a non-nil node")
	assert.Equal(t, 3, newNode.Get(), "AddAfter should return the node with the correct value")
	assert.Equal(t, 3, list.GetLength(), "AddAfter should increase the length by 1")
	assert.Equal(t, 3, list.GetFirst().GetNext().Get(), "AddAfter should insert the node after the specified node")
}

func TestRemove(t *testing.T) {
	list := container.NewLinkedList[int]()
	list.AddLast(1)
	list.AddLast(2)
	list.AddLast(3)
	list.AddLast(4)

	list.Remove(list.GetFirst())
	assert.Equal(t, 2, list.GetFirst().Get())
	assert.Equal(t, 3, list.GetFirst().GetNext().Get())
	assert.Equal(t, 4, list.GetLast().Get())
	assert.Equal(t, 3, list.GetLength())

	list.Remove(list.GetFirst().GetNext())
	assert.Equal(t, 2, list.GetFirst().Get())
	assert.Equal(t, 4, list.GetFirst().GetNext().Get())
	assert.Equal(t, 4, list.GetLast().Get())
	assert.Equal(t, 2, list.GetLength())

	list.Remove(list.GetLast())
	assert.Equal(t, 2, list.GetFirst().Get())
	assert.Equal(t, 2, list.GetLast().Get())
	assert.Equal(t, 1, list.GetLength())
}

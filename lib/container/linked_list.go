package container

type LinkedList[T any] struct {
	length int
	head   *LinkedListNode[T]
	tail   *LinkedListNode[T]
}

func NewLinkedList[T any]() *LinkedList[T] {
	return &LinkedList[T]{}
}

func (ss *LinkedList[T]) GetLength() int {
	return ss.length
}

func (ss *LinkedList[T]) GetFirst() *LinkedListNode[T] {
	return ss.head
}

func (ss *LinkedList[T]) GetLast() *LinkedListNode[T] {
	return ss.tail
}

func (ss *LinkedList[T]) AddLast(value T) *LinkedListNode[T] {
	node := &LinkedListNode[T]{
		data: value,
		prev: ss.tail,
	}

	if ss.head == nil {
		ss.head = node
		ss.tail = node
	} else {
		ss.tail.next = node
		ss.tail = node
	}
	ss.length++
	return node
}

func (ss *LinkedList[T]) AddFirst(value T) *LinkedListNode[T] {
	node := &LinkedListNode[T]{
		data: value,
		next: ss.head,
	}

	if ss.tail == nil {
		ss.head = node
		ss.tail = node
	} else {
		ss.head.prev = node
		ss.head = node
	}
	ss.length++
	return node
}

func (ss *LinkedList[T]) AddBefore(node *LinkedListNode[T], value T) *LinkedListNode[T] {
	newNode := &LinkedListNode[T]{
		data: value,
		next: node,
		prev: node.prev,
	}

	if node.prev != nil {
		node.prev.next = newNode
	} else {
		ss.head = newNode
	}

	node.prev = newNode
	ss.length++
	return newNode
}

func (ss *LinkedList[T]) AddAfter(node *LinkedListNode[T], value T) *LinkedListNode[T] {
	newNode := &LinkedListNode[T]{
		data: value,
		next: node.next,
		prev: node,
	}

	if node.next != nil {
		node.next.prev = newNode
	} else {
		ss.tail = newNode
	}

	node.next = newNode
	ss.length++
	return newNode
}

func (ss *LinkedList[T]) Remove(node *LinkedListNode[T]) {
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		ss.head = node.next
	}

	if node.next != nil {
		node.next.prev = node.prev
	} else {
		ss.tail = node.prev
	}

	ss.length--
}

func (ss *LinkedList[T]) Clear() {
	ss.head = nil
	ss.tail = nil
	ss.length = 0
}

type LinkedListNode[T any] struct {
	data T
	prev *LinkedListNode[T]
	next *LinkedListNode[T]
}

func (ss *LinkedListNode[T]) Get() T {
	return ss.data
}

func (ss *LinkedListNode[T]) GetNext() *LinkedListNode[T] {
	return ss.next
}

func (ss *LinkedListNode[T]) GetPrev() *LinkedListNode[T] {
	return ss.prev
}


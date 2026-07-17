package main

type DoublyLinkedList[T any] struct {
	left  *DoublyLinkedListNode[T]
	right *DoublyLinkedListNode[T]
	size  int
}

type DoublyLinkedListNode[T any] struct {
	value T
	left  *DoublyLinkedListNode[T]
	right *DoublyLinkedListNode[T]
}

func (l *DoublyLinkedList[T]) Append(value T) {
	node := DoublyLinkedListNode[T]{
		value: value,
	}

	if l.left == nil && l.right == nil {
		l.left = &node
		l.right = &node
		l.size++

		return
	}

	right := l.right

	node.left = right
	right.right = &node
	l.right = &node
	l.size++
}

func (l *DoublyLinkedList[T]) Prepend(value T) {
	node := DoublyLinkedListNode[T]{
		value: value,
	}

	if l.left == nil && l.right == nil {
		l.left = &node
		l.right = &node
		l.size++

		return
	}

	left := l.left

	node.right = left
	left.left = &node
	l.left = &node
	l.size++
}

func (l *DoublyLinkedList[T]) AppendAtIndex(index int, value T) error {
	previousNode, err := l.nodeAtIndex(index)

	if err != nil {
		return err
	}

	node := DoublyLinkedListNode[T]{
		value: value,
		left:  previousNode,
	}

	if previousNode.right != nil {
		node.right = previousNode.right
	}

	previousNode.right = &node

	if previousNode == l.right {
		l.right = &node
	}

	l.size++

	return nil
}

func (l *DoublyLinkedList[T]) PrependAtIndex(index int, value T) error {
	previousNode, err := l.nodeAtIndex(index)

	if err != nil {
		return err
	}

	node := DoublyLinkedListNode[T]{
		value: value,
		right: previousNode,
	}

	if previousNode.left != nil {
		node.left = previousNode.left
	}

	previousNode.left = &node

	if previousNode == l.left {
		l.left = &node
	}

	l.size++

	return nil
}

func (l *DoublyLinkedList[T]) PopFirst() (T, error) {
	if l.left == nil && l.right == nil {
		var zero T

		return zero, ErrEmptyLinkedList
	}

	if l.left == nil {
		var zero T

		return zero, ErrIndexOutOfRange
	}

	node := l.left

	if node.right != nil {
		node.right.left = nil
		l.left = node.right
	} else {
		l.left = nil
		l.right = nil
	}

	l.size--

	return node.value, nil
}

func (l *DoublyLinkedList[T]) PopLast() (T, error) {
	if l.left == nil && l.right == nil {
		var zero T

		return zero, ErrEmptyLinkedList
	}

	if l.right == nil {
		var zero T

		return zero, ErrIndexOutOfRange
	}

	node := l.right

	if node.left != nil {
		node.left.left = nil
		l.right = node.left
	} else {
		l.left = nil
		l.right = nil
	}

	l.size--

	return node.value, nil
}

func (l *DoublyLinkedList[T]) PopIndex(index int) (T, error) {
	node, err := l.nodeAtIndex(index)

	if err != nil {
		var zero T

		return zero, err
	}

	left := node.left
	right := node.right

	if left == nil && right == nil {
		l.left = nil
		l.right = nil
		l.size--

		return node.value, nil
	}

	if left != nil {
		left.right = right.left
	}

	if right != nil {
		right.left = left.right
	}

	l.size--

	return node.value, nil
}

func (l *DoublyLinkedList[T]) First() (T, error) {
	if l.left == nil && l.right == nil {
		var zero T

		return zero, ErrEmptyLinkedList
	}

	if l.left == nil {
		var zero T

		return zero, ErrIndexOutOfRange
	}

	return l.left.value, nil
}

func (l *DoublyLinkedList[T]) Last() (T, error) {
	if l.left == nil && l.right == nil {
		var zero T

		return zero, ErrEmptyLinkedList
	}

	if l.right == nil {
		var zero T

		return zero, ErrIndexOutOfRange
	}

	return l.right.value, nil
}

func (l *DoublyLinkedList[T]) Index(index int) (T, error) {
	node, err := l.nodeAtIndex(index)

	if err != nil {
		var zero T

		return zero, err
	}

	return node.value, nil
}

func (l *DoublyLinkedList[T]) nodeAtIndex(index int) (*DoublyLinkedListNode[T], error) {
	if l.left == nil && l.right == nil {
		return nil, ErrEmptyLinkedList
	}

	if index < 0 || index > l.size-1 {
		return nil, ErrIndexOutOfRange
	}

	var cursor *DoublyLinkedListNode[T]
	var i int

	// Small optimization here allows us to cut some entries
	if index <= l.size-index {
		cursor = l.left
		i = 0
	} else {
		cursor = l.right
		i = l.size - 1
	}

	for {
		if i == index {
			return cursor, nil
		}

		if index <= l.size-index {
			if cursor.right == nil {
				return nil, ErrIndexOutOfRange
			}

			cursor = cursor.right
		} else {
			if cursor.left == nil {
				return nil, ErrIndexOutOfRange
			}

			cursor = cursor.left
		}

		i++
	}
}

func (l *DoublyLinkedList[T]) Find(equal func(value T) bool) (T, error) {
	if l.left == nil && l.right == nil {
		var zero T

		return zero, ErrEmptyLinkedList
	}

	cursor := l.left

	for {
		if equal(cursor.value) {
			return cursor.value, nil
		}

		if cursor.right == nil {
			var zero T

			return zero, ErrNotFound
		}

		cursor = cursor.right
	}
}

func (l *DoublyLinkedList[T]) Size() int {
	return l.size
}

package main

import "errors"

var (
	ErrEmptyLinkedList = errors.New("linked list have no nodes")
	ErrIndexOutOfRange = errors.New("provided index out of range")
	ErrNotFound        = errors.New("value not found")
)

type LinkedList[T any] struct {
	start *linkedListNode[T]
	end   *linkedListNode[T]
	size  int
}

type linkedListNode[T any] struct {
	value T
	next  *linkedListNode[T]
}

func (l *LinkedList[T]) First() (T, error) {
	if l.start == nil && l.end == nil {
		var zero T

		return zero, ErrEmptyLinkedList
	}

	if l.start == nil {
		return l.end.value, nil
	}

	return l.start.value, nil
}

func (l *LinkedList[T]) Last() (T, error) {
	if l.start == nil && l.end == nil {
		var zero T

		return zero, ErrEmptyLinkedList
	}

	if l.end == nil {
		return l.start.value, nil
	}

	return l.end.value, nil
}

func (l *LinkedList[T]) Pop() (T, error) {
	if l.start == nil && l.end == nil {
		var zero T

		return zero, ErrEmptyLinkedList
	}

	if l.start == l.end {
		value := l.start

		l.start = nil
		l.end = nil
		l.size--

		return value.value, nil
	}

	if l.end == nil {
		panic("logic err")
	}

	end := l.end

	previous := l.start
	current := l.start

	for {
		if previous == current {
			current = current.next

			continue
		}

		if current == end || current.next == nil {
			l.end = previous
			l.size--

			return current.value, nil
		}

		current = current.next
	}
}

func (l *LinkedList[T]) Push(value T) {
	if l.start == nil && l.end == nil {
		node := linkedListNode[T]{
			value: value,
			next:  nil,
		}

		l.start = &node
		l.end = &node

		l.size++

		return
	}

	previous := l.end

	node := linkedListNode[T]{
		value: value,
		next:  nil,
	}

	previous.next = &node
	l.end = &node
	l.size++
}

func (l *LinkedList[T]) Index(i int) (T, error) {
	index := 0

	current := l.start

	for {
		if current == nil {
			var zero T

			return zero, ErrIndexOutOfRange
		}

		if index == i {
			return current.value, nil
		}

		index++
		current = current.next
	}
}

func (l *LinkedList[T]) Find(eq func(a T) bool) (T, error) {
	current := l.start

	for {
		if current == nil {
			var zero T

			return zero, ErrNotFound
		}

		if eq(current.value) {
			return current.value, nil
		}

		current = current.next
	}
}

func (l *LinkedList[T]) Size() int {
	return l.size
}

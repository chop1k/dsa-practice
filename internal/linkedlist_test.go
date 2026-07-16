package main

import (
	"errors"
	"testing"
)

func newListWithValues(t *testing.T, values ...int) *LinkedList[int] {
	t.Helper()

	l := &LinkedList[int]{}
	for _, v := range values {
		l.Push(v)
	}

	return l
}

func TestLinkedList_First(t *testing.T) {
	t.Run("empty list returns error", func(t *testing.T) {
		l := &LinkedList[int]{}

		_, err := l.First()
		if !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList, got %v", err)
		}
	})

	t.Run("single element", func(t *testing.T) {
		l := newListWithValues(t, 42)

		got, err := l.First()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
	})

	t.Run("multiple elements returns head", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3)

		got, err := l.First()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 1 {
			t.Fatalf("expected 1, got %d", got)
		}
	})
}

func TestLinkedList_Last(t *testing.T) {
	t.Run("empty list returns error", func(t *testing.T) {
		l := &LinkedList[int]{}

		_, err := l.Last()
		if !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList, got %v", err)
		}
	})

	t.Run("single element", func(t *testing.T) {
		l := newListWithValues(t, 42)

		got, err := l.Last()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
	})

	t.Run("multiple elements returns tail", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3)

		got, err := l.Last()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 3 {
			t.Fatalf("expected 3, got %d", got)
		}
	})
}

func TestLinkedList_Push(t *testing.T) {
	t.Run("push into empty list sets start and end", func(t *testing.T) {
		l := &LinkedList[int]{}

		l.Push(10)

		first, _ := l.First()
		last, _ := l.Last()

		if first != 10 || last != 10 {
			t.Fatalf("expected start and end to both be 10, got first=%d last=%d", first, last)
		}
		if l.Size() != 1 {
			t.Fatalf("expected size 1, got %d", l.Size())
		}
	})

	t.Run("pushed values preserve insertion order", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3, 4)

		for i, want := range []int{1, 2, 3, 4} {
			got, err := l.Index(i)
			if err != nil {
				t.Fatalf("Index(%d) unexpected error: %v", i, err)
			}
			if got != want {
				t.Fatalf("Index(%d) = %d, want %d", i, got, want)
			}
		}
	})

	t.Run("increments size", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3)

		if l.Size() != 3 {
			t.Fatalf("expected size 3, got %d", l.Size())
		}
	})

	t.Run("works with struct type", func(t *testing.T) {
		type point struct{ x, y int }

		l := &LinkedList[point]{}
		l.Push(point{1, 2})

		got, err := l.First()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != (point{1, 2}) {
			t.Fatalf("expected {1 2}, got %+v", got)
		}
	})
}

func TestLinkedList_Pop(t *testing.T) {
	t.Run("empty list returns error", func(t *testing.T) {
		l := &LinkedList[int]{}

		_, err := l.Pop()
		if !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList, got %v", err)
		}
	})

	t.Run("single element empties the list", func(t *testing.T) {
		l := newListWithValues(t, 99)

		got, err := l.Pop()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 99 {
			t.Fatalf("expected 99, got %d", got)
		}
		if l.Size() != 0 {
			t.Fatalf("expected size 0 after popping only element, got %d", l.Size())
		}

		if _, err := l.First(); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList after popping last element, got %v", err)
		}
	})

	t.Run("removes from the tail and updates end", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3)

		got, err := l.Pop()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 3 {
			t.Fatalf("expected 3, got %d", got)
		}
		if l.Size() != 2 {
			t.Fatalf("expected size 2, got %d", l.Size())
		}

		last, err := l.Last()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if last != 2 {
			t.Fatalf("expected new last element to be 2, got %d", last)
		}
	})

	t.Run("repeated pops drain the list in reverse order", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3)

		want := []int{3, 2, 1}
		for _, w := range want {
			got, err := l.Pop()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != w {
				t.Fatalf("expected %d, got %d", w, got)
			}
		}

		if l.Size() != 0 {
			t.Fatalf("expected size 0, got %d", l.Size())
		}
	})

	t.Run("push after fully popped works correctly", func(t *testing.T) {
		l := newListWithValues(t, 1)

		if _, err := l.Pop(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		l.Push(5)

		got, err := l.First()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 5 {
			t.Fatalf("expected 5, got %d", got)
		}
		if l.Size() != 1 {
			t.Fatalf("expected size 1, got %d", l.Size())
		}
	})
}

func TestLinkedList_Index(t *testing.T) {
	t.Run("empty list returns error", func(t *testing.T) {
		l := &LinkedList[int]{}

		_, err := l.Index(0)
		if !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("negative index returns error", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3)

		_, err := l.Index(-1)
		if !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("index equal to size returns error", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3)

		_, err := l.Index(3)
		if !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("valid indices return correct values", func(t *testing.T) {
		l := newListWithValues(t, 10, 20, 30)

		for i, want := range []int{10, 20, 30} {
			got, err := l.Index(i)
			if err != nil {
				t.Fatalf("Index(%d) unexpected error: %v", i, err)
			}
			if got != want {
				t.Fatalf("Index(%d) = %d, want %d", i, got, want)
			}
		}
	})
}

func TestLinkedList_Find(t *testing.T) {
	t.Run("empty list returns not found", func(t *testing.T) {
		l := &LinkedList[int]{}

		_, err := l.Find(func(v int) bool { return v == 1 })
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("finds matching element", func(t *testing.T) {
		l := newListWithValues(t, 1, 2, 3, 4)

		got, err := l.Find(func(v int) bool { return v%2 == 0 })
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 2 {
			t.Fatalf("expected first even number 2, got %d", got)
		}
	})

	t.Run("no match returns error", func(t *testing.T) {
		l := newListWithValues(t, 1, 3, 5)

		_, err := l.Find(func(v int) bool { return v%2 == 0 })
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})
}

func TestLinkedList_Size(t *testing.T) {
	t.Run("empty list has size 0", func(t *testing.T) {
		l := &LinkedList[int]{}

		if l.Size() != 0 {
			t.Fatalf("expected size 0, got %d", l.Size())
		}
	})

	t.Run("size tracks pushes and pops", func(t *testing.T) {
		l := &LinkedList[int]{}

		for i := 1; i <= 5; i++ {
			l.Push(i)
			if l.Size() != i {
				t.Fatalf("expected size %d, got %d", i, l.Size())
			}
		}

		for i := 4; i >= 0; i-- {
			if _, err := l.Pop(); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if l.Size() != i {
				t.Fatalf("expected size %d, got %d", i, l.Size())
			}
		}
	})
}

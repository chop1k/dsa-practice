package main

import (
	"errors"
	"testing"
)

func newDoublyListWithValues(values ...int) *DoublyLinkedList[int] {
	l := &DoublyLinkedList[int]{}
	for _, v := range values {
		l.Append(v)
	}

	return l
}

// assertValuesLeftToRight walks the list via the right pointers and checks
// both the returned values and that the reported size matches.
func assertValuesLeftToRight(t *testing.T, l *DoublyLinkedList[int], want []int) {
	t.Helper()

	if l.Size() != len(want) {
		t.Fatalf("expected size %d, got %d", len(want), l.Size())
	}

	for i, w := range want {
		got, err := l.Index(i)
		if err != nil {
			t.Fatalf("Index(%d) unexpected error: %v", i, err)
		}
		if got != w {
			t.Fatalf("Index(%d) = %d, want %d", i, got, w)
		}
	}
}

func TestDoublyAppend(t *testing.T) {
	t.Run("append into empty list sets left and right", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}
		l.Append(10)

		first, err := l.First()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		last, err := l.Last()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if first != 10 || last != 10 {
			t.Fatalf("expected first and last to both be 10, got first=%d last=%d", first, last)
		}
	})

	t.Run("appended values preserve order", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}
		l.Append(1)
		l.Append(2)
		l.Append(3)

		assertValuesLeftToRight(t, l, []int{1, 2, 3})
	})
}

func TestDoublyPrepend(t *testing.T) {
	t.Run("prepend into empty list sets left and right", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}
		l.Prepend(10)

		first, _ := l.First()
		last, _ := l.Last()
		if first != 10 || last != 10 {
			t.Fatalf("expected first and last to both be 10, got first=%d last=%d", first, last)
		}
	})

	t.Run("prepended values end up in reverse insertion order", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}
		l.Prepend(1)
		l.Prepend(2)
		l.Prepend(3)

		assertValuesLeftToRight(t, l, []int{3, 2, 1})
	})

	t.Run("mixing append and prepend", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}
		l.Append(2)
		l.Prepend(1)
		l.Append(3)
		l.Prepend(0)

		assertValuesLeftToRight(t, l, []int{0, 1, 2, 3})
	})
}

func TestDoublyAppendAtIndex(t *testing.T) {
	t.Run("out of range index returns error", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if err := l.AppendAtIndex(3, 99); !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
		if err := l.AppendAtIndex(-1, 99); !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("empty list returns error", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if err := l.AppendAtIndex(0, 1); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("inserts after the given index in the middle", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if err := l.AppendAtIndex(1, 99); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		assertValuesLeftToRight(t, l, []int{1, 2, 99, 3})
	})

	t.Run("inserts after the last index updates right pointer", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if err := l.AppendAtIndex(2, 99); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		assertValuesLeftToRight(t, l, []int{1, 2, 3, 99})

		last, err := l.Last()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if last != 99 {
			t.Fatalf("expected last to be 99, got %d", last)
		}
	})

	t.Run("inserts after the first index updates neighbors both ways", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if err := l.AppendAtIndex(0, 99); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		assertValuesLeftToRight(t, l, []int{1, 99, 2, 3})
	})
}

func TestDoublyPrependAtIndex(t *testing.T) {
	t.Run("out of range index returns error", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if err := l.PrependAtIndex(3, 99); !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("empty list returns error", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if err := l.PrependAtIndex(0, 1); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("inserts before the given index in the middle", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if err := l.PrependAtIndex(1, 99); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		assertValuesLeftToRight(t, l, []int{1, 99, 2, 3})
	})

	t.Run("inserts before the first index updates left pointer", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if err := l.PrependAtIndex(0, 99); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		assertValuesLeftToRight(t, l, []int{99, 1, 2, 3})

		first, err := l.First()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if first != 99 {
			t.Fatalf("expected first to be 99, got %d", first)
		}
	})

	t.Run("inserts before the last index updates neighbors both ways", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if err := l.PrependAtIndex(2, 99); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		assertValuesLeftToRight(t, l, []int{1, 2, 99, 3})
	})
}

func TestDoublyPopFirst(t *testing.T) {
	t.Run("empty list returns error", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if _, err := l.PopFirst(); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList, got %v", err)
		}
	})

	t.Run("single element empties the list", func(t *testing.T) {
		l := newDoublyListWithValues(42)

		got, err := l.PopFirst()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
		if l.Size() != 0 {
			t.Fatalf("expected size 0, got %d", l.Size())
		}
		if _, err := l.First(); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList after emptying, got %v", err)
		}
		if _, err := l.Last(); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList after emptying, got %v", err)
		}
	})

	t.Run("removes from the left and updates new head's left pointer", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		got, err := l.PopFirst()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 1 {
			t.Fatalf("expected 1, got %d", got)
		}

		assertValuesLeftToRight(t, l, []int{2, 3})

		// prepending afterwards should work correctly, proving the new
		// head's left pointer was properly nil-ed out
		l.Prepend(0)
		assertValuesLeftToRight(t, l, []int{0, 2, 3})
	})

	t.Run("repeated pops drain the list in order", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		for _, want := range []int{1, 2, 3} {
			got, err := l.PopFirst()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("expected %d, got %d", want, got)
			}
		}
		if l.Size() != 0 {
			t.Fatalf("expected size 0, got %d", l.Size())
		}
	})
}

func TestDoublyPopLast(t *testing.T) {
	t.Run("empty list returns error", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if _, err := l.PopLast(); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList, got %v", err)
		}
	})

	t.Run("single element empties the list", func(t *testing.T) {
		l := newDoublyListWithValues(42)

		got, err := l.PopLast()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
		if l.Size() != 0 {
			t.Fatalf("expected size 0, got %d", l.Size())
		}
	})

	t.Run("removes from the right and updates new tail's right pointer", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		got, err := l.PopLast()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 3 {
			t.Fatalf("expected 3, got %d", got)
		}

		assertValuesLeftToRight(t, l, []int{1, 2})

		// appending afterwards should work correctly, proving the new
		// tail's right pointer was properly nil-ed out
		l.Append(9)
		assertValuesLeftToRight(t, l, []int{1, 2, 9})
	})

	t.Run("repeated pops drain the list in reverse order", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		for _, want := range []int{3, 2, 1} {
			got, err := l.PopLast()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("expected %d, got %d", want, got)
			}
		}
		if l.Size() != 0 {
			t.Fatalf("expected size 0, got %d", l.Size())
		}
	})
}

func TestDoublyPopIndex(t *testing.T) {
	t.Run("out of range index returns error", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if _, err := l.PopIndex(3); !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
		if _, err := l.PopIndex(-1); !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("empty list returns error", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if _, err := l.PopIndex(0); !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("removes from the middle and reconnects neighbors", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3, 4)

		got, err := l.PopIndex(1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 2 {
			t.Fatalf("expected 2, got %d", got)
		}

		assertValuesLeftToRight(t, l, []int{1, 3, 4})
	})

	t.Run("removes index 0 updates left pointer", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		got, err := l.PopIndex(0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 1 {
			t.Fatalf("expected 1, got %d", got)
		}

		first, err := l.First()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if first != 2 {
			t.Fatalf("expected new first to be 2, got %d", first)
		}
	})

	t.Run("removes last index updates right pointer", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		got, err := l.PopIndex(2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 3 {
			t.Fatalf("expected 3, got %d", got)
		}

		last, err := l.Last()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if last != 2 {
			t.Fatalf("expected new last to be 2, got %d", last)
		}
	})

	t.Run("removing only element empties the list", func(t *testing.T) {
		l := newDoublyListWithValues(42)

		if _, err := l.PopIndex(0); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if l.Size() != 0 {
			t.Fatalf("expected size 0, got %d", l.Size())
		}
		if _, err := l.First(); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList, got %v", err)
		}
	})
}

func TestDoublyFirst(t *testing.T) {
	t.Run("empty list returns error", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if _, err := l.First(); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList, got %v", err)
		}
	})

	t.Run("does not remove the element", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		got, err := l.First()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 1 {
			t.Fatalf("expected 1, got %d", got)
		}
		if l.Size() != 3 {
			t.Fatalf("expected size to remain 3, got %d", l.Size())
		}
	})
}

func TestDoublyLast(t *testing.T) {
	t.Run("empty list returns error", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if _, err := l.Last(); !errors.Is(err, ErrEmptyLinkedList) {
			t.Fatalf("expected ErrEmptyLinkedList, got %v", err)
		}
	})

	t.Run("does not remove the element", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		got, err := l.Last()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 3 {
			t.Fatalf("expected 3, got %d", got)
		}
		if l.Size() != 3 {
			t.Fatalf("expected size to remain 3, got %d", l.Size())
		}
	})
}

func TestDoublyIndex(t *testing.T) {
	t.Run("out of range indices return error", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3)

		if _, err := l.Index(3); !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
		if _, err := l.Index(-1); !errors.Is(err, ErrIndexOutOfRange) {
			t.Fatalf("expected ErrIndexOutOfRange, got %v", err)
		}
	})

	t.Run("valid indices return correct values from both halves", func(t *testing.T) {
		l := newDoublyListWithValues(10, 20, 30, 40, 50)

		for i, want := range []int{10, 20, 30, 40, 50} {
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

func TestDoublyFind(t *testing.T) {
	t.Run("empty list returns not found", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if _, err := l.Find(func(v int) bool { return v == 1 }); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("finds first matching element", func(t *testing.T) {
		l := newDoublyListWithValues(1, 2, 3, 4)

		got, err := l.Find(func(v int) bool { return v%2 == 0 })
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 2 {
			t.Fatalf("expected first even number 2, got %d", got)
		}
	})

	t.Run("no match returns error", func(t *testing.T) {
		l := newDoublyListWithValues(1, 3, 5)

		if _, err := l.Find(func(v int) bool { return v%2 == 0 }); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})
}

func TestDoublySize(t *testing.T) {
	t.Run("empty list has size 0", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		if l.Size() != 0 {
			t.Fatalf("expected size 0, got %d", l.Size())
		}
	})

	t.Run("size tracks all mutating operations", func(t *testing.T) {
		l := &DoublyLinkedList[int]{}

		l.Append(1)
		l.Prepend(0)
		if l.Size() != 2 {
			t.Fatalf("expected size 2, got %d", l.Size())
		}

		if err := l.AppendAtIndex(1, 2); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if l.Size() != 3 {
			t.Fatalf("expected size 3, got %d", l.Size())
		}

		if _, err := l.PopFirst(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if l.Size() != 2 {
			t.Fatalf("expected size 2, got %d", l.Size())
		}

		if _, err := l.PopIndex(0); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if l.Size() != 1 {
			t.Fatalf("expected size 1, got %d", l.Size())
		}
	})
}

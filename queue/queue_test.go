package queue

import (
	"slices"
	"testing"

	"go.spris.dev/tassert"
)

func TestQueueOperations(t *testing.T) {
	var q Queue[int]
	tassert.True(t, q.Empty(), "zero-value queue should be empty")

	q.Push(1)
	q.Push(2)
	q.Push(3)
	tassert.EmptyDiff(t, []int{1, 2, 3}, q.Items())

	tassert.Equal(t, 1, q.PopLeft())
	tassert.Equal(t, 3, q.Pop())
	tassert.EmptyDiff(t, []int{2}, q.Items())
	tassert.EmptyDiff(t, []int{2}, slices.Collect(q.Seq()))
	tassert.True(t, !q.Empty(), "queue should not be empty")

	tassert.Equal(t, 2, q.PopLeft())
	tassert.True(t, q.Empty(), "queue should be empty after removing all values")
}

func TestItemsReturnsCopy(t *testing.T) {
	q := NewQueue[int]()
	q.Push(1)

	items := q.Items()
	items[0] = 2
	tassert.EmptyDiff(t, []int{1}, q.Items())
}

func TestPopClearsRemovedElements(t *testing.T) {
	first, second := 1, 2
	q := NewQueue[*int]()
	q.Push(&first)
	q.Push(&second)
	backing := q.data

	q.PopLeft()
	tassert.True(t, backing[0] == nil, "PopLeft left a reference in the removed backing-array slot")

	q.Pop()
	tassert.True(t, backing[1] == nil, "Pop left a reference in the removed backing-array slot")
}

func TestPopPanicsWhenEmpty(t *testing.T) {
	tests := []struct {
		name string
		pop  func(*Queue[int]) int
	}{
		{name: "PopLeft", pop: (*Queue[int]).PopLeft},
		{name: "Pop", pop: (*Queue[int]).Pop},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				tassert.True(t, recover() != nil, "expected panic when popping an empty queue")
			}()
			tt.pop(&Queue[int]{})
		})
	}
}

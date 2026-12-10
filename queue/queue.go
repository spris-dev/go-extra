package queue

import (
	"iter"
	"slices"
)

// Queue stores values in order and supports removing from either end.
type Queue[T any] struct {
	data []T
}

// NewQueue returns an empty queue.
func NewQueue[T any]() Queue[T] {
	q := Queue[T]{}
	q.data = make([]T, 0)
	return q
}

// Push adds v to the right end of q.
func (q *Queue[T]) Push(v T) {
	q.data = append(q.data, v)
}

// PopLeft removes and returns the value at the left end of q. It panics if q is empty.
func (q *Queue[T]) PopLeft() T {
	if len(q.data) == 0 {
		panic("PopLeft: queue is empty")
	}

	v := q.data[0]
	clear(q.data[:1])

	if len(q.data) > 1 {
		q.data = q.data[1:]
	} else {
		q.data = q.data[:0]
	}

	return v
}

// Pop removes and returns the value at the right end of q. It panics if q is empty.
func (q *Queue[T]) Pop() T {
	if len(q.data) == 0 {
		panic("Pop: queue is empty")
	}

	last := len(q.data) - 1
	v := q.data[last]
	clear(q.data[last:])
	q.data = q.data[:last]

	return v
}

// Empty reports whether q contains no values.
func (q *Queue[T]) Empty() bool {
	return len(q.data) == 0
}

// Items returns the values in q from left to right as a new slice.
func (q *Queue[T]) Items() []T {
	return slices.Collect(q.Seq())
}

// Seq returns an iterator over the values in q from left to right.
func (q *Queue[T]) Seq() iter.Seq[T] {
	return slices.Values(q.data)
}

package stack

import "errors"

// SliceStack represents a collection of items operating on a LIFO principle.
//
// In its abstract form, encapsulates the underlying data and restricts access to it, ensuring that elements can only be
// added or removed from a single end, known as the "top".
//
// It uses a generic type T to signify that it can hold elements of any data type.
type SliceStack[T any] struct {
	values []T
}

// ErrEmptyStack is returned when attempting to operate on an empty stack.
var ErrEmptyStack = errors.New("empty stack")

// NewSliceStack initializes and returns an empty stack.
func NewSliceStack[T any]() *SliceStack[T] {
	return &SliceStack[T]{
		values: make([]T, 0),
	}
}

// Push adds a new element to the top of the stack.
//
// The provided value becomes the new topmost element, pushing any existing elements further down the stack.
func (stack *SliceStack[T]) Push(value T) {
	stack.values = append(stack.values, value)
}

// Pop removes and returns the element currently at the top of the stack.
//
// It extracts the most recently added element. If the stack is empty, it cannot perform the operation and will return
// an error.
func (stack *SliceStack[T]) Pop() (T, error) {
	var zero T
	if stack.IsEmpty() {
		return zero, ErrEmptyStack
	}

	lastIndex := len(stack.values) - 1
	value := stack.values[lastIndex]
	stack.values = stack.values[:lastIndex]

	return value, nil
}

// Peek returns the element currently at the top of the stack without removing it.
//
// This operation allows you to inspect the most recently added item. Like Pop, it will return an error if the stack is
// empty.
func (stack *SliceStack[T]) Peek() (T, error) {
	var zero T
	if stack.IsEmpty() {
		return zero, ErrEmptyStack
	}

	return stack.values[len(stack.values)-1], nil
}

// IsEmpty evaluates whether the stack currently holds any elements.
//
// Returns true if there are no elements inside the stack, and false if it contains at least one element. It is commonly
// used as a safety check before calling Pop or Peek.
func (stack *SliceStack[T]) IsEmpty() bool {
	return len(stack.values) == 0
}

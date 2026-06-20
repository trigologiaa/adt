// Package stack provides an implementation of the Stack Abstract Data Type (ADT).
//
// A stack is a linear data structure that operates on the LIFO (Last-In, First-Out) principle. This means that the last
// element added to the stack will be the first one to be removed.
//
// You can visualize it like a physical stack of plates: you can only add a new plate to the top, and you can only
// remove a plate from the top.
package stack

// Stack represents a collection of items operating on a LIFO principle.
//
// In its abstract form, encapsulates the underlying data and restricts access to it, ensuring that elements can only be
// added or removed from a single end, known as the "top".
//
// It uses a generic type T to signify that it can hold elements of any data type.
type Stack[T any] interface {
	// Push adds a new element to the top of the stack.
	//
	// The provided value becomes the new topmost element, pushing any existing elements further down the stack.
	Push(value T)

	// Pop removes and returns the element currently at the top of the stack.
	//
	// It extracts the most recently added element. If the stack is empty, it cannot perform the operation and will return
	// an error.
	Pop() (T, error)

	// Peek returns the element currently at the top of the stack without removing it.
	//
	// This operation allows you to inspect the most recently added item. Like Pop, it will return an error if the stack
	// is empty.
	Peek() (T, error)

	// IsEmpty evaluates whether the stack currently holds any elements.
	//
	// Returns true if there are no elements inside the stack, and false if it contains at least one element. It is
	// commonly used as a safety check before calling Pop or Peek.
	IsEmpty() bool
}

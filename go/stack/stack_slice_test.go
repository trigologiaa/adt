package stack_test

import (
	"adt/stack"
	"errors"
	"testing"
)

func TestItShouldInitializeAnEmptyStackCorrectly(tester *testing.T) {
	tester.Parallel()

	sliceStack := stack.NewSliceStack[int]()
	if sliceStack == nil {
		tester.Fatal("expected stack to be initialized, got nil")
	}

	if !sliceStack.IsEmpty() {
		tester.Errorf("expected new stack to be empty")
	}
}

func TestAfterPushShouldNotBeEmpty(tester *testing.T) {
	tester.Parallel()

	sliceStack := stack.NewSliceStack[string]()

	sliceStack.Push("Go")

	if sliceStack.IsEmpty() {
		tester.Errorf("expected stack not to be empty after Push")
	}
}

func TestPopShouldReturnAnErrorIfTheStackIsEmpty(tester *testing.T) {
	tester.Parallel()

	sliceStack := stack.NewSliceStack[int]()

	_, err := sliceStack.Pop()
	if !errors.Is(err, stack.ErrEmptyStack) {
		tester.Errorf("expected error %v, got %v", stack.ErrEmptyStack, err)
	}
}

func TestPopShouldRetrieveAndReturnTheTopValueFromTheStack(tester *testing.T) {
	tester.Parallel()

	sliceStack := stack.NewSliceStack[int]()
	sliceStack.Push(10)

	value, err := sliceStack.Pop()
	if err != nil {
		tester.Errorf("unexpected error on Pop: %v", err)
	}

	if value != 10 {
		tester.Errorf("expected value 10, got %v", value)
	}
}

func TestPopShouldRetrieveAndReturnTheTopValueFromTheStackSeveralTimes(tester *testing.T) {
	tester.Parallel()

	sliceStack := stack.NewSliceStack[int]()
	sliceStack.Push(10)
	sliceStack.Push(20)
	sliceStack.Push(30)
	sliceStack.Push(40)

	value, err := sliceStack.Pop()
	if err != nil {
		tester.Errorf("unexpected error on Pop: %v", err)
	}

	if value != 40 {
		tester.Errorf("expected value 30, got %v", value)
	}

	value, err = sliceStack.Pop()
	if err != nil {
		tester.Errorf("unexpected error on Pop: %v", err)
	}

	if value != 30 {
		tester.Errorf("expected value 20, got %v", value)
	}

	value, err = sliceStack.Pop()
	if err != nil {
		tester.Errorf("unexpected error on Pop: %v", err)
	}

	if value != 20 {
		tester.Errorf("expected value 10, got %v", value)
	}
}

func TestPopShouldRetrieveAndReturnTheTopValueFromTheStackUntilItIsEmpty(tester *testing.T) {
	tester.Parallel()

	sliceStack := stack.NewSliceStack[int]()

	for value := 10; value <= 50; value += 10 {
		sliceStack.Push(value)
	}

	for val := 50; val >= 10; val -= 10 {
		value, err := sliceStack.Pop()
		if err != nil {
			tester.Errorf("unexpected error on Pop: %v", err)
		}

		if value != val {
			tester.Errorf("expected value %v, got %v", val, value)
		}
	}

	if !sliceStack.IsEmpty() {
		tester.Errorf("expected stack to be empty after popping all elements")
	}

	_, err := sliceStack.Pop()
	if !errors.Is(err, stack.ErrEmptyStack) {
		tester.Errorf("expected error %v on empty stack, got %v", stack.ErrEmptyStack, err)
	}
}

func TestPeekShouldReturnAnErrorIfTheStackIsEmpty(tester *testing.T) {
	tester.Parallel()

	sliceStack := stack.NewSliceStack[int]()

	_, err := sliceStack.Peek()
	if !errors.Is(err, stack.ErrEmptyStack) {
		tester.Errorf("expected error %v, got %v", stack.ErrEmptyStack, err)
	}
}

func TestPeekShouldReturnTheTopValueWithoutPoppingItFromTheStack(tester *testing.T) {
	tester.Parallel()

	sliceStack := stack.NewSliceStack[int]()
	sliceStack.Push(10)
	sliceStack.Push(20)

	value, err := sliceStack.Peek()
	if err != nil {
		tester.Errorf("unexpected error on Peek: %v", err)
	}

	if value != 20 {
		tester.Errorf("expected peek value to be 99, got %v", value)
	}

	value, _ = sliceStack.Peek()
	if value != 20 {
		tester.Errorf("expected peek value to still be 20, got %v", value)
	}

	poppedValue, _ := sliceStack.Pop()
	if poppedValue != 20 {
		tester.Errorf("expected popped value to be 20, got %v", poppedValue)
	}
}


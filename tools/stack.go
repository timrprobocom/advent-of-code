package tools

import (
	"errors"
)

// Stack represents a LIFO (Last-In-First-Out) stack using a generic type T.
// Technically, it's a deque -- we push front, but pop front or back.

type Stack[T any] struct {
	items []T
}

// Push adds an element to the top of the stack.
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop removes and returns the top element of the stack.
// Returns an error if the stack is empty.
func (s *Stack[T]) Pop() (T, error) {
	if s.IsEmpty() {
		var zero T // Returns the zero value of type T
		return zero, errors.New("stack is empty")
	}
	
	// Get the last item
	index := len(s.items) - 1
	item := s.items[index]
	
	// Prevent memory leaks: erase the element reference before reslicing
	var zero T
	s.items[index] = zero 
	
	// Reslice to remove the top element
	s.items = s.items[:index]
	return item, nil
}

// Pop removes and returns the bottom element of the stack.
// Returns an error if the stack is empty.
func (s *Stack[T]) PopFront() (T, error) {
	if s.IsEmpty() {
		var zero T // Returns the zero value of type T
		return zero, errors.New("stack is empty")
	}
	
	// Get the last item
	item := s.items[0]
	
	// Prevent memory leaks: erase the element reference before reslicing
	var zero T
	s.items[0] = zero 
	
	// Reslice to remove the top element
	s.items = s.items[1:]
	return item, nil
}

// Peek returns the top element without removing it.
func (s *Stack[T]) Peek() (T, error) {
	if s.IsEmpty() {
		var zero T
		return zero, errors.New("stack is empty")
	}
	return s.items[len(s.items)-1], nil
}

// IsEmpty checks if the stack has no elements.
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// Size returns the total number of items in the stack.
func (s *Stack[T]) Size() int {
	return len(s.items)
}

// Generate permutations of a sequence.
func Permutations(out chan []int, arr []int) {
    var helper func([]int, int)

    helper = func(arr []int, n int){
        if n == 1{
            tmp := make([]int, len(arr))
            copy(tmp, arr)
			out <- tmp
        } else {
            for i := 0; i < n; i++{
                helper(arr, n - 1)
                if n % 2 == 1{
                    tmp := arr[i]
                    arr[i] = arr[n - 1]
                    arr[n - 1] = tmp
                } else {
                    tmp := arr[0]
                    arr[0] = arr[n - 1]
                    arr[n - 1] = tmp
                }
            }
        }
    }
    helper(arr, len(arr))
	close(out)
}

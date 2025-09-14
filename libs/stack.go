package libs

// Generic stack using []T
type Stack[T any] struct {
	data []T
}

// Push an element onto the stack
func (s *Stack[T]) Push(v T) {
	s.data = append(s.data, v)
}

// Pop removes the top element (returns zero value if empty)
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.data) == 0 {
		var zero T
		return zero, false
	}
	// get last element
	val := s.data[len(s.data)-1]
	// shrink slice
	s.data = s.data[:len(s.data)-1]
	return val, true
}

// Peek top element without removing
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.data) == 0 {
		var zero T
		return zero, false
	}
	return s.data[len(s.data)-1], true
}

// IsEmpty checks if stack is empty
func (s *Stack[T]) IsEmpty() bool {
	return len(s.data) == 0
}

// Size returns number of elements
func (s *Stack[T]) Size() int {
	return len(s.data)
}

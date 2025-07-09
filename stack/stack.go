package stack

// type T any

// slice implementation often simpler and more efficient in most use cases
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// retrieve and remove last item
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		// empty
		var zero T
		return zero, false
	}

	// get last item and change underlying slice to all items but the last one
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

// retrieve last item but don't remove
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack[T]) Size() int {
	return len(s.items)
}

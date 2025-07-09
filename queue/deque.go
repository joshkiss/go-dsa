// double ended queue (deque)
package queue

// implementation with a slice
type Deque[T any] struct {
	items []T
}

func (dq *Deque[T]) PushBack(item T) {
	dq.items = append(dq.items, item)
}

// PushFront has time complexity O(n)
func (dq *Deque[T]) PushFront(item T) {
	dq.items = append([]T{item}, dq.items...)
}

func (dq *Deque[T]) PopBack() (T, bool) {
	if len(dq.items) == 0 {
		var null T
		return null, false
	}

	li := len(dq.items) - 1
	item := dq.items[li]
	dq.items = dq.items[:li]
	return item, true
}

func (dq *Deque[T]) PopFront() (T, bool) {
	if len(dq.items) == 0 {
		var null T
		return null, false
	}

	item := dq.items[0]
	dq.items = dq.items[1:]
	return item, true
}

func (dq *Deque[T]) Front() (T, bool) {
	if len(dq.items) == 0 {
		var null T
		return null, false
	}

	return dq.items[0], true
}

func (dq *Deque[T]) Back() (T, bool) {
	if len(dq.items) == 0 {
		var null T
		return null, false
	}

	return dq.items[len(dq.items)-1], true
}

func (dq *Deque[E]) IsEmpty() bool {
	/*
		if len(dq.items) == 0 {
			return false
		} else {

			return true
		}
	*/

	return len(dq.items) == 0
}

func (dq *Deque[E]) Size() int {
	return len(dq.items)
}

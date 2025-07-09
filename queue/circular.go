package queue

type CircularQueue[T any] struct {
	items []T
	front int
	rear  int
	size  int
}

func NewCircularQueue[T any](capacity int) *CircularQueue[T] {
	return &CircularQueue[T]{
		items: make([]T, capacity),
		front: 0,
		rear:  -1,
		size:  0,
	}
}

func (q *CircularQueue[T]) Enqueue(item T) bool {
	if q.IsFull() {
		return false
	}

	q.rear = (q.rear + 1) % len(q.items)
	q.items[q.rear] = item
	q.size++
	return true
}

func (q *CircularQueue[T]) Dequeue() (T, bool) {
	if q.IsEmpty() {
		var zero T
		return zero, false
	}

	item := q.items[q.front]
	q.front = (q.front + 1) % len(q.items)
	q.size--
	return item, true
}

func (q *CircularQueue[T]) Front() (T, bool) {
	if q.IsEmpty() {
		var zero T
		return zero, false
	}
	return q.items[q.front], true
}

func (q *CircularQueue[T]) IsFull() bool {
	return q.size == len(q.items)
}

func (q *CircularQueue[T]) IsEmpty() bool {
	return q.size == 0
}

func (q *CircularQueue[T]) Size() int {
	return q.size
}

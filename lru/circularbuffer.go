package lru

type T any
type CircularBuffer struct {
	buffer []T
	size   int
	head   int
	tail   int
	full   bool
}

func NewCircularBuffer(size int) *CircularBuffer {
	return &CircularBuffer{
		buffer: make([]T, size),
		size:   size,
	}
}

func (cb *CircularBuffer) Write(data T) bool {
	if cb.full {
		return false
	}
	cb.buffer[cb.tail] = data
	cb.tail = (cb.tail + 1) % cb.size
	cb.full = cb.tail == cb.head
	return true
}

func (cb *CircularBuffer) Read() (T, bool) {
	if cb.IsEmpty() {
		return nil, false
	}
	data := cb.buffer[cb.head]
	cb.head = (cb.head + 1) % cb.size
	cb.full = false
	return data, true
}

func (cb *CircularBuffer) IsEmpty() bool {
	return !cb.full && cb.head == cb.tail
}

func (cb *CircularBuffer) IsFull() bool {
	return cb.full
}

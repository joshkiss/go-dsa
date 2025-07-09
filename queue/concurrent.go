package queue

type ConcurrentQueue struct {
	ch chan int
}

func NewConcurrentQueue(size int) *ConcurrentQueue {
	return &ConcurrentQueue{ch: make(chan int, size)}
}

func (q *ConcurrentQueue) Enqueue(item int) {
	q.ch <- item
}

func (q *ConcurrentQueue) Dequeue() (int, bool) {
	select {
	case item := <-q.ch:
		return item, true
	default:
		return 0, false
	}
}

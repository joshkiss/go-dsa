package queue

import (
	"container/heap"
	"fmt"
)

type Item struct {
	value    string
	priority int
	index    int
}

func (i *Item) Print() {
	fmt.Printf("Item{value: %s, priority: %d}\n", i.value, i.priority)
}

type PriorityQueue []*Item

func (pq *PriorityQueue) PrintArray() {
	for i, it := range *pq {
		fmt.Printf("i: %d, v: %v\n", i, it)
	}
}

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].priority > pq[i].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = j
	pq[j].index = i
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // avoid memory leak
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item

}

// Usage:
func Demo() {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)
	heap.Push(&pq, &Item{value: "task", priority: 2})
	heap.Push(&pq, &Item{value: "task 2", priority: 5})
	heap.Push(&pq, &Item{value: "task-ss", priority: 1})

	heap.Push(&pq, &Item{value: "task-ss", priority: 18})

	pq.PrintArray()
	item := heap.Pop(&pq).(*Item)
	item.Print()
	pq.PrintArray()

	item = heap.Pop(&pq).(*Item)
	item.Print()
	pq.PrintArray()
}

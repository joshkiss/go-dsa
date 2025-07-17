package linklistimplementation

import (
	"container/list"
	"fmt"
)

/*
import ll "dsa/linkedlist"

type node ll.DoubleNode
type DQ ll.DoublyLinkedList
*/
type T any

type Node struct {
	value T
	prev  *Node
	next  *Node
}

// compare to ll.DoublyLinkedList, just with an added size field
type ListDeque struct {
	front *Node
	back  *Node
	size  int
}

// insert at front is now time complexity O(1)
// more efficient for queues with many insertions at front than slice based imp.
func (dq *ListDeque) PushFront(item T) {
	newNode := &Node{value: item}
	if dq.IsEmpty() {
		dq.front = newNode
		dq.back = newNode
	} else {
		newNode.next = dq.front
		dq.front.prev = newNode
		dq.front = newNode
	}
	dq.size++ // size increases with newly inserted node
}

func (dq *ListDeque) PushBack(item T) {
	newNode := &Node{value: item}
	if dq.IsEmpty() {
		dq.front = newNode
		dq.back = newNode
	} else {
		newNode.prev = dq.back
		dq.back.next = newNode // remember! set the current dq.back 's next node before replacing with newNode
		dq.back = newNode
	}
	dq.size++
}

func (dq *ListDeque) PopFront() (T, bool) {
	if dq.IsEmpty() {
		var zero T
		return zero, false
	}
	item := dq.front.value
	dq.front = dq.front.next

	if dq.front == nil {
		dq.back = nil // popped all nodes before, it's now empty
	} else {
		dq.front.prev = nil // new front, has no prev
	}
	dq.size--
	return item, true
}

func (dq *ListDeque) PopBack() (T, bool) {
	if dq.IsEmpty() {
		var null T
		return null, false
	}
	item := dq.back.value
	dq.back = dq.back.prev

	if dq.back == nil {
		dq.front = nil
	} else {
		// replaced old back with new back node, back.next is nil cause its the end of deque
		dq.back.next = nil
	}
	dq.size--
	return item, true
}

func (dq *ListDeque) Front() T {
	return dq.front.value
}

func (dq *ListDeque) Back() T {
	return dq.back.value
}

func (dq *ListDeque) IsEmpty() bool {
	return (dq.front == nil && dq.back == nil)
}

func (dq *ListDeque) Traverse() {
	current := dq.front
	for current != nil {
		fmt.Printf("%v -> ", current.value)
		current = current.next
	}
	fmt.Println("nil")
}

func New() *ListDeque {
	return &ListDeque{
		front: nil,
		back:  nil,
		size:  0,
	}
}

func (d *ListDeque) Print() {
	current := d.front
	for current != nil {
		fmt.Printf("%v -> ", current.value)
		current = current.next
	}
	fmt.Println("nil\n")
}

// go's built in doubly linked list efficiently implemenrts
// import "container/list"
func builtindll() {}

type Deque struct {
	list *list.List
}

func NewDeque() *Deque {
	return &Deque{list: list.New()}
}

func (d *Deque) PushFront(v any) {
	d.list.PushFront(v)
}

func (d *Deque) PushBack(v any) {
	d.list.PushBack(v)
}

func (d *Deque) PopFront() (any, bool) {
	if d.list.Len() == 0 {
		return nil, false
	}
	return d.list.Remove(d.list.Front()), true
}

func (d *Deque) PopBack() (any, bool) {
	if d.list.Len() == 0 {
		return nil, false
	}
	return d.list.Remove(d.list.Back()), true
}

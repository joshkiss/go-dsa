package linkedlist

import "fmt"

type T any
type Node struct {
	data T
	next *Node
}

type LinkedList struct {
	head *Node
}

func (l *LinkedList) InsertAtBeginning(data T) {
	newNode := &Node{
		data: data,
		next: l.head,
	}
	l.head = newNode
}

func (l *LinkedList) Traverse() {
	current := l.head
	for current != nil {
		fmt.Printf("%v -> ", current.data)
		current = current.next
	}
	fmt.Println("nil")
}

func (l *LinkedList) DeleteNode(data T) {
	if l.head == nil {
		//empty list
		return
	}

	if l.head.data == data {
		l.head = l.head.next
		return
	}

	// loop through to find node w data
	current := l.head
	for current.next != nil && current.next.data != data {
		current = current.next
	}
	if current.next != nil {
		current.next = current.next.next
	}
}

package linkedlist

import "fmt"

type DoubleNode struct {
	data T
	next *DoubleNode
	prev *DoubleNode
}

type DoublyLinkedList struct {
	head *DoubleNode
	tail *DoubleNode
}

func (l *DoublyLinkedList) InsertAtEnd(data T) {
	newNode := &DoubleNode{data: data}
	if l.tail == nil {
		l.head = newNode
		l.tail = newNode
	} else {
		l.tail.next = newNode
		newNode.prev = l.tail
		l.tail = newNode
	}
}

func (l *DoublyLinkedList) Traverse() {
	current := l.head
	for current != nil {
		fmt.Printf("%v -> ", current.data)
		current = current.next
	}
	fmt.Printf("nil")
}

func (l *DoublyLinkedList) ReverseTraverse() {
	current := l.tail
	for current != nil {
		fmt.Printf("%v -> ", current.data)
		current = current.prev
	}
	fmt.Println("nil")
}

package linkedlist

type CircularLinkedList struct {
	head *Node
}

func (l *CircularLinkedList) Insert(data T) {
	newNode := &Node{data: data}
	if l.head == nil {
		// empty
		l.head = newNode
		newNode.next = l.head
	} else {
		current := l.head
		for current.next != l.head {
			current = current.next
		}
		// right before head
		current.next = newNode
		newNode.next = l.head
	}
}

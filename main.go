package main

import (
	"dsa/linkedlist"
	"dsa/lru"
	"dsa/queue"
	"dsa/stack"
	"fmt"
)

type T any

func main() {
	// var my_deque *dq.ListDeque = dq.New()

	// my_deque.PushFront(10)
	// my_deque.PushFront(90)
	// my_deque.PushFront(53)
	// my_deque.Traverse()
	// my_deque.PushBack(81)
	// my_deque.Traverse()
	// f, _ := my_deque.PopFront()
	// b, _ := my_deque.PopBack()
	// fmt.Println("front: ", f, ", back: ", b)
	// my_deque.Traverse()

	// var s = "hello, world!"
	// fmt.Println(s)
	// fmt.Println("reversed: ", MyReverseString(s))

	// fmt.Println(twoStackQueue())
	LRU := lru.Constructor(3)
	LRU.Put(1, 10)
	LRU.Put(2, 17)
	LRU.Put(3, 25)

	for k := range 5 {
		fmt.Println(k, " : ", LRU.Get(k))
	}

	LRU.Put(4, 90)
	LRU.Put(6, 43)

	for k := range 7 {
		fmt.Println(k, " : ", LRU.Get(k))
	}

}

// parentheses checking using stack
func isBalanced(s string) bool {
	stack := &stack.Stack[rune]{}
	for _, char := range s {
		switch char {
		case '(', '[', '{':
			stack.Push(char)

		case ')', ']', '}':
			if stack.IsEmpty() {
				return false
			}

			top, _ := stack.Pop()
			if char == ')' && top != '(' ||
				char == '}' && top != '{' ||
				char == ']' && top != '[' {
				// unmatched parens
				return false
			}
		}
	}
	return stack.IsEmpty()
}

// tests
func test() {
	l := linkedlist.LinkedList{}
	l.InsertAtBeginning(1)
	l.InsertAtBeginning(2)
	l.InsertAtBeginning(3)
	l.Traverse()
	l.DeleteNode(8)
	l.DeleteNode(2)
	l.Traverse()
	l.DeleteNode(3)
	l.Traverse()

	fmt.Println()

	dl := linkedlist.DoublyLinkedList{}

	dl.InsertAtEnd(1)
	dl.InsertAtEnd(2)
	dl.InsertAtEnd(3)
	dl.Traverse()
	fmt.Println()
	dl.ReverseTraverse()
	// var s string
	// fmt.Print("Enter parentheses string: ")
	// fmt.Scanln(&s)
	// fmt.Println(isBalanced(s))

	cq := queue.NewCircularQueue[float32](10)
	fmt.Println(cq)
	cq.Enqueue(1.1)
	cq.Enqueue(3.2)
	fmt.Println(cq)
	cq.Dequeue()
	fmt.Println(cq)

	queue.Demo()
	queue.TaskSchedulerDemo()
}

// deque sliding window
func maxSlidingWindow(nums []int, k int) []int {
	result := make([]int, 0, len(nums)-k+1)
	deque := make([]int, 0)

	for i, num := range nums {
		// remove indices outside the current window
		if len(deque) > 0 && deque[0] <= i-k {
			deque = deque[1:]
		}

		// remove smaller elements from the back
		for len(deque) > 0 && nums[deque[len(deque)-1]] < num {
			deque = deque[:len(deque)-1]
		}

		deque = append(deque, i)

		//add to result if we have a full window
		if i >= k-1 {
			result = append(result, nums[deque[0]])
		}
	}

	return result
}

// todo: palindrome check with Deque

package main

import "fmt"

type t_stack []int

func (s *t_stack) Push(x int) {
	*s = append(*s, x)
}

func (s *t_stack) Pop() (int, bool) {
	if len(*s) == 0 {
		return 0, false
	}

	last := len(*s) - 1
	x := (*s)[last]
	*s = (*s)[0:last]
	return x, true
}

// queue implementation with 2 stacks
// O(1) time complexity for enqueue and dequeue
type t_queue struct {
	inStack, outStack t_stack
}

func (q *t_queue) Enqueue(x int) {
	q.inStack.Push(x)
}

func (q *t_queue) Dequeue() (int, bool) {
	if len(q.outStack) == 0 {
		for x, fine := q.inStack.Pop(); fine; x, fine = q.inStack.Pop() {
			q.outStack.Push(x)
		}
	}
	return q.outStack.Pop()
}

func maxSlidingWindowStackQ(nums []int, k int) []int {
	if len(nums) == 0 || k == 0 {
		return nil
	}
	result := make([]int, 0, len(nums)-k+1)
	deque := make([]int, 0)

	for i, num := range nums {
		// remove indices outside current window
		if len(deque) > 0 && deque[0] <= i-k {
			deque = deque[1:]
		}

		// REMOVE SMALLER ELEMENTS FROM BACK
		for len(deque) > 0 && nums[deque[len(deque)-1]] < num {
			deque = deque[:len(deque)-1]
		}

		deque = append(deque, i)

		// add to result if we have a full window
		if i >= k-1 {
			result = append(result, nums[deque[0]])
		}
	}

	return result
}

// time complexity O(n), n = length of input array

func twoStackQueue() []int {
	var nums []int = make([]int, 10)
	for i := 0; i < 10; i++ {
		nums[i] = i + 1
	}
	k := 3
	fmt.Println(nums)
	return maxSlidingWindowStackQ([]int{0,0,0,0,1,0}, k)
}

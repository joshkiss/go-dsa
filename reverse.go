package main

import (
	lli "dsa/queue/linklistimplementation"
)

type mystack struct {
	items []rune
}

func (s *mystack) push(r rune) {
	s.items = append(s.items, r)
}

func (s *mystack) pop() (rune, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	li := len(s.items) - 1
	item := s.items[li]
	s.items = s.items[:li]
	return item, true
}

func ReverseString(s string) string {
	stack := &mystack{}
	for _, char := range s {
		stack.push(char)
	}

	var reversed []rune
	for c, ok := stack.pop(); ok == true; c, ok = stack.pop() {
		reversed = append(reversed, c)
	}

	return string(reversed)
}

func MyReverseString(s string) string {
	stack := &lli.ListDeque{}
	for _, char := range s {
		stack.PushFront(char)
	}
	var reversed []rune
	for ch, ok := stack.PopFront(); ok; ch, ok = stack.PopFront() {
		reversed = append(reversed, ch.(rune))
	}
	return string(reversed)
}

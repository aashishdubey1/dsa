package striverstackqueue

import "fmt"

type ListNode struct {
	Value int
	Next  *ListNode
}

type ListStack struct {
	top *ListNode
}

func NewListStack() *ListStack {
	return &ListStack{}
}

func (s *ListStack) Push(x int) bool {
	newNode := &ListNode{Value: x, Next: s.top}
	s.top = newNode
	return true
}

func (s *ListStack) Pop() (int, bool) {
	if s.top == nil {
		return 0, false
	}
	node := s.top
	s.top = node.Next

	node.Next = nil

	return node.Value, true
}

func (s *ListStack) Top() (int, bool) {
	if s.top == nil {
		return 0, false
	}
	return s.top.Value, true
}

func (s *ListStack) IsEmpty() bool {
	return s.top == nil
}

func (s *ListStack) PrintStack() {
	curr := s.top
	for curr != nil {
		fmt.Print(curr.Value)
		fmt.Print("->")
		curr = curr.Next
	}
	fmt.Println()
}

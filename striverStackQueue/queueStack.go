package striverstackqueue

import "fmt"

const defaultInitialCap = 16

type StackUsingSingleQueue struct {
	q1 *ArrayQueue
}

func NewStackUsingSingleQueue() *StackUsingSingleQueue {

	return &StackUsingSingleQueue{q1: NewArrayQueue(defaultInitialCap)}
}

func (s *StackUsingSingleQueue) Push(x int) {
	prevLen := len(s.q1.queue)
	s.q1.Push(x)

	for range prevLen {
		front, ok := s.q1.Peek()
		if !ok {
			return
		}
		s.q1.queue = append(s.q1.queue[1:], front)
	}
}

func (s *StackUsingSingleQueue) Pop() (int, bool) {
	return s.q1.Pop()
}

func (s *StackUsingSingleQueue) Top() {
	fmt.Println(s.q1.Peek())
}

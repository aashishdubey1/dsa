package striverstackqueue

const defaultStackSize = 16

type StackUsingDoubleQueue struct {
	q1 *ArrayQueue
	q2 *ArrayQueue
}

func NewStackUsingDoubleQueue() *StackUsingDoubleQueue {
	return &StackUsingDoubleQueue{q1: NewArrayQueue(defaultStackSize), q2: NewArrayQueue(defaultStackSize)}
}

func (s *StackUsingDoubleQueue) Push(x int) {
	s.q1.Push(x)
}

func (s *StackUsingDoubleQueue) Pop() (int, bool) {
	for !s.q1.IsEmpty() {
		front, _ := s.q1.Pop()
		if s.q1.IsEmpty() {
			s.q1, s.q2 = s.q2, s.q1
			return front, true
		}
		s.q2.Push(front)
	}
	return 0, false
}

func (s *StackUsingDoubleQueue) Peek() (int, bool) {
	if s.q1.IsEmpty() {
		return 0, false
	}

	var top int
	for !s.q1.IsEmpty() {
		front, _ := s.q1.Pop()
		top = front
		s.q2.Push(front)
	}

	s.q1, s.q2 = s.q2, s.q1
	return top, true
}

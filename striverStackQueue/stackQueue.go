package striverstackqueue

const defaultQueueSize = 16

type StackQueue struct {
	s1 *ArrayStack
	s2 *ArrayStack
}

func NewStackQueue() *StackQueue {
	return &StackQueue{s1: NewArrayStack(defaultQueueSize), s2: NewArrayStack(defaultQueueSize)}
}

func (q *StackQueue) Enqueue(x int) bool {
	return q.s1.Push(x)
}

func (q *StackQueue) Dequeue() (int, bool) {
	if q.s2.IsEmpty() {
		for !q.s1.IsEmpty() {
			top, _ := q.s1.Pop()
			q.s2.Push(top)
		}
	}
	return q.s2.Pop()
}

func (q *StackQueue) Peek() (int, bool) {
	if q.s2.IsEmpty() {
		for !q.s1.IsEmpty() {
			top, _ := q.s1.Pop()
			q.s2.Push(top)
		}
	}
	return q.s2.Top()
}

func (q *StackQueue) IsEmpty() bool {
	return q.s1.IsEmpty() && q.s2.IsEmpty()
}

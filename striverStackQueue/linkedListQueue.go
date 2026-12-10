package striverstackqueue

type LinkedListQueue struct {
	top *ListNode
}

func NewListQueue() *LinkedListQueue {
	return &LinkedListQueue{}
}

func (q *LinkedListQueue) Enqueue(x int) bool {
	newNode := &ListNode{Value: x}
	if q.top == nil {
		q.top = newNode
		return true
	}
	curr := q.top
	for curr.Next != nil {
		curr = curr.Next
	}
	curr.Next = newNode
	return true
}

func (q *LinkedListQueue) Dequeue() (int, bool) {
	if q.top == nil {
		return 0, false
	}
	top := q.top
	q.top = top.Next
	top.Next = nil
	return top.Value, true
}

func (q *LinkedListQueue) Print() {
	PrintList(q.top)
}

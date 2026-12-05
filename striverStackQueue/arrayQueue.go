package striverstackqueue

type ArrayQueue struct {
	queue []int
}

func NewArrayQueue(size int) *ArrayQueue {
	if size < 0 {
		size = 0
	}
	return &ArrayQueue{queue: make([]int, 0, size)}
}

func (q *ArrayQueue) Push(x int) bool {
	q.queue = append(q.queue, x)
	return true
}

func (q *ArrayQueue) Pop() (int, bool) {
	if len(q.queue) == 0 {
		return 0, false
	}
	el := q.queue[0]
	q.queue = q.queue[1:]
	return el, true
}

func (q *ArrayQueue) Peek() (int, bool) {
	if len(q.queue) == 0 {
		return 0, false
	}
	return q.queue[0], true
}

func (q *ArrayQueue) IsEmpty() bool {
	return len(q.queue) == 0
}

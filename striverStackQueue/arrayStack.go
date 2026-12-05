package striverstackqueue

type ArrayStack struct {
	data []int
}

func NewArrayStack(size int) *ArrayStack {
	if size < 0 {
		size = 0
	}
	return &ArrayStack{data: make([]int, 0, size)}
}

func (s *ArrayStack) Push(x int) bool {
	s.data = append(s.data, x)
	return true
}

func (s *ArrayStack) Pop() (int, bool) {
	if len(s.data) == 0 {
		return 0, false
	}
	lastIndex := len(s.data) - 1
	el := s.data[lastIndex]
	s.data = s.data[:lastIndex]
	return el, true
}

func (s *ArrayStack) Top() (int, bool) {
	if len(s.data) == 0 {
		return 0, false
	}
	return s.data[len(s.data)-1], true
}

func (s *ArrayStack) IsEmpty() bool {
	return len(s.data) == 0
}

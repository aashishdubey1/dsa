package striverstackqueue

func NextLargerElement(arr []int) []int {
	n := len(arr)
	result := make([]int, n)

	for i := range n {
		result[i] = -1
	}

	stack := []int{}
	for i := range n {
		for len(stack) > 0 && arr[i] > arr[stack[len(stack)-1]] {
			idx := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			result[idx] = arr[i]
		}
		stack = append(stack, i)
	}
	return result
}

package striverstackqueue

func AsteroidCollision(arr []int) []int {
	stack := []int{}
	for _, v := range arr {
		if v < 0 {
			destroyed := false
			for len(stack) > 0 && stack[len(stack)-1] > 0 {
				top := stack[len(stack)-1]
				mag := -v
				if top > mag {
					destroyed = true
					break
				} else if top < mag {
					stack = stack[:len(stack)-1]
				} else {
					stack = stack[:len(stack)-1]
					destroyed = true
					break
				}
			}
			if !destroyed {
				stack = append(stack, v)
			}
		} else {
			stack = append(stack, v)
		}
	}

	return stack
}

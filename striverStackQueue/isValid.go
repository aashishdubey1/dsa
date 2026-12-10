package striverstackqueue

func IsValid(str string) bool {

	pairs := map[rune]rune{
		'}': '{',
		']': '[',
		')': '(',
	}
	stack := make([]rune, 0, len(str))

	for _, ch := range str {
		if open, isClosing := pairs[ch]; isClosing {
			if len(stack) == 0 || stack[len(stack)-1] != open {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, ch)
		}
	}
	return len(stack) == 0
}

package striversheet

type ListNode struct {
	Value int
	Next  *ListNode
}

func AddTwoNumbers(head1 *ListNode, head2 *ListNode) *ListNode {

	// given two non empty list
	curr1 := head1
	curr2 := head2

	var newHead *ListNode
	var tail *ListNode
	var carry int

	for curr1 != nil || curr2 != nil || carry != 0 {
		var listAValue, listBValue int

		if curr1 != nil {
			listAValue = curr1.Value
			curr1 = curr1.Next
		}

		if curr2 != nil {
			listBValue = curr2.Value
			curr2 = curr2.Next
		}

		sum := listAValue + listBValue + carry
		carry = sum / 10

		newNode := &ListNode{Value: sum % 10}

		if newHead == nil {
			newHead = newNode
			tail = newNode
		} else {
			tail.Next = newNode
			tail = newNode
		}
	}
	return newHead
}

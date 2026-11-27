package striversheet

// Given the head of a singly linked list consisting of only 0, 1 or 2.
// Sort the given linked list and return the head of the modified list.
// Do it in-place by changing the links between the nodes without creating new nodes.

func SortList(head *ListNode) *ListNode {

	if head == nil {
		return nil
	}

	zeroD := &ListNode{}
	oneD := &ListNode{}
	twoD := &ListNode{}

	zero := zeroD
	one := oneD
	two := twoD

	curr := head

	for curr != nil {
		next := curr.Next

		curr.Next = nil

		if curr.Value == 0 {
			zero.Next = curr
			zero = zero.Next
		} else if curr.Value == 1 {
			one.Next = curr
			one = one.Next
		} else {
			two.Next = curr
			two = two.Next
		}
		curr = next
	}

	zero.Next = oneD.Next
	one.Next = twoD.Next
	two.Next = nil

	return zeroD.Next
}

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    start := &ListNode{}
	head := start
	flag := false
	for l1 != nil && l2 != nil {
		if flag == false {
			next := &ListNode{Val: (l1.Val + l2.Val) % 10}
			head.Next = next
			head = next
			if (l1.Val + l2.Val) / 10 == 1{
				flag = true
			} else {
				flag = false
			}
		} else {
			next := &ListNode{Val: (l1.Val + l2.Val + 1) % 10}
			head.Next = next
			head = next
			if (l1.Val + l2.Val + 1) / 10 == 1{
				flag = true
			} else {
				flag = false
			}
		} 
		l1 = l1.Next
		l2 = l2.Next
	}
	for l1 != nil {
		if flag == false {
			next := &ListNode{Val: (l1.Val) % 10}
			head.Next = next
			head = next
			if (l1.Val) / 10 == 1{
				flag = true
			} else {
				flag = false
			}
		} else {
			next := &ListNode{Val: (l1.Val + 1) % 10}
			head.Next = next
			head = next
			if (l1.Val + 1) / 10 == 1{
				flag = true
			} else {
				flag = false
			}
		} 
		l1 = l1.Next
	}
	for l2 != nil {
		if flag == false {
			next := &ListNode{Val: (l2.Val) % 10}
			head.Next = next
			head = next
			if (l2.Val) / 10 == 1{
				flag = true
			} else {
				flag = false
			}
		} else {
			next := &ListNode{Val: (l2.Val + 1) % 10}
			head.Next = next
			head = next
			if (l2.Val + 1) / 10 == 1{
				flag = true
			} else {
				flag = false
			}
		} 
		l2 = l2.Next
	}
	if flag == true {
		next := &ListNode{Val: 1}
		head.Next = next
		head = next
		head.Next = nil
	}
	return start.Next
}

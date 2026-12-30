// gotta solve thi shi with O(1) space but damn those fucken linked lists are driving me mad
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func reverseList(head *ListNode) *ListNode {
	var tail *ListNode = nil
	for head != nil {
		next := head.Next
		head.Next = tail
		tail = head
		head = next
		
	}
	return tail
}

func reorderList(head *ListNode) {
    n := 0
	cur := head
	for cur != nil {
		cur = cur.Next
		n++
	}

	cur = head
	for i := 1;i < (n + 1) / 2;i++ {
		cur = cur.Next
	}
	secHead := cur.Next
	cur.Next = nil

	secHead = reverseList(secHead)

	nList := &ListNode{}
	tail := nList
	flag := true
	for head != nil {
		if flag {
			tail.Next = head
			tail = head
			head = head.Next
			flag = false
		} else {
			tail.Next = secHead
			tail = secHead
			secHead = secHead.Next
			flag = true
		}
	}
	if secHead != nil {
		tail.Next = secHead
		tail = secHead
		tail.Next = nil
	}
}

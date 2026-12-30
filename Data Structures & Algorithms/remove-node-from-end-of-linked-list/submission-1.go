/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {
    sz := 0
	cur := head
	for cur != nil {
		cur = cur.Next
		sz++
	}
	start := &ListNode{}
	start.Next = head

	cnt := 1
	if sz == n {
		return head.Next
	}
	if n == 1 {
		cur = head
		for i := 0;i < sz - 2;i++ {
			cur = cur.Next
		}
		cur.Next = nil
		return start.Next
	}
	
	
	prev := head
	head = head.Next
	for cnt < (sz - n) {
		cnt++
		prev = head
		head = head.Next
	}
	prev.Next = prev.Next.Next
	return start.Next
}

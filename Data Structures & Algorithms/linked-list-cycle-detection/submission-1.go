/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func hasCycle(head *ListNode) bool {
	
	for head != nil && head.Next != nil {
		if head.Val == -1e9 {
			return true
		}
		head.Val = -1e9
		head = head.Next
	}
	return false
}

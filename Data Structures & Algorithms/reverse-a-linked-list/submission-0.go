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
		curNode := head.Next
		head.Next = tail
		tail = head
		head = curNode
	}
	return tail
}

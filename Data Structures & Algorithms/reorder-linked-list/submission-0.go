/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
    arr := make([]*ListNode, 0, 0)
	cur := head
	for cur != nil {
		arr = append(arr, cur)
		cur = cur.Next
	}
	n := len(arr)
	for i := 0;i < n / 2;i++ {
		cur = head
		head = head.Next
		prev := arr[n - i - 1]
		cur.Next = prev
		prev.Next = head
	}
	if n > 0 {
		arr[n / 2].Next = nil
	}
}

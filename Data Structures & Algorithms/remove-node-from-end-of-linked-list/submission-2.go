func removeNthFromEnd(head *ListNode, n int) *ListNode {
    sz := 0

    for cur := head; cur != nil; cur = cur.Next {
        sz++
    }

    start := &ListNode{Next: head}
    prev := start

    for i := 0; i < sz-n; i++ {
        prev = prev.Next
    }

    prev.Next = prev.Next.Next

    return start.Next
}
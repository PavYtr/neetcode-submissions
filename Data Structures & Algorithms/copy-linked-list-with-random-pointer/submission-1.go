/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

func copyRandomList(head *Node) *Node {
	if head == nil {
		return nil
	}
	
	mp := make(map[*Node]*Node)
	for cur := head;cur != nil;cur = cur.Next {
		mp[cur] = &Node{Val: cur.Val}
	}

	for key := range mp {
		mp[key].Next = mp[key.Next]
		mp[key].Random = mp[key.Random]
	}

	return mp[head]
}

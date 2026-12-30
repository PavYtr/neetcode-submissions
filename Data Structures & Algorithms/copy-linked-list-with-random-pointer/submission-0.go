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
	
	arr := make([]*Node, 0, 0)
	mp := make(map[int]int)
	idx := make(map[*Node]int)
	cur := head
	for cur != nil {
		arr = append(arr, cur)
		cur = cur.Next
	}
	idx[nil] = -1
	for i := range arr {
		idx[arr[i]] = i
	}
	for i := range arr {
		mp[i] = idx[arr[i].Random]
	}

	cp := make([]*Node, len(arr), len(arr))
	for i := 0;i < len(arr);i++ {
		nd := Node {
			arr[i].Val,
			nil,
			nil,
		}
		cp[i] = &nd
	}

	
	for i := range cp {
		if i + 1 < len(cp) {
			cp[i].Next = cp[i + 1]
		} 

		if mp[i] != -1 {
			cp[i].Random = cp[mp[i]]
		}
	}

	return cp[0]
}

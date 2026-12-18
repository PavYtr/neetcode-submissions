func twoSum(nums []int, target int) []int {
	mp := make(map[int]int)
	for i, val := range nums {
		mp[val] = i
	}

	for i, val := range nums {
		opp, err := mp[target-val]
		if err == false {
			continue
		}
		if i == opp {
			continue
		}
		if i > opp {
			return []int{opp, i}
		} else {
			return []int{i, opp}
		}
	}
	return []int{0, 0}
}
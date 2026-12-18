func hasDuplicate(nums []int) bool {
	mp := make(map[int]int)
	for _, val := range nums {
		mp[val]++
	}
	if len(mp) == len(nums) {
		return false
	} else {
		return true
	}
}

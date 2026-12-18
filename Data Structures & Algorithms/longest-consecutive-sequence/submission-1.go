func longestConsecutive(nums []int) int {
	mp := make(map[int]bool)
	seqs := []int{}
	for _, n := range nums {
		mp[n] = true
	}
	var ans int
	if len(nums) == 0 {
		ans = 0
	} else {
		ans = 1
	}

	for _, n := range nums {
		if !mp[n-1] {
			seqs = append(seqs, n)
		}
	}

	for _, start := range seqs {
		i := 1
		for mp[start+i] {
			i++
			ans = max(ans, i)

		}

	}
	return ans
}
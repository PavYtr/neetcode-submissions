func topKFrequent(nums []int, k int) []int {
	mp := make(map[int]int)
	for _, val := range nums {
		mp[val]++
	}

	freqs := make([][]int, len(nums)+1)
	for key, val := range mp {
		freqs[val] = append(freqs[val], key)
	}

	ans := make([]int, 0)
	for i := len(freqs) - 1; i >= 0; i-- {
		if len(freqs[i]) > 0 {
			if len(freqs[i]) >= k {
				ans = append(ans, freqs[i][:k]...)
				break
			} else {
				ans = append(ans, freqs[i]...)
				k -= len(freqs[i])
			}
		}
	}
	return ans
}
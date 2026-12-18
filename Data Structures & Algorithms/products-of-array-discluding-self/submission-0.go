func productExceptSelf(nums []int) []int {
	pref := make([]int, len(nums))
	suff := make([]int, len(nums))

	pref[0] = 1
	for i := 1; i < len(nums); i++ {
		pref[i] = pref[i-1] * nums[i-1]
	}

	suff[len(nums)-1] = 1
	for i := len(nums) - 2; i >= 0; i-- {
		suff[i] = suff[i+1] * nums[i+1]
	}

	ans := make([]int, len(nums))
	for i := 0; i < len(nums); i++ {
		ans[i] = pref[i] * suff[i]
	}
	return ans
}

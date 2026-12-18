func trap(height []int) int {
	res1 := make([]int, len(height))
	res2 := make([]int, len(height))

	res1[0] = height[0]
	res2[len(height)-1] = height[len(height)-1]
	for i := 1; i < len(height)-1; i++ {
		res1[i] = max(height[i], res1[i-1])
	}
	for i := len(height) - 2; i >= 0; i-- {
		res2[i] = max(height[i], res2[i+1])
	}
	ans := 0
	for i := 0; i < len(height)-1; i++ {
		ans += min(res1[i], res2[i]) - height[i]
	}
	return ans
}

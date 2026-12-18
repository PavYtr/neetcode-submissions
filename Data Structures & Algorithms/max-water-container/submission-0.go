func maxArea(heights []int) int {
	i := 0
	j := len(heights) - 1

	ans := 0
	for i < j {
		ans = max(ans, min(heights[i], heights[j])*(j-i))
		if heights[i] < heights[j] {
			i++
		} else {
			j--
		}
	}
	return ans
}
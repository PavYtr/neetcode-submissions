func findMin(nums []int) int {
	l := 0
	r := len(nums) -  1
	if nums[l] < nums[r] {
		return nums[0]
	}
	for r - l > 1 {
		mid := l + (r - l) / 2
		if nums[l] <= nums[mid] {
			l = mid
		} else {
			r = mid
		}
	}
	return nums[r]
}

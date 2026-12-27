func search(nums []int, target int) int {
	l := 0
	r := len(nums) - 1
	for r - l > 1 {
		mid := l + (r - l) / 2
		if nums[l] <= nums[mid] {
			if target < nums[mid] && target >= nums[l] {
				r = mid
			} else {
				l = mid
			}
		} else {
			if target >= nums[mid] && target <= nums[r] {
				l = mid
			} else {
				r = mid
			}
		}
	}
	if nums[l] == target {
		return l
	}
	if nums[r] == target {
		return r
	}
	return -1
}

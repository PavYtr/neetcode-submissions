func check(piles []int, k int) int {
	res := 0
	if k == 0 {
		return 1000000000
	}
	for _, pile := range piles {
		res += (pile + k - 1) / k
	}
	return res
}

func minEatingSpeed(piles []int, h int) int {
	l := -1
	r := 1000000000
	for r - l > 1 {
		mid := l + (r - l) / 2
		if check(piles, mid) <= h {
			r = mid
		} else {
			l = mid
		}
	}
	return r
}

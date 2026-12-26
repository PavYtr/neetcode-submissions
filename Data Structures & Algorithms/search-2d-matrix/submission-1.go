func searchMatrix(matrix [][]int, target int) bool {
	l := -1
	r := len(matrix)
	for (r - l > 1) {
		mid := l + (r - l) / 2
		if matrix[mid][0] > target {
			r = mid
		} else {
			l = mid
		}
	}

	if l < 0 || l >= len(matrix) {
		return false
	}

	rl := -1
	rr := len(matrix[0])
	for (rr - rl > 1) {
		mid := rl + (rr - rl) / 2
		if matrix[l][mid] >= target {
			rr = mid
		} else {
			rl = mid
		}
	}

	if rr < len(matrix[l]) && matrix[l][rr] == target {
		return true
	}
	return false
}

func isValidSudoku(board [][]byte) bool {
	shitty := false
	nums := make(map[byte]bool)
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[i][j] != '.' {
				if nums[board[i][j]] {
					shitty = true
					break
				}
				nums[board[i][j]] = true
			}
		}
		nums = make(map[byte]bool)
	}
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[j][i] != '.' {
				if nums[board[j][i]] {
					shitty = true
					break
				}
				nums[board[j][i]] = true
			}
		}
		nums = make(map[byte]bool)
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				for l := 0; l < 3; l++ {
					if board[i*3+k][j*3+l] != '.' {
						if nums[board[i*3+k][j*3+l]] {
							shitty = true
							break
						}
						nums[board[i*3+k][j*3+l]] = true
					}
				}
			}
			nums = make(map[byte]bool)
		}
	}

	return !shitty
}

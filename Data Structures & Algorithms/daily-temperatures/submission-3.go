func dailyTemperatures(temperatures []int) []int {
	result := make([]int, 0, 0)
	stack := make([]int, 0, 0)
	idx := make([]int, 0, 0)
	for i := len(temperatures) - 1; i >= 0;i-- {
		// if i == len(temperatures) - 1 {
		// 	result = append(result, 0)
		// 	stack = append(stack, temperatures[i])
		// 	continue
		// }

		for len(stack) != 0 && stack[len(stack) - 1] <= temperatures[i] {
			stack = stack[:len(stack) - 1]
			idx = idx[:len(idx) - 1]
		}
		if len(stack) == 0 {
			result = append(result, 0)
		} else {
			result = append(result, idx[len(stack) - 1] - i)
		}
		idx = append(idx, i)
		stack = append(stack, temperatures[i])
	}
	slices.Reverse(result)
	return result
}

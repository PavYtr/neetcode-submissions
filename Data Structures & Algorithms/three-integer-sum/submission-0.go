import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	ans := make(map[[3]int]int)
	cnt := 0
	for i := 0; i < len(nums); i++ {
		j := i + 1
		k := len(nums) - 1
		for j < k {
			if nums[j]+nums[k] > -nums[i] {
				k--
			} else if nums[j]+nums[k] < -nums[i] {
				j++
			} else {
				ans[[3]int{nums[i], nums[j], nums[k]}]++
				cnt++
				j++
			}
		}
	}
	res := make([][]int, 0)
	for key := range ans {
		res = append(res, key[:])
	}
	return res
}

// -4 -2 -1 -1 0 1 2
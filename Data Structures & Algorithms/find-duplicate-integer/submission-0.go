// Floyd algorithm, gotta learn this
func findDuplicate(nums []int) int {
    slow := 0
	fast := 0
	for true {
		slow = nums[slow]
		fast = nums[nums[fast]]
		if slow == fast {
			break
		}
	}

	slow = 0
	for slow != fast {
		slow = nums[slow]
		fast = nums[fast]
	}

	return slow
}

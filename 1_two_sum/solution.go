func twoSum(nums []int, target int) []int {
	deltas := make(map[int]int)
	for i, n := range nums {
		delta := target - n
		deltas[delta] = i
	}

	for j, m := range nums {
		i, ok := deltas[m]
		if !ok || i == j {
			continue
		}
		return []int{i, j}
	}

	return []int{}
}

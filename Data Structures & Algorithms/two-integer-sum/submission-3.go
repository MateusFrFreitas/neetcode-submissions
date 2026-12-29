func twoSum(nums []int, target int) []int {
    complements := make(map[int]int, 0);

	for i, n := range nums {
		complements[target - n] = i;
	}

	for i, n := range nums {
		val, ok := complements[n]
		if !ok {
			continue
		}

		if complements[n] == i {
			continue
		}

		if complements[n] >= i {
			return []int{i, val}
		}

		return []int{val, i}
	}

	return []int{-1, -1}
}

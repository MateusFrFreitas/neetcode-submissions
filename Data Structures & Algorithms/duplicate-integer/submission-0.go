func hasDuplicate(nums []int) bool {
    counter := make(map[int]int, 0);

	for _, num := range nums {
		counter[num] = counter[num] + 1;

		if counter[num] > 1 {
			return true
		}
	}

	return false
}

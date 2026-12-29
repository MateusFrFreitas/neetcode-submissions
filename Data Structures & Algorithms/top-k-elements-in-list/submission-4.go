func topKFrequent(nums []int, k int) []int {
	counts := make(map[int]int, 0);
	for _, n := range nums {
		counts[n]++;
	}

	buckets := make([][]int, len(nums)+1)
	for num, count := range counts {
		buckets[count] = append(buckets[count], num)
	}

	res := make([]int, 0, k)
	for i := len(buckets) - 1; i >= 0 && len(res) < k; i-- {
		res = append(res, buckets[i]...)
	}
	
	return res[:k]
}

func topKFrequent(nums []int, k int) []int {
	counts := make(map[int]int, 0);
	for _, n := range nums {
		counts[n]++;
	}

	rank := []int{};
	countRef := make(map[int][]int, 0);
	for k, v := range counts {
		rank = append(rank, v);
		countRef[v] = append(countRef[v], k);
	}  

	sort.Ints(rank);

	result := []int{};

	for i := len(rank) - 1; i >= len(rank) - k; i-- {
		n := rank[i];

		prev := -1;

		if i + 1 <= len(rank) - 1 {
			prev = rank[i + 1];
		}

		if (n == prev) {
			continue
		}

		result = append(result, countRef[n]...);

		if len(result) >= k {
			break
		}
	}

	return result
}

func groupAnagrams(strs []string) [][]string {
	counts := make(map[[26]int][]string, 0);

	for _, str := range strs {
		count := [26]int{};
		for _, s := range str {
			count[s - 'a']++;
		}

		counts[count] = append(counts[count], str);
	}

	result := [][]string{};

	for _, v := range counts {
		result = append(result, v);
	} 

	return result
}

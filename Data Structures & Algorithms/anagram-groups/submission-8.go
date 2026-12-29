func groupAnagrams(strs []string) [][]string {
	mapped := make(map[string][]string, 0)

	for _, str := range strs {
		pos := []int{}
		for _, s := range str {
			r := s - 96;

			pos = append(pos, int(r));
		}

		sort.Ints(pos);

		key := fmt.Sprint(pos);

		mapped[key] = append(mapped[key], str);
	}

	result := [][]string{}
	for _, v := range mapped {
		result = append(result, v);
	}

	return result
}

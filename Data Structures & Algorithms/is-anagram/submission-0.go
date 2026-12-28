func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	lettersS := make(map[byte]int, 0);
	lettersT := make(map[byte]int, 0);

	for i := 0; i < len(s); i++ {
		lettersS[s[i]] = lettersS[s[i]] + 1;
		lettersT[t[i]] = lettersT[t[i]] + 1;
	}

	for k, v := range lettersS {
		if lettersT[k] != v {
			return false
		}
	}

	return true
}

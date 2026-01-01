func lengthOfLongestSubstring(s string) int {
	var substr string
	var length int

	for _, r := range s {
		if !strings.ContainsRune(substr, r) {
			substr = substr + string(r)
			continue
		}
		length = max(length, len(substr))
		_, after, _ := strings.Cut(substr, string(r))
		substr = after + string(r)
	}

	return max(length, len(substr))
}

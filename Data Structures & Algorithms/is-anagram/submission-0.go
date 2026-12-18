func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	mps := make(map[byte]int)
	mpt := make(map[byte]int)
	for i, _ := range s {
		mps[s[i]]++
	}
	for i, _ := range t {
		mpt[t[i]]++
	}
	if len(mps) == len(mpt) {
		for k := range mps {
			if mps[k] != mpt[k] {
				return false
			}
		}
		return true
	} else {
		return false
	}
}

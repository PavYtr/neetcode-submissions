func groupAnagrams(strs []string) [][]string {

	mp := make(map[[26]int][]string)
	for _, str := range strs {
		var templ [26]int
		for _, b := range str {
			templ[b-'a'] += 1
		}
		mp[templ] = append(mp[templ], str)
	}

	ans := make([][]string, 0)
	for _, val := range mp {
		ans = append(ans, val)
	}
	return ans
}
func toAlphanumericLoop(str string) string {
	var b strings.Builder
	b.Grow(len(str))

	for _, r := range str {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return strings.ToLower(b.String())
}

func isPalindrome(s string) bool {
	s = toAlphanumericLoop(s)
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}
	}
	return true
}
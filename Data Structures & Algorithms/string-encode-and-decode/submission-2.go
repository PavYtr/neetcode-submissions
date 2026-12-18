import (
	// "fmt"
)

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	result := ""
	for _, letter := range strs {
		result += strconv.Itoa(len(letter)) + "#" + letter
	}
	return result
}

func (s *Solution) Decode(encoded string) []string {
	strs := []string{}
	for i := 0; i < len(encoded); {
		j := i
		for encoded[j] != '#' {
			j++
		}
		length, _ := strconv.Atoi(encoded[i:j])
		strs = append(strs, encoded[j+1:j+length+1])
		i = j + length + 1
	}
	return strs
}
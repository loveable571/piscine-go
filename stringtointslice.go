package piscine

func StringToIntSlice(str string) []int {
	// Convert string to rune slice first to handle Unicode characters properly
	runes := []rune(str)
	result := make([]int, len(runes))

	for i, r := range runes {
		result[i] = int(r)
	}
	return result
}

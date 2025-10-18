package piscine

func ToLower(s string) string {
	result := ""
	for _, char := range s {
		if char >= 'A' && char <= 'Z' {
			// Convert uppercase to lowercase by adding 32 to ASCII value
			result += string(char + 32)
		} else {
			result += string(char)
		}
	}
	return result
}

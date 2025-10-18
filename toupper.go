package piscine

func ToUpper(s string) string {
	result := ""
	for _, char := range s {
		if char >= 'a' && char <= 'z' {
			// Convert lowercase to uppercase by subtracting 32 from ASCII value
			result += string(char - 32)
		} else {
			result += string(char)
		}
	}
	return result
}

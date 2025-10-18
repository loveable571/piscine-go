package piscine

func Capitalize(s string) string {
	result := ""
	capitalizeNext := true

	for _, char := range s {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			// Alphanumeric character
			if capitalizeNext {
				// Capitalize first letter of word
				if char >= 'a' && char <= 'z' {
					result += string(char - 32) // Convert to uppercase
				} else {
					result += string(char)
				}
				capitalizeNext = false
			} else {
				// Lowercase rest of the word
				if char >= 'A' && char <= 'Z' {
					result += string(char + 32) // Convert to lowercase
				} else {
					result += string(char)
				}
			}
		} else {
			// Non-alphanumeric character
			result += string(char)
			capitalizeNext = true
		}
	}
	return result
}

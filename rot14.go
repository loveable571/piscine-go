package yourpackage

// Rot14 takes a string and returns a new string with each letter transformed by ROT14
func Rot14(s string) string {
	var result string

	// Iterate over each character in the input string
	for _, char := range s {
		// Check if the character is a lowercase letter
		if char >= 'a' && char <= 'z' {
			// Apply ROT14 shift within lowercase letters
			char = ((char - 'a' + 14) % 26) + 'a'
		} else if char >= 'A' && char <= 'Z' {
			// Apply ROT14 shift within uppercase letters
			char = ((char - 'A' + 14) % 26) + 'A'
		}

		// Append the transformed character to the result string
		result += string(char)
	}

	// Return the transformed string
	return result
}

package piscine

func AtoiBase(s string, base string) int {
	// Check if base is valid
	if !isValidBase(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	// Create a map for quick lookup of digit values
	baseMap := make(map[byte]int)
	for i := 0; i < baseLen; i++ {
		baseMap[base[i]] = i
	}

	// Convert string to integer in the given base
	for i := 0; i < len(s); i++ {
		char := s[i]
		digitValue, exists := baseMap[char]
		if !exists {
			return 0 // Character not in base
		}
		result = result*baseLen + digitValue
	}

	return result
}

func isValidBase(base string) bool {
	// Base must contain at least 2 characters
	if len(base) < 2 {
		return false
	}

	// Check for unique characters and no + or -
	seen := make(map[rune]bool)
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
		if seen[char] {
			return false // Duplicate character found
		}
		seen[char] = true
	}
	return true
}

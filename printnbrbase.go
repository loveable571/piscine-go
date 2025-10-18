package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// Check if base is valid
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)

	// Handle negative numbers
	if nbr < 0 {
		z01.PrintRune('-')
		// Handle minimum int value specially to avoid overflow
		if nbr == -9223372036854775808 {
			// For 64-bit systems, handle the special case
			PrintNbrBase(-(nbr / baseLen), base)
			z01.PrintRune(rune(base[-(nbr % baseLen)]))
			return
		}
		nbr = -nbr
	}

	// Convert number to the given base
	if nbr >= baseLen {
		PrintNbrBase(nbr/baseLen, base)
	}
	z01.PrintRune(rune(base[nbr%baseLen]))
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

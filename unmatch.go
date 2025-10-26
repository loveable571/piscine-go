package piscine

func Unmatch(a []int) int {
	// Create a slice to track paired status
	paired := make([]bool, len(a))

	// Try to pair each element with another identical element
	for i := 0; i < len(a); i++ {
		if paired[i] {
			continue // Skip if already paired
		}

		foundPair := false
		// Look for a matching pair starting from the next position
		for j := i + 1; j < len(a); j++ {
			if !paired[j] && a[i] == a[j] {
				// Found a pair, mark both as paired
				paired[i] = true
				paired[j] = true
				foundPair = true
				break
			}
		}

		// If no pair was found for this element, return it
		if !foundPair {
			return a[i]
		}
	}

	// If all elements were paired, return -1
	return -1
}

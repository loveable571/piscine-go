package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) <= 1 {
		return true
	}

	// Check the direction of the first valid comparison
	direction := 0
	for i := 0; i < len(a)-1 && direction == 0; i++ {
		direction = f(a[i], a[i+1])
	}

	// If all elements are equal, consider it sorted
	if direction == 0 {
		return true
	}

	// Check if all subsequent comparisons follow the same direction
	for i := 0; i < len(a)-1; i++ {
		comparison := f(a[i], a[i+1])
		// For ascending: all comparisons should be <= 0
		// For descending: all comparisons should be >= 0
		if direction > 0 {
			// Expecting descending order
			if comparison < 0 {
				return false
			}
		} else {
			// Expecting ascending order
			if comparison > 0 {
				return false
			}
		}
	}
	return true
}

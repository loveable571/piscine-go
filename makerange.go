package piscine

// MakeRange creates a slice of integers from min (inclusive) to max (exclusive).
func MakeRange(min, max int) []int {
	// If min >= max, return nil slice.
	if min >= max {
		return nil
	}

	// Create a slice with a length of max - min
	result := make([]int, max-min)

	// Fill the slice with values from min to max-1
	for i := 0; i < len(result); i++ {
		result[i] = min + i
	}

	// Return the populated slice
	return result
}

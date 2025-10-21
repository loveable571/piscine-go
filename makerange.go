package piscine

func MakeRange(min, max int) []int {
	// If min is greater than or equal to max, return nil
	if min >= max {
		return nil
	}

	// Create a slice with the size of max - min
	result := make([]int, max-min)

	// Fill the slice with values from min to max-1
	for i := 0; i < len(result); i++ {
		result[i] = min + i
	}

	// Return the populated slice
	return result
}

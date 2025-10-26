package piscine

func Compact(ptr *[]string) int {
	// Create a new slice to store non-zero values
	compacted := []string{}

	// Count non-zero elements and add them to the new slice
	for _, str := range *ptr {
		if str != "" {
			compacted = append(compacted, str)
		}
	}

	// Update the original slice
	*ptr = compacted

	// Return the number of non-zero elements
	return len(compacted)
}

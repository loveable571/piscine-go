func RecursiveFactorial(nb int) int {
	// Handle negative numbers (invalid input)
	if nb < 0 {
		return 0
	}

	// Base case: factorial of 0 is 1
	if nb == 0 {
		return 1
	}

	// Check for overflow before recursing
	if nb > 20 {
		return 0
	}

	// Recursive case: n! = n * (n-1)!
	result := nb * RecursiveFactorial(nb-1)

	return result
}
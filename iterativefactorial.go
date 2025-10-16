package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}

	result := 1
	for i := 2; i <= nb; i++ {
		// Check for overflow (very basic check for int range)
		if result > (1<<63-1)/i { // assuming int is 64-bit
			return 0
		}
		result *= i
	}
	return result
}

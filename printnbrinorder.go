package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n < 0 {
		return
	}

	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// Count frequency of each digit
	digits := [10]int{}

	// Extract digits and count them
	for n > 0 {
		digit := n % 10
		digits[digit]++
		n = n / 10
	}

	// Print digits in ascending order (0-9)
	for i := 0; i < 10; i++ {
		for j := 0; j < digits[i]; j++ {
			z01.PrintRune(rune(i) + '0')
		}
	}
}

package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	for i := 99; i >= 1; i-- {
		for j := i - 1; j >= 0; j-- {
			// Print the first number i
			printTwoDigitNumber(i)
			// Print a space
			z01.PrintRune(' ')
			// Print the second number j
			printTwoDigitNumber(j)

			// Print a comma and space if it's not the last combination
			if !(i == 1 && j == 0) {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
}

// Helper function to print a two-digit number
func printTwoDigitNumber(n int) {
	// Get tens place
	tens := n / 10
	// Get ones place
	ones := n % 10

	// Print the tens digit
	z01.PrintRune(rune(tens + '0'))
	// Print the ones digit
	z01.PrintRune(rune(ones + '0'))
}

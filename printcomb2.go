package main

import "github.com/01-edu/z01"

func PrintComb2() {
	for a := 0; a <= 98; a++ {
		for b := a + 1; b <= 99; b++ {
			// Print first two-digit number
			z01.PrintRune(rune('0' + a/10))
			z01.PrintRune(rune('0' + a%10))
			z01.PrintRune(' ')

			// Print second two-digit number
			z01.PrintRune(rune('0' + b/10))
			z01.PrintRune(rune('0' + b%10))

			// Don't print comma and space after the last combination
			if a != 98 || b != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}

func main() {
	PrintComb2()
}

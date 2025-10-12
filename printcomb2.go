package student

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := 0; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {
			// Print first two-digit number
			z01.PrintRune('0' + byte(i/10))
			z01.PrintRune('0' + byte(i%10))
			z01.PrintRune(' ')

			// Print second two-digit number
			z01.PrintRune('0' + byte(j/10))
			z01.PrintRune('0' + byte(j%10))

			// Add comma and space if not the last combination
			if i != 98 || j != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}

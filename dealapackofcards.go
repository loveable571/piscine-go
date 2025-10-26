package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	// Player 1: deck[0], deck[1], deck[2]
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('1')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	printNumber(deck[0])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printNumber(deck[1])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printNumber(deck[2])
	z01.PrintRune('\n')

	// Player 2: deck[3], deck[4], deck[5]
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('2')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	printNumber(deck[3])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printNumber(deck[4])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printNumber(deck[5])
	z01.PrintRune('\n')

	// Player 3: deck[6], deck[7], deck[8]
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('3')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	printNumber(deck[6])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printNumber(deck[7])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printNumber(deck[8])
	z01.PrintRune('\n')

	// Player 4: deck[9], deck[10], deck[11]
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('4')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	printNumber(deck[9])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printNumber(deck[10])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printNumber(deck[11])
	z01.PrintRune('\n')
}

func printNumber(n int) {
	if n < 10 {
		z01.PrintRune(rune('0' + n))
	} else if n == 10 {
		z01.PrintRune('1')
		z01.PrintRune('0')
	} else if n == 11 {
		z01.PrintRune('1')
		z01.PrintRune('1')
	} else if n == 12 {
		z01.PrintRune('1')
		z01.PrintRune('2')
	}
}

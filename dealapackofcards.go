package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	// Player 1
	printPlayer(1, deck[0], deck[1], deck[2])
	// Player 2
	printPlayer(2, deck[3], deck[4], deck[5])
	// Player 3
	printPlayer(3, deck[6], deck[7], deck[8])
	// Player 4
	printPlayer(4, deck[9], deck[10], deck[11])
}

func printPlayer(playerNum, card1, card2, card3 int) {
	// Print "Player X: "
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('0' + playerNum)
	z01.PrintRune(':')
	z01.PrintRune(' ')

	// Print cards
	printCard(card1)
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(card2)
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(card3)
	z01.PrintRune('\n')
}

func printCard(card int) {
	if card < 10 {
		z01.PrintRune('0' + card)
	} else {
		// Handle two-digit numbers (10, 11, 12)
		z01.PrintRune('1')
		z01.PrintRune('0' + (card - 10))
	}
}

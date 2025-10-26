package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	// Since we know there are exactly 12 cards and 4 players
	players := 4
	cardsPerPlayer := 3

	for player := 0; player < players; player++ {
		// Print "Player X: "
		z01.PrintRune('P')
		z01.PrintRune('l')
		z01.PrintRune('a')
		z01.PrintRune('y')
		z01.PrintRune('e')
		z01.PrintRune('r')
		z01.PrintRune(' ')
		z01.PrintRune('1' + byte(player))
		z01.PrintRune(':')
		z01.PrintRune(' ')

		// Print the cards for this player
		start := player * cardsPerPlayer
		end := start + cardsPerPlayer

		for i := start; i < end; i++ {
			// Print the card number
			card := deck[i]
			if card >= 10 {
				z01.PrintRune('1')
				z01.PrintRune('0' + byte(card-10))
			} else {
				z01.PrintRune('0' + byte(card))
			}

			// Print comma and space if not last card
			if i < end-1 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}

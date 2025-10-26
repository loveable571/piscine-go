package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	players := 4
	cardsPerPlayer := len(deck) / players

	for player := 0; player < players; player++ {
		// Print "Player X: "
		printString("Player ")
		printNumber(player + 1)
		printString(": ")

		// Print the cards for this player
		start := player * cardsPerPlayer
		end := start + cardsPerPlayer

		for i := start; i < end; i++ {
			printNumber(deck[i])
			if i < end-1 {
				printString(", ")
			}
		}
		z01.PrintRune('\n')
	}
}

// Helper function to print a string using z01.PrintRune
func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

// Helper function to print a number using z01.PrintRune
func printNumber(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	if n >= 10 {
		printNumber(n / 10)
	}
	z01.PrintRune(rune('0' + n%10))
}

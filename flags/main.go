package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the arguments passed to the program (excluding the program name itself)
	args := os.Args[1:]

	// Loop through the arguments in reverse order
	for i := len(args) - 1; i >= 0; i-- {
		// Print each argument character by character using z01.PrintRune
		for _, r := range args[i] {
			z01.PrintRune(r)
		}
	}
	// Print a newline after printing all arguments
	z01.PrintRune('\n')
}

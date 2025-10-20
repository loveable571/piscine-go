package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// os.Args[0] is the program name
	programName := os.Args[0]

	// Loop through each rune in the program name and print it
	for _, r := range programName {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n') // Print a new line after the program name
}

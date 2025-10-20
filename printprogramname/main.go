package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// os.Args[0] is the program name
	programName := os.Args[0]

	// Loop through each character of the program name and print it
	for _, r := range programName {
		z01.PrintRune(r)
	}

	// Print a newline after the program name
	z01.PrintRune('\n')
}

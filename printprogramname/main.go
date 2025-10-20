package main

import (
	"os"
	"path/filepath"

	"github.com/01-edu/z01"
)

func main() {
	// Get the program name (last part of the path)
	programName := filepath.Base(os.Args[0])

	// Loop through each character of the program name and print it
	for _, r := range programName {
		z01.PrintRune(r)
	}

	// Print a newline after the program name
	z01.PrintRune('\n')
}

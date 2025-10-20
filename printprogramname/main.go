package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the program name, which is the last part of os.Args[0]
	programName := os.Args[0]

	// Manually find the last occurrence of '/'
	// We will start printing from the character after the last '/'
	lastSlashIndex := 0
	for i := range programName {
		if programName[i] == '/' {
			lastSlashIndex = i + 1
		}
	}
	programName = programName[lastSlashIndex:]

	// Loop through each character of the program name and print it
	for _, r := range programName {
		z01.PrintRune(r)
	}

	// Print a newline after the program name
	z01.PrintRune('\n')
}

package main

import (
	"os"
	"strings"

	"github.com/01-edu/z01"
)

func main() {
	// Get the arguments passed to the program (excluding the program name itself)
	args := os.Args[1:]

	// Loop through the arguments in reverse order
	for i := len(args) - 1; i >= 0; i-- {
		// Check if the argument starts with a flag (e.g., "-i=")
		if strings.Contains(args[i], "=") {
			// Split the argument into key-value (e.g., "-i=v2" -> "v2")
			parts := strings.Split(args[i], "=")
			// Print the value part after the '='
			for _, r := range parts[1] {
				z01.PrintRune(r)
			}
		} else {
			// Print the argument as is if there's no '='
			for _, r := range args[i] {
				z01.PrintRune(r)
			}
		}
	}

	// Print a newline after printing all arguments
	z01.PrintRune('\n')
}

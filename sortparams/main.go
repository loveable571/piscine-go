package main

import (
	"os"
)

func main() {
	args := os.Args[1:]

	// Simple bubble sort for ASCII order
	for i := 0; i < len(args); i++ {
		for j := i + 1; j < len(args); j++ {
			if args[i] > args[j] {
				args[i], args[j] = args[j], args[i]
			}
		}
	}

	// Print sorted arguments
	for _, arg := range args {
		os.Stdout.WriteString(arg + "\n")
	}
}

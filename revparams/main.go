package main

import (
	"os"
)

func main() {
	args := os.Args[1:]

	// Print arguments in reverse order
	for i := len(args) - 1; i >= 0; i-- {
		os.Stdout.WriteString(args[i] + "\n")
	}
}

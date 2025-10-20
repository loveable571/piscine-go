package main

import (
	"os"
)

func main() {
	// Start from index 1 to skip the program name
	for i := 1; i < len(os.Args); i++ {
		os.Stdout.WriteString(os.Args[i] + "\n")
	}
}

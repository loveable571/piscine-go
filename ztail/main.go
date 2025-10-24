package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "Usage: go run . -c <number> <file1> [file2 ...]")
		os.Exit(1)
	}

	// Check if first argument is -c
	if os.Args[1] != "-c" {
		fmt.Fprintln(os.Stderr, "Error: first argument must be -c")
		os.Exit(1)
	}

	// Parse the number after -c
	numBytes, err := strconv.Atoi(os.Args[2])
	if err != nil || numBytes <= 0 {
		fmt.Fprintln(os.Stderr, "Error: -c requires a positive integer")
		os.Exit(1)
	}

	files := os.Args[3:]
	hasError := false

	for i, filename := range files {
		// Print separator between files (except for the first one)
		if i > 0 {
			fmt.Println()
		}

		// Print file header if multiple files
		if len(files) > 1 {
			fmt.Printf("==> %s <==\n", filename)
		}

		// Read and process the file
		content, err := os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open %s: no such file or directory\n", filename)
			hasError = true
			continue
		}

		// Handle the content based on number of bytes requested
		if len(content) <= numBytes {
			// If file is smaller than requested bytes, print entire content
			fmt.Print(string(content))
		} else {
			// Print only the last 'numBytes' bytes
			fmt.Print(string(content[len(content)-numBytes:]))
		}
	}

	// Exit with error status if any file had issues
	if hasError {
		os.Exit(1)
	}
}

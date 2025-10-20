package main

import (
	"os"
)

func main() {
	args := os.Args[1:]
	upper := false
	startIndex := 0

	// Check for --upper flag
	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		startIndex = 1
	}

	// Process each argument
	for i := startIndex; i < len(args); i++ {
		num := 0
		valid := true

		// Convert string to number and check if it's valid
		for _, ch := range args[i] {
			if ch < '0' || ch > '9' {
				valid = false
				break
			}
			num = num*10 + int(ch-'0')
		}

		// Check if number is in valid alphabet range (1-26)
		if valid && num >= 1 && num <= 26 {
			letter := 'a' + rune(num-1)
			if upper {
				letter = 'A' + rune(num-1)
			}
			os.Stdout.WriteString(string(letter))
		} else {
			os.Stdout.WriteString(" ")
		}
	}

	// Add newline at the end
	if len(args) > startIndex {
		os.Stdout.WriteString("\n")
	}
}

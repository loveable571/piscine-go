package main

import (
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	var insertStr string
	var order bool
	var mainStr string

	// Process all arguments
	for i := 0; i < len(args); i++ {
		arg := args[i]

		// Check for insert flags with = sign
		if len(arg) >= 4 && arg[0] == '-' {
			if len(arg) > 9 && arg[:9] == "--insert=" {
				insertStr = arg[9:]
				continue
			}
			if len(arg) > 3 && arg[:3] == "-i=" {
				insertStr = arg[3:]
				continue
			}
		}

		// Check for separate flag and value
		if arg == "-i" || arg == "--insert" {
			if i+1 < len(args) {
				insertStr = args[i+1]
				i++ // skip the next argument
			}
			continue
		}

		// Check for order flags
		if arg == "-o" || arg == "--order" {
			order = true
			continue
		}

		// If we get here, it's the main string
		if mainStr == "" {
			mainStr = arg
		}
	}

	// Apply insert if specified
	if insertStr != "" {
		if mainStr == "" {
			mainStr = insertStr
		} else {
			mainStr = mainStr + insertStr
		}
	}

	// Apply order if specified
	if order && mainStr != "" {
		mainStr = sortString(mainStr)
	}

	// Print result
	if mainStr != "" {
		os.Stdout.WriteString(mainStr + "\n")
	}
}

func sortString(s string) string {
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		for j := i + 1; j < len(runes); j++ {
			if runes[i] > runes[j] {
				runes[i], runes[j] = runes[j], runes[i]
			}
		}
	}
	return string(runes)
}

func printHelp() {
	os.Stdout.WriteString("--insert\n")
	os.Stdout.WriteString("  -i\n")
	os.Stdout.WriteString("         This flag inserts the string into the string passed as argument.\n")
	os.Stdout.WriteString("--order\n")
	os.Stdout.WriteString("  -o\n")
	os.Stdout.WriteString("         This flag will behave like a boolean, if it is called it will order the argument.\n")
}

package main

import (
	"fmt"
)

func FirstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0 // return zero rune if string is empty
}

func main() {
	fmt.Printf("%c\n", FirstRune("Hello"))  // Output: H
	fmt.Printf("%c\n", FirstRune("Привет")) // Output: П
	fmt.Printf("%c\n", FirstRune("こんにちは"))  // Output: こ
	fmt.Printf("%c\n", FirstRune(""))       // Output: (empty)
}

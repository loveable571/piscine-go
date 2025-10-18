package piscine

func LastRune(s string) rune {
	// Get the last character of the string as a rune
	return rune(s[len(s)-1])
}

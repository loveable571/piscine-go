package piscine

import "strings"

func ShoppingSummaryCounter(str string) map[string]int {
	if str == "" {
		return map[string]int{}
	}

	// Split the string into individual items
	items := strings.Split(str, " ")

	// Create a map to store item counts
	summary := make(map[string]int)

	// Count each item
	for _, item := range items {
		summary[item]++
	}

	return summary
}

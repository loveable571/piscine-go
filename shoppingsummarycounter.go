package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	currentItem := ""

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			if currentItem != "" {
				summary[currentItem]++
				currentItem = ""
			}
			// Skip consecutive spaces without adding empty strings
		} else {
			currentItem += string(str[i])
		}
	}

	// Don't forget the last item
	if currentItem != "" {
		summary[currentItem]++
	}

	return summary
}

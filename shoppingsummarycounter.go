package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	if str == "" {
		return map[string]int{}
	}

	summary := make(map[string]int)
	currentItem := ""

	// Manually split the string by spaces
	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			if currentItem != "" {
				summary[currentItem]++
				currentItem = ""
			}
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

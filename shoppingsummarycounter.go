package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	currentItem := ""

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			summary[currentItem]++
			currentItem = ""
		} else {
			currentItem += string(str[i])
		}
	}

	// Add the last item
	summary[currentItem]++

	return summary
}

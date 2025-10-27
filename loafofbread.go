package piscine

func LoafOfBread(str string) string {
	// Count non-space characters
	nonSpaceCount := 0
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			nonSpaceCount++
		}
	}

	if nonSpaceCount < 5 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	charsAdded := 0

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			continue
		}

		if charsAdded > 0 && charsAdded%6 == 0 {
			// Skip this character (every 6th non-space character gets skipped)
			continue
		}

		result += string(str[i])
		count++
		charsAdded++

		if count == 5 && i < len(str)-1 {
			// Check if there are more non-space characters after this group
			hasMore := false
			for j := i + 1; j < len(str); j++ {
				if str[j] != ' ' {
					hasMore = true
					break
				}
			}
			if hasMore {
				result += " "
				count = 0
			}
		}
	}

	return result + "\n"
}

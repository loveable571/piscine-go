package piscine

func LoafOfBread(str string) string {
	// Count non-space characters to check minimum length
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
	skipNext := false

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			continue // ignore spaces
		}

		if skipNext {
			skipNext = false
			continue // skip one character after every 5 characters
		}

		result += string(str[i])
		count++

		if count == 5 {
			// Check if there are more non-space characters after current position
			hasMore := false
			for j := i + 1; j < len(str); j++ {
				if str[j] != ' ' {
					hasMore = true
					break
				}
			}
			if hasMore {
				result += " "
			}
			count = 0
			skipNext = true
		}
	}

	return result + "\n"
}

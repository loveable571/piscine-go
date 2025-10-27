package piscine

func LoafOfBread(str string) string {
	// First, count non-space characters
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
	i := 0
	skipNext := false

	for i < len(str) {
		if skipNext {
			if str[i] != ' ' {
				skipNext = false
			}
			i++
			continue
		}

		if str[i] == ' ' {
			i++
			continue
		}

		result += string(str[i])
		count++

		if count == 5 {
			if i+1 < len(str) {
				result += " "
			}
			count = 0
			skipNext = true
		}
		i++
	}

	return result + "\n"
}

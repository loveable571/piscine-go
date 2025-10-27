package piscine

func LoafOfBread(str string) string {
	if len(str) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0
	i := 0

	for i < len(str) {
		if str[i] == ' ' {
			i++
			continue
		}

		if count == 5 {
			result += " "
			count = 0
			i++ // skip next character
			continue
		}

		result += string(str[i])
		count++
		i++
	}

	return result + "\n"
}

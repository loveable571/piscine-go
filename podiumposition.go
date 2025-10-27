package piscine

func PodiumPosition(podium [][]string) [][]string {
	length := len(podium)
	result := make([][]string, length)

	for i := 0; i < length; i++ {
		result[i] = podium[length-1-i]
	}

	return result
}

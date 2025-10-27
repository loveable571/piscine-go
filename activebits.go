package piscine

func ActiveBits(n int) int {
	count := 0

	for n != 0 {
		count += n & 1 // Check if the least significant bit is 1
		n = n >> 1     // Shift right to check the next bit
	}

	return count
}

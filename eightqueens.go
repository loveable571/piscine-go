package piscine

func EightQueens() {
	var positions [8]int // positions[col] = row of queen in that column
	for i := 0; i < 8; i++ {
		positions[i] = -1
	}

	var isSafe func(col, row int) bool
	isSafe = func(col, row int) bool {
		for prevCol := 0; prevCol < col; prevCol++ {
			prevRow := positions[prevCol]
			if prevRow == row || (prevCol-prevCol == col-row) || (prevCol-prevCol == row-col) {
				continue
			}
			if prevRow == row || abs(prevRow-row) == abs(prevCol-col) {
				return false
			}
		}
		return true
	}

	var abs func(x int) int
	abs = func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	var printSolution func()
	printSolution = func() {
		var output [8]byte
		for i := 0; i < 8; i++ {
			// Convert row (0-7) to char '1' to '8'
			output[i] = byte(positions[i] + '1')
		}
		// Assume piscine.PrintStr prints string, you can replace with your own print method
		PrintStr(string(output[:]))
		PrintStr("\n")
	}

	var solve func(col int)
	solve = func(col int) {
		if col == 8 {
			printSolution()
			return
		}
		for row := 0; row < 8; row++ {
			if isSafe(col, row) {
				positions[col] = row
				solve(col + 1)
			}
		}
	}

	solve(0)
}

// Replace this stub with your actual print function provided by piscine or your environment
func PrintStr(s string) {
	// This is a placeholder. Your environment likely provides a print function.
}

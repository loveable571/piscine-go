package piscine

func EightQueens() {
	var positions [8]int
	for i := 0; i < 8; i++ {
		positions[i] = -1
	}

	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	isSafe := func(col, row int) bool {
		for prevCol := 0; prevCol < col; prevCol++ {
			prevRow := positions[prevCol]
			if prevRow == row || abs(prevRow-row) == abs(prevCol-col) {
				return false
			}
		}
		return true
	}

	printSolution := func() {
		var output [8]byte
		for i := 0; i < 8; i++ {
			output[i] = byte(positions[i] + '1') // convert 0-based row to '1'-'8'
		}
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

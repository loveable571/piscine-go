package piscine

import "fmt"

func isSafe(positions []int, col int, row int) bool {
	for prevCol := 0; prevCol < col; prevCol++ {
		prevRow := positions[prevCol]
		// Check same row or diagonal conflict
		if prevRow == row || prevCol-prevCol == col-row || prevCol-prevCol == row-col {
			continue
		}
		if prevRow == row || abs(prevRow-row) == abs(prevCol-col) {
			return false
		}
	}
	return true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func solve(positions []int, col int) {
	if col == 8 {
		// Print the solution: positions are 0-indexed, output 1-indexed
		for i := 0; i < 8; i++ {
			fmt.Print(positions[i] + 1)
		}
		fmt.Println()
		return
	}

	for row := 0; row < 8; row++ {
		if isSafe(positions, col, row) {
			positions[col] = row
			solve(positions, col+1)
		}
	}
}

func EightQueens() {
	positions := make([]int, 8)
	solve(positions, 0)
}

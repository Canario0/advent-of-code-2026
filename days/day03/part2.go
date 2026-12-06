package day03

import (
	"strings"
)

func solvePart2(data []string) int {
	size := len(data)
	grid := make([][]string, 0, size)
	for _, s := range data {
		grid = append(grid, strings.Split(s, ""))
	}

	count := 0
	limit := size - 1
	for i, row := range grid[0:limit] {
		for j := range row[0:limit] {
			for x := 1; x <= limit && i+x < size && j+x < size; x++ {
				if hasSquare(grid, i, j, x, 0) {
					count++
				}
				if x > 1 {
					for r := 1; r < x; r++ {
						if hasSquare(grid, i, j, x, r) {
							count++
						}
					}
				}
			}
		}
	}
	return count
}

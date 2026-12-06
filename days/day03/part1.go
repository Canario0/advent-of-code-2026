package day03

import (
	"strings"
)

const tree = "#"

func solvePart1(data []string) int {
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
			}
		}
	}
	return count
}

func hasSquare(grid [][]string, i, j, size, rotation int) bool {
	return grid[i][j+rotation] == tree && grid[i+rotation][j+size] == tree && grid[i+size-rotation][j] == tree && grid[i+size][j+size-rotation] == tree
}

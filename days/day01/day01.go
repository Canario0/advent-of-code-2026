// Package day01 solves https://adventofcode.com/2026/day/1
package day01

import "github.com/Canario0/advent-of-code-2026/internal/utils"

// parse turns the raw input into the data structure used by both parts.
func parse(input string) []int {
	raw := utils.Lines(input)
	ids := make([]int, len(raw))
	for i, v := range raw {
		ids[i] = utils.Atoi(v)
	}
	return ids
}

// Solve runs part one, or part two when partTwo is true.
func Solve(input string, partTwo bool) int {
	data := parse(input)
	if partTwo {
		return solvePart2(data)
	}
	return solvePart1(data)
}

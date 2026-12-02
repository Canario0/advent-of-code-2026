// Package day02 solves https://adventofcode.com/2026/day/2
package day02

import "github.com/Canario0/advent-of-code-2026/internal/utils"

// parse turns the raw input into the data structure used by both parts.
func parse(input string) string {
	return utils.Lines(input)[0]
}

// Solve runs part one, or part two when partTwo is true.
func Solve(input string, partTwo bool) int {
	data := parse(input)
	if partTwo {
		return solvePart2(data)
	}
	return solvePart1(data)
}

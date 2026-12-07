package day05

import (
	"strings"
)

func solvePart2(data []string) int {
	commands := parseCommands(strings.Split(data[0], " "))
	set := make(map[int]bool)
	pendingEvaluation := []int{0}
	for len(pendingEvaluation) >= 1 {
		display := pendingEvaluation[0]
		pendingEvaluation = pendingEvaluation[1:]
		for _, command := range commands {
			newDisplay := command(display)
			if !set[newDisplay] && newDisplay <= 9999 {
				pendingEvaluation = append(pendingEvaluation, newDisplay)
				set[newDisplay] = true
			}
		}
	}
	total := 0
	for key := range set {
		total += key
	}
	return total
}

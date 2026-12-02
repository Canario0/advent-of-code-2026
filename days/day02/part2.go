package day02

import (
	"cmp"
	"slices"
	"strings"
)

func solvePart2(program string) int {
	sortedProgram := sortProgram(program)
	current := rune(sequence[0])
	total := 0
	for _, target := range sortedProgram {
		total += distance(strings.IndexRune(sequence, current), strings.IndexRune(sequence, target))
		current = target
	}
	return total
}

func sortProgram(program string) string {
	sortedProgram := []rune(program)
	slices.SortFunc(sortedProgram, func(a, b rune) int {
		return cmp.Compare(distance(0, strings.IndexRune(sequence, b)), distance(0, strings.IndexRune(sequence, a)))
	})
	return string(sortedProgram)
}

func distance(from int, to int) int {
	lenght := len(sequence)
	total := (to - from + lenght) % lenght
	if total == 0 {
		return lenght
	}
	return total
}

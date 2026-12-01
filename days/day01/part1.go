package day01

import (
	"cmp"
	"maps"
	"slices"
)

func solvePart1(data []int) int {
	count := make(map[int]int)
	for _, id := range data {
		count[id]++
	}
	keys := slices.SortedFunc(maps.Keys(count), func(a int, b int) int {
		return cmp.Compare(count[b], count[a])
	})
	return keys[0] * keys[1] * keys[2]
}

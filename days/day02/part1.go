package day02

import (
	"iter"
)

const sequence = "roygbv"

func solvePart1(program string) int {
	totalDistance := 0
	next, stop := iter.Pull(getWaypoints())
	defer stop()
	nextWaypoint := func() rune {
		r, ok := next()
		if !ok {
			panic("Error in the waypoint generator")
		}
		return r
	}
	start := nextWaypoint()
	for _, targetWaypoint := range program {
		distance := 0
		if start == targetWaypoint {
			start = nextWaypoint()
			distance++
		}
		for currentWaypoint := start; currentWaypoint != targetWaypoint; currentWaypoint = nextWaypoint() {
			distance++
		}
		start = targetWaypoint
		totalDistance += distance
	}
	return totalDistance
}

func getWaypoints() iter.Seq[rune] {
	return func(yield func(rune) bool) {
		i := 0
		for {
			if !yield(rune(sequence[i%len(sequence)])) {
				return
			}
			i++
		}
	}
}

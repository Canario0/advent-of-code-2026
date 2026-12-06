package day03

import (
	"fmt"
	"os"
	"testing"

	"github.com/Canario0/advent-of-code-2026/internal/utils"
)

const example1 = `#####
#....
#....
#....
#...#`

const example2 = `.#..#
.....
.....
.#..#
.....`

const example3 = `.....
.....
.##..
.##..
.....`

const example4 = `#.###
.##.#
##.##
.#.#.
.##.#`

const example5 = `#..#
.##.
.##.
#..#`

const example6 = `#...#
.....
..#.#
.....
#.#.#`

const example7 = `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`

const example8 = `.##..
.##.#
.....
#.##.
..##.`

const example9 = `#.#.#
.....
#.#.#
.....
#.#.#`

const example10 = `#####
#####
#####
#####
#####`

const p2Example1 = `#...#
.....
.....
.....
#...#`

const p2Example2 = `.#...
....#
.....
#....
...#.`

const p2Example3 = `..#..
.....
#...#
.....
..#..`

const p2Example4 = `....#..
.......
#......
.......
......#
.......
..#....`

const p2Example5 = `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

const p2Example6 = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

const p2Example7 = `#######
#######
#######
#######
#######
#######
#######`

func TestD3(t *testing.T) {
	tests := []struct {
		name    string
		input   string // "" = read the real input file
		partTwo bool
		want    string // "" = answer not known yet, the case is skipped
	}{
		{name: "D3P1: Example Input", input: example1, want: "1"},
		{name: "D3P1: Example Input2", input: example2, want: "1"},
		{name: "D3P1: Example Input3", input: example3, want: "1"},
		{name: "D3P1: Example Input4", input: example4, want: "1"},
		{name: "D3P1: Example Input5", input: example5, want: "2"},
		{name: "D3P1: Example Input6", input: example6, want: "2"},
		{name: "D3P1: Example Input7", input: example7, want: "2"},
		{name: "D3P1: Example Input8", input: example8, want: "2"},
		{name: "D3P1: Example Input9", input: example9, want: "5"},
		{name: "D3P1: Example Input10", input: example10, want: "30"},
		{name: "D3P1: Actual Input", want: "285"},
		{name: "D3P2: Example Input", input: p2Example1, partTwo: true, want: "1"},
		{name: "D3P2: Example Input2", input: p2Example2, partTwo: true, want: "1"},
		{name: "D3P2: Example Input3", input: p2Example3, partTwo: true, want: "1"},
		{name: "D3P2: Example Input4", input: p2Example4, partTwo: true, want: "1"},
		{name: "D3P2: Example Input5", input: p2Example5, partTwo: true, want: "6"},
		{name: "D3P2: Example Input6", input: p2Example6, partTwo: true, want: "6"},
		{name: "D3P2: Example Input7", input: example4, partTwo: true, want: "5"},
		{name: "D3P2: Example Input8", input: p2Example7, partTwo: true, want: "196"},
		{name: "D3P2: Actual Input", partTwo: true, want: "912"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := tc.input
			if input == "" {
				data, err := utils.ReadFile(utils.InputPath())
				if os.IsNotExist(err) {
					t.Skip("no input file, run: task input -- -day 3")
				}
				if err != nil {
					t.Fatal(err)
				}
				input = data
			}
			got := fmt.Sprint(Solve(input, tc.partTwo))
			if tc.want == "" {
				t.Skipf("expected value not set yet (got %s)", got)
			}
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

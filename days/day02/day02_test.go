package day02

import (
	"fmt"
	"os"
	"testing"

	"github.com/Canario0/advent-of-code-2026/internal/utils"
)

func TestD2(t *testing.T) {
	tests := []struct {
		name    string
		real    bool // use the real input file instead of the example
		input   string
		partTwo bool
		want    string // "" = answer not known yet, the case is skipped
	}{
		{name: "D2P1: Example Input", input: "obbvb", want: "16"},
		{name: "D2P1: Example Input2", input: "roygbv", want: "11"},
		{name: "D2P1: Example Input3", input: "vbgyor", want: "30"},
		{name: "D2P1: Example Input4", input: "vvvvvv", want: "35"},
		{name: "D2P1: Actual Input", real: true, want: "3697"},
		{name: "D2P2: Example Input", input: "rybryb", partTwo: true, want: "32"},
		{name: "D2P2: Example Input2", input: "vrvbvg", partTwo: true, want: "33"},
		{name: "D2P2: Example Input3", input: "groovyyoyo", partTwo: true, want: "55"},
		{name: "D2P2: Example Input4", input: "roygbvroygbvroygbv", partTwo: true, want: "103"},
		{name: "D2P2: Actual Input", real: true, partTwo: true, want: "6109"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := tc.input
			if tc.real {
				data, err := utils.ReadFile(utils.InputPath())
				if os.IsNotExist(err) {
					t.Skip("no input file, run: task input -- -day 2")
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

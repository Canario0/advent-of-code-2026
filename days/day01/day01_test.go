package day01

import (
	"fmt"
	"os"
	"testing"

	"github.com/Canario0/advent-of-code-2026/internal/utils"
)

const example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestD1(t *testing.T) {
	tests := []struct {
		name    string
		real    bool // use the real input file instead of the example
		partTwo bool
		want    string // "" = answer not known yet, the case is skipped
	}{
		{name: "D1P1: Example Input", want: "186276"},
		{name: "D1P1: Actual Input", real: true, want: "136963232"},
		{name: "D1P2: Example Input", partTwo: true, want: "193050"},
		{name: "D1P2: Actual Input", real: true, partTwo: true, want: "482478000"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := example
			if tc.real {
				data, err := utils.ReadFile(utils.InputPath())
				if os.IsNotExist(err) {
					t.Skip("no input file, run: task input -- -day 1")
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

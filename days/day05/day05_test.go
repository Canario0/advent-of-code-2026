package day05

import (
	"fmt"
	"os"
	"testing"

	"github.com/Canario0/advent-of-code-2026/internal/utils"
)

const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestD5(t *testing.T) {
	tests := []struct {
		name    string
		input   string // "" = read the real input file
		partTwo bool
		want    string // "" = answer not known yet, the case is skipped
	}{
		{name: "D5P1: Example Input", input: example, want: "4268"},
		{name: "D5P1: Actual Input", want: "17661"},
		{name: "D5P2: Example Input", input: example, partTwo: true, want: "35332647"},
		{name: "D5P2: Actual Input", partTwo: true, want: "42533537"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := tc.input
			if input == "" {
				data, err := utils.ReadFile(utils.InputPath())
				if os.IsNotExist(err) {
					t.Skip("no input file, run: task input -- -day 5")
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

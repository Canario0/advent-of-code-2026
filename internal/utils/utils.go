// Package utils contains helpers shared by every day solution.
package utils

import (
	"io"
	"iter"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// ReadFile returns the content of a file with Windows line endings normalised.
func ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
}

func ReadStdin() (string, error) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
}

// InputPath returns the path of the `input` file living next to the caller's
// source file (e.g. days/day01/input when called from days/day01).
func InputPath() string {
	_, file, _, _ := runtime.Caller(1)
	return filepath.Join(filepath.Dir(file), "input")
}

// Lines splits the input in lines, dropping the trailing empty line.
func Lines(input string) []string {
	input = strings.TrimRight(input, "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

// Blocks splits the input in groups separated by a blank line.
func Blocks(input string) []string {
	input = strings.TrimRight(input, "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n\n")
}

// Atoi converts a string to int, panicking on error (inputs are trusted).
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

// Itoa converts a int to string
func Itoa(i int) string {
	return strconv.Itoa(i)
}

// Ints parses every whitespace/comma separated integer of a line.
func Ints(s string) []int {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\t'
	})
	out := make([]int, 0, len(fields))
	for _, f := range fields {
		out = append(out, Atoi(f))
	}
	return out
}

// Product yields every r-length sequence of elements of s, with repetition,
// in lexicographic order (like Python's itertools.product(s, repeat=r)).
func Product[T any](s []T, r int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		n := len(s)
		if r < 0 || (n == 0 && r > 0) {
			return
		}
		idx := make([]int, r)
		p := make([]T, r)
		for {
			for i, j := range idx {
				p[i] = s[j]
			}
			if !yield(slices.Clone(p)) {
				return
			}
			i := r - 1
			for i >= 0 && idx[i] == n-1 {
				idx[i] = 0
				i--
			}
			if i < 0 {
				return
			}
			idx[i]++
		}
	}
}

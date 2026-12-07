package day05

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/Canario0/advent-of-code-2026/internal/utils"
)

var (
	appendCommandPattern   = regexp.MustCompile(`\[(\d+)\]`)
	multiplyCommandPattern = regexp.MustCompile(`\[\*(\d+)\]`)
	divideCommandPattern   = regexp.MustCompile(`\[/(\d+)\]`)
	replaceCommandPattern  = regexp.MustCompile(`\[(\d+)->(\d+)\]`)
	octCommandString       = "[oct]"
	rightMostCommandString = "[bksp]"
)

func solvePart1(data []string) int {
	commands := parseCommands(strings.Split(data[0], " "))
	set := make(map[int]struct{})
	for _, command := range commands {
		set[command(0)] = struct{}{}
	}
	for commandRow := range utils.Product(commands, 2) {
		display := 0
		for _, command := range commandRow {
			display = command(display)
		}
		set[display] = struct{}{}
	}
	for commandRow := range utils.Product(commands, 3) {
		display := 0
		for _, command := range commandRow {
			display = command(display)
		}
		set[display] = struct{}{}
	}
	total := 0
	for key := range set {
		total += key
	}
	return total
}

func parseCommands(instructions []string) []func(int) int {
	commands := make([]func(int) int, len(instructions))
	for i, command := range instructions {
		switch {
		case appendCommandPattern.MatchString(command):
			a := utils.Atoi(appendCommandPattern.FindStringSubmatch(command)[1])
			commands[i] = buildAppendCommand(a)
		case multiplyCommandPattern.MatchString(command):
			a := utils.Atoi(multiplyCommandPattern.FindStringSubmatch(command)[1])
			commands[i] = buildMultiplyCommand(a)
		case divideCommandPattern.MatchString(command):
			a := utils.Atoi(divideCommandPattern.FindStringSubmatch(command)[1])
			commands[i] = buildDivideCommand(a)
		case replaceCommandPattern.MatchString(command):
			match := replaceCommandPattern.FindStringSubmatch(command)
			a := utils.Atoi(match[1])
			b := utils.Atoi(match[2])
			commands[i] = buildReplaceCommand(a, b)
		case command == octCommandString:
			commands[i] = octCommand
		case command == rightMostCommandString:
			commands[i] = rightMostCommand
		}
	}
	return commands
}

func buildAppendCommand(a int) func(int) int {
	return func(displayValue int) int {
		if displayValue == 0 {
			return a
		}
		return displayValue*10 + a
	}
}

func buildMultiplyCommand(a int) func(int) int {
	return func(displayValue int) int {
		return displayValue * a
	}
}

func buildDivideCommand(a int) func(int) int {
	return func(displayValue int) int {
		result := float64(displayValue) / float64(a)
		return int(math.Floor(result))
	}
}

func buildReplaceCommand(a, b int) func(int) int {
	return func(displayValue int) int {
		s := utils.Itoa(displayValue)
		s = strings.ReplaceAll(s, utils.Itoa(a), utils.Itoa(b))
		return utils.Atoi(s)
	}
}

func octCommand(displayValue int) int {
	octStr := strconv.FormatInt(int64(displayValue), 8)
	return utils.Atoi(octStr)
}

func rightMostCommand(displayValue int) int {
	return displayValue / 10
}

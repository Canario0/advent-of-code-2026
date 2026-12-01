# Advent of code 2026

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
![](https://img.shields.io/badge/day%20📅-1-blue)
![](https://img.shields.io/badge/stars%20⭐-0-yellow)
![](https://img.shields.io/badge/days%20completed-0-red)

Repository of solutions for the [Advent of Code 2026][4] done by [Canario0][1]

This year everything is written in [Go][2]. Check the repository of the
[Advent of Code 2022][9].

## Usage

### Prerequisites

You need [Go][3] (see `go.mod` for the version) and [Task][6] (`brew install go-task`).

To download the puzzle inputs, copy `.env.example` to `.env` and set
`AOC_SESSION` to the value of the `session` cookie of adventofcode.com.

### Start a new day

```
$ task new DAY=1
```

Creates `days/day01/` from the templates and downloads its input. If the
input could not be downloaded, retry later with `task input DAY=1`.

### Test day solutions

All of the day solutions have unit tests, using the [Go test runner][5]:

```
$ task test          # every day
$ task test DAY=1    # only one day, verbose
```

Test cases with an empty expected value (`want: ""`) are skipped (and print the value
the solution returned), so fill in `want` (as a string, e.g. `"24000"`) once you know the answer. Cases
that need the real input are skipped when the `input` file is missing.

## Repository content

```
/ days
├- dayXX: problem solutions and tests
│  ├- dayXX.go: input parsing + Solve(input, partTwo)
│  ├- part1.go / part2.go
│  ├- dayXX_test.go
│  └- input: puzzle input (git ignored)
/ internal/utils: helpers used in all day solutions
/ tools/newday: day scaffolding and input downloader
```

Puzzle inputs are not committed, as the Advent of Code author
[asks][7].

## Built with

- [Go][2] - Language used

## Authors

- Pablo Renero Balgañón [@Canario0][1]

## License

This repository is under MIT License - look up [LICENSE](./LICENSE) for more
details

[1]: https://github.com/Canario0
[2]: https://go.dev/
[3]: https://go.dev/doc/install
[4]: https://adventofcode.com/2026
[5]: https://pkg.go.dev/testing
[6]: https://taskfile.dev/
[7]: https://adventofcode.com/2026/about
[9]: https://github.com/Canario0/advent-of-code-2022

# Advent of Code 2026 (`aoc`)

A Go workspace (`go 1.20`) for solving and scaffolding daily Advent of Code puzzles.

## Usage

### Run a Day's Solution

Run from the repository root with the `-day` flag (defaults to `1`):

```bash
go run . -day 1
```

`main.go` reads `inputs/dayXX.txt` via `utils.ReadFile` (which trims leading and trailing whitespace) and dispatches to the corresponding `solutions.DayXX` function.

### Scaffold a New Day

Use the generator in `cmd/gen` to create the input file and solution boilerplate for a given day:

```bash
go run ./cmd/gen -day 4
```

This creates (skipping files that already exist):
- `inputs/day04.txt` — empty file for your puzzle input.
- `solutions/day04.go` — template containing `Day04`, `solveDay04Part1`, and `solveDay04Part2`.

After generating, add the new case to the `switch *day` block in `main.go`:

```go
case 4:
	solutions.Day04(input)
```

## Project Structure

- `main.go` — CLI entry point that loads the day's input and runs the matching solution.
- `cmd/gen/main.go` — Scaffolding tool for new days.
- `pkg/utils.go` — Shared helpers (`ReadFile`).
- `solutions/` — Per-day puzzle solutions (`day01.go`, `day02.go`, `day03.go`, ...).
- `inputs/` — Puzzle input text files (`day01.txt`, `day02.txt`, `day03.txt`, ...).

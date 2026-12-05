# Advent of Code 2026

Go solutions for days 1-12. Requires Go 1.24 or newer; no external dependencies.

## Structure

- `cmd/aoc/`: CLI entry point.
- `internal/cli/`: argument parsing, input loading, and answer output.
- `internal/days/days.go`: registry connecting the CLI to each day.
- `internal/days/day01/` through `day12/`: separate solution packages.
- `inputs/`: local puzzle inputs, ignored by Git.

## Run

Save your input as `inputs/day01.txt`, then run from the repository root:

```sh
go run ./cmd/aoc -day 1
go run ./cmd/aoc -day 1 -part 2
go run ./cmd/aoc -day 12 -part 1 -input /path/to/input.txt
cat inputs/day01.txt | go run ./cmd/aoc -day 1 -input -
go run ./cmd/aoc -help
```

Part 1 is the default. Without `-input`, the CLI reads `inputs/dayNN.txt`.
Input is passed unchanged to the solver, including any trailing newline.
Successful runs print only the answer to stdout; errors go to stderr and exit
with status 1. Unimplemented parts return an explicit error.

## Solve a day

Implement `Part1` and `Part2` in the corresponding day package. Each takes the
input as a string and returns `(string, error)`; return the answer and `nil` on
success. Add puzzle example tests beside the solution, e.g. `day01_test.go`.
All 12 days are already registered.

## Build and test

```sh
go build -o bin/aoc ./cmd/aoc
./bin/aoc -day 1 -part 2
go test ./...
go vet ./...
```

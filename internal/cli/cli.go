package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"cooperstandard.org/advent2026/internal/days"
)

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("aoc", flag.ContinueOnError)
	flags.SetOutput(stderr)
	day := flags.Int("day", 0, "Day to solve (1-12)")
	part := flags.Int("part", 1, "Part to solve (1 or 2)")
	input := flags.String("input", "", "Input file (default inputs/dayNN.txt; use - for stdin)")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: aoc -day N [-part 1|2] [-input path|-]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "error: unexpected positional arguments")
		return 1
	}
	if *day < 1 || *day > len(days.All) {
		fmt.Fprintln(stderr, "error: -day must be between 1 and 12")
		return 1
	}
	if *part != 1 && *part != 2 {
		fmt.Fprintln(stderr, "error: -part must be 1 or 2")
		return 1
	}

	if *input == "" {
		*input = fmt.Sprintf("inputs/day%02d.txt", *day)
	}
	var data []byte
	var err error
	if *input == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(*input)
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: reading input %q: %v\n", *input, err)
		return 1
	}

	solve := days.All[*day-1].Part1
	if *part == 2 {
		solve = days.All[*day-1].Part2
	}
	answer, err := solve(string(data))
	if err != nil {
		fmt.Fprintf(stderr, "error: day %02d part %d: %v\n", *day, *part, err)
		return 1
	}
	if _, err := fmt.Fprintln(stdout, answer); err != nil {
		fmt.Fprintf(stderr, "error: writing answer: %v\n", err)
		return 1
	}
	return 0
}

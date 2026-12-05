package days

import (
	"cooperstandard.org/advent2026/internal/days/day01"
	"cooperstandard.org/advent2026/internal/days/day02"
	"cooperstandard.org/advent2026/internal/days/day03"
	"cooperstandard.org/advent2026/internal/days/day04"
	"cooperstandard.org/advent2026/internal/days/day05"
	"cooperstandard.org/advent2026/internal/days/day06"
	"cooperstandard.org/advent2026/internal/days/day07"
	"cooperstandard.org/advent2026/internal/days/day08"
	"cooperstandard.org/advent2026/internal/days/day09"
	"cooperstandard.org/advent2026/internal/days/day10"
	"cooperstandard.org/advent2026/internal/days/day11"
	"cooperstandard.org/advent2026/internal/days/day12"
)

type Day struct {
	Part1 func(string) (string, error)
	Part2 func(string) (string, error)
}

var All = [...]Day{
	{Part1: day01.Part1, Part2: day01.Part2},
	{Part1: day02.Part1, Part2: day02.Part2},
	{Part1: day03.Part1, Part2: day03.Part2},
	{Part1: day04.Part1, Part2: day04.Part2},
	{Part1: day05.Part1, Part2: day05.Part2},
	{Part1: day06.Part1, Part2: day06.Part2},
	{Part1: day07.Part1, Part2: day07.Part2},
	{Part1: day08.Part1, Part2: day08.Part2},
	{Part1: day09.Part1, Part2: day09.Part2},
	{Part1: day10.Part1, Part2: day10.Part2},
	{Part1: day11.Part1, Part2: day11.Part2},
	{Part1: day12.Part1, Part2: day12.Part2},
}

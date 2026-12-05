// https://adventofcode.com/2026/day/2
package day02

import (
	"slices"
	"strconv"
	"strings"
)

func Part1(input string) (string, error) {
	next := map[rune]int{
		'r': 0, 'o': 1, 'y': 2,
		'g': 3, 'b': 4, 'v': 5,
	}

	steps := 0
	current := 0
	pattern := "roygbv"

	for _, v := range input {
		if current < next[v] {
			steps += next[v] - current
			current = next[v]
		} else {
			steps += (len(pattern) - current) + next[v]
			current = next[v]
		}
	}

	return strconv.Itoa(steps), nil

}

func Part2(input string) (string, error) {
	next := map[rune]int{
		'r': 0, 'o': 1, 'y': 2,
		'g': 3, 'b': 4, 'v': 5,
	}
	priority := map[rune]int{
		'r': 0, 'o': 5, 'y': 4,
		'g': 3, 'b': 2, 'v': 1,
	}

	steps := 0
	current := 0
	pattern := "roygbv"
	instructions := []rune(strings.TrimSpace(input))
	slices.SortFunc(instructions, func(a, b rune) int {
		return priority[a] - priority[b]
	})

	for _, v := range instructions {
		if current < next[v] {
			steps += next[v] - current
			current = next[v]
		} else {
			steps += (len(pattern) - current) + next[v]
			current = next[v]
		}
	}

	return strconv.Itoa(steps), nil

}

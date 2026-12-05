// https://adventofcode.com/2026/day/1
package day01

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Part1(input string) (string, error) {
	lines := strings.Split(input, "\n")
	inv := make(map[string]int)

	for _, line := range lines {
		inv[line]++
	}

	slices.SortFunc(lines, func(a, b string) int {
		return inv[b] - inv[a]
	})
	lines = slices.Compact(lines)

	var ret int = 1

	for i := 0; i < 3; i++ {
		v, _ := strconv.Atoi(lines[i])
		ret *= v
	}

	for i, v := range lines {
		fmt.Printf("%s: %d\n", v, inv[v])
		if i > 10 {
			break
		}
	}

	return fmt.Sprintf("%d", ret), nil
}

func Part2(input string) (string, error) {
	lines := strings.Split(input, "\n")
	inv := make(map[string]int)

	for _, line := range lines {
		inv[line]++
	}

	slices.SortFunc(lines, func(a, b string) int {
		return inv[a] - inv[b]
	})
	lines = slices.Compact(lines)

	var ret int = 1

	for i := 0; i < 3; i++ {
		v, _ := strconv.Atoi(lines[i])
		ret *= v
	}

	return fmt.Sprintf("%d", ret), nil

}

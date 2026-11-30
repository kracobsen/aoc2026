package day01

import (
	"fmt"

	"github.com/kracobsen/aoc2026/internal/lib"
)

func Part1(input string) (string, error) {
	lines := lib.SplitLines(input)
	for _, line := range lines {
		fmt.Println(line)
	}
	return "todo", nil
}

func Part2(input string) (string, error) {
	return "todo", nil
}

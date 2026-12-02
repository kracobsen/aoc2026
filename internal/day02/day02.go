package day02

import (
	"strconv"
	"strings"

	"github.com/kracobsen/aoc2026/internal/lib"
)

func Part1(input string) (string, error) {
	return runProgram(input), nil
}

func Part2(input string) (string, error) {
	program := ""
	for _, char := range []string{"r", "v", "b", "g", "y", "o"} {

		program = program + strings.Repeat(char, strings.Count(input, char))
	}
	return runProgram(program), nil
}

func runProgram(input string) string {
	program := lib.SplitLineToChars(input)
	dist := 0
	prev_pos := "r"
	for _, pos := range program {
		dist = distance(prev_pos, pos) + dist
		prev_pos = pos
	}
	return strconv.Itoa(dist)
}

func distance(from string, to string) int {
	waypoints := "roygbv"
	from_pos := strings.Index(waypoints, from)
	to_pos := strings.Index(waypoints, to)
	dist := to_pos - from_pos
	if dist <= 0 {
		dist = len(waypoints) + dist
	}

	return dist
}

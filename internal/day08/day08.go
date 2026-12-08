package day08

import (
	"strconv"

	"github.com/kracobsen/aoc2026/internal/lib"
)

type PasswordConfig struct {
	length int
	start  int
	seed   string
}

func parsePasswordConfig(input string) PasswordConfig {
	lines := lib.SplitLines(input)
	seed := lib.SplitLineByString(lines[0], " ")[1]
	start, _ := strconv.Atoi(lib.SplitLineByString(lines[1], " ")[2])
	length, _ := strconv.Atoi(lib.SplitLineByString(lines[2], " ")[2])

	return PasswordConfig{length: length, start: start, seed: seed}
}

func Part1(input string) (string, error) {
	config := parsePasswordConfig(input)
	println(config.seed, config.start, config.length)
	return "todo", nil
}

func Part2(input string) (string, error) {
	return "todo", nil
}

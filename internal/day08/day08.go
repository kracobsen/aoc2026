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
	passwordContainer := expandPasswordSeed(config)
	return passwordContainer[config.start-1 : config.start+config.length-1], nil
}

func expandPasswordSeed(config PasswordConfig) string {
	passwordContainer := config.seed
	pos := 0
	for len(passwordContainer) < config.length+config.start {
		passwordContainer = passwordContainer + lib.ReverseString(passwordContainer[pos:pos+pos+1])
		pos = pos + 1
	}
	return passwordContainer
}

func getStep(target_length int, seed_length int) int {
	step := 0
	current_length := seed_length
	for current_length < target_length {
		current_length = current_length + step + 1
		step = step + 1
	}
	return step
}

func getPasswordCharAtIndex(seed string, position int) string {
	seed_length := len(seed)
	index := position - 1 // 1-based puzzle position -> 0-based index

	for index >= seed_length {
		// A container of length index+1 is the shortest one that contains index
		expansionsNeeded := getStep(index+1, seed_length)
		expansionNumber := expansionsNeeded - 1

		startOfExpansionPart := seed_length + expansionNumber*(expansionNumber+1)/2
		positionInExpansion := index - startOfExpansionPart

		index = 2*expansionNumber - positionInExpansion
	}
	return string(seed[index])
}

func Part2(input string) (string, error) {
	config := parsePasswordConfig(input)
	config.start = config.start + 100000000000000
	password := ""
	for i := 0; i < config.length; i++ {
		password = password + getPasswordCharAtIndex(config.seed, config.start+i)
	}
	//passwordContainer := expandPasswordSeed(config)
	//return passwordContainer[config.start-1 : config.start+config.length-1], nil
	return password, nil
}

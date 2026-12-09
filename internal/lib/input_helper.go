package lib

import (
	"slices"
	"strings"
)

func SplitLines(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

func SplitLineToChars(s string) []string {
	return strings.Split(s, "")
}

func SplitLineByString(s string, splitter string) []string {
	return strings.Split(s, splitter)
}

func ReadGrid(s string) [][]string {
	lines := SplitLines(s)
	grid := [][]string{}
	for _, line := range lines {
		chars := SplitLineToChars(line)
		grid = append(grid, chars)
	}

	return grid
}

func ReverseString(s string) string {
	runes := []rune(s)
	slices.Reverse(runes)
	return string(runes)
}

package day01

import (
	"cmp"
	"log"
	"maps"
	"slices"
	"strconv"

	"github.com/kracobsen/aoc2026/internal/lib"
)

func Part1(input string) (string, error) {
	sorted_ids := sorted_ids(input)
	return strconv.Itoa((sorted_ids[0] * sorted_ids[1] * sorted_ids[2])), nil
}

func Part2(input string) (string, error) {
	sorted_ids := sorted_ids(input)
	slices.Reverse(sorted_ids)
	return strconv.Itoa((sorted_ids[0] * sorted_ids[1] * sorted_ids[2])), nil
}

func sorted_ids(input string) []int {
	lines := lib.SplitLines(input)
	ids := make(map[int]int)
	for _, line := range lines {
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal("%w", err)
		}
		ids[id] = ids[id] + 1
	}
	sorted_ids := slices.SortedFunc(maps.Keys(ids), func(a, b int) int {
		return cmp.Compare(ids[b], ids[a])
	})

	return sorted_ids
}

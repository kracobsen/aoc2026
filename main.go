package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/kracobsen/aoc2026/internal/day01"
	"github.com/kracobsen/aoc2026/internal/day02"
	"github.com/kracobsen/aoc2026/internal/day03"
	"github.com/kracobsen/aoc2026/internal/day04"
	"github.com/kracobsen/aoc2026/internal/day05"
	"github.com/kracobsen/aoc2026/internal/day06"
	"github.com/kracobsen/aoc2026/internal/day07"
	"github.com/kracobsen/aoc2026/internal/day08"
	"github.com/kracobsen/aoc2026/internal/day09"
	"github.com/kracobsen/aoc2026/internal/day10"
	"github.com/kracobsen/aoc2026/internal/day11"
	"github.com/kracobsen/aoc2026/internal/day12"
)

type solver func(input string) (string, error)

type day struct {
	part1, part2 solver
}

var days = []day{
	{day01.Part1, day01.Part2},
	{day02.Part1, day02.Part2},
	{day03.Part1, day03.Part2},
	{day04.Part1, day04.Part2},
	{day05.Part1, day05.Part2},
	{day06.Part1, day06.Part2},
	{day07.Part1, day07.Part2},
	{day08.Part1, day08.Part2},
	{day09.Part1, day09.Part2},
	{day10.Part1, day10.Part2},
	{day11.Part1, day11.Part2},
	{day12.Part1, day12.Part2},
}

func main() {
	n := flag.Int("day", 0, "day to run (0 = all)")
	fmt.Println("Hello")
	for i, day := range days {
		if *n != 0 && *n != i+1 {
			continue
		}
		dayNumber := i + 1
		raw, err := os.ReadFile(fmt.Sprintf("inputs/day%02d.txt", dayNumber))
		if err != nil {
			fmt.Errorf("Day %02d: %w", err)
			return
		}
		input := strings.TrimRight(string(raw), "\n")
		part1Answer, err := day.part1(input)
		if err != nil {
			fmt.Errorf("Day %02d part 1 %w \n", dayNumber, err)
		}
		fmt.Printf("Day %02d part 1: %-20s \n", dayNumber, part1Answer)
		part2Answer, err := day.part2(input)
		if err != nil {
			fmt.Errorf("Day %02d part 2 %w \n", dayNumber, err)
		}
		fmt.Printf("Day %02d part 2: %-20s \n", dayNumber, part2Answer)
	}
}

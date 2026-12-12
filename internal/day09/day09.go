package day09

import (
	"strconv"
	"strings"

	"github.com/kracobsen/aoc2026/internal/lib"
)

func readGrid(input string) [][]string {
	return lib.ReadGrid(input)
}

func Part1(input string) (string, error) {
	grid := readGrid(input)
	populateGrid(grid)
	cost := cost(grid)
	return strconv.Itoa(cost), nil
}

func cost(grid [][]string) int {
	costMap := map[string]int{
		"|": 2,
		"-": 3,
		"F": 5,
		"7": 7,
		"L": 11,
		"J": 13,
	}
	cost := 0
	for i, row := range grid {
		for j, cell := range row {
			if cell == "." || cell == "#" {
				continue
			}
			cost = cost + (1+i+1000*j)*costMap[cell]
		}
	}
	return cost
}

func populateGrid(grid [][]string) {
	has_changed := true
	for has_changed {
		has_changed = false
		for i, row := range grid {
			for j, cell := range row {
				if cell != "." {
					continue
				}
				new_shape := testCell(grid, i, j)
				if new_shape != "." {
					grid[i][j] = new_shape
					has_changed = true
				}
			}
		}
	}
}

func testCell(grid [][]string, i int, j int) string {
	directions := []struct {
		di, dj        int
		connects_out  string
		connects_back string
	}{
		{-1, 0, "|LJ", "|7F"}, // up
		{1, 0, "|7F", "|LJ"},  // down
		{0, -1, "-7J", "-FL"}, // left
		{0, 1, "-FL", "-7J"},  // right
	}

	candidates := "|-F7LJ"
	for _, dir := range directions {
		ni, nj := i+dir.di, j+dir.dj
		neighbour := "#"
		if ni >= 0 && ni < len(grid) && nj >= 0 && nj < len(grid[ni]) {
			neighbour = grid[ni][nj]
		}
		if neighbour == "." {
			continue
		}
		must_connect := strings.Contains(dir.connects_back, neighbour)
		remaining := ""
		for _, shape := range candidates {
			if strings.ContainsRune(dir.connects_out, shape) == must_connect {
				remaining += string(shape)
			}
		}
		candidates = remaining
	}

	if len(candidates) == 1 {
		return candidates
	}
	return "."
}

func Part2(input string) (string, error) {
	grid := readGrid(input)
	populateGrid(grid)
	printGrid(grid)
	connectTwoWherePossible(grid)

	return "todo", nil
}

func connectTwoWherePossible(grid [][]string) bool {
	has_changed := false
	return has_changed
}

func printGrid(grid [][]string) {
	for _, row := range grid {
		for _, cell := range row {
			print(cell)
		}
		println()
	}
}

package day03

import (
	"strconv"

	"github.com/kracobsen/aoc2026/internal/lib"
)

type Tree struct {
	x int
	y int
}

func Part1(input string) (string, error) {
	grid := lib.ReadGrid(input)
	sum := 0
	for i, row := range grid {
		for j, cell := range row {
			if cell == "#" {
				sum = sum + checkForSquares(i, j, grid)
			}
		}
	}
	return strconv.Itoa(sum), nil
}

func Part2(input string) (string, error) {
	grid := lib.ReadGrid(input)
	trees := map[Tree]bool{}
	tree_list := []Tree{}
	for i, row := range grid {
		for j, cell := range row {
			if cell == "#" {
				tree := Tree{i, j}
				trees[tree] = true
				tree_list = append(tree_list, tree)
			}
		}
	}

	number_of_squares := 0
	for _, tree1 := range tree_list {
		for _, tree2 := range tree_list {
			if tree2 == tree1 {
				continue
			}
			distance_x := tree2.x - tree1.x
			distance_y := tree2.y - tree1.y
			tree3 := Tree{tree2.x + distance_y, tree2.y - distance_x}
			tree4 := Tree{tree1.x + distance_y, tree1.y - distance_x}
			if trees[tree3] && trees[tree4] {
				number_of_squares = number_of_squares + 1
			}
		}
	}

	// Finner alle firkanter 4 ganger siden vi bruteforcer
	return strconv.Itoa(number_of_squares / 4), nil
}

func checkForSquares(x int, y int, grid [][]string) int {
	sum := 0
	for i := y + 1; i < len(grid[x]); i++ {
		if grid[x][i] == "#" {
			sum = sum + checkForSquare(x, y, i-y, grid)
		}
	}
	return sum
}

func checkForSquare(x int, y int, distance int, grid [][]string) int {
	if len(grid) <= x+distance {
		return 0
	}
	if grid[x+distance][y] == "#" && grid[x+distance][y+distance] == "#" {
		return 1
	}
	return 0
}

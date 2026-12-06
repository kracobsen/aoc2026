package day06

import (
	"math"
	"strconv"
	"strings"

	"github.com/kracobsen/aoc2026/internal/lib"
)

type Light struct {
	id          int
	connections []int
}

func Part1(input string) (string, error) {
	light_graph := parseGraph(input)
	side_length := int(math.Sqrt(float64(len(light_graph))))
	target := side_length - 1
	matches := map[int]int{}
	for _, corner := range findCorners(light_graph) {
		println(corner)
		visitAllToDepth(corner, light_graph, target, matches)
	}
	middle := 0
	for key := range matches {
		if matches[key] == 4 {
			middle = key
		}
	}

	return strconv.Itoa(middle), nil
}

func parseGraph(input string) map[int][]int {
	lights := lib.SplitLines(input)
	light_graph := map[int][]int{}
	for _, line := range lights {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "-")
		id, _ := strconv.Atoi(parts[0])
		for _, other := range stringArrayToInt(strings.Split(parts[1], ",")) {
			light_graph[id] = append(light_graph[id], other)
			light_graph[other] = append(light_graph[other], id)
		}
	}
	return light_graph
}

func visitAllToDepth(nodeId int, graph map[int][]int, target int, matches map[int]int) {
	seen := map[int]bool{}
	seen[nodeId] = true
	current := []int{nodeId}

	for depth := 0; depth < target; depth++ {
		next := []int{}
		for _, id := range current {
			for _, node := range graph[id] {
				if !seen[node] {
					seen[node] = true
					next = append(next, node)
				}
			}
		}
		current = next
	}

	for _, id := range current {
		matches[id] = matches[id] + 1
	}
}

func findCorners(graph map[int][]int) []int {
	corners := []int{}
	for key := range graph {
		if len(graph[key]) == 2 {
			corners = append(corners, key)
		}
	}
	return corners
}

func stringArrayToInt(stringArray []string) []int {
	intArray := []int{}
	for _, s := range stringArray {
		i, _ := strconv.Atoi(s)
		intArray = append(intArray, i)
	}
	return intArray
}

func Part2(input string) (string, error) {
	light_graph := parseGraph(input)
	side_length := int(math.Sqrt(float64(len(light_graph))))
	corners := findCorners(light_graph)

	coords1 := Point{x: 47, y: 30}
	coords2 := Point{x: 29, y: 59}
	coords3 := Point{x: 56, y: 35}

	targetId := 2026

	for _, corner := range corners {
		for _, start := range light_graph[corner] {
			grid := populateGrid(light_graph, side_length, corner, start)
			light1 := findLight(grid, 1)
			offset := Point{x: coords1.x - light1.x, y: coords1.y - light1.y}
			if move(findLight(grid, 2), offset) == coords2 && move(findLight(grid, 3), offset) == coords3 {
				answer := move(findLight(grid, targetId), offset)
				return strconv.Itoa(answer.x) + "," + strconv.Itoa(answer.y), nil
			}
		}

	}
	panic("No solution")
}

func move(point Point, offset Point) Point {
	return Point{x: point.x + offset.x, y: point.y + offset.y}
}

func findLight(grid [][]int, nodeId int) Point {
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] == nodeId {
				return Point{x: x, y: y}
			}
		}
	}
	return Point{}
}

type Point struct {
	x int
	y int
}

func populateGrid(graph map[int][]int, side_length int, corner int, first int) [][]int {
	grid := [][]int{}
	for y := 0; y < side_length; y++ {
		grid = append(grid, make([]int, side_length))
	}
	placed := map[int]bool{}

	grid[0][0] = corner
	placed[corner] = true
	grid[0][1] = first
	placed[first] = true

	for x := 2; x < side_length; x++ {
		for _, node := range unplaced(grid[0][x-1], graph, placed) {
			if len(graph[node]) <= 3 {
				grid[0][x] = node
				placed[node] = true
			}
		}
	}

	for y := 1; y < side_length; y++ {
		for x := 0; x < side_length; x++ {
			node := unplaced(grid[y-1][x], graph, placed)[0]
			grid[y][x] = node
			placed[node] = true
		}
	}
	return grid
}

func unplaced(nodeId int, graph map[int][]int, placed map[int]bool) []int {
	nodes := []int{}
	for _, node := range graph[nodeId] {
		if !placed[node] {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

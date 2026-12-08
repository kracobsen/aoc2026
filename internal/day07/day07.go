package day07

import (
	"fmt"
	"strconv"

	"github.com/kracobsen/aoc2026/internal/lib"
)

type Point struct {
	x int
	y int
}

func Part1(input string) (string, error) {
	lines := lib.SplitLines(input)
	locations := map[string]Point{}

	lines_was := len(lines)
	for len(lines) > 0 {
		lines = place_locations(locations, lines)
		if len(lines) == lines_was {
			break
		}
		lines_was = len(lines)
	}

	shovel_location := locations["SHOVEL"]
	return fmt.Sprintf("SHOVEL: %v,%v", shovel_location.x, shovel_location.y), nil
}

func place_locations(locations map[string]Point, lines []string) []string {
	not_placed := []string{}
	for _, line := range lines {
		splitLine := lib.SplitLineByString(line, " ")
		if splitLine[2] == "at" {
			coords := lib.SplitLineByString(splitLine[3], ",")
			x, _ := strconv.Atoi(coords[0])
			y, _ := strconv.Atoi(coords[1])
			locations[splitLine[0]] = Point{x: x, y: y}
		} else if splitLine[2][0] == '-' || splitLine[2][0] == '+' {
			location, exists := locations[splitLine[4]]
			if exists {
				coords := lib.SplitLineByString(splitLine[2], ",")
				x, _ := strconv.Atoi(coords[0])
				y, _ := strconv.Atoi(coords[1])
				locations[splitLine[0]] = Point{x: location.x + x, y: location.y + y}
			} else {
				not_placed = append(not_placed, line)
			}
		} else if splitLine[2] == "between" {
			locationA, existsA := locations[splitLine[3]]
			locationB, existsB := locations[splitLine[5]]

			if existsA && existsB {
				locations[splitLine[0]] = between(locationA, locationB)
			} else {
				not_placed = append(not_placed, line)
			}
		}
	}
	return not_placed
}

func between(locationA Point, locationB Point) Point {
	return Point{
		x: (locationA.x + locationB.x) / 2,
		y: (locationA.y + locationB.y) / 2,
	}
}

func Part2(input string) (string, error) {
	lines := lib.SplitLines(input)
	locations := map[string]Point{}

	lines_was := len(lines)
	for len(lines) > 0 {
		lines = place_locations(locations, lines)
		if len(lines) == lines_was {
			break
		}
		lines_was = len(lines)
	}

	unsolved := parseUnsolved(lines)

	unsolved_was := len(unsolved)
	for len(unsolved) > 0 {
		unsolved = trySolving(unsolved, locations)
		if len(unsolved) == unsolved_was {
			break
		}
		unsolved_was = len(unsolved)
	}

	printStuck("X", unsolved, locations)
	locationX := locations["X"]
	return fmt.Sprintf("X: %v,%v", locationX.x, locationX.y), nil
}

func trySolving(unsolveds []UnsolvedPoint, locations map[string]Point) []UnsolvedPoint {
	still_unsolved := []UnsolvedPoint{}
	for _, unsolved := range unsolveds {
		solved := trySolve(unsolved, locations)
		if !solved {
			still_unsolved = append(still_unsolved, unsolved)
		}
	}
	return still_unsolved
}

func trySolve(unsolved UnsolvedPoint, locations map[string]Point) bool {
	name, nameOK := locations[unsolved.Name]

	switch unsolved.Kind {
	case Offset:
		// Name = A + (X, Y)
		a, aOK := locations[unsolved.A]
		switch {
		case nameOK && aOK:
			return true // nothing left to learn
		case aOK:
			locations[unsolved.Name] = Point{x: a.x + unsolved.X, y: a.y + unsolved.Y}
			return true
		case nameOK:
			locations[unsolved.A] = Point{x: name.x - unsolved.X, y: name.y - unsolved.Y}
			return true
		}

	case Between:
		// Name = (A + B) / 2
		a, aOK := locations[unsolved.A]
		b, bOK := locations[unsolved.B]
		switch {
		case aOK && bOK:
			if !nameOK {
				locations[unsolved.Name] = between(a, b)
			}
			return true
		case nameOK && aOK:
			locations[unsolved.B] = Point{x: 2*name.x - a.x, y: 2*name.y - a.y}
			return true
		case nameOK && bOK:
			locations[unsolved.A] = Point{x: 2*name.x - b.x, y: 2*name.y - b.y}
			return true
		}
	}
	return false
}

func parseUnsolved(lines []string) []UnsolvedPoint {
	unsolveds := []UnsolvedPoint{}
	for _, line := range lines {
		splitLine := lib.SplitLineByString(line, " ")
		if splitLine[2][0] == '-' || splitLine[2][0] == '+' {
			coords := lib.SplitLineByString(splitLine[2], ",")
			x, _ := strconv.Atoi(coords[0])
			y, _ := strconv.Atoi(coords[1])
			unsolvedPoint := UnsolvedPoint{Name: splitLine[0], Kind: Offset, X: x, Y: y, A: splitLine[4]}
			unsolveds = append(unsolveds, unsolvedPoint)
		} else if splitLine[2] == "between" {
			unsolvedPoint := UnsolvedPoint{Name: splitLine[0], Kind: Between, A: splitLine[3], B: splitLine[5]}
			unsolveds = append(unsolveds, unsolvedPoint)
		}
	}
	return unsolveds
}

type Kind int

const (
	Offset Kind = iota
	Between
)

type UnsolvedPoint struct {
	Name string
	Kind Kind
	X, Y int    // At
	A, B string // Offset
}

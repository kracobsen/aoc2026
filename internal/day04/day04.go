package day04

import (
	"strconv"

	"github.com/kracobsen/aoc2026/internal/lib"
)

func Part1(input string) (string, error) {
	barcodes := lib.SplitLines(input)
	number_instructions := 0
	for _, barcode := range barcodes {
		for i := 1; i <= len(barcode); i++ {
			if checkNumberOfInstructions(barcode, i) {
				number_instructions += i
				break
			}
		}
	}
	return strconv.Itoa(number_instructions), nil
}

func Part2(input string) (string, error) {
	barcodes := lib.SplitLines(input)
	barcode := ""
	for _, barc := range barcodes {
		barcode = barcode + barc
	}
	number_instructions := 0
	for i := 1; i <= len(barcode); i++ {
		if checkNumberOfInstructions(barcode, i) {
			number_instructions += i
			break
		}
	}
	return strconv.Itoa(number_instructions), nil
}

func checkNumberOfInstructions(barcode string, instructions int) bool {
	for pos := 0; pos < len(barcode); pos++ {
		if !checkAllPositions(barcode, pos, instructions) {
			return false
		}
	}
	return true
}

func checkAllPositions(barcode string, position int, instructions int) bool {
	color := barcode[position]
	for laterPosition := position + instructions; laterPosition < len(barcode); laterPosition += instructions {
		laterColor := barcode[laterPosition]
		if color != '?' && laterColor != '?' && color != laterColor {
			return false
		}
	}
	return true
}

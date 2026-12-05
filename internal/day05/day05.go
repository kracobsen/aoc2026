package day05

import (
	"slices"
	"strconv"
	"strings"

	"github.com/kracobsen/aoc2026/internal/lib"
	"github.com/mowshon/iterium"
)

type Button struct {
	a       int
	b       int
	operand string
}

func Part1(input string) (string, error) {
	button_strings := lib.SplitLineByString(input, " ")
	all_buttons := []Button{}
	for _, button_string := range button_strings {
		all_buttons = append(all_buttons, parseButton(button_string))
	}
	permutations1, _ := iterium.Product(all_buttons, 1).Slice()
	permutations2, _ := iterium.Product(all_buttons, 2).Slice()
	permutations3, _ := iterium.Product(all_buttons, 3).Slice()
	perms := slices.Concat(permutations1, permutations2, permutations3)
	sum := 0
	results := map[int]bool{}
	for _, button_presses := range perms {
		result := runButtonPresses(button_presses)
		if !results[result] {
			sum = sum + result
			results[result] = true
		}
	}
	println(len(perms))
	return strconv.Itoa(sum), nil
}

func Part2(input string) (string, error) {
	button_strings := lib.SplitLineByString(input, " ")
	all_buttons := []Button{}
	for _, button_string := range button_strings {
		all_buttons = append(all_buttons, parseButton(button_string))
	}

	visited := map[int]bool{0: true}
	not_checked := []int{0}

	for len(not_checked) > 0 {
		to_check := not_checked[0]
		not_checked = not_checked[1:]

		for _, button := range all_buttons {
			new_value := pressButton(to_check, button)
			if new_value > 9999 || visited[new_value] {
				continue
			}
			visited[new_value] = true
			not_checked = append(not_checked, new_value)
		}
	}

	sum := 0
	for key := range visited {
		sum = sum + key
	}
	return strconv.Itoa(sum), nil
}

func parseButton(button_string string) Button {
	button_content := button_string[1 : len(button_string)-1]
	if len(button_content) == 1 {
		return Button{a: parseInt(button_content)}
	}
	if len(button_content) == 2 {
		return Button{a: parseInt(string(button_content[1])), operand: string(button_content[0])}
	}
	if len(button_content) == 3 {
		return Button{operand: "oct"}
	}
	if len(button_content) == 4 {
		if button_content == "bksp" {
			return Button{operand: "bksp"}
		} else {
			return Button{a: parseInt(string(button_content[0])), b: parseInt(string(button_content[3])), operand: "->"}
		}
	}
	panic("Cant parse button")
}

func runButtonPresses(button_presses []Button) int {
	value := 0
	for _, button := range button_presses {
		value = pressButton(value, button)
	}
	return value
}

func pressButton(value int, button Button) int {
	switch button.operand {
	case "":
		if value < 0 {
			value = value*10 - button.a
		} else {
			value = value*10 + button.a
		}
	case "*", "x":
		value *= button.a
	case "/":
		value /= button.a
	case "bksp":
		value /= 10
	case "->":
		display := strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(button.a), strconv.Itoa(button.b))
		value = parseInt(display)
	case "oct": // show the value in base 8, then treat those digits as the number
		value = parseInt(strconv.FormatInt(int64(value), 8))
	default:
		panic("unknown operand: " + button.operand)
	}
	return value

}

func parseInt(s string) int {
	number, _ := strconv.Atoi(s)
	return number
}

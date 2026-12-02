package lib

import "strings"

func SplitLines(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

func SplitLineToChars(s string) []string {
	return strings.Split(s, "")
}

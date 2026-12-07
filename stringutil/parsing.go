package stringutil

import (
	"strconv"
	"strings"
)

func IntList(input string) []int {
	var list []int

	lines := strings.Split(input, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		list = append(list, n)
	}

	return list
}

func Chars(input string) []string {
	return strings.Split(input, "")
}

func CharGrid(input string) [][]string {
	lines := strings.Split(input, "\n")
	grid := make([][]string, len(lines))
	for i, line := range lines {
		grid[i] = strings.Split(line, "")
	}
	return grid
}

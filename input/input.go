package input

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Day(day int) string {

	file, err := os.ReadFile(fmt.Sprintf("./data/%02d.txt", day))
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(file))
}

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

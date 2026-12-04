package solve

import (
	"AOC26/input"
	"strconv"
	"strings"
)

func D04P1(in string) string {
	grid := input.CharGrid(strings.TrimSpace(in))

	sum := 0
	for _, line := range grid {
		sum += D04Periods(line)
	}

	return strconv.Itoa(sum)
}

func D04P2(in string) string {
	line := strings.Split(strings.Replace(strings.TrimSpace(in), "\n", "", -1), "")

	best := D04Periods(line)

	return strconv.Itoa(best)
}

func D04Periods(line []string) int {
lengths:
	for i := range line {
		length := i + 1

		for pi := 0; pi < length; pi += 1 {
			pc := "?"
			for li := pi; li < len(line); li += length {
				c := line[li]
				if pc == "?" {
					pc = c
				}
				if c != pc && c != "?" {
					continue lengths
				}
			}
		}

		return length
	}

	return len(line)

}

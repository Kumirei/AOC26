package solve

import (
	"AOC26/input"
	"strconv"
	"strings"
)

func D03P1(in string) string {
	grid := input.CharGrid(strings.TrimSpace(in))

	squares := 0
	for y, row := range grid {
		for x, char := range row {
			if char == "." {
				continue
			}
			for d, neighbor := range grid[y][x+1:] {
				if neighbor == "." {
					continue
				}
				y2 := y + d + 1
				x2 := x + d + 1
				if y2 < len(grid) && grid[y2][x] == "#" && grid[y2][x2] == "#" {
					squares++
				}
			}
		}
	}

	return strconv.Itoa(squares)
}

func D03P2(in string) string {
	grid := input.CharGrid(strings.TrimSpace(in))

	squares := 0
	for y, row := range grid {
		for x, char := range row {
			if char == "." {
				continue
			}

			for dx := range grid[y][x+1:] {
				for dy := range grid[y:] {
					y2 := y + dy
					x2 := x + dx + 1
					if grid[y2][x2] == "." {
						continue
					}

					y3 := y + dx + 1
					x3 := x - (dy)
					if y3 >= len(grid) || x3 < 0 || grid[y3][x3] == "." {
						continue
					}

					y4 := y2 + (dx + 1)
					x4 := x2 - (dy)
					if y4 >= len(grid) || x4 < 0 || grid[y4][x4] == "." {
						continue
					}

					squares++
				}
			}
		}
	}

	return strconv.Itoa(squares)
}

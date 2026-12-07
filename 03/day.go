package _03

import (
	"AOC26/osutil"
	"AOC26/stringutil"
	"AOC26/types"
	"strconv"
)

const day = 3

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"1", "#...#\n.....\n.....\n.....\n#...#\n"},
			{"1", ".#..#\n.....\n.....\n.#..#\n.....\n"},
			{"1", ".....\n.....\n.##..\n.##..\n.....\n"},
			{"1", "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n"},
			{"2", "#..#\n.##.\n.##.\n#..#\n"},
			{"2", "#...#\n.....\n..#.#\n.....\n#.#.#\n"},
			{"2", "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#\n"},
			{"2", ".##..\n.##.#\n.....\n#.##.\n..##.\n"},
			{"5", "#.#.#\n.....\n#.#.#\n.....\n#.#.#\n"},
			{"30", "#####\n#####\n#####\n#####\n#####\n"},
			{"405", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"1", "#...#\n.....\n.....\n.....\n#...#\n"},
			{"1", ".#...\n....#\n.....\n#....\n...#.\n"},
			{"1", "..#..\n.....\n#...#\n.....\n..#..\n"},
			{"1", "....#..\n.......\n#......\n.......\n......#\n.......\n..#....\n"},
			{"6", "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#\n"},
			{"6", "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..\n"},
			{"5", "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n"},
			{"196", "#######\n#######\n#######\n#######\n#######\n#######\n#######\n"},
			{"2433", in},
		}
	}
	return []types.TestCase{}
}

func (d *Day) Solve(part int, in string) string {
	if part == 1 {
		return d.part1(in)
	} else if part == 2 {
		return d.part2(in)
	}
	return ""
}

func (d *Day) part1(in string) string {
	grid := stringutil.CharGrid(in)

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

func (d *Day) part2(in string) string {
	grid := stringutil.CharGrid(in)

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

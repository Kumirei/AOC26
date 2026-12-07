package _04

import (
	"AOC26/osutil"
	"AOC26/stringutil"
	"AOC26/types"
	"strconv"
	"strings"
)

const day = 4

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"3", "rgbrgbrgbr"},
			{"2", "?vr"},
			{"5", "o??v???y"},
			{"4", "??bg?v??"},
			{"1", "??b?????"},
			{"1", "???"},
			{"16", "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n"},
			{"8005", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"16", "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r\n"},
			{"1965", in},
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

	sum := 0
	for _, line := range grid {
		sum += periods(line)
	}

	return strconv.Itoa(sum)
}

func (d *Day) part2(in string) string {
	line := strings.Split(strings.Replace(in, "\n", "", -1), "")

	best := periods(line)

	return strconv.Itoa(best)
}

func periods(line []string) int {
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

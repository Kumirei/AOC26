package _00

import (
	"AOC26/osutil"
	"AOC26/types"
)

const day = 0

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"", ""},
			{"", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"", ""},
			{"", in},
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
	return ""
}

func (d *Day) part2(in string) string {
	return ""
}

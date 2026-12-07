package _01

import (
	"AOC26/osutil"
	"AOC26/sliceutil"
	"AOC26/stringutil"
	"AOC26/types"
	"slices"
	"strconv"
)

const day = 1

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"186276", "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"},
			{"30132480", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"193050", "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"},
			{"13971330", in},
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
	list := stringutil.IntList(in)
	freqs := sliceutil.FrequenciesInt(list)
	unique := sliceutil.Unique(list)
	slices.SortFunc(unique, func(a, b int) int {
		return freqs[b] - freqs[a]
	})

	top3 := unique[:3]
	return strconv.Itoa(sliceutil.Product(top3))
}

func (d *Day) part2(in string) string {
	list := stringutil.IntList(in)
	freqs := sliceutil.FrequenciesInt(list)
	unique := sliceutil.Unique(list)
	slices.SortFunc(unique, func(a, b int) int {
		return freqs[a] - freqs[b]
	})

	top3 := unique[:3]
	return strconv.Itoa(sliceutil.Product(top3))
}

package _02

import (
	"AOC26/osutil"
	"AOC26/sliceutil"
	"AOC26/stringutil"
	"AOC26/types"
	"strconv"
)

const day = 2

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"16", "obbvb"},
			{"11", "roygbv"},
			{"30", "vbgyor"},
			{"35", "vvvvvv"},
			{"3856", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"32", "rybryb"},
			{"33", "vrvbvg"},
			{"55", "groovyyoyo"},
			{"103", "roygbvroygbvroygbv"},
			{"6415", in},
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

var dist = map[string]map[string]int{
	"r": {
		"r": 6,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	},
	"o": {
		"r": 5,
		"o": 6,
		"y": 1,
		"g": 2,
		"b": 3,
		"v": 4,
	},
	"y": {
		"r": 4,
		"o": 5,
		"y": 6,
		"g": 1,
		"b": 2,
		"v": 3,
	},
	"g": {
		"r": 3,
		"o": 4,
		"y": 5,
		"g": 6,
		"b": 1,
		"v": 2,
	},
	"b": {
		"r": 2,
		"o": 3,
		"y": 4,
		"g": 5,
		"b": 6,
		"v": 1,
	},
	"v": {
		"r": 1,
		"o": 2,
		"y": 3,
		"g": 4,
		"b": 5,
		"v": 6,
	},
}

var order = map[string][]string{
	"r": {"r", "v", "b", "g", "y", "o"},
	"v": {"v", "b", "g", "y", "o", "r"},
	"b": {"b", "g", "y", "o", "r", "v"},
	"g": {"g", "y", "o", "r", "v", "b"},
	"y": {"y", "o", "r", "v", "b", "g"},
	"o": {"o", "r", "v", "b", "g", "y"},
}

func (d *Day) part1(in string) string {
	chars := stringutil.Chars(in)
	curr := "r"
	travelled := 0
	for _, char := range chars {
		d := dist[curr][char]
		travelled += d
		curr = char
	}
	return strconv.Itoa(travelled)
}

func (d *Day) part2(in string) string {
	chars := stringutil.Chars(in)
	freqs := sliceutil.FrequenciesString(chars)

	curr := "r"
	steps := 0
	for range chars {
		for i, next := range order[curr] {
			if freqs[next] > 0 {
				freqs[next]--
				steps += 6 - i
				curr = next
				break
			}
		}
	}

	return strconv.Itoa(steps)
}

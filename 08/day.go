package _08

import (
	"AOC26/osutil"
	"AOC26/types"
	"math"
	"strconv"
	"strings"
)

const day = 8

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"dceacbed", "Seed: abcde\nPassword start: 60\nPassword length: 8\n"},
			{"tpnvcjwbjtbvcjtp", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"edebcaac", "Seed: abcde\nPassword start: 60\nPassword length: 8\n"},
			{"vbtjwbpnjcjwbpnv", in},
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
	p := parse(in)
	pass := ""
	for i := 0; i < p.length; i++ {
		pass += getChar(p.seed, p.start+i-1)
	}

	return pass
}

func (d *Day) part2(in string) string {
	p := parse(in)

	p.start += 100000000000000

	pass := ""
	for i := 0; i < p.length; i++ {
		pass += getChar(p.seed, p.start+i-1)
	}

	return pass
}

func getChar(seed string, i int) string {
	if i < len(seed) {
		return string(seed[i])
	}

	sequenceIndex := i - len(seed) + 1
	n := int(math.Ceil((-1 + math.Sqrt(1+8*float64(sequenceIndex))) / 2))
	remainder := int(float64(n*(n+1))/2) - sequenceIndex
	mapsTo := n - 1 + remainder

	return getChar(seed, mapsTo)
}

type puzzle struct {
	seed   string
	start  int
	length int
}

func parse(in string) puzzle {
	lines := strings.Split(in, "\n")
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	length, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])

	return puzzle{
		seed:   lines[0][6:],
		start:  start,
		length: length,
	}
}

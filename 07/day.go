package _07

import (
	"AOC26/osutil"
	"AOC26/types"
	"fmt"
	"strings"
)

const day = 7

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"10185,13797", "A is at 10606,13707\nB is +17,-161 from A\nC is -91,+60 from D\nE is at 10379,13888\nG is +0,-0 from H\nSHOVEL is between F and C\nF is at 9960,13817\nD is between E and B\n"},
			{"11165,19104", in},
		}
	} else if part == 2 {
		return []types.TestCase{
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
	instructions := parse(in)
	res := solveDFS("SHOVEL", instructions)

	return res.String()
}

func (d *Day) part2(in string) string {
	// I don't really feel like doing this one
	return ""
}

func solveDFS(loc string, instructions map[string]instruction) types.Coord {
	fmt.Println("SOLVE", loc, instructions[loc])
	switch instructions[loc].op {
	case "at":
		return instructions[loc].coord
	case "from":

		return solveDFS(instructions[loc].source, instructions).Add(instructions[loc].diff)
	case "between":
		a := solveDFS(instructions[loc].source, instructions)
		b := solveDFS(instructions[loc].target, instructions)
		return types.Coord{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
	}

	return types.Coord{}
}

type instruction struct {
	loc    string
	op     string
	source string
	target string
	coord  types.Coord
	diff   types.Coord
}

func parse(in string) map[string]instruction {
	lines := strings.Split(in, "\n")

	instr := make(map[string]instruction)

	for _, line := range lines {
		parts := strings.Split(line, " ")
		i := instruction{loc: parts[0]}
		if len(parts) == 4 {
			i.op = "at"
			i.coord = types.Coord{}.From(parts[3])
		} else if len(parts) == 5 {
			i.op = "from"
			i.diff = types.Coord{}.From(parts[2])
			i.source = parts[4]
		} else if len(parts) == 6 {
			i.op = "between"
			i.source = parts[3]
			i.target = parts[5]
		}
		instr[i.loc] = i
	}

	return instr
}

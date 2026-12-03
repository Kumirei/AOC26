package main

import (
	"AOC26/input"
	"AOC26/solve"
	"fmt"
)

func main() {
	day01()
	day02()
	day03()
}

func Result(expected, value string) bool {
	pass := expected == value
	if pass {
		fmt.Printf("PASS %s\n", value)
	} else {
		fmt.Printf("FAIL Expected %s, Got %s\n", expected, value)
	}

	return pass
}

type Case struct {
	Part     int
	Expected string
	Input    string
}

func solver(day int, cases []Case, part1Solver, part2Solver func(string) string) {
	fmt.Printf("\n--------------------------------\n             Day %02d\n--------------------------------\n", day)
	for i, c := range cases {
		if i > 0 && cases[i-1].Part != c.Part {
			fmt.Println()
		}
		if c.Part == 1 {
			_ = Result(c.Expected, part1Solver(c.Input))
		} else {
			_ = Result(c.Expected, part2Solver(c.Input))

		}
	}
}

func day01() {
	example := "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"
	day := 1
	in := input.Day(day)
	cases := []Case{
		{1, "186276", example},
		{1, "30132480", in},

		{2, "193050", example},
		{2, "13971330", in},
	}
	solver(day, cases, solve.D01P1, solve.D01P2)
}

func day02() {
	day := 2
	in := input.Day(day)
	cases := []Case{
		{1, "16", "obbvb"},
		{1, "11", "roygbv"},
		{1, "30", "vbgyor"},
		{1, "35", "vvvvvv"},
		{1, "3856", in},

		{2, "32", "rybryb"},
		{2, "33", "vrvbvg"},
		{2, "55", "groovyyoyo"},
		{2, "103", "roygbvroygbvroygbv"},
		{2, "6415", in},
	}
	solver(day, cases, solve.D02P1, solve.D02P2)
}

func day03() {
	day := 3
	in := input.Day(day)
	cases := []Case{
		{1, "1", "#...#\n.....\n.....\n.....\n#...#\n"},
		{1, "1", ".#..#\n.....\n.....\n.#..#\n.....\n"},
		{1, "1", ".....\n.....\n.##..\n.##..\n.....\n"},
		{1, "1", "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n"},
		{1, "2", "#..#\n.##.\n.##.\n#..#\n"},
		{1, "2", "#...#\n.....\n..#.#\n.....\n#.#.#\n"},
		{1, "2", "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#\n"},
		{1, "2", ".##..\n.##.#\n.....\n#.##.\n..##.\n"},
		{1, "5", "#.#.#\n.....\n#.#.#\n.....\n#.#.#\n"},
		{1, "30", "#####\n#####\n#####\n#####\n#####\n"},
		{1, "405", in},

		{2, "1", "#...#\n.....\n.....\n.....\n#...#\n"},
		{2, "1", ".#...\n....#\n.....\n#....\n...#.\n"},
		{2, "1", "..#..\n.....\n#...#\n.....\n..#..\n"},
		{2, "1", "....#..\n.......\n#......\n.......\n......#\n.......\n..#....\n"},
		{2, "6", "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#\n"},
		{2, "6", "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..\n"},
		{2, "5", "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n"},
		{2, "196", "#######\n#######\n#######\n#######\n#######\n#######\n#######\n"},
		{2, "2433", in},
	}
	solver(day, cases, solve.D03P1, solve.D03P2)
}

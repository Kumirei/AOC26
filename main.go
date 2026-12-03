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

func Result(example bool, expected, value string) bool {
	exampleStr := " (example)"
	if !example {
		exampleStr = " "
	}
	pass := expected == value
	if pass {
		fmt.Printf("PASS %s%s\n", value, exampleStr)
	} else {
		fmt.Printf("FAIL Expected %s, Got %s%s\n", expected, value, exampleStr)
	}

	return pass
}

func day01() {
	day := 1
	example := "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"
	in := input.Day(day)

	fmt.Printf("\n--------------------------------\n             Day %02d\n--------------------------------\n", day)
	_ = Result(true, "186276", solve.D01P1(example))
	_ = Result(false, "30132480", solve.D01P1(in))
	fmt.Println()
	_ = Result(true, "193050", solve.D01P2(example))
	_ = Result(false, "13971330", solve.D01P2(in))
}

func day02() {
	day := 2
	in := input.Day(day)
	fmt.Printf("\n--------------------------------\n             Day %02d\n--------------------------------\n", day)
	_ = Result(true, "16", solve.D02P1("obbvb"))
	_ = Result(true, "11", solve.D02P1("roygbv"))
	_ = Result(true, "30", solve.D02P1("vbgyor"))
	_ = Result(true, "35", solve.D02P1("vvvvvv"))
	_ = Result(false, "3856", solve.D02P1(in))
	fmt.Println()
	_ = Result(true, "32", solve.D02P2("rybryb"))
	_ = Result(true, "33", solve.D02P2("vrvbvg"))
	_ = Result(true, "55", solve.D02P2("groovyyoyo"))
	_ = Result(true, "103", solve.D02P2("roygbvroygbvroygbv"))
	_ = Result(false, "6415", solve.D02P2(in))
}

func day03() {
	day := 3
	in := input.Day(day)
	fmt.Printf("\n--------------------------------\n             Day %02d\n--------------------------------\n", day)
	_ = Result(true, "1", solve.D03P1("#...#\n.....\n.....\n.....\n#...#\n"))
	_ = Result(true, "1", solve.D03P1(".#..#\n.....\n.....\n.#..#\n.....\n"))
	_ = Result(true, "1", solve.D03P1(".....\n.....\n.##..\n.##..\n.....\n"))
	_ = Result(true, "1", solve.D03P1("#.###\n.##.#\n##.##\n.#.#.\n.##.#\n"))
	_ = Result(true, "2", solve.D03P1("#..#\n.##.\n.##.\n#..#\n"))
	_ = Result(true, "2", solve.D03P1("#...#\n.....\n..#.#\n.....\n#.#.#\n"))
	_ = Result(true, "2", solve.D03P1("#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#\n"))
	_ = Result(true, "2", solve.D03P1(".##..\n.##.#\n.....\n#.##.\n..##.\n"))
	_ = Result(true, "5", solve.D03P1("#.#.#\n.....\n#.#.#\n.....\n#.#.#\n"))
	_ = Result(true, "30", solve.D03P1("#####\n#####\n#####\n#####\n#####\n"))
	_ = Result(false, "405", solve.D03P1(in))
	fmt.Println()
	_ = Result(true, "1", solve.D03P2("#...#\n.....\n.....\n.....\n#...#\n"))
	_ = Result(true, "1", solve.D03P2(".#...\n....#\n.....\n#....\n...#.\n"))
	_ = Result(true, "1", solve.D03P2("..#..\n.....\n#...#\n.....\n..#..\n"))
	_ = Result(true, "1", solve.D03P2("....#..\n.......\n#......\n.......\n......#\n.......\n..#....\n"))
	_ = Result(true, "6", solve.D03P2("#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#\n"))
	_ = Result(true, "6", solve.D03P2("..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..\n"))
	_ = Result(true, "5", solve.D03P2("#.###\n.##.#\n##.##\n.#.#.\n.##.#\n"))
	_ = Result(true, "196", solve.D03P2("#######\n#######\n#######\n#######\n#######\n#######\n#######\n"))
	_ = Result(false, "2433", solve.D03P2(in))
}

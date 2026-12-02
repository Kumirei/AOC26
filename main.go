package main

import (
	"AOC26/d01"
	"AOC26/d02"
	"AOC26/input"
	"fmt"
	"strconv"
)

func main() {
	day01()
	day02()
}

func Result(day int, part int, example bool, expected, value string) bool {
	exampleStr := "E"
	if !example {
		exampleStr = " "
	}
	pass := expected == value
	if pass {
		fmt.Printf("PASS D%02dP%d%s: %s\n", day, part, exampleStr, value)
	} else {
		fmt.Printf("FAIL D%02dP%d%s: Expected %s, Got %s\n", day, part, exampleStr, expected, value)
	}

	return pass
}

func day01() {
	var solution = map[string]int{
		"P1E": 186276,
		"P1":  30132480,
		"P2E": 193050,
		"P2":  13971330,
	}

	data := input.Day(1)
	val := d01.Part1(data.Example)
	if pass := Result(1, 1, true, strconv.Itoa(solution["P1E"]), strconv.Itoa(val)); !pass {
		return
	}

	val = d01.Part1(data.Input)
	if pass := Result(1, 1, false, strconv.Itoa(solution["P1"]), strconv.Itoa(val)); !pass {
		return
	}

	val = d01.Part2(data.Example)
	if pass := Result(1, 2, true, strconv.Itoa(solution["P2E"]), strconv.Itoa(val)); !pass {
		return
	}

	val = d01.Part2(data.Input)
	_ = Result(1, 2, false, strconv.Itoa(solution["P2"]), strconv.Itoa(val))
}

func day02() {
	day := 2
	var solution = map[string]int{
		"P1E": 23,
		"P1":  3856,
		"P2E": 103,
		"P2":  0,
	}

	data := input.Day(day)
	val := d02.Part1(data.Example)
	if pass := Result(day, 1, true, strconv.Itoa(solution["P1E"]), strconv.Itoa(val)); !pass {
		return
	}

	val = d02.Part1(data.Input)
	if pass := Result(day, 1, false, strconv.Itoa(solution["P1"]), strconv.Itoa(val)); !pass {
		return
	}

	val = d02.Part2(data.Example)
	if pass := Result(day, 2, true, strconv.Itoa(solution["P2E"]), strconv.Itoa(val)); !pass {
		return
	}

	val = d02.Part2(data.Input)
	_ = Result(day, 2, false, strconv.Itoa(solution["P2"]), strconv.Itoa(val))
}

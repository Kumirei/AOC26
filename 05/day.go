package _05

import (
	"AOC26/osutil"
	"AOC26/types"
	"strconv"
	"strings"
)

const day = 5

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"4268", "[9] [*9] [/2] [1->9] [oct] [bksp]"},
			{"26802", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"35332647", "[9] [*9] [/2] [1->9] [oct] [bksp]"},
			{"38501760", in},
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
	buttons := parse(in)
	inReach := reachable(0, buttons, 3, make(map[state]map[int]struct{}))

	sum := 0
	for k := range inReach {
		sum += k
	}

	return strconv.Itoa(sum)
}

func (d *Day) part2(in string) string {
	buttons := parse(in)
	inReach := reachable(0, buttons, -1, make(map[state]map[int]struct{}))

	sum := 0
	for k := range inReach {
		sum += k
	}

	return strconv.Itoa(sum)
}

type state struct {
	value   int
	presses int
}

func reachable(start int, buttons []button, presses int, memo map[state]map[int]struct{}) map[int]struct{} {
	statePresses := presses
	if presses < 0 {
		statePresses = -1
	}
	s := state{value: start, presses: statePresses}
	if value, ok := memo[s]; ok {
		return value
	}

	inReach := make(map[int]struct{})
	inReach[start] = struct{}{}
	memo[s] = inReach
	if presses == 0 {
		return inReach
	}

	for _, b := range buttons {

		newValue := start
		if b.operator == "append" {
			newValue = start*10 + b.value
		} else if b.operator == "*" {
			newValue = start * b.value
		} else if b.operator == "/" {
			newValue = start / b.value
		} else if b.operator == "->" {
			startStr := strconv.Itoa(start)
			sourceStr := strconv.Itoa(b.source)
			valueStr := strconv.Itoa(b.value)
			replaced := strings.ReplaceAll(startStr, sourceStr, valueStr)
			newValue, _ = strconv.Atoi(replaced)
		} else if b.operator == "oct" {
			newValue, _ = strconv.Atoi(strconv.FormatInt(int64(start), 8))
		} else if b.operator == "bksp" {
			startStr := strconv.Itoa(start)
			newValue, _ = strconv.Atoi(startStr[:len(startStr)-1])
		}

		if newValue > 9999 {
			continue
		}

		for k, v := range reachable(newValue, buttons, presses-1, memo) {
			inReach[k] = v
		}
	}

	return inReach
}

type button struct {
	operator string
	source   int
	value    int
}

func parse(in string) []button {
	parts := strings.Split(in, " ")
	buttons := make([]button, len(parts))
	for i, part := range parts {
		part = part[1 : len(part)-1]
		if part == "oct" {
			buttons[i].operator = "oct"
		} else if part == "bksp" {
			buttons[i].operator = "bksp"
		} else if string(part[0]) == "*" {
			buttons[i].operator = "*"
			part = part[1:]
			buttons[i].value, _ = strconv.Atoi(part)
		} else if string(part[0]) == "/" {
			buttons[i].operator = "/"
			part = part[1:]
			buttons[i].value, _ = strconv.Atoi(part)
		} else if strings.Contains(part, "->") {
			buttons[i].operator = "->"
			nums := strings.Split(part, "->")
			buttons[i].source, _ = strconv.Atoi(nums[0])
			buttons[i].value, _ = strconv.Atoi(nums[1])
		} else {
			buttons[i].operator = "append"
			buttons[i].value, _ = strconv.Atoi(part)
		}
	}

	return buttons
}

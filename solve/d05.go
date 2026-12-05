package solve

import (
	"strconv"
	"strings"
)

func D05P1(in string) string {
	buttons := d05Parse(strings.TrimSpace(in))
	reachable := d05Reachable(0, buttons, 3, make(map[d05State]map[int]struct{}))

	sum := 0
	for k := range reachable {
		sum += k
	}

	return strconv.Itoa(sum)
}

func D05P2(in string) string {
	buttons := d05Parse(strings.TrimSpace(in))
	reachable := d05Reachable(0, buttons, -1, make(map[d05State]map[int]struct{}))

	sum := 0
	for k := range reachable {
		sum += k
	}

	return strconv.Itoa(sum)
}

type d05State struct {
	value   int
	presses int
}

func d05Reachable(start int, buttons []d05Button, presses int, memo map[d05State]map[int]struct{}) map[int]struct{} {
	statePresses := presses
	if presses < 0 {
		statePresses = -1
	}
	state := d05State{value: start, presses: statePresses}
	if value, ok := memo[state]; ok {
		return value
	}

	reachable := make(map[int]struct{})
	reachable[start] = struct{}{}
	memo[state] = reachable
	if presses == 0 {
		return reachable
	}

	for _, button := range buttons {

		newValue := start
		if button.operator == "append" {
			newValue = start*10 + button.value
		} else if button.operator == "*" {
			newValue = start * button.value
		} else if button.operator == "/" {
			newValue = start / button.value
		} else if button.operator == "->" {
			startStr := strconv.Itoa(start)
			sourceStr := strconv.Itoa(button.source)
			valueStr := strconv.Itoa(button.value)
			replaced := strings.ReplaceAll(startStr, sourceStr, valueStr)
			newValue, _ = strconv.Atoi(replaced)
		} else if button.operator == "oct" {
			newValue, _ = strconv.Atoi(strconv.FormatInt(int64(start), 8))
		} else if button.operator == "bksp" {
			startStr := strconv.Itoa(start)
			newValue, _ = strconv.Atoi(startStr[:len(startStr)-1])
		}

		if newValue > 9999 {
			continue
		}

		for k, v := range d05Reachable(newValue, buttons, presses-1, memo) {
			reachable[k] = v
		}
	}

	return reachable
}

type d05Button struct {
	operator string
	source   int
	value    int
}

func d05Parse(in string) []d05Button {
	parts := strings.Split(in, " ")
	buttons := make([]d05Button, len(parts))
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

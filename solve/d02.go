package solve

import (
	"AOC26/input"
	"AOC26/sliceutil"
	"strconv"
	"strings"
)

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

func D02P1(in string) string {
	chars := input.Chars(strings.TrimSpace(in))
	curr := "r"
	travelled := 0
	for _, char := range chars {
		d := dist[curr][char]
		travelled += d
		curr = char
	}
	return strconv.Itoa(travelled)
}

var order = map[string][]string{
	"r": {"r", "v", "b", "g", "y", "o"},
	"v": {"v", "b", "g", "y", "o", "r"},
	"b": {"b", "g", "y", "o", "r", "v"},
	"g": {"g", "y", "o", "r", "v", "b"},
	"y": {"y", "o", "r", "v", "b", "g"},
	"o": {"o", "r", "v", "b", "g", "y"},
}

func D02P2(in string) string {
	chars := input.Chars(strings.TrimSpace(in))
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

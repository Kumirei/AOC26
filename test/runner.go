package test

import (
	"AOC26/types"
	"fmt"
	"strings"
	"testing"
)

type Test struct {
	Expected string
	Input    string
}

func RunTests(t *testing.T, day types.Day) {
	testPart(t, day, 1)
	testPart(t, day, 2)
}

func testPart(t *testing.T, day types.Day, part int) {
	testCases := day.TestCases(part)
	for i, tt := range testCases {
		name := fmt.Sprintf("D%02dP%d/%d", day.Day(), part, i)
		t.Run(name, func(t *testing.T) {
			got := day.Solve(part, strings.TrimSpace(tt.Input))
			if got != tt.Expected {
				t.Errorf("got %v, want %v", got, tt.Expected)
			}
		})
	}
}

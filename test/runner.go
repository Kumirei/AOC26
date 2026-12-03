package test

import (
	"strconv"
	"testing"
)

type Test struct {
	Expected string
	Input    string
}

func RunTests(t *testing.T, tests []Test, solver func(string) string) {
	for i, tt := range tests {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			got := solver(tt.Input)
			if got != tt.Expected {
				t.Errorf("got %v, want %v", got, tt.Expected)
			}
		})
	}
}

package solve

import (
	"AOC26/input"
	"AOC26/test"
	"testing"
)

func TestD06P1(t *testing.T) {
	tests := []test.Test{
		{"6", "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3\n"},
		{"625", input.Day(6)},
	}

	test.RunTests(t, tests, D06P1)
}

func TestD06P2(t *testing.T) {
	tests := []test.Test{
		{"12,22", "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3\n"},
		{"43,47", input.Day(6)},
	}

	test.RunTests(t, tests, D06P2)
}

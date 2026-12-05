package solve

import (
	"AOC26/input"
	"AOC26/test"
	"testing"
)

func TestD05P1(t *testing.T) {
	tests := []test.Test{
		{"4268", "[9] [*9] [/2] [1->9] [oct] [bksp]"},
		{"26802", input.Day(5)},
	}

	test.RunTests(t, tests, D05P1)
}

func TestD05P2(t *testing.T) {
	tests := []test.Test{
		{"35332647", "[9] [*9] [/2] [1->9] [oct] [bksp]"},
		{"38501760", input.Day(5)},
	}

	test.RunTests(t, tests, D05P2)
}

package solve

import (
	"AOC26/input"
	"AOC26/test"
	"testing"
)

const d01Example = "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"

func TestD01P1(t *testing.T) {
	in := input.Day(1)
	tests := []test.Test{
		{"186276", d01Example},
		{"30132480", in},
	}

	test.RunTests(t, tests, D01P1)
}

func TestD01P2(t *testing.T) {
	in := input.Day(1)
	tests := []test.Test{
		{"193050", d01Example},
		{"13971330", in},
	}

	test.RunTests(t, tests, D01P2)
}

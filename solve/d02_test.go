package solve

import (
	"AOC26/input"
	"AOC26/test"
	"testing"
)

func TestD02P1(t *testing.T) {
	in := input.Day(2)
	tests := []test.Test{
		{"16", "obbvb"},
		{"11", "roygbv"},
		{"30", "vbgyor"},
		{"35", "vvvvvv"},
		{"3856", in},
	}

	test.RunTests(t, tests, D02P1)
}

func TestD02P2(t *testing.T) {
	in := input.Day(2)
	tests := []test.Test{
		{"32", "rybryb"},
		{"33", "vrvbvg"},
		{"55", "groovyyoyo"},
		{"103", "roygbvroygbvroygbv"},
		{"6415", in},
	}

	test.RunTests(t, tests, D02P2)
}

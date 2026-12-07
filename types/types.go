package types

type Coord struct {
	X, Y int
}

type TestCase struct {
	Expected string
	Input    string
}

type Day interface {
	Day() int
	TestCases(part int) []TestCase
	Solve(part int, input string) string
}

package types

import (
	"fmt"
	"strconv"
	"strings"
)

type Coord struct {
	X, Y int
}

// Parses a string coord like "1,2" into a Coord
func (c Coord) From(str string) Coord {
	parts := strings.Split(str, ",")
	x, _ := strconv.Atoi(parts[0])
	y, _ := strconv.Atoi(parts[1])
	c.X = x
	c.Y = y
	return c
}

func (c Coord) Add(other Coord) Coord {
	return Coord{c.X + other.X, c.Y + other.Y}
}

func (c Coord) String() string {
	return fmt.Sprintf("%d,%d", c.X, c.Y)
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

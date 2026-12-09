package _09

import (
	"AOC26/osutil"
	"AOC26/stringutil"
	"AOC26/types"
	"fmt"
	"strings"
)

const day = 9

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"290521", "...#..\n......\nF...F.\nL..7..\n......\n...#..\n"},
			{"7972978718", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"662985", "...#..\n......\nF...F.\nL..7..\n......\n...#..\n"},
			{"8699919838", in},
		}
	}
	return []types.TestCase{}
}

func (d *Day) Solve(part int, in string) string {
	if part == 1 {
		return d.part1(in)
	} else if part == 2 {
		return d.part2(in)
	}
	return ""
}

func (d *Day) part1(in string) string {
	puzzle := parse(in)
	deduce(puzzle)
	return fmt.Sprint(printingCost(puzzle))
}

func (d *Day) part2(in string) string {
	puzzle := parse(in)
	deduce(puzzle)
	solve(puzzle)

	return fmt.Sprint(printingCost(puzzle))
}

func solve(puzzle *puzzle) {
	solveDfs(puzzle, types.Coord{0, 0}, types.Coord{0, 1}, "up")
}

func solveDfs(puzzle *puzzle, start, curr types.Coord, from string) bool {
	if start == curr {
		return checkSolved(puzzle)
	}

	newDirs := possibleDirections(puzzle, curr, from)
	if len(newDirs) == 0 {
		return false
	}

	// Mark curr as part of the walked path while we explore past it.
	puzzle.visited[curr.Y][curr.X] = true
	puzzle.nVisited++
	defer func() {
		puzzle.visited[curr.Y][curr.X] = false
		puzzle.nVisited--
	}()

	char := puzzle.grid[curr.Y][curr.X]
	if char == "." {
		mark := len(puzzle.trail)
		for _, dir := range newDirs {
			next := curr.Add(dirs[dir])
			set(puzzle, curr, newChar[from][dir])
			if deduceNear(puzzle, curr) && connected(puzzle, next) && solveDfs(puzzle, start, next, inverseDirs[dir]) {
				return true
			}
			undo(puzzle, mark)
		}
	} else {
		dir := newDirs[0]
		return solveDfs(puzzle, start, curr.Add(dirs[dir]), inverseDirs[dir])
	}

	return false
}

// connected checks that every cell not yet on the walked path can still be
// reached from the walk's current end. Otherwise the loop can't cover them.
func connected(puzzle *puzzle, from types.Coord) bool {
	seen := make([]bool, puzzle.width*puzzle.height)
	seen[from.Y*puzzle.width+from.X] = true
	stack := []types.Coord{from}
	reached := 1
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, side := range sides {
			if connectionType(puzzle, c, side) == -1 {
				continue
			}
			n := c.Add(dirs[side])
			if puzzle.visited[n.Y][n.X] || seen[n.Y*puzzle.width+n.X] {
				continue
			}
			seen[n.Y*puzzle.width+n.X] = true
			reached++
			stack = append(stack, n)
		}
	}
	return reached == puzzle.cells-puzzle.nVisited
}

func solvable(puzzle *puzzle) bool {
	for y := 0; y < puzzle.height; y++ {
		for x := 0; x < puzzle.width; x++ {
			if puzzle.grid[y][x] == "#" {
				continue
			}
			up, right, down, left := neighbors(puzzle, types.Coord{x, y})
			blocked := 0
			if up == -1 {
				blocked++
			}
			if right == -1 {
				blocked++
			}
			if down == -1 {
				blocked++
			}
			if left == -1 {
				blocked++
			}
			if blocked > 2 {
				return false
			}
		}
	}
	return true
}

func checkSolved(puzzle *puzzle) bool {
	seen := make(map[types.Coord]struct{})
	start := types.Coord{0, 0}
	curr := start
	from := "right"
	for {
		if _, ok := seen[curr]; ok {
			break
		}
		seen[curr] = struct{}{}
		dir := nextDir[puzzle.grid[curr.Y][curr.X]][from]
		curr = curr.Add(dirs[dir])
		from = inverseDirs[dir]
	}

	for y := 0; y < puzzle.height; y++ {
		for x := 0; x < puzzle.width; x++ {
			if puzzle.grid[y][x] == "." {
				return false
			}
			if puzzle.grid[y][x] == "#" {
				continue
			}
			if _, ok := seen[types.Coord{x, y}]; !ok {
				return false
			}
		}
	}

	return true
}

var nextDir = map[string]map[string]string{
	"|": {"up": "down", "down": "up"},
	"-": {"left": "right", "right": "left"},
	"F": {"right": "down", "down": "right"},
	"7": {"left": "down", "down": "left"},
	"L": {"up": "right", "right": "up"},
	"J": {"up": "left", "left": "up"},
}

var newChar = map[string]map[string]string{
	"up":    {"right": "L", "down": "|", "left": "J"},
	"right": {"up": "L", "down": "F", "left": "-"},
	"down":  {"up": "|", "right": "F", "left": "7"},
	"left":  {"up": "J", "right": "-", "down": "7"},
}

func possibleDirections(puzzle *puzzle, curr types.Coord, from string) []string {
	up, right, down, left := neighbors(puzzle, curr)
	if from != "up" && up == 1 {
		return []string{"up"}
	}
	if from != "right" && right == 1 {
		return []string{"right"}
	}
	if from != "down" && down == 1 {
		return []string{"down"}
	}
	if from != "left" && left == 1 {
		return []string{"left"}
	}

	dirs := []string{}
	if from != "up" && up == 0 {
		dirs = append(dirs, "up")
	}
	if from != "right" && right == 0 {
		dirs = append(dirs, "right")
	}
	if from != "down" && down == 0 {
		dirs = append(dirs, "down")
	}
	if from != "left" && left == 0 {
		dirs = append(dirs, "left")
	}

	return dirs
}

var costMap = map[string]int{
	"|": 2,
	"-": 3,
	"F": 5,
	"7": 7,
	"L": 11,
	"J": 13,
}

func printingCost(puzzle *puzzle) int {
	cost := 0

	for y, line := range puzzle.grid {
		for x, char := range line {
			cost += costMap[char] * (1*y + 1000*x + 1)
		}
	}

	return cost
}

func print(puzzle *puzzle) {
	for _, line := range puzzle.grid {
		fmt.Println(strings.Join(line, ""))
	}
}

var dirs = map[string]types.Coord{
	"down":  {0, 1},
	"right": {1, 0},
	"up":    {0, -1},
	"left":  {-1, 0},
}

var inverseDirs = map[string]string{
	"down":  "up",
	"right": "left",
	"up":    "down",
	"left":  "right",
}

func deduce(puzzle *puzzle) {
	changed := true
	for changed {
		changed = false
		for y := 0; y < puzzle.height; y++ {
			for x := 0; x < puzzle.width; x++ {
				if puzzle.grid[y][x] != "." {
					continue
				}
				chars := possibleChars(puzzle, types.Coord{x, y})
				if len(chars) == 1 {
					puzzle.grid[y][x] = chars[0]
					changed = true
				}
			}
		}
	}
}

func deduceNear(puzzle *puzzle, coord types.Coord) bool {
	queue := []types.Coord{}
	pushNeighbors := func(c types.Coord) {
		for _, dir := range sides {
			n := c.Add(dirs[dir])
			if n.X < 0 || n.X >= puzzle.width || n.Y < 0 || n.Y >= puzzle.height {
				continue
			}
			queue = append(queue, n)
		}
	}
	if closesSmallLoop(puzzle, coord) {
		return false
	}
	pushNeighbors(coord)
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		if puzzle.grid[c.Y][c.X] != "." {
			continue
		}
		chars := possibleChars(puzzle, c)
		if len(chars) == 0 {
			return false
		}
		if len(chars) == 1 {
			set(puzzle, c, chars[0])
			if closesSmallLoop(puzzle, c) {
				return false
			}
			pushNeighbors(c)
		}
	}
	return true
}

// closesSmallLoop follows the pipe through c. If it comes back to c before
// covering every non-# cell, it's a closed loop that can't be the answer.
func closesSmallLoop(puzzle *puzzle, c types.Coord) bool {
	char := puzzle.grid[c.Y][c.X]
	from := ""
	for _, s := range sides {
		if connections[char][s] {
			from = s
			break
		}
	}
	if from == "" {
		return false
	}
	curr := c
	for n := 1; n <= puzzle.cells; n++ {
		dir, ok := nextDir[effectiveChar(puzzle, curr)][from]
		if !ok {
			return false // reached an undecided cell: the chain is still open
		}
		curr = curr.Add(dirs[dir])
		from = inverseDirs[dir]
		if curr == c {
			return n < puzzle.cells
		}
	}
	return false
}

// set writes a cell and records the old value so undo can restore it.
func set(puzzle *puzzle, c types.Coord, char string) {
	puzzle.trail = append(puzzle.trail, change{c, puzzle.grid[c.Y][c.X]})
	puzzle.grid[c.Y][c.X] = char
}

func undo(puzzle *puzzle, mark int) {
	for len(puzzle.trail) > mark {
		ch := puzzle.trail[len(puzzle.trail)-1]
		puzzle.grid[ch.c.Y][ch.c.X] = ch.old
		puzzle.trail = puzzle.trail[:len(puzzle.trail)-1]
	}
}

type change struct {
	c   types.Coord
	old string
}

func possibleChars(puzzle *puzzle, coord types.Coord) []string {
	up, right, down, left := neighbors(puzzle, coord)
	conn := [4]int{up, right, down, left}

	// A pipe fits if every side it opens on can connect, and every side that
	// must connect is one it opens on. Empty result = contradiction.
	chars := []string{}
	for _, p := range pipes {
		ok := true
		for i, side := range sides {
			opens := connections[p][side]
			if (opens && conn[i] == -1) || (!opens && conn[i] == 1) {
				ok = false
				break
			}
		}
		if ok {
			chars = append(chars, p)
		}
	}
	return chars
}

var pipes = []string{"|", "-", "F", "7", "L", "J"}
var sides = []string{"up", "right", "down", "left"}

var connections = map[string]map[string]bool{
	".": {
		"up":    true,
		"right": true,
		"down":  true,
		"left":  true,
	},
	"#": {
		"up":    false,
		"right": false,
		"down":  false,
		"left":  false,
	},
	"|": {
		"up":    true,
		"right": false,
		"down":  true,
		"left":  false,
	},
	"-": {
		"up":    false,
		"right": true,
		"down":  false,
		"left":  true,
	},
	"F": {
		"up":    false,
		"right": true,
		"down":  true,
		"left":  false,
	},
	"7": {
		"up":    false,
		"right": false,
		"down":  true,
		"left":  true,
	},
	"L": {
		"up":    true,
		"right": true,
		"down":  false,
		"left":  false,
	},
	"J": {
		"up":    true,
		"right": false,
		"down":  false,
		"left":  true,
	},
}

func neighbors(puzzle *puzzle, coord types.Coord) (int, int, int, int) {
	return connectionType(puzzle, coord, "up"), connectionType(puzzle, coord, "right"), connectionType(puzzle, coord, "down"), connectionType(puzzle, coord, "left")
}

func connectionType(puzzle *puzzle, coord types.Coord, dir string) int {
	a := effectiveChar(puzzle, coord)
	b := effectiveChar(puzzle, coord.Add(dirs[dir]))
	if a == "." && b == "." {
		return 0
	}
	if !connections[a][dir] || !connections[b][inverseDirs[dir]] {
		return -1
	}
	return 1

}

func effectiveChar(puzzle *puzzle, coord types.Coord) string {
	if coord.X < 0 || coord.Y < 0 || coord.X >= puzzle.width || coord.Y >= puzzle.height {
		return "#"
	}
	return puzzle.grid[coord.Y][coord.X]
}

type puzzle struct {
	height, width int
	grid          [][]string
	trail         []change
	cells         int // number of non-# cells
	visited       [][]bool
	nVisited      int
}

func parse(in string) *puzzle {
	grid := stringutil.CharGrid(in)
	cells := 0
	for _, row := range grid {
		for _, c := range row {
			if c != "#" {
				cells++
			}
		}
	}
	return &puzzle{
		grid:   grid,
		width:  len(grid[0]),
		height: len(grid),
		cells:  cells,
		visited: func() [][]bool {
			v := make([][]bool, len(grid))
			for i := range v {
				v[i] = make([]bool, len(grid[0]))
			}
			return v
		}(),
	}
}

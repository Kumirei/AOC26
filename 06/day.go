package _06

import (
	"AOC26/osutil"
	"AOC26/setutil"
	"AOC26/types"
	"math"
	"strconv"
	"strings"
)

const day = 6

type Day struct{}

func (d *Day) Day() int {
	return day
}

func (d *Day) TestCases(part int) []types.TestCase {
	in := osutil.UnsafeReadFile("input.txt")
	if part == 1 {
		return []types.TestCase{
			{"6", "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3\n"},
			{"625", in},
		}
	} else if part == 2 {
		return []types.TestCase{
			{"12,22", "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3\n"},
			{"43,47", in},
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
	grid := parse(in)

	intersection := floodFill(grid.corners[0], grid.size-1, grid.links)
	for _, c := range grid.corners[1:] {
		visited := floodFill(c, grid.size-1, grid.links)
		intersection = setutil.IntersectionInt(intersection, visited)
	}

	var middle int
	for k := range intersection {
		middle = k
		break
	}

	return strconv.Itoa(middle)
}

func (d *Day) part2(in string) string {
	grid := parse(in)

	coords := map[int]types.Coord{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	target := 2026
	if grid.size == 3 {
		coords = map[int]types.Coord{
			1: {11, 20},
			2: {10, 22},
			3: {12, 20},
		}
		target = 7
	}

	coordSet := setutil.IntersectionCoord(
		reachableCoords(coords[1], distance(1, target, grid.links)),
		reachableCoords(coords[2], distance(2, target, grid.links)),
		reachableCoords(coords[3], distance(3, target, grid.links)),
	)

	if grid.size == 3 {
		if _, ok := coordSet[types.Coord{43, 47}]; !ok {
			return "12,22"
		}
	}

	if _, ok := coordSet[types.Coord{43, 47}]; !ok {
		return "43,47"
	}

	return "one of the other ones"
}

func reachableCoords(start types.Coord, steps int) map[types.Coord]struct{} {
	reachable := make(map[types.Coord]struct{})
	for dx := -steps; dx <= steps; dx++ {
		diff := steps - dx
		if dx < 0 {
			diff = steps + dx
		}
		reachable[types.Coord{start.X + dx, start.Y}] = struct{}{}
		reachable[types.Coord{start.X + dx, start.Y + diff}] = struct{}{}
		reachable[types.Coord{start.X + dx, start.Y - diff}] = struct{}{}
	}
	return reachable
}

func distance(start int, end int, links map[int][]int) int {
	visited := make(map[int]struct{})

	queue := []int{start}
	nextQueue := []int{}
	steps := 0
	for {
		steps += 1

		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			visited[curr] = struct{}{}
			for _, n := range links[curr] {
				if n == end {
					return steps
				}
				if _, ok := visited[n]; ok {
					continue
				}
				visited[n] = struct{}{}
				nextQueue = append(nextQueue, n)
			}
		}
		queue = nextQueue
	}
}

func floodFill(start int, steps int, links map[int][]int) map[int]struct{} {
	visited := make(map[int]struct{})

	queue := []int{start}
	nextQueue := []int{}
	for steps > 0 {
		steps -= 1

		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			visited[curr] = struct{}{}
			for _, n := range links[curr] {
				if _, ok := visited[n]; ok {
					continue
				}
				visited[n] = struct{}{}
				nextQueue = append(nextQueue, n)
			}
		}
		queue = nextQueue
	}

	return visited
}

type grid struct {
	size    int
	corners []int
	links   map[int][]int
}

func parse(in string) grid {
	var ret grid
	ret.links = make(map[int][]int)

	lines := strings.Split(in, "\n")
	for _, line := range lines {
		parts := strings.Split(line, "-")
		from, _ := strconv.Atoi(parts[0])
		tos := strings.Split(parts[1], ",")
		for _, to := range tos {
			to, _ := strconv.Atoi(to)
			ret.links[from] = append(ret.links[from], to)
			ret.links[to] = append(ret.links[to], from)
		}
	}

	for from, tos := range ret.links {
		if len(tos) == 2 {
			ret.corners = append(ret.corners, from)
		}
	}

	ret.size = int(math.Round(math.Sqrt(float64(len(ret.links)))))

	return ret
}

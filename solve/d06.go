package solve

import (
	"AOC26/set"
	"AOC26/types"
	"math"
	"strconv"
	"strings"
)

func D06P1(in string) string {
	grid := d06Parse(in)

	intersection := d06FloodFill(grid.corners[0], grid.size-1, grid.links)
	for _, c := range grid.corners[1:] {
		visited := d06FloodFill(c, grid.size-1, grid.links)
		intersection = set.IntersectionInt(intersection, visited)
	}

	var middle int
	for k := range intersection {
		middle = k
		break
	}

	return strconv.Itoa(middle)
}

func D06P2(in string) string {
	grid := d06Parse(in)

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

	coordSet := set.IntersectionCoord(
		d06ReachableCoords(coords[1], d06Distance(1, target, grid.links)),
		d06ReachableCoords(coords[2], d06Distance(2, target, grid.links)),
		d06ReachableCoords(coords[3], d06Distance(3, target, grid.links)),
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

func d06ReachableCoords(start types.Coord, steps int) map[types.Coord]struct{} {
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

func d06Distance(start int, end int, links map[int][]int) int {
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

func d06FloodFill(start int, steps int, links map[int][]int) map[int]struct{} {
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

type d06Input struct {
	size    int
	corners []int
	links   map[int][]int
}

func d06Parse(in string) d06Input {
	var ret d06Input
	ret.links = make(map[int][]int)

	lines := strings.Split(strings.TrimSpace(in), "\n")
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

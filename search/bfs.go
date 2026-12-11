package search

import "math"

type BFSLink struct {
	Cost float64
	Node BFSNode
}

type BFSNode interface {
	Neighbors() []BFSLink
	IsGoal() bool
}

func BFS(start BFSNode) float64 {
	cost := make(map[BFSNode]float64)

	q := []BFSNode{start}
	for len(q) > 0 {
		curr := q[0]
		q = q[1:]

		for _, n := range curr.Neighbors() {
			newCost := cost[curr] + n.Cost
			if curr.IsGoal() {
				return newCost
			}

			if _, ok := cost[n.Node]; !ok {
				q = append(q, n.Node)
				cost[n.Node] = newCost
			}
		}
	}

	return math.Inf(1)
}

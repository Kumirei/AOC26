package search

import (
	"container/heap"
)

type Link struct {
	Cost float64
	Node Node
}

type Node interface {
	Neighbors() []Link
	IsGoal() bool
	Heuristic() float64
	Hash() string
}

type item struct {
	hash string
	f    float64
}

type pq []item

func (q pq) Len() int           { return len(q) }
func (q pq) Less(i, j int) bool { return q[i].f < q[j].f }
func (q pq) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pq) Push(x any)        { *q = append(*q, x.(item)) }
func (q *pq) Pop() any {
	old := *q
	it := old[len(old)-1]
	*q = old[:len(old)-1]
	return it
}

// AStar assumes a consistent heuristic: a node is expanded at most once,
// the first time it is popped.
func AStar(start Node) []*Node {
	startHash := start.Hash()
	nodes := map[string]*Node{startHash: &start}
	cameFrom := map[string]*Node{}
	gScores := map[string]float64{startHash: 0}
	closed := map[string]bool{}
	q := &pq{{startHash, start.Heuristic()}}

	for q.Len() > 0 {
		currentHash := heap.Pop(q).(item).hash
		if closed[currentHash] {
			continue // stale duplicate, already expanded via a cheaper path
		}
		closed[currentHash] = true

		current := nodes[currentHash]
		if (*current).IsGoal() {
			return reconstructPath(cameFrom, current)
		}

		g := gScores[currentHash]
		for _, link := range (*current).Neighbors() {
			linkHash := link.Node.Hash()
			if closed[linkHash] {
				continue
			}
			tentative := g + link.Cost
			if old, ok := gScores[linkHash]; ok && tentative >= old {
				continue
			}
			n := link.Node
			nodes[linkHash] = &n
			cameFrom[linkHash] = current
			gScores[linkHash] = tentative
			heap.Push(q, item{linkHash, tentative + n.Heuristic()})
		}
	}

	return nil
}

func reconstructPath(cameFrom map[string]*Node, current *Node) []*Node {
	path := []*Node{}
	for current != nil {
		path = append(path, current)
		current = cameFrom[(*current).Hash()]
	}
	return path
}

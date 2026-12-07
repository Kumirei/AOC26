package setutil

import (
	"AOC26/types"
)

func IntersectionCoord(sets ...map[types.Coord]struct{}) map[types.Coord]struct{} {
	intersection := sets[0]
	for _, set := range sets[1:] {
		for coord := range intersection {
			if _, ok := set[coord]; !ok {
				delete(intersection, coord)
			}
		}
	}
	return intersection
}

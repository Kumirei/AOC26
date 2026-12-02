package d01

import (
	"AOC26/input"
	"AOC26/sliceutil"
	"slices"
)

func Part1(in string) int {
	list := input.IntList(in)
	freqs := sliceutil.FrequenciesInt(list)
	unique := sliceutil.Unique(list)
	slices.SortFunc(unique, func(a, b int) int {
		return freqs[b] - freqs[a]
	})

	top3 := unique[:3]
	return sliceutil.Product(top3)
}

func Part2(in string) int {
	list := input.IntList(in)
	freqs := sliceutil.FrequenciesInt(list)
	unique := sliceutil.Unique(list)
	slices.SortFunc(unique, func(a, b int) int {
		return freqs[a] - freqs[b]
	})

	top3 := unique[:3]
	return sliceutil.Product(top3)

}

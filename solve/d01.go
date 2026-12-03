package solve

import (
	"AOC26/input"
	"AOC26/sliceutil"
	"slices"
	"strconv"
)

func D01P1(in string) string {
	list := input.IntList(in)
	freqs := sliceutil.FrequenciesInt(list)
	unique := sliceutil.Unique(list)
	slices.SortFunc(unique, func(a, b int) int {
		return freqs[b] - freqs[a]
	})

	top3 := unique[:3]
	return strconv.Itoa(sliceutil.Product(top3))
}

func D01P2(in string) string {
	list := input.IntList(in)
	freqs := sliceutil.FrequenciesInt(list)
	unique := sliceutil.Unique(list)
	slices.SortFunc(unique, func(a, b int) int {
		return freqs[a] - freqs[b]
	})

	top3 := unique[:3]
	return strconv.Itoa(sliceutil.Product(top3))

}

package sliceutil

import (
	"maps"
	"slices"
)

func FrequenciesInt(s []int) map[int]int {
	m := make(map[int]int)
	for _, v := range s {
		m[v]++
	}
	return m
}

func Unique(s []int) []int {
	m := make(map[int]int)
	for _, v := range s {
		m[v] = 1
	}
	return slices.Collect(maps.Keys(m))
}

func Product(s []int) int {
	p := 1
	for _, v := range s {
		p *= v
	}
	return p
}

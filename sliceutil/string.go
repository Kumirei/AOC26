package sliceutil

func FrequenciesString(s []string) map[string]int {
	m := make(map[string]int)
	for _, v := range s {
		m[v]++
	}
	return m
}

func Clone2DString(src [][]string) [][]string {
	dst := make([][]string, len(src))
	for i, row := range src {
		dst[i] = make([]string, len(row))
		copy(dst[i], row)
	}
	return dst
}

package sliceutil

func FrequenciesString(s []string) map[string]int {
	m := make(map[string]int)
	for _, v := range s {
		m[v]++
	}
	return m
}

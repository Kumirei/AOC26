package setutil

func IntersectionInt(a, b map[int]struct{}) map[int]struct{} {
	result := make(map[int]struct{})
	for k := range a {
		if _, ok := b[k]; ok {
			result[k] = struct{}{}
		}
	}
	return result
}

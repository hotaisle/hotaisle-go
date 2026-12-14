package hotaisle

func mapSlice[T, U any](s []T, f func(T) U) []U {
	ret := make([]U, 0, len(s))
	for _, t := range s {
		ret = append(ret, f(t))
	}
	return ret
}

package eh

import "sort"

// sortSlice is sort.Slice for value slices, kept as a named helper so ordering
// call sites read as a contract rather than an incidental sort.
func sortSlice[T any](s []T, less func(a, b T) bool) {
	sort.Slice(s, func(i, j int) bool { return less(s[i], s[j]) })
}

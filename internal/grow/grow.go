package grow

// Extend returns a new slice with v appended.
func Extend(s []int, v int) []int {
	out := make([]int, len(s), len(s)+1)
	copy(out, s)
	return append(out, v)
}

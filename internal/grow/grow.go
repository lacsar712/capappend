package grow

// Extend returns s with v appended. The result is backed by a fresh array,
// so writes to it never mutate the caller's slice (no alias write-through).
func Extend(s []int, v int) []int {
	t := make([]int, len(s)+1)
	copy(t, s)
	t[len(s)] = v
	return t
}

package grow

// Extend returns s with v appended. Must not mutate the caller's visible prefix unexpectedly.
func Extend(s []int, v int) []int {
	return append(s, v)
}

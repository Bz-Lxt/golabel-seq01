// Package window provides bounded windows over ordered sequences.
package window

// Last returns the last n elements of values as an independent copy, so
// mutating the result does not affect the caller's slice. When n is negative
// or larger than len(values), all elements are returned.
func Last[T any](values []T, n int) []T {
	if n < 0 || n > len(values) {
		n = len(values)
	}
	out := make([]T, n)
	copy(out, values[len(values)-n:])
	return out
}

// First returns the first n elements of values as an independent copy, so
// mutating the result does not affect the caller's slice. When n is negative
// or larger than len(values), all elements are returned.
func First[T any](values []T, n int) []T {
	if n < 0 || n > len(values) {
		n = len(values)
	}
	out := make([]T, n)
	copy(out, values[:n])
	return out
}

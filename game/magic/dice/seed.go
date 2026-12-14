// Package dice implements the nine-bit rolls used by the 1.31 rules.
package dice

// Seed is a local stream for procedures that temporarily reseed the original
// random number generator, including the tactical map of a world square.
type Seed uint32

// IntN returns a zero-based roll. Each call folds nine successive feedback
// bits into an integer before taking the remainder, even for small bounds.
func (s *Seed) IntN(n int) int {
	x := uint32(*s)
	var r uint32
	for range 9 {
		bit := (x ^ (x >> 1) ^ (x >> 2) ^ (x >> 4) ^ (x >> 6) ^ (x >> 31)) & 1
		r = r<<1 | bit
		x = x>>1 | bit<<31
	}
	if x == 0 {
		x = 12478
	}
	*s = Seed(x)
	return face(int(r), n)
}

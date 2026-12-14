package dice

import "math/rand/v2"

const outcomes = 1 << 9

// IntN adapts a 1.31 Random(n) die to zero-based indexing. The generator
// emits nine bits, then takes the remainder. For example a 1-in-100 check
// actually succeeds on six of its 512 outcomes. Keep unrestricted random
// selection for variable-sized Go collections and UI variation.
func IntN(n int) int { return face(rand.IntN(outcomes), n) }

// PercentChance is the percentage of outcomes for which IntN(100)
// is less than threshold, including the extra low faces.
func PercentChance(threshold int) float64 {
	threshold = min(100, max(0, threshold))
	hits := outcomes/100*threshold + min(outcomes%100, threshold)
	return 100 * float64(hits) / outcomes
}

// Both free-running and locally seeded dice count the lowest face as zero.
func face(raw, n int) int { return raw % n }

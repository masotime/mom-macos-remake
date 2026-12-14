package dice

import "math/rand/v2"

// IntN adapts a 1.31 Random(n) die to zero-based indexing. The generator
// emits nine bits, then takes the remainder. For example a 1-in-100 check
// actually succeeds on six of its 512 outcomes. Keep unrestricted random
// selection for variable-sized Go collections and UI variation.
func IntN(n int) int { return rand.IntN(512) % n }

package dice

import "testing"

func TestClassicRemainder(t *testing.T) {
	for _, c := range []struct{ n, cutoff, below int }{
		{10, 2, 104},    // two low faces on a resistance check
		{10, 7, 359},    // 153 of 512 successful attacks with a 30% stat
		{100, 3, 18},    // base hero offer threshold
		{100, 6, 36},    // Famous
		{100, 25, 137},  // Wall Crusher from a distance
		{100, 50, 262},  // Adjacent wall
		{198, 116, 348}, // first 116 mercenary slots
		{250, 125, 262}, // equal dispel powers
		{512, 511, 511},
	} {
		count := 0
		for raw := range 512 {
			v := face(raw, c.n)
			if v < 0 || v >= c.n {
				t.Fatalf("d%d rolled %d", c.n, v)
			}
			if v < c.cutoff {
				count++
			}
		}
		if c.n == 100 && PercentChance(c.cutoff) != 100*float64(count)/512 {
			t.Errorf("wrong probability for %d", c.cutoff)
		}
		if count != c.below {
			t.Errorf("d%d below %d got %d, want %d", c.n, c.cutoff, count, c.below)
		}
	}
}

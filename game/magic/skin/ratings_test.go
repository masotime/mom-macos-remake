package skin

import "testing"

func TestMedals(t *testing.T) {
	for rank, want := range [][2]int{{0, 0}, {0, 1}, {0, 2}, {0, 3}, {1, 1}, {1, 2}, {1, 3}, {2, 1}, {2, 2}} {
		tier, count := medals(rank)
		if tier != want[0] || count != want[1] {
			t.Errorf("rank %d got %d medals of tier %d", rank, count, tier)
		}
	}
}

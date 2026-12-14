package ai

import "testing"

func TestWarWeights(t *testing.T) {
	for _, c := range []struct {
		value, dist   int
		war, priority bool
		want          int
	}{
		{1, 4, false, false, 250}, {10, 4, true, false, 475}, {20, 4, true, true, 1450}, {0, 1, true, false, 0}, {2, 0, false, false, 2000}, {200, 40, true, false, 10},
	} {
		if got := warWeight(c.value, c.dist, c.war, c.priority); got != c.want {
			t.Fatalf("%+v = %d", c, got)
		}
	}
}

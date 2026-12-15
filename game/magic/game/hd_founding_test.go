package game

import (
	"math"
	"testing"
)

func TestArrivalAndPlant(t *testing.T) {
	last := arrivalAt(crewAppears)
	var seen [16]bool
	for tick := crewAppears; tick < FoundingTicks+80; tick++ {
		p := arrivalAt(tick)
		seen[p.frame] = true
		if math.Abs(math.Hypot(p.tipX-p.poleX, p.tipY-p.base)-17) > .001 || tick == crewAppears && p.tipY < 110 {
			t.Fatalf("shaft intersects the roof or changes length at %d", tick)
		}
		if p.base > p.foot+1e-6 || math.Abs(p.x-last.x) > .9 || math.Abs(p.foot-last.foot) > 1.1 {
			t.Fatalf("floating or abrupt movement at %d: %+v", tick, p)
		}
		if tick >= standardLands && (p.poleX != arrivalAt(standardLands).poleX || math.Abs(p.base-134) > .001) {
			t.Fatal("standard slid after planting", tick, p)
		}
		last = p
	}
	for i, used := range seen {
		if !used {
			t.Fatal("missing pose", i)
		}
	}
}

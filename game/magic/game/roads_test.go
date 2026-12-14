package game

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestBothDirectionsOnRoadAndEscape(t *testing.T) {
	g, _ := navigationWorld()
	m := g.Model
	w := m.CurrentMap()
	p := m.Players[0]
	p.Cities = make(map[data.PlanePoint]*city.City)
	a := &city.City{X: 0, Y: 2, Plane: m.Plane, Population: 4000}
	b := &city.City{X: 0, Y: 0, Plane: m.Plane, Population: 7000}
	p.Cities[a.GetPlanePoint()] = a
	p.Cities[b.GetPlanePoint()] = b
	w.SetRoad(0, 1, false)
	if !slices.Contains(m.FindRoadConnectedCities(a), b) || !slices.Contains(m.FindRoadConnectedCities(b), a) {
		t.Fatal("trade must work both ways")
	}
	for _, y := range []int{0, 2, w.Height() - 1} {
		u := units.MakeOverworldUnitFromUnit(units.HighMenSpearmen, 0, y, m.Plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider())
		actual := m.FindEscapePosition(p, u)
		// A friendly city occupies (0,2) or (0,0). At the
		// north edge the displaced unit scans rows zero to two.
		count := 8
		if y == 0 { count-- }
		if y == w.Height()-1 {
			count = 5
		}
		if len(actual) != count || !slices.Contains(actual, image.Pt(w.Width()-1, y)) {
			t.Fatalf("y=%d, exits=%v", y, actual)
		}
		for _, pt := range actual {
			if pt.Y < 0 || pt.Y >= w.Height() {
				t.Fatalf("invalid exit %v", pt)
			}
		}
	}
}

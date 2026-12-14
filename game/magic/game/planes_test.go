package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestEarthGateArrivesAtOccupiedTown(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	g := Game{Model: m, Events: make(chan GameEvent, 10)}
	origin := p.FindCity(6, 4, data.PlaneArcanus)
	dest := city.MakeCity("Garden", 10, 7, data.RaceOrc, m.BuildingInfo, m.ArcanusMap, m, p)
	dest.Population = 9000
	p.AddCity(dest)
	for _, c := range p.GetCities() {
		c.AddEnchantment(data.CityEnchantmentEarthGate, p.GetBanner())
	}
	p.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 10, 7, data.PlaneArcanus, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	s := monsterStack(p, units.HighMenCavalry, units.OrcSpearmen)
	rider, guard := s.Units()[0], s.Units()[1]
	s.SetActive(guard, false)
	p.SelectedStack = s
	speed := rider.GetMovesLeft(true)
	g.orderMove(nil, p, image.Pt(10, 7), true)
	if rider.GetX() != 10 || rider.GetY() != 7 || guard.GetX() != 6 || guard.GetY() != 4 ||
		!rider.GetMovesLeft(true).Equals(speed.Subtract(fraction.FromInt(1))) || p.SelectedStack.Size() != 2 || len(dest.GetGarrison()) != 2 || len(origin.GetGarrison()) != 1 {
		t.Fatalf("gate coordinates %d,%d garrisons %d,%d", rider.GetX(), rider.GetY(), len(dest.GetGarrison()), len(origin.GetGarrison()))
	}
	if p.GetFog(data.PlaneArcanus).GetFog(10, 7) != data.FogTypeVisible {
		t.Error("no sight on arrival")
	}
}

func TestCityListFollowsFoundation(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	first := p.FindCity(6, 4, data.PlaneArcanus)
	second := p.AddCity(city.MakeCity("Garden", 1, 2, data.RaceOrc, m.BuildingInfo, m.ArcanusMap, m, p))
	for range 20 {
		if c := p.GetCities(); c[0] != first || c[1] != second {
			t.Fatal("city list lost foundation order")
		}
	}
	first.Founded, second.Founded = 0, 0
	if c := p.GetCities(); c[0] != second || c[1] != first {
		t.Fatal("legacy saves need a stable map order")
	}
}

func TestCrossPlanesPartialSelection(t *testing.T) {
	m, _, _ := raidWorld()
	g := Game{Model: m, Events: make(chan GameEvent, 10)}
	p := m.Players[0]
	s := monsterStack(p, units.OrcSpearmen, units.ShadowDemons)
	p.SelectedStack = s
	m.SwitchPlane()
	g.travelBetweenPlanes()
	if s.Plane() != data.PlaneArcanus || s.Size() != 2 {
		t.Fatal("one unit took a companion through its personal portal")
	}
	guard, demon := s.Units()[0], s.Units()[1]
	s.SetActive(guard, false)
	before := demon.GetMovesLeft(true)
	s.CurrentPath = pathfinding.Path{{7, 4}}
	p.GlobalEnchantments.Insert(data.EnchantmentPlanarSeal)
	g.travelBetweenPlanes()
	if p.SelectedStack != s || s.Size() != 2 || len(s.CurrentPath) != 1 || s.IsActive(guard) {
		t.Fatal("blocked shift altered selection")
	}
	p.GlobalEnchantments.Remove(data.EnchantmentPlanarSeal)
	g.travelBetweenPlanes()
	if demon.GetPlane() != data.PlaneMyrror || p.SelectedStack == s || p.SelectedStack.Size() != 1 || guard.GetPlane() != data.PlaneArcanus || !demon.GetMovesLeft(true).Equals(before) {
		t.Fatal("partial shift lost selection or movement")
	}
	p.GetCities()[0].AddEnchantment(data.CityEnchantmentAstralGate, p.GetBanner())
	s.SetActive(guard, true)
	p.SelectedStack = s
	g.travelBetweenPlanes()
	if p.SelectedStack.Size() != 2 || guard.GetPlane() != data.PlaneMyrror || len(p.SelectedStack.CurrentPath) > 0 {
		t.Fatal("gate failed to move and merge")
	}
}

func TestPlaneShiftDestination(t *testing.T) {
	for _, test := range []struct {
		unit   units.Unit
		water  bool
		guards int
		ok     bool
	}{
		{units.OrcSpearmen, true, 0, false},
		{units.MagicSpirit, true, 0, true},
		{units.Trireme, false, 0, false},
		{units.Trireme, true, 0, true},
		{units.OrcSpearmen, false, 9, false},
		{units.OrcSpearmen, false, 8, true},
	} {
		m, _, _ := raidWorld()
		if test.water {
			m.MyrrorMap.Map.Terrain[6][4] = 0
		}
		p := m.Players[0]
		g := Game{Model: m}
		for range test.guards {
			p.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 6, 4, data.PlaneMyrror, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
		}
		s := monsterStack(p, test.unit)
		err := g.PlaneShift(s, p)
		if (err == nil) != test.ok || (s.Plane() == data.PlaneMyrror) != test.ok || s.Size() > 9 {
			t.Errorf("%s water %v guards %d, error %v, got %v", test.unit.Name, test.water, test.guards, err, s.Plane())
		}
	}
}

package game

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestFailedPlaneShiftExploration(t *testing.T) {
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		for _, y := range []int{0, 7} {
			m, _, _ := raidWorld()
			p := m.GetHumanPlayer()
			g := Game{Model: m}
			p.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, 0, y, z))
			s := p.FindStack(0, y, z)
			s.CurrentPath = pathfinding.Path{{1, y}}
			dst := z.Opposite()
			world := m.GetMap(dst)
			world.Map.Terrain[0][y] = 0
			fog := p.GetFog(dst)
			for _, column := range fog {
				clear(column)
			}
			if err := g.checkPlaneShift(s, p); err == nil || p.IsExplored(0, y, dst) {
				t.Fatal("checking the other plane must not reveal it")
			}
			p.GlobalEnchantments.Insert(data.EnchantmentPlanarSeal)
			if err := g.PlaneShift(s, p); err == nil || p.IsExplored(0, y, dst) {
				t.Fatal("Planar Seal must prevent a glimpse")
			}
			p.GlobalEnchantments.Remove(data.EnchantmentPlanarSeal)
			if err := g.PlaneShift(s, p); err == nil || !strings.Contains(err.Error(), "water") {
				t.Fatalf("missing water warning on %v: %v", dst, err)
			}
			if s.Plane() != z || len(s.CurrentPath) != 1 || p.IsVisible(0, y, dst) {
				t.Fatal("failed crossing moved the army, cancelled an order or gave ongoing sight")
			}
			for x, column := range fog {
				for row, got := range column {
					want := data.FogTypeUnexplored
					if (x == 0 && y == row) || (y > 0 && (x <= 1 || x == len(fog)-1) && row >= y-1 && row <= y+1) {
						want = data.FogTypeExplored
					}
					if got != want {
						t.Fatalf("%v (%d,%d) landing at (0,%d): fog %v, want %v", dst, x, row, y, got, want)
					}
				}
			}
		}
	}
}

func TestFailedLandingRestoresMapOnCancel(t *testing.T) {
	m, _, _ := raidWorld()
	g := Game{Model: m}
	g.PushDrawer(func(*ebiten.Image) {})
	source := m.Plane
	g.showFailedLanding(func() error {
		if m.Plane != source.Opposite() {
			t.Error("did not show the far side")
		}
		return coroutine.CoroutineCancelled
	}, 6, 4, "Occupied")
	if m.Plane != source || len(g.Drawers) != 1 {
		t.Fatal("left player on destination map")
	}
}

func TestCampaignPlaneShiftFailure(t *testing.T) {
	campaignMarches(t, func(t *testing.T, m *GameModel, z data.Plane) {
		p := m.GetHumanPlayer()
		src, dst := m.GetMap(z), m.GetMap(z.Opposite())
		info := m.ComputeCityStackInfo()
		for x := 0; x < src.Width(); x++ {
			for y := 1; y < src.Height()-1; y++ {
				if src.IsWater(x, y) || !dst.IsWater(x, y) || src.HasOpenTower(x, y) ||
					src.GetEncounter(x, y) != nil || dst.GetEncounter(x, y) != nil ||
					info.FindStack(x, y, z) != nil || info.FindStack(x, y, z.Opposite()) != nil ||
					m.ContainsCity(x, y, z) || m.ContainsCity(x, y, z.Opposite()) {
					continue
				}
				p.AddUnit(units.MakeOverworldUnit(units.HighElfSpearmen, x, y, z))
				p.GetFog(z.Opposite())[x][y] = data.FogTypeUnexplored
				g := Game{Model: m}
				if err := g.PlaneShift(p.FindStack(x, y, z), p); err == nil || !strings.Contains(err.Error(), "water") {
					t.Fatalf("water landing on %v: %v", z.Opposite(), err)
				}
				reloaded := roundTripFieldwork(t, m).GetHumanPlayer()
				if reloaded.FindStack(x, y, z) == nil || reloaded.FindStack(x, y, z.Opposite()) != nil ||
					!reloaded.IsExplored(x, y, z.Opposite()) {
					t.Fatal("lost the party or failed landing after reload")
				}
				t.Logf("%v %dx%d preserved landing knowledge and troop position", z, src.Width(), src.Height())
				return
			}
		}
		t.Fatal("no free land over water")
	})
}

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

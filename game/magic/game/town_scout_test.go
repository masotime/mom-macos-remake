package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestOracleExploresForHumanOnly(t *testing.T) {
	g, h, r, _ := turnWorld()
	for _, p := range []*player.Player{r, h} {
		c := p.GetCities()[0]
		c.ProducingUnit, c.ProducingBuilding = units.UnitNone, building.BuildingOracle
		c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(building.BuildingOracle)].ConstructionCost = 10
		x := p.WrapX(c.X + 6)
		p.GetFog(c.Plane)[x][c.Y] = data.FogTypeUnexplored
		g.advanceCities(p)
		if !c.Buildings.Contains(building.BuildingOracle) || c.GetSightRange() != 4 {
			t.Fatal("Oracle missing or wrong sight after completion")
		}
		if p.IsExplored(x, c.Y, c.Plane) != p.IsHuman() {
			t.Errorf("human=%v got exploration=%v at distance six", p.IsHuman(), p.IsExplored(x, c.Y, c.Plane))
		}
	}
}

func TestRivalSightIsNotTownKnowledge(t *testing.T) {
	g, h, p, _ := conquestFixture()
	home := conquestTown(p, 0, true)
	p.DeclareWar(h)
	g.doCastSpell(p, spellbook.Spell{Name: "Nature's Eye"})
	if !home.HasEnchantment(data.CityEnchantmentNaturesEye) || home.GetSightRange() != 5 {
		t.Fatal("Nature's Eye missing")
	}
	if p.IsExplored(2, 1, home.Plane) {
		t.Error("Nature's Eye revealed terrain for a rival")
	}
	s := spellbook.Spell{Name: "Famine", Magic: data.DeathMagic}
	p.ExploreFogSquare(2, 1, 0, home.Plane)
	town := conquestTown(h, 2, false)
	if ai.EnemyTown(p, g.Model, s) != nil {
		t.Error("targeted a new town on old terrain knowledge")
	}
	g.doExploreFogForAwareness(p)
	if ai.EnemyTown(p, g.Model, s) != town {
		t.Error("Awareness missed the town")
	}
	p.GetFog(town.Plane)[town.X][town.Y] = data.FogTypeUnexplored
	if ai.EnemyTown(p, g.Model, s) != nil {
		t.Error("town report bypassed HD exploration rules")
	}
}

func TestTownReportsAcrossTheSeam(t *testing.T) {
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		g, h, p, _ := turnWorld()
		m := g.Model
		land := m.GetMap(z)
		add := func(x, y int, plane data.Plane) *city.City {
			c := city.MakeCity("Outpost", x, y, h.Wizard.Race, m.BuildingInfo, m.GetMap(plane), m, h)
			c.Plane = plane
			c.Population = 1000
			h.AddCity(c)
			return c
		}
		near := add(land.Width()-3, 7, z)
		far := add(land.Width()-4, 7, z)
		mirror := add(near.X, near.Y, z.Opposite())
		unit := units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 0, 4, z, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider())
		p.AddUnit(unit)
		party := p.FindStack(0, 4, z)
		m.scoutArrival(p, party)
		m.scoutArrival(p, party)
		if !near.KnownTo(p.GetBanner()) || len(near.KnownBy) != 1 || far.KnownTo(p.GetBanner()) || mirror.KnownTo(p.GetBanner()) {
			t.Fatalf("wrong reports on %v, near=%v far=%v other plane=%v", z, near.KnownBy, far.KnownBy, mirror.KnownBy)
		}
		if !p.IsExplored(near.X, near.Y, z) || p.IsExplored(far.X, far.Y, z) || p.IsExplored(mirror.X, mirror.Y, mirror.Plane) {
			t.Fatal("a report should mark the town square only")
		}
		if p.IsVisible(near.X, near.Y, z) || p.IsAwareOf(h) {
			t.Fatal("a scouting report granted live sight or an audience")
		}
		p.DeclareWar(h)
		s := spellbook.Spell{Name: "Famine", Magic: data.DeathMagic}
		if ai.EnemyTown(p, m, s) != near {
			t.Fatal("town report did not allow targeting")
		}
		p.ExploreFogSquare(far.X, far.Y, 0, z)
		m = roundTripFieldwork(t, m)
		owner, rival := m.Players[0], m.Players[1]
		if got := ai.EnemyTown(rival, m, s); got == nil || got != owner.FindCity(near.X, near.Y, z) || owner.FindCity(far.X, far.Y, z).KnownTo(p.GetBanner()) {
			t.Fatal("lost a report or created one on reload")
		}
		if !rival.IsExplored(far.X, far.Y, z) {
			t.Fatal("missing terrain memory")
		}
		g.Model = m
		s.CastCost = 100
		g.doCastSpell(rival, s)
		if !owner.FindCity(near.X, near.Y, z).HasEnchantment(data.CityEnchantmentFamine) || ai.EnemyTown(rival, m, s) != nil {
			t.Fatal("reloaded curse missed the reported town or selected an unreported town")
		}
	}
}

func TestLegacyTownReports(t *testing.T) {
	g, h, r, _ := turnWorld()
	town := h.GetCities()[0]
	r.ExploreFogSquare(town.X, town.Y, 0, town.Plane)
	snapshot := SerializeModel(g.Model, "old", nil)
	snapshot.Players[0].Cities[0].KnownBy = nil
	m := MakeModelFromSerialized(&snapshot, nil, nil, g.Model.allSpells, g.Model.ArtifactPool, g.Model.BuildingInfo, g.Model.ArcanusMap.Data)
	if !m.Players[0].GetCities()[0].KnownTo(r.GetBanner()) {
		t.Fatal("older native save forgot an explored town")
	}
	m = roundTripFieldwork(t, m)
	if !m.Players[0].GetCities()[0].KnownTo(r.GetBanner()) {
		t.Fatal("lost the original sighting on second load")
	}
}

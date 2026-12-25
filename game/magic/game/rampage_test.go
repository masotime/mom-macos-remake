package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func monsterStack(n *player.Player, troops ...units.Unit) *player.UnitStack {
	for _, u := range troops {
		n.AddUnit(units.MakeOverworldUnitFromUnit(u, 6, 4, data.PlaneArcanus, n.GetBanner(), n.MakeExperienceInfo(), n.MakeUnitEnchantmentProvider()))
	}
	return n.FindStack(6, 4, data.PlaneArcanus)
}

func TestUnguardedCapitalCannotTurnIntoRuins(t *testing.T) {
	m, n, _ := raidWorld()
	g := Game{Model: m, WatchMode: true}
	p := m.Players[0]
	c := p.GetCities()[0]
	c.AddBuilding(building.BuildingFortress)
	p.Gold, p.Fame = 73, 7
	s := monsterStack(n, units.HellHounds)
	g.defeatCity(nil, n, s, p, c)
	if len(n.Stacks) != 0 || !p.OwnsCity(c) || !c.HasFortress() || p.Gold != 0 || p.Fame != 4 || p.Defeated || p.Banished || c.Population != 9000 || m.ArcanusMap.GetEncounter(6, 4) != nil {
		t.Fatalf("not a simple pillage: stacks %v, gold %v, fame %v", len(n.Stacks), p.Gold, p.Fame)
	}
	s = monsterStack(n, units.OrcSpearmen)
	g.defeatCity(nil, n, s, p, c)
	if !n.OwnsCity(c) || len(n.Stacks) != 1 || !p.Defeated {
		t.Fatal("normal raiders should occupy the last city and end the game")
	}
}

func TestMonsterRuinsAndRecoveredGold(t *testing.T) {
	m, n, _ := raidWorld()
	p := m.Players[0]
	c := p.GetCities()[0]
	p.Gold = 71
	for _, slot := range []int{1, 3} {
		m.MyrrorMap.ExtraMap[image.Pt(slot, 2)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Slot: slot}}
	}
	g := Game{Model: m, WatchMode: true}
	s := monsterStack(n, units.GreatDrake, units.HellHounds, units.Hydra, units.Sprites, units.Hydra, units.SkyDrake)
	s.Units()[5].AdjustHealth(-1000)
	if m.monsterVictory(s, p, c, false, func(int) int { return 0 }) != cityPillaged || m.ArcanusMap.GetEncounter(6, 4) != nil {
		t.Fatal("bad pillage")
	}
	result := m.monsterVictory(s, p, c, false, func(int) int { return 1 })
	if result != cityRuins {
		t.Fatal("no ruins")
	}
	g.takeCity(n, p, c, result)
	removeRampage(n, s)
	e := m.ArcanusMap.GetEncounter(6, 4)
	if e == nil || e.Slot != 2 || e.Type != maplib.EncounterTypeRuins || e.ExploredBy == nil || len(e.Units) != 3 || !e.Units[0].Equals(units.GreatDrake) || !e.Units[1].Equals(units.Hydra) || !e.Units[2].Equals(units.Hydra) || e.Treasure.Gold != 71 || e.Treasure.Picks != 0 || e.Treasure.Mana != 0 || p.Gold != 0 || !p.Defeated || len(n.Stacks) != 0 {
		t.Fatal("incorrect guards, destruction or treasure")
	}
}

func TestMonstersTakeOutpost(t *testing.T) {
	for _, defended := range []bool{false, true} {
		m, n, _ := raidWorld()
		p := m.GetHumanPlayer()
		c := p.GetCities()[0]
		c.Outpost, c.Population = true, 300
		home := conquestTown(p, 1, true)
		stack := monsterStack(n, units.Hydra)
		rolls := 0
		result := m.monsterVictory(stack, p, c, defended, func(int) int { rolls++; return 1 })
		if result != cityRuins {
			t.Fatalf("defended %v: monsters should destroy the outpost and leave", defended)
		}
		g := Game{Model: m, WatchMode: true}
		g.takeCity(n, p, c, result)
		removeRampage(n, stack)
		if p.OwnsCity(c) || !p.OwnsCity(home) || p.Defeated || len(n.Stacks) != 0 {
			t.Fatal("monster victory affected the wrong settlement or left a wandering stack")
		}
		ruins := m.ArcanusMap.GetEncounter(6, 4)
		if defended && (rolls != 0 || ruins != nil) {
			t.Fatal("defended outpost rolled for a lair after combat")
		}
		if !defended && (rolls != 1 || ruins == nil || ruins.Type != maplib.EncounterTypeRuins) {
			t.Fatal("unguarded outpost lost its chance to turn into ruins")
		}
	}
}

func TestFullLairListInsteadPillages(t *testing.T) {
	m, n, _ := raidWorld()
	p := m.Players[0]
	c := p.GetCities()[0]
	s := monsterStack(n, units.Hydra)
	for i := range 102 {
		pt := image.Pt(i%14, i/14)
		m.MyrrorMap.ExtraMap[pt] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Type: maplib.EncounterTypeRuins}}
	}
	if m.monsterVictory(s, p, c, false, func(int) int { return 1 }) != cityPillaged {
		t.Fatal("overflowed lair limit")
	}
}

func TestCollateralThresholds(t *testing.T) {
	for _, tc := range []struct {
		result                    cityResult
		neutral                   bool
		damage, people, buildings int
	}{
		{cityPillaged, true, 5, 50, 55}, {cityCaptured, true, 5, 10, 55}, {cityCaptured, false, 5, 20, 15}, {cityHeld, false, 5, 10, 5}, {cityHeld, false, 80, 50, 75},
	} {
		for _, delta := range []int{-1, 0} {
			m, _, _ := raidWorld()
			c := m.Players[0].GetCities()[0]
			c.AddBuilding(building.BuildingFortress)
			c.AddBuilding(building.BuildingGranary)
			calls := 0
			lost, b := damageTown(c, tc.result, tc.neutral, tc.damage, func(n int) int {
				calls++
				if calls <= 8 {
					return tc.people + delta
				}
				return tc.buildings + delta
			})
			if calls != 9 || !c.HasFortress() || (delta == -1 && (lost != 8 || c.Population != 1000 || len(b) != 1)) || (delta == 0 && (lost != 0 || c.Population != 9000 || len(b) != 0)) {
				t.Errorf("%+v delta %d: losses %d, %v, calls %d", tc, delta, lost, b, calls)
			}
		}
	}
}

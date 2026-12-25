package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"image"
	"slices"
	"testing"
)

func TestPreviewHireBeforeFullGarrison(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	p.Gold = 500
	at := p.GetCities()[0].GetPlanePoint()
	for range 7 {
		armyMember(p, units.GreatDrake, 6)
	}
	guard := armyMember(p, units.HighMenSpearmen, 6)
	offer := func() *units.OverworldUnit {
		u := units.MakeOverworldUnitFromUnit(units.BarbarianShaman, 6, 4, at.Plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider())
		u.AddExperience(120)
		return u
	}
	first := offer()
	h := previewHire(p, at, first, 3, 450)
	if h.location != "Town" || h.present != 8 || h.gold-h.cost != 50 ||
		!slices.Equal(h.displaced, []string{units.DisplayName(guard), units.DisplayName(first)}) {
		t.Fatalf("wrong terms: %+v", h)
	}
	if len(p.GetUnits(6, 4, at.Plane)) != 8 || p.Gold != 500 || first.RecruitmentOrder() != 0 || guard.GetY() != 4 {
		t.Fatal("preview changed the army or treasury")
	}
	g := &Game{Model: m}
	second, third := offer(), offer()
	for _, u := range []*units.OverworldUnit{first, second, third} {
		p.AddUnit(u)
		g.ResolveStackAt(6, 4, at.Plane)
	}
	if guard.GetY() != 3 || third.GetY() != 3 || first.GetY() != 4 || second.GetY() != 4 {
		t.Fatal("actual departures disagree with preview, including latest recruit on a tie")
	}
}

func TestWeakestGuardEviction(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	g := &Game{Model: m}
	veteran := armyMember(p, units.HighMenSpearmen, 6)
	veteran.AddExperience(60)
	enchanted := armyMember(p, units.HighMenSpearmen, 6)
	enchanted.AddEnchantment(data.UnitEnchantmentFlight)
	for range 6 {
		armyMember(p, units.HighMenSpearmen, 6)
	}
	first := p.Stacks[0]
	first.CurrentPath = pathfinding.Path{{7, 4}}
	last := armyMember(p, units.HighMenSpearmen, 6)
	armyMember(p, units.GreatDrake, 6)
	if first.Size() != 8 || len(p.Stacks) != 2 {
		t.Fatal("setup")
	}
	if garrisonValue(p, last) >= garrisonValue(p, veteran) || garrisonValue(p, last) >= garrisonValue(p, enchanted) {
		t.Fatal("training or enchantment cost omitted")
	}
	m.ArcanusMap.Map.Terrain[5][3] = 0
	m.ArcanusMap.SetPlaneTower(6, 3)
	g.ResolveStackAt(6, 4, data.PlaneArcanus)
	if len(p.GetUnits(6, 4, data.PlaneArcanus)) != 9 || last.GetX() != 7 || last.GetY() != 3 || len(first.CurrentPath) != 1 || !first.ContainsUnit(veteran) || !first.ContainsUnit(enchanted) {
		t.Fatal("expected last tied recruit to move northeast")
	}
}
func TestEvictionNoExitOrNeutral(t *testing.T) {
	m, n, _ := raidWorld()
	g := &Game{Model: m, Events: make(chan GameEvent, 2)}
	for _, p := range m.Players {
		x := p.GetCities()[0].X
		for range 9 {
			armyMember(p, units.GreatDrake, x)
		}
		if p != n {
			for dx := -1; dx <= 1; dx++ {
				for dy := -1; dy <= 1; dy++ {
					if dx != 0 || dy != 0 {
						m.ArcanusMap.Map.Terrain[x+dx][4+dy] = 0
					}
				}
			}
		}
		guard := armyMember(p, units.HighMenSpearmen, x)
		g.ResolveStackAt(x, 4, data.PlaneArcanus)
		if p.FindStackByUnit(guard) != nil || len(p.GetUnits(x, 4, data.PlaneArcanus)) != 9 {
			t.Fatal("no valid exit")
		}
	}
	if len(g.Events) != 1 {
		t.Fatal("loss message should only go to human")
	}
}
func TestCircleArrivalAndSelection(t *testing.T) {
	m, _, _ := raidWorld()
	g := &Game{Model: m}
	p := m.Players[0]
	p.GetCities()[0].AddBuilding(building.BuildingSummoningCircle)
	p.AddEnchantment(data.EnchantmentPlanarSeal)
	for range 9 {
		armyMember(p, units.HighMenSpearmen, 6)
	}
	s := p.Stacks[0]
	s.CurrentPath = pathfinding.Path{{7, 4}}
	u := armyMember(p, units.GreatDrake, 2)
	u.SetPlane(data.PlaneMyrror)
	p.SelectedStack = p.FindStackByUnit(u)
	g.RelocateUnit(p, u)
	if p.SelectedStack != p.FindStackByUnit(u) || p.SelectedStack == nil || p.SelectedStack == s || u.GetPlane() != data.PlaneArcanus || u.GetX() != 6 || s.Size() != 8 || len(s.CurrentPath) != 1 {
		t.Fatal("lost selection, merged route, or missed crowding on cross-plane recall")
	}
	if exits := m.FindEscapePosition(p, u); exits[0] != image.Pt(5, 3) {
		t.Fatal(exits)
	}
}

func TestRecallAtCircle(t *testing.T) {
	m, _, _ := raidWorld()
	m.Events = make(chan GameEvent, 8)
	g := &Game{Model: m, Events: m.Events}
	p := m.Players[0]
	c := p.GetCities()[0]
	s := spellbook.Spell{Name: "Word of Recall", Magic: data.SorceryMagic}
	g.doCastSpell(p, s)
	if len(g.Events) != 1 {
		t.Fatal("recall with no destination should explain why")
	}
	if _, ok := (<-g.Events).(*GameEventNotice); !ok {
		t.Fatal("no circle but targeting began")
	}

	c.AddBuilding(building.BuildingSummoningCircle)
	u := armyMember(p, units.HighMenSpearmen, c.X)
	u.SetBusy(units.BusyStatusPatrol)
	guard := p.FindStackByUnit(u)
	p.SelectedStack = guard
	moves := u.GetMovesLeft(true)
	p.AddEnchantment(data.EnchantmentPlanarSeal)
	g.doCastSpell(p, s)
	if len(g.Events) != 1 {
		t.Fatal("no target prompt")
	}
	if target, ok := (<-g.Events).(*GameEventSelectLocationForSpell); !ok || target.LocationType != LocationTypeFriendlyUnit {
		t.Fatal("expected a friendly unit target")
	}
	g.RelocateUnit(p, u)
	if len(g.Events) != 0 || p.SelectedStack != guard || p.FindStackByUnit(u) != guard || u.GetBusy() != units.BusyStatusPatrol || u.GetMovesLeft(true) != moves {
		t.Fatal("same-square recall changed a guard's orders")
	}
}

func TestRecallGuardOrders(t *testing.T) {
	for _, guards := range []int{2, 9} {
		m, _, _ := raidWorld()
		g := &Game{Model: m}
		p := m.Players[0]
		c := p.GetCities()[0]
		c.AddBuilding(building.BuildingSummoningCircle)
		escort := armyMember(p, units.GreatDrake, c.X)
		reserve := armyMember(p, units.GreatDrake, c.X)
		s := p.FindStackByUnit(escort)
		s.SetActive(reserve, false)
		for i := 2; i < guards; i++ {
			armyMember(p, units.GreatDrake, c.X)
		}
		u := armyMember(p, units.HighMenSpearmen, 2)
		u.SetPlane(data.PlaneMyrror)
		u.SetBusy(units.BusyStatusPatrol)
		p.FindStackByUnit(u).SetActive(u, false)
		moves := u.GetMovesLeft(true)
		g.RelocateUnit(p, u)
		dest := p.FindStackByUnit(u)
		if dest == nil || (dest == s) != (guards < 9) || u.GetPlane() != c.Plane {
			t.Fatalf("%d guards: wrong destination", guards)
		}
		if u.GetBusy() != units.BusyStatusPatrol || dest.IsActive(u) || u.GetMovesLeft(true) != moves {
			t.Errorf("%d guards: recalled patrol lost orders or movement", guards)
		}
		if !s.IsActive(escort) || s.IsActive(reserve) {
			t.Errorf("%d guards: changed selection of other units", guards)
		}
	}
}

package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRivalRetirementBeforeOrders(t *testing.T) {
	g, h, p, n := turnWorld()
	add := func(owner *player.Player, raw units.Unit, x, y int, z data.Plane) units.StackUnit {
		return owner.AddUnit(units.MakeOverworldUnitFromUnit(raw, x, y, z, owner.GetBanner(), owner.MakeExperienceInfo(), owner.MakeUnitEnchantmentProvider()))
	}
	c := p.GetCities()[0]
	first := add(p, units.OrcSpearmen, c.X, c.Y, c.Plane)
	second := add(p, units.OrcSpearmen, c.X, c.Y, c.Plane)
	field := add(p, units.OrcSpearmen, c.X, c.Y, data.PlaneMyrror)
	other := add(p, units.OrcSwordsmen, 6, 2, c.Plane)
	add(p, units.SkyDrake, 6, 2, c.Plane)
	for _, owner := range []*player.Player{h, n} {
		add(owner, units.OrcSpearmen, 1, 1, c.Plane)
		add(owner, units.SkyDrake, 1, 1, c.Plane)
	}
	human, neutral := h.UnitCount(), n.UnitCount()
	g.Model.TurnNumber = 99
	g.prepareRivals(nil)
	if p.UnitCount() != 5 {
		t.Fatal("early removals", p.UnitCount())
	}
	g.Model.TurnNumber++
	g.prepareRivals(nil)
	if h.UnitCount() != human || n.UnitCount() != neutral {
		t.Fatal("retired another owner's troops")
	}
	if p.FindStackByUnit(first) != nil || p.FindStackByUnit(second) == nil || p.FindStackByUnit(field) != nil || p.FindStackByUnit(other) != nil {
		t.Fatal("expected first garrison member and both low-cost field troops to leave", p.UnitCount())
	}
	g.Model.TurnNumber++
	below := add(p, units.Catapult, 6, 2, c.Plane)
	add(p, units.OrcEngineers, 6, 2, c.Plane)
	add(p, units.OrcSettlers, 6, 2, c.Plane)
	add(p, units.MagicSpirit, 6, 2, c.Plane)
	add(p, units.Trireme, 6, 2, c.Plane)
	g.prepareRivals(nil)
	if p.FindStackByUnit(second) == nil || p.FindStackByUnit(below) != nil || p.UnitCount() != 6 {
		t.Fatal("between reviews only field troops below the previous threshold may leave", p.UnitCount())
	}
}

func TestRivalRetirementOnLoadAndInAggressiveMode(t *testing.T) {
	g, _, p, _ := turnWorld()
	armyMember(p, units.SkyDrake, 6)
	g.Model.TurnNumber = 100
	g.Model.retireObsoleteUnits()
	armyMember(p, units.OrcSpearmen, 6)
	g.Model.TurnNumber++
	restored := roundTripFieldwork(t, g.Model)
	g.Model.retireObsoleteUnits()
	restored.retireObsoleteUnits()
	if p.UnitCount() != 1 || restored.Players[1].UnitCount() != 2 {
		t.Fatal("a reload should clear the average until the next review")
	}
	restored.IsAggressiveAI = func() bool { return true }
	restored.TurnNumber = 125
	restored.retireObsoleteUnits()
	if restored.Players[1].UnitCount() != 2 {
		t.Fatal("aggressive AI should keep its own plans")
	}
	restored.IsAggressiveAI = nil
	restored.retireObsoleteUnits()
	if restored.Players[1].UnitCount() != 1 {
		t.Fatal("missing first review after reload")
	}
}

func TestRivalGarrisonRetirementByBaseCost(t *testing.T) {
	_, _, p, _ := turnWorld()
	c := p.GetCities()[0]
	garrison := armyMember(p, units.HeroBrax, c.X)
	armyMember(p, units.HeroBShan, 6)
	armyMember(p, units.SkyDrake, 6)
	armyMember(p, units.OrcEngineers, 6)
	avg, gone := obsoleteUnits(p, true, 0)
	if avg != 400 || len(gone) != 1 || gone[0] != garrison {
		t.Fatal("heroes count toward the average and are protected only in the field", avg, len(gone))
	}
	if _, gone := obsoleteUnits(p, false, 1000); len(gone) != 0 {
		t.Fatal("field hero or specialist retired")
	}
	border := armyMember(p, units.Catapult, 6)
	if _, gone := obsoleteUnits(p, false, 201); len(gone) != 0 {
		t.Fatal("fractional threshold rounded up")
	}
	if _, gone := obsoleteUnits(p, false, 202); len(gone) != 1 || gone[0] != border {
		t.Fatal("field cost strictly below cutoff was spared")
	}
}

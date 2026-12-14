package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestSharedCarrierAndDispels(t *testing.T) {
	g, p, q, _ := turnWorld()
	m := g.Model
	m.ArcanusMap.Map.Terrain[2][4] = 0
	vessel := armyMember(p, units.Trireme, 2)
	rider := armyMember(p, units.OrcSpearmen, 2)
	rider.AddEnchantment(data.UnitEnchantmentFlight)
	p.SplitStack(p.FindStackByUnit(rider), []units.StackUnit{rider})
	if len(p.FindAllStacks(2, 4, data.PlaneArcanus)) != 2 {
		t.Fatal("need two groups")
	}
	m.allSpells.AddSpell(spellbook.Spell{Name: "Flight", CastCost: 80, Magic: data.SorceryMagic})
	remove := func() {
		if m.disenchant(q, spellbook.Spell{Name: "Disenchant Area", OverrideCost: 100}, 2, 4, data.PlaneArcanus, firstEvent) != 1 || rider.HasEnchantment(data.UnitEnchantmentFlight) {
			t.Fatal("flight not removed")
		}
	}
	remove()
	if messages := g.lostTransport(p); len(messages) != 0 || p.FindStackByUnit(rider) == nil {
		t.Fatal("ignored carrier", messages)
	}
	if n := g.passengerSafety(vessel, nil).Risk(data.UnitEnchantmentNone); n != 1 {
		t.Fatal("dismissing vessel", n)
	}
	rider.AddEnchantment(data.UnitEnchantmentFlight)
	if n := g.passengerSafety(vessel, nil).Risk(data.UnitEnchantmentNone); n != 0 {
		t.Fatal("flying", n)
	}
	p.RemoveUnit(vessel)
	remove()
	if rider.GetHealth() != 0 || p.UnitCount() != 0 {
		t.Fatal("left a land walker at sea")
	}
}

func TestCancellationAtSea(t *testing.T) {
	g, p, _, _ := turnWorld()
	g.Model.ArcanusMap.Map.Terrain[2][4] = 0
	a := armyMember(p, units.OrcSpearmen, 2)
	h := p.HeroPool[hero.HeroBrax]
	p.AddHero(h, 2, 4, data.PlaneArcanus)
	h.SetStatus(hero.StatusEmployed)
	h.AddEnchantment(data.UnitEnchantmentWindWalking)
	h.AddEnchantment(data.UnitEnchantmentBless)
	refreshed := 0
	check := g.passengerSafety(h, func() { refreshed++ })
	if check.Risk(data.UnitEnchantmentWindWalking) != 2 || check.Risk(data.UnitEnchantmentBless) != 0 || check.Risk(data.UnitEnchantmentNone) != 1 {
		t.Fatal("wrong loss forecast")
	}
	if !h.HasEnchantment(data.UnitEnchantmentWindWalking) || !h.HasEnchantment(data.UnitEnchantmentBless) || h.GetHealth() <= 0 || refreshed != 0 || len(g.lostTransport(p)) > 0 {
		t.Fatal("preview changed army")
	}
	h.RemoveEnchantment(data.UnitEnchantmentWindWalking)
	if !check.Resolve() || p.FindStackByUnit(a) != nil || h.Status != hero.StatusAvailable || p.UnitCount() != 0 || refreshed != 1 {
		t.Fatal("lost passengers", h.Status, p.UnitCount(), refreshed)
	}
}

func TestDismissalAndUpkeepSeparateHeroFates(t *testing.T) {
	g, p, _, _ := turnWorld()
	h := p.HeroPool[hero.HeroBrax]
	p.AddHero(h, 2, 4, data.PlaneArcanus)
	h.AddExperience(995)
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword}
	h.AddEnchantment(data.UnitEnchantmentFlight)
	p.DismissUnit(h)
	if h.Status != hero.StatusAvailable || h.Equipment[0] != nil || h.HasEnchantment(data.UnitEnchantmentFlight) || h.GetExperience() != units.ExperienceGrandLord.ExperienceRequired(false, false) {
		t.Fatal("dismissal", h.Status, h.GetExperience())
	}
	p.AddHero(h, 2, 4, data.PlaneArcanus)
	g.Model.ArcanusMap.Map.Terrain[2][4] = 0
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword}
	if len(g.lostTransport(p)) != 1 || h.Status != hero.StatusDead || h.Equipment[0] != nil || len(g.Events) != 1 {
		t.Fatal("upkeep casualty")
	}
}

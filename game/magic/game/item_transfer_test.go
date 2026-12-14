package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestTrophyAndVaultTransfer(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	p.Mana = 19
	h := hero.MakeHeroSimple(hero.HeroBrax)
	p.AddHero(h, 6, 3, data.PlaneArcanus)
	site := h.GetPlanePoint()
	sword := &artifact.Artifact{Type: artifact.ArtifactTypeSword}
	c := pickup(p, sword, &site)
	if !c.equip(m, p, h, 0) || p.Mana != 19 || c.Item != nil || h.Equipment[0] != sword {
		t.Fatal("charged for field loot")
	}
	if !c.equip(m, p, h, 0) || c.Item != sword {
		t.Fatal("pickup")
	}
	c.store(p, 0)
	c.store(p, 0)
	if c.transferCost(h) != 20 || c.equip(m, p, h, 0) || c.Item != sword || p.Mana != 19 || h.Equipment[0] != nil {
		t.Fatal("item from same column as fortress still costs 20")
	}
	p.Mana++
	if c.equip(m, p, h, 1) || p.Mana != 20 || !c.equip(m, p, h, 0) || p.Mana != 0 {
		t.Fatal("slot type or exact balance")
	}
	events := m.distributeEquipment(p, h)
	if len(events) != 1 || events[0].Award == nil || *events[0].Award != site {
		t.Fatal("lost site of hero's death")
	}
	h.SetPlane(data.PlaneMyrror)
	if pickup(p, sword, &site).transferCost(h) != 20 {
		t.Fatal("same coordinates on different planes")
	}
}
func TestWaterGearSwap(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	h := hero.MakeHeroSimple(hero.HeroBrax)
	p.AddHero(h, 4, 4, data.PlaneArcanus)
	charm := func(a data.ItemAbility) *artifact.Artifact {
		return &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Powers: []artifact.Power{{Type: artifact.PowerTypeAbility1, Ability: a}}}
	}
	flight := charm(data.ItemAbilityFlight)
	h.Equipment[2] = flight
	if !m.safeToSwap(p, h, 2, nil) {
		t.Fatal("land")
	}
	m.ArcanusMap.Map.Terrain[4][4] = 0
	c := pickup(p, nil, nil)
	if c.equip(m, p, h, 2) || c.Item != nil || !h.IsFlying() || h.Equipment[2] != flight {
		t.Fatal("detached last source of flight")
	}
	walk := charm(data.ItemAbilityWaterWalking)
	site := h.GetPlanePoint()
	c = pickup(p, walk, &site)
	if !c.equip(m, p, h, 2) || h.IsFlying() || !h.IsSwimmer() || c.Item != flight {
		t.Fatal("safe replacement")
	}
	armyMember(p, units.Trireme, 4)
	if !m.safeToSwap(p, h, 2, nil) {
		t.Fatal("waiting transport")
	}
}

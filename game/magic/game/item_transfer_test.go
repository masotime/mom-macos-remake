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
	event := recoverHeroItems(t, m, h)
	if event.Award == nil || *event.Award != site {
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

func TestLootCursorPreservesDisplacedGearAndAwardSite(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	p.AddHero(h, 6, 3, data.PlaneArcanus)
	p.Mana = 0
	site := h.GetPlanePoint()
	sword := func() *artifact.Artifact { return &artifact.Artifact{Type: artifact.ArtifactTypeSword} }
	first, second, third, old := sword(), sword(), sword(), sword()
	p.VaultEquipment = [4]*artifact.Artifact{old, sword(), sword(), sword()}
	c := pickup(p, first, &site, second, third)
	c.store(p, 0)
	if p.VaultEquipment[0] != first || c.Item != old || len(c.waiting) != 2 || c.equip(m, p, h, 0) {
		t.Fatal("a swap or unaffordable transfer skipped an item")
	}
	c.Item = nil // confirm Dissolve with a full vault
	c.advance()
	if c.Item != second || c.transferCost(h) != 0 || !c.equip(m, p, h, 0) || h.Equipment[0] != second || c.Item != third {
		t.Fatal("field prize did not advance after dissolve and equip")
	}
	if !c.equip(m, p, h, 0) || h.Equipment[0] != third || c.Item != second {
		t.Fatal("displaced hero equipment was lost")
	}
	p.VaultEquipment[1] = nil
	c.store(p, 1)
	if p.VaultEquipment[1] != second || c.Item != nil || len(c.waiting) != 0 {
		t.Fatal("queue did not drain")
	}
}

func recoverHeroItems(t *testing.T, m *GameModel, h *hero.Hero) *GameEventVault {
	t.Helper()
	m.Events = make(chan GameEvent, 3)
	var gear spellRecovery
	gear.collect(h)
	gear.returnItems(m, m.GetHumanPlayer())
	if len(m.Events) != 1 {
		t.Fatalf("expected one vault visit, got %d", len(m.Events))
	}
	return (<-m.Events).(*GameEventVault)
}

func TestGearAtOneSiteSharesOneVaultVisit(t *testing.T) {
	m, _, _ := raidWorld()
	h := hero.MakeHeroSimple(hero.HeroBrax)
	a, b := &artifact.Artifact{Name: "One"}, &artifact.Artifact{Name: "Two"}
	h.Equipment[0], h.Equipment[2] = a, b
	visit := recoverHeroItems(t, m, h)
	if visit.CreatedArtifact != a || len(visit.Additional) != 1 || visit.Additional[0] != b || h.Equipment[0] != nil || h.Equipment[2] != nil {
		t.Fatal("hero's items should transfer together in order")
	}
}

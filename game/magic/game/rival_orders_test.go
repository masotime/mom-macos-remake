package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRivalUtilityTargets(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	p.AIBehavior = ai.MakeEnemy2AI()
	g := &Game{Model: m, Events: make(chan GameEvent, 12)}
	w := m.ArcanusMap
	p.ExploreFogSquare(0, 4, 3, data.PlaneArcanus)
	w.Map.Terrain[13][4] = 0
	g.doCastSpell(p, spellbook.Spell{Name: "Floating Island"})
	if party := p.FindStack(13, 4, data.PlaneArcanus); party == nil || !party.Units()[0].IsTransport() {
		t.Fatal("no island across seam")
	}
	armyMember(p, units.OrcCavalry, 0)
	w.SetRoad(0, 4, false)
	g.doCastSpell(p, spellbook.Spell{Name: "Enchant Road"})
	if !w.ExtraMap[image.Pt(0, 4)][maplib.ExtraKindRoad].(*maplib.ExtraRoad).Enchanted {
		t.Fatal("garrison roads")
	}
	armyMember(p, units.OrcSettlers, 2)
	armyMember(p, units.OrcCavalry, 2)
	g.doCastSpell(p, spellbook.Spell{Name: "Plane Shift"})
	if s := p.FindStack(2, 4, data.PlaneMyrror); s == nil || s.Size() != 2 || m.Plane != data.PlaneArcanus {
		t.Fatal("should shift settler party and leave camera alone")
	}
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	dead := p.HeroPool[hero.HeroBrax]
	dead.Status = hero.StatusDead
	g.doCastSpell(p, spellbook.Spell{Name: "Resurrection"})
	if dead.Status != hero.StatusEmployed || p.FindStackByUnit(dead) == nil {
		t.Fatal("resurrection")
	}
	for len(g.Events) > 0 {
		switch e := (<-g.Events).(type) {
		case *GameEventSelectLocationForSpell, *GameEventRunUI:
			t.Fatalf("human target prompt %T", e)
		}
	}
}

func TestRivalOrderAndVault(t *testing.T) {
	m, p, _ := raidWorld()
	p.AIBehavior = ai.MakeEnemy2AI()
	g := &Game{Model: m, Events: make(chan GameEvent, 8)}
	p.Wizard.Retorts = append(p.Wizard.Retorts, data.RetortArtificer)
	m.ArtifactPool = artifact.MakeCatalog([]artifact.Artifact{{Name: "Major", Cost: 650, Major: true}})
	if a := g.drawItem(p.Wizard, 1000, "Enchant Item"); a != nil {
		t.Fatal("major item in minor pool")
	}
	if !m.ArtifactPool.Serialize()[0].Major {
		t.Fatal("lost class")
	}
	m.ArtifactPool = artifact.MakeCatalog([]artifact.Artifact{{Name: "Minor", Cost: 651}})
	g.orderRivalSpell(p, spellbook.Spell{Name: "Enchant Item", SpellType: 11})
	if p.CreateArtifact == nil || p.CastingCost != 326 || p.CastingSpell.OverrideCost != 651 || m.ArtifactPool.IsAvailable(0) {
		t.Fatal("incorrect item order", p.CreateArtifact, p.CastingCost)
	}
	g.orderRivalSpell(p, spellbook.Spell{Name: "Disjunction"})
	if p.CastingSpell.Name != "Enchant Item" {
		t.Fatal("overwrote active order")
	}
	g.doCastSpell(p, p.CastingSpell)
	g.ProcessEvents(nil)
	if p.VaultEquipment[0] == nil || p.VaultEquipment[0].Name != "Minor" {
		t.Fatal("crafted item never reached vault")
	}
	if p.CreateArtifact != nil {
		t.Fatal("work in progress after completion")
	}
	p.InterruptCastingSpell()
	p.Wizard.Retorts = append(p.Wizard.Retorts, data.RetortRunemaster)
	spell := spellbook.Spell{Name: "Disenchant Area", Magic: data.ArcaneMagic, SpellType: 19, CastCost: 50, Eligibility: spellbook.EligibilityBothSameCost}
	g.orderRivalSpell(p, spell)
	if p.CastingSpell.OverrideCost != 150 || p.CastingCost != 114 {
		t.Fatal("infusion", p.CastingCost)
	}
}

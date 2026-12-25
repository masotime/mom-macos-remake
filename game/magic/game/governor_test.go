package game

import (
	"encoding/json"
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"testing"
)

func TestGovernorOncePerTown(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerRed
	gov := ai.MakeEnemy2AI()
	p.AIBehavior = gov
	c := p.GetCities()[0]
	c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(building.BuildingBarracks)].ConstructionCost = 20
	c.ProducingUnit = units.UnitNone
	p.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSpearmen, c.X, c.Y, c.Plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	p.Gold = 401
	gov.ManageProduction(p, m)
	if c.ProducingBuilding != building.BuildingBarracks || p.Gold != 401 {
		t.Fatal("guard priority", c.ProducingBuilding, p.Gold)
	}
	gov.ManageProduction(p, m)
	if c.Production != 20 || p.Gold != 321 {
		t.Fatal("fund production", c.Production, p.Gold)
	}
	for _, d := range gov.Update(p, m) {
		if _, ok := d.(*player.AIProduceDecision); ok {
			t.Fatal("goal replaced project")
		}
	}
	if c.ProducingBuilding != building.BuildingBarracks || c.Production != 20 {
		t.Fatal("lost project")
	}
}

func TestCircleTimerTicksOnlyForAnActiveRival(t *testing.T) {
	m := newResearchModel(spellbook.Spells{})
	first := m.AddPlayer(setup.WizardCustom{Banner: data.BannerRed}, false)
	if n := first.AIMagic.CircleTimer; n < 81 || n > 120 {
		t.Fatal("opening countdown", n)
	}
	g, human, rival, _ := turnWorld()
	rival.AIBehavior = ai.MakeEnemy2AI()
	rival.AIMagic.CircleTimer = 1
	human.AddEnchantment(data.EnchantmentTimeStop)
	if !g.prepareRivals(nil) || rival.AIMagic.CircleTimer != 1 {
		t.Fatal("a frozen rival must keep the same countdown")
	}
	human.RemoveEnchantment(data.EnchantmentTimeStop)
	for _, want := range []int{0, -1} {
		if !g.prepareRivals(nil) || rival.AIMagic.CircleTimer != want {
			t.Fatal("expected one tick on each active turn", rival.AIMagic.CircleTimer)
		}
	}
}

func TestCircleResolvesBeforeRivalPlansAgain(t *testing.T) {
	g, human, rival, _ := turnWorld()
	home := rival.GetCities()[0]
	home.AddBuilding(building.BuildingFortress)
	home.AddBuilding(building.BuildingSummoningCircle)
	target := human.GetCities()[0]
	ChangeCityOwner(target, human, rival, ChangeCityRemoveOwnerEnchantments)
	s := spellbook.Spell{Name: "Summoning Circle", Index: 203, CastCost: 50, Eligibility: spellbook.EligibilityOverlandOnly}
	rival.CastingSpell = s
	rival.CastingSpellProgress = s.CastCost
	rival.AIBehavior = ai.MakeEnemy2AI()
	rival.AIMagic.CircleTimer = -1
	if !g.prepareRivals(nil) || rival.FindSummoningCity() != target || home.HasSummoningCircle() {
		t.Fatal("the completed spell must move the circle exactly once")
	}
	if n := rival.AIMagic.CircleTimer; n < 21 || n > 50 {
		t.Fatalf("departure cooldown %d", n)
	}
}

func TestGovernorTaxesAndResume(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerRed
	gov := ai.MakeEnemy2AI()
	p.AIBehavior = gov
	c := p.GetCities()[0]
	c.Population = 7000
	c.Farmers = 0
	c.ResetCitizens()
	p.ResearchPoolSpells.AddSpell(spellbook.Spell{Name: "Earth Lore", Index: 1})
	p.Gold, p.Mana = 20, 20
	p.AIMagic.CircleTimer = 43
	for _, want := range []fraction.Fraction{fraction.Make(3, 2), fraction.FromInt(2), fraction.FromInt(2)} {
		ai.ReviewMagicStrategy(p, m, func(int) int { return 0 })
		gov.ManageRealm(p, m)
		if !p.TaxRate.Equals(want) || c.Rebels != c.ComputeUnrest() || c.Workers+c.Rebels+c.Farmers != c.Citizens() {
			t.Fatalf("rate %v, want %v, %d rebels", p.TaxRate, want, c.Rebels)
		}
	}
	snapshot := SerializeModel(m, "Rivals", nil)
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var restored SerializedGame
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	loaded := MakeModelFromSerialized(&restored, nil, nil, spellbook.Spells{}, m.ArtifactPool, m.BuildingInfo, m.ArcanusMap.Data)
	q := loaded.Players[1]
	if p.AIMagic.ReviewStrategy < 14 || p.AIMagic.ReviewShares < 14 || p.AIMagic != q.AIMagic || !p.TaxRate.Equals(q.TaxRate) || p.PowerDistribution != q.PowerDistribution {
		t.Fatalf("plan %+v became %+v", p.AIMagic, q.AIMagic)
	}
}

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
	"strings"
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

func TestProductionAfterCollateralDamage(t *testing.T) {
	for _, owner := range []string{"human", "rival", "neutral"} {
		for _, project := range []string{"troops", "structure"} {
			for _, damage := range []string{"lost", "already missing", "unrelated", "terrain"} {
				t.Run(owner+"/"+project+"/"+damage, func(t *testing.T) {
					var p *player.Player
					switch owner {
					case "neutral":
						_, p, _ = raidWorld()
					case "rival":
						_, _, p, _ = turnWorld()
					default:
						_, p, _, _ = turnWorld()
					}
					c := p.GetCities()[0]
					m := c.CityServices.(*GameModel)
					m.Events = make(chan GameEvent, 2)
					c.Production = 37
					c.Population = 9000
					c.Buildings.Clear()
					required := building.BuildingSmithy
					if project == "troops" {
						c.ProducingBuilding = building.BuildingNone
						c.ProducingUnit = units.OrcSwordsmen
						c.ProducingUnit.RequiredBuildings = []building.Building{required}
					} else {
						c.ProducingUnit = units.UnitNone
						c.ProducingBuilding = building.BuildingArmory
						k := c.BuildingInfo.GetBuildingIndex(c.ProducingBuilding)
						c.BuildingInfo[k].BuildingDependency1 = 101
						c.BuildingInfo[k].BuildingDependency2 = c.BuildingInfo.GetBuildingIndex(required)
					}
					if damage == "terrain" && project == "troops" {
						c.ProducingUnit.RequiredBuildings = nil
					} else if damage == "terrain" {
						k := c.BuildingInfo.GetBuildingIndex(c.ProducingBuilding)
						c.BuildingInfo[k].BuildingDependency2 = 0
					} else if damage != "already missing" {
						c.AddBuilding(required)
					}
					c.AddBuilding(building.BuildingLibrary)
					before, troop := c.ProducingBuilding, c.ProducingUnit
					percent := 15
					if damage == "already missing" {
						percent = 0
					}
					draw := 0
					c.DamageBuildings(percent, func(int) int {
						draw++
						if draw == 1 && damage == "unrelated" {
							return 99 // Spare the Smithy, destroy the Library.
						}
						return 0
					})
					wantNotice := owner == "human" && (damage == "lost" || damage == "already missing")
					if (len(m.Events) != 0) != wantNotice {
						t.Fatalf("expected a cancellation notice: %v", wantNotice)
					}
					if wantNotice {
						event := (<-m.Events).(*GameEventNotice)
						if !strings.Contains(event.Message, c.Name) || !strings.Contains(event.Message, "Housing") || project == "troops" && !strings.Contains(event.Message, troop.Name) {
							t.Fatal(event.Message)
						}
					}
					if c.Production != 37 {
						t.Fatal("lost accumulated work")
					}
					if damage == "unrelated" || damage == "terrain" {
						if c.ProducingBuilding != before || !c.ProducingUnit.Equals(troop) {
							t.Fatal("valid project dropped")
						}
						return
					}
					want := building.BuildingNone
					if owner == "human" {
						want = building.BuildingHousing
					}
					if c.ProducingBuilding != want || !c.ProducingUnit.IsNone() {
						t.Fatalf("expected %v after lost prerequisite, got %v, %s", want, c.ProducingBuilding, c.ProducingUnit.Name)
					}
				})
			}
		}
	}
}

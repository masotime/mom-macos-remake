package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestVizierTakesOverOnCompletion(t *testing.T) {
	for _, enable := range []bool{false, true} {
		g, p, _, _ := turnWorld()
		g.Model.GrandVizier = enable
		c := p.GetCities()[0]
		gold := p.Gold
		g.advanceCities(p)
		if p.UnitCount() != 1 || p.Gold != gold {
			t.Fatal("recruitment or treasury")
		}
		if !enable {
			if c.ProducingUnit.IsNone() {
				t.Fatal("manual recruitment should repeat")
			}
			continue
		}
		if c.ProducingBuilding != building.BuildingBarracks || !c.ProducingUnit.IsNone() {
			t.Fatal("first guard should trigger barracks", c.ProducingBuilding)
		}
		armyMember(p, units.OrcSpearmen, c.X)
		c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(building.BuildingBarracks)].ConstructionCost = 20
		c.Production = 20
		g.advanceCities(p)
		if !c.Buildings.Contains(building.BuildingBarracks) || c.ProducingBuilding != building.BuildingBuildersHall || p.Gold != gold {
			t.Fatal("post-completion project", c.ProducingBuilding)
		}
		g.ShowGrandVizierUI()
		if g.Model.GrandVizier || c.ProducingBuilding != building.BuildingBuildersHall {
			t.Fatal("ending appointment should leave the last project")
		}
	}
}

func TestVizierIdleReview(t *testing.T) {
	g, p, _, _ := turnWorld()
	c := p.GetCities()[0]
	armyMember(p, units.OrcSpearmen, c.X)
	never := func(n int) int { t.Fatal("unexpected die", n); return 0 }
	ai.VizierOrder(p, c, g.Model, false, never)
	c.ProducingUnit = units.UnitNone
	c.ProducingBuilding = building.BuildingArmory
	ai.VizierOrder(p, c, g.Model, false, never)
	for _, kind := range []building.Building{building.BuildingHousing, building.BuildingTradeGoods} {
		for i := range 4 {
			c.ProducingBuilding = kind
			ai.VizierOrder(p, c, g.Model, false, func(n int) int {
				switch n {
				case 4:
					return i
				case 15:
					return 0
				default:
					return never(n)
				}
			})
			want := kind
			if i == 0 {
				want = building.BuildingBarracks
			}
			if c.ProducingBuilding != want {
				t.Fatal(i, c.ProducingBuilding)
			}
		}
	}
	c.Outpost = true
	ai.VizierOrder(p, c, g.Model, true, never)
}

func TestVizierEarlyDefense(t *testing.T) {
	g, p, _, _ := turnWorld()
	c := p.GetCities()[0]
	armyMember(p, units.OrcSpearmen, c.X)
	armyMember(p, units.OrcSpearmen, c.X)
	c.AddBuilding(building.BuildingBarracks)
	c.AddBuilding(building.BuildingBuildersHall)
	c.AddBuilding(building.BuildingSmithy)
	// The last weighted interval is a building only when military orders
	// are suppressed. The first roll asks for troops on both turns.
	order := func(turn uint64) {
		g.Model.TurnNumber = turn
		rolls := 0
		ai.VizierOrder(p, c, g.Model, true, func(n int) int {
			rolls++
			if rolls == 1 && n != 15 {
				t.Fatal("unexpected die", n)
			}
			return n - 1
		})
		if rolls != 2 {
			t.Fatal("unexpected order priority", rolls)
		}
	}
	order(19)
	if !c.ProducingUnit.IsNone() || c.ProducingBuilding == building.BuildingNone {
		t.Fatal("two defenders suffice before turn 20")
	}
	order(20)
	if c.ProducingUnit.IsNone() || c.ProducingBuilding != building.BuildingNone {
		t.Fatal("should recruit")
	}
}

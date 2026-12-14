package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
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

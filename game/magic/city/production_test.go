package city

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRushPriceAndTiming(t *testing.T) {
	c, _, _ := economyTown()
	c.ProducingBuilding = building.BuildingLibrary
	c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(c.ProducingBuilding)].ConstructionCost = 31
	for done, want := range map[int]int{0: 124, 1: 90, 9: 66, 10: 42, 11: 40, 30: 2, 31: 0, 32: 0} {
		c.Production = float32(done)
		if got := c.RushCost(); got != want {
			t.Errorf("%d work, got %d want %d", done, got, want)
		}
	}
	c.Production = 10
	c.Workers, c.Farmers = 0, 0
	if c.ProducingTurnsLeft() != 999 {
		t.Fatal("stalled production should sort after active projects")
	}
	gold := 41
	if c.BuyProduction(&gold) || gold != 41 || c.Production != 10 {
		t.Fatal("unaffordable purchase changed state")
	}
	gold = 42
	if !c.BuyProduction(&gold) || gold != 0 || c.Production != 31 || c.ProducingTurnsLeft() != 1 || c.Buildings.Contains(c.ProducingBuilding) {
		t.Fatal("purchase should fund exactly one project for the coming turn")
	}
	gold = 400
	if c.BuyProduction(&gold) || gold != 400 {
		t.Fatal("double payment")
	}
	c.Production = 0
	for _, b := range []building.Building{building.BuildingHousing, building.BuildingTradeGoods} {
		c.ProducingBuilding = b
		if c.BuyProduction(&gold) || c.ProducingTurnsLeft() != 1 {
			t.Error("continuous production cannot be rushed")
		}
	}
	c.ProducingBuilding = building.BuildingNone
	c.ProducingUnit = units.Unit{ProductionCost: 31}
	c.Production = 10
	if !c.BuyProduction(&gold) || gold != 358 || c.Production != 31 {
		t.Fatal("unit rush price", gold, c.Production)
	}
}

func TestSaleRespectsBuiltAndQueuedDependencies(t *testing.T) {
	for _, unit := range []bool{false, true} {
		c, _, _ := economyTown()
		b, dep := building.BuildingSmithy, building.BuildingArmory
		c.AddBuilding(b)
		c.AddBuilding(dep)
		c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(b)].ConstructionCost = 35
		c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(dep)].BuildingDependency2 = c.BuildingInfo.GetBuildingIndex(b)
		if c.QuoteSale(b).RequiredBy != dep || c.SellBuilding(b) != 0 || !c.Buildings.Contains(b) || c.SoldBuilding {
			t.Fatal("standing dependency must prevent a sale")
		}
		c.RemoveBuilding(dep)
		if unit {
			c.ProducingUnit = units.Unit{RequiredBuildings: []building.Building{b}}
		} else {
			c.ProducingBuilding = dep
		}
		c.Production = 17
		c.AddBuilding(building.BuildingCityWalls)
		c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(building.BuildingCityWalls)].ConstructionCost = 65
		if q := c.QuoteSale(b); !q.StopsProduction || q.Gold != 11 {
			t.Fatalf("bad sale warning %+v", q)
		}
		if c.SellBuilding(b) != 11 || c.Buildings.Contains(b) || !c.SoldBuilding || c.ProducingBuilding != building.BuildingHousing || !c.ProducingUnit.IsNone() || c.Production != 17 {
			t.Fatal("sale did not switch projects and retain work")
		}
		if c.SellBuilding(building.BuildingCityWalls) != 0 {
			t.Fatal("sold twice")
		}
		c.SoldBuilding = false
		if c.SellBuilding(b) != 0 || c.SellBuilding(building.BuildingCityWalls) != 10 {
			t.Fatal("invalid rubble or wall sale")
		}
	}
}

func TestCorruptionBlocksLocalBuildingSites(t *testing.T) {
	c, _, tiles := economyTown()
	for _, tc := range []struct {
		tile terrain.Tile
		kind building.Building
	}{
		{terrain.TileForest1, building.BuildingSawmill}, {terrain.TileNatureForest, building.BuildingSawmill},
		{terrain.TileHills1, building.BuildingMinersGuild}, {terrain.TileMountain1, building.BuildingMinersGuild},
		{terrain.TileVolcano, building.BuildingMinersGuild}, {terrain.TileChaosVolcano, building.BuildingMinersGuild},
	} {
		tiles[image.Point{}] = maplib.FullTile{Tile: tc.tile, Extras: map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindCorruption: &maplib.ExtraCorruption{}}}
		if c.GetBuildableBuildings().Contains(tc.kind) {
			t.Errorf("using a corrupted %v", tc.tile.TerrainType())
		}
		tiles[image.Point{}] = maplib.FullTile{Tile: tc.tile}
		if !c.GetBuildableBuildings().Contains(tc.kind) {
			t.Errorf("cannot use %v", tc.tile.TerrainType())
		}
	}
}

func TestDamagePreservesActiveDependencies(t *testing.T) {
	c, _, _ := economyTown()
	add := func(b, requires building.Building) {
		c.AddBuilding(b)
		c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(b)].BuildingDependency1 = c.BuildingInfo.GetBuildingIndex(requires)
	}
	c.AddBuilding(building.BuildingFortress)
	c.AddBuilding(building.BuildingSummoningCircle)
	c.AddBuilding(building.BuildingLibrary)
	c.AddBuilding(building.BuildingBarracks)
	add(building.BuildingSagesGuild, building.BuildingLibrary)
	add(building.BuildingUniversity, building.BuildingSagesGuild)
	c.ProducingBuilding = building.BuildingNone
	c.ProducingUnit = units.OrcSwordsmen
	c.ProducingUnit.RequiredBuildings = []building.Building{building.BuildingBarracks}
	c.Production = 17
	hit := func(int) int { return 0 }
	c.DamageBuildings(100, hit)
	for _, b := range []building.Building{building.BuildingFortress, building.BuildingSummoningCircle, building.BuildingLibrary, building.BuildingSagesGuild} {
		if !c.Buildings.Contains(b) {
			t.Fatalf("lost protected building %v", b)
		}
	}
	if c.Buildings.Contains(building.BuildingUniversity) || c.Buildings.Contains(building.BuildingBarracks) || c.Production != 17 || !c.ProducingUnit.IsNone() || c.ProducingBuilding != building.BuildingHousing || c.SoldBuilding {
		t.Fatal("lost work or left an illegal order")
	}
	c.DamageBuildings(100, hit)
	if c.Buildings.Contains(building.BuildingSagesGuild) || !c.Buildings.Contains(building.BuildingLibrary) {
		t.Fatal("next hit should remove the next tier only")
	}
}

func TestCollateralRollsSkipReplacedBuildings(t *testing.T) {
	c, _, _ := economyTown()
	c.Buildings.Clear()
	for _, b := range []building.Building{building.BuildingShrine, building.BuildingTemple, building.BuildingMarketplace} {
		c.AddBuilding(b)
	}
	c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(building.BuildingTemple)].BuildingDependency1 = c.BuildingInfo.GetBuildingIndex(building.BuildingShrine)
	draws := 0
	hitFirst := func(int) int {
		draws++
		if draws == 1 {
			return 0
		}
		return 99
	}
	losses := c.DamageBuildings(50, hitFirst)
	if draws != 2 || len(losses) != 1 || losses[0] != building.BuildingTemple || !c.Buildings.Contains(building.BuildingShrine) {
		t.Fatalf("expected the Temple and Marketplace to roll, got %d rolls and lost %v", draws, losses)
	}
	draws = 0
	losses = c.DamageBuildings(50, hitFirst)
	if draws != 2 || len(losses) != 1 || losses[0] != building.BuildingShrine {
		t.Fatalf("expected the uncovered Shrine to roll first, got %d rolls and lost %v", draws, losses)
	}
}

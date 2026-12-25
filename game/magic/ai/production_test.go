package ai

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestGovernorTreasuryThresholds(t *testing.T) {
	for _, test := range []struct {
		unit     units.Unit
		min, die int
	}{
		{units.UnitNone, 2, 4}, {units.OrcSettlers, 1, 4}, {units.OrcSpearmen, 4, 5},
	} {
		c := &city.City{BuildingInfo: make(building.BuildingInfos, 36), ProducingUnit: test.unit, ProducingBuilding: building.BuildingNone}
		if test.unit.IsNone() {
			c.ProducingBuilding = building.BuildingBarracks
			c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(c.ProducingBuilding)].ConstructionCost = 20
		} else {
			c.ProducingUnit.ProductionCost = 20
			c.ProducingUnit.ProductionCostReduction = false
		}
		for draw := 0; draw < test.die; draw++ {
			roll := func(n int) int {
				if n != test.die {
					t.Fatalf("die d%d, want d%d", n, test.die)
				}
				return draw
			}
			for _, delta := range []int{-1, 0, 1} {
				c.Production = 10
				price := c.RushCost()
				before := price*(test.min+draw) + delta
				gold := before
				bought := rushProject(c, &gold, roll)
				if bought != (delta > 0) || !bought && (gold != before || c.Production != 10) || bought && (gold != before-price || c.Production != 20 || rushProject(c, &gold, roll)) {
					t.Fatalf("%s, threshold %d + %d: %d gold became %d, %.1f work", test.unit.Name, test.min+draw, delta, before, gold, c.Production)
				}
			}
		}
	}
}

func TestGovernorChoices(t *testing.T) {
	n := townNeeds{turn: 35, objective: player.Expansionist, settler: true}
	colonist := units.OrcSettlers
	colonist.ProductionCost = 50
	if n.unitWeight(colonist) != 74 || n.unitWeight(units.OrcEngineers) != 0 || n.unitWeight(units.OrcSpearmen) != 0 {
		t.Fatal("early expansion priorities")
	}
	n.turn = 50
	if n.unitWeight(colonist) != 50 {
		t.Fatal("early bonus persisted")
	}
	n.settler = false
	n.troops = true
	n.objective = player.Militarist
	if n.unitWeight(colonist) != 0 || n.unitWeight(units.OrcSpearmen) <= 0 {
		t.Fatal("defense priorities")
	}
	for i := range 300 {
		choices := []productionChoice{{structure: building.BuildingLibrary, weight: 1001}, {unit: units.OrcSpearmen, weight: 201}}
		item := pickProject(choices, func(n int) int {
			if n != 300 {
				t.Fatalf("weight sum %d", n)
			}
			return i
		})
		if (item.structure == building.BuildingLibrary) != (i < 250) {
			t.Fatal("choice boundary", i)
		}
	}
}

func TestVizierFleetBudget(t *testing.T) {
	boat := units.Trireme
	boat.ProductionCost = 60
	n := townNeeds{turn: 30, vizier: true}
	if n.unitWeight(boat) != 36 {
		t.Fatal("vizier at month 30", n.unitWeight(boat))
	}
	n.vizier = false
	if n.unitWeight(boat) != 0 {
		t.Fatal("rival should wait until month 40")
	}
	n.vizier, n.turn, n.transports = true, 360, 10
	if n.unitWeight(boat) != 72 {
		t.Fatal("ship allowance", n.unitWeight(boat))
	}
	n.transports++
	if n.unitWeight(boat) != 0 {
		t.Fatal("fleet ceiling")
	}
}

func TestProductionMenuCaps(t *testing.T) {
	// Use non-contiguous indices on both sides of the roster boundary.
	list := []units.Unit{units.OrcSpearmen, units.OrcSwordsmen}
	for i := range 14 {
		list = append(list, units.Unit{LbxFile: "units2.lbx", Index: 14 - i, Name: "Craft"})
	}
	var info building.BuildingInfos
	for _, test := range []struct {
		n, troops, buildings int
		basic                bool
	}{
		{6, 6, 12, true}, {11, 11, 9, true}, {12, 10, 10, false}, {13, 11, 9, false}, {14, 12, 8, false}, {16, 12, 8, false},
	} {
		candidates := slices.Clone(list[:test.n])
		for i := range candidates[:2] {
			candidates[i].LbxFile = "units1.lbx"
		}
		roster, structures := productionMenu(candidates, building.Buildings())
		if len(roster) != test.troops || len(structures) != test.buildings {
			t.Fatalf("%+v: %d,%d", test, len(roster), len(structures))
		}
		if (roster[0].Name == "Spearmen") != test.basic || structures[0] != building.BuildingTradeGoods || structures[1] != building.BuildingHousing {
			t.Fatal(test, "wrong order")
		}
		for i, b := range structures {
			if info.GetBuildingIndex(b) != i+1 {
				t.Fatal(i, b)
			}
		}
		if !test.basic && roster[0].Index != 17-test.n {
			t.Fatal("roster truncation before sort")
		}
	}
}

type governorWorld struct {
	armySurveyWorld
	turn uint64
}

func (w governorWorld) GetTurnNumber() uint64 { return w.turn }

func TestGovernorOnHumanHomeLandmass(t *testing.T) {
	rival, human := testPlayer(), testPlayer()
	human.Human = true
	home := human.AddCity(testCity("Capital", 1, 1))
	home.AddBuilding(building.BuildingFortress)
	grass := terrain.TileGrasslands1.Index(data.PlaneArcanus)
	m := &maplib.Map{Map: terrain.MakeMap(8, 6), Data: &terrain.TerrainData{Tiles: make([]terrain.TerrainTile, grass+1)}}
	m.Data.Tiles[grass].Tile = terrain.TileGrasslands1
	for _, x := range []int{1, 2, 5} {
		m.Map.Terrain[x][1] = grass
	}
	w := governorWorld{armySurveyWorld: armySurveyWorld{
		m:              m,
		stubAIServices: &stubAIServices{enemies: []*player.Player{human}},
	}}
	rival.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 2, 1, data.PlaneArcanus))
	town := rival.AddCity(city.MakeCity("Forward", 2, 1, data.RaceHighMen, make(building.BuildingInfos, 36), m, nil, rival))
	town.Population = 3000
	for _, tc := range []struct {
		turn      uint64
		fort, die int
		want      building.Building
	}{
		{200, 1, 30, building.BuildingTradeGoods},
		{201, 1, 15, building.BuildingBarracks},
		{200, 5, 15, building.BuildingBarracks},
	} {
		human.RemoveCity(home)
		w.turn, home.X = tc.turn, tc.fort
		human.AddCity(home)
		town.ProducingBuilding = building.BuildingNone
		var dice []int
		chooseProject(rival, town, w, func(n int) int {
			dice = append(dice, n)
			return 0
		})
		if len(dice) == 0 || dice[0] != tc.die || town.ProducingBuilding != tc.want {
			t.Fatalf("turn %d home %d: rolls %v, project %v", w.turn, home.X, dice, town.ProducingBuilding)
		}
	}
}

func TestNeutralGarrisonRollBeforeBarracks(t *testing.T) {
	town := testCity("Border", 1, 1)
	var rolls []int
	neutralProject(town, 1, func(n int) int {
		rolls = append(rolls, n)
		return 0
	})
	if !slices.Equal(rolls, []int{15}) || town.ProducingBuilding != building.BuildingBarracks || !town.ProducingUnit.IsNone() {
		t.Fatalf("rolls %v, project %v %s", rolls, town.ProducingBuilding, town.ProducingUnit.Name)
	}
}

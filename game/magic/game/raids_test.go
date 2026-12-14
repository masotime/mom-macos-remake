package game

import (
	"encoding/json"
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func raidWorld() (*GameModel, *player.Player, *ai.RaiderAI) {
	model := &GameModel{TurnNumber: 121, Settings: setup.NewGameSettings{Difficulty: data.DifficultyAverage}, ArtifactPool: artifact.MakeCatalog(nil), BuildingInfo: make(building.BuildingInfos, 36)}
	land := terrain.TileGrasslands1.Index(data.PlaneArcanus)
	tiles := &terrain.TerrainData{Tiles: make([]terrain.TerrainTile, land+1)}
	tiles.Tiles[land].Tile = terrain.TileGrasslands1
	tiles.Tiles[0].Tile = terrain.TileOcean
	world := func(plane data.Plane) *maplib.Map {
		m := &maplib.Map{Map: terrain.MakeMap(10, 14), Plane: plane, CityProvider: model, Data: tiles, ExtraMap: make(map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile)}
		for _, col := range m.Map.Terrain {
			for y := range col {
				col[y] = land
			}
		}
		return m
	}
	model.ArcanusMap = world(data.PlaneArcanus)
	model.MyrrorMap = world(data.PlaneMyrror)
	add := func(x int, b data.BannerType, human bool) *player.Player {
		p := player.MakePlayer(setup.WizardCustom{Name: "Ruler", Banner: b, Race: data.RaceOrc}, human, 14, 10, nil, model)
		model.Players = append(model.Players, p)
		c := city.MakeCity("Town", x, 4, data.RaceOrc, model.BuildingInfo, model.ArcanusMap, model, p)
		c.Population = 9000
		c.ProducingBuilding = building.BuildingNone
		p.AddCity(c)
		return p
	}
	add(6, data.BannerBlue, true)
	neutral := add(0, data.BannerBrown, false)
	r := ai.MakeRaiderAI()
	neutral.AIBehavior = r
	return model, neutral, r
}

func TestNeutralProductionAndRaids(t *testing.T) {
	m, n, r := raidWorld()
	town := n.GetCities()[0]
	r.NewTurn(n)
	if town.ProducingBuilding != building.BuildingBarracks || len(n.Stacks) != 0 {
		t.Fatal("empty garrison must build, not receive free guards")
	}
	town.AddBuilding(building.BuildingBarracks)
	town.ProducingBuilding = building.BuildingNone
	r.NewTurn(n)
	if town.ProducingUnit.IsNone() || town.ProducingUnit.IsSettlers() || town.ProducingUnit.HasAbility(data.AbilityConstruction) {
		t.Fatal("invalid neutral production", town.ProducingUnit)
	}
	for range 9 {
		n.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 0, 4, data.PlaneArcanus, n.GetBanner(), n.MakeExperienceInfo(), n.MakeUnitEnchantmentProvider()))
	}
	if len(r.Update(n, m)) != 0 {
		t.Fatal("guards wandered out")
	}
	r.Schedule.Raiders = 29
	r.PostUpdate(n, m)
	if r.Schedule.Raiders != 0 || len(town.GetGarrison()) != 8 {
		t.Fatal("one defender must leave per three copies", len(town.GetGarrison()))
	}
	band := n.FindStack(13, 3, data.PlaneArcanus)
	if band == nil || band.Size() != 3 {
		t.Fatal("no band on adjacent wrapped land", band)
	}
	for _, u := range band.Units() {
		if u.GetExperience() != 60 || u.GetRawUnit().GetId() != units.OrcSpearmen.GetId() {
			t.Fatal("incorrect raid type or rank")
		}
	}
	orders := r.Update(n, m)
	if len(orders) != 1 {
		t.Fatalf("expected only the band to get orders, got %d", len(orders))
	}
	path := orders[0].(*player.AIMoveStackDecision).Path
	if len(path) == 0 || path[len(path)-1] != image.Pt(6, 4) {
		t.Fatalf("failed to target wizard town: %v", path)
	}
	if m.Players[0].GetFog(data.PlaneArcanus).GetFog(13, 3) != data.FogTypeUnexplored {
		t.Fatal("raiders leaked map knowledge")
	}
}

func TestRampageGatesAndFailedRaid(t *testing.T) {
	m, n, r := raidWorld()
	r.Schedule.Raiders = 29
	r.PostUpdate(n, m)
	if r.Schedule.Monsters != 15 {
		t.Fatal("failed neutral search should accelerate rampages", r.Schedule)
	}
	source := &maplib.ExtraEncounter{Units: []units.Unit{units.Angel}}
	m.ArcanusMap.ExtraMap[image.Pt(7, 7)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: source}
	r.PostUpdate(n, m)
	if r.Schedule.Monsters != 15 {
		t.Fatal("Life site advanced clock")
	}
	source.Units = []units.Unit{units.WarBear}
	r.Schedule.Monsters = 39
	m.TurnNumber = 49
	r.PostUpdate(n, m)
	if r.Schedule.Monsters != 0 || len(n.Stacks) > 0 {
		t.Fatal("pre-50 threshold should reset without a spawn")
	}
	m.TurnNumber = 250
	r.Schedule.Monsters = 39
	r.PostUpdate(n, m)
	if len(n.Stacks) != 1 {
		t.Fatal("expected a single rampage")
	}
	for _, u := range n.Stacks[0].Units() {
		if u.GetRawUnit().Realm != data.NatureMagic {
			t.Fatal("wrong realm")
		}
	}
	if len(source.Units) != 1 {
		t.Fatal("removed the guardian")
	}
}

func TestNeutralSave(t *testing.T) {
	m, _, r := raidWorld()
	r.Schedule = ai.RaidSchedule{Raiders: 21, Monsters: 19}
	snapshot := SerializeModel(m, "Test", nil)
	r.Schedule.Raiders = 0
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var restored SerializedGame
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	rebuild := func() *ai.RaiderAI {
		loaded := MakeModelFromSerialized(&restored, nil, nil, spellbook.Spells{}, m.ArtifactPool, m.BuildingInfo, m.ArcanusMap.Data)
		return loaded.GetNeutralPlayer().AIBehavior.(*ai.RaiderAI)
	}
	if got := rebuild().Schedule; got.Raiders != 21 || got.Monsters != 19 {
		t.Fatal("lost counter state", got)
	}
	restored.NeutralActivity = nil
	if got := rebuild().Schedule; got != (ai.RaidSchedule{}) {
		t.Fatal("legacy save", got)
	}
}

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
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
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
	// Populate enough of the shared table for the random integration
	// check. The last unsuccessful draw is tested with fixed dice in ai.
	for x := 8; x < 13; x++ {
		m.ArcanusMap.ExtraMap[image.Pt(x, 7)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Units: []units.Unit{units.WarBear}}}
	}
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

type blockedRaidWorld struct {
	*GameModel
	tried []image.Point
}

func (m *blockedRaidWorld) FindPath(_, _, x, y int, _ *player.Player, _ player.PathStack, _ data.FogMap) (pathfinding.Path, bool) {
	m.tried = append(m.tried, image.Pt(x, y))
	return nil, false
}

func TestStrandedRaid(t *testing.T) {
	m, n, r := raidWorld()
	add := func(p *player.Player, kind units.Unit, x int) units.StackUnit {
		return p.AddUnit(units.MakeOverworldUnitFromUnit(kind, x, 4, data.PlaneArcanus, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	}
	wizard := m.Players[0]
	wizard.AddCity(city.MakeCity("Far", 8, 4, data.RaceOrc, m.BuildingInfo, m.ArcanusMap, m, wizard))
	guard := add(n, units.OrcSpearmen, 0)
	flier := add(n, units.Sprites, 1)
	blocked := &blockedRaidWorld{GameModel: m}
	choice := r.Update(n, blocked)
	if _, ok := choice[0].(*player.AIMoveStackDecision); !ok || len(blocked.tried) != 1 || blocked.tried[0] != image.Pt(6, 4) {
		t.Fatalf("obstruction changed destination or disbanded band: %v %v", choice, blocked.tried)
	}
	for _, x := range []int{2, 10} {
		clear(m.ArcanusMap.Map.Terrain[x])
	}
	if _, ok := r.Update(n, m)[0].(*player.AIMoveStackDecision); !ok {
		t.Fatal("fliers can leave the island")
	}
	foot := add(n, units.OrcSpearmen, 1)
	order, ok := r.Update(n, m)[0].(*ai.FieldOrder)
	if !ok || order.Action != ai.DisbandRaid || len(order.Members) != 2 || n.FindStackByUnit(flier) == nil || n.FindStackByUnit(foot) == nil {
		t.Fatal("expected a deferred disband of the mixed group")
	}
	g := Game{Model: m}
	reinforcement := add(n, units.OrcSwordsmen, 1)
	g.applyFieldOrder(n, order)
	if len(n.GetUnits(1, 4, data.PlaneArcanus)) != 3 {
		t.Fatal("stale order affected a changed band")
	}
	n.RemoveUnit(reinforcement)
	g.applyFieldOrder(n, order)
	if n.FindStackByUnit(flier) != nil || n.FindStackByUnit(foot) != nil || n.FindStackByUnit(guard) == nil {
		t.Fatal("only the isolated field band should be removed")
	}
	order.From.X = 0
	order.Members = []units.StackUnit{guard}
	g.applyFieldOrder(n, order)
	soldier := add(wizard, units.OrcSpearmen, 1)
	order.From.X = 1
	order.Members = []units.StackUnit{soldier}
	g.applyFieldOrder(wizard, order)
	if n.FindStackByUnit(guard) == nil || wizard.FindStackByUnit(soldier) == nil {
		t.Fatal("raid order damaged a garrison or wizard army")
	}
}

func TestRaidOrdersShareFieldSquare(t *testing.T) {
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		t.Run(z.String(), func(t *testing.T) {
			m, n, r := raidWorld()
			world := m.GetMap(z)
			p := m.Players[0]
			if z == data.PlaneMyrror {
				c := city.MakeCity("Mine", 6, 4, data.RaceOrc, m.BuildingInfo, world, m, p)
				c.Plane = z
				p.AddCity(c)
			}
			add := func(kind units.Unit, plane data.Plane) units.StackUnit {
				return n.AddUnit(units.MakeOverworldUnitFromUnit(kind, 1, 4, plane, n.GetBanner(), n.MakeExperienceInfo(), n.MakeUnitEnchantmentProvider()))
			}
			first, foot := add(units.Sprites, z), add(units.OrcSpearmen, z)
			lead := n.SplitStack(n.FindStackByUnit(first), []units.StackUnit{first})
			other := n.FindStackByUnit(foot)
			if lead == other {
				t.Fatal("band should be split")
			}
			lead.CurrentPath = pathfinding.Path{image.Pt(2, 4), image.Pt(6, 4)}
			blocked := &blockedRaidWorld{GameModel: m}
			r.Update(n, blocked)
			if len(blocked.tried) != 0 {
				t.Fatal("later unit should not prompt a new target while the leader is already marching")
			}
			lead.CurrentPath = nil
			orders := r.Update(n, m)
			if len(orders) != 1 || len(n.RegisteredAt(1, 4, z)) != 2 {
				t.Fatalf("expected one deferred march, got %d orders", len(orders))
			}
			march, ok := orders[0].(*ai.FieldOrder)
			if !ok || march.Action != ai.March || len(march.Route) == 0 || march.Route[len(march.Route)-1] != image.Pt(6, 4) {
				t.Fatal("land route should take both groups to the same town")
			}
			g := Game{Model: m}
			extra := add(units.OrcSwordsmen, z)
			g.applyFieldOrder(n, march)
			if len(n.RegisteredAt(1, 4, z)) != 2 || len(lead.CurrentPath)+len(other.CurrentPath) != 0 {
				t.Fatal("stale march changed a reinforced band")
			}
			n.RemoveUnit(extra)
			g.applyFieldOrder(n, march)
			joined := n.FindStackByUnit(first)
			if joined != n.FindStackByUnit(foot) || len(joined.CurrentPath) == 0 {
				t.Fatal("the two parties did not set off together")
			}
			firstStep := joined.CurrentPath[0]
			m.doAiMoveUnit(quietFleet{}, n, joined)
			for _, u := range []units.StackUnit{first, foot} {
				if image.Pt(u.GetX(), u.GetY()) != firstStep || u.GetPlane() != z {
					t.Fatal("the march split the band")
				}
			}
			joined.CurrentPath = nil
			joined.ResetMoves()
			n.SplitStack(joined, []units.StackUnit{foot})
			for _, x := range []int{firstStep.X + 1, 10} {
				clear(world.Map.Terrain[x])
			}
			opposite := add(units.Sprites, z.Opposite())
			orders = r.Update(n, m)
			if len(orders) != 2 {
				t.Fatalf("expected one order on each plane, got %d", len(orders))
			}
			o, ok := orders[0].(*ai.FieldOrder)
			if !ok || o.Action != ai.DisbandRaid || len(o.Members) != 2 || o.From.Plane != z {
				t.Fatal("one landbound member should restrict the entire band")
			}
			g.applyFieldOrder(n, o)
			if n.FindStackByUnit(first) != nil || n.FindStackByUnit(foot) != nil || n.FindStackByUnit(opposite) == nil {
				t.Fatal("disband affected the wrong troops")
			}
		})
	}
}

func TestRaidFieldTableLimit(t *testing.T) {
	m, n, r := raidWorld()
	add := func(kind units.Unit, x, y int) units.StackUnit {
		return n.AddUnit(units.MakeOverworldUnitFromUnit(kind, x, y, data.PlaneArcanus, n.GetBanner(), n.MakeExperienceInfo(), n.MakeUnitEnchantmentProvider()))
	}
	for _, x := range []int{2, 10} {
		clear(m.ArcanusMap.Map.Terrain[x])
	}
	// A town, even one owned by someone else, consumes no slot.
	add(units.Sprites, 6, 4)
	for i := range 80 {
		if x, y := i%10+3, i/10; x != 6 || y != 4 {
			add(units.Sprites, x, y)
		}
	}
	add(units.Sprites, 1, 4)
	add(units.OrcSpearmen, 1, 4)
	add(units.Sprites, 1, 5)
	blocked := &blockedRaidWorld{GameModel: m}
	orders := r.Update(n, blocked)
	if len(orders) != 80 || len(blocked.tried) != 80 {
		t.Fatalf("expected 80 eligible bands and no land restriction from a late unit, got %d orders and %d routes", len(orders), len(blocked.tried))
	}
	last, ok := orders[79].(*player.AIMoveStackDecision)
	if !ok || last.Stack.X() != 1 || last.Stack.Y() != 4 || last.Stack.Size() != 2 {
		t.Fatal("the last order should include both troops on the 80th square")
	}
}

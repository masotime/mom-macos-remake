package load

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestLegacyOrders(t *testing.T) {
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := &game.GameModel{}
		p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, true, WorldWidth, WorldHeight, nil, m)
		m.Players = []*player.Player{p}
		engineer := UnitData{X: 1, Y: 5, Plane: int8(z), TypeIndex: uint8(120 + units.OrcEngineers.Index), Status: orderTravel, RoadX: 58, RoadY: 5, RoadTurns: 2, DestinationX: 4, DestinationY: 4, Moves: 2}
		guard, west, north := engineer, engineer, engineer
		guard.Status = orderPatrol
		west.RoadTurns, west.DestinationX, west.DestinationY = -1, 0, 5
		north.Status, north.RoadTurns, north.DestinationX, north.DestinationY = orderMove, -1, 1, 3
		save := SaveGame{NumUnits: 5, Units: []UnitData{engineer, guard, west, north, west}}
		paths := save.restoreArmy(p, 0, nil)
		w := &maplib.Map{Map: terrain.MakeMap(WorldHeight, WorldWidth), CityProvider: m, Plane: z, ExtraMap: make(map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile)}
		w.Data = &terrain.TerrainData{Tiles: []terrain.TerrainTile{{Tile: terrain.TileGrasslands1}}}
		m.ArcanusMap, m.MyrrorMap = w, w
		p.LiftFogAll(z)
		paths.resume(&game.Game{Model: m}, p)
		if len(p.Stacks) != 4 {
			t.Fatalf("mixed garrison shared an order: %d stacks", len(p.Stacks))
		}
		crew := p.Stacks[1].Leader()
		want := []image.Point{{2, 4}, {3, 4}, {4, 4}}
		if crew.GetBusy() != units.BusyStatusBuildRoad || crew.WorkTurns() != 2 || !slices.Equal(crew.GetBuildRoadPath(), want) || len(p.Stacks[1].CurrentPath) > 0 {
			t.Fatal("lost partial road", crew.GetBusy(), crew.WorkTurns(), crew.GetBuildRoadPath())
		}
		if p.Stacks[0].Leader().GetBusy() != units.BusyStatusPatrol || len(p.Stacks[0].CurrentPath) > 0 {
			t.Fatal("garrison moved")
		}
		for i, end := range []image.Point{{0, 5}, {1, 3}} {
			stack := p.Stacks[2+i]
			path := stack.CurrentPath
			if stack.Size() != 2-i || len(path) == 0 || path[len(path)-1] != end {
				t.Fatal("ordinary orders merged", stack.Size(), path)
			}
		}
		m.DoBuildRoads(p)
		if w.ContainsRoad(1, 5) || crew.WorkTurns() != 1 {
			t.Fatal("early road")
		}
		m.DoBuildRoads(p)
		if !w.ContainsRoad(1, 5) || crew.GetBusy() != units.BusyStatusNone || !slices.Equal(crew.GetBuildRoadPath(), want) {
			t.Fatal("lost remaining work")
		}
	}
}

func TestLegacyEmbarkation(t *testing.T) {
	for _, port := range []bool{true, false} {
		z := data.PlaneArcanus
		m := &game.GameModel{}
		p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue}, true, WorldWidth, WorldHeight, nil, m)
		m.Players = []*player.Player{p}
		vessel := UnitData{X: 6, Y: 4, TypeIndex: uint8(units.Trireme.Index), Status: orderTravel, RoadTurns: -1, DestinationX: 8, DestinationY: 4, Moves: 4}
		rider := UnitData{X: 6, Y: 4, TypeIndex: uint8(120 + units.OrcEngineers.Index), Moves: 2}
		save := SaveGame{NumUnits: 2, Units: []UnitData{vessel, rider}}
		orders := save.restoreArmy(p, 0, nil)
		w := &maplib.Map{Map: terrain.MakeMap(WorldHeight, WorldWidth), CityProvider: m, Data: &terrain.TerrainData{Tiles: []terrain.TerrainTile{{Tile: terrain.TileOcean}, {Tile: terrain.TileGrasslands1}}}}
		m.ArcanusMap, m.MyrrorMap = w, w
		if port {
			w.Map.Terrain[6][4] = 1
			p.AddCity(&city.City{X: 6, Y: 4, Plane: z})
		}
		p.LiftFogAll(z)
		orders.resume(&game.Game{Model: m}, p)
		fleet := p.Stacks[len(p.Stacks)-1]
		want := 2
		if port {
			want = 1
		}
		if fleet.Size() != want || !fleet.Leader().IsTransport() || len(fleet.CurrentPath) != 2 {
			t.Fatalf("port %t fleet %d route %v", port, fleet.Size(), fleet.CurrentPath)
		}
	}
}

func TestImportWaitingAndPatrolling(t *testing.T) {
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		u := units.MakeOverworldUnit(units.OrcSpearmen, 1, 4, z)
		restoreCondition(u, UnitData{Moves: 2, Status: orderWait})
		if !u.Waiting() || u.GetMovesLeft(true).IsZero() {
			t.Fatal("wait order not restored")
		}
		restoreCondition(u, UnitData{Moves: 2, Finished: 1, Status: orderPatrol})
		if u.Waiting() || u.GetBusy() != units.BusyStatusPatrol || u.GetMovesLeft(true).IsZero() {
			t.Fatal("patrol lost movement")
		}
	}
}

package game

import (
	"image"
	"os"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestCampaignTerrainAndTravelModes(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA for campaign terrain")
	}
	td, err := terrain.ReadCampaignTerrain(lbx.CacheFromPath(root))
	if err != nil {
		t.Fatal(err)
	}
	walk, forest, climb, swim, spirit, fly := units.HighMenSpearmen, units.HighElfSpearmen, units.DwarfSwordsmen, units.LizardSpearmen, units.MagicSpirit, units.SkyDrake
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := &maplib.Map{Map: terrain.MakeMap(3, 4), Data: td, Plane: plane, ExtraMap: make(map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile)}
		check := func(tile terrain.Tile, price float64, troops ...units.Unit) {
			t.Helper()
			m.Map.Terrain[2][1] = tile.Index(plane)
			s := player.MakeUnitStack()
			for _, u := range troops {
				s.AddUnit(units.MakeOverworldUnit(u, 1, 1, plane))
			}
			got, ok := stepCost(s.Travel(), player.TravelMode{}, m, 2, 1)
			if !ok || got.ToFloat() != price {
				t.Errorf("%v %v %v profile %+v, got %v ok %t want %v", plane, tile.Index(plane), troops[0].Name, s.Travel(), got, ok, price)
			}
		}
		check(terrain.TileGrasslands1, 1, walk)
		check(terrain.TileGrasslands1, 3, climb, walk)
		check(terrain.TileGrasslands1, .5, climb, forest)
		check(terrain.TileMountain1, 1, climb)
		check(terrain.TileMountain1, 4, walk)
		check(terrain.TileNatureForest, 1, forest)
		check(terrain.TileNatureForest, 2, walk)
		check(terrain.TileChaosVolcano, 4, walk)
		check(terrain.TileSwamp1, 1, swim)
		check(terrain.TileSwamp1, 3, swim, walk)
		check(terrain.TileRiver0001, 1, swim)
		check(terrain.TileGrasslands1, .5, spirit)
		check(terrain.TileOcean, .5, spirit)
		check(terrain.TileMountain1, .5, spirit, spirit)
		check(terrain.TileForest1, 2, spirit, walk)
		if plane == data.PlaneArcanus {
			m.SetRoad(2, 1, false)
			check(terrain.TileMountain1, 1, fly)
			check(terrain.TileMountain1, .5, walk)
		}
		m.SetRoad(2, 1, true)
		check(terrain.TileGrasslands1, 0, fly)
		check(terrain.TileGrasslands1, 0, walk)
		check(terrain.TileGrasslands1, .5, spirit)
		check(terrain.TileGrasslands1, 0, spirit, walk)
	}
}

func TestRouteCannotScoutHiddenWorld(t *testing.T) {
	m, n, _ := raidWorld()
	p := m.Players[0]
	f := p.ArcanusFog
	unit := units.MakeOverworldUnit(units.SkyDrake, 4, 4, data.PlaneArcanus)
	p.AddUnit(unit)
	path := func() []image.Point {
		t.Helper()
		route, ok := m.FindPath(4, 4, 9, 4, p, p.Stacks[0], f)
		if !ok || len(route) != 5 {
			t.Fatalf("unexpected route %v", route)
		}
		return route
	}
	baseline := path()
	pt := baseline[1]
	spy := units.MakeOverworldUnit(units.OrcSpearmen, pt.X, pt.Y, data.PlaneArcanus)
	n.AddUnit(spy)
	m.ArcanusMap.SetRoad(6, 8, true)
	m.ArcanusMap.ExtraMap[pt] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Type: maplib.EncounterTypeRuins}}
	if !slices.Equal(path(), baseline) {
		t.Fatal("unseen site, stack or road leaked")
	}
	p.LiftFogSquare(6, 4, 5, data.PlaneArcanus)
	if slices.Contains(path(), pt) {
		t.Fatal("route crosses a visible encounter")
	}
	delete(m.ArcanusMap.ExtraMap, pt)
	if slices.Contains(path(), pt) {
		t.Fatal("route crosses a visible enemy")
	}
	spy.SetPlane(data.PlaneMyrror)
	if !slices.Equal(path(), baseline) {
		t.Fatal("an army on the other plane leaked")
	}
	spy.SetPlane(data.PlaneArcanus)
	f[pt.X][pt.Y] = data.FogTypeExplored
	if !slices.Equal(path(), baseline) {
		t.Fatal("an enemy behind fog leaked")
	}
}

func TestSpiritRouteAndBoarding(t *testing.T) {
	g, p, s := routeWorld(units.MagicSpirit)
	path, ok := g.Model.FindPath(29, 5, 2, 5, p, s, p.ArcanusFog)
	if !ok || len(path) != 3 {
		t.Fatal("spirit route", path)
	}
	plan := g.Model.travelPlan(p, s, path, true)
	if s.GetRemainingMoves().ToFloat() != 1 || plan.today != 2 || plan.turns != 2 {
		t.Fatalf("expected two half steps: %+v", plan)
	}
	m, _, _ := raidWorld()
	w := m.ArcanusMap
	w.Map.Terrain[5][3] = 0
	party := player.TravelMode{Count: 2, Riders: 2}
	boat := player.TravelMode{Count: 1, Sailing: true, Capacity: 2}
	if _, ok := stepCost(party, boat, w, 5, 3); !ok {
		t.Fatal("two passengers fit")
	}
	boat.Count++
	boat.Riders++
	if _, ok := stepCost(party, boat, w, 5, 3); ok {
		t.Fatal("occupied berth incorrectly available")
	}
	if _, ok := stepCost(party, player.TravelMode{Count: 8}, w, 6, 3); ok {
		t.Fatal("illegal stack of ten")
	}
}

func TestInvisibleOverlandObservation(t *testing.T) {
	m, n, _ := raidWorld()
	p := m.GetHumanPlayer()
	p.LiftFogSquare(3, 3, 3, data.PlaneArcanus)
	u := units.MakeOverworldUnit(units.OrcSpearmen, 3, 3, data.PlaneArcanus)
	u.AddEnchantment(data.UnitEnchantmentInvisibility)
	n.AddUnit(u)
	stack := n.FindStack(3, 3, data.PlaneArcanus)
	pos := image.Pt(3, 3)
	blocked := func() bool { return m.routeBlockers(p, data.PlaneArcanus, p.ArcanusFog)[pos] }
	if p.ObserveEnemy(stack) != nil || len(m.appendMapStacks(nil, n, data.PlaneArcanus)) > 0 || blocked() {
		t.Fatal("invisible army revealed by sight of the tile")
	}
	v := units.MakeOverworldUnit(units.OrcSwordsmen, 3, 3, data.PlaneArcanus)
	n.AddUnit(v)
	list := m.appendMapStacks(nil, n, data.PlaneArcanus)
	if len(list) != 1 || list[0].Size() != 1 || list[0].Leader() != v || !blocked() {
		t.Fatal("visible companion or portrait wrong")
	}
	if stack.Size() != 2 || stack.Leader() != u || m.ComputeCityStackInfo().FindStack(3, 3, data.PlaneArcanus) != stack {
		t.Fatal("real collision or combat army was modified")
	}
	p.ArcanusFog[3][3] = data.FogTypeExplored
	if p.ObserveEnemy(stack) != nil || blocked() {
		t.Fatal("remembered terrain exposed current troops")
	}
	n.RemoveUnit(v)
	n.RemoveUnit(u)
	p.AddUnit(u)
	if list = m.appendMapStacks(nil, p, data.PlaneArcanus); len(list) != 1 || list[0].Leader() != u {
		t.Fatal("friendly invisible force hidden")
	}
}

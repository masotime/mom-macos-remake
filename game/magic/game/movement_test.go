package game

import (
	"image"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func campaignMovementData(t *testing.T) *terrain.TerrainData {
	t.Helper()
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA for campaign terrain")
	}
	td, err := terrain.ReadCampaignTerrain(lbx.CacheFromPath(root))
	if err != nil {
		t.Fatal(err)
	}
	return td
}

func TestCampaignTerrainAndTravelModes(t *testing.T) {
	td := campaignMovementData(t)
	// Check every variant, including IDs no longer emitted by New Game.
	for i, entry := range td.Tiles {
		tile := entry.Tile
		_, walk := td.HalfMoves(tile, false, false, false, false)
		_, sail := td.HalfMoves(tile, false, false, false, true)
		if walk != tile.IsLand() || sail != tile.IsWater() {
			t.Errorf("tile %#x (%s): walking %t, sailing %t", i, tile.Name(), walk, sail)
		}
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

func TestLegacyGrassAfterLoad(t *testing.T) {
	td := campaignMovementData(t)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, _, _ := raidWorld()
		m.Plane = plane
		m.ArcanusMap.Data, m.MyrrorMap.Data = td, td
		w := m.GetMap(plane)
		w.Map.Terrain[4][5] = terrain.TileForest1.Index(plane)
		w.Map.Terrain[3][5] = terrain.TileLand.Index(plane)
		p := m.GetHumanPlayer()
		p.AddUnit(units.MakeOverworldUnit(units.HighElfSpearmen, 4, 5, plane))
		p.LiftFogSquare(4, 5, 1, plane)

		m = roundTripFieldwork(t, m)
		p = m.GetHumanPlayer()
		s := p.FindStack(4, 5, plane)
		if s == nil {
			t.Fatalf("%v: lost Spearmen on load", plane)
		}
		path, ok := m.FindPath(4, 5, 3, 5, p, s, p.GetFog(plane))
		if !ok || len(path) != 1 || path[0] != image.Pt(3, 5) || m.travelPlan(p, s, path, true).today != 1 {
			t.Fatalf("%v: expected an immediate westward step, got %v", plane, path)
		}
		cost, ok := m.ComputeTerrainCost(s, 4, 5, 3, 5, m.GetMap(plane), nil)
		if !ok || cost.ToFloat() != 1 {
			t.Fatalf("%v: entry cost %v, allowed %t", plane, cost, ok)
		}
		s.Move(-1, 0, cost, m.GetNormalizeCoordinateFunc())
		m = roundTripFieldwork(t, m)
		s = m.GetHumanPlayer().FindStack(3, 5, plane)
		if s == nil || !s.OutOfMoves() || m.GetMap(plane).Map.Terrain[3][5] != terrain.TileLand.Index(plane) {
			t.Fatalf("%v: lost move, charge or original terrain on reload", plane)
		}
	}
}

func TestWaterWalkingOnEnchantedRoads(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		for _, tt := range []struct {
			template     units.Unit
			enchantments []data.UnitEnchantment
			cost         float64
		}{
			{units.HighMenSpearmen, nil, 0},
			{units.HighMenSpearmen, []data.UnitEnchantment{data.UnitEnchantmentWaterWalking}, 0},
			{units.HighMenSpearmen, []data.UnitEnchantment{data.UnitEnchantmentPathFinding}, 0},
			{units.HighMenSpearmen, []data.UnitEnchantment{data.UnitEnchantmentPathFinding, data.UnitEnchantmentWaterWalking}, .5},
			{units.MagicSpirit, nil, .5},
		} {
			m, _, _ := raidWorld()
			m.Plane = plane
			p := m.GetHumanPlayer()
			u := units.MakeOverworldUnit(tt.template, 4, 5, plane)
			for _, e := range tt.enchantments {
				u.AddEnchantment(e)
			}
			p.AddUnit(u)
			w := m.GetMap(plane)
			for x := 4; x >= 2; x-- {
				w.SetRoad(x, 5, plane == data.PlaneArcanus)
			}
			s := p.FindStack(4, 5, plane)
			for x := 3; x >= 2; x-- {
				cost, ok := m.ComputeTerrainCost(s, x+1, 5, x, 5, w, nil)
				if !ok || cost.ToFloat() != tt.cost {
					t.Fatalf("%v %v %v cost %v, allowed %v", plane, tt.template.Name, tt.enchantments, cost, ok)
				}
				s.Move(-1, 0, cost, m.GetNormalizeCoordinateFunc())
			}
			_, _, hint := travelBadge(s.Travel())
			if strings.Contains(hint, "even on enchanted roads") != (tt.cost != 0) {
				t.Fatalf("cost %v and tooltip %q disagree", tt.cost, hint)
			}
		}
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

func TestJoinedPathfindersAfterLoad(t *testing.T) {
	td := campaignMovementData(t)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, _, _ := raidWorld()
		m.Plane = plane
		m.ArcanusMap.Data, m.MyrrorMap.Data = td, td
		p := m.GetHumanPlayer()
		p.AddUnit(units.MakeOverworldUnit(units.Longbowmen, 4, 5, plane))
		p.AddUnit(units.MakeOverworldUnit(units.DwarfSwordsmen, 4, 5, plane))
		p.LiftFogSquare(4, 5, 2, plane)
		w := m.GetMap(plane)
		w.Map.Terrain[4][5] = terrain.TileForest1.Index(plane)
		w.Map.Terrain[3][5] = terrain.TileLand.Index(plane)
		w.Map.Terrain[2][5] = terrain.TileMountain1.Index(plane)
		for _, loaded := range []bool{false, true} {
			if loaded {
				m = roundTripFieldwork(t, m)
			}
			p = m.GetHumanPlayer()
			s := p.FindStack(4, 5, plane)
			if s == nil || !s.HasPathfinding() {
				t.Fatalf("missing pathfinders on %v after load %v", plane, loaded)
			}
			for _, x := range []int{3, 2} {
				cost, ok := m.ComputeTerrainCost(s, x+1, 5, x, 5, m.GetMap(plane), nil)
				if !ok || cost.ToFloat() != .5 {
					t.Fatalf("%v x=%d cost %v allowed %t", plane, x, cost, ok)
				}
				if loaded {
					s.Move(-1, 0, cost, m.GetNormalizeCoordinateFunc())
				}
			}
		}
		m = roundTripFieldwork(t, m)
		s := m.GetHumanPlayer().FindStack(2, 5, plane)
		if s == nil || s.Size() != 2 || !s.OutOfMoves() || m.GetMap(plane).Map.Terrain[3][5] != terrain.TileLand.Index(plane) {
			t.Fatal("movement or old terrain did not survive the round trip")
		}
	}
}

func TestFlyingSpiritsAfterLoad(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	planes := []data.Plane{data.PlaneArcanus, data.PlaneMyrror}
	for _, plane := range planes {
		add := func(x int, raw units.Unit) units.StackUnit {
			return p.AddUnit(units.MakeOverworldUnitFromUnit(raw, x, 5, plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
		}
		add(1, units.Wraith)
		add(2, units.ShadowDemons)
		add(2, units.SkyDrake)
		add(3, units.Wraith)
		add(3, units.MagicSpirit)
		add(4, units.SkyDrake).AddEnchantment(data.UnitEnchantmentWraithForm)
		m.GetMap(plane).SetRoad(6, 5, true)
	}
	for pass := 0; pass < 2; pass++ {
		if pass == 1 {
			m = roundTripFieldwork(t, m)
		}
		for _, plane := range planes {
			for x := 1; x <= 4; x++ {
				mode := m.GetHumanPlayer().FindStack(x, 5, plane).Travel()
				// An all-spirit party with a grounded Magic Spirit still
				// has Pathfinding and water travel instead of flight.
				for y, want := range map[int]float64{4: 1, 5: 0} {
					if x == 3 {
						want = .5
					}
					cost, ok := stepCost(mode, player.TravelMode{}, m.GetMap(plane), 6, y)
					if !ok || cost.ToFloat() != want {
						t.Errorf("pass %d, %v, stack %d, y=%d, %+v cost %v ok %t, want %v", pass, plane, x, y, mode, cost, ok, want)
					}
				}
			}
		}
	}
}

func TestWindMasteryBalance(t *testing.T) {
	_, p, q, r := turnWorld()
	r.Wizard.Banner = data.BannerGreen
	hull := armyMember(p, units.Trireme, 3)
	flying := armyMember(p, units.Trireme, 4)
	flying.AddEnchantment(data.UnitEnchantmentFlight)
	flying.AddEnchantment(data.UnitEnchantmentEndurance)
	troop := armyMember(p, units.OrcSpearmen, 5)
	check := func(speed, overland float64) {
		t.Helper()
		for _, world := range []bool{false, true} {
			if v := hull.GetMovementSpeed(world).ToFloat(); v != speed {
				t.Errorf("overland=%t, Trireme speed %v, want %v", world, v, speed)
			}
			want := 4.0
			if world {
				want = overland
			}
			if v := flying.GetMovementSpeed(world).ToFloat(); v != want {
				t.Errorf("overland=%t, flying Trireme speed %v, want %v", world, v, want)
			}
			if v := troop.GetMovementSpeed(world).ToFloat(); v != 1 {
				t.Errorf("overland=%t, Spearmen speed %v", world, v)
			}
		}
	}
	p.AddEnchantment(data.EnchantmentWindMastery)
	check(3, 6)
	q.AddEnchantment(data.EnchantmentWindMastery)
	check(2, 4)
	r.AddEnchantment(data.EnchantmentWindMastery)
	check(1, 2)
	p.RemoveEnchantment(data.EnchantmentWindMastery)
	check(1, 2)
}

func TestCampaignDoneSelection(t *testing.T) {
	campaignMarches(t, func(t *testing.T, m *GameModel, plane data.Plane) {
		start := emptyLane(t, m, plane)
		checkDoneReload(t, m, plane, start.X, start.Y, units.Sprites)
	})
}

func TestDoneAcrossLegacyStackReload(t *testing.T) {
	td := campaignMovementData(t)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, _, _ := raidWorld()
		m.Plane = plane
		m.ArcanusMap.Data, m.MyrrorMap.Data = td, td
		m.GetMap(plane).Map.Terrain[4][5] = terrain.TileLand.Index(plane)
		checkDoneReload(t, m, plane, 4, 5, units.HighElfSpearmen)
	}
}

func checkDoneReload(t *testing.T, m *GameModel, plane data.Plane, x, y int, kind units.Unit) {
	t.Helper()
	p := m.GetHumanPlayer()
	for range 2 {
		p.AddUnit(units.MakeOverworldUnit(kind, x, y, plane))
	}
	m = roundTripFieldwork(t, m)
	p = m.GetHumanPlayer()
	s := p.FindStack(x, y, plane)
	if s == nil || s.Size() != 2 {
		t.Fatalf("missing pair on %v", plane)
	}
	p.SelectedStack = s
	s.EnableMovers()
	s.ToggleActive(s.Units()[0])
	before := s.Units()[1].GetMovesLeft(true)
	(&Game{Model: m}).doneSelection(p)
	m = roundTripFieldwork(t, m)
	loaded := m.GetHumanPlayer().FindStack(x, y, plane)
	if loaded == nil || loaded.Size() != 2 || !loaded.Units()[0].GetMovesLeft(true).IsZero() || before.IsZero() || !loaded.Units()[1].GetMovesLeft(true).Equals(before) {
		t.Fatalf("partial Done lost on %v", plane)
	}
}

package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestFloatingIslandCapacity(t *testing.T) {
	m, enemy, _ := raidWorld()
	p := m.GetHumanPlayer()
	z := data.PlaneArcanus
	world := m.GetMap(z)
	world.Map.Terrain[7][4], world.Map.Terrain[5][4] = 0, 0
	p.LiftFogSquare(6, 4, 1, z)
	armyMember(enemy, units.Trireme, 5)
	if p.CanSummonIsland(m, 5, 4, z) || p.CanSummonIsland(m, 6, 4, z) || !p.CanSummonIsland(m, 7, 4, z) {
		t.Fatal("enemy fleet, land or empty water misclassified")
	}
	ship := armyMember(p, units.Trireme, 7)
	p.FindStackByUnit(ship).CurrentPath = pathfinding.Path{{8, 4}}
	for range 7 {
		armyMember(p, units.Trireme, 7)
	}
	if !p.CanSummonIsland(m, 7, 4, z) {
		t.Fatal("one berth left on the square")
	}
	armyMember(p, units.Trireme, 7)
	if p.CanSummonIsland(m, 7, 4, z) {
		t.Fatal("nine ships in two formations already occupy the square")
	}
	if _, ok := ai.TileTarget(p, m, spellbook.Spell{Name: "Floating Island"}, func(int) int { return 0 }); ok {
		t.Fatal("rival picker should also respect split fleets")
	}
}

func TestEarthLoreSeamAndPoles(t *testing.T) {
	for _, cy := range []int{0, 10, 19} {
		g, w := navigationWorld()
		p := g.Model.Players[0]
		p.ArcanusFog = w.Fog
		w.Fog[1][cy] = data.FogTypeVisible
		g.applyTerrainMagic(p, spellbook.Spell{Name: "Earth Lore"}, terrainTarget{PlanePoint: data.PlanePoint{Y: cy}})
		for x, col := range w.Fog {
			for y, tile := range col {
				want := data.FogTypeUnexplored
				if (x < 7 || x >= 23) && y >= max(0, min(8, cy-6)) && y < max(12, min(20, cy+6)) {
					want = data.FogTypeExplored
				}
				if x == 1 && y == cy {
					want = data.FogTypeVisible
				}
				if tile != want {
					t.Fatalf("center %d, (%d,%d) got %d want %d", cy, x, y, tile, want)
				}
			}
		}
	}
}

func TestRemoteTerrainOrder(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	c := p.GetCities()[0]
	c.Plane = data.PlaneMyrror
	world := m.MyrrorMap
	g := &Game{Model: m, Events: make(chan GameEvent, 5)}
	s := spellbook.Spell{Name: "Transmute"}
	world.SetBonus(12, 2, data.BonusIronOre)
	g.doCastSpell(p, s)
	if world.GetBonusTile(12, 2) != data.BonusIronOre {
		t.Fatal("revealed unknown deposit")
	}
	p.ExploreFogSquare(0, 4, 2, c.Plane)
	g.doCastSpell(p, s)
	if world.GetBonusTile(12, 2) != data.BonusGoldOre || m.Plane != data.PlaneArcanus {
		t.Fatal("wrong plane or seam")
	}
	if _, ok := ai.TileTarget(p, m, s, nil); ok {
		t.Fatal("would undo own improvement")
	}
	for len(g.Events) > 0 {
		if _, ok := (<-g.Events).(*GameEventRefreshUI); !ok {
			t.Fatal("human input requested")
		}
	}
}

func TestWarpAndRepairNode(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	h := m.Players[0]
	g := &Game{Model: m}
	p.DeclareWar(h)
	node := func(x, n int) *maplib.ExtraMagicNode {
		v := &maplib.ExtraMagicNode{MeldingWizard: h, Zone: make([]image.Point, n)}
		m.MyrrorMap.ExtraMap[image.Pt(x, 5)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: v}
		return v
	}
	small, big, remote := node(1, 1), node(2, 5), node(10, 9)
	p.ExploreFogSquare(1, 5, 1, data.PlaneMyrror)
	g.doCastSpell(p, spellbook.Spell{Name: "Warp Node"})
	if !big.Warped || big.WarpedOwner != p || small.Warped || remote.Warped {
		t.Fatal("expected strongest known hostile node")
	}
	pos, ok := ai.TileTarget(h, m, spellbook.Spell{Name: "Disenchant True"}, nil)
	if !ok || pos.X != 2 || pos.Y != 5 || pos.Plane != data.PlaneMyrror {
		t.Fatal("failed to repair node", pos)
	}
}

func TestRivalTerrainAttackOffsets(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, p, _ := raidWorld()
		p.Wizard.Banner = data.BannerGreen
		h := m.GetHumanPlayer()
		p.DeclareWar(h)
		c := h.GetCities()[0]
		c.X, c.Y, c.Plane = 1, 1, plane
		w := m.GetMap(plane)
		try := func(name string, dx, dy, rolls int, want bool) {
			t.Helper()
			n := 0
			at, ok := ai.TileTarget(p, m, spellbook.Spell{Name: name}, func(int) int {
				n++
				if n%2 == 1 {
					return dx + 2
				}
				return dy + 2
			})
			if ok != want || n != rolls || ok && (at.X != c.X+dx || at.Y != c.Y+dy || at.Plane != plane) {
				t.Fatalf("%s %v offset %d,%d got %v, %t in %d rolls", name, plane, dx, dy, at, ok, n)
			}
		}
		try("Corruption", 0, 0, 0, false) // Unknown town.
		p.ExploreFogSquare(c.X, c.Y, 0, plane)
		try("Corruption", 0, 0, 0, false) // Old terrain knowledge only.
		p.RememberTown(c)
		for _, name := range []string{"Corruption", "Raise Volcano"} {
			try(name, 2, 2, 50, false)
			try(name, -2, 0, 50, false)
			try(name, -1, 0, 50, false)
			try(name, 0, -1, 50, false)
			try(name, 1, 1, 2, true) // Known town, unknown tile.
		}
		w.ExtraMap[image.Pt(2, 2)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: &maplib.ExtraMagicNode{}}
		try("Raise Volcano", 1, 1, 50, false)
		try("Corruption", 1, 1, 2, true)
		g := &Game{Model: m}
		g.applyTerrainMagic(p, spellbook.Spell{Name: "Corruption"}, terrainTarget{PlanePoint: data.PlanePoint{X: 2, Y: 2, Plane: plane}})
		if !w.HasMagicNode(2, 2) || !w.HasCorruption(2, 2) {
			t.Fatal("corruption should coexist with the node")
		}
		try("Corruption", 1, 1, 50, false)
	}
}

func spellTestTerrain() *terrain.TerrainData {
	ts := make([]terrain.TerrainTile, terrain.MyrrorStart*2)
	for i := range ts {
		ts[i] = terrain.TerrainTile{TileIndex: i, Tile: terrain.GetTile(i)}
	}
	return terrain.MakeTerrainData(nil, ts)
}

func TestChangeTerrainUnownedVolcano(t *testing.T) {
	td := spellTestTerrain()
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		for _, reload := range []bool{false, true} {
			m, _, _ := raidWorld()
			m.ArcanusMap.Data, m.MyrrorMap.Data = td, td
			m.GetMap(plane).Map.Terrain[3][5] = terrain.TileVolcano.Index(plane)
			if reload {
				m = roundTripFieldwork(t, m)
			}
			g := Game{Model: m}
			spell := spellbook.Spell{Name: "Change Terrain"}
			target := m.terrainTarget(spell, data.PlanePoint{X: 3, Y: 5, Plane: plane})
			g.applyTerrainMagic(m.GetHumanPlayer(), spell, target)
			check := func(world *maplib.Map) {
				t.Helper()
				if world.GetTile(3, 5).Tile.TerrainType() != terrain.Mountain || world.HasVolcano(3, 5) {
					t.Fatalf("%v (loaded %v): Change Terrain left a volcano", plane, reload)
				}
			}
			check(m.GetMap(plane))
			check(roundTripFieldwork(t, m).GetMap(plane))
		}
	}
}

func TestAttackTerrainAndCooling(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	h := m.Players[0]
	p.AwarePlayer(h)
	h.AwarePlayer(p)
	world := m.ArcanusMap
	world.Data = spellTestTerrain()
	g := &Game{Model: m}
	point := data.PlanePoint{X: 13, Y: 4}
	r, _ := p.GetDiplomaticRelation(h)
	before := r.VisibleRelation
	s := spellbook.Spell{Name: "Corruption"}
	g.applyTerrainMagic(h, s, m.terrainTarget(s, point))
	if !world.HasCorruption(13, 4) || r.VisibleRelation >= before {
		t.Fatal("missing damage or reaction across seam", before, r)
	}
	for range 100 {
		world.SetBonus(12, 3, data.BonusGem)
		world.SetVolcano(12, 3, h)
		if world.GetBonusTile(12, 3) != data.BonusNone {
			t.Fatal("deposit survived eruption")
		}
		world.RemoveVolcano(12, 3)
		if world.GetTile(12, 3).Tile.TerrainType() != terrain.Mountain || world.GetBonusTile(12, 3) != data.BonusNone {
			t.Fatal("cooled volcano")
		}
	}
}

func TestLoreFrameAndFog(t *testing.T) {
	for _, tc := range []image.Point{{0, 0}, {29, 19}, {10, 8}} {
		g, w := navigationWorld()
		p := g.Model.Players[0]
		p.ArcanusFog = w.Fog
		cam := g.Camera
		cam.X, cam.Y = tc.X+3, tc.Y
		w.Fog[tc.X][tc.Y] = data.FogTypeVisible
		w.Fog[(tc.X+1)%30][tc.Y] = data.FogTypeExplored
		v := &g.hd
		for level := hdMinZoom; level <= 12; level++ {
			v.setZoom(level)
			projected := v.project(cam, w.Map.Height())
			r := v.tileRect(projected, tc.X, tc.Y).Intersect(v.mapRect())
			for _, at := range []image.Point{r.Min, r.Max.Sub(image.Pt(1, 1))} {
				area := v.previewArea("Earth Lore", projected, w, at)
				if !area.ready || area.target != tc || area.unknown != 166 ||
					area.tiles.Min.X != tc.X-7 || area.tiles.Size() != image.Pt(14, 12) {
					t.Fatal(tc, level, at, area)
				}
				at.X = r.Max.X
				next := v.previewArea("Earth Lore", projected, w, at)
				if next.tiles != area.tiles.Add(image.Pt(1, 0)) {
					t.Fatal("frame did not follow cursor", level, area, next)
				}
			}
			if v.previewArea("Earth Lore", projected, w, v.mapRect().Max).ready {
				t.Fatal("sidebar confirmed a cast")
			}
		}
		g.applyTerrainMagic(p, spellbook.Spell{Name: "Earth Lore"}, terrainTarget{PlanePoint: data.PlanePoint{X: tc.X, Y: tc.Y}})
		projected := v.project(cam, w.Map.Height())
		at := v.tileRect(projected, tc.X, tc.Y).Intersect(v.mapRect()).Min
		if a := v.previewArea("Earth Lore", projected, w, at); a.ready || a.unknown != 0 {
			t.Fatal("duplicate reveal", tc, a)
		}
	}
}

func TestAreaSpellCenters(t *testing.T) {
	m, _, _ := raidWorld()
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		w := Overworld{Map: m.GetMap(plane), Fog: m.Players[0].GetFog(plane)}
		for _, fog := range []data.FogType{data.FogTypeUnexplored, data.FogTypeExplored, data.FogTypeVisible} {
			for _, y := range []int{0, w.Map.Height() - 1} {
				w.Fog[w.Map.Width()-1][y] = fog
				for _, x := range []int{-1, w.Map.Width() - 1, 2*w.Map.Width() - 1} {
					if !w.canAimArea("Earth Lore", x, y) ||
						w.canAimArea("Enchant Road", x, y) != (fog != data.FogTypeUnexplored) {
						t.Fatalf("plane %v, center (%d,%d), fog %v", plane, x, y, fog)
					}
				}
			}
		}
	}
}

func TestRoadPreviewMatchesWrappedCast(t *testing.T) {
	g, w := navigationWorld()
	m := g.Model.ArcanusMap
	v := &g.hd
	cam := v.project(g.Camera, m.Height())
	for x := range w.Fog {
		for y := range w.Fog[x] {
			w.Fog[x][y] = data.FogTypeExplored
		}
	}
	// The copy of column 29 left of column zero, at the north pole.
	cursor := v.tileRect(cam, -1, 0).Min.Add(image.Pt(2, 2))
	preview := func() areaPreview { return v.previewArea("Enchant Road", cam, w, cursor) }
	m.SetRoad(1, 2, true)
	m.SetRoad(2, 2, false)
	m.SetRoad(0, 3, false)
	if preview().ready {
		t.Fatal("only enchanted and out-of-area roads")
	}
	m.SetRoad(0, 1, false)
	m.SetRoad(27, 2, false)
	w.Fog[0][1] = data.FogTypeUnexplored
	a := preview()
	if !a.ready || a.unknown != 1 || a.tiles != image.Rect(-3, 0, 2, 3) || len(a.roads) != 1 || a.roads[0] != image.Pt(-3, 2) {
		t.Fatal("leaked or misplaced road", a)
	}
	w.Fog[29][0] = data.FogTypeUnexplored
	if preview().ready {
		t.Fatal("aimed at uncharted center")
	}
	w.Fog[29][0], w.Fog[0][1] = data.FogTypeVisible, data.FogTypeExplored
	if len(preview().roads) != 2 {
		t.Fatal("missing road")
	}
	g.applyTerrainMagic(g.Model.Players[0], spellbook.Spell{Name: "Enchant Road"}, terrainTarget{PlanePoint: data.PlanePoint{X: a.target.X, Y: a.target.Y}})
	for pos, extra := range m.ExtraMap {
		road := extra[maplib.ExtraKindRoad].(*maplib.ExtraRoad)
		if road.Enchanted != (pos.X != 2 && pos.Y != 3) {
			t.Fatal("cast did not match preview", pos)
		}
	}
	if preview().ready {
		t.Fatal("double cast")
	}
	if r := terrainSpellArea("Enchant Road", 0, 10, m.Height()); r.Size() != image.Pt(5, 5) {
		t.Fatal(r)
	}
}

// A shared corner counts for reactions even though it produces no food.
// Keep every city for the economic refresh, including those outside the
// original two-entry diplomacy list.
func TestTerrainTargetsInFoundingOrder(t *testing.T) {
	m, p, _ := raidWorld()
	h := m.GetHumanPlayer()
	home := h.GetCities()[0]
	other := p.GetCities()[0]
	h.RemoveCity(home)
	home.X, home.Y, home.Founded = 12, 6, 2
	h.AddCity(home)
	other.Founded = 1
	later := conquestTown(p, 2, false)
	p.RemoveCity(later)
	later.Y, later.Founded = 2, 3
	p.AddCity(later)
	remote := conquestTown(p, 0, false)
	p.RemoveCity(remote)
	remote.Y, remote.Plane = 4, data.PlaneMyrror
	p.AddCity(remote)
	pos := data.PlanePoint{X: 0, Y: 4}
	volcano := spellbook.Spell{Name: "Raise Volcano"}
	corruption := spellbook.Spell{Name: "Corruption"}
	got := m.terrainTarget(volcano, pos)
	if got.direct != other || got.reactions != 2 || len(got.nearby) != 3 || got.nearby[0] != other || got.nearby[1] != home || got.nearby[2] != later {
		t.Fatal("volcano town lookup", got)
	}
	home.Founded, other.Founded, later.Founded = 1, 2, 3
	got = m.terrainTarget(volcano, pos)
	if got.direct != nil || got.reactions != 1 || len(got.nearby) != 3 || got.nearby[0] != home {
		t.Fatal("volcano should stop at first nearby human town", got)
	}
	got = m.terrainTarget(corruption, pos)
	if got.direct != other || got.reactions != 2 || got.nearby[1] != other {
		t.Fatal("corruption stopped early", got)
	}
	other.Founded = 4
	got = m.terrainTarget(corruption, pos)
	if got.direct != other || got.reactions != 2 || got.nearby[2] != other {
		t.Fatal("third town still checks for wards", got)
	}
	if got = m.terrainTarget(corruption, data.PlanePoint{X: 14, Y: 4, Plane: data.PlaneMyrror}); got.direct != remote || got.reactions != 1 {
		t.Fatal("wrong side of a tower", got)
	}
}

func TestSharedTerrainDiplomacy(t *testing.T) {
	for _, tc := range []struct {
		name      string
		homeFirst bool
		want      int
	}{
		{"Raise Volcano", true, 0}, {"Raise Volcano", false, -50},
		{"Corruption", true, -25}, {"Corruption", false, -25},
	} {
		m, p, _ := raidWorld()
		g := &Game{Model: m, Events: make(chan GameEvent, 4)}
		h := m.GetHumanPlayer()
		p.Wizard.Banner = data.BannerGreen
		p.Personality = player.Ruthless
		p.AwarePlayer(h)
		h.AwarePlayer(p)
		r, _ := p.GetDiplomaticRelation(h)
		r.VisibleRelation = 0
		home := h.GetCities()[0]
		h.RemoveCity(home)
		home.X = 4
		h.AddCity(home)
		if !tc.homeFirst {
			home.Founded = 3
		}
		ts := make([]terrain.TerrainTile, terrain.MyrrorStart*2)
		for i := range ts {
			ts[i] = terrain.TerrainTile{TileIndex: i, Tile: terrain.GetTile(i)}
		}
		m.ArcanusMap.Data = terrain.MakeTerrainData(nil, ts)
		s := spellbook.Spell{Name: tc.name, Magic: data.ChaosMagic}
		g.doCastSpell(h, s)
		if len(g.Events) != 1 {
			t.Fatal("missing terrain choice", tc)
		}
		choice := (<-g.Events).(*GameEventSelectLocationForSpell)
		choice.SelectedFunc(nil, 2, 4)
		if r.VisibleRelation != tc.want {
			t.Fatal(tc, r.VisibleRelation)
		}
		if tc.name == "Corruption" && !m.ArcanusMap.HasCorruption(2, 4) || tc.name == "Raise Volcano" && m.ArcanusMap.GetTile(2, 4).Tile.TerrainType() != terrain.Volcano {
			t.Fatal("no effect", tc)
		}
	}
}

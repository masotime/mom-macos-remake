package maplib

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"image"
	"reflect"
	"testing"
)

func campaignTerrain() *terrain.TerrainData {
	ts := make([]terrain.TerrainTile, terrain.MyrrorStart*2)
	for i := range ts {
		ts[i] = terrain.TerrainTile{TileIndex: i, Tile: terrain.GetTile(i)}
	}
	return terrain.MakeTerrainData(nil, ts)
}

// A controlled stream catches extra dice in one biome shifting the next
// continent or plane. Stop before nodes, resources and coastal variants.
func TestWorldReliefAndClimate(t *testing.T) {
	seed := dice.Seed(7)
	a, b := worldTerrain(campaignTerrain(), 1, nil, seed.IntN)
	kinds := [...]terrain.TerrainType{terrain.Grass, terrain.Forest, terrain.Mountain, terrain.Hill, terrain.Desert, terrain.Swamp, terrain.Tundra}
	for _, test := range []struct {
		m    *Map
		want [len(kinds)]int
	}{
		{a, [len(kinds)]int{110, 158, 15, 57, 80, 9, 210}},
		{b, [len(kinds)]int{104, 186, 22, 62, 54, 17, 214}},
	} {
		counts := make(map[terrain.TerrainType]int)
		for _, col := range test.m.Map.Terrain {
			for _, index := range col {
				counts[terrain.GetTile(index).TerrainType()]++
			}
		}
		for i, kind := range kinds {
			if got := counts[kind]; got != test.want[i] {
				t.Errorf("%v %v squares = %d, want %d", test.m.Plane, kind, got, test.want[i])
			}
		}
	}
}

// Guard generation used to advance the stream between the two planes.
func TestNodePlacementBeforeGuardRolls(t *testing.T) {
	seed := dice.Seed(7)
	a, b := worldTerrain(campaignTerrain(), 1, nil, seed.IntN)
	nodes, towers := placeWorldSites(a, b, seed.IntN)
	for plane, sites := range nodes {
		counts := make(map[MagicNode]int)
		area := 0
		for _, site := range sites {
			counts[site.kind]++
			area += len(site.zone)
		}
		got := [4]int{counts[MagicNodeSorcery], counts[MagicNodeNature], counts[MagicNodeChaos], area}
		if want := [2][4]int{{9, 5, 2, 114}, {8, 3, 3, 196}}[plane]; got != want {
			t.Errorf("plane %d realms and area = %v, want %v", plane, got, want)
		}
	}
	if len(towers) != 6 || seed != 3876038086 {
		t.Errorf("after islands, got %d towers and seed %d", len(towers), seed)
	}
}

func TestWorldBudgets(t *testing.T) {
	td := campaignTerrain()
	for size, want := range []int{361, 481, 721} {
		relief := landRelief(size, dice.IntN)
		n := 0
		for _, col := range relief {
			for _, v := range col {
				if v > 0 {
					n++
				}
			}
		}
		if n != want {
			t.Fatal("land target", size, n)
		}
		a, b := GenerateWorlds(td, size, data.MagicSettingNormal, data.DifficultyAverage, nil)
		occupied := make(map[image.Point]bool)
		slots := [100]bool{}
		sites := 0
		for _, m := range []*Map{a, b} {
			if m.Width() != 60 || m.Height() != 40 {
				t.Fatal("dimensions", size, m.Width(), m.Height())
			}
			nodes, lo, hi := 16, 5, 10
			if m == b {
				nodes, lo, hi = 14, 10, 20
			}
			if len(m.GetMagicNodeLocations()) != nodes {
				t.Fatal("node count", m.Plane)
			}
			for _, p := range m.GetMagicNodeLocations() {
				node := m.GetMagicNode(p.X, p.Y)
				if len(node.Zone) < lo || len(node.Zone) > hi {
					t.Fatal("aura size")
				}
				for _, d := range node.Zone {
					if occupied[p.Add(d)] {
						t.Fatal("overlapping auras", p, d)
					}
					occupied[p.Add(d)] = true
				}
			}
			towers := 0
			for _, p := range m.GetEncounterLocations() {
				e := m.GetEncounter(p.X, p.Y)
				if e.Slot < 1 || e.Slot >= len(slots) || slots[e.Slot] {
					t.Fatal("invalid or duplicate encounter slot", e.Slot)
				}
				slots[e.Slot] = true
				if (e.Slot <= 12) != (e.Type == EncounterTypePlaneTower) || (e.Slot >= 13 && e.Slot <= 42) != (m.GetMagicNode(p.X, p.Y) != nil) {
					t.Fatal("wrong encounter block", e.Type, e.Slot)
				}
				if e.Type == EncounterTypePlaneTower {
					towers++
					if twin := a.GetEncounter(p.X, p.Y); twin == nil || e.Slot != twin.Slot+int(m.Plane)*6 || twin.Type != e.Type || !reflect.DeepEqual(e.Units, twin.Units) || !reflect.DeepEqual(e.Treasure, twin.Treasure) {
						t.Fatal("unmatched tower", p)
					}
					if m == b {
						viewer := &FakeWizard{}
						e.Scout(viewer, true)
						if a.GetEncounter(p.X, p.Y).ExploredBy.Contains(viewer) {
							t.Fatal("shared scouting info across planes", p)
						}
					}
				}
				sites++
			}
			if towers != 6 {
				t.Fatal("missing tower", towers)
			}
			m.FinishWorld(nil)
			deposits, land, rivers := 0, 0, 0
			for x := range m.Width() {
				for y := range m.Height() {
					p := image.Pt(x, y)
					if m.Map.Terrain[x][y] == terrain.TileLand.Index(m.Plane) {
						t.Fatalf("%v size %d: legacy grass placeholder at %v", m.Plane, size, p)
					}
					if !m.water(p) {
						land++
					}
					if m.baseType(p) == terrain.River {
						rivers++
					}
					if bonus := m.GetBonusTile(x, y); bonus != data.BonusNone {
						deposits++
						if m.GetEncounter(x, y) != nil || m.water(p) || (m == a && (bonus == data.BonusAdamantiumOre || bonus == data.BonusCrysxCrystal)) {
							t.Fatal("invalid bonus", m.Plane, p, bonus)
						}
					}
				}
			}
			t.Logf("size %d %v land including caps and islands %d, deposits %d, river tiles %d", size, m.Plane, land, deposits, rivers)
		}
		if sites != 99 {
			t.Fatal("expected 93 sites plus 6 second entrances", sites)
		}
	}
}

func TestDepositDice(t *testing.T) {
	for _, tc := range []struct {
		kind   terrain.TerrainType
		myrror bool
		bonus  data.BonusType
		want   int
	}{
		{terrain.Hill, false, data.BonusIronOre, 173},
		{terrain.Hill, true, data.BonusCoal, 52},
		{terrain.Mountain, false, data.BonusCoal, 143},
		{terrain.Mountain, true, data.BonusAdamantiumOre, 102},
		{terrain.Desert, false, data.BonusGem, 342},
		{terrain.Desert, true, data.BonusCrysxCrystal, 102},
	} {
		hits, draws := 0, 0
		for raw := range 512 {
			if rollDeposit(tc.kind, tc.myrror, func(n int) int {
				draws++
				return raw % n
			}) == tc.bonus {
				hits++
			}
		}
		if hits != tc.want || draws != 512 {
			t.Errorf("%v Myrror=%t %v: %d hits on %d draws, want %d on 512", tc.kind, tc.myrror, tc.bonus, hits, draws, tc.want)
		}
	}
}

func TestRiverMouthShoreBand(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := blankPlane(campaignTerrain(), plane, nil)
		grass := terrain.TileGrasslands1.Index(plane)
		for x := range m.Width() {
			for y := range m.Height() {
				m.Map.Terrain[x][y] = grass
			}
		}
		// From (5,5) south to (5,8), rerolling a forbidden turn north.
		run := func() bool {
			steps := []int{0, 0, 0, 0, 0, 2, 0, 1}
			return m.tryRiver(func(n int) int {
				if len(steps) == 0 || steps[0] >= n {
					t.Fatalf("%v unexpected river draw d%d, remaining %v", plane, n, steps)
				}
				v := steps[0]
				steps = steps[1:]
				return v
			})
		}
		for _, tile := range []int{0x62, 0xa1} {
			m.Map.Terrain[5][9] = terrain.GetTile(tile).Index(plane)
			if run() || m.Map.Terrain[5][5] != grass {
				t.Fatalf("%v accepted river beside shore %#x", plane, tile)
			}
		}
		m.Map.Terrain[5][9] = terrain.GetTile(0x61).Index(plane)
		if !run() || m.baseType(image.Pt(5, 8)) != terrain.River {
			t.Fatalf("%v rejected valid mouth", plane)
		}
	}
}

func TestStoredRiverAndOreSurviveGenerationChanges(t *testing.T) {
	// A small old map can have a river beside a shore variant which
	// the current generator would reject. Loading must preserve it.
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		td := campaignTerrain()
		old := terrain.MakeMap(9, 12)
		old.Terrain[5][4] = terrain.TileHills1.Index(plane)
		old.Terrain[6][4] = terrain.TileRiver0001.Index(plane)
		old.Terrain[7][4] = terrain.GetTile(0x62).Index(plane)
		original := ReconstructMap(SerializedMap{Map: old.Terrain, Width: 12, Height: 9}, td, nil, nil, plane)
		original.SetBonus(5, 4, data.BonusCoal)
		saved := SerializeMap(original)
		for pass := range 2 {
			m := ReconstructMap(saved, td, nil, nil, plane)
			if m.GetBonusTile(5, 4) != data.BonusCoal || m.baseType(image.Pt(6, 4)) != terrain.River || m.supportsRiverMouth(image.Pt(6, 4)) {
				t.Fatalf("%v pass %d changed a saved deposit or river mouth", plane, pass)
			}
			saved = SerializeMap(m)
		}
	}
}

func TestEnclosedLakeTradeWithoutPort(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := blankPlane(campaignTerrain(), plane, nil)
		last := m.Width() - 1
		for _, x := range []int{last, 0, 1} {
			for y := 1; y <= 3; y++ {
				m.Map.Terrain[x][y] = terrain.TileGrasslands1.Index(plane)
			}
		}
		for _, water := range []int{terrain.IndexLake, terrain.IndexLake1, terrain.IndexLake4, 0, 0x13} {
			m.Map.Terrain[last][2] = terrain.GetTile(water).Index(plane)
			if !m.IsWater(last, 2) || m.GetGoldBonus(0, 2) != 10 {
				t.Fatalf("lost water or trade on %v tile %#x", plane, water)
			}
			wantPort := water != terrain.IndexLake
			if m.OnShore(0, 2) != wantPort {
				t.Errorf("port on %v next to %#x, want %t", plane, water, wantPort)
			}
			m.Map.Terrain[0][2] = terrain.GetTile(terrain.IndexRiverMStart).Index(plane)
			river := m.GetTile(0, 2)
			if river.IsRiverMouth(m) != wantPort || m.GetGoldBonus(0, 2) != 30 {
				t.Errorf("river trade or mouth on %v next to %#x", plane, water)
			}
			m.Map.Terrain[0][2] = terrain.TileGrasslands1.Index(plane)
		}
	}
}

func TestTownRoadSlope(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := &Map{Map: terrain.MakeMap(12, 60), Plane: plane, ExtraMap: make(map[image.Point]map[ExtraKind]ExtraTile)}
		for _, col := range m.Map.Terrain {
			for y := range col {
				col[y] = terrain.TileGrasslands1.Index(plane)
			}
		}
		// The first half-step heads toward the second town. The low road
		// is blocked by sea, the high one has five land tiles.
		m.Map.Terrain[3][8] = terrain.TileOcean.Index(plane)
		towns := []image.Point{{2, 8}, {8, 5}}
		m.ConnectTowns(towns)
		if len(m.ExtraMap) != 5 || !m.ContainsRoad(3, 7) || !m.ContainsRoad(5, 6) || !m.ContainsRoad(7, 5) {
			t.Fatalf("plane %v: missing dry connection %v", plane, m.ExtraMap)
		}
		if m.ExtraMap[image.Pt(3, 7)][ExtraKindRoad].(*ExtraRoad).Enchanted != (plane == data.PlaneMyrror) {
			t.Fatal("wrong plane road type")
		}
		clear(m.ExtraMap)
		m.ConnectTowns([]image.Point{towns[1], towns[0]})
		if len(m.ExtraMap) != 0 {
			t.Fatal("reverse half-step should block the entire road")
		}
	}
}

func TestRealmBalanceUsesBothPlanes(t *testing.T) {
	for _, tc := range []struct {
		plane                     data.Plane
		first, size, quota, other int
	}{
		{data.PlaneArcanus, 0, 16, 6, 16},
		{data.PlaneMyrror, 16, 14, 3, 0},
	} {
		sites := make([]nodeSite, tc.size)
		for i := range sites {
			sites[i].kind = MagicNodeSorcery
		}
		sites[0].kind = MagicNodeChaos
		// Reject the other plane, an existing Chaos node and a repeat.
		draws := []int{tc.other, tc.first, tc.first + 1}
		for i := 1; i < 2*tc.quota; i++ {
			draws = append(draws, tc.first+i)
		}
		balanceNodeRealms(sites, tc.plane, func(n int) int {
			if n != 30 || len(draws) == 0 {
				t.Fatalf("%v unexpected roll d%d", tc.plane, n)
			}
			i := draws[0]
			draws = draws[1:]
			return i
		})
		if len(draws) != 0 {
			t.Fatalf("%v unused draws %v", tc.plane, draws)
		}
		for i, site := range sites {
			want := MagicNodeSorcery
			if i < tc.quota {
				want = MagicNodeChaos
			} else if i < 2*tc.quota {
				want = MagicNodeNature
			}
			if site.kind != want {
				t.Fatalf("%v site %d got %v want %v", tc.plane, i, site.kind, want)
			}
		}
	}
}

package maplib

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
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

func TestWorldBudgets(t *testing.T) {
	td := campaignTerrain()
	for size, want := range []int{361, 481, 721} {
		relief := landRelief(size)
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
				if e := m.GetEncounter(p.X, p.Y); e.Type == EncounterTypePlaneTower {
					towers++
					if twin := a.GetEncounter(p.X, p.Y); twin == nil || twin.Type != e.Type || !reflect.DeepEqual(e.Units, twin.Units) || !reflect.DeepEqual(e.Treasure, twin.Treasure) {
						t.Fatal("unmatched tower", p)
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

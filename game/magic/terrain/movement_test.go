package terrain

import "testing"

func TestLegacyGrassMovement(t *testing.T) {
	// Synthetic prices distinguish every travel mode. A constant one-move
	// exception would let ships cross land and ignore the other columns.
	td := TerrainData{movement: make([]moveCosts, MyrrorStart)}
	td.movement[IndexBugGrass] = moveCosts{Walking: 255, Forester: 255, Mountaineer: 255, Sailing: 255}
	td.movement[IndexGrass1] = moveCosts{Walking: 7, Forester: 5, Mountaineer: 9, Swimming: 3, Sailing: 255}
	// Pin the IDs written by old saves, independent of today's generator.
	for _, id := range []int{0x001, 0x2fb} {
		legacy := GetTile(id)
		if legacy.TerrainType() != Grass {
			t.Fatalf("legacy tile %#x no longer reports grass", id)
		}
		for flags := range 16 {
			cost := func(tile Tile) (int, bool) {
				return td.HalfMoves(tile, flags&1 != 0, flags&2 != 0, flags&4 != 0, flags&8 != 0)
			}
			want, allowed := cost(TileGrasslands1)
			if got, ok := cost(legacy); got != want || ok != allowed {
				t.Errorf("tile %#x flags %04b: legacy (%d, %t), grass (%d, %t)", id, flags, got, ok, want, allowed)
			}
		}
	}
}

// City trade counts sailable water. Ports require sea access. River
// mouths are water even when the upstream river itself is land.
func TestClassicWaterAccess(t *testing.T) {
	for index := range 2 * MyrrorStart {
		tile := GetTile(index)
		id := index % MyrrorStart
		river := id >= 0xb9 && id <= 0xc4 || id >= 0xe9 && id <= 0x102 || id >= 0x1d4 && id <= 0x1d8
		water := id == 0 || id >= 2 && id <= 0xa1 || id >= 0xc5 && id <= 0xe8 ||
			id >= 0x1c4 && id <= 0x1d3 || id >= 0x1d9 && id <= 0x259
		sea := water && id != 0x12 // enclosed lake
		if tile.IsRiver() != river || tile.IsWater() != water || tile.IsSea() != sea {
			t.Errorf("terrain %#x: river, water, sea = %t, %t, %t, want %t, %t, %t",
				index, tile.IsRiver(), tile.IsWater(), tile.IsSea(), river, water, sea)
		}
	}
}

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

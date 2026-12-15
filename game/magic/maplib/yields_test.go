package maplib

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// Check the DOS tile-number boundaries separately from the terrain class
// used to render the map. The two sets of shoreline outlets look similar.
func TestClassicTerrainYields(t *testing.T) {
	for index := range 2 * terrain.MyrrorStart {
		tile := FullTile{Tile: terrain.GetTile(index)}
		id := index % terrain.MyrrorStart
		halves, production, blessing := 0, 0, 0
		switch {
		case id == 1 || id == 0xa2 || id == 0xac || id == 0xad || id == 0xb4:
			halves = 3
		case id == 0xa3 || id == 0xb7 || id == 0xb8:
			halves, production, blessing = 1, 3, 3
		case id == 0xa9:
			halves, production, blessing = 5, 3, 3
		case id == 0xa8 || id >= 0xb9 && id <= 0x102 || id >= 0x1d4 && id <= 0x1d8:
			halves = 4
		case id >= 2 && id < 0xa2 || id >= 0x1c4 && id <= 0x258:
			halves = 1
		case id == 0xab || id >= 0x113 && id <= 0x123:
			halves, production = 1, 3
		case id == 0xa4 || id == 0xaa || id >= 0x103 && id <= 0x112:
			production = 5
		case id >= 0xae && id <= 0xb0 || id >= 0x124 && id <= 0x1c3:
			production = 3
		}
		if food := tile.FoodBonus().ToFloat(); food*2 != float64(halves) {
			t.Errorf("tile %#x gives %v food, expected %d half units", index, food, halves)
		}
		if tile.ProductionBonus(false) != production || tile.ProductionBonus(true) != production+blessing {
			t.Errorf("tile %#x production %d/%d, expected %d/%d", index, tile.ProductionBonus(false), tile.ProductionBonus(true), production, production+blessing)
		}
		tile.Extras = map[ExtraKind]ExtraTile{ExtraKindCorruption: nil}
		if !tile.FoodBonus().IsZero() || tile.ProductionBonus(true) != 0 {
			t.Fatalf("corrupted tile %#x retained a yield", index)
		}
	}
}

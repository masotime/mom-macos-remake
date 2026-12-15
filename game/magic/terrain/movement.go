package terrain

import (
	"encoding/binary"
	"fmt"

	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// The metadata is indexed by terrain variant, before the plane offset.
// Prices are half moves. Column zero isn't used by the game's planner.
type moveCosts struct{ Unused, Walking, Forester, Mountaineer, Swimming, Sailing uint8 }

func ReadCampaignTerrain(cache *lbx.LbxCache) (*TerrainData, error) {
	art, err := cache.GetLbxFile("terrain.lbx")
	if err != nil {
		return nil, err
	}
	t, err := ReadTerrainData(art)
	if err != nil {
		return nil, err
	}
	costs, err := cache.GetLbxFile("terrstat.lbx")
	if err != nil {
		return nil, err
	}
	r, err := costs.GetReader(0)
	if err != nil {
		return nil, err
	}
	var header struct{ Count, Size uint16 }
	if err = binary.Read(r, binary.LittleEndian, &header); err != nil {
		return nil, err
	}
	if header.Count < MyrrorStart || int(header.Size) != binary.Size(moveCosts{}) {
		return nil, fmt.Errorf("invalid terrain movement table (%d by %d)", header.Count, header.Size)
	}
	t.movement = make([]moveCosts, header.Count)
	if err = binary.Read(r, binary.LittleEndian, t.movement); err != nil {
		return nil, fmt.Errorf("reading terrain movement table: %w", err)
	}
	return t, nil
}

// HalfMoves is the cost before applying flying, roads, pathfinding or boarding.
func (t *TerrainData) HalfMoves(tile Tile, forester, mountaineer, swimming, sailing bool) (int, bool) {
	// The old cellular generator saved TileLand as grass, but its unused
	// movement row blocks walkers. Use the normal grass row on either
	// plane without changing the map or the serialized terrain ID.
	if tile.index == IndexBugGrass {
		tile = TileGrasslands1
	}
	if tile.index >= 0 && tile.index < len(t.movement) {
		row := t.movement[tile.index]
		price := row.Walking
		switch {
		case sailing:
			return int(row.Sailing), row.Sailing != 255
		case forester:
			price = row.Forester
		case mountaineer:
			price = row.Mountaineer
		}
		if swimming {
			price = min(price, row.Swimming)
		}
		return int(price), price != 255
	}
	// Synthetic maps and standalone editors can be built without archives.
	if tile.IsWater() {
		return 2, swimming || sailing
	}
	if sailing {
		return 0, false
	}
	switch tile.TerrainType() {
	case Grass:
		if mountaineer && !swimming {
			return 6, true
		}
	case Forest, NatureNode:
		if !forester {
			return 4, true
		}
	case River, Tundra:
		if !swimming {
			return 4, true
		}
	case Swamp, Volcano:
		if !swimming {
			return 6, true
		}
	case Hill:
		if !mountaineer {
			return 6, true
		}
	case Mountain, ChaosNode:
		if !mountaineer {
			return 8, true
		}
	}
	return 2, true
}

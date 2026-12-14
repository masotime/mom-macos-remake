package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func combatSite(world *maplib.Map, x, y int) *combat.BattleSite {
	site := &combat.BattleSite{Hills: world.GetTile(x, y).Tile.TerrainType() == terrain.Hill}
	for i := range site.Roads {
		// The 1.31 road sampler stops at both edges of the map.
		tx, ty := x+i%3-1, y+i/3-1
		if tx >= 0 && ty >= 0 && tx < world.Width() && ty < world.Height() {
			t := world.GetTile(tx, ty)
			site.Roads[i] = t.HasRoad()
		}
	}
	return site
}

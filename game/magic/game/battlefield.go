package game

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func combatSite(world *maplib.Map, x, y int) *combat.BattleSite {
	land := world.GetTile(x, y).Tile.TerrainType()
	site := &combat.BattleSite{Hills: land == terrain.Hill, Forest: land == terrain.Forest || land == terrain.NatureNode}
	if node := world.GetMagicNode(x, y); node != nil && node.Kind == maplib.MagicNodeNature {
		site.Forest, site.Hills = true, false
	}
	switch {
	case world.HasOpenTower(x, y):
		site.Location = "Tower"
	case world.GetEncounter(x, y) != nil:
		site.Location = world.GetEncounter(x, y).Type.Name()
	case world.HasMagicNode(x, y):
		site.Location = world.GetMagicNode(x, y).Kind.MagicType().String() + " Node"
	default:
		site.Location = fmt.Sprintf("%s  (%d, %d)", world.Plane, x, y)
	}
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

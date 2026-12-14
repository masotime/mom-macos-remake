package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"testing"
)

func TestCombatLandscape(t *testing.T) {
	model, _, _ := raidWorld()
	world := model.ArcanusMap
	g := &Game{Model: model}
	for _, test := range []struct {
		tile terrain.Tile
		want combat.CombatLandscape
	}{
		{terrain.TileOcean, combat.CombatLandscapeWater},
		{terrain.TileShore1_00001000, combat.CombatLandscapeWater},
		{terrain.TileLake, combat.CombatLandscapeWater},
		{terrain.TileVolcano, combat.CombatLandscapeMountain},
		{terrain.TileHills1, combat.CombatLandscapeGrass},
	} {
		world.Data.Tiles[0].Tile = test.tile
		world.Map.Terrain[1][1] = 0
		if got := g.GetCombatLandscape(1, 1, data.PlaneArcanus); got != test.want {
			t.Errorf("terrain %v got %v", test.tile.TerrainType(), got)
		}
	}
	for _, x := range []int{world.Width() - 1, 0, 1} {
		world.SetRoad(x, 1, x == 1)
	}
	site := combatSite(world, 0, 1)
	if site.Roads[3] || !site.Roads[4] || !site.Roads[5] || !combatSite(world, 1, 1).Hills {
		t.Fatalf("wrong approach %+v", site)
	}
}

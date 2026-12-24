package game

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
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

func TestBattlefieldForest(t *testing.T) {
	model, _, _ := raidWorld()
	world := model.ArcanusMap
	world.Map.Terrain[1][1] = 0
	for _, tile := range []terrain.Tile{terrain.TileForest1, terrain.TileNatureForest, terrain.TileGrasslands1, terrain.TileHills1} {
		world.Data.Tiles[0].Tile = tile
		site := combatSite(world, 1, 1)
		want := tile.TerrainType() == terrain.Forest || tile.TerrainType() == terrain.NatureNode
		if site.Forest != want {
			t.Errorf("forest for %v = %t", tile.TerrainType(), site.Forest)
		}
	}
	world.ExtraMap[image.Pt(1, 1)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: &maplib.ExtraMagicNode{Kind: maplib.MagicNodeNature}}
	if site := combatSite(world, 1, 1); !site.Forest || site.Hills {
		t.Errorf("nature site %+v", site)
	}
}

func TestBattleLocation(t *testing.T) {
	m, _, _ := raidWorld()
	world := m.ArcanusMap
	z := combat.ZoneType{}
	if z.Location() != "" {
		t.Fatal("invented a location for an arena match")
	}
	z.Site = combatSite(world, 3, 5)
	if z.Location() != "Arcanus  (3, 5)" {
		t.Fatal(z.Location())
	}
	world.ExtraMap[image.Pt(3, 5)] = map[maplib.ExtraKind]maplib.ExtraTile{
		maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Type: maplib.EncounterTypeAncientTemple},
	}
	z.Site = combatSite(world, 3, 5)
	if z.Location() != "Ancient Temple" {
		t.Fatal(z.Location())
	}
	z.City = &city.City{Name: "North Harbor"}
	if z.Location() != "North Harbor" {
		t.Fatal(z.Location())
	}
}

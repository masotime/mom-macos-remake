package main

import (
    "image"
    "testing"

    "github.com/kazzmir/master-of-magic/game/magic/city"
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/game"
    "github.com/kazzmir/master-of-magic/game/magic/maplib"
    "github.com/kazzmir/master-of-magic/game/magic/player"
    "github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestCityPlacementAcrossMapEdge(t *testing.T) {
    // Regression from a 50-wide Arcanus game. The capitals at (0,11)
    // and (49,12) were a single move apart on opposite sides of the seam.
    owner := &player.Player{Cities: make(map[data.PlanePoint]*city.City)}
    owner.AddCity(&city.City{X: 0, Y: 11, Plane: data.PlaneArcanus})
    owner.AddCity(&city.City{X: 8, Y: 11, Plane: data.PlaneMyrror})
    g := &game.Game{Model: &game.GameModel{
        ArcanusMap: &maplib.Map{
            Map: terrain.MakeMap(50, 50),
            Data: &terrain.TerrainData{Tiles: []terrain.TerrainTile{{Tile: terrain.TileGrasslands1}}},
        },
        Players: []*player.Player{owner},
    }}
    g.Model.ArcanusMap.CityProvider = g.Model
    // With no site over ten tiles away, use the most distant free site.
    area := game.CityValidArea{
        image.Pt(49, 12): true,
        image.Pt(8, 11): true,
        image.Pt(20, 11): false,
    }
    x, y := findCityLocation(g, data.PlaneArcanus, area)
    if x != 8 || y != 11 {
        t.Fatalf("got (%d,%d), wanted (8,11)", x, y)
    }
}

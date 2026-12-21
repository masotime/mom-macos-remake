package maplib

import (
	"image"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// Exercise a single visible tile. A summit just across the viewport
// boundary still needs to paint the near half of its slope.
func TestFoothillEdges(t *testing.T) {
	ground := []struct {
		tile terrain.Tile
		code float32
	}{
		{terrain.TileGrasslands1, 0}, {terrain.TileAllDesert2, 4},
		{terrain.TileForest2, 5}, {terrain.TileTundra, 6},
		{terrain.TileSwamp1, 7}, {terrain.TileOcean, 8}, {terrain.TileLake, 8},
		{terrain.TileShore1_00000001, 8}, {terrain.TileRiver0001, 9},
	}
	var mesh rangeMesh
	tiles := image.Rect(0, 1, 1, 2)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := Map{Map: terrain.MakeMap(3, 60), Plane: plane}
		for _, floor := range ground {
			for x := range m.Map.Terrain {
				for y := range m.Height() {
					m.Map.Terrain[x][y] = floor.tile.Index(plane)
				}
			}
			mesh.buildFoothills(&m, ebiten.GeoM{}, tiles, nil)
			if len(mesh.indices) != 0 {
				t.Fatal("unexpected slope on flat land")
			}
			for i, peak := range []terrain.Tile{terrain.TileHills1, terrain.TileMountain_1111, terrain.TileVolcano} {
				m.Map.Terrain[59][1] = peak.Index(plane)
				mesh.buildFoothills(&m, ebiten.GeoM{}, tiles, nil)
				if len(mesh.indices) != 12 || len(mesh.vertices) != 8 {
					t.Fatalf("%v %v and %v: missing half of the boundary", plane, peak, floor.tile)
				}
				nw, sw := mesh.vertices[0], mesh.vertices[4]
				if nw.Custom2 != float32(i+1) || sw.Custom0 != float32(i+1) ||
					nw.Custom0 != floor.code || nw.Custom1 != floor.code || nw.Custom3 != floor.code ||
					sw.Custom1 != floor.code || sw.Custom2 != floor.code || sw.Custom3 != floor.code {
					t.Fatalf("%v %v/%v: wrong surface codes at %v %v", plane, peak, floor.tile, nw, sw)
				}
				if nw.DstX != -.5 || nw.DstY != .5 || nw.ColorR != 59.5 || sw.DstY != 1.5 || mesh.vertices[7].ColorR != 60.5 {
					t.Fatal("misplaced slope across longitude zero")
				}
				var shifted ebiten.GeoM
				shifted.Translate(-60, 0)
				first := slices.Clone(mesh.vertices)
				mesh.buildFoothills(&m, shifted, tiles.Add(image.Pt(60, 0)), nil)
				if !slices.Equal(first, mesh.vertices) {
					t.Fatal("longitude shift moved the foothills")
				}
			}
		}
	}
}

func TestFoothillFogAndClimate(t *testing.T) {
	m := Map{Map: terrain.MakeMap(3, 3), Plane: data.PlaneMyrror}
	fog := make(data.FogMap, 3)
	for x := range m.Map.Terrain {
		fog[x] = make([]data.FogType, 3)
		for y := range m.Height() {
			fog[x][y] = data.FogTypeVisible
			m.Map.Terrain[x][y] = terrain.TileMountain1.Index(m.Plane)
		}
	}
	var mesh rangeMesh
	refresh := func() { mesh.buildFoothills(&m, ebiten.GeoM{}, image.Rect(1, 1, 2, 2), fog) }
	refresh()
	if len(mesh.indices) != 0 {
		t.Fatal("foothills inside solid mountains")
	}
	m.Map.Terrain[1][0] = terrain.TileTundra.Index(m.Plane)
	m.Map.Terrain[0][1] = terrain.TileAllDesert1.Index(m.Plane)
	fog[0][1] = data.FogTypeUnexplored
	refresh()
	before := slices.Clone(mesh.vertices)
	mask, links := m.reliefShape(1, 1, terrain.Mountain, fog)
	if mask != 6 || links != [4]float32{32, 2, 10, 0} || len(before) != 12 || before[0].Custom2 != -1 {
		t.Fatalf("unexpected fogged slopes %d %v %v", mask, links, before)
	}
	m.Map.Terrain[0][1] = terrain.TileVolcano.Index(m.Plane)
	refresh()
	if !slices.Equal(before, mesh.vertices) {
		t.Fatal("unseen edit changed slope")
	}
	fog[0][1] = data.FogTypeExplored
	refresh()
	if len(mesh.indices) != 12 || mesh.vertices[0].Custom2 != 3 {
		t.Fatal("revealing the volcano did not restore the mixed ridge")
	}
	m.Map.Terrain[0][1] = terrain.TileAllDesert1.Index(m.Plane)
	mask, links = m.reliefShape(1, 1, terrain.Mountain, fog)
	if mask != 6 || links != [4]float32{32, 2, 10, 16} {
		t.Fatalf("climate affected ridge connectivity: %d %v", mask, links)
	}
}

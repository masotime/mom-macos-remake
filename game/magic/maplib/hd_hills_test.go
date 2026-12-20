package maplib

import (
	"image"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestHillPatches(t *testing.T) {
	var layer hillLayer
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := &Map{Map: terrain.MakeMap(4, 4), Plane: plane}
		// All 16 corner masks, including both diagonal passes. Edit
		// the same grid in place as Map Studio does.
		for mask := range 16 {
			var want [4]float32
			for i := range 4 {
				tile := terrain.TileGrasslands1
				if mask&(1<<i) != 0 {
					tile, want[i] = terrain.TileHills_1111, 1
				}
				m.Map.Terrain[1+i%2][1+i/2] = tile.Index(plane)
			}
			layer.build(m, ebiten.GeoM{}, image.Rect(1, 1, 3, 3), nil)
			found := 0
			for i := 0; i < len(layer.vertices); i += 4 {
				v := layer.vertices[i]
				if v.DstX != 1.5 || v.DstY != 1.5 {
					continue
				}
				found++
				for _, corner := range layer.vertices[i : i+4] {
					if got := [4]float32{corner.Custom0, corner.Custom1, corner.Custom2, corner.Custom3}; got != want {
						t.Fatalf("%v mask %04b: got %v want %v", plane, mask, got, want)
					}
				}
			}
			if mask == 0 && len(layer.vertices) != 0 || mask != 0 && found != 1 {
				t.Fatalf("mask %04b drew %d patches at the junction", mask, found)
			}
		}
	}
}

func TestHillSeamAndExploration(t *testing.T) {
	for _, width := range []int{60, 200} {
		m := &Map{Map: terrain.MakeMap(3, width)}
		fog := make(data.FogMap, width)
		for x := range fog {
			fog[x] = make([]data.FogType, m.Height())
		}
		m.Map.Terrain[width-1][0] = terrain.TileHills1.Index(m.Plane)
		m.Map.Terrain[0][0] = terrain.TileHills1.Index(m.Plane)
		m.Map.Terrain[width-1][1] = terrain.TileMountain1.Index(m.Plane)
		m.Map.Terrain[0][1] = terrain.TileRiver0001.Index(m.Plane)
		var layer hillLayer
		draw := func(x int) {
			var geo ebiten.GeoM
			geo.Translate(-float64(x), 0)
			layer.build(m, geo, image.Rect(x-1, 0, x+1, 3), fog)
		}
		draw(0)
		if len(layer.indices) != 0 {
			t.Fatal("unexplored hills drew geometry")
		}
		fog[0][0] = data.FogTypeExplored
		draw(0)
		if len(layer.indices) != 24 || len(layer.vertices) != 16 || layer.vertices[8].Custom0 != 0 {
			t.Fatal("an unexplored neighbor changed a single hill")
		}
		fog[width-1][0], fog[width-1][1], fog[0][1] = data.FogTypeVisible, data.FogTypeExplored, data.FogTypeVisible
		draw(0)
		if len(layer.indices) != 36 || len(layer.vertices) != 24 {
			t.Fatal("adjacent hills must share two patches")
		}
		v := layer.vertices[16]
		if v.DstX != -.5 || v.ColorR != -.5 || layer.vertices[17].ColorR != .5 ||
			v.Custom0 != 1 || v.Custom1 != 1 || v.Custom2 != .5 || v.Custom3 != -.25 {
			t.Fatalf("bad four-way join at the meridian: %+v", v)
		}
		ref := slices.Clone(layer.vertices)
		for _, x := range []int{-width, width} {
			draw(x)
			if !slices.Equal(ref, layer.vertices) {
				t.Fatal("slopes shifted across the wrapping meridian")
			}
		}
	}
}

func TestHillLegacyExtent(t *testing.T) {
	m := &Map{Map: terrain.MakeMap(150, 200), Plane: data.PlaneMyrror}
	for _, column := range m.Map.Terrain {
		for y := range column {
			column[y] = terrain.TileHills1.Index(m.Plane)
		}
	}
	var h hillLayer
	h.build(m, ebiten.GeoM{}, image.Rect(0, 0, m.Width(), m.Height()), nil)
	n := (m.Height() + 1) * (m.Width() + 1)
	if len(h.indices) != n*6 || slices.Max(h.indices) != uint32(n*4-1) {
		t.Fatal("dense legacy plane truncated the hill mesh")
	}
	if h.vertices[0].DstY != 0 || h.vertices[0].ColorA != .5 || h.vertices[n*4-1].DstY != 150 || h.vertices[n*4-1].ColorA != .5 {
		t.Fatal("a hillside crossed the pole or lost its local texture coordinates")
	}
}

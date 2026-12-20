package maplib

import (
	"image"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestRidgeAtlas(t *testing.T) {
	// Check orientation and that all cells really are usable saddles.
	var masks [25]int
	var used [25]bool
	for mask, cells := range ridgeCells {
		if len(cells) == 0 {
			t.Fatalf("missing shape %04b", mask)
		}
		for _, cell := range cells {
			if cell < 0 || cell >= len(used) || used[cell] {
				t.Fatalf("bad cell %d for %04b", cell, mask)
			}
			masks[cell], used[cell] = mask, true
		}
	}
	for cell, mask := range masks {
		for i, d := range [...]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			p := image.Pt(cell%5, cell/5).Add(d)
			connected := p.In(image.Rect(0, 0, 5, 5)) && masks[p.X+5*p.Y]&(8>>((i+2)%4)) != 0
			if !used[cell] || (mask&(8>>i) != 0) != connected {
				t.Fatalf("cell %d, mask %04b does not match adjacent cell %v", cell, mask, p)
			}
		}
	}
}

func TestRangePatches(t *testing.T) {
	for _, pair := range [][2]terrain.Tile{
		{terrain.TileHills_1111, terrain.TileHills1},
		{terrain.TileForest2, terrain.TileForest3},
		{terrain.TileMountain_1111, terrain.TileMountain1},
		{terrain.TileSwamp2, terrain.TileSwamp1},
		{terrain.TileAllDesert2, terrain.TileAllDesert1},
	} {
		t.Run(pair[0].TerrainType().String(), func(t *testing.T) { testRangePatches(t, pair[0], pair[1]) })
	}
}

func testRangePatches(t *testing.T, center, neighbor terrain.Tile) {
	kind := center.TerrainType()
	var layer rangeLayer
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := &Map{Map: terrain.MakeMap(3, 3), Plane: plane}
		m.landscapeTexture()
		m.Map.Terrain[1][1] = center.Index(plane)
		// Edit live neighbors without touching the center's saved variant.
		// Start at NW and advance clockwise through all 256 neighborhoods.
		for mask := range 256 {
			for i, p := range [...]image.Point{{0, 0}, {1, 0}, {2, 0}, {2, 1}, {2, 2}, {1, 2}, {0, 2}, {0, 1}} {
				tile := terrain.TileGrasslands1
				if mask&(1<<i) != 0 {
					tile = neighbor
				}
				m.Map.Terrain[p.X][p.Y] = tile.Index(plane)
			}
			layer.build(m, ebiten.GeoM{}, image.Rect(1, 1, 2, 2), nil)
			batch := reliefMaterial(kind)
			if kind == terrain.Desert {
				batch = 0
			}
			mesh := &layer.meshes[batch]
			if len(mesh.indices) != 6 || len(mesh.vertices) != 4 {
				t.Fatal("expected one quad for the requested tile")
			}
			v := mesh.vertices[0]
			if int(v.SrcX) != reliefMaterial(kind) {
				t.Fatalf("wrong painting for %v: %v", kind, v.SrcX)
			}
			shape := (mask&2)<<2 | (mask&8)>>1 | (mask&32)>>4 | (mask&128)>>7
			cell := int(v.SrcY)
			if kind != terrain.Desert && !slices.Contains(ridgeCells[shape], cell) {
				t.Fatalf("%v neighbors %08b: cell %d, want shape %04b", plane, mask, cell, shape)
			}
			for i, got := range [...]float32{v.Custom0, v.Custom1, v.Custom2, v.Custom3} {
				want := float32(shape >> (3 - i) & 1)
				// Each corner needs both adjoining sides and the diagonal.
				corner := [...]int{0x83, 0x0e, 0x38, 0xe0}[i]
				if mask&corner == corner {
					want = 2
				}
				if got != want {
					t.Fatalf("%v neighbors %08b, side %d: got %v, want %v", plane, mask, i, got, want)
				}
			}
		}
	}
}

func TestHillSeamAndExploration(t *testing.T) {
	for _, width := range []int{60, 200} {
		m := &Map{Map: terrain.MakeMap(3, width)}
		m.landscapeTexture()
		fog := make(data.FogMap, width)
		for x := range fog {
			fog[x] = make([]data.FogType, m.Height())
		}
		m.Map.Terrain[width-1][0] = terrain.TileHills1.Index(m.Plane)
		m.Map.Terrain[0][0] = terrain.TileHills1.Index(m.Plane)
		m.Map.Terrain[width-1][1] = terrain.TileMountain1.Index(m.Plane)
		m.Map.Terrain[0][1] = terrain.TileRiver0001.Index(m.Plane)
		var layer rangeLayer
		draw := func(x int) {
			var geo ebiten.GeoM
			geo.Translate(-float64(x), 0)
			layer.build(m, geo, image.Rect(x-1, 0, x+1, 3), fog)
		}
		draw(0)
		if len(layer.meshes[0].indices)+len(layer.meshes[2].indices) != 0 {
			t.Fatal("unexplored hills drew geometry")
		}
		fog[0][0] = data.FogTypeExplored
		draw(0)
		if len(layer.meshes[0].indices) != 6 || len(layer.meshes[0].vertices) != 4 || layer.meshes[0].vertices[0].Custom3 != 0 {
			t.Fatal("an unexplored neighbor changed a single hill")
		}
		fog[width-1][0], fog[width-1][1], fog[0][1] = data.FogTypeVisible, data.FogTypeExplored, data.FogTypeVisible
		draw(0)
		if len(layer.meshes[0].indices) != 12 || len(layer.meshes[0].vertices) != 8 || len(layer.meshes[2].indices) != 6 || layer.meshes[2].vertices[0].Custom0 != 0 {
			t.Fatal("expected two explored hills across the seam")
		}
		v, w := layer.meshes[0].vertices[0], layer.meshes[0].vertices[4]
		if v.DstX != -1 || v.ColorR != float32(width-1) || layer.meshes[0].vertices[1].ColorR != float32(width) || w.DstX != 0 || w.ColorR != 0 ||
			v.Custom1 != 1 || w.Custom3 != 1 || v.Custom2 != 0 || w.Custom2 != 0 || v.Custom0 != 0 || w.Custom0 != 0 {
			t.Fatalf("bad join between %v and %v at the meridian", v, w)
		}
		ref := slices.Clone(layer.meshes[0].vertices)
		for _, x := range []int{-width, width} {
			draw(x)
			if !slices.Equal(ref, layer.meshes[0].vertices) {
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
	m.landscapeTexture()
	var h rangeLayer
	h.build(m, ebiten.GeoM{}, image.Rect(0, 0, m.Width(), m.Height()), nil)
	n := m.Height() * m.Width()
	if len(h.meshes[0].indices) != n*6 || slices.Max(h.meshes[0].indices) != uint32(n*4-1) {
		t.Fatal("dense legacy plane truncated the hill mesh")
	}
	if h.meshes[0].vertices[0].DstY != 0 || h.meshes[0].vertices[0].ColorA != 0 || h.meshes[0].vertices[n*4-1].DstY != 150 || h.meshes[0].vertices[n*4-1].ColorA != 1 {
		t.Fatal("a hillside crossed the pole or lost its local texture coordinates")
	}
}

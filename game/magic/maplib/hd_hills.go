package maplib

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

var hillShader = mapShader("hills")

type hillLayer struct {
	vertices []ebiten.Vertex
	indices  []uint32
}

// Same bit order as terrain.makeHillTile (NESW). Both paintings use
// the same layout. Every path in the sheet joins its neighbor, so the
// shader can borrow an uninterrupted saddle for any shared edge.
var hillCells = [16][]int{
	0b0000: {7, 15, 17},
	0b0001: {12},
	0b0010: {8},
	0b0011: {4},
	0b0100: {20},
	0b0101: {2, 3, 21, 22},
	0b0110: {0},
	0b0111: {1},
	0b1000: {16},
	0b1001: {24},
	0b1010: {9, 13, 14, 18, 19},
	0b1011: {6},
	0b1100: {10},
	0b1101: {23},
	0b1110: {5},
	0b1111: {11},
}

// Use the live terrain, even when an edit or an old save leaves an
// unrelated orientation encoded in the tile ID. A diagonal never
// opens an edge. It only fills the inside of a solid 2x2 hill block.
func (m *Map) hillShape(x, y int, fog data.FogMap) (int, [4]float32) {
	sides := [...]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	var links [4]float32
	mask := 0
	for i, side := range sides {
		if m.knownLandform(x+side.X, y+side.Y, fog) == terrain.Hill {
			links[i] = 1
			mask |= 8 >> i
		}
	}
	// 2 marks a shared corner preceding that edge (NW, NE, SE, SW).
	for i, side := range sides {
		prev := (i + 3) % 4
		if links[i] != 0 && links[prev] != 0 {
			corner := side.Add(sides[prev])
			if m.knownLandform(x+corner.X, y+corner.Y, fog) == terrain.Hill {
				links[i] = 2
			}
		}
	}
	cells := hillCells[mask]
	if len(cells) == 1 {
		return cells[0], links
	}
	return cells[m.brushIndex(x, y, len(cells))], links
}

// Exactly one quad per known hill. Keep local, wrapped world and
// painting coordinates separate at both the map seam and the poles.
func (h *hillLayer) build(m *Map, geo ebiten.GeoM, tiles image.Rectangle, fog data.FogMap) {
	h.vertices = h.vertices[:0]
	h.indices = h.indices[:0]
	for y := tiles.Min.Y; y < tiles.Max.Y; y++ {
		for x := tiles.Min.X; x < tiles.Max.X; x++ {
			if m.knownLandform(x, y, fog) != terrain.Hill {
				continue
			}
			wx := m.WrapX(x)
			cell, links := m.hillShape(wx, y, fog)
			vertex := func(u, v int) ebiten.Vertex {
				dx, dy := geo.Apply(float64(x+u), float64(y+v))
				return ebiten.Vertex{
					DstX: float32(dx), DstY: float32(dy),
					SrcX: float32(cell%5 + u), SrcY: float32(cell/5 + v),
					ColorR: float32(wx + u), ColorG: float32(y + v),
					ColorB: float32(u), ColorA: float32(v),
					Custom0: links[0], Custom1: links[1], Custom2: links[2], Custom3: links[3],
				}
			}
			n := uint32(len(h.vertices))
			h.vertices = append(h.vertices, vertex(0, 0), vertex(1, 0), vertex(0, 1), vertex(1, 1))
			h.indices = append(h.indices, n, n+1, n+2, n+1, n+2, n+3)
		}
	}
}

func (h *hillLayer) draw(dst *ebiten.Image, geo ebiten.GeoM, m *Map, tiles image.Rectangle, fog data.FogMap, noise *ebiten.Image, region *hdart.Region) {
	h.build(m, geo, tiles, fog)
	if len(h.indices) == 0 {
		return
	}
	op := ebiten.DrawTrianglesShaderOptions{
		Images:   [4]*ebiten.Image{noise, region.Slopes, region.HillAtlas},
		Uniforms: map[string]any{"WorldWidth": float32(m.Width())},
	}
	dst.DrawTrianglesShader32(h.vertices, h.indices, hillShader(), &op)
}

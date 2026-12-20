package maplib

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

var hillShader = mapShader("hills")

type hillLayer struct {
	vertices []ebiten.Vertex
	indices  []uint32
}

// Positive samples raise the hillside. Negative samples reserve room
// for beaches and narrow river channels. A hidden neighbor contributes
// exactly as much as flat ground, irrespective of what lies under fog.
func (m *Map) hillSample(x, y int, fog data.FogMap) float32 {
	if y < 0 || y >= m.Height() {
		return 0
	}
	x = m.WrapX(x)
	if fog != nil && fog.GetFog(x, y) == data.FogTypeUnexplored {
		return 0
	}
	switch terrain.GetTile(m.Map.Terrain[x][y]).TerrainType() {
	case terrain.Hill:
		return 1
	case terrain.Mountain:
		return .5
	case terrain.Shore, terrain.Ocean, terrain.Lake:
		return -1
	case terrain.River:
		return -.25
	}
	return 0
}

// Span tile centers, so a border between hills runs through the middle
// of a patch of continuous ground. Only submit patches touching a hill.
// Adjacent patches agree on both endpoints of every shared edge.
func (h *hillLayer) build(m *Map, geo ebiten.GeoM, tiles image.Rectangle, fog data.FogMap) {
	h.vertices = h.vertices[:0]
	h.indices = h.indices[:0]
	for y := tiles.Min.Y; y <= tiles.Max.Y; y++ {
		top, bottom := 0., 1.
		if y == 0 {
			top = .5
		}
		if y == m.Height() {
			bottom = .5
		}
		a, c := m.hillSample(tiles.Min.X-1, y-1, fog), m.hillSample(tiles.Min.X-1, y, fog)
		for x := tiles.Min.X; x <= tiles.Max.X; x++ {
			b, d := m.hillSample(x, y-1, fog), m.hillSample(x, y, fog)
			if max(a, b, c, d) == 1 {
				// Keep one unbroken longitude across the entire patch,
				// even when it straddles the wrapping meridian.
				west := float64(m.WrapX(x)) - .5
				vertex := func(u, v float64) ebiten.Vertex {
					ty := float64(y) - .5 + v
					dx, dy := geo.Apply(float64(x)-.5+u, ty)
					return ebiten.Vertex{
						DstX: float32(dx), DstY: float32(dy),
						ColorR: float32(west + u), ColorG: float32(ty),
						ColorB: float32(u), ColorA: float32(v),
						Custom0: a, Custom1: b, Custom2: c, Custom3: d,
					}
				}
				n := uint32(len(h.vertices))
				h.vertices = append(h.vertices, vertex(0, top), vertex(1, top), vertex(0, bottom), vertex(1, bottom))
				h.indices = append(h.indices, n, n+1, n+2, n+1, n+2, n+3)
			}
			a, c = b, d
		}
	}
}

func (h *hillLayer) draw(dst *ebiten.Image, geo ebiten.GeoM, m *Map, tiles image.Rectangle, fog data.FogMap, noise, slopes *ebiten.Image, myrror float32) {
	h.build(m, geo, tiles, fog)
	if len(h.indices) == 0 {
		return
	}
	op := ebiten.DrawTrianglesShaderOptions{
		Images:   [4]*ebiten.Image{noise, slopes},
		Uniforms: map[string]any{"WorldWidth": float32(m.Width()), "OtherPlane": myrror},
	}
	dst.DrawTrianglesShader32(h.vertices, h.indices, hillShader(), &op)
}

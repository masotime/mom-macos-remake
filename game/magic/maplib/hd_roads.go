package maplib

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

var trackShader = mapShader("track")

// Clockwise from north, matching the road and corruption shaders.
var clockwiseNeighbors = [8]image.Point{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}

// Each arm meets the adjacent road at the halfway point. A settlement
// needs a longer approach because it doesn't paint an outgoing arm.
func (road *ExtraRoad) links() (bits uint16) {
	for d, offset := range clockwiseNeighbors {
		x, y := road.Map.WrapX(road.X+offset.X), road.Y+offset.Y
		if road.Map.ContainsRoad(x, y) {
			bits |= 1 << d
		} else if cities := road.Map.CityProvider; cities != nil && cities.ContainsCity(x, y, road.Map.Plane) {
			bits |= 0x101 << d
		}
	}
	return
}

func (road *ExtraRoad) paintRoad(dst *ebiten.Image, geo ebiten.GeoM, x, y float64, tick uint64) {
	routes := road.links()
	magic := float32(0)
	if road.Enchanted {
		magic = 1
	}
	extent := .61
	if routes > 255 {
		extent = .89
	}
	corner := func(dx, dy float64) ebiten.Vertex {
		px, py := geo.Apply(x+dx, y+dy)
		return ebiten.Vertex{
			DstX: float32(px), DstY: float32(py), SrcX: float32(dx), SrcY: float32(dy),
			ColorR: float32(road.X), ColorG: float32(road.Y), ColorA: 1,
			Custom0: float32(routes), Custom1: magic,
			Custom2: 1 / float32(geo.Element(0, 0)), Custom3: float32(tick%360000) / 24,
		}
	}
	v := [4]ebiten.Vertex{corner(-extent, -extent), corner(extent, -extent), corner(-extent, extent), corner(extent, extent)}
	dst.DrawTrianglesShader(v[:], []uint16{0, 1, 2, 1, 2, 3}, trackShader(), nil)
}

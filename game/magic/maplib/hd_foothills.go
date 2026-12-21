package maplib

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

var foothillShader = mapShader("foothills")

// Ground below a slope. Share codes 1–3 with highland. A hidden tile has
// no material and cuts off the transition on the known side of the fog.
func footMaterial(kind terrain.TerrainType) int {
	switch kind {
	case terrain.Unknown:
		return -1
	case terrain.Desert:
		return 4
	case terrain.Forest:
		return 5
	case terrain.Tundra:
		return 6
	case terrain.Swamp:
		return 7
	case terrain.Ocean, terrain.Shore, terrain.Lake:
		return 8
	case terrain.River:
		return 9
	}
	return highland(kind)
}

// Straddle the actual boundary. The four corners of a patch are tile
// centers in NW, NE, SW, SE order, with the same projection on both sides
// of longitude zero. Include a half tile of margin for a summit just off
// screen. There is no extra geometry inside ranges or out on the plains.
func (mesh *rangeMesh) buildFoothills(m *Map, geo ebiten.GeoM, tiles image.Rectangle, fog data.FogMap) {
	mesh.reset()
	// Landscape.site clamps the last half-tile at both poles. Match
	// that geometry so a coastal range never spills into the sea.
	sample := func(x, y int) int { return footMaterial(m.knownLandform(x, max(0, min(y, m.Height()-1)), fog)) }
	elevated := func(k int) bool { return 1 <= k && k <= 3 }
	for y := tiles.Min.Y - 1; y < tiles.Max.Y; y++ {
		nw, sw := sample(tiles.Min.X-1, y), sample(tiles.Min.X-1, y+1)
		for x := tiles.Min.X - 1; x < tiles.Max.X; x++ {
			ne, se := sample(x+1, y), sample(x+1, y+1)
			high := elevated(nw)
			if high != elevated(ne) || high != elevated(sw) || high != elevated(se) {
				ids := [4]float32{float32(nw), float32(ne), float32(sw), float32(se)}
				mesh.add(geo, float64(x)+.5, float64(y)+.5, float64(m.WrapX(x))+.5, 0, 0, ids)
			}
			nw, sw = ne, se
		}
	}
}

func (mesh *rangeMesh) drawFoothills(dst *ebiten.Image, geo ebiten.GeoM, m *Map, tiles image.Rectangle, fog data.FogMap, art *landscapeArt, region *hdart.Region) {
	mesh.buildFoothills(m, geo, tiles, fog)
	if len(mesh.indices) > 0 {
		op := terrainPaint(m, art, region)
		op.Uniforms["WorldHeight"] = float32(m.Height())
		dst.DrawTrianglesShader32(mesh.vertices, mesh.indices, foothillShader(), &op)
	}
}

package maplib

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

var rangeShader = mapShader("ranges")

// One batch per relief painting. Dunes only use Ground, so they share
// the forest batch. The batches cover disjoint tiles. Snowdrifts and
// nodes go above the terrain.
type rangeLayer struct {
	meshes  [rangeDesert]rangeMesh
	details []reliefDetail
}

type reliefDetail struct {
	x, y int
	kind terrain.TerrainType
}

type rangeMesh struct {
	vertices []ebiten.Vertex
	indices  []uint32
}

// Same bit order as terrain.makeHillTile (NESW). All directional sheets use
// the same layout. Every path in the sheet joins its neighbor, so the
// shader can borrow an uninterrupted saddle for any shared edge.
var ridgeCells = [16][]int{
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

func (m *Map) knownLandform(x, y int, fog data.FogMap) terrain.TerrainType {
	if y < 0 || y >= m.Height() || fog != nil && fog.GetFog(m.WrapX(x), y) == data.FogTypeUnexplored {
		return terrain.Unknown
	}
	return m.landform(x, y)
}

// The first five slots match hdart.Region.Ranges. Desert uses a
// continuous painting only. Keep these in sync with ranges.kage.
const (
	rangeHill = iota
	rangeForest
	rangeMountain
	rangeSwamp
	rangeVolcano
	rangeDesert
)

func reliefMaterial(kind terrain.TerrainType) int {
	switch kind {
	case terrain.Hill:
		return rangeHill
	case terrain.Forest:
		return rangeForest
	case terrain.Mountain:
		return rangeMountain
	case terrain.Swamp:
		return rangeSwamp
	case terrain.Volcano:
		return rangeVolcano
	case terrain.Desert:
		return rangeDesert
	default:
		return -1
	}
}

// Hills, mountains and volcanoes share a ridgeline. Each side of
// a pass needs the other side's rock type to paint the same slope.
func highland(kind terrain.TerrainType) int {
	switch kind {
	case terrain.Hill:
		return 1
	case terrain.Mountain:
		return 2
	case terrain.Volcano:
		return 3
	}
	return 0
}

// Use the live terrain, even when an edit or an old save leaves an
// unrelated orientation encoded in the tile ID. A diagonal never
// opens an edge. It only fills the inside of a solid 2x2 block.
func (m *Map) reliefShape(x, y int, kind terrain.TerrainType, fog data.FogMap) (int, [4]float32) {
	sides := [...]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	elevated := highland(kind) != 0
	link := func(other terrain.TerrainType) float32 {
		if elevated {
			return float32(highland(other))
		}
		if kind == other {
			return 1
		}
		return 0
	}
	var links [4]float32
	mask := 0
	for i, side := range sides {
		other := m.knownLandform(x+side.X, y+side.Y, fog)
		links[i] = link(other)
		if links[i] != 0 {
			mask |= 8 >> i
		} else if kind == terrain.Hill || kind == terrain.Mountain {
			// Open sides can change the color of the painted grass on a
			// slope. Keep these codes out of the actual connectivity mask.
			switch other {
			case terrain.Desert:
				links[i] = 16
			case terrain.Tundra:
				links[i] = 32
			}
		}
	}
	// Pack two 2-bit codes per edge, side first, then the preceding
	// corner (NW, NE, SE, SW). Zero means absent or hidden.
	for i, side := range sides {
		prev := (i + 3) % 4
		if mask&(8>>i) != 0 && mask&(8>>prev) != 0 {
			corner := side.Add(sides[prev])
			links[i] += 4 * link(m.knownLandform(x+corner.X, y+corner.Y, fog))
		}
	}
	return mask, links
}

func (m *Map) ridgeCell(x, y, mask int) int {
	cells := ridgeCells[mask]
	if len(cells) == 1 {
		return cells[0]
	}
	return cells[m.brushIndex(x, y, len(cells))]
}

// Resolve the visible rectangle once, including any repeated longitudes.
func (layer *rangeLayer) build(m *Map, geo ebiten.GeoM, tiles image.Rectangle, fog data.FogMap) {
	for i := range layer.meshes {
		layer.meshes[i].reset()
	}
	layer.details = layer.details[:0]
	for y := tiles.Min.Y; y < tiles.Max.Y; y++ {
		for x := tiles.Min.X; x < tiles.Max.X; x++ {
			kind := m.knownLandform(x, y, fog)
			switch kind {
			case terrain.Tundra, terrain.NatureNode, terrain.SorceryNode, terrain.ChaosNode:
				layer.details = append(layer.details, reliefDetail{x: x, y: y, kind: kind})
				continue
			}
			material := reliefMaterial(kind)
			if material < 0 {
				continue
			}
			wx := m.WrapX(x)
			mask, links := m.reliefShape(wx, y, kind, fog)
			batch, cell := material, 0
			switch material {
			case rangeVolcano:
				// The summit stays visible even inside a solid block.
				cell = m.brushIndex(wx, y, 9)
			case rangeDesert:
				batch = rangeForest
			default:
				cell = m.ridgeCell(wx, y, mask)
			}
			layer.meshes[batch].add(geo, float64(x), float64(y), float64(wx), material, cell, links)
		}
	}
}

func (mesh *rangeMesh) reset() {
	mesh.vertices = mesh.vertices[:0]
	mesh.indices = mesh.indices[:0]
}

// Keep local, wrapped world and painting coordinates separate. The east
// edge of the last tile interpolates to width, then restarts at zero.
func (mesh *rangeMesh) add(geo ebiten.GeoM, x, y, wx float64, material, cell int, links [4]float32) {
	vertex := func(u, v float64) ebiten.Vertex {
		dx, dy := geo.Apply(x+u, y+v)
		return ebiten.Vertex{
			DstX: float32(dx), DstY: float32(dy),
			SrcX: float32(material), SrcY: float32(cell),
			ColorR: float32(wx + u), ColorG: float32(y + v),
			ColorB: float32(u), ColorA: float32(v),
			Custom0: links[0], Custom1: links[1], Custom2: links[2], Custom3: links[3],
		}
	}
	n := uint32(len(mesh.vertices))
	mesh.vertices = append(mesh.vertices, vertex(0, 0), vertex(1, 0), vertex(0, 1), vertex(1, 1))
	mesh.indices = append(mesh.indices, n, n+1, n+2, n+1, n+2, n+3)
}

// Both the ridge paintings and the ground between them use the same
// scale, lighting and wrapped field of texture coordinates.
func terrainPaint(m *Map, art *landscapeArt, region *hdart.Region) ebiten.DrawTrianglesShaderOptions {
	other := float32(0)
	if m.Plane == data.PlaneMyrror {
		other = 1
	}
	return ebiten.DrawTrianglesShaderOptions{
		Images:   [4]*ebiten.Image{art.variation, region.Ground, region.Foothills, region.Passes},
		Uniforms: map[string]any{"WorldWidth": float32(m.Width()), "OtherPlane": other},
	}
}

func (layer *rangeLayer) draw(dst *ebiten.Image, geo ebiten.GeoM, m *Map, tiles image.Rectangle, fog data.FogMap, art *landscapeArt, region *hdart.Region) {
	layer.build(m, geo, tiles, fog)
	op := terrainPaint(m, art, region)
	for i, sheet := range region.Ranges {
		mesh := &layer.meshes[i]
		if len(mesh.indices) == 0 {
			continue
		}
		// Each batch needs either the continuous hillside or a
		// quadrant of Ground, leaving the fourth sampler for Passes.
		op.Images[1] = region.Ground
		if i == rangeHill {
			op.Images[1] = region.Slopes
		}
		op.Images[2] = sheet
		dst.DrawTrianglesShader32(mesh.vertices, mesh.indices, rangeShader(), &op)
	}
	for _, detail := range layer.details {
		art.drawRelief(dst, geo, m, region, detail)
	}
}

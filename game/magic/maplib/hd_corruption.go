package maplib

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

var corruptionShader = mapShader("corruption")

// A shader cannot sample its own render target. Pack just the affected
// rectangles into a reusable texture, then copy those pixels back as one
// batch. No framebuffer readback or full-screen filter is needed.
type corruptionLayer struct {
	tiles    []image.Point
	sheet    *ebiten.Image
	vertices []ebiten.Vertex
	indices  []uint32
}

// Only join damage the player knows about. Otherwise the shape of a
// visible edge could disclose an unexplored square across the seam.
func (m *Map) corruptionLinks(p image.Point, fog data.FogMap) uint8 {
	var links uint8
	for i, d := range clockwiseNeighbors {
		x, y := m.WrapX(p.X+d.X), p.Y+d.Y
		if (fog == nil || fog.GetFog(x, y) != data.FogTypeUnexplored) && m.HasCorruption(x, y) {
			links |= 1 << i
		}
	}
	return links
}

func (c *corruptionLayer) draw(dst *ebiten.Image, geo ebiten.GeoM, m *Map, fog data.FogMap, noise *ebiten.Image) {
	if len(c.tiles) == 0 {
		return
	}
	// All landscape projections are axis aligned. Round adjacent edges
	// together and keep local coordinates when an inset crops a tile.
	project := func(p image.Point) image.Point {
		x, y := geo.Apply(float64(p.X), float64(p.Y))
		return image.Pt(int(math.Round(x)), int(math.Round(y)))
	}
	cell := image.Pt(int(math.Ceil(geo.Element(0, 0))), int(math.Ceil(geo.Element(1, 1))))
	if cell.X <= 0 || cell.Y <= 0 {
		return
	}
	// Leave one pixel for a half-pixel edge rounded in opposite directions.
	cell = cell.Add(image.Pt(1, 1))
	if c.sheet == nil || cell.X > c.sheet.Bounds().Dx() || cell.Y > c.sheet.Bounds().Dy() {
		n := max(512, cell.X, cell.Y)
		c.sheet = ebiten.NewImage(n, n)
	}
	cols := c.sheet.Bounds().Dx() / cell.X
	capacity := cols * (c.sheet.Bounds().Dy() / cell.Y)
	across := float32(max(1, math.Round(.38*float64(m.Width()))) / float64(m.Width()))
	op := ebiten.DrawTrianglesShaderOptions{Blend: ebiten.BlendCopy, Images: [4]*ebiten.Image{dst, noise}}
	for tiles := c.tiles; len(tiles) > 0; {
		n := min(len(tiles), capacity)
		c.vertices = c.vertices[:0]
		c.indices = c.indices[:0]
		for i, p := range tiles[:n] {
			tile := image.Rectangle{Min: project(p), Max: project(p.Add(image.Pt(1, 1)))}
			b := tile.Intersect(dst.Bounds())
			if b.Empty() {
				continue
			}
			offset := image.Pt(i%cols*cell.X, i/cols*cell.Y).Sub(b.Min)
			links := m.corruptionLinks(p, fog)
			wx := m.WrapX(p.X)
			var resource float32
			if m.ExtraMap[image.Pt(wx, p.Y)][ExtraKindBonus] != nil {
				resource = 1
			}
			corner := func(x, y int) ebiten.Vertex {
				return ebiten.Vertex{
					DstX: float32(x + offset.X), DstY: float32(y + offset.Y), SrcX: float32(x), SrcY: float32(y),
					ColorR:  float32(wx) + float32(x-tile.Min.X)/float32(tile.Dx()),
					ColorG:  float32(p.Y) + float32(y-tile.Min.Y)/float32(tile.Dy()),
					Custom0: float32(links), Custom1: across, Custom2: resource,
				}
			}
			k := uint32(len(c.vertices))
			c.vertices = append(c.vertices, corner(b.Min.X, b.Min.Y), corner(b.Max.X, b.Min.Y), corner(b.Min.X, b.Max.Y), corner(b.Max.X, b.Max.Y))
			c.indices = append(c.indices, k, k+1, k+2, k+1, k+2, k+3)
		}
		tiles = tiles[n:]
		if len(c.indices) == 0 {
			continue
		}
		c.sheet.DrawTrianglesShader32(c.vertices, c.indices, corruptionShader(), &op)
		for i := range c.vertices {
			v := &c.vertices[i]
			v.DstX, v.SrcX = v.SrcX, v.DstX
			v.DstY, v.SrcY = v.SrcY, v.DstY
			v.ColorR, v.ColorG, v.ColorB, v.ColorA = 1, 1, 1, 1
		}
		dst.DrawTriangles32(c.vertices, c.indices, c.sheet, &ebiten.DrawTrianglesOptions{Blend: ebiten.BlendCopy})
	}
}

package maplib

import (
	"image"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// Each site holds land coverage, elevation and moisture. Keep the fourth
// channel opaque while uploading to the GPU. No painted symbols at this scale.
func planetSite(kind terrain.TerrainType) color.RGBA {
	switch kind {
	case terrain.Ocean:
		return color.RGBA{0, 0, 110, 255}
	case terrain.Shore, terrain.Lake:
		return color.RGBA{0, 29, 138, 255}
	case terrain.River:
		return color.RGBA{255, 46, 188, 255}
	case terrain.Desert:
		return color.RGBA{255, 78, 0, 255}
	case terrain.Tundra:
		return color.RGBA{255, 69, 255, 255}
	case terrain.Forest, terrain.NatureNode:
		return color.RGBA{255, 107, 200, 255}
	case terrain.Hill, terrain.SorceryNode:
		return color.RGBA{255, 163, 112, 255}
	case terrain.Mountain, terrain.Volcano, terrain.ChaosNode:
		return color.RGBA{255, 255, 116, 255}
	case terrain.Swamp:
		return color.RGBA{255, 49, 185, 255}
	default:
		return color.RGBA{255, 72, 121, 255}
	}
}

var orbitalShader = sync.OnceValue(func() *ebiten.Shader {
	code, err := landscapeAssets.ReadFile("hdart/planet.kage")
	if err != nil {
		panic(err)
	}
	effect, err := ebiten.NewShader(code)
	if err != nil {
		panic(err)
	}
	return effect
})

// DrawPlanet builds the rotating end screen's equirectangular relief. This
// smooth interpolation is independent of the playable shore and its hit test.
func (m *Map) DrawPlanet(dst *ebiten.Image) {
	m.drawPlanet(dst, orbitalShader())
}

func (m *Map) drawPlanet(dst *ebiten.Image, shader *ebiten.Shader) {
	w, h := m.Width(), m.Height()
	grid := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			grid.SetRGBA(x, y, planetSite(m.landform(x, y)))
		}
	}
	fields := ebiten.NewImageFromImage(grid)
	defer fields.Deallocate()
	noise := getLandscape().variation
	other := float32(0)
	if m.Plane == data.PlaneMyrror {
		other = 1
	}
	op := ebiten.DrawTrianglesShaderOptions{
		Images:   [4]*ebiten.Image{fields, noise},
		Uniforms: map[string]any{"OtherPlane": other},
	}
	x, y := float32(dst.Bounds().Dx()), float32(dst.Bounds().Dy())
	vertices := []ebiten.Vertex{
		{},
		{DstX: x, SrcX: float32(w)},
		{DstY: y, SrcY: float32(h)},
		{DstX: x, DstY: y, SrcX: float32(w), SrcY: float32(h)},
	}
	dst.DrawTrianglesShader(vertices, []uint16{0, 1, 2, 1, 2, 3}, shader, &op)
}

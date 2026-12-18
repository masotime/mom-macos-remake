package skin

import (
	_ "embed"
	"image"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed brazier.kage
var brazierSource []byte

var brazierShader = sync.OnceValue(func() *ebiten.Shader {
	s, err := ebiten.NewShader(brazierSource)
	if err != nil {
		panic(err)
	}
	return s
})

const fireLoop = 12 * 60

// DrawChamber keeps both bowls, the brass and their reflections in plate
// coordinates. The summoning panel and the wider ceremony crop differently.
func DrawChamber(dst *ebiten.Image, viewport image.Rectangle, tick int) {
	plate := Chamber()
	w, h := plate.Bounds().Dx(), plate.Bounds().Dy()
	k := max(float64(viewport.Dx())/float64(w), float64(viewport.Dy())/float64(h))
	x := float64(viewport.Min.X) + (float64(viewport.Dx())-float64(w)*k)/2
	y := float64(viewport.Min.Y) + (float64(viewport.Dy())-float64(h)*k)/2
	panel := dst.SubImage(viewport).(*ebiten.Image)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x, y)
	panel.DrawImage(plate, &op)

	// Clip to the side aisles. Leave the central circle and the windows
	// in the linear-filtered pass above.
	var flame ebiten.DrawRectShaderOptions
	flame.GeoM = op.GeoM
	flame.Images[0] = plate
	flame.Uniforms = map[string]any{"Cycle": float32(max(0, tick)%fireLoop) / fireLoop}
	for _, side := range []image.Rectangle{image.Rect(0, 188, 365, h), image.Rect(1266, 188, w, h)} {
		r := image.Rect(int(math.Floor(x+k*float64(side.Min.X))), int(math.Floor(y+k*float64(side.Min.Y))),
			int(math.Ceil(x+k*float64(side.Max.X))), viewport.Max.Y).Intersect(panel.Bounds())
		if !r.Empty() {
			panel.SubImage(r).(*ebiten.Image).DrawRectShader(w, h, brazierShader(), &flame)
		}
	}
}

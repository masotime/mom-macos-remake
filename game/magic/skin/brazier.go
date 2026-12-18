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

//go:embed candles.kage
var candleSource []byte

func fireShader(source []byte) func() *ebiten.Shader {
	return sync.OnceValue(func() *ebiten.Shader {
		s, err := ebiten.NewShader(source)
		if err != nil {
			panic(err)
		}
		return s
	})
}

var brazierShader = fireShader(brazierSource)
var candleShader = fireShader(candleSource)

const fireLoop = 12 * 60

// DrawChamber keeps both bowls, the brass and their reflections in plate
// coordinates. The summoning panel and the wider ceremony crop differently.
func DrawChamber(dst *ebiten.Image, viewport image.Rectangle, tick int) {
	plate := Chamber()
	w, h := plate.Bounds().Dx(), plate.Bounds().Dy()
	lightRoom(dst, plate, viewport, tick, 1, brazierShader(),
		image.Rect(0, 188, 365, h), image.Rect(1266, 188, w, h))
}

// DrawLaboratory keeps the three wicks attached to the table and bookcase
// through the study camera and the darker, wider banishment framing.
func DrawLaboratory(dst *ebiten.Image, viewport image.Rectangle, tick int, light float32) {
	lightRoom(dst, Laboratory(), viewport, tick, light, candleShader(),
		image.Rect(126, 317, 320, 573), image.Rect(1423, 215, 1585, 487))
}

func lightRoom(dst, plate *ebiten.Image, viewport image.Rectangle, tick int, light float32, shader *ebiten.Shader, areas ...image.Rectangle) {
	w, h := plate.Bounds().Dx(), plate.Bounds().Dy()
	k := max(float64(viewport.Dx())/float64(w), float64(viewport.Dy())/float64(h))
	x := float64(viewport.Min.X) + (float64(viewport.Dx())-float64(w)*k)/2
	y := float64(viewport.Min.Y) + (float64(viewport.Dy())-float64(h)*k)/2
	panel := dst.SubImage(viewport).(*ebiten.Image)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleAlpha(light)
	panel.DrawImage(plate, &op)

	// Clip to the side aisles. Leave the central circle and the windows
	// in the linear-filtered pass above.
	var flame ebiten.DrawRectShaderOptions
	flame.GeoM = op.GeoM
	flame.ColorScale.Scale(light, light, light, 1)
	flame.Images[0] = plate
	flame.Uniforms = map[string]any{"Cycle": float32(max(0, tick)%fireLoop) / fireLoop}
	for _, side := range areas {
		r := image.Rect(int(math.Floor(x+k*float64(side.Min.X))), int(math.Floor(y+k*float64(side.Min.Y))),
			int(math.Ceil(x+k*float64(side.Max.X))), int(math.Ceil(y+k*float64(side.Max.Y)))).Intersect(panel.Bounds())
		if !r.Empty() {
			panel.SubImage(r).(*ebiten.Image).DrawRectShader(w, h, shader, &flame)
		}
	}
}

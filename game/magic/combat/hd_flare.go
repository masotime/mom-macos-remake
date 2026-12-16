package combat

import (
	_ "embed"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed hd_flare.kage
var flareSource []byte

var flareShader = sync.OnceValue(func() *ebiten.Shader {
	s, err := ebiten.NewShader(flareSource)
	if err != nil {
		panic(err)
	}
	return s
})

func (g radiance) flare(id int, hue color.NRGBA, life, width, height float64) {
	w, h := width*g.scale, height*g.scale
	var op ebiten.DrawRectShaderOptions
	op.GeoM.Scale(w/256, h/256)
	op.GeoM.Translate(g.x-w/2, g.y-h/2)
	op.Uniforms = map[string]any{
		"Kind": float32(id), "Life": float32(life),
		"Light": []float32{float32(hue.R) / 255, float32(hue.G) / 255, float32(hue.B) / 255},
	}
	g.dst.DrawRectShader(256, 256, flareShader(), &op)
}

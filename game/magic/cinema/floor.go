package cinema

import (
	_ "embed"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

//go:embed floor.kage
var occlusion []byte

var floor = sync.OnceValue(func() *ebiten.Shader {
	s, err := ebiten.NewShader(occlusion)
	if err != nil {
		panic(err)
	}
	return s
})

// Contact follows the animated hem. The source has a transparent lower
// margin for the soft edge. The boots stay planted until the ascent.
func Contact(dst, figure *ebiten.Image, x, y, width, height, weight float64) {
	if weight <= 0 {
		return
	}
	w, h := figure.Bounds().Dx(), figure.Bounds().Dy()
	op := ebiten.DrawRectShaderOptions{}
	op.Images[0] = figure
	op.GeoM.Scale(width/float64(w), height/float64(h))
	op.GeoM.Translate(x, y)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	op.Uniforms = map[string]any{"Weight": float32(weight)}
	dst.DrawRectShader(w, h, floor(), &op)
}

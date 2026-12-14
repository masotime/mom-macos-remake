package skin

import (
	_ "embed"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// These effects are evaluated for each output pixel, including during zoom.
// A ribbon is the quadrilateral between two floor points and the same two
// points at the requested height. Phase is continuous across adjacent edges.
type Phenomenon int

const (
	Firewall Phenomenon = iota
	ShadowWall
	Quagmire
	CloudBank
	Cyclone
	Rift
	ShadowSky
)

//go:embed weather.kage
var weatherSource []byte

var weatherShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(weatherSource)
	if err != nil {
		panic(err)
	}
	return shader
})

func Atmosphere(dst *ebiten.Image, kind Phenomenon, ax, ay, bx, by, height, phase float64, tick uint64, opacity float32) {
	if opacity <= 0 || height <= 0 || bx <= ax {
		return
	}
	const side = 256
	var op ebiten.DrawRectShaderOptions
	op.GeoM.SetElement(0, 0, (bx-ax)/side)
	op.GeoM.SetElement(1, 0, (by-ay)/side)
	op.GeoM.SetElement(1, 1, height/side)
	op.GeoM.Translate(ax, ay-height)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	op.Uniforms = map[string]any{
		"Clock":   float32(tick%360000) / 60,
		"Phase":   float32(phase),
		"Kind":    float32(kind),
		"Opacity": opacity,
	}
	dst.DrawRectShader(side, side, weatherShader(), &op)
}

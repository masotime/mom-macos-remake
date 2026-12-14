package maplib

import (
	"image"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func mapShader(name string) func() *ebiten.Shader {
	return sync.OnceValue(func() *ebiten.Shader {
		code, err := landscapeAssets.ReadFile("hdart/" + name + ".kage")
		if err != nil {
			panic(err)
		}
		shader, err := ebiten.NewShader(code)
		if err != nil {
			panic(err)
		}
		return shader
	})
}

var influenceShader = mapShader("node")

// The small central highlights use a brighter version of each banner.
// Distinguish the guardian's gold ring from a corrupted node's violet spiral.
func nodeLight(banner data.BannerType) [3]float32 {
	switch banner {
	case data.BannerGreen:
		return [3]float32{.09, 1, .29}
	case data.BannerBlue:
		return [3]float32{.13, .48, 1}
	case data.BannerRed:
		return [3]float32{1, .11, .09}
	case data.BannerPurple:
		return [3]float32{.83, .17, 1}
	case data.BannerYellow:
		return [3]float32{1, .87, .055}
	}
	return [3]float32{1, .55, .24}
}

func (node *ExtraMagicNode) drawInfluence(dst *ebiten.Image, geo ebiten.GeoM, tick uint64, w, h int) {
	if node.MeldingWizard == nil {
		return
	}
	banner := nodeLight(node.MeldingWizard.GetBanner())
	warped, guardian := float32(0), float32(0)
	if node.Warped {
		warped = 1
	}
	if node.GuardianSpiritMeld {
		guardian = 1
	}
	var op ebiten.DrawRectShaderOptions
	op.Uniforms = map[string]any{"Clock": float32(tick%360000) / 60, "Banner": banner[:], "Guardian": guardian, "Warped": warped}
	for i, p := range node.Zone {
		heart := float32(0)
		if p == (image.Point{}) {
			heart = 1
		}
		op.Uniforms["Heart"] = heart
		op.Uniforms["Phase"] = float32(i) * 2.39996
		op.GeoM.Reset()
		op.GeoM.Scale(float64(w)/128, float64(h)/128)
		op.GeoM.Translate(float64(p.X*w), float64(p.Y*h))
		op.GeoM.Concat(geo)
		op.GeoM = scale.ScaleGeom(op.GeoM)
		dst.DrawRectShader(128, 128, influenceShader(), &op)
	}
}

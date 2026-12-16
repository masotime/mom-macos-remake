package maplib

import (
	"image"
	"math"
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

// Unclaimed sites glow in their realm's color. Once melded, every square
// including the landmark uses the owner's banner, even after Warp Node.
func (node *ExtraMagicNode) lightColor() [3]float32 {
	if node.MeldingWizard == nil {
		switch node.Kind {
		case MagicNodeNature:
			return [3]float32{.32, 1, .13}
		case MagicNodeSorcery:
			return [3]float32{.04, .79, 1}
		case MagicNodeChaos:
			return [3]float32{1, .25, .025}
		}
		return [3]float32{1, 1, 1}
	}
	switch node.MeldingWizard.GetBanner() {
	case data.BannerGreen:
		return [3]float32{.035, 1, .19}
	case data.BannerBlue:
		return [3]float32{.06, .42, 1}
	case data.BannerRed:
		return [3]float32{1, .045, .025}
	case data.BannerPurple:
		return [3]float32{.83, .09, 1}
	case data.BannerYellow:
		return [3]float32{1, .84, .02}
	}
	return [3]float32{1, .55, .24}
}

// The footprint belongs to the map and is independent of the camera. Use
// its shape to stagger nearby nodes without advancing the game's RNG.
func (node *ExtraMagicNode) lights(draw func(offset image.Point, phase float32)) {
	seed := uint32(node.Kind)
	for _, p := range node.Zone {
		seed = seed*31 + uint32(5*p.X+p.Y+13)
	}
	phase := float32(seed%997) * (2 * math.Pi / 997)
	draw(image.Point{}, phase)
	if node.MeldingWizard == nil {
		return
	}
	for _, p := range node.Zone {
		if p != (image.Point{}) {
			phase += 2.39996 // golden angle in radians
			draw(p, phase)
		}
	}
}

func (node *ExtraMagicNode) drawInfluence(dst *ebiten.Image, geo ebiten.GeoM, tick uint64, w, h int) {
	hue := node.lightColor()
	warped, guardian, wild := float32(0), float32(0), float32(0)
	if node.MeldingWizard == nil {
		wild = 1
	}
	if node.Warped {
		warped = 1
	}
	if node.GuardianSpiritMeld {
		guardian = 1
	}
	var op ebiten.DrawRectShaderOptions
	// All frequencies in the shader complete whole cycles in 20 seconds.
	op.Uniforms = map[string]any{
		"Cycle": float32(tick%1200) * (2 * math.Pi / 1200), "Hue": hue[:],
		"Guardian": guardian, "Warped": warped, "Wild": wild,
	}
	node.lights(func(p image.Point, phase float32) {
		heart := float32(0)
		if p == (image.Point{}) {
			heart = 1
		}
		op.Uniforms["Heart"] = heart
		op.Uniforms["Phase"] = phase
		op.GeoM.Reset()
		op.GeoM.Scale(float64(w)/128, float64(h)/128)
		op.GeoM.Translate(float64(p.X*w), float64(p.Y*h))
		op.GeoM.Concat(geo)
		op.GeoM = scale.ScaleGeom(op.GeoM)
		dst.DrawRectShader(128, 128, influenceShader(), &op)
	})
}

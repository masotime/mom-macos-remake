package combat

import (
	_ "embed"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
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

// A status effect rises above the figures, fading with the animation.
// Use the same illustration the player chose in the spellbook.
func (g radiance) sigil(name string, hue color.NRGBA, t float64) {
	alpha := math.Sin(math.Pi * t)
	sign := g.at(0, -11-6*t)
	sign.flare(-1, hue, t, 24, 24)
	d := int(math.Round(13 * g.scale * (.88 + .12*alpha)))
	x, y := int(math.Round(sign.x)), int(math.Round(sign.y))
	box := image.Rect(x-d/2, y-d/2, x+(d+1)/2, y+(d+1)/2)
	skin.CoverPixels(g.dst, skin.Charm(name, nil), box, float32(math.Sqrt(alpha)))
}

// A CMBTFX entry identifies one spell. Effects with shared timings
// in SPEC-FX use the spell name on the projectile instead.
var impactSigils = map[int]string{
	2: "Warp Wood", 4: "Disintegrate", 6: "Life Drain", 8: "Possession", 10: "Dispel Evil",
	12: "Petrify", 16: "Psionic Blast", 17: "Vertigo", 19: "Banish", 20: "Confusion", 21: "Mind Storm", 26: "Dispel Magic",
}

func (g radiance) orbit(hue color.NRGBA, t, alpha float64, id int) {
	// Follow two opposing arcs around a target. Change the elevation
	// for descending, draining, mental and ascending spells.
	for i := range 2 {
		phase := float64(i)*math.Pi + 8*t
		for n := range 26 {
			u := float64(n) / 26
			a := phase - 1.6*u
			r := math.Sin(t*math.Pi)*11 + 1
			y := .38 * r * math.Sin(a)
			switch id {
			case 6, 19:
				y -= 17 * t
			case 12, 2:
				y += 9 * t
			case 16, 17, 20, 21:
				y -= 7 + .39*float64(n)*math.Cos(a)
			}
			p := g.at(math.Cos(a)*r, y)
			p.orb(.73*(1-.8*u), luminous(hue, alpha*(1-u)))
			if n == 0 {
				p.star(1.9, hue, t, alpha)
			}
		}
	}
}

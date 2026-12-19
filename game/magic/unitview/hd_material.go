package unitview

import (
	_ "embed"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

//go:embed hd_material.kage
var materialSource []byte

type armament struct {
	ink                     color.NRGBA
	blade, bow, rock, armor *ebiten.Image
}

// Bake the metal into each icon once, before shrinking it for the card.
// The lighter rose label stays legible against the dark green panel.
var armaments = sync.OnceValue(func() map[data.WeaponBonus]armament {
	shader, err := ebiten.NewShader(materialSource)
	if err != nil {
		panic(err)
	}
	result := make(map[data.WeaponBonus]armament)
	for w, ink := range map[data.WeaponBonus]color.NRGBA{
		data.WeaponMagic:      {255, 192, 68, 255},
		data.WeaponMythril:    {255, 255, 255, 255},
		data.WeaponAdamantium: {255, 132, 181, 255},
	} {
		tint := []float32{1, float32(ink.G) / 255, float32(ink.B) / 255}
		glow := float32(1.65)
		switch w {
		case data.WeaponMagic:
			glow = 0
		case data.WeaponAdamantium:
			tint = []float32{1, .18, .56}
		}
		cast := func(src *ebiten.Image) *ebiten.Image {
			w, h := src.Bounds().Dx(), src.Bounds().Dy()
			dst := ebiten.NewImage(w, h)
			var op ebiten.DrawRectShaderOptions
			op.Images[0] = src
			op.Uniforms = map[string]any{"Tint": tint, "Glow": glow}
			dst.DrawRectShader(w, h, shader, &op)
			return dst
		}
		result[w] = armament{ink, cast(skin.Symbol(units.WeaponName(w) + " Weapon")), cast(skin.Badge(skin.Bow)), cast(skin.Symbol("Rock")), cast(skin.Badge(skin.Armor))}
	}
	return result
})

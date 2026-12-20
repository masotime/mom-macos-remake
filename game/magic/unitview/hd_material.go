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

// Match the four masks in hd_material.kage. Zero composites the result.
const (
	blade float32 = iota + 1
	arrowhead
	boulder
	shieldRim
)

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
		glow := float32(1.7)
		switch w {
		case data.WeaponMagic:
			glow = 0
		case data.WeaponAdamantium:
			tint = []float32{1, .18, .56}
		}
		cast := func(part float32, src *ebiten.Image) *ebiten.Image {
			w, h := src.Bounds().Dx(), src.Bounds().Dy()
			dst := ebiten.NewImage(w, h)
			var op ebiten.DrawRectShaderOptions
			op.Images[0] = src
			strength := glow
			if glow > 0 {
				mask := ebiten.NewImage(w, h)
				defer mask.Deallocate()
				op.Uniforms = map[string]any{"Part": part}
				mask.DrawRectShader(w, h, shader, &op)
				op.Images[1] = mask
				if part == arrowhead {
					// A few pixels of steel have to read at recruitment size.
					strength *= 1.55
				}
			}
			op.Uniforms = map[string]any{"Tint": tint, "Glow": strength}
			dst.DrawRectShader(w, h, shader, &op)
			return dst
		}
		result[w] = armament{
			ink:   ink,
			blade: cast(blade, skin.Symbol(units.WeaponName(w)+" Weapon")),
			bow:   cast(arrowhead, skin.Badge(skin.Bow)),
			rock:  cast(boulder, skin.Symbol("Rock")),
			armor: cast(shieldRim, skin.Badge(skin.Armor)),
		}
	}
	return result
})

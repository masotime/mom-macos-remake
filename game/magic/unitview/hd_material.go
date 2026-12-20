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

// Use the classic blue, white and pink cues. Keep the names lighter than
// the aura so they stay legible against the dark green panel.
var finishes = map[data.WeaponBonus]struct {
	ink  color.NRGBA
	tint [3]float32
}{
	data.WeaponMagic:      {color.NRGBA{117, 198, 255, 255}, [3]float32{.045, .54, 1}},
	data.WeaponMythril:    {color.NRGBA{255, 255, 255, 255}, [3]float32{1, 1, 1}},
	data.WeaponAdamantium: {color.NRGBA{255, 132, 181, 255}, [3]float32{1, .045, .555}},
}

// Bake the metal into each icon once, before shrinking it for the card.
var armaments = sync.OnceValue(func() map[data.WeaponBonus]armament {
	shader, err := ebiten.NewShader(materialSource)
	if err != nil {
		panic(err)
	}
	defer shader.Deallocate()
	// Only the swords have different paintings for each material.
	masks := make(map[*ebiten.Image]*ebiten.Image)
	result := make(map[data.WeaponBonus]armament)
	for w, finish := range finishes {
		cast := func(part float32, src *ebiten.Image) *ebiten.Image {
			w, h := src.Bounds().Dx(), src.Bounds().Dy()
			var op ebiten.DrawRectShaderOptions
			op.Images[0] = src
			if masks[src] == nil {
				mask := ebiten.NewImage(w, h)
				op.Uniforms = map[string]any{"Part": part}
				mask.DrawRectShader(w, h, shader, &op)
				masks[src] = mask
			}
			op.Images[1] = masks[src]
			strength := float32(1)
			if part == arrowhead {
				// A few pixels of steel have to read at recruitment size.
				strength = 2
			}
			op.Uniforms = map[string]any{"Tint": finish.tint[:], "Glow": strength}
			dst := ebiten.NewImage(w, h)
			dst.DrawRectShader(w, h, shader, &op)
			return dst
		}
		result[w] = armament{
			ink:   finish.ink,
			blade: cast(blade, skin.Symbol(units.WeaponName(w)+" Weapon")),
			bow:   cast(arrowhead, skin.Badge(skin.Bow)),
			rock:  cast(boulder, skin.Symbol("Rock")),
			armor: cast(shieldRim, skin.Badge(skin.Armor)),
		}
	}
	for _, mask := range masks {
		mask.Deallocate()
	}
	return result
})

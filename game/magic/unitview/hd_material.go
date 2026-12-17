package unitview

import (
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Keep the weapon silhouette and the highlights in each painting. Mapping
// luminance to a metal works on both silver armor and warm wooden bows.
type armament struct {
	ink                     color.NRGBA
	blade, bow, rock, armor *ebiten.Image
}

var armaments = sync.OnceValue(func() map[data.WeaponBonus]armament {
	result := make(map[data.WeaponBonus]armament)
	for w, ink := range map[data.WeaponBonus]color.NRGBA{
		data.WeaponMagic:      {255, 192, 68, 255},
		data.WeaponMythril:    {84, 228, 255, 255},
		data.WeaponAdamantium: {213, 135, 255, 255},
	} {
		var m colorm.ColorM
		for i, c := range []uint8{ink.R, ink.G, ink.B} {
			channel := float64(c) / 255
			for j, weight := range []float64{.25, .6, .15} {
				m.SetElement(i, j, weight*(.28+.84*channel))
			}
			m.SetElement(i, 4, .24*channel-.06)
		}
		cast := func(src *ebiten.Image) *ebiten.Image {
			dst := ebiten.NewImage(src.Bounds().Dx(), src.Bounds().Dy())
			colorm.DrawImage(dst, src, m, nil)
			return dst
		}
		result[w] = armament{ink, cast(skin.Symbol(units.WeaponName(w) + " Weapon")), cast(skin.Badge(skin.Bow)), cast(skin.Symbol("Rock")), cast(skin.Badge(skin.Armor))}
	}
	return result
})

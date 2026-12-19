// Package hdart shares landscape cutouts with the help and survey screens.
package hdart

import (
	"image"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// The first eleven cells are resources. The old tree in the last cell is
// unused now that corruption affects the land itself.
var minerals = plate{file: "resources", ys: [2]int{362, 724}}

type mineralArt struct {
	plain [12]*ebiten.Image
	onMap [data.BonusCrysxCrystal - data.BonusWildGame + 1]*ebiten.Image
}

var bonuses = sync.OnceValue(func() *mineralArt {
	src := minerals.pixels()
	roseOre(src, minerals.box(int(data.BonusAdamantiumOre-data.BonusWildGame), src.Bounds()))
	var out mineralArt
	out.plain = minerals.cutFrom(src)
	for i := range out.onMap {
		box := minerals.box(i, src.Bounds())
		kind := data.BonusWildGame + data.BonusType(i)
		if kind >= data.BonusSilverOre && kind <= data.BonusCrysxCrystal {
			out.onMap[i] = minerals.upload(rimOre(src, box))
		} else {
			out.onMap[i] = minerals.upload(outlined(src, box, 0, fineEdge))
		}
	}
	return &out
})

// The old painting uses emerald facets. Shift only excess green in
// adamantium to deep pink. Preserve the rock, white glints and alpha.
func roseOre(src *image.NRGBA, box image.Rectangle) {
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			d := int(c.G) - int(max(c.R, c.B))
			if d > 0 {
				c.R = uint8(min(255, int(c.R)+d*6/5))
				c.G -= uint8(d * 5 / 6)
				c.B += uint8(d * 2 / 3)
				src.SetNRGBA(x, y, c)
			}
		}
	}
}

func Bonus(k data.BonusType) *ebiten.Image {
	if k < data.BonusWildGame || k > data.BonusCrysxCrystal {
		return nil
	}
	return bonuses().plain[k-data.BonusWildGame]
}

// MapBonus adds a pale inner rim and a dark outer edge so both coal on
// rock and silver on snow stay readable. Survey and help use plain art.
func MapBonus(k data.BonusType) *ebiten.Image {
	if k < data.BonusWildGame || k > data.BonusCrysxCrystal {
		return nil
	}
	return bonuses().onMap[k-data.BonusWildGame]
}

func rimOre(src *image.NRGBA, box image.Rectangle) *image.NRGBA {
	return outlined(src, box, 0, func(d int) color.NRGBA {
		if d <= 24 {
			return color.NRGBA{255, 235, 172, 202}
		}
		return color.NRGBA{32, 21, 16, uint8(max(0, min(190, (48-d)*13)))}
	})
}

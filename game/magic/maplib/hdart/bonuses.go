// Package hdart shares landscape cutouts with the help and survey screens.
package hdart

import (
	"image"
	"image/color"
	"image/draw"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// The final cell carries the tree on corrupted land.
var minerals = plate{file: "resources", ys: [2]int{362, 724}}
var bonuses = sync.OnceValue(minerals.cut)

func Bonus(k data.BonusType) *ebiten.Image {
	if k < data.BonusWildGame || k > data.BonusCrysxCrystal {
		return nil
	}
	return bonuses()[k-data.BonusWildGame]
}

func Corruption() *ebiten.Image { return bonuses()[11] }

// MapBonus adds a pale inner rim and a dark outer edge so both coal on
// rock and silver on snow stay readable. The survey and help panels use
// the original cutouts. Bake these masks once, not per tile or zoom level.
var mapOres = sync.OnceValue(func() [12]*ebiten.Image {
	src := minerals.read()
	var out [12]*ebiten.Image
	for k := data.BonusSilverOre; k <= data.BonusCrysxCrystal; k++ {
		i := int(k - data.BonusWildGame)
		out[i] = ebiten.NewImageFromImage(rimOre(src, minerals.box(i, src.Bounds())))
	}
	return out
})

func MapBonus(k data.BonusType) *ebiten.Image {
	if k >= data.BonusSilverOre && k <= data.BonusCrysxCrystal {
		return mapOres()[k-data.BonusWildGame]
	}
	return Bonus(k)
}

func rimOre(src image.Image, box image.Rectangle) *image.NRGBA {
	// Two chamfer passes in thirds of a source pixel. Ignore the soft
	// contact shadow when finding the silhouette. Pad by one column and
	// row on every side so the distance never bleeds from an adjacent ore.
	w, h := box.Dx(), box.Dy()
	stride := w + 2
	dist := make([]int, stride*(h+2))
	for i := range dist {
		dist[i] = 64
	}
	for y := range h {
		for x := range w {
			i := (y+1)*stride + x + 1
			_, _, _, a := src.At(box.Min.X+x, box.Min.Y+y).RGBA()
			if a > 0x8800 {
				dist[i] = 0
			} else {
				dist[i] = min(dist[i], dist[i-1]+3, dist[i-stride]+3, dist[i-stride-1]+4, dist[i-stride+1]+4)
			}
		}
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := h - 1; y >= 0; y-- {
		for x := w - 1; x >= 0; x-- {
			i := (y+1)*stride + x + 1
			d := min(dist[i], dist[i+1]+3, dist[i+stride]+3, dist[i+stride-1]+4, dist[i+stride+1]+4)
			dist[i] = d
			switch {
			case d > 0 && d <= 24:
				dst.SetNRGBA(x, y, color.NRGBA{255, 235, 172, 202})
			case d > 24 && d < 48:
				dst.SetNRGBA(x, y, color.NRGBA{32, 21, 16, uint8(min(190, (48-d)*13))})
			}
		}
	}
	draw.Draw(dst, dst.Bounds(), src, box.Min, draw.Over)
	return dst
}

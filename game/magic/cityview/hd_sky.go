package cityview

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// Project a fan of light through the valley, fading before the foreground.
// Bake the soft edges once in art pixels. This layer follows the same camera,
// alpha and clipping as the city it lights, including the casting vignette.
var sunBeams = sync.OnceValue(func() *ebiten.Image {
	const density = 8
	b := image.Rect(0, 0, 206*density, 58*density)
	sheet := image.NewNRGBA(b)
	for y := range b.Dy() {
		v := (float64(y) + .5) / density
		fall := math.Pow(1-v/58, 1.65)
		for x := range b.Dx() {
			u := (float64(x) + .5) / density
			theta := math.Atan2(u-33, v+13)
			// Some narrow, bright gaps between broader areas of haze.
			haze := .12
			for _, band := range [...]struct{ angle, spread, intensity float64 }{
				{-.77, .086, .57}, {-.52, .028, .26}, {-.08, .070, .44},
				{.21, .026, .61}, {.32, .088, .73}, {.82, .066, .48},
				{.91, .017, .56}, {1.12, .031, .67}, {1.18, .013, .8},
				{1.26, .026, .72}, {1.38, .018, .62}, {1.42, .006, .5},
			} {
				d := (theta - band.angle) / band.spread
				if math.Abs(d) < 3 {
					haze += band.intensity * math.Exp(-d*d)
				}
			}
			sheet.SetNRGBA(x, y, color.NRGBA{255, 248, 207, uint8(255 * math.Min(.91, haze*fall))})
		}
	}
	return ebiten.NewImageFromImage(sheet)
})

func drawDaybreak(dst *ebiten.Image, geom ebiten.GeoM, alpha float32, tick uint64) {
	var opt ebiten.DrawImageOptions
	opt.GeoM = geom
	opt.ColorScale.ScaleAlpha(alpha * float32(.92+.08*math.Sin(float64(tick)*.033)))
	drawArt(dst, sunBeams(), opt, 0, 0, 206, 58)
	opt.ColorScale.Scale(1, .94, .74, 1)
	drawArt(dst, cityArt().glow, opt, -9, -13, 86, 34)
	drawArt(dst, cityArt().glow, opt, 18, -4, 34, 15)
}

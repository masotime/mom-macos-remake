package unitview

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// HD controls use logical bounds independent of the availability or
// resolution of an archive sprite. The roster has room for nine cells.
func HDUnitCell(x, y int) image.Rectangle { return image.Rect(x, y, x+18, y+16) }
func HDHeroCell(x, y int) image.Rectangle { return image.Rect(x, y, x+32, y+32) }

// DrawHDUnitPanel leaves room for the original stat and ability elements.
// Hire offers place the entire panel ten pixels below an inspection panel.
func DrawHDUnitPanel(dst *ebiten.Image, box image.Rectangle, alpha float32) {
	uilib.DrawHDPanel(dst, box, alpha)
	brass := color.NRGBA{R: 185, G: 141, B: 75, A: uint8(205 * alpha)}
	for _, y := range []int{46, 104} {
		x, top := scale.Scale2(box.Min.X+9, box.Min.Y+y)
		vector.FillRect(dst, float32(x), float32(top), float32(scale.Scale(box.Dx()-18)), 2, brass, false)
	}
}

// DrawHDUnitPortrait uses the same banner and roster key as the city and army lists.
func DrawHDUnitPortrait(dst *ebiten.Image, unit OverworldUnit, box image.Rectangle, alpha float32) {
	pic := skin.UnitPortrait(unit)
	r := scale.ScaleRect(image.Rect(7, 7, 43, 43).Add(box.Min))
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(r.Dx())/float64(pic.Bounds().Dx()), float64(r.Dy())/float64(pic.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(pic, &op)

	banner := unit.GetBanner().Color()
	vector.StrokeRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 7,
		color.NRGBA{R: banner.R, G: banner.G, B: banner.B, A: uint8(float32(banner.A) * alpha)}, false)
	r = r.Inset(-4)
	vector.StrokeRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 3,
		color.NRGBA{R: 239, G: 197, B: 117, A: uint8(255 * alpha)}, false)
}

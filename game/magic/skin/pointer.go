package skin

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// Leave the system pointer and the clicked spot unobscured. Work in panel
// pixels to follow fractional logical positions without snapping to a grid.
func pointerCenter(pos image.Point, field image.Rectangle, radius, gap int) (image.Point, bool) {
	if !pos.In(field) || min(field.Dx(), field.Dy()) < 4*radius+2*gap {
		return image.Point{}, false
	}
	choose := func(p, end int) int {
		if p+gap+2*radius >= end {
			return p - gap - radius
		}
		return p + gap + radius
	}
	y := pos.Y - gap - radius
	if y-radius < field.Min.Y {
		y = pos.Y + gap + radius
	}
	return image.Pt(choose(pos.X, field.Max.X), y), true
}

// Pointer draws an action or carried object next to the native cursor.
// field and size use logical coordinates, pos uses input pixels.
func Pointer(dst, pic *ebiten.Image, pos image.Point, field image.Rectangle, size int, rim color.NRGBA) {
	r := scale.Scale(size) / 2
	center, ok := pointerCenter(pos, scale.ScaleRect(field), r+2, scale.Scale(3))
	if !ok || pic == nil {
		return
	}
	x, y := float32(center.X), float32(center.Y)
	vector.FillCircle(dst, x, y, float32(r)+1, color.NRGBA{3, 16, 20, 226}, true)
	vector.StrokeCircle(dst, x, y, float32(r-1), 2, rim, true)
	box := image.Rectangle{Min: center, Max: center}.Inset(4 - r)
	CoverPixels(dst, pic, box, 1)
}

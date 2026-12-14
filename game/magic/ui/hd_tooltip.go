package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// Keep the control and its value clear. Anchor to the pointer if the
// control itself covers a large part of the screen.
func tooltipBox(area, control image.Rectangle, pointer, size image.Point) image.Rectangle {
	size.X = min(size.X, area.Dx())
	size.Y = min(size.Y, area.Dy())
	top, bottom := pointer.Y, pointer.Y+1
	if pointer.In(control) && control.Dy() <= 64 {
		top, bottom = control.Min.Y, control.Max.Y
	}
	x := min(max(pointer.X-size.X/2, area.Min.X), area.Max.X-size.X)
	y := top - size.Y - 2
	if y < area.Min.Y {
		y = bottom + 3
	}
	if y+size.Y > area.Max.Y && pointer.Y-size.Y-2 >= area.Min.Y {
		y = pointer.Y - size.Y - 2
	}
	y = min(max(y, area.Min.Y), area.Max.Y-size.Y)
	return image.Rectangle{Max: size}.Add(image.Pt(x, y))
}

func drawHDTooltip(dst *ebiten.Image, pointer image.Point, control image.Rectangle, tip string, elapsed uint64) {
	// Prevent a trail of hints while crossing several rows.
	if elapsed <= 6 {
		return
	}
	area := scale.UnscaleRect(dst.Bounds()).Inset(2)
	if area.Dx() <= 12 || area.Dy() <= 16 {
		return
	}
	const fontSize = 7.5
	lines := skin.Lines(tip, min(188, area.Dx()-10), fontSize)
	if len(lines) == 0 {
		return
	}
	width := 24
	for _, line := range lines {
		width = max(width, skin.LabelWidth(line, fontSize)+10)
	}
	box := tooltipBox(area, control, pointer, image.Pt(width, 4+10*len(lines)))
	alpha := min(1, float32(elapsed-6)/6)
	skin.Fill(dst, box.Add(image.Pt(1, 1)), color.NRGBA{0, 0, 0, 115}, alpha)
	skin.Fill(dst, box, color.NRGBA{5, 24, 27, 253}, alpha)
	skin.Outline(dst, box, skin.Gold, alpha)
	for n, line := range lines {
		top := box.Min.Y + 2 + n*10
		if top+10 > box.Max.Y {
			break
		}
		skin.Center(dst, line, image.Rect(box.Min.X+4, top, box.Max.X-4, top+10), fontSize, skin.Cream, alpha)
	}
}

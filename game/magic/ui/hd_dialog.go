package ui

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// DrawHDPanel draws a dark leather dialog with brass corners. The box uses
// logical 320×200 coordinates, including the frame.
func DrawHDPanel(dst *ebiten.Image, box image.Rectangle, alpha float32) {
	drawDialogPanel(dst, box, alpha, false)
}

// DrawHDHelpPanel draws the complete scroll, including its bottom margin.
// The caller supplies the same 320×200 coordinates used by the text and
// passes its current fade value. The help fonts use dark burgundy ink.
func DrawHDHelpPanel(dst *ebiten.Image, box image.Rectangle, alpha float32) {
	drawDialogPanel(dst, box, alpha, true)
}

// Preserve the proportions of the four jewelled corners as panels grow with
// the text. Only the strips between the corners stretch along their edges.
func drawDialogPanel(dst *ebiten.Image, box image.Rectangle, alpha float32, paper bool) {
	if box.Empty() || alpha <= 0 {
		return
	}
	area := scale.ScaleRect(box)
	corner := min(scale.Scale(10), area.Dx()/3, area.Dy()/3)
	x := [4]int{area.Min.X, area.Min.X + corner, area.Max.X - corner, area.Max.X}
	y := [4]int{area.Min.Y, area.Min.Y + corner, area.Max.Y - corner, area.Max.Y}
	leather := skin.Leather()
	src := leather.Bounds()
	const edge = 246
	u := [4]int{src.Min.X, src.Min.X + edge, src.Max.X - edge, src.Max.X}
	v := [4]int{src.Min.Y, src.Min.Y + edge, src.Max.Y - edge, src.Max.Y}

	// A little depth on the outside leaves the original opacity of the
	// panel untouched when the dialog is fading over another layer.
	dialogLine(dst, area.Inset(-3).Add(image.Pt(3, 5)), 6, color.NRGBA{0, 0, 0, 110}, alpha)
	for row := range 3 {
		for col := range 3 {
			target := image.Rect(x[col], y[row], x[col+1], y[row+1])
			part := leather.SubImage(image.Rect(u[col], v[row], u[col+1], v[row+1])).(*ebiten.Image)
			var geom ebiten.GeoM
			geom.Scale(float64(target.Dx())/float64(part.Bounds().Dx()), float64(target.Dy())/float64(part.Bounds().Dy()))
			geom.Translate(float64(target.Min.X), float64(target.Min.Y))
			if paper && row == 1 && col == 1 {
				// Retain the fine grain of the bound cover on a warm ivory page.
				var page colorm.ColorM
				page.Scale(.95, .58, .47, 1)
				page.Translate(.89, .75, .54, 0)
				page.Scale(1, 1, 1, float64(alpha))
				colorm.DrawImage(dst, part, page, &colorm.DrawImageOptions{GeoM: geom, Filter: ebiten.FilterLinear})
				continue
			}
			op := ebiten.DrawImageOptions{GeoM: geom, Filter: ebiten.FilterLinear}
			op.ColorScale.ScaleAlpha(alpha)
			dst.DrawImage(part, &op)
		}
	}
	if paper {
		page := area.Inset(corner)
		dialogLine(dst, page.Inset(-3), 3, color.NRGBA{207, 164, 89, 255}, alpha)
		dialogLine(dst, page.Inset(8), 2, color.NRGBA{133, 81, 38, 180}, alpha)
	}
}

func dialogLine(dst *ebiten.Image, r image.Rectangle, width float32, c color.NRGBA, alpha float32) {
	c.A = uint8(float32(c.A) * alpha)
	vector.StrokeRect(dst, float32(r.Min.X)+width/2, float32(r.Min.Y)+width/2, float32(r.Dx())-width, float32(r.Dy())-width, width, c, false)
}

func dialogFill(dst *ebiten.Image, r image.Rectangle, c color.NRGBA, alpha float32) {
	c.A = uint8(float32(c.A) * alpha)
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
}

// DrawHDButton paints a control inside its original 320×200 hit rectangle.
func DrawHDButton(dst *ebiten.Image, box image.Rectangle, label string, pressed bool, alpha float32) {
	if box.Empty() || alpha <= 0 {
		return
	}
	r := scale.ScaleRect(box)
	bg, edge := color.NRGBA{19, 47, 51, 255}, color.NRGBA{174, 127, 59, 255}
	if pressed {
		bg = color.NRGBA{7, 20, 24, 255}
	} else if image.Pt(inputmanager.MousePosition()).In(r) {
		bg, edge = color.NRGBA{44, 102, 95, 255}, color.NRGBA{239, 197, 117, 255}
	}
	dialogFill(dst, r, bg, alpha)
	dialogLine(dst, r, 3, edge, alpha)
	dialogLine(dst, r.Inset(7), 2, color.NRGBA{0, 0, 0, 105}, alpha)
	face := &text.GoTextFace{Source: font.Alegreya(), Size: math.Round(float64(r.Dy()) * .59)}
	face.SetVariation(text.MustParseTag("wght"), 600)
	w, h := text.Measure(label, face, 0)
	k := min(1, float64(r.Dx()-20)/math.Max(1, w))
	var op text.DrawOptions
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round((float64(r.Min.X+r.Max.X)-w*k)/2), math.Round((float64(r.Min.Y+r.Max.Y)-h*k)/2)+2)
	op.ColorScale.ScaleWithColor(color.Black)
	op.ColorScale.ScaleAlpha(alpha)
	text.Draw(dst, label, face, &op)
	op.GeoM.Translate(0, -2)
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(color.RGBA{255, 237, 197, 255})
	op.ColorScale.ScaleAlpha(alpha)
	text.Draw(dst, label, face, &op)
}

// DrawHDMessage is used by scroll notices whose text is supplied by the
// game model. Fit the body with the final font, including explicit breaks.
func DrawHDMessage(dst *ebiten.Image, title, body string, a float32) {
	body = strings.ReplaceAll(body, "\x14", "\n")
	size := 8.
	lines := skin.Lines(body, 201, size)
	// Keep the largest size whose measured lines fit. Forced paragraph
	// breaks can leave more than eleven lines at every tested font size.
	for len(lines)*int(math.Ceil(size*1.25)) > 125 && size > 4 {
		size -= .5
		lines = skin.Lines(body, 201, size)
	}
	step := min(int(math.Ceil(size*1.25)), 125/max(1, len(lines)))
	height := min(197, 58+step*len(lines))
	top := 100 - height/2
	DrawHDHelpPanel(dst, image.Rect(38, top, 282, top+height), a)
	skin.Center(dst, title, image.Rect(55, top+12, 265, top+31), 11, skin.Ink, a)
	skin.Line(dst, 70, top+32, 180, a)
	for i, line := range lines {
		y := top + 36 + step*i
		skin.Center(dst, line, image.Rect(59, y, 261, y+step), size, skin.Ink, a)
	}
}

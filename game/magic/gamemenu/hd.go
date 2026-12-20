package gamemenu

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// Keep the eight rows and five buttons aligned with their UI hit boxes.
type menuPainter struct {
	dst  *ebiten.Image
	fade float32
}

var (
	brass   = color.NRGBA{153, 114, 54, 255}
	gold    = color.NRGBA{239, 197, 117, 255}
	cream   = color.NRGBA{255, 237, 197, 255}
	celadon = color.NRGBA{164, 213, 195, 255}
	quiet   = color.NRGBA{138, 163, 158, 255}
)

func (p menuPainter) tint(c color.NRGBA) color.NRGBA {
	c.A = uint8(float32(c.A) * p.fade)
	return c
}

func (p menuPainter) box(r image.Rectangle, fill, frame color.NRGBA) {
	b := scale.ScaleRect(r)
	x, y, w, h := float32(b.Min.X), float32(b.Min.Y), float32(b.Dx()), float32(b.Dy())
	vector.FillRect(p.dst, x, y, w, h, p.tint(fill), false)
	vector.StrokeRect(p.dst, x+1, y+1, w-2, h-2, 2, p.tint(frame), false)
}

func slotFace(size float64) *text.GoTextFace {
	face := &text.GoTextFace{Source: font.Alegreya(), Size: scale.Scale(size)}
	face.SetVariation(text.MustParseTag("wght"), 600)
	return face
}

const nameLeft, nameRight = 60, 161
const minNameSize = 6.5

// Measure the same Alegreya face that will appear in the slot. Bitmap
// advances give many accented characters zero width. Leave room for the
// caret and stop at a full character, including for long pasted names.
func fitSlotName(s string, marker string) string {
	face := slotFace(minNameSize)
	limit := scale.Scale(float64(nameRight - nameLeft - 1))
	if w, _ := text.Measure(s, face, 0); w <= limit {
		return s
	}
	prev := ""
	for i := range s {
		prefix := s[:i] + marker
		if w, _ := text.Measure(prefix, face, 0); w > limit {
			break
		}
		prev = prefix
	}
	return prev
}

// Fit both columns independently, even when loading externally named saves.
// Return the actual end of the shaped name in screen pixels for the caret.
func (p menuPainter) label(s string, r image.Rectangle, size float64, align font.FontJustify, c color.NRGBA) float64 {
	face := slotFace(size)
	b := scale.ScaleRect(r)
	w, h := text.Measure(s, face, 0)
	k := min(1, float64(b.Dx())/max(1, w))
	x := float64(b.Min.X)
	switch align {
	case font.FontJustifyCenter:
		x += (float64(b.Dx()) - k*w) / 2
	case font.FontJustifyRight:
		x += float64(b.Dx()) - k*w
	}
	var op text.DrawOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round(x), math.Round(float64(b.Min.Y)+(float64(b.Dy())-h*k)/2))
	op.ColorScale.ScaleWithColor(p.tint(c))
	text.Draw(p.dst, s, face, &op)
	return math.Round(x + k*w)
}

func (p menuPainter) background(hasRecovery bool) {
	src := skin.Leather()
	var op ebiten.DrawImageOptions
	// Continue the outer leather pattern through the centered panel.
	op.GeoM.Scale(scale.HDWidth/float64(src.Bounds().Dx()), scale.HDHeight/float64(src.Bounds().Dy()))
	op.GeoM.Translate(-scale.PanelX, -scale.PanelY)
	op.Filter = ebiten.FilterLinear
	op.ColorScale.ScaleAlpha(p.fade)
	p.dst.DrawImage(src, &op)
	if hasRecovery {
		p.label("Master of Magic", image.Rect(43, 1, 272, 16), 12, font.FontJustifyCenter, gold)
	} else {
		p.label("Master of Magic", image.Rect(43, 3, 272, 30), 19, font.FontJustifyCenter, gold)
	}
	p.box(image.Rect(39, 31, 276, 166), color.NRGBA{5, 20, 22, 205}, brass)
	p.label("Slot", image.Rect(43, 32, 57, 43), 6.5, font.FontJustifyCenter, gold)
	p.label("Saved game", image.Rect(60, 32, 165, 43), 6.5, font.FontJustifyLeft, gold)
	p.label("Last saved", image.Rect(166, 32, 268, 43), 6.5, font.FontJustifyRight, gold)
}

func saveTimeLabel(stamp time.Time) string {
	return stamp.Local().Format("Jan 2, 2006 · 3:04:05 PM")
}

func (p menuPainter) recovery(r image.Rectangle, name string, stamp time.Time) {
	bg, edge := color.NRGBA{14, 52, 52, 255}, brass
	if image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(r)) {
		bg, edge = color.NRGBA{44, 102, 95, 255}, gold
	}
	p.box(r, bg, edge)
	column := func(left, right int) image.Rectangle { return image.Rect(left, r.Min.Y, right, r.Max.Y) }
	p.label("Load autosave", column(47, 98), 7, font.FontJustifyLeft, gold)
	p.label(name, column(100, 196), 7, font.FontJustifyCenter, cream)
	p.label(saveTimeLabel(stamp), column(198, 268), 6.2, font.FontJustifyRight, celadon)
}

func (p menuPainter) slot(r image.Rectangle, index int, name string, stamp time.Time, inside, selected, editing bool, tick uint64) {
	bg, edge := color.NRGBA{12, 34, 37, 255}, color.NRGBA{48, 77, 75, 255}
	if selected {
		bg, edge = color.NRGBA{29, 77, 75, 255}, gold
	} else if inside {
		bg, edge = color.NRGBA{20, 56, 57, 255}, celadon
	}
	p.box(r, bg, edge)
	column := func(left, right int) image.Rectangle { return image.Rect(left, r.Min.Y, right, r.Max.Y) }
	p.label(fmt.Sprintf("%02d", index), column(43, 57), 6.5, font.FontJustifyCenter, gold)
	nameColor := cream
	if name == "" && !editing {
		name, nameColor = "Empty", quiet
		if !stamp.IsZero() {
			name = "Untitled"
		}
	}
	end := p.label(fitSlotName(name, "…"), column(nameLeft, nameRight), 8, font.FontJustifyLeft, nameColor)
	if selected && editing && tick%60 < 36 {
		vector.FillRect(p.dst, float32(end+3), float32(scale.Scale(r.Min.Y+2)), 3, float32(scale.Scale(r.Dy()-4)), p.tint(cream), false)
	}
	if !stamp.IsZero() {
		p.label(saveTimeLabel(stamp), column(164, 268), 6.2, font.FontJustifyRight, celadon)
	}
}

func (p menuPainter) button(r image.Rectangle, index int, enabled, loadOnly bool) {
	labels := [...]string{1: "Load", 2: "Quit", 3: "Save", 4: "OK", 12: "Settings"}
	if loadOnly {
		labels[4] = "Back"
	}
	bg, edge, fg := color.NRGBA{19, 47, 51, 255}, brass, cream
	if !enabled {
		fg = quiet
	} else if image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(r)) {
		bg, edge = color.NRGBA{44, 102, 95, 255}, gold
	}
	p.box(r, bg, edge)
	p.label(labels[index], r, 8, font.FontJustifyCenter, fg)
}

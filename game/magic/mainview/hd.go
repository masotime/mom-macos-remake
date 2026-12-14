package mainview

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

type creditsLine struct {
	lineRight, lineCenter, lineLeft string
}

func (main *MainScreen) drawHDTitle(dst *ebiten.Image, a float32) {
	spire := skin.Spire()
	b := spire.Bounds()
	k := max(scale.Scale(320.0)/float64(b.Dx()), scale.Scale(200.0)/float64(b.Dy()))
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate((scale.Scale(320.0)-float64(b.Dx())*k)*.5, (scale.Scale(200.0)-float64(b.Dy())*k)*.5)
	op.ColorScale.ScaleAlpha(a)
	dst.DrawImage(spire, &op)
	skin.Motes(dst, image.Pt(scale.Scale(160), scale.Scale(104)), scale.Scale(39), scale.Scale(51), float64(main.Counter)*.62, skin.Gold, a)
	skin.Center(dst, "Master of Magic", image.Rect(13, 9, 307, 54), 32, skin.Gold, a)
	skin.Line(dst, 92, 55, 136, a)
	skin.Outline(dst, image.Rect(1, 1, 319, 199), skin.Brass, a)
}

// These two screens run outside a campaign. No LBX, game state or sound
// resources are required, including when the data is still unavailable.
func DrawDataPrompt(dst *ebiten.Image) {
	(&MainScreen{}).drawHDTitle(dst, 1)
	skin.Inset(dst, image.Rect(30, 95, 290, 171), false, 1)
	skin.Center(dst, "Game files needed", image.Rect(40, 99, 280, 121), 15, skin.Gold, 1)
	skin.Line(dst, 95, 123, 130, 1)
	skin.Center(dst, "Drop the folder with your original LBX files", image.Rect(41, 128, 279, 144), 10, skin.Cream, 1)
	skin.Center(dst, "or a ZIP with the files at its top level.", image.Rect(41, 145, 279, 161), 10, skin.Cream, 1)
}

func DrawClosing(dst *ebiten.Image) {
	(&MainScreen{}).drawHDTitle(dst, 1)
	skin.Inset(dst, image.Rect(90, 133, 230, 161), false, 1)
	skin.Center(dst, "Closing the game", image.Rect(97, 134, 223, 160), 11, skin.Cream, 1)
}

// Explain the choice between a custom and a random campaign in the
// space normally used for the credits, without extra clicks or popups.
func drawHDPanel(dst *ebiten.Image, tick uint64, lines []creditsLine, hovered string, resume [3]string, a float32) {
	box := image.Rect(115, 107, 306, 172)
	skin.Fill(dst, box, color.NRGBA{3, 13, 25, 179}, a)
	skin.Outline(dst, box, skin.Brass, a)
	switch hovered {
	case "Continue":
		drawMenuHint(dst, 6, "Resume campaign", resume, a)
		return
	case "New Game":
		drawMenuHint(dst, 4, "Create a wizard", [3]string{"Set the rules for your world.", "Pick a wizard or choose Custom", "to select books and abilities."}, a)
		return
	case "Quick Start":
		drawMenuHint(dst, 10, "Quick Start", [3]string{"Start with a random wizard,", "world size and opponents", "on Average difficulty."}, a)
		return
	}
	// Scroll in physical pixels so the credits move smoothly.
	clip := scale.ScaleRect(box.Inset(3))
	sub := dst.SubImage(clip).(*ebiten.Image)
	step := scale.Scale(9)
	span := clip.Dy() + step*(len(lines)+2)
	y := clip.Max.Y - int((tick*2+uint64(6*step))%uint64(span))
	for _, line := range lines {
		if y >= clip.Max.Y {
			break
		}
		if y+step > clip.Min.Y {
			mid := y + step/2
			fade := math.Min(1, float64(min(mid-clip.Min.Y, clip.Max.Y-mid))/float64(step))
			rowAlpha := a * float32(max(0, fade))
			if line.lineCenter != "" {
				creditText(sub, line.lineCenter, clip.Min.X, clip.Max.X, y, step, skin.Gold, rowAlpha, true)
			} else {
				split := scale.Scale(183)
				creditText(sub, line.lineLeft, clip.Min.X+scale.Scale(2), split-scale.Scale(1), y, step, skin.Gold, rowAlpha, false)
				creditText(sub, line.lineRight, split+scale.Scale(2), clip.Max.X-scale.Scale(2), y, step, skin.Cream, rowAlpha, false)
			}
		}
		y += step
	}
}

func drawMenuHint(dst *ebiten.Image, icon int, title string, lines [3]string, a float32) {
	skin.Image(dst, skin.Emblem(icon), image.Rect(123, 116, 169, 162), a)
	skin.Center(dst, title, image.Rect(171, 108, 300, 127), 12.4, skin.Gold, a)
	skin.Line(dst, 178, 128, 115, a)
	for i, line := range lines {
		y := 130 + 12*i
		skin.Center(dst, line, image.Rect(171, y, 300, y+12), 8.3, skin.Cream, a)
	}
}

func creditText(dst *ebiten.Image, text string, x, right, y, step int, ink color.NRGBA, a float32, center bool) {
	skin.PixelLabel(dst, text, image.Rect(x, y, right, y+step), 6.8, ink, a, center)
}

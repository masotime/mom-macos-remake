package settings

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

func settingsPage(dst *ebiten.Image, title string, a float32) {
	uilib.DrawHDPanel(dst, image.Rect(0, 0, 320, 200), a)
	skin.Center(dst, title, image.Rect(14, 4, 306, 28), 15, skin.Gold, a)
	skin.Line(dst, 11, 31, 298, a)
	skin.Line(dst, 11, 169, 298, a)
}

func settingsHover(rect image.Rectangle) bool {
	return image.Pt(scale.Unscale2(inputmanager.MousePosition())).In(rect)
}

func sliderValue(rect image.Rectangle, x int) float64 {
	return min(1, max(0, float64(x)/float64(max(1, rect.Dx()-1))))
}

func drawVolume(dst *ebiten.Image, rect image.Rectangle, label string, volume float64, alpha float32) {
	skin.Text(dst, fmt.Sprintf("%s volume   %.0f%%", label, volume*100), image.Rect(rect.Min.X, 35, rect.Max.X, 48), 9.4, skin.Cream, alpha)
	skin.Inset(dst, rect, false, alpha)
	knob := rect.Min.X + int(math.Round(float64(rect.Dx()-1)*volume))
	if knob > rect.Min.X {
		skin.Fill(dst, image.Rect(rect.Min.X, rect.Min.Y, knob, rect.Max.Y), skin.Selected, alpha)
	}
	skin.Icon(dst, skin.Emblem(11), knob-6, rect.Min.Y+rect.Dy()/2-6, 12, alpha)
}

func preference(dst *ebiten.Image, r image.Rectangle, checked bool, label string, a float32) {
	box := image.Rect(r.Min.X, r.Min.Y, r.Min.X+12, r.Min.Y+12)
	skin.Inset(dst, box, checked, a)
	if checked {
		skin.Icon(dst, skin.Emblem(11), box.Min.X, box.Min.Y, 12, a)
	}
	ink := skin.Cream
	if settingsHover(r) {
		ink = skin.Gold
	}
	skin.Text(dst, label, image.Rect(r.Min.X+16, r.Min.Y, r.Max.X, r.Max.Y), 9.3, ink, a)
}

func hotkey(dst *ebiten.Image, r image.Rectangle, name, key string) {
	if settingsHover(r) {
		skin.Fill(dst, r, skin.Selected, 1)
	}
	skin.Text(dst, name, image.Rect(r.Min.X+3, r.Min.Y, r.Max.X-42, r.Max.Y), 7.3, skin.Cream, 1)
	keyBox := image.Rect(r.Max.X-40, r.Min.Y, r.Max.X-4, r.Max.Y)
	skin.Inset(dst, keyBox, false, 1)
	skin.Center(dst, key, keyBox, 7.5, skin.Gold, 1)
}

func drawBindingPrompt(dst *ebiten.Image, action string) {
	skin.Fill(dst, image.Rect(0, 0, 320, 200), skin.Field, .69)
	uilib.DrawHDPanel(dst, image.Rect(61, 67, 259, 133), 1)
	skin.Center(dst, "Assign a shortcut", image.Rect(70, 72, 250, 87), 11.2, skin.Gold, 1)
	skin.Line(dst, 77, 89, 166, .83)
	skin.Center(dst, "Press a key for "+action, image.Rect(70, 91, 250, 110), 9.4, skin.Cream, 1)
	skin.Center(dst, "Escape cancels", image.Rect(72, 111, 248, 125), 7.6, skin.Quiet, 1)
}

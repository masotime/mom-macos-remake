package setup

import (
	_ "embed"
	"image"
	"image/color"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

var leftBack = image.Rect(21, 178, 96, 193)
var nextBox = image.Rect(241, 178, 309, 193)
var nameBox = image.Rect(130, 76, 302, 96)

func frame(dst *ebiten.Image, title string) {
	uilib.DrawHDPanel(dst, image.Rect(0, 0, 320, 200), 1)
	skin.Outline(dst, image.Rect(115, 9, 116, 191), skin.Brass, .44)
	skin.Center(dst, title, image.Rect(120, 4, 310, 22), 12.5, skin.Gold, 1)
	skin.Line(dst, 122, 23, 187, .86)
}

func hover(r image.Rectangle) bool {
	return image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(r))
}

func namedButton(r image.Rectangle, name func() string, act func()) *uilib.UIElement {
	return &uilib.UIElement{Rect: r,
		LeftClickRelease: func(*uilib.UIElement) { act() },
		Draw:             func(e *uilib.UIElement, dst *ebiten.Image) { uilib.DrawHDButton(dst, e.Rect, name(), false, 1) }}
}

func backButton(ui *uilib.UI) {
	// Use the same transitions and cleanup as the keyboard.
	ui.AddElement(namedButton(leftBack, func() string { return "Back" }, func() {
		ui.UnfocusElement()
		ui.HandleKeys([]ebiten.Key{ebiten.KeyEscape})
	}))
}

func schoolColor(m data.MagicType) color.NRGBA {
	switch m {
	case data.LifeMagic:
		return color.NRGBA{255, 236, 178, 255}
	case data.DeathMagic:
		return color.NRGBA{214, 166, 255, 255}
	case data.NatureMagic:
		return color.NRGBA{150, 226, 141, 255}
	case data.ChaosMagic:
		return color.NRGBA{255, 151, 119, 255}
	case data.SorceryMagic:
		return color.NRGBA{130, 210, 255, 255}
	}
	return skin.Cream
}

//go:embed portrait.kage
var portraitSource []byte

var portraitShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(portraitSource)
	if err != nil {
		panic(err)
	}
	return shader
})

func drawPortrait(dst, src *ebiten.Image, box image.Rectangle) {
	r := scale.ScaleRect(box)
	b := src.Bounds()
	// Use mipmaps when reducing the full paintings. The reconstruction
	// shader below is for enlarging the smaller portrait sheet.
	if b.Dx() >= r.Dx() && b.Dy() >= r.Dy() {
		skin.Image(dst, src, box, 1)
		return
	}
	var op ebiten.DrawRectShaderOptions
	op.Images[0] = src
	op.GeoM.Scale(float64(r.Dx())/float64(b.Dx()), float64(r.Dy())/float64(b.Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	dst.DrawRectShader(b.Dx(), b.Dy(), portraitShader(), &op)
}

func wizardCard(dst *ebiten.Image, w *WizardCustom) {
	if w == nil {
		skin.Image(dst, skin.Emblem(4), image.Rect(14, 34, 102, 122), 1)
		skin.Center(dst, "Custom wizard", image.Rect(9, 123, 107, 141), 11, skin.Gold, 1)
		return
	}
	portrait := image.Rect(12, 12, 105, 105)
	drawPortrait(dst, skin.Wizard(int(w.Base)), portrait)
	skin.Outline(dst, portrait, skin.Brass, 1)
	skin.Outline(dst, portrait.Inset(-2), skin.Gold, .5)
	skin.Center(dst, w.Name, image.Rect(9, 107, 108, 121), 11, skin.Gold, 1)
	if w.TotalBooks() > 0 || len(w.Retorts) > 0 {
		drawCollection(dst, w)
	}
}

func (s *NewWizardScreen) hdWizard(ui *uilib.UI, title string, extra func(*ebiten.Image)) {
	portraitRetorts(ui, func() *WizardCustom { return &s.CustomWizard })
	ui.Draw = func(u *uilib.UI, dst *ebiten.Image) {
		frame(dst, title)
		wizardCard(dst, &s.CustomWizard)
		if extra != nil {
			extra(dst)
		}
		u.StandardDraw(dst)
	}
	backButton(ui)
}

func (s *NewWizardScreen) portraitIndex() int {
	for i, slot := range s.WizardSlots {
		if slot.Base == s.CustomWizard.Base {
			return i
		}
	}
	return 0
}

// Browsing faces is a preview. Commit only the chosen likeness and keep
// any typed name, books, abilities and spell picks when returning via Back.
func (s *NewWizardScreen) choosePortrait(index int) {
	old := s.WizardSlots[s.portraitIndex()]
	chosen := s.WizardSlots[index]
	w := &s.CustomWizard
	if w.Name == "" || w.Name == old.Name {
		w.Name = chosen.Name
	}
	w.Portrait, w.Base = chosen.Portrait, chosen.Base
}

func (s *NewWizardScreen) hdPicker(ui *uilib.UI, buttons []*uilib.UIElement, custom bool) {
	title := "Select Wizard"
	var preview *WizardCustom
	if custom {
		title = "Select Portrait"
	} else {
		portraitRetorts(ui, func() *WizardCustom { return preview })
	}
	ui.Draw = func(u *uilib.UI, dst *ebiten.Image) {
		frame(dst, title)
		if i := s.CurrentWizard; i >= 0 && i < 14 {
			opt := s.WizardSlots[i]
			w := WizardCustom{Name: opt.Name, Base: opt.Base}
			if !custom {
				w.Books = opt.Books
				if opt.ExtraRetort != data.RetortNone {
					w.Retorts = []data.Retort{opt.ExtraRetort}
				}
			}
			preview = &w
			wizardCard(dst, preview)
		} else {
			preview = nil
			wizardCard(dst, nil)
		}
		if !custom && s.stockOnly {
			skin.Center(dst, "Custom wizards and presets require Easy or higher.", image.Rect(122, 178, 308, 193), 7.7, skin.Cream, 1)
		}
		u.StandardDraw(dst)
	}
	for i, e := range buttons {
		x, y := 122+(i/7)*95, 28+(i%7)*21
		name := "Custom"
		if i == 14 {
			e.Rect = image.Rect(122, 178, 213, 193)
		} else {
			name = s.WizardSlots[i].Name
			e.Rect = image.Rect(x, y, x+91, y+17)
		}
		e.Draw = func(this *uilib.UIElement, dst *ebiten.Image) {
			r := this.Rect
			uilib.DrawHDButton(dst, r, "", false, 1)
			if i == 14 {
				skin.Center(dst, name, r, 9.5, skin.Gold, 1)
				skin.Outline(dst, r, skin.Gold, 1)
				return
			}
			tile := image.Rect(r.Min.X+2, r.Min.Y+1, r.Min.X+17, r.Max.Y-1)
			skin.Image(dst, skin.Wizard(int(s.WizardSlots[i].Base)), tile, 1)
			skin.Outline(dst, tile, skin.Brass, .8)
			r.Min.X += 16
			skin.Center(dst, name, r, 9.7, skin.Cream, 1)
		}
	}
	if !custom && !s.stockOnly {
		ui.AddElement(presetButton(image.Rect(217, 178, 308, 193), "Saved Presets", s.openPresets))
	}
	backButton(ui)
}

func (s *NewWizardScreen) hdNaming(ui *uilib.UI, entry *uilib.UIElement, next func()) {
	entry.Rect = nameBox
	entry.GetText = func() string { return s.CustomWizard.Name }
	entry.NotLeftClicked = nil
	s.hdWizard(ui, "Wizard’s Name", func(dst *ebiten.Image) {
		skin.Image(dst, skin.Emblem(5), image.Rect(197, 32, 236, 69), 1)
		skin.Inset(dst, nameBox, true, 1)
		skin.NameEntry(dst, s.CustomWizard.Name, nameBox.Inset(4), 11, ui.Counter%62 < 37, ui.NameSelected())
		skin.Center(dst, "Type a new name or press Return to accept", image.Rect(122, 101, 310, 116), 8, skin.Quiet, 1)
	})
	ui.AddElement(namedButton(image.Rect(178, 137, 254, 154), func() string { return "Continue" }, func() {
		if strings.TrimSpace(s.CustomWizard.Name) == "" {
			ui.FocusName(entry, s.CustomWizard.Name, false)
			return
		}
		ui.UnfocusElement()
		next()
	}))
}

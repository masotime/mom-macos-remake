package setup

import (
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

const presetRows = 7

// This space sits below the Myrran races and stays clear of the lock hint.
func drawPresetSaved(_ *uilib.UIElement, dst *ebiten.Image) {
	skin.Icon(dst, skin.Symbol("OK"), 230, 174, 11, 1)
	skin.Text(dst, "Preset saved", image.Rect(244, 172, 304, 187), 8, skin.Positive, 1)
}

func (s *NewWizardScreen) startCustomWizard() {
	s.State = NewWizardScreenStateCustomPicture
	if scale.HD {
		s.CustomWizard = s.customDraft
	}
	s.UI = s.MakeCustomPictureUI(func() (NewWizardScreenState, *uilib.UI) {
		if scale.HD {
			s.customDraft = s.CustomWizard
		}
		return NewWizardScreenStateSelectWizard, s.MakeSelectWizardUI()
	})
}

func (s *NewWizardScreen) openPresets() {
	s.State, s.UI = s.presetPage()
}

func (s *NewWizardScreen) presetPage() (NewWizardScreenState, *uilib.UI) {
	entries, err := s.listPresets()
	p := &presetPicker{s: s, entries: entries,
		grid:   presetScroll{track: image.Rect(306, 27, 313, 172), visible: presetRows},
		detail: presetScroll{track: image.Rect(104, 52, 111, 174), visible: 11},
	}
	state, ui := p.page()
	if err != nil {
		log.Printf("Could not load all wizard presets: %v", err)
		s.presetNotice(ui, "Some presets could not be read. Their files were left untouched.")
	}
	return state, ui
}

type presetPicker struct {
	s             *NewWizardScreen
	ui            *uilib.UI
	entries       []wizardPreset
	selected, tab int
	grid, detail  presetScroll
	lines         []presetLine
	spellCount    int
}

func (p *presetPicker) choose(i int) {
	p.selected = max(0, min(len(p.entries)-1, i))
	row := p.selected / 2
	p.grid.move(min(row, max(p.grid.top, row-presetRows+1)))
	p.showTab(p.tab)
}

func (p *presetPicker) accept(edit bool) {
	if len(p.entries) == 0 {
		return
	}
	s := p.s
	s.CustomWizard = p.entries[p.selected].copyWizard()
	if edit {
		s.State = NewWizardScreenStateCustomName
		s.UI = s.MakeCustomNameUI(func() (NewWizardScreenState, *uilib.UI) {
			return NewWizardScreenStateCustomPicture, s.MakeCustomPictureUI(s.presetPage)
		}, true)
	} else {
		s.State = NewWizardScreenStateSelectRace
		s.UI = s.MakeSelectRaceUI(func() (NewWizardScreenState, *uilib.UI) {
			return NewWizardScreenStateSelectPreset, p.ui
		})
	}
}

func (p *presetPicker) back() {
	p.s.State = NewWizardScreenStateSelectWizard
	p.s.UI = p.s.MakeSelectWizardUI()
}

func (s *NewWizardScreen) presetNotice(ui *uilib.UI, message string) {
	msg := uilib.MakeErrorElement(ui, s.LbxCache, &s.ImageCache, message, func() {})
	msg.OnModalKeys(func(keys []ebiten.Key) {
		if slices.Contains(keys, ebiten.KeyEscape) || slices.Contains(keys, ebiten.KeyEnter) {
			ui.RemoveElement(msg)
		}
	})
	ui.AddElement(msg)
}

func (p *presetPicker) confirmDelete() {
	if len(p.entries) == 0 {
		return
	}
	target := p.entries[p.selected]
	remove := func() {
		if err := os.Remove(filepath.Join(p.s.presetDir, target.file)); err != nil {
			log.Printf("Cannot delete wizard preset: %v", err)
			p.s.presetNotice(p.ui, "Could not delete this preset.")
			return
		}
		p.entries = slices.Delete(p.entries, p.selected, p.selected+1)
		labelPresets(p.entries)
		p.tab = 0
		p.s.State, p.s.UI = p.page()
	}
	message := fmt.Sprintf("Delete the preset for %s?\nSaved games will be kept.", target.label)
	elements := uilib.MakeHDDecision(p.ui, 1, message, true, nil, uilib.Selection{Name: "Cancel", Cancel: true}, uilib.Selection{Name: "Delete", Action: remove})
	elements[0].OnModalKeys(func(keys []ebiten.Key) {
		if slices.Contains(keys, ebiten.KeyEscape) {
			p.ui.RemoveElements(elements)
		}
	})
	p.ui.AddElements(elements)
}

func (p *presetPicker) keys(keys []ebiten.Key) {
	for _, key := range keys {
		if inputmanager.IsQuitKey(key) {
			p.back()
			return
		}
		if len(p.entries) == 0 {
			return
		}
		i := p.selected
		switch key {
		case ebiten.KeyEnter, ebiten.KeyNumpadEnter:
			p.accept(false)
			return
		case ebiten.KeyBackspace, ebiten.KeyDelete:
			p.confirmDelete()
			return
		case ebiten.KeyTab:
			delta := 1
			if ebiten.IsKeyPressed(ebiten.KeyShift) {
				delta = -1
			}
			p.showTab((p.tab + delta + len(presetTabs)) % len(presetTabs))
			return
		case ebiten.KeyArrowLeft:
			i--
		case ebiten.KeyArrowRight:
			i++
		case ebiten.KeyArrowUp:
			i -= 2
		case ebiten.KeyArrowDown:
			i += 2
		case ebiten.KeyHome:
			i = 0
		case ebiten.KeyEnd:
			i = len(p.entries) - 1
		case ebiten.KeyPageDown, ebiten.KeyPageUp:
			dir := 1
			if key == ebiten.KeyPageUp {
				dir = -1
			}
			if p.detail.last() > 0 {
				p.detail.move(p.detail.top + dir*p.detail.visible)
				return
			}
			i += dir * presetRows * 2
		default:
			continue
		}
		p.choose(i)
		return
	}
}

func presetSlot(i int, overflow bool) image.Rectangle {
	width := 91
	if overflow {
		width = 89
	}
	x, y := 122+(width+4)*(i%2), 28+21*(i/2)
	return image.Rect(x, y, x+width, y+17)
}

func presetButton(rect image.Rectangle, label string, act func()) *uilib.UIElement {
	return namedButton(rect, func() string { return label }, func() {
		if setupRelease().In(rect) {
			act()
		}
	})
}

func (p *presetPicker) page() (NewWizardScreenState, *uilib.UI) {
	ui := &uilib.UI{Cache: p.s.LbxCache, HandleKeys: p.keys}
	p.ui = ui
	ui.Draw = func(u *uilib.UI, dst *ebiten.Image) {
		frame(dst, "Select Preset")
		if len(p.entries) == 0 {
			wizardCard(dst, nil)
			skin.Center(dst, "No saved presets yet", image.Rect(126, 57, 305, 76), 11, skin.Gold, 1)
			skin.Center(dst, "Finish a custom wizard to save it here.", image.Rect(126, 79, 305, 94), 8, skin.Cream, 1)
		} else {
			p.drawPreview(dst)
		}
		u.StandardDraw(dst)
	}
	ui.SetElementsFromArray(nil)
	if len(p.entries) == 0 {
		backButton(ui)
		ui.AddElement(presetButton(image.Rect(169, 107, 261, 124), "Custom", p.s.startCustomWizard))
		return NewWizardScreenStateSelectPreset, ui
	}
	p.grid.total = (len(p.entries) + 1) / 2
	p.grid.move(p.grid.top)
	p.selected = min(len(p.entries)-1, p.selected)
	p.showTab(p.tab)
	ui.Update = func(u *uilib.UI) {
		if u.GetHighestLayerValue() == 0 {
			p.grid.drag(setupPointer().Y)
			p.detail.drag(setupPointer().Y)
		}
	}
	ui.AddElements(p.grid.elements(image.Rect(119, 24, 315, 175)))
	ui.AddElements(p.detail.elements(image.Rect(5, 22, 113, 175)))
	// Register after the full-width scroll target so hints get the pointer.
	portraitRetorts(ui, func() *WizardCustom {
		if p.tab == 0 && p.selected >= 0 && p.selected < len(p.entries) {
			return &p.entries[p.selected].wizard
		}
		return nil
	})
	for i, tab := range presetTabs {
		el := presetButton(tab.rect, "", func() { p.showTab(i) })
		el.Draw = func(e *uilib.UIElement, dst *ebiten.Image) {
			ink := skin.Quiet
			if p.tab == i || hover(e.Rect) {
				ink = skin.Gold
			}
			skin.Inset(dst, e.Rect, p.tab == i, 1)
			skin.Center(dst, tab.label, e.Rect.Inset(1), 7.6, ink, 1)
		}
		ui.AddElement(el)
	}
	for slot := range presetRows * 2 {
		index := func() int { return 2*p.grid.top + slot }
		rect := presetSlot(slot, p.grid.last() > 0)
		el := presetButton(rect, "", func() {
			if i := index(); i < len(p.entries) {
				p.choose(i)
			}
		})
		el.Draw = func(e *uilib.UIElement, dst *ebiten.Image) {
			if i := index(); i < len(p.entries) {
				drawPresetSlot(dst, e.Rect, &p.entries[i], i == p.selected)
			}
		}
		ui.AddElement(el)
	}
	ui.AddElement(presetButton(image.Rect(9, 178, 55, 193), "Back", p.back))
	ui.AddElement(presetButton(image.Rect(60, 178, 107, 193), "Delete", p.confirmDelete))
	ui.AddElement(presetButton(image.Rect(122, 178, 213, 193), "Edit copy", func() { p.accept(true) }))
	ui.AddElement(presetButton(image.Rect(217, 178, 308, 193), "OK", func() { p.accept(false) }))
	return NewWizardScreenStateSelectPreset, ui
}

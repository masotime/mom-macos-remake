package studio

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

type mapAction int

const (
	mapNew mapAction = iota
	mapOpen
	mapSaveAs
	mapReplace
	mapDiscard
	mapQuit
)

const mapPage = 6

type mapDialog struct {
	action, next mapAction
	input        []rune
	selected     bool
	names        []string
	index        int
	message      string
}

func (a *MapStudio) request(action mapAction) {
	if a.dirty() {
		a.dialog = &mapDialog{action: mapDiscard, next: action}
		return
	}
	a.beginAction(action)
}

func (a *MapStudio) beginAction(action mapAction) {
	d := &mapDialog{action: action}
	switch action {
	case mapQuit:
		a.quit = true
		return
	case mapOpen:
		names, err := a.library.Names()
		if err != nil {
			d.message = err.Error()
		}
		d.names = names
		d.index = max(0, slices.Index(names, a.name))
	case mapNew:
		d.index = a.draft.LandSize
	case mapSaveAs:
		d.input, d.selected = []rune(a.name), true
	}
	a.dialog = d
}

func (a *MapStudio) save(as bool) {
	a.endStroke()
	if as || a.name == "" {
		a.beginAction(mapSaveAs)
		return
	}
	a.writeMap(a.name, true)
}

func (a *MapStudio) writeMap(name string, replace bool) {
	if err := a.library.Save(name, a.history[a.index], replace); err != nil {
		if errors.Is(err, os.ErrExist) && !replace {
			a.dialog = &mapDialog{action: mapReplace, input: []rune(name)}
		} else {
			a.dialog = &mapDialog{action: mapSaveAs, input: []rune(name), message: err.Error()}
		}
		return
	}
	a.name, a.saved, a.dialog = name, a.history[a.index], nil
	a.notice("Saved both planes. Choose "+name+" in New Game.", false)
}

func (a *MapStudio) confirmDialog() {
	d := a.dialog
	switch d.action {
	case mapNew:
		if d.index < 3 {
			a.reset(maplib.GenerateDraft(a.td, d.index), "")
		} else {
			a.reset(maplib.BlankDraft(a.td, d.index == 4), "")
		}
	case mapOpen:
		if len(d.names) == 0 {
			return
		}
		name := d.names[d.index]
		w, err := a.library.Load(name)
		if err != nil {
			d.message = err.Error()
			return
		}
		a.reset(w.RestoreDraft(a.td), name)
	case mapSaveAs, mapReplace:
		a.writeMap(strings.TrimSpace(string(d.input)), d.action == mapReplace)
	case mapDiscard:
		a.beginAction(d.next)
	}
}

func (a *MapStudio) cancelDialog() {
	d := a.dialog
	if d.action == mapReplace {
		d.action = mapSaveAs
		return
	}
	a.dialog = nil
}

var mapDialogBox = box(660, 284, 1240, 872)
var mapNameBox = box(756, 622, 1048, 110)

func (a *MapStudio) dialogButtons() []mapButton {
	d := a.dialog
	ok := "Save"
	var choices []mapButton
	switch d.action {
	case mapNew:
		ok = "Create map"
		for i, name := range []string{"Small", "Medium", "Large", "Grassland", "Ocean"} {
			r := box(756+i*354, 567, 336, 92)
			if i > 2 {
				r = box(756+(i-3)*534, 766, 516, 92)
			}
			b := button(r, name, func() { d.index = i })
			b.selected = d.index == i
			choices = append(choices, b)
		}
	case mapOpen:
		ok = "Open"
		start := d.index / mapPage * mapPage
		for i := start; i < min(len(d.names), start+mapPage); i++ {
			b := button(box(756, 447+(i-start)*76, 1048, 68), d.names[i], func() { d.index = i; d.message = "" })
			b.selected = d.index == i
			choices = append(choices, b)
		}
		if len(d.names) > mapPage {
			prev := button(box(756, 917, 224, 65), "Previous", func() { d.index = start - mapPage; d.message = "" })
			next := button(box(1580, 917, 224, 65), "Next", func() { d.index = start + mapPage; d.message = "" })
			prev.disabled, next.disabled = start == 0, start+mapPage >= len(d.names)
			choices = append(choices, prev, next)
		}
	case mapDiscard:
		ok = "Discard edits"
	case mapReplace:
		ok = "Replace"
	}
	cancel := button(box(756, 1010, 385, 88), "Cancel", a.cancelDialog)
	confirm := button(box(1419, 1010, 385, 88), ok, a.confirmDialog)
	confirm.disabled = (d.action == mapOpen && len(d.names) == 0) || (d.action == mapSaveAs && strings.TrimSpace(string(d.input)) == "")
	confirm.selected = !confirm.disabled
	return append(choices, cancel, confirm)
}

func (a *MapStudio) updateMapDialog(in mapInput) {
	d := a.dialog
	if in.right {
		a.cancelDialog()
		return
	}
	if in.left {
		for _, b := range a.dialogButtons() {
			if !b.disabled && in.cursor.In(b.r) {
				b.click()
				return
			}
		}
		if d.action == mapSaveAs && in.cursor.In(mapNameBox) {
			d.selected = false
		}
		return
	}
	move := func(delta int) {
		n := len(d.names)
		if d.action == mapNew {
			n = 5
		}
		if n > 0 {
			d.index = max(0, min(n-1, d.index+delta))
			d.message = ""
		}
	}
	if in.wheel != 0 && d.action == mapOpen {
		if in.wheel > 0 {
			move(-1)
		} else {
			move(1)
		}
	}
	for _, k := range in.keys {
		switch k {
		case ebiten.KeyEscape:
			a.cancelDialog()
			return
		case ebiten.KeyEnter, ebiten.KeyNumpadEnter:
			if d.action != mapSaveAs || strings.TrimSpace(string(d.input)) != "" {
				a.confirmDialog()
			}
			return
		case ebiten.KeyA:
			if in.command {
				d.selected = true
			}
		case ebiten.KeyBackspace, ebiten.KeyDelete:
			if d.action == mapSaveAs && len(d.input) > 0 {
				if d.selected {
					d.input = nil
				} else {
					d.input = d.input[:len(d.input)-1]
				}
				d.selected, d.message = false, ""
			}
		case ebiten.KeyArrowUp, ebiten.KeyArrowLeft:
			move(-1)
		case ebiten.KeyArrowDown, ebiten.KeyArrowRight:
			move(1)
		case ebiten.KeyPageDown:
			move(mapPage)
		case ebiten.KeyPageUp:
			move(-mapPage)
		}
	}
	if d.action == mapSaveAs && !in.command {
		for _, ch := range in.chars {
			if unicode.IsPrint(ch) && !strings.ContainsRune("/\\:", ch) {
				if d.selected {
					d.input = nil
				}
				d.selected, d.message = false, ""
				if len(d.input) < maplib.MapNameLimit {
					d.input = append(d.input, ch)
				}
			}
		}
	}
}

func (a *MapStudio) drawMapDialog(dst *ebiten.Image) {
	d := a.dialog
	fill(dst, dst.Bounds(), color.NRGBA{0, 8, 13, 166})
	r := mapDialogBox
	paint(dst, skin.Leather(), r)
	fill(dst, r, color.NRGBA{2, 19, 24, 205})
	frame(dst, r, skin.Gold)
	frame(dst, r.Inset(9), skin.Brass)
	title := ""
	line := func(y int, s string, size int, c color.NRGBA) { text(dst, box(756, y, 1048, 63), s, size, c, true) }
	switch d.action {
	case mapNew:
		title = "New map"
		line(451, "Generate both planes", 44, skin.Cream)
		line(505, "Land size changes the amount of land on a 60 × 40 map.", 33, skin.Quiet)
		line(685, "Or start with two blank planes", 38, skin.Cream)
		line(883, "You can mark starting cities after creating the map.", 33, skin.Quiet)
	case mapOpen:
		title = "Open map"
		if len(d.names) == 0 {
			line(580, "No maps saved yet", 46, skin.Cream)
			line(659, "Use Save to add both planes to your library.", 34, skin.Quiet)
		} else if len(d.names) > mapPage {
			line(916, fmt.Sprintf("Page %d of %d", d.index/mapPage+1, (len(d.names)+mapPage-1)/mapPage), 32, skin.Quiet)
		}
	case mapSaveAs:
		title = "Save map"
		line(525, "Map name", 43, skin.Cream)
		fill(dst, mapNameBox, ink)
		frame(dst, mapNameBox, skin.Brass)
		field := mapNameBox.Inset(17)
		if d.selected && len(d.input) > 0 {
			fill(dst, field, skin.Selected)
		}
		name := string(d.input)
		if !d.selected && a.tick%60 < 32 {
			name += "|"
		}
		text(dst, field.Inset(6), name, 46, skin.Cream, false)
		line(757, "Arcanus and Myrror will appear together in New Game.", 34, skin.Quiet)
	case mapDiscard:
		title = "Discard unsaved edits?"
		line(585, "Changes on both planes will be lost.", 44, skin.Cream)
		line(683, "Cancel to return to the map and save your work.", 34, skin.Quiet)
	case mapReplace:
		title = "Replace saved map?"
		line(585, string(d.input), 50, skin.Cream)
		line(683, "This replaces both planes. Existing campaigns keep their maps.", 34, skin.Quiet)
	}
	text(dst, box(701, 320, 1158, 102), title, 62, skin.Gold, true)
	if d.message != "" {
		area := box(740, 907, 1080, 84)
		if d.action == mapOpen && len(d.names) > mapPage {
			area = box(992, 907, 576, 84)
		}
		fill(dst, area, ink)
		text(dst, area.Inset(5), d.message, 32, skin.Negative, true)
	}
	for _, b := range a.dialogButtons() {
		drawMapButton(dst, b, a.cursor.In(b.r))
	}
}

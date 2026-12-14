package setup

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

var presetTabs = [...]struct {
	label string
	rect  image.Rectangle
}{
	{"Wizard", image.Rect(7, 8, 38, 21)},
	{"Spells", image.Rect(40, 8, 69, 21)},
	{"Research", image.Rect(71, 8, 109, 21)},
}

func drawPresetSlot(dst *ebiten.Image, r image.Rectangle, item *wizardPreset, selected bool) {
	w := &item.wizard
	uilib.DrawHDButton(dst, r, "", false, 1)
	ink := skin.Cream
	if selected {
		skin.Fill(dst, r.Inset(1), skin.Selected, 1)
		skin.Outline(dst, r, skin.Gold, 1)
		ink = skin.Gold
	}
	x, y := r.Min.X, r.Min.Y
	tile := image.Rect(x+2, y+1, x+17, y+16)
	skin.Image(dst, skin.Wizard(int(w.Base)), tile, 1)
	skin.Outline(dst, tile, skin.Brass, .8)
	// Standing spines alongside the portrait stay legible at window size.
	books := w.TotalBooks()
	first := r.Max.X - 3 - books*3
	label := image.Rect(x+19, y, first-2, y+17)
	top, bottom := y+3, y+14
	if books > 0 && skin.LabelWidth(item.label, 7) > label.Dx() {
		// Give long and disambiguated names the full width above the books.
		label = image.Rect(x+19, y, r.Max.X-3, y+10)
		first = label.Min.X + (label.Dx()-books*3)/2
		top, bottom = y+9, y+16
	}
	skin.Center(dst, item.label, label, 9.2, ink, 1)
	for _, b := range w.Books {
		for n := range b.Count {
			skin.SpellbookSpine(dst, image.Rect(first, top, first+3, bottom), b.Magic, n, 1)
			first += 3
		}
	}
}

type presetLine struct {
	school data.MagicType
	title  string
	spell  spellbook.Spell
}

// The research tab lists just the spells still to learn. A full-realm
// caption depends on the actual pool plus known spells, not book totals.
func (p *presetPicker) showTab(i int) {
	p.tab = i
	p.lines = nil
	p.spellCount = 0
	p.detail.top, p.detail.total, p.detail.wheel, p.detail.dragging = 0, 0, 0, false
	if i == 0 {
		return
	}
	w := &p.entries[p.selected].wizard
	all := p.s.Spells
	known := w.InitialKnownSpells(all)
	add := func(m data.MagicType) {
		initial := known.GetSpellsByMagic(m)
		spells := initial
		heading := m.String()
		if i == 2 {
			realm := all.GetSpellsByMagic(m)
			if m == data.ArcaneMagic {
				spells = realm.Copy()
				spells.RemoveSpells(initial)
			} else {
				spells = w.StartingResearch.GetSpellsByMagic(m)
			}
			total := len(initial.Spells) + len(spells.Spells)
			if total == len(realm.Spells) {
				heading += "  ·  All spells"
			} else {
				heading += fmt.Sprintf("  ·  %d of %d", total, len(realm.Spells))
			}
		} else if m == data.ArcaneMagic {
			heading = "Automatic spells"
		} else if w.MagicLevel(m) == MaxPicks {
			// Show the two uncommon and one rare picks before the automatic commons.
			spells.RemoveSpells(initial.GetSpellsByRarity(spellbook.SpellRarityCommon))
			heading += "  ·  Chosen spells"
		}
		if len(spells.Spells) == 0 {
			return
		}
		p.spellCount += len(spells.Spells)
		p.lines = append(p.lines, presetLine{school: m, title: heading})
		spells.SortByRarity()
		for _, sp := range spells.Spells {
			p.lines = append(p.lines, presetLine{school: m, spell: sp})
		}
	}
	for _, b := range w.Books {
		add(b.Magic)
	}
	if i == 1 && len(w.Books) == 1 && w.Books[0].Count == MaxPicks {
		m := w.Books[0].Magic
		p.spellCount += len(known.GetSpellsByMagic(m).GetSpellsByRarity(spellbook.SpellRarityCommon).Spells)
		p.lines = append(p.lines, presetLine{school: m, title: "All common " + m.String() + " spells"})
	}
	add(data.ArcaneMagic)
	p.detail.total = len(p.lines)
}

func (p *presetPicker) drawPreview(dst *ebiten.Image) {
	w := &p.entries[p.selected].wizard
	pic := skin.Wizard(int(w.Base))
	if p.tab == 0 {
		r := image.Rect(19, 26, 97, 104)
		drawPortrait(dst, pic, r)
		skin.Outline(dst, r, skin.Brass, 1)
		skin.Outline(dst, r.Inset(-2), skin.Gold, .5)
		skin.Center(dst, p.entries[p.selected].label, image.Rect(9, 107, 108, 121), 11, skin.Gold, 1)
		drawCollection(dst, w)
		return
	}
	r := image.Rect(9, 26, 31, 48)
	skin.Image(dst, pic, r, 1)
	skin.Outline(dst, r, skin.Brass, 1)
	skin.Text(dst, p.entries[p.selected].label, image.Rect(34, 25, 108, 38), 9.8, skin.Gold, 1)
	caption := fmt.Sprintf("%d starting spells", p.spellCount)
	if p.tab == 2 {
		caption = fmt.Sprintf("%d to research", p.spellCount)
	}
	skin.Text(dst, caption, image.Rect(34, 38, 108, 47), 7.4, skin.Quiet, 1)
	skin.Line(dst, 9, 50, 98, .9)
	for i, line := range p.lines[p.detail.top:min(len(p.lines), p.detail.top+p.detail.visible)] {
		y := 52 + 11*i
		r := image.Rect(9, y, 104, y+11)
		if !line.spell.Valid() {
			skin.Fill(dst, r, skin.Field, .87)
			skin.Icon(dst, skin.School(line.school), 10, y, 10, 1)
			skin.Text(dst, line.title, image.Rect(23, y, 103, y+11), 7.6, schoolColor(line.school), 1)
		} else {
			name := line.spell.DisplayName()
			skin.Icon(dst, skin.Symbol(name), 11, y+1, 9, 1)
			skin.Text(dst, name, image.Rect(23, y, 103, y+11), 7.6, skin.Cream, 1)
		}
	}
}

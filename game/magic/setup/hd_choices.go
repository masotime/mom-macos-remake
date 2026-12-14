package setup

import (
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// Rows use their input rectangles as the source of truth. Names and costs
// stay inside them even when the original LBX font has shorter glyphs.
func hdChoice(dst *ebiten.Image, r image.Rectangle, title, cost string, selected, enabled bool) {
	c := skin.Cream
	bg, edge := skin.Field, skin.Brass
	if !enabled {
		c = color.NRGBA{137, 157, 151, 255}
	}
	if selected {
		bg, edge, c = skin.Selected, skin.Gold, skin.Gold
	}
	if hover(r) {
		bg = color.NRGBA{37, 74, 70, 255}
		edge = skin.Gold
	}
	skin.Fill(dst, r, bg, .84)
	skin.Outline(dst, r, edge, .64)
	y := (r.Min.Y + r.Max.Y) / 2
	size := min(15, r.Dy()-1)
	light := float32(1)
	if !enabled && !selected {
		light = .48
	}
	skin.Icon(dst, skin.Symbol(title), r.Min.X+1, y-size/2, size, light)
	if selected {
		// A check remains visible on selected spells even with no picks left.
		skin.Icon(dst, skin.Symbol("OK"), r.Min.X, r.Max.Y-6, 6, 1)
		skin.Outline(dst, r, skin.Gold, 1)
	}
	stop := r.Max.X - 2
	if cost != "" {
		stop -= 7
		skin.Center(dst, cost, image.Rect(stop, r.Min.Y, r.Max.X-1, r.Max.Y), 6.8, c, 1)
	}
	skin.Text(dst, title, image.Rect(r.Min.X+size+2, r.Min.Y, stop, r.Max.Y), min(8.7, float64(r.Dy())*.72), c, 1)
}

func hdNext(e *uilib.UIElement, left func() int) {
	e.Rect = nextBox
	e.Draw = func(e *uilib.UIElement, dst *ebiten.Image) {
		n := left()
		caption := fmt.Sprintf("%d picks left", n)
		if n == 1 {
			caption = "1 pick left"
		}
		skin.Center(dst, caption, image.Rect(122, 178, 234, 193), 8.5, skin.Gold, 1)
		a := float32(1)
		if n > 0 {
			a = .56
		}
		uilib.DrawHDButton(dst, e.Rect, "OK", false, a)
	}
}

func retortRect(index int) image.Rectangle {
	x, y := 122+63*(index/6), 27+11*(index%6)
	return image.Rect(x, y, x+61, y+10)
}

func spellRect(i int, rare, advanced bool) image.Rectangle {
	x := 122 + i/5*95
	step, top := 22, 48
	if advanced {
		step, top = 11, 39
	}
	if rare {
		top += 73
	}
	y := top + (i%5)*step
	return image.Rect(x, y, x+92, y+step-1)
}

func spellTitle(dst *ebiten.Image, m data.MagicType, info ChooseSpellInfo, common, uncommon, rare int) {
	heading := func(name string, limit, left, y int) {
		if limit == 0 {
			return
		}
		skin.Text(dst, fmt.Sprintf("%s   %d / %d", name, limit-left, limit), image.Rect(122, y, 310, y+13), 8.5, schoolColor(m), 1)
	}
	heading("Common", info.CommonMax, common, 30)
	heading("Uncommon", info.UncommonMax, uncommon, 25)
	heading("Rare", info.RareMax, rare, 98)
}

// Keep choices made by hand. Fill vacancies from the realm defaults,
// with a random fallback when no original preference is available.
func (order StartingOrder) keepSpells(out *spellbook.Spells, previous, choices spellbook.Spells, count int) {
	if count <= 0 {
		return
	}
	for _, spell := range choices.Spells {
		if previous.HasSpell(spell) && out.AddSpell(spell) {
			count--
			if count == 0 {
				return
			}
		}
	}
	for _, id := range order {
		if out.AddSpell(choices.FindById(id)) {
			count--
			if count == 0 {
				return
			}
		}
	}
	for _, i := range rand.Perm(len(choices.Spells)) {
		if out.AddSpell(choices.Spells[i]) {
			count--
			if count == 0 {
				return
			}
		}
	}
}

func (w *WizardCustom) hdSchoolDefaults(m data.MagicType, info ChooseSpellInfo) {
	previous := w.StartingSpells.GetSpellsByMagic(m)
	w.StartingSpells.RemoveSpellsByMagic(m)
	if w.MagicLevel(m) == MaxPicks {
		w.StartingSpells.AddAllSpells(info.CommonSpells)
	}
	info.order.keepSpells(&w.StartingSpells, previous, info.CommonSpells, info.CommonMax)
	info.order.keepSpells(&w.StartingSpells, previous, info.UncommonSpells, info.UncommonMax)
	info.order.keepSpells(&w.StartingSpells, previous, info.RareSpells, info.RareMax)
}

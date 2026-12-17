package cityview

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

const ledgerCapacity = 10

type ledger struct {
	kind                EmpireResource
	account             account
	rows                []accountEntry
	page                int
	itemize, hasDetails bool
}

func (l *ledger) selectAccount(p *player.Player, world EmpireEconomy, kind EmpireResource) {
	l.kind = kind
	l.account = empireAccount(p, world, kind)
	l.itemize = false
	l.rows = l.account.rows(false, l.capacity())
	l.hasDetails = len(l.rows) < len(l.account.entries)
	l.page = 0
	if kind == EmpirePower && len(l.account.entries) <= l.capacity() {
		l.toggle()
	}
}

// Keep the subtotal and its adjustments directly above the total, even
// while paging through individual costs. Training has a single source
// (power allocation) and uses the lower half for the casting breakdown.
func (l *ledger) footer() (top, step, total int) {
	n := len(l.account.adjustments)
	if l.account.casting != nil {
		return 83 - n*12, 12, 83
	}
	if n == 0 {
		return 140, 0, 140
	}
	step = max(7, 11-n)
	return 140 - (n+1)*step, step, 140
}

func (l *ledger) capacity() int {
	top, _, _ := l.footer()
	limit := ledgerCapacity
	if !l.itemize && l.kind == EmpireGold {
		limit = 13
	}
	return max(1, min(limit, (top-60)/6))
}
func (l *ledger) pages() int { return resourcePageCount(len(l.rows), l.capacity()) }
func (l *ledger) turn(n int) { l.page = max(0, min(l.pages()-1, l.page+n)) }
func (l *ledger) toggle() {
	if !l.hasDetails {
		return
	}
	l.itemize = !l.itemize
	l.rows = l.account.rows(l.itemize, l.capacity())
	l.page = 0
}
func (l *ledger) visible() []accountEntry {
	size := l.capacity()
	start := l.page * size
	return l.rows[start:min(len(l.rows), start+size)]
}

func ledgerTab(kind EmpireResource) image.Rectangle {
	x := 25 + int(kind)*46
	return image.Rect(x, 28, x+41, 43)
}

// Both the city and the wide HUD use this modal on their own UI. Its
// controls never issue orders on the map or alter production in a city.
func ShowEmpireReport(ui *uilib.UI, p *player.Player, world EmpireEconomy, kind EmpireResource) {
	// A standalone city preview has no map or foreign enchantment provider.
	available := func(r EmpireResource) bool { return world != nil || r == EmpireGold || r == EmpireFood }
	if !available(kind) {
		return
	}
	var l ledger
	l.selectAccount(p, world, kind)
	group := uilib.MakeGroup()
	layer := ui.GetHighestLayerValue() + 1
	fade := ui.MakeFadeIn(6)
	closed := false
	close := func(*uilib.UIElement) {
		if !closed {
			closed = true
			fade = ui.MakeFadeOut(5)
			ui.AddDelay(5, func() { ui.RemoveGroup(group) })
		}
	}
	box := image.Rect(15, 4, 305, 196)
	sheet := &uilib.UIElement{
		Layer: layer, Rect: image.Rect(0, 0, 320, 200), Escape: close, RightClick: close,
		LeftClick: func(e *uilib.UIElement) {
			if !image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(box)) {
				close(e)
			}
		},
		Scroll: func(_ *uilib.UIElement, _, dy float64) {
			if dy < 0 {
				l.turn(1)
			} else if dy > 0 {
				l.turn(-1)
			}
		},
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			a := fade()
			uilib.DrawHDPanel(dst, box, a)
			l.draw(dst, p, a)
		},
	}
	sheet.OnModalKeys(func(keys []ebiten.Key) {
		if closed {
			return
		}
		for _, key := range keys {
			switch key {
			case ebiten.KeyArrowLeft, ebiten.KeyArrowRight, ebiten.KeyTab:
				d := 1
				if key == ebiten.KeyArrowLeft || (key == ebiten.KeyTab && ebiten.IsKeyPressed(ebiten.KeyShift)) {
					d = -1
				}
				next := (l.kind + EmpireResource(d) + empireResourceCount) % empireResourceCount
				for !available(next) {
					next = (next + EmpireResource(d) + empireResourceCount) % empireResourceCount
				}
				l.selectAccount(p, world, next)
			case ebiten.KeyPageDown, ebiten.KeyArrowDown:
				l.turn(1)
			case ebiten.KeyPageUp, ebiten.KeyArrowUp:
				l.turn(-1)
			case ebiten.KeyHome:
				l.page = 0
			case ebiten.KeyEnd:
				l.page = l.pages() - 1
			case ebiten.KeyEnter, ebiten.KeyNumpadEnter:
				close(sheet)
			}
		}
	})
	group.AddElement(sheet)
	for r := EmpireGold; r < empireResourceCount; r++ {
		group.AddElement(&uilib.UIElement{
			Layer: layer, Order: 1, Rect: ledgerTab(r),
			LeftClick: func(*uilib.UIElement) {
				if !closed && l.kind != r && available(r) {
					l.selectAccount(p, world, r)
				}
			},
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				a := fade()
				if !available(r) {
					a *= .4
				}
				lit := l.kind == r
				skin.Inset(dst, e.Rect, lit || ui.TooltipElement == e, a)
				ink := skin.Cream
				if lit {
					ink = skin.Gold
					skin.Outline(dst, e.Rect, skin.Gold, a)
				}
				var icon *ebiten.Image
				switch r {
				case EmpirePower:
					icon = skin.School(data.ArcaneMagic)
				case EmpireResearch:
					icon = skin.Emblem(1)
				case EmpireSkill:
					icon = skin.Badge(skin.Staff)
				default:
					icon = skin.Emblem(7 + int(r))
				}
				skin.Icon(dst, icon, e.Rect.Min.X+1, 31, 9, a)
				text := e.Rect
				text.Min.X += 10
				text.Max.X--
				skin.Center(dst, r.String(), text, 7.2, ink, a)
			},
		})
	}
	button := func(x, w int, state func() (string, bool), act func()) {
		group.AddElement(&uilib.UIElement{
			Rect: image.Rect(x, 171, x+w, 185), Layer: layer, Order: 1,
			LeftClick: func(*uilib.UIElement) {
				if _, enabled := state(); !closed && enabled {
					act()
				}
			},
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				name, enabled := state()
				if name == "" {
					return
				}
				a := fade()
				if !enabled {
					a *= .38
				}
				uilib.DrawHDButton(dst, e.Rect, name, false, a)
			},
		})
	}
	button(25, 55, func() (string, bool) {
		if !l.hasDetails {
			return "", false
		}
		if l.itemize {
			return "Summary", true
		}
		return "Itemize", true
	}, l.toggle)
	button(98, 38, func() (string, bool) {
		if l.pages() == 1 {
			return "", false
		}
		return "Prev", l.page > 0
	}, func() { l.turn(-1) })
	button(184, 38, func() (string, bool) {
		if l.pages() == 1 {
			return "", false
		}
		return "Next", l.page+1 < l.pages()
	}, func() { l.turn(1) })
	button(240, 55, func() (string, bool) { return "Close", true }, func() { close(sheet) })
	ui.AddGroup(group)
}

func (l *ledger) draw(dst *ebiten.Image, p *player.Player, a float32) {
	skin.Text(dst, "Empire income", image.Rect(26, 10, 122, 26), 12, skin.Gold, a)
	reserve := ""
	switch l.kind {
	case EmpireGold:
		reserve = fmt.Sprintf("%d GP in treasury", p.Gold)
	case EmpireMana:
		reserve = fmt.Sprintf("%d MP in reserve", p.Mana)
	case EmpireFood:
		reserve = "After army upkeep"
	case EmpirePower:
		reserve = "Before allocation"
	case EmpireResearch:
		reserve = "Research points"
		if !p.ResearchingSpell.Valid() {
			reserve = "Base research"
		}
	case EmpireSkill:
		reserve = "Training points"
	}
	skin.Center(dst, reserve, image.Rect(122, 10, 203, 26), 8, skin.Cream, a)
	net, ink := balanceText(l.account.net())
	skin.Center(dst, "Net   "+net+" / turn", image.Rect(204, 10, 295, 26), 9.5, ink, a)
	skin.Text(dst, "Source", image.Rect(28, 45, 116, 55), 7.7, skin.Gold, a)
	skin.Text(dst, "Details", image.Rect(121, 45, 199, 55), 7.7, skin.Gold, a)
	skin.Center(dst, "Income", image.Rect(201, 45, 244, 55), 7.7, skin.Gold, a)
	skin.Center(dst, "Expenses", image.Rect(246, 45, 294, 55), 7.7, skin.Gold, a)
	skin.Line(dst, 25, 55, 270, a)
	number := func(value float64, expense bool, y, h int, size float64) {
		x := 201
		if expense {
			x = 248
		}
		ink := skin.Quiet
		if value > 0 {
			ink = skin.Positive
		} else if value < 0 {
			ink = skin.Negative
		}
		label := rateText(float32(value))
		if value > 0 {
			label = "+" + label
		}
		skin.Center(dst, label, image.Rect(x, y, x+43, y+h), size, ink, a)
	}
	top, adjustmentStep, totalY := l.footer()
	if l.account.casting != nil {
		if len(l.rows) == 0 {
			skin.Center(dst, "No power allocated to training", image.Rect(25, 57, 295, 81), 8, skin.Quiet, a)
		}
	} else if len(l.rows) == 0 {
		skin.Center(dst, "No income or expenses this turn", image.Rect(25, 78, 295, 112), 9, skin.Quiet, a)
	}
	drawEntry := func(row accountEntry, y, height int) {
		size := min(8.0, float64(height)*.87)
		skin.Text(dst, row.source, image.Rect(28, y, 118, y+height), size, skin.Cream, a)
		skin.Text(dst, row.origin, image.Rect(121, y, 199, y+height), size, skin.Quiet, a)
		number(row.change, row.expense, y, height, size)
	}
	step := min(12, (top-60)/min(l.capacity(), max(1, len(l.rows))))
	for i, row := range l.visible() {
		y := 57 + i*step
		if i%2 == 0 {
			skin.Fill(dst, image.Rect(25, y, 295, y+step), skin.Selected, .34*a)
		}
		drawEntry(row, y, step)
	}
	if len(l.account.adjustments) > 0 {
		skin.Line(dst, 25, top-1, 270, a)
		y := top
		if l.account.casting == nil {
			income, costs := l.account.subtotals()
			size := min(8., float64(adjustmentStep)*.87)
			skin.Fill(dst, image.Rect(25, y, 295, y+adjustmentStep), skin.Selected, .52*a)
			skin.Text(dst, "Empire subtotal", image.Rect(28, y, 118, y+adjustmentStep), size, skin.Gold, a)
			skin.Text(dst, "Before adjustments", image.Rect(121, y, 199, y+adjustmentStep), size, skin.Quiet, a)
			number(income, false, y, adjustmentStep, size)
			number(-costs, true, y, adjustmentStep, size)
			y += adjustmentStep
		}
		for _, row := range l.account.adjustments {
			drawEntry(row, y, adjustmentStep)
			y += adjustmentStep
		}
	}
	skin.Line(dst, 25, totalY-1, 270, a)
	skin.Text(dst, "Total per turn", image.Rect(28, totalY, 191, totalY+13), 8.5, skin.Gold, a)
	number(l.account.income, false, totalY, 13, 8.5)
	number(-l.account.expenses, true, totalY, 13, 8.5)
	if c := l.account.casting; c != nil {
		c.draw(dst, a)
	}
	skin.Center(dst, l.account.note, image.Rect(26, 154, 294, 166), 7.3, skin.Cream, a)
	if l.pages() > 1 {
		skin.Center(dst, fmt.Sprintf("%d / %d", l.page+1, l.pages()), image.Rect(137, 171, 183, 185), 8, skin.Quiet, a)
	}
}

func (c *castingSummary) draw(dst *ebiten.Image, a float32) {
	skin.Line(dst, 25, 97, 270, a)
	skin.Text(dst, "Casting skill", image.Rect(28, 99, 149, 110), 8, skin.Gold, a)
	wizard := "Wizard"
	if c.archmage {
		wizard = "Wizard (Archmage +10)"
	}
	for i, row := range []struct{ name, amount string }{
		{wizard, fmt.Sprint(c.wizard)},
		{"Fortress heroes", fmt.Sprintf("%+d", c.fortress)},
		{"Overland", fmt.Sprint(c.wizard + c.fortress)},
	} {
		y := 111 + i*13
		if i == 2 {
			skin.Fill(dst, image.Rect(25, y, 147, y+13), skin.Selected, .34*a)
		}
		skin.Text(dst, row.name, image.Rect(28, y, 118, y+13), 7.7, skin.Cream, a)
		skin.Center(dst, row.amount, image.Rect(118, y, 147, y+13), 8, skin.Cream, a)
	}
	skin.Text(dst, "Fortress aid at turn end", image.Rect(157, 99, 295, 110), 8, skin.Gold, a)
	if len(c.heroes) == 0 {
		skin.Text(dst, "No casters at the fortress", image.Rect(157, 111, 295, 124), 7.5, skin.Quiet, a)
	}
	step := min(13, 42/max(1, len(c.heroes)))
	for i, h := range c.heroes {
		y := 111 + i*step
		size := min(7.7, float64(step)*.87)
		skin.Text(dst, h.name, image.Rect(157, y, 222, y+step), size, skin.Cream, a)
		skin.Center(dst, fmt.Sprintf("%d ÷ 2", h.skill), image.Rect(222, y, 261, y+step), size, skin.Quiet, a)
		skin.Center(dst, fmt.Sprintf("+%d", h.help), image.Rect(262, y, 295, y+step), size, skin.Positive, a)
	}
}

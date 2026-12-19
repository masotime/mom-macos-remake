package cityview

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	land "github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// All three city panels bind only visible rows. Moving the list never
// moves a mouse target onto an unrelated button or building.
const cityMagicRows = 5

type spellWindow struct {
	area         image.Rectangle
	first, count int
}

func (w spellWindow) end() int        { return max(0, w.count-cityMagicRows) }
func (w *spellWindow) move(delta int) { w.first = max(0, min(w.end(), w.first+delta)) }

func (w spellWindow) row(slot int) image.Rectangle {
	if slot < 0 || slot >= cityMagicRows || slot+w.first >= w.count {
		return image.Rectangle{}
	}
	right := w.area.Max.X
	if w.end() > 0 {
		right -= 10
	}
	dy := w.area.Dy()
	top := w.area.Min.Y
	return image.Rect(w.area.Min.X, top+dy*slot/cityMagicRows, right, top+dy*(slot+1)/cityMagicRows)
}
func (w spellWindow) arrow(dir int) image.Rectangle {
	x, y := w.area.Max.X-9, w.area.Min.Y
	if dir > 0 {
		y = w.area.Max.Y - 10
	}
	return image.Rect(x, y, x+9, y+10)
}

type cityMagicList struct {
	group       *ui.UIElementGroup
	book        *help.Help
	viewer      data.BannerType
	layer       ui.UILayer
	fade        util.AlphaFadeFunc
	selectSpell func(citylib.Enchantment)
}

func orderedMagic(city *citylib.City) []citylib.Enchantment {
	return slices.SortedFunc(slices.Values(city.Enchantments.Values()), func(a, b citylib.Enchantment) int {
		return cmp.Or(cmp.Compare(a.Enchantment.Name(), b.Enchantment.Name()), cmp.Compare(a.Owner, b.Owner))
	})
}

type magicEntry struct {
	label string
	spell citylib.Enchantment
	plant *citylib.NightshadeProtection
	art   *ebiten.Image
}

func (l cityMagicList) entries(city *citylib.City) []magicEntry {
	var rows []magicEntry
	n := city.Nightshade()
	// Keep the passive defense above the scroll fold. Only the owner
	// sees inactive deposits and the reason they are unavailable.
	if n.Active() > 0 || (n.Usable+n.Corrupted > 0 && l.viewer == city.GetBanner()) {
		rows = append(rows, magicEntry{label: "Nightshade", plant: &n, art: land.Bonus(data.BonusNightshade)})
	}
	for _, spell := range orderedMagic(city) {
		label := spell.Enchantment.Name()
		rows = append(rows, magicEntry{label: label, spell: spell, art: skin.Symbol(label)})
	}
	return rows
}

func (r magicEntry) controlledBy(viewer data.BannerType) bool {
	return r.spell.Enchantment != data.CityEnchantmentNone && r.spell.Owner == viewer
}

func (r magicEntry) hint() string {
	if n := r.plant; n != nil {
		switch {
		case n.Active() > 0:
			return fmt.Sprintf("Dispel strength %d", n.Strength())
		case n.Usable == 0:
			return "Purify the corrupted Nightshade."
		default:
			return "Build a Shrine or a qualifying guild."
		}
	}
	return ""
}

func nightshadeHelp(c *citylib.City, n citylib.NightshadeProtection, own bool) help.HelpEntry {
	title := fmt.Sprintf("Nightshade   ·   Dispel strength %d", n.Strength())
	var lines []string
	if n.Active() > 0 {
		text := fmt.Sprintf("%d active patches provide 100 strength each.", n.Active())
		if n.Active() == 1 {
			text = "One patch provides 100 dispel strength."
		}
		if i := c.BuildingInfo.GetBuildingIndex(n.Building); own && i >= 0 && i < len(c.BuildingInfo) && c.BuildingInfo[i].Name != "" {
			text += " The " + c.BuildingInfo[i].Name + " lets this town use Nightshade."
		}
		lines = append(lines, text)
	} else {
		lines = append(lines, "Nightshade is inactive here.")
	}
	if own && n.Building == building.BuildingNone {
		lines = append(lines, "Build a Shrine, Temple, Parthenon, Cathedral, Oracle, Sage’s Guild, Animist’s Guild, Alchemist’s Guild or Wizard’s Guild to use Nightshade.")
	}
	if own && n.Corrupted > 0 {
		lines = append(lines, "Purify corrupted Nightshade to make it usable again. Each patch adds 100 strength once activated.")
	}
	lines = append(lines, "Active Nightshade can block hostile magic as it arrives. Each turn it also tries to remove every enemy enchantment on the town. Stronger spells are harder to dispel.")
	return help.HelpEntry{Headline: title, Text: strings.Join(lines, "\n")}
}

func (l cityMagicList) details(c *citylib.City, r magicEntry) []help.HelpEntry {
	if r.plant != nil {
		return []help.HelpEntry{nightshadeHelp(c, *r.plant, l.viewer == c.GetBanner())}
	}
	name := r.spell.Enchantment.SpellName()
	var entries []help.HelpEntry
	if c.CityServices != nil {
		entries = c.CityServices.GetSpellByName(name).HelpEntries(l.book)
	}
	if len(entries) == 0 {
		entries = l.book.GetEntriesByName(name)
	}
	if len(entries) == 0 {
		return []help.HelpEntry{{Headline: r.label, Text: fmt.Sprintf("Upkeep   %d mana per turn", r.spell.Enchantment.UpkeepMana())}}
	}
	// All five wards share the Spell Ward article and rarity.
	entries[0].Headline = r.label
	// Here the ward is already active, so describe the selected realm.
	// Keep the spellbook facts above the effect text.
	var effect string
	switch name {
	case "Spell Ward":
		realm := strings.TrimSuffix(r.label, " Ward")
		effect = fmt.Sprintf("Protects this town against hostile %s spells that allow a ward check. Fantastic creatures of %s cannot enter the town.", realm, realm)
	case "Gaia's Blessing":
		effect = "Increases food capacity from terrain by 50%, doubles the production bonus from forests and Nature nodes, and reduces unrest by two.\nEach turn, every nearby corrupted square has a 20% chance to heal. Deserts can become grasslands and volcanoes can become hills, each with a 10% chance per turn."
	}
	if effect != "" {
		body := entries[0].Text
		entries[0].Text = body[:strings.LastIndexAny(body, "\x14\n")+1] + effect
	}
	if c.Outpost && c.GetBanner() == l.viewer {
		without := TownSnapshot(c)
		without.CancelEnchantment(r.spell.Enchantment, r.spell.Owner)
		growth, loss := c.OutpostChances()
		baseGrowth, baseLoss := without.OutpostChances()
		if growth != baseGrowth {
			entries[0].Text += fmt.Sprintf("\nMonthly chance to gain houses here is %d%% (%d%% without this spell).", growth, baseGrowth)
		}
		if loss != baseLoss {
			entries[0].Text += fmt.Sprintf("\nMonthly chance to lose houses here is %d%% (%d%% without this spell).", loss, baseLoss)
		}
	}
	return entries
}

func (l cityMagicList) inspect(c *citylib.City, r magicEntry) {
	choices := []ui.Selection{{Name: "Close", Cancel: true}}
	if r.controlledBy(l.viewer) {
		choices = append(choices, ui.Selection{Name: "Dismiss spell", Action: func() { l.selectSpell(r.spell) }})
	}
	l.group.AddElements(ui.MakeHDHelpWithActions(l.group, l.layer+1, r.art, l.details(c, r), choices...))
}

func (l cityMagicList) add(city *citylib.City, box image.Rectangle) {
	rows := l.entries(city)
	if l.fade == nil {
		l.fade = func() float32 { return 1 }
	}
	w := spellWindow{area: box, count: len(rows)}
	if len(rows) == 0 {
		l.group.AddElement(&ui.UIElement{Layer: l.layer, Order: 1, Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
			skin.Center(dst, "None", box, 6.5, skin.Quiet, l.fade())
		}})
		return
	}
	for i := range min(cityMagicRows, len(rows)) {
		pressed := -1
		l.group.AddElement(&ui.UIElement{Rect: w.row(i), Layer: l.layer, Order: 1,
			LeftClick: func(*ui.UIElement) { pressed = w.first + i },
			LeftClickRelease: func(e *ui.UIElement) {
				row := w.first + i
				if row == pressed && image.Pt(inputmanager.LeftReleasePosition()).In(scale.ScaleRect(e.Rect)) {
					l.inspect(city, rows[row])
				}
				pressed = -1
			},
			RightClick: func(*ui.UIElement) { l.inspect(city, rows[w.first+i]) },
			Tooltip:    func(*ui.UIElement) (string, *font.Font) { return rows[w.first+i].hint(), nil },
			Draw: func(e *ui.UIElement, dst *ebiten.Image) {
				row := rows[w.first+i]
				area := e.Rect
				a := l.fade()
				ink := skin.Cream
				if image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(area)) {
					skin.Fill(dst, area, skin.Selected, a)
					ink = skin.Gold
				}
				if row.plant == nil {
					c := row.spell.Owner.Color()
					skin.Fill(dst, image.Rect(area.Min.X, area.Min.Y+1, area.Min.X+1, area.Max.Y-1), color.NRGBA{c.R, c.G, c.B, 255}, a)
				}
				n := min(8, area.Dy())
				skin.Icon(dst, row.art, area.Min.X+2, area.Min.Y, n, a)
				area.Min.X += n + 3
				if row.plant != nil {
					badge := area
					badge.Min.X = area.Max.X - 16
					text := strconv.Itoa(row.plant.Strength())
					if row.plant.Active() == 0 {
						badge.Min.X -= 4
						text, ink = "Inactive", skin.Quiet
					}
					area.Max.X = badge.Min.X - 1
					skin.OutlinedText(dst, row.label, area, 6.6, color.NRGBA{A: 255}, color.NRGBA{245, 247, 244, 255}, a)
					skin.Center(dst, text, badge, 6.2, ink, a)
				} else {
					skin.Text(dst, row.label, area, 6.6, ink, a)
				}
			},
		})
	}
	if w.end() == 0 {
		return
	}
	l.group.AddElement(&ui.UIElement{Layer: l.layer, Order: 1, Rect: box,
		Scroll: func(_ *ui.UIElement, _, dy float64) {
			if dy < 0 {
				w.move(1)
			} else if dy > 0 {
				w.move(-1)
			}
		},
		Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
			x := box.Max.X - 5
			top, height := box.Min.Y+11, box.Dy()-22
			thumb := max(3, height*cityMagicRows/w.count)
			y := top + (height-thumb)*w.first/w.end()
			skin.Fill(dst, image.Rect(x, top, x+1, top+height), skin.Quiet, l.fade()*.42)
			skin.Fill(dst, image.Rect(x-1, y, x+2, y+thumb), skin.Gold, l.fade())
		},
	})
	for _, dir := range []int{-1, 1} {
		l.group.AddElement(&ui.UIElement{Layer: l.layer, Order: 2, Rect: w.arrow(dir),
			LeftClick: func(*ui.UIElement) { w.move(dir * cityMagicRows) },
			Draw: func(e *ui.UIElement, dst *ebiten.Image) {
				a := l.fade()
				active := dir < 0 && w.first > 0 || dir > 0 && w.first < w.end()
				if !active {
					a *= .32
				}
				r := scale.ScaleRect(e.Rect)
				skin.Inset(dst, e.Rect, active && image.Pt(inputmanager.MousePosition()).In(r), a)
				x, y := float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2
				dx, dy := float32(r.Dx())*.22, float32(dir)*float32(r.Dy())*.11
				c := skin.Gold
				c.A = uint8(255 * a)
				for _, s := range []float32{-1, 1} {
					vector.StrokeLine(dst, x+s*dx, y-dy, x, y+dy, 3, c, true)
				}
			},
		})
	}
}

// An outpost uses its own group so rebuilding the list leaves the garrison
// and the surrounding panel in place.
func AddOutpostSpells(hud *ui.UI, city *citylib.City, box image.Rectangle, book *help.Help, viewer data.BannerType) func() {
	var group *ui.UIElementGroup
	var rebuild func()
	rebuild = func() {
		if group != nil {
			hud.RemoveGroup(group)
		}
		group = ui.MakeGroup()
		hud.AddGroup(group)
		list := cityMagicList{group: group, book: book, viewer: viewer, layer: 1}
		list.selectSpell = func(spell citylib.Enchantment) {
			group.AddElements(ui.MakeHDDecision(group, 2, "Dismiss "+spell.Enchantment.Name()+"?", true, nil,
				ui.Selection{Name: "No", Cancel: true},
				ui.Selection{Name: "Yes", Action: func() {
					city.CancelEnchantment(spell.Enchantment, spell.Owner)
					rebuild()
				}}))
		}
		list.add(city, image.Rect(111, 55, 176, box.Dy()-7).Add(box.Min))
	}
	rebuild()
	return func() { hud.RemoveGroup(group) }
}

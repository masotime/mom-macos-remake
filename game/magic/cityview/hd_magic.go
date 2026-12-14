package cityview

import (
	"cmp"
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	land "github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/lbx"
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
	cache       *lbx.LbxCache
	images      *util.ImageCache
	layer       ui.UILayer
	fade        util.AlphaFadeFunc
	selectSpell func(citylib.Enchantment)
}

func orderedMagic(city *citylib.City) []citylib.Enchantment {
	return slices.SortedFunc(slices.Values(city.Enchantments.Values()), func(a, b citylib.Enchantment) int {
		return cmp.Or(cmp.Compare(a.Enchantment.Name(), b.Enchantment.Name()), cmp.Compare(a.Owner, b.Owner))
	})
}

func (l cityMagicList) add(city *citylib.City, box image.Rectangle) {
	type entry struct {
		label  string
		banner data.BannerType
		art    *ebiten.Image
	}
	magic := orderedMagic(city)
	var rows []entry
	for _, spell := range magic {
		label := spell.Enchantment.Name()
		rows = append(rows, entry{label, spell.Owner, skin.Symbol(label)})
	}
	if city.EffectiveNightshade() > 0 {
		rows = append(rows, entry{"Nightshade", data.BannerGreen, land.Bonus(data.BonusNightshade)})
	}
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
				if row == pressed && row < len(magic) && l.selectSpell != nil && image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(e.Rect)) {
					l.selectSpell(magic[row])
				}
				pressed = -1
			},
			RightClick: func(*ui.UIElement) {
				r := rows[w.first+i]
				entries := l.book.GetEntriesByName(r.label)
				if len(entries) > 0 {
					l.group.AddElement(ui.MakeHelpWithArt(l.group, l.cache, l.images, 2, r.art, entries[0], entries[1:]...))
				}
			},
			Draw: func(e *ui.UIElement, dst *ebiten.Image) {
				row := rows[w.first+i]
				area := e.Rect
				a := l.fade()
				ink := skin.Cream
				if image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(area)) {
					skin.Fill(dst, area, skin.Selected, a)
					ink = skin.Gold
				}
				c := row.banner.Color()
				skin.Fill(dst, image.Rect(area.Min.X, area.Min.Y+1, area.Min.X+1, area.Max.Y-1), color.NRGBA{c.R, c.G, c.B, 255}, a)
				n := min(8, area.Dy())
				skin.Icon(dst, row.art, area.Min.X+2, area.Min.Y, n, a)
				area.Min.X += n + 3
				skin.Text(dst, row.label, area, 6.6, ink, a)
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

// Outposts have no dispel action. Right-click still opens the full help entry.
func AddOutpostSpells(group *ui.UIElementGroup, city *citylib.City, box image.Rectangle, book *help.Help, cache *lbx.LbxCache, images *util.ImageCache) {
	list := cityMagicList{group: group, book: book, cache: cache, images: images, layer: 1}
	list.add(city, image.Rect(111, 55, 176, box.Dy()-7).Add(box.Min))
}

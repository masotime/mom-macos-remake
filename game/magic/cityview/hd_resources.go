package cityview

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// The label and the Made figure share a control. Costs, local balance
// and empire balance each have their own report for food and gold.
const (
	made = iota
	used
	net
	empire
)

func resourceValueRect(row, col int) image.Rectangle {
	cols := [...]int{47, 67, 86, 106, 132}
	return image.Rect(cols[col], 51+row*8, cols[col+1], 59+row*8)
}

func resourceCell(row, col int) image.Rectangle {
	r := resourceValueRect(row, col)
	if col == made {
		r.Min.X = 6
		if row != 0 && row != 2 {
			r.Max.X = 132
		}
	}
	return r
}

func rateText(rate float32) string {
	if rate == 0 {
		return "0"
	}
	n := strconv.FormatFloat(float64(rate), 'f', 2, 32)
	return strings.TrimRight(strings.TrimRight(n, "0"), ".")
}

func balanceText(n int) (string, color.NRGBA) {
	if n > 0 {
		return "+" + strconv.Itoa(n), skin.Positive
	}
	if n < 0 {
		return strconv.Itoa(n), skin.Negative
	}
	return "0", skin.Quiet
}

func resourceSymbol(title string) *ebiten.Image {
	switch title {
	case "Food", "Net food", "Citizens":
		return skin.Emblem(9)
	case "Production":
		return townsfolk()[3]
	case "Power":
		return skin.Emblem(8)
	case "Spell Research", "Research":
		return skin.Emblem(1)
	default:
		return skin.Emblem(7)
	}
}

func (s *CityScreen) hdResourceRows(ui *uilib.UI) []*uilib.UIElement {
	city := s.City
	var rows []*uilib.UIElement
	cell := func(row, col int, label, tip, value string, tone color.NRGBA, open func()) {
		rows = append(rows, &uilib.UIElement{
			Rect:      resourceCell(row, col),
			Tooltip:   func(*uilib.UIElement) (string, *font.Font) { return tip + "  " + value, nil },
			LeftClick: func(*uilib.UIElement) { open() },
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				if ui.TooltipElement == e {
					skin.Fill(dst, e.Rect, skin.Selected, .85)
				}
				r := resourceValueRect(row, col)
				if col == made {
					art := resourceSymbol(label)
					if art != nil {
						skin.Icon(dst, resourceAtSize(art, scale.Scale(7)), 7, r.Min.Y, 7, 1)
					}
					skin.Text(dst, label, image.Rect(16, r.Min.Y, r.Min.X-1, r.Max.Y), 6.9, skin.Cream, 1)
				}
				skin.Center(dst, value, r.Inset(1), 7, tone, 1)
			},
		})
	}
	report := func(title string, source func() []ResourceUsage) func() {
		return func() { ui.AddElements(resourceReport(ui, title, source())) }
	}
	balance := func(row int, kind EmpireResource, cost, local, total int, source func() []ResourceUsage, charge string, expenses func() []ResourceUsage) {
		name := kind.String()
		cell(row, made, name, name+" produced", strconv.Itoa(local+cost), skin.Gold, report(name, source))
		cell(row, used, "", charge, strconv.Itoa(cost), skin.Cream, report(charge, expenses))
		n, tint := balanceText(local)
		title := "Net " + strings.ToLower(name)
		cell(row, net, "", title+" in "+city.Name, n, tint, report(title, func() []ResourceUsage {
			return append(source(), ResourceUsage{Name: charge, Count: -cost})
		}))
		n, tint = balanceText(total)
		cell(row, empire, "", "Empire "+strings.ToLower(name)+" after upkeep", n, tint, func() {
			ShowEmpireReport(ui, s.Player, s.Economy, kind)
		})
	}
	balance(0, EmpireFood, city.RequiredFood(), city.SurplusFood(), s.Player.FoodPerTurn(), s.FoodProducers, "Citizens", func() []ResourceUsage {
		return []ResourceUsage{{Name: "Food for citizens", Count: city.RequiredFood()}}
	})
	cell(1, made, "Production", "Production", rateText(city.WorkProductionRate()), skin.Gold, report("Production", s.WorkProducers))
	balance(2, EmpireGold, city.ComputeUpkeep(), city.GoldSurplus(), s.Player.GoldPerTurn(), s.GoldProducers, "Building Maintenance", s.BuildingMaintenanceResources)
	cell(3, made, "Power", "Power", strconv.Itoa(city.ComputePower()), skin.Gold, report("Power", s.PowerProducers))
	cell(4, made, "Research", "Spell research", strconv.Itoa(city.ResearchProduction()), skin.Gold, report("Spell Research", s.ResearchProducers))
	return rows
}

func resourcePageCount(rows, capacity int) int {
	return max(1, (rows+capacity-1)/capacity)
}

func resourceValue(label string, amount float32) ResourceUsage {
	return ResourceUsage{Name: label, Count: int(amount), fraction: amount - float32(int(amount))}
}

func (u ResourceUsage) amount() float32 { return float32(u.Count) + u.fraction }

func resourceSum(all []ResourceUsage) float32 {
	var total float32
	for _, row := range all {
		total += row.amount()
	}
	return total
}

func balanceReport(all []ResourceUsage, actual int, label string) []ResourceUsage {
	adjustment := float32(actual) - resourceSum(all)
	if adjustment != 0 {
		all = append(all, resourceValue(label, adjustment))
	}
	return all
}

const reportCapacity = 14

func reportRect(n int) image.Rectangle {
	half := 35 + 4*min(reportCapacity, max(1, n))
	return image.Rect(48, 100-half, 272, 100+half)
}

// Keep the controls and the whole-report total fixed as the last page
// grows or shrinks. A page switch must not also trigger click-to-close.
func resourceReport(ui *uilib.UI, title string, resources []ResourceUsage) []*uilib.UIElement {
	if len(resources) == 0 {
		label := "No sources"
		switch title {
		case "Gold":
			label = "No gold income"
		case "Building Maintenance":
			label = "No maintenance"
		}
		resources = []ResourceUsage{{Name: label}}
	}
	box := reportRect(len(resources))
	pages := resourcePageCount(len(resources), reportCapacity)
	total, icon := resourceSum(resources), resourceSymbol(title)
	page, closed := 0, false
	alpha := ui.MakeFadeIn(7)
	var all []*uilib.UIElement
	close := func(*uilib.UIElement) {
		if closed {
			return
		}
		closed = true
		alpha = ui.MakeFadeOut(7)
		ui.AddDelay(7, func() { ui.RemoveElements(all) })
	}
	all = append(all, &uilib.UIElement{
		Layer: 1, Rect: image.Rect(0, 0, 320, 200), LeftClick: close, Escape: close,
		Scroll: func(_ *uilib.UIElement, _, dy float64) {
			if dy < 0 {
				page = min(page+1, pages-1)
			} else if dy > 0 {
				page = max(0, page-1)
			}
		},
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			first := page * reportCapacity
			rows := resources[first:min(len(resources), first+reportCapacity)]
			drawResourcePage(dst, icon, box, title, rows, total, page, pages, alpha())
		},
	})
	button := func(x int, label string, enabled func() bool, action func(*uilib.UIElement)) {
		y := box.Max.Y - 27
		all = append(all, &uilib.UIElement{
			Layer: 1, Order: 1, Rect: image.Rect(x, y, x+36, y+13),
			LeftClick: func(e *uilib.UIElement) {
				if !closed && enabled() {
					action(e)
				}
			},
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				a := alpha()
				if !enabled() {
					a *= .35
				}
				uilib.DrawHDButton(dst, e.Rect, label, false, a)
			},
		})
	}
	if pages > 1 {
		button(142, "Back", func() bool { return page > 0 }, func(*uilib.UIElement) { page-- })
		button(181, "Next", func() bool { return page+1 < pages }, func(*uilib.UIElement) { page++ })
	}
	button(220, "Close", func() bool { return true }, close)
	return all
}

func drawResourcePage(dst, icon *ebiten.Image, box image.Rectangle, title string, rows []ResourceUsage, total float32, page, pages int, a float32) {
	uilib.DrawHDHelpPanel(dst, box, a)
	left, right := box.Min.X+19, box.Max.X-19
	head := box.Min.Y + 11
	skin.Center(dst, title, image.Rect(left, head, right, head+14), 11.3, skin.Ink, a)
	y := head + 18
	skin.Line(dst, left, y-2, right-left, a)
	for _, row := range rows {
		name := row.Name
		if row.Replaced {
			name += " (Replaced)"
		}
		if row.amount() != 0 {
			skin.Icon(dst, icon, left, y, 7, a)
		}
		skin.Text(dst, name, image.Rect(left+10, y, right-31, y+7), 7.3, skin.Ink, a)
		ink := skin.Ink
		if row.amount() < 0 {
			ink = color.NRGBA{134, 29, 13, 255}
		}
		skin.Center(dst, rateText(row.amount()), image.Rect(right-29, y, right, y+7), 7.4, ink, a)
		y += 8
	}
	y = box.Max.Y - 31
	skin.Line(dst, left, y, right-left, a)
	skin.Text(dst, "Total   "+rateText(total), image.Rect(left, y+4, 140, y+17), 7.7, skin.Ink, a)
	if pages > 1 {
		v := strconv.Itoa(page+1) + " / " + strconv.Itoa(pages)
		skin.Center(dst, v, image.Rect(right-31, head, right, head+14), 7, skin.Ink, a)
	}
}

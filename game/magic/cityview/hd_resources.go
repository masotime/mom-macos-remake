package cityview

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// Fixed intervals keep the report controls usable even when a large city
// produces enough coin stacks to run past the edge of the resource panel.
func resourceRowRect(row int, right bool) image.Rectangle {
	x, end := 6, 132
	if row == 0 || row == 2 {
		if right {
			x = 70
		} else {
			end = 70
		}
	}
	return image.Rect(x, 51+row*8, end, 59+row*8)
}

func rateText(rate float32) string {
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

func drawAmount(dst, icon *ebiten.Image, r image.Rectangle, label, value string, c color.NRGBA) {
	y := r.Min.Y
	if icon != nil {
		size := scale.Scale(7)
		op := &colorm.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(float64(scale.Scale(r.Min.X+1)), float64(scale.Scale(y))+3)
		var palette colorm.ColorM
		if strings.HasPrefix(value, "-") {
			palette.ChangeHSV(0, 0, 1)
		}
		colorm.DrawImage(dst, resourceAtSize(icon, size), palette, op)
	}
	skin.Text(dst, label, image.Rect(r.Min.X+10, y, r.Max.X-20, y+8), 6.9, skin.Cream, 1)
	skin.Center(dst, value, image.Rect(r.Max.X-20, y, r.Max.X-1, y+8), 7, c, 1)
}

func resourceSymbol(title string) *ebiten.Image {
	switch title {
	case "Food", "Net food":
		return skin.Emblem(9)
	case "Production":
		return townsfolk()[3]
	case "Power":
		return skin.Emblem(8)
	case "Spell Research":
		return skin.Emblem(1)
	default:
		return skin.Emblem(7)
	}
}

func (s *CityScreen) hdResourceRows(ui *uilib.UI) []*uilib.UIElement {
	city := s.City
	var rows []*uilib.UIElement
	add := func(i int, right bool, title, label, value string, tone color.NRGBA, source func() []ResourceUsage) {
		art := resourceSymbol(title)
		rows = append(rows, &uilib.UIElement{
			Rect:      resourceRowRect(i, right),
			Tooltip:   func(*uilib.UIElement) (string, *font.Font) { return label + " " + value, s.Fonts.SmallFont },
			LeftClick: func(*uilib.UIElement) { ui.AddElements(resourceReport(ui, title, source())) },
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				if image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(e.Rect)) {
					skin.Fill(dst, e.Rect, skin.Selected, .8)
				}
				drawAmount(dst, art, e.Rect, label, value, tone)
			},
		})
	}
	add(0, false, "Food", "Food", strconv.Itoa(city.FoodProductionRate()), skin.Gold, s.FoodProducers)
	food, fc := balanceText(city.SurplusFood())
	add(0, true, "Net food", "Net food", food, fc, func() []ResourceUsage {
		return append(s.FoodProducers(), ResourceUsage{Name: "Food required", Count: -city.RequiredFood()})
	})
	add(1, false, "Production", "Production", rateText(city.WorkProductionRate()), skin.Gold, s.WorkProducers)
	add(2, false, "Building Maintenance", "Upkeep", strconv.Itoa(city.ComputeUpkeep()), skin.Gold, s.BuildingMaintenanceResources)
	gold, gc := balanceText(city.GoldSurplus())
	add(2, true, "Net gold", "Net gold", gold, gc, func() []ResourceUsage {
		return append(s.GoldProducers(), ResourceUsage{Name: "Building maintenance", Count: -city.ComputeUpkeep()})
	})
	add(3, false, "Power", "Power", strconv.Itoa(city.ComputePower()), skin.Gold, s.PowerProducers)
	add(4, false, "Spell Research", "Research", strconv.Itoa(city.ResearchProduction()), skin.Gold, s.ResearchProducers)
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

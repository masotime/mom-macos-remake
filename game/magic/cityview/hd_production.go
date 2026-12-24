package cityview

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

var (
	progressBox     = image.Rect(258, 139, 314, 184)
	recruitCostBox  = image.Rect(141, 45, 184, 55)
	buildingCostBox = image.Rect(116, 99, 155, 109)
)

// Prefer the full racial prefix on a line of its own. Other long names
// break at the most balanced word boundary, with a uniform fit per line.
func projectLines(c *city.City) (string, string) {
	name := c.ProducingString()
	if c.ProducingBuilding == building.BuildingNone {
		race := c.ProducingUnit.Race.String()
		if troop, ok := strings.CutPrefix(name, race+" "); ok {
			return race, troop
		}
	}
	first, last := "", name
	width := skin.LabelWidth(name, 6.6)
	if width > 40 {
		for i, ch := range name {
			if ch != ' ' {
				continue
			}
			a, b := name[:i], name[i+1:]
			if w := max(skin.LabelWidth(a, 6.6), skin.LabelWidth(b, 6.6)); w < width {
				first, last, width = a, b, w
			}
		}
	}
	return first, last
}

func drawProject(dst *ebiten.Image, c *city.City, tick uint64) {
	first, last := projectLines(c)
	size, labelTop := 26, 175
	if first != "" {
		size, labelTop = 22, 177
		skin.Center(dst, first, image.Rect(217, 171, 257, 177), 5.7, skin.Gold, 1)
	}
	skin.Center(dst, last, image.Rect(217, labelTop, 257, 184), 6.6, skin.Cream, 1)
	if c.ProducingBuilding == building.BuildingNone {
		r := image.Rect(237-size/2, 148, 237+size/2, 148+size)
		drawArt(dst, recruitArt(c.ProducingUnit), ebiten.DrawImageOptions{}, float64(r.Min.X), 148, float64(size), float64(size))
		border(dst, scale.ScaleRect(r).Inset(-3), brass, 3)
	} else {
		drawProjectPreview(dst, productionIndex(c.ProducingBuilding, c.Race), 237, 148+float64(size)/2, float64(size), tick)
	}
}

// The player's Buy control is disabled when next month's output will
// finish the project. AI governors use the raw price and their own rules.
func rushOffer(c *city.City) int {
	if c.ProducingTurnsLeft() < 2 {
		return 0
	}
	return c.RushCost()
}

func projectReport(c *city.City) civicReport {
	cost := c.ProjectCost()
	remaining := c.WorkRemaining()
	r := civicReport{
		title: c.Name + "   ·   " + c.ProducingString(),
		left:  "Production cost", right: "Construction", totals: true,
		summary: fmt.Sprintf("%d of %d production   ·   %d left", cost-remaining, cost, remaining),
		note:    "Buildings have a fixed cost. Buying completes the project next turn.",
	}
	if c.ProducingBuilding == building.BuildingNone {
		q := c.QuoteUnit(&c.ProducingUnit)
		r.a = append(r.a, civicRow{"Base cost", strconv.Itoa(q.Base)})
		if q.Corrupted > 0 {
			r.a = append(r.a, civicRow{fmt.Sprintf("Corrupted deposits  × %d", q.Corrupted), "0%"})
		}
		switch {
		case !q.Eligible:
			r.a = append(r.a, civicRow{"Mineral discount", "None"})
			r.note = "This unit does not receive discounts from coal or iron."
		case q.Iron+q.Coal == 0:
			r.a = append(r.a, civicRow{"Mineral discount", "0%"})
			r.note = "There is no usable coal or iron in this city's working area."
			if q.Corrupted > 0 {
				r.note = "Purify the corrupted coal or iron to restore its discount."
			}
		default:
			for _, ore := range []struct {
				kind  data.BonusType
				count int
			}{{data.BonusCoal, q.Coal}, {data.BonusIronOre, q.Iron}} {
				if ore.count > 0 {
					r.a = append(r.a, civicRow{fmt.Sprintf("%s  × %d", ore.kind, ore.count), fmt.Sprintf("%d%%", ore.kind.UnitReductionBonus()*ore.count)})
				}
			}
			if q.Dwarves {
				r.a = append(r.a, civicRow{"Dwarven mining", "×2"})
			}
			if q.MinersGuild {
				r.a = append(r.a, civicRow{"Miners Guild", "×2"})
			}
			if q.SharedLoss > 0 {
				r.a = append(r.a, civicRow{"Shared deposits", fmt.Sprintf("−%d%%", q.SharedLoss)})
			}
			if q.Discount() != q.Percent {
				r.a = append(r.a, civicRow{"Before cap", fmt.Sprintf("%d%%", q.Percent)})
			}
			r.a = append(r.a, civicRow{"Discount", fmt.Sprintf("%d%%", q.Discount())}, civicRow{"Cost reduction", fmt.Sprintf("−%d", q.Base-cost)})
			r.note = "Discounts stop at 50%. The final cost rounds down."
			if q.SharedLoss > 0 {
				r.note = "Shared deposits count half each, rounded down. The discount caps at 50%."
			}
		}
	} else {
		r.a = append(r.a, civicRow{"Base cost", strconv.Itoa(cost)}, civicRow{"Mineral discount", "None"})
	}
	r.a = append(r.a, civicRow{"Project cost", strconv.Itoa(cost)})
	work := int(c.WorkProductionRate())
	turns := strconv.Itoa(c.ProducingTurnsLeft())
	if work <= 0 && remaining > 0 {
		turns = "Stalled"
	}
	r.b = []civicRow{
		{"Production applied", strconv.Itoa(cost - remaining)},
		{"Still needed", strconv.Itoa(remaining)},
		{"Production per turn", strconv.Itoa(work)},
		{"Turns to finish", turns},
	}
	if gold := rushOffer(c); gold > 0 {
		r.b = append(r.b, civicRow{"Gold per point", strconv.Itoa(gold / remaining)}, civicRow{"Rush cost", fmt.Sprintf("%d gold", gold)})
	} else if remaining > 0 {
		r.b = append(r.b, civicRow{"Rush cost", "Not needed"})
	} else {
		r.b = append(r.b, civicRow{"Fully funded", "Next turn"})
	}
	return r
}

func durationBox(count int) image.Rectangle {
	y := 163
	if count > 7 {
		y = 174
	}
	return image.Rect(244, y, 309, y+14)
}

func projectButton(menu *ui.UI, c *city.City, box image.Rectangle) *ui.UIElement {
	show := func(*ui.UIElement) { showCivicReport(menu, projectReport(c)) }
	return &ui.UIElement{Rect: box, LeftClick: show, RightClick: show, Draw: func(e *ui.UIElement, dst *ebiten.Image) {
		if menu.GetHighestLayerValue() == 0 && image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(box)) {
			border(dst, scale.ScaleRect(box), gold, 2)
		}
	}}
}

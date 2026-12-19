package cityview

import (
	"fmt"
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

type civicRow struct{ label, value string }
type civicReport struct {
	title, summary, note string
	left, right          string
	a, b                 []civicRow
	totals               bool
}

func populationReport(c *city.City) civicReport {
	g := c.Growth()
	f := g.Capacity
	limit := "Maximum"
	if c.Citizens() > g.Limit {
		limit = "Capacity"
	}
	r := civicReport{
		title: c.Name + "   ·   Population", left: "Food capacity", right: "Monthly growth",
		totals:  true,
		summary: fmt.Sprintf("%s residents   ·   %s %s   ·   Next month %s", PopulationText(c.Population), limit, PopulationText(1000*g.Limit), PopulationText(c.NextPopulation(g.Rate))),
		note:    "Each new citizen resets progress toward the next thousand.",
	}
	capacity := func(label string, n int) {
		if n != 0 {
			r.a = append(r.a, civicRow{label, fmt.Sprintf("%+d", n)})
		}
	}
	r.a = []civicRow{{"Surrounding land", strconv.Itoa(f.Terrain)}}
	capacity("Gaia's Blessing", f.Gaia)
	capacity("Famine", f.Famine)
	capacity("Wild game", f.WildGame)
	capacity("Granary", f.Granary)
	capacity("Farmers' Market", f.Market)
	r.a = append(r.a, civicRow{"Total capacity", strconv.Itoa(f.Total())})
	if f.Total() > g.Limit {
		r.a = append(r.a, civicRow{"Citizen limit", strconv.Itoa(g.Limit)})
	}
	r.a = append(r.a, civicRow{limit, PopulationText(g.Limit * 1000)})
	switch {
	case g.AtLimit:
		r.b = append(r.b, civicRow{"At population limit", "0"})
		r.note = "Growth stops at the population limit. Check capacity again after changing the land or buildings."
	case f.Total() == 0:
		r.b = append(r.b, civicRow{"No food capacity", fmt.Sprintf("%d", g.Rate)})
		r.note = "Without food capacity the city loses 10 people per citizen each month."
	case g.FoodDeficit > 0:
		r.b = append(r.b, civicRow{"Food shortage", fmt.Sprintf("−%d food", g.FoodDeficit)})
		r.note = "Each missing unit of food costs 50 residents this month. Assign more farmers to restore growth."
	default:
		label := "Unused capacity"
		if c.Citizens() > f.Total() {
			label = "Over capacity"
			r.note = "Growth stops at exact capacity. Above it, bonuses still apply."
		}
		r.b = append(r.b, civicRow{label, fmt.Sprintf("%+d", g.Natural)})
		add := func(label string, n int, unit string) {
			if n != 0 {
				r.b = append(r.b, civicRow{label, fmt.Sprintf("%+d%s", n, unit)})
			}
		}
		add(c.Race.String(), g.Race, "")
		add("Granary", 10*f.Granary, "")
		add("Farmers' Market", 10*f.Market, "")
		if g.StreamOfLife {
			r.b = append(r.b, civicRow{"Stream of Life", "×2"})
		}
		if g.Boom {
			r.b = append(r.b, civicRow{"Population boom", "×2"})
		}
		add("Housing", g.Housing, "%")
		add("Sawmill", g.Sawmill, "%")
		add("Builders' Hall", g.BuildersHall, "%")
		add("Dark Rituals", g.DarkRituals, "%")
		if g.Difficulty != 100 {
			r.b = append(r.b, civicRow{"Difficulty", fmt.Sprintf("×%d%%", g.Difficulty)})
		}
	}
	growth := "Residents per month"
	if c.CityServices.PlagueActive(c) {
		growth = "Growth at this size"
		chance := 10 * c.PlagueLossFaces()
		r.summary = fmt.Sprintf("%s residents   ·   %s %s   ·   Plague", PopulationText(c.Population), limit, PopulationText(1000*g.Limit))
		switch {
		case c.Citizens() < 2:
			r.note = "Plague restores the town to two citizens before growth."
		case chance == 0:
			r.note = "Plague spares the last two citizens."
		case chance == 100:
			r.note = "Plague takes 1,000 residents before growth is recalculated."
		default:
			r.note = fmt.Sprintf("%d%% chance of losing 1,000 to plague before growth.", chance)
		}
	}
	r.b = append(r.b, civicRow{growth, fmt.Sprintf("%+d", g.Rate)})
	return r
}

func populationLabel(c *city.City) string {
	if c.CityServices.PlagueActive(c) {
		return fmt.Sprintf("Population   %s   ·   Plague", PopulationText(c.Population))
	}
	if c.CityServices.PopulationBoomActive(c) {
		return fmt.Sprintf("%s   (%+d)   ·   Boom", PopulationText(c.Population), c.PopulationGrowthRate())
	}
	return fmt.Sprintf("Population   %s   (%+d)", PopulationText(c.Population), c.PopulationGrowthRate())
}

func raceReport(c *city.City) civicReport {
	tax := c.ReignProvider.GetTaxRate().ToFloat()
	if c.GetBanner() == data.BannerBrown {
		tax = 1
	}
	r := civicReport{
		title:   c.Name + "   ·   " + c.Race.String(),
		summary: fmt.Sprintf("%d farmers   ·   %d workers   ·   %d rebels", c.Farmers, c.Workers, c.Rebels),
		left:    "Base rates", right: "In this city",
		note: "Farmer industry rounds up after pooling. Rebels consume food and pay no tax.",
		a: []civicRow{
			{"Food per farmer", strconv.Itoa(c.FarmerFoodProduction(1))},
			{"Industry per worker", strconv.Itoa(c.IndustryPerWorker())},
			{"Industry per farmer", "0.5"},
			{"Food per citizen", "−1"},
			{"Power per citizen", rateText(float32(c.PowerPerCitizen()))},
			{"Monthly growth", fmt.Sprintf("%+d", c.RacialGrowth())},
		},
		b: []civicRow{
			{fmt.Sprintf("Food from %d farmers", c.Farmers), strconv.Itoa(c.FoodPerFarmer() * c.Farmers)},
			{"Worker industry", rateText(c.ProductionWorkers())},
			{"Farmer industry", rateText(c.ProductionFarmers())},
			{"Food consumed", strconv.Itoa(c.RequiredFood())},
			{"Power from citizens", strconv.Itoa(c.PowerCitizens())},
			{"Tax per non-rebel", rateText(float32(tax))},
			{"Tax collected", strconv.Itoa(c.GoldTaxation())},
			{fmt.Sprintf("Unrest under %s rule", c.ReignProvider.GetRulingRace()), fmt.Sprintf("%d%%", int(math.Round(100*c.InteracialUnrest())))},
		},
	}
	switch c.Race {
	case data.RaceDwarf:
		r.a = append(r.a, civicRow{"Tax revenue", "×2"}, civicRow{"Mineral yield", "×2"})
	case data.RaceNomad:
		r.a = append(r.a, civicRow{"Trade before cap", "+50%"})
	}
	if c.FoodPerFarmer() != c.FarmerFoodProduction(1) {
		r.note = "The Animists' Guild raises food from two to three per farmer."
	}
	return r
}

func (s *CityScreen) citizenButtons(ui *uilib.UI) []*uilib.UIElement {
	button := func(x1, x2 int, label func() string, report func(*city.City) civicReport) *uilib.UIElement {
		open := func(*uilib.UIElement) { showCivicReport(ui, report(s.City)) }
		return &uilib.UIElement{Rect: image.Rect(x1, 17, x2, 26), LeftClick: open, RightClick: open, Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
			uilib.DrawHDButton(dst, e.Rect, label(), false, 1)
		}}
	}
	return []*uilib.UIElement{
		button(5, 58, func() string { return s.City.Race.String() }, raceReport),
		button(111, 211, func() string {
			return populationLabel(s.City)
		}, populationReport),
	}
}

func showCivicReport(ui *uilib.UI, r civicReport) {
	group := uilib.MakeGroup()
	fade := ui.MakeFadeIn(6)
	closing := false
	close := func(*uilib.UIElement) {
		if !closing {
			closing = true
			fade = ui.MakeFadeOut(5)
			ui.AddDelay(5, func() { ui.RemoveGroup(group) })
		}
	}
	layer := ui.GetHighestLayerValue() + 1
	n := max(4, len(r.a), len(r.b))
	step := min(12, 111/n)
	top := 100 - (80+step*n)/2
	bottom := 200 - top
	group.AddElement(&uilib.UIElement{Layer: layer, Rect: image.Rect(0, 0, 320, 200), Escape: close, LeftClick: close, RightClick: close, Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
		a := fade()
		skin.Fill(dst, image.Rect(-23, -3, 343, 203), skin.Field, .55*a)
		uilib.DrawHDPanel(dst, image.Rect(18, top, 302, bottom), a)
		skin.Center(dst, r.title, image.Rect(33, top+5, 287, top+22), 12, skin.Gold, a)
		skin.Center(dst, r.summary, image.Rect(33, top+22, 287, top+34), 8, skin.Cream, a)
		column := func(x int, title string, rows []civicRow) {
			skin.Text(dst, title, image.Rect(x+3, top+36, x+124, top+47), 9, skin.Gold, a)
			skin.Line(dst, x, top+48, 125, a)
			for i, row := range rows {
				y := top + 50 + step*i
				ink := skin.Cream
				if i == len(rows)-1 && r.totals {
					ink = skin.Gold
				}
				if i%2 == 0 {
					skin.Fill(dst, image.Rect(x, y, x+125, y+step), skin.Field, .65*a)
				}
				skin.Text(dst, row.label, image.Rect(x+3, y, x+87, y+step), 7.5, ink, a)
				skin.Center(dst, row.value, image.Rect(x+89, y, x+124, y+step), 7.8, ink, a)
			}
		}
		column(30, r.left, r.a)
		column(165, r.right, r.b)
		skin.Line(dst, 30, bottom-28, 260, a)
		skin.Text(dst, r.note, image.Rect(33, bottom-25, 234, bottom-9), 7.3, skin.Quiet, a)
	}})
	group.AddElement(&uilib.UIElement{Layer: layer, Order: 1, Rect: image.Rect(238, bottom-24, 288, bottom-11), LeftClick: close, RightClick: close, Draw: func(e *uilib.UIElement, dst *ebiten.Image) { uilib.DrawHDButton(dst, e.Rect, "Close", false, fade()) }})
	ui.AddGroup(group)
}

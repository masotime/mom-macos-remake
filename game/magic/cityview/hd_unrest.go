package cityview

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

type unrestRow struct {
	source, detail string
	rebels         int
}

// Keep the reasons visible even when the entire town is working.
func unrestRows(u city.Unrest) []unrestRow {
	if u.StreamOfLife {
		return []unrestRow{{"Stream of Life", "Prevents all unrest", 0}}
	}
	building := fmt.Sprintf("Religious %d   ·   Other %d", u.Religious, u.OtherBuildings)
	if u.PowerBonus > 0 {
		building += fmt.Sprintf("   ·   Power bonus %d", u.PowerBonus)
	}
	if u.EvilPresence {
		building = fmt.Sprintf("Evil Presence blocks religion   ·   Other %d", u.OtherBuildings)
	}
	if u.Disaster != data.EnchantmentNone {
		building = u.Disaster.String() + " replaces building relief"
	}
	rows := []unrestRow{
		{"Population", fmt.Sprintf("%d citizens × %d%%, rounded down", u.Citizens, u.Percent()), u.Base()},
		{"Buildings", building, -u.BuildingRelief()},
	}
	for _, row := range []unrestRow{
		{"City spell", "Cursed Lands", u.CursedLands},
		{"City spell", "Pestilence", u.Pestilence},
		{"City spell", "Dark Rituals", u.DarkRituals},
		{"City spell", "Gaia's Blessing", -u.GaiasBlessing},
		{"Global spell", "Just Cause", -u.JustCause},
	} {
		if row.rebels != 0 {
			rows = append(rows, row)
		}
	}
	detail := fmt.Sprintf("%d eligible   ·   %d fantastic excluded", u.Guards, u.Fantastic)
	return append(rows, unrestRow{"Garrison", detail, -u.Pairs()})
}

func unrestHint(u city.Unrest) string {
	switch {
	case u.StreamOfLife:
		return "Stream of Life keeps every citizen at work."
	case u.Pairs() == 4:
		return "Four pairs give the maximum garrison relief."
	case u.Guards%2 == 1 && u.Rebels() > 0 && u.Guards+u.Fantastic < 9:
		next := u
		next.Guards++
		if next.Rebels() < u.Rebels() {
			return "One more eligible unit completes a pair and removes one rebel."
		}
	}
	return "Each pair of normal units or heroes removes one rebel, up to four."
}

func (s *CityScreen) unrestButton(ui *uilib.UI) *uilib.UIElement {
	open := func(*uilib.UIElement) {
		town := s.City
		report := town.Unrest()
		rows := unrestRows(report)
		hint := unrestHint(report)
		rates := []string{fmt.Sprintf("Tax %d%%", report.TaxPercent), fmt.Sprintf("%s under %s rule %d%%", town.Race, town.ReignProvider.GetRulingRace(), report.RacePercent)}
		if report.FaminePercent != 0 {
			rates = append(rates, fmt.Sprintf("Famine %d%%", report.FaminePercent))
		}
		line := strings.Join(rates, "   ·   ")
		if report.StreamOfLife {
			line = "Unrest suspended"
		}
		title := town.Name + "   ·   Unrest"
		total := fmt.Sprintf("%d of %d", report.Rebels(), report.Citizens)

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
		top := 100 - (90+11*len(rows))/2
		bottom := 200 - top
		box := image.Rect(27, top, 293, bottom)
		group.AddElement(&uilib.UIElement{
			Layer: layer, Rect: image.Rect(0, 0, 320, 200), Escape: close, LeftClick: close, RightClick: close,
			Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
				a := fade()
				skin.Fill(dst, image.Rect(-23, -3, 343, 203), skin.Field, .52*a)
				uilib.DrawHDPanel(dst, box, a)
				skin.Center(dst, title, image.Rect(39, top+6, 281, top+23), 12.6, skin.Gold, a)
				skin.Center(dst, line, image.Rect(39, top+23, 281, top+34), 7.5, skin.Cream, a)
				y := top + 39
				skin.Line(dst, 40, y-2, 240, a)
				for i, row := range rows {
					if i%2 == 0 {
						skin.Fill(dst, image.Rect(40, y, 280, y+11), skin.Field, .5*a)
					}
					skin.Text(dst, row.source, image.Rect(44, y, 101, y+11), 8, skin.Cream, a)
					skin.Text(dst, row.detail, image.Rect(104, y, 251, y+11), 7.6, skin.Quiet, a)
					amount, ink := balanceText(row.rebels)
					if row.rebels > 0 {
						ink = skin.Negative
					} else if row.rebels < 0 {
						ink = skin.Positive
					}
					skin.Center(dst, amount, image.Rect(253, y, 277, y+11), 8.2, ink, a)
					y += 11
				}
				skin.Line(dst, 40, y+2, 240, a)
				skin.Text(dst, "Rebels", image.Rect(44, y+3, 110, y+17), 9, skin.Gold, a)
				skin.Center(dst, total, image.Rect(223, y+3, 278, y+17), 9, skin.Gold, a)
				skin.Text(dst, hint, image.Rect(44, bottom-28, 218, bottom-12), 7.4, skin.Cream, a)
			},
		})
		group.AddElement(&uilib.UIElement{Layer: layer, Order: 1, Rect: image.Rect(224, bottom-27, 278, bottom-13), LeftClick: close, RightClick: close, Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
			uilib.DrawHDButton(dst, e.Rect, "Close", false, fade())
		}})
		ui.AddGroup(group)
	}
	return &uilib.UIElement{Rect: image.Rect(60, 17, 109, 26), LeftClick: open, RightClick: open, Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
		uilib.DrawHDButton(dst, e.Rect, fmt.Sprintf("Unrest   ·   %d", s.City.Rebels), false, 1)
	}}
}

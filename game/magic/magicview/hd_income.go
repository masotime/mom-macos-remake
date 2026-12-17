package magicview

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// The amounts, headings and totals open the same accounts as the
// empire sidebar. Read the current split on click, including unsaved drags.
func (m *MagicScreen) EnableIncome(p *player.Player, world cityview.EmpireEconomy) {
	if m.UI == nil || world == nil {
		return
	}
	link := func(r image.Rectangle, kind cityview.EmpireResource, hint string) {
		m.UI.AddElement(&uilib.UIElement{
			Rect: r, Order: 2,
			Tooltip:   func(*uilib.UIElement) (string, *font.Font) { return hint, nil },
			LeftClick: func(*uilib.UIElement) { cityview.ShowEmpireReport(m.UI, p, world, kind) },
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				if m.UI.TooltipElement == e {
					skin.Fill(dst, r, skin.Selected, .25)
					skin.Outline(dst, r, skin.Gold, 1)
				} else {
					skin.Line(dst, r.Min.X+3, r.Max.Y-1, r.Dx()-6, .65)
				}
			},
		})
	}
	for i, target := range []struct {
		kind cityview.EmpireResource
		hint string
	}{
		{cityview.EmpireMana, "Show mana from power, bonuses and upkeep."},
		{cityview.EmpireResearch, "Show research from power, buildings, heroes and spell bonuses."},
		{cityview.EmpireSkill, "Show casting skill training and Archmage bonuses."},
	} {
		x := 35 + i*47
		link(image.Rect(x-21, 65, x+21, 80), target.kind, target.hint)
		link(image.Rect(x-21, 155, x+21, 170), target.kind, target.hint)
	}
	const casting = "Show wizard skill, training and help from heroes at the fortress."
	link(image.Rect(12, 173, 103, 180), cityview.EmpireSkill, casting)
	link(image.Rect(12, 180, 103, 187), cityview.EmpireMana, "Show mana production and upkeep.")
	link(image.Rect(12, 187, 103, 195), cityview.EmpirePower, "Show power from towns, nodes and volcanoes before allocation.")
	link(image.Rect(107, 180, 230, 187), cityview.EmpireResearch, "Show sources of research and bonuses for the current spell.")
	link(image.Rect(233, 171, 310, 178), cityview.EmpireSkill, casting)
}

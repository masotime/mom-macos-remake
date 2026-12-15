package mirror

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// Rival shows the other wizard's public details and attitude toward us.
// The player's own gold and mana fields never carry over to this card.
func Rival(ui *uilib.UI, observer, rival *playerlib.Player) *uilib.UIElement {
	return RivalOver(ui, observer, rival, image.Rectangle{})
}

// RivalOver dims the parent panel during the Mirror's fade. A centered
// dialog's transparent margins can expose the wider map below.
func RivalOver(ui *uilib.UI, observer, rival *playerlib.Player, parent image.Rectangle) *uilib.UIElement {
	return hdMirror(ui, rival, false, rival.PlayerRelations[observer], parent)
}

func hdMirror(ui *uilib.UI, p *playerlib.Player, showResources bool, rel *playerlib.Relationship, parent image.Rectangle) *uilib.UIElement {
	fade := ui.MakeFadeIn(7)
	closing := false
	e := &uilib.UIElement{Rect: image.Rect(0, 0, 320, 200), Layer: 1}
	close := func(*uilib.UIElement) {
		if closing {
			return
		}
		closing = true
		fade = ui.MakeFadeOut(7)
		ui.AddDelay(7, func() { ui.RemoveElement(e) })
	}
	e.LeftClick, e.NotLeftClicked, e.RightClick = close, close, close
	e.Escape = close
	retorts := ui.BindRetorts(e)
	e.Draw = func(_ *uilib.UIElement, dst *ebiten.Image) {
		a := fade()
		if !parent.Empty() {
			skin.Fill(dst, parent, color.NRGBA{0, 8, 12, 166}, a)
		}
		drawMirror(dst, p, showResources, rel, retorts, a)
	}
	return e
}

func drawMirror(dst *ebiten.Image, p *playerlib.Player, showResources bool, rel *playerlib.Relationship, retorts *uilib.RetortList, a float32) {
	uilib.DrawHDPanel(dst, image.Rect(43, 4, 277, 196), a)
	skin.Icon(dst, skin.Wizard(int(p.Wizard.Base)), 55, 16, 54, a)
	skin.Outline(dst, image.Rect(55, 16, 109, 70), skin.Gold, a)
	skin.Text(dst, p.Wizard.Name, image.Rect(117, 16, 266, 36), 14, skin.Gold, a)
	area := image.Rect(117, 36, 266, 57)
	if len(p.Wizard.Retorts) == 0 {
		skin.Text(dst, "No special abilities", area, 7.5, skin.Quiet, a)
	} else {
		retorts.Draw(dst, p.Wizard.Retorts, area, false, a)
	}
	detail := func(left, right int, pic *ebiten.Image, text string) {
		if pic != nil {
			skin.Icon(dst, pic, left, 58, 11, a)
			left += 12
		}
		skin.Text(dst, text, image.Rect(left, 58, right, 70), 7.3, skin.Gold, a)
	}
	detail(117, 166, skin.Emblem(11), fmt.Sprintf("%d fame", p.GetFame()))
	if showResources {
		detail(167, 216, skin.Emblem(7), fmt.Sprintf("%d GP", p.Gold))
		detail(217, 266, skin.Emblem(8), fmt.Sprintf("%d MP", p.Mana))
	} else if rel != nil {
		detail(167, 212, nil, rel.Description())
		treaty := map[data.TreatyType]string{data.TreatyNone: "No treaty", data.TreatyPact: "Pact", data.TreatyWar: "War", data.TreatyAlliance: "Alliance"}
		detail(214, 266, skin.Treaty(rel.Treaty), treaty[rel.Treaty])
	}
	skin.Line(dst, 55, 76, 210, a)
	if p.Wizard.TotalBooks() == 0 {
		skin.Center(dst, "No spellbooks", image.Rect(55, 82, 265, 110), 8.6, skin.Quiet, a)
	} else {
		counts := skin.BookCounts(p.Wizard.Books)
		half := min(105, max(64, (skin.LabelWidth(counts, 7.6)+46)/2, p.Wizard.TotalBooks()*5+5))
		skin.WizardShelf(dst, image.Rect(160-half, 78, 160+half, 116), p.Wizard.Books, a)
		skin.Center(dst, counts, image.Rect(180-half, 105, 140+half, 116), 7.6, skin.Gold, a)
	}
	skin.Center(dst, "Heroes", image.Rect(60, 115, 260, 129), 10, skin.Gold, a)
	heroes := p.AliveHeroes()
	if len(heroes) == 0 {
		skin.Center(dst, "No heroes in service", image.Rect(55, 129, 265, 164), 8.6, skin.Quiet, a)
	}
	for j, h := range heroes {
		x, y := 56+j%2*104, 129+16*(j/2)
		skin.Inset(dst, image.Rect(x, y, x+101, y+15), false, a)
		skin.Icon(dst, skin.UnitPortrait(h), x+2, y+1, 13, a)
		skin.Text(dst, h.GetFullName(), image.Rect(x+17, y, x+99, y+15), 7.6, skin.Cream, a)
	}
	if !showResources && p.Personality.String() != "" && p.Objective.String() != "" {
		skin.Text(dst, p.Personality.String()+" "+p.Objective.String(), image.Rect(55, 177, 166, 191), 8, skin.Gold, a)
		skin.Center(dst, "Click or Esc to return", image.Rect(166, 177, 265, 191), 7.5, skin.Quiet, a)
	} else {
		skin.Center(dst, "Click or Esc to return", image.Rect(80, 176, 240, 191), 7.8, skin.Quiet, a)
	}
}

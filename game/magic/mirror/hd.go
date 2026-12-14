package mirror

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// Rival shows the other wizard's public details and attitude toward us.
// The player's own gold and mana fields never carry over to this card.
func Rival(ui *uilib.UI, observer, rival *playerlib.Player) *uilib.UIElement {
	return hdMirror(ui, rival, false, rival.PlayerRelations[observer])
}

func hdMirror(ui *uilib.UI, p *playerlib.Player, showResources bool, rel *playerlib.Relationship) *uilib.UIElement {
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
	e.Draw = func(_ *uilib.UIElement, dst *ebiten.Image) {
		drawMirror(dst, p, showResources, rel, fade())
	}
	return e
}

func drawMirror(dst *ebiten.Image, p *playerlib.Player, showResources bool, rel *playerlib.Relationship, a float32) {
	uilib.DrawHDPanel(dst, image.Rect(43, 4, 277, 196), a)
	skin.Icon(dst, skin.Wizard(int(p.Wizard.Base)), 55, 16, 54, a)
	skin.Outline(dst, image.Rect(55, 16, 109, 70), skin.Gold, a)
	skin.Text(dst, p.Wizard.Name, image.Rect(117, 16, 266, 36), 14, skin.Gold, a)
	abilities := setup.JoinAbilities(p.Wizard.Retorts)
	if abilities == "" {
		abilities = "No special abilities"
	}
	size := 7.5
	for size > 5 && len(skin.Lines(abilities, 148, size)) > 2 {
		size -= .5
	}
	lines := skin.Lines(abilities, 148, size)
	for i, s := range lines {
		height := min(10, 21/len(lines))
		top := 36 + i*height
		skin.Text(dst, s, image.Rect(117, top, 265, top+height), size, skin.Cream, a)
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
	books := 0
	for _, b := range p.Wizard.Books {
		if b.Count > 0 {
			books++
		}
	}
	if books == 0 {
		skin.Center(dst, "No spellbooks", image.Rect(55, 82, 265, 105), 8.6, skin.Quiet, a)
	}
	i := 0
	for _, b := range p.Wizard.Books {
		if b.Count == 0 {
			continue
		}
		left := 55 + 210*i/books
		width := 210/books - 2
		skin.Inset(dst, image.Rect(left, 82, left+width, 105), false, a)
		skin.Icon(dst, skin.School(b.Magic), left+2, 86, 14, a)
		skin.Text(dst, fmt.Sprintf("%s  %d", b.Magic.String(), b.Count), image.Rect(left+18, 82, left+width-2, 105), 8.2, skin.Cream, a)
		i++
	}
	skin.Center(dst, "Heroes", image.Rect(60, 107, 260, 124), 10.5, skin.Gold, a)
	heroes := p.AliveHeroes()
	if len(heroes) == 0 {
		skin.Center(dst, "No heroes in service", image.Rect(55, 129, 265, 164), 8.6, skin.Quiet, a)
	}
	for j, h := range heroes {
		x, y := 56+j%2*104, 124+16*(j/2)
		skin.Inset(dst, image.Rect(x, y, x+101, y+15), false, a)
		skin.Icon(dst, skin.UnitPortrait(h), x+2, y+1, 13, a)
		skin.Text(dst, h.GetFullName(), image.Rect(x+17, y, x+99, y+15), 7.6, skin.Cream, a)
	}
	skin.Center(dst, "Click or Esc to return", image.Rect(80, 174, 240, 190), 7.8, skin.Quiet, a)
}

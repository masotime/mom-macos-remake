package game

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

func describeTreasure(item TreasureItem) (string, *ebiten.Image) {
	switch it := item.(type) {
	case *TreasureGold:
		return it.String(), skin.Emblem(7)
	case *TreasureMana:
		return it.String(), skin.Emblem(8)
	case *TreasureMagicalItem:
		return it.Artifact.Name, artifact.Artwork(*it.Artifact)
	case *TreasurePrisonerHero:
		return "Prisoner  ·  " + it.Hero.GetName(), skin.UnitPortrait(it.Hero)
	case *TreasureSpell:
		return "Spell  ·  " + it.Spell.DisplayName(), skin.Symbol(it.Spell.Name)
	case *TreasureSpellbook:
		label := fmt.Sprintf("%v spellbook", it.Magic)
		if it.Count > 1 {
			label = fmt.Sprintf("%d %v spellbooks", it.Count, it.Magic)
		}
		return label, skin.School(it.Magic)
	case *TreasureRetort:
		return "Retort  ·  " + it.Retort.String(), skin.Symbol(it.Retort.String())
	}
	return item.String(), skin.Badge(skin.Charter)
}

// Leave enough room for the full haul, including a prisoner and artifacts.
// The click target and application order stay in doTreasurePopup.
func drawTreasure(dst *ebiten.Image, t Treasure, a float32) {
	count := len(t.Treasures)
	step := min(21, 128/max(1, count))
	h := max(96, 54+step*count)
	top := 100 - h/2
	uilib.DrawHDPanel(dst, image.Rect(35, top, 285, top+h), a)
	panel := image.Rect(45, 62, 121, 138)
	scene := skin.TreasureChest()
	if count == 0 {
		scene = skin.NewsArt(skin.NewsEmpty)
	}
	skin.Image(dst, scene, panel, a)
	skin.Outline(dst, panel, skin.Brass, a)
	skin.Text(dst, "Treasure", image.Rect(131, top+7, 275, top+24), 13, skin.Gold, a)
	skin.Line(dst, 131, top+26, 143, a)
	if count == 0 {
		skin.Text(dst, "The chest is empty.", image.Rect(131, top+35, 275, top+59), 8, skin.Cream, a)
	}
	for i, item := range t.Treasures {
		y := top + 30 + i*step
		s, art := describeTreasure(item)
		skin.Icon(dst, art, 132, y+1, step-2, a)
		skin.Text(dst, s, image.Rect(135+step, y, 274, y+step), 9, skin.Cream, a)
	}
	skin.Text(dst, "Click to continue", image.Rect(131, top+h-18, 274, top+h-6), 6, skin.Quiet, a)
}

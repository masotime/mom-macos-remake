package game

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/font"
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

func treasureLayout(count int) (top, height, step int) {
	step = min(21, 128/max(1, count))
	height = max(96, 54+step*count)
	return 100 - height/2, height, step
}

func treasureRetortHints(t Treasure, layer uilib.UILayer) []*uilib.UIElement {
	top, _, step := treasureLayout(len(t.Treasures))
	var hints []*uilib.UIElement
	for i, item := range t.Treasures {
		if reward, ok := item.(*TreasureRetort); ok {
			y := top + 30 + i*step
			hints = append(hints, &uilib.UIElement{
				Layer: layer, Rect: image.Rect(131, y, 275, y+step),
				Tooltip: func(*uilib.UIElement) (string, *font.Font) { return uilib.RetortHint(reward.Retort), nil },
			})
		}
	}
	return hints
}

// Leave enough room for the full haul, including a prisoner and artifacts.
// The click target and application order stay in doTreasurePopup.
func drawTreasure(dst *ebiten.Image, t Treasure, a float32) {
	count := len(t.Treasures)
	top, h, step := treasureLayout(count)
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
	skin.Text(dst, "Click or Esc to continue", image.Rect(131, top+h-18, 274, top+h-6), 6, skin.Quiet, a)
}

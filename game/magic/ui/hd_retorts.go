package ui

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// CreationHint also explains a disabled choice before spending picks.
// In-game profiles can have retorts earned as treasure without these books.
func CreationHint(r data.Retort) string {
	if r < 0 || r >= data.RetortNone {
		return ""
	}
	return r.String() + "\n" + creationCost(r) + "\n" + retortEffect(r)
}

func creationCost(r data.Retort) string {
	cost := fmt.Sprintf("%d pick", r.PickCost())
	if r.PickCost() != 1 {
		cost += "s"
	}
	if need := r.BookRequirement(); need != "" {
		cost += " · Requires " + need
	}
	return cost
}

// Brief rules for the current engine. Right-click in the editor still opens
// the full help entry. Only explain effects that are implemented here.
func RetortHint(r data.Retort) string {
	if effect := retortEffect(r); effect != "" {
		return r.String() + "\n" + effect
	}
	return ""
}

func retortEffect(r data.Retort) string {
	var effect string
	switch r {
	case data.RetortAlchemy:
		effect = "Exchange gold and mana at a rate of 1 for 1. Starting troops and new city recruits get at least magic weapons."
	case data.RetortWarlord:
		effect = "Normal units and heroes fight one experience level higher. New recruits start as Regulars."
	case data.RetortChanneler:
		effect = "Halve total mana upkeep. Cast combat spells without a distance penalty, even on the other plane."
	case data.RetortArchmage:
		effect = "Gain 10 casting skill and 50% more from power invested in skill. Your spells are harder to dispel."
	case data.RetortArtificer:
		effect = "Start with Enchant Item and Create Artifact. Cast both at half cost. Salvage still returns half the item’s full value."
	case data.RetortConjurer:
		effect = "Summoning spells cost 25% less and gain 25% more research. Save 1 mana per 4 upkeep on each creature."
	case data.RetortSageMaster:
		effect = "Gain 25% more research toward every spell."
	case data.RetortMyrran:
		effect = "Start on Myrror and choose from its native races."
	case data.RetortDivinePower, data.RetortInfernalPower:
		effect = "Religious buildings generate 50% more power and quell 50% more unrest."
	case data.RetortFamous:
		effect = "Start with 10 extra fame. Heroes, mercenaries and merchants offer their services more often."
	case data.RetortRunemaster:
		effect = "Arcane spells cost 25% less and gain 25% more research. Your dispelling strength doubles."
	case data.RetortCharismatic:
		effect = "Pay half for heroes, mercenaries and merchant items. Diplomatic gains double and penalties are halved."
	case data.RetortNatureMastery, data.RetortSorceryMastery, data.RetortChaosMastery:
		realm := map[data.Retort]string{data.RetortNatureMastery: "Nature", data.RetortSorceryMastery: "Sorcery", data.RetortChaosMastery: "Chaos"}[r]
		effect = realm + " nodes give double power. " + realm + " spells cost 15% less, gain 15% more research and are harder to dispel."
	case data.RetortManaFocusing:
		effect = "Gain 25% more mana from the power you allocate to it."
	case data.RetortNodeMastery:
		effect = "Gain double power from all nodes. Cast freely in nodes without interference from their magic."
	default:
		return ""
	}
	return effect
}

// A portrait or Mirror card contains several individually hoverable names.
// Their hit boxes come from the same measured line breaks used to draw them.
type RetortList struct {
	root    *UI
	element *UIElement
	hovered data.Retort
}

// BindRetorts attaches the label hints without intercepting any clicks.
func (u *UI) BindRetorts(e *UIElement) *RetortList {
	list := &RetortList{root: u, element: e, hovered: data.RetortNone}
	e.Tooltip = func(*UIElement) (string, *font.Font) { return RetortHint(list.hovered), nil }
	return list
}

type retortLabel struct {
	ability data.Retort
	rect    image.Rectangle
}

func retortLayout(abilities []data.Retort, box image.Rectangle, centered bool) ([]retortLabel, float64) {
	if len(abilities) == 0 {
		return nil, 0
	}
	labels := make([]retortLabel, len(abilities))
	for size := 7.5; ; size -= .5 {
		step := int(size*1.27 + .5)
		gap := max(3, int(size))
		row, x := 0, 0
		for i, r := range abilities {
			width := min(box.Dx(), skin.LabelWidth(r.String(), size))
			if x > 0 && x+width > box.Dx() {
				row++
				x = 0
			}
			labels[i] = retortLabel{r, image.Rect(x, row, x+width, row+1)}
			x += width + gap
		}
		if (row+1)*step > box.Dy() && size > 3.5 {
			continue
		}
		step = min(step, box.Dy()/(row+1))
		top := box.Min.Y
		if centered {
			top += (box.Dy() - step*(row+1)) / 2
		}
		for i := 0; i < len(labels); {
			j := i + 1
			for j < len(labels) && labels[j].rect.Min.Y == labels[i].rect.Min.Y {
				j++
			}
			x := box.Min.X
			if centered {
				x += (box.Dx() - labels[j-1].rect.Max.X) / 2
			}
			for ; i < j; i++ {
				r := labels[i].rect
				labels[i].rect = image.Rect(r.Min.X+x, top, r.Max.X+x, top+step)
			}
			top += step
		}
		return labels, size
	}
}

func (list *RetortList) Clear() { list.hovered = data.RetortNone }

func (list *RetortList) Draw(dst *ebiten.Image, abilities []data.Retort, box image.Rectangle, centered bool, alpha float32) {
	labels, size := retortLayout(abilities, box, centered)
	hover := data.RetortNone
	for i, entry := range labels {
		r := entry.rect
		if i > 0 && labels[i-1].rect.Min.Y == r.Min.Y {
			gap := image.Rect(labels[i-1].rect.Max.X, r.Min.Y, r.Min.X, r.Max.Y)
			skin.Center(dst, "·", gap, size, skin.Brass, alpha)
		}
		tint := skin.Cream
		if list.root.TooltipElement == list.element && list.root.TooltipPosition.In(r) {
			hover = entry.ability
			tint = skin.Gold
		}
		skin.Text(dst, entry.ability.String(), r, size, tint, alpha)
	}
	if list.hovered != hover && hover != data.RetortNone {
		list.root.TooltipTime = list.root.Counter
	}
	list.hovered = hover
}

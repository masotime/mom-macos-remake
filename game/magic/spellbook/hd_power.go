package spellbook

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

// The preview and the final selection must use the same raw cost. Mana
// discounts are applied by the caster, just as they are for a normal cast.
func chargedSpell(s Spell, world bool, extra int) Spell {
	// A stored combat charge is indexed by the original Spell. Even an
	// override equal to its base cost changes that map key.
	if extra == 0 {
		return s
	}
	s.OverrideCost = s.Cost(world) + extra
	return s
}

func powerAt(pos, width, maximum int) int {
	last := max(1, width-1)
	return int(math.Round(float64(max(0, min(last, pos))) * float64(maximum) / float64(last)))
}

func powerPicker(s Spell, world bool, maximum int, caster SpellCaster, charges int, finish func(int, bool)) *ui.UIElementGroup {
	group := ui.MakeGroup()
	bar := image.Rect(105, 95, 215, 109)
	fade := group.MakeFadeIn(7)
	power, hover := 0, 0
	dragging, closing := false, false
	choose := func(accept bool) {
		if closing {
			return
		}
		closing = true
		fade = group.MakeFadeOut(7)
		group.AddDelay(7, func() { finish(power, accept) })
	}
	change := func(n int) {
		if !closing {
			power = max(0, min(n, maximum))
		}
	}
	group.Update = func() {
		if dragging {
			x, _ := inputmanager.MousePosition()
			target := scale.ScaleRect(bar)
			change(powerAt(x-target.Min.X, target.Dx(), maximum))
		}
	}
	panel := &ui.UIElement{Layer: 2, Rect: image.Rect(0, 0, 320, 200),
		Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
			a := fade()
			skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{2, 7, 16, 158}, a)
			ui.DrawHDPanel(dst, image.Rect(66, 37, 254, 163), a)
			skin.Icon(dst, skin.Charm(s.Name, skin.School(s.Magic)), 81, 49, 30, a)
			skin.Text(dst, s.DisplayName(), image.Rect(119, 47, 242, 64), 12, skin.Gold, a)
			label := fmt.Sprintf("Additional power   +%d / %d", power, maximum)
			skin.Text(dst, label, image.Rect(119, 65, 242, 81), 8.2, skin.Cream, a)
			skin.Line(dst, 80, 85, 160, a)
			skin.Inset(dst, bar, false, a)
			fill := bar.Inset(1)
			fill.Max.X = fill.Min.X + int(math.Round(float64(fill.Dx())*float64(power)/float64(max(1, maximum))))
			if !fill.Empty() {
				skin.Fill(dst, fill, skin.Selected, a)
			}
			skin.Fill(dst, image.Rect(fill.Max.X-1, bar.Min.Y-2, fill.Max.X+1, bar.Max.Y+2), skin.Gold, a)
			cost := caster.ComputeEffectiveSpellCost(chargedSpell(s, world, power), world)
			quote := fmt.Sprintf("Casting cost    %d MP", cost)
			if !world && charges > 0 {
				quote = fmt.Sprintf("1 charge   ·   %d available", charges)
			} else if book, ok := caster.(BattleBook); ok && !world {
				mana := CombatMana(cost, book.Range)
				quote = fmt.Sprintf("%d skill   ·   %d MP", cost, mana)
				if book.UpkeepReserve > 0 {
					label := fmt.Sprintf("Keep %d MP for upkeep", book.UpkeepReserve)
					ink := skin.Gold
					if gap := book.upkeepShortfall(cost); gap > 0 {
						label = fmt.Sprintf("Upkeep short %d MP", gap)
						ink = color.NRGBA{255, 151, 119, 255}
					}
					skin.Center(dst, quote, image.Rect(80, 111, 240, 121), 8, skin.Cream, a)
					skin.Center(dst, fmt.Sprintf("%d MP left   ·   %s", book.Reserve-mana, label), image.Rect(80, 121, 240, 131), 7.3, ink, a)
					return
				}
			}
			skin.Center(dst, quote, image.Rect(80, 112, 240, 130), 9, skin.Cream, a)
		}}
	panel.OnModalKeys(func(keys []ebiten.Key) {
		for _, k := range keys {
			switch k {
			case ebiten.KeyEscape:
				choose(false)
			case ebiten.KeyEnter, ebiten.KeyNumpadEnter:
				choose(true)
			case ebiten.KeyLeft:
				change(power - 1)
			case ebiten.KeyRight:
				change(power + 1)
			case ebiten.KeyHome:
				change(0)
			case ebiten.KeyEnd:
				change(maximum)
			}
		}
	})
	group.AddElement(panel)
	group.AddElement(&ui.UIElement{Layer: 2, Order: 1, Rect: bar,
		Inside: func(_ *ui.UIElement, x, _ int) {
			hover = powerAt(x, bar.Dx(), maximum)
		},
		LeftClick:        func(*ui.UIElement) { dragging = true; change(hover) },
		LeftClickRelease: func(*ui.UIElement) { dragging = false },
	})
	button := func(r image.Rectangle, label string, action func()) {
		pressed := false
		group.AddElement(&ui.UIElement{Layer: 2, Order: 1, Rect: r,
			LeftClick: func(*ui.UIElement) { pressed = true },
			LeftClickRelease: func(e *ui.UIElement) {
				pressed = false
				if !closing && image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(e.Rect)) {
					action()
				}
			},
			Draw: func(e *ui.UIElement, dst *ebiten.Image) { ui.DrawHDButton(dst, e.Rect, label, pressed, fade()) },
		})
	}
	button(image.Rect(80, 93, 98, 111), "−", func() { change(power - 1) })
	button(image.Rect(222, 93, 240, 111), "+", func() { change(power + 1) })
	button(image.Rect(80, 132, 155, 152), "Back", func() { choose(false) })
	button(image.Rect(165, 132, 240, 152), "Cast", func() { choose(true) })
	return group
}

package unitview

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

type targetDetail struct {
	status           string
	blocked, warning bool
}

func describeTarget(u units.StackUnit, spell spellbook.Spell) targetDetail {
	if !units.AcceptsOverlandSpell(u, spell) {
		if e := spell.GetUnitEnchantment(); e != data.UnitEnchantmentNone && u.HasEnchantment(e) {
			return targetDetail{status: "Already active", blocked: true}
		}
		return targetDetail{status: "Ineligible", blocked: true}
	}
	// Keep legal casts selectable even when they cannot grant a rank.
	if spell.Name == "Heroism" && (u.IsHero() || u.GetExperience() >= units.HeroismExperience) {
		return targetDetail{status: "No rank gain", warning: true}
	}
	var parts []string
	if HasRank(u) {
		parts = append(parts, u.GetExperienceData().Name(), fmt.Sprintf("%d XP", u.GetExperience()))
	}
	if effects := u.GetEnchantments(); len(effects) > 0 {
		effect := skin.EffectLabel(effects[0])
		if len(effects) > 1 {
			effect += fmt.Sprintf(" +%d", len(effects)-1)
		}
		parts = append(parts, effect)
	}
	return targetDetail{status: strings.Join(parts, "  ·  ")}
}

func SpellTargets(cache *lbx.LbxCache, ui *uilib.UI, roster []units.StackUnit, spell spellbook.Spell, clicked func(units.StackUnit)) []*uilib.UIElement {
	views := make([]UnitView, len(roster))
	details := make([]targetDetail, len(roster))
	for i, u := range roster {
		views[i] = u
		details[i] = describeTarget(u, spell)
	}
	choose := func(unit UnitView) {
		chosen, _ := unit.(units.StackUnit)
		clicked(chosen)
	}
	if !scale.HD {
		return MakeSmallListView(cache, ui, views, spell.DisplayName(), choose)
	}
	return hdUnitChoices(ui, views, "Cast "+spell.DisplayName(), details, choose)
}

// Spell targeting and other stack pickers use the same list. The full
// nine-unit stack must fit with a title and an explicit way out.
func hdUnitChoices(ui *uilib.UI, stack []UnitView, title string, details []targetDetail, clicked func(UnitView)) []*uilib.UIElement {
	h := min(23, 158/max(1, len(stack)))
	top := (200 - h*len(stack) - 36) / 2
	box := image.Rect(26, top, 294, 200-top)
	if details != nil {
		box.Min.X, box.Max.X = 7, 313
	}
	a := ui.MakeFadeIn(7)
	var elements []*uilib.UIElement
	closing := false
	choose := func(unit UnitView) {
		if closing {
			return
		}
		closing = true
		a = ui.MakeFadeOut(7)
		ui.AddDelay(7, func() { ui.RemoveElements(elements); clicked(unit) })
	}
	cancel := func(*uilib.UIElement) { choose(nil) }
	elements = append(elements, &uilib.UIElement{Layer: 1, Rect: box, LeftClick: cancel, Escape: cancel, Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
		uilib.DrawHDPanel(dst, box, a())
		skin.Center(dst, title, image.Rect(45, top+1, 275, top+19), 11, skin.Gold, a())
		skin.Center(dst, "Cancel", image.Rect(70, box.Max.Y-17, 250, box.Max.Y-2), 8.6, skin.Quiet, a())
	}})
	for i, u := range stack {
		y := top + 19 + i*h
		r := image.Rect(box.Min.X+7, y, box.Max.X-7, y+h)
		var detail targetDetail
		if details != nil {
			detail = details[i]
		}
		hot := false
		elements = append(elements, &uilib.UIElement{Layer: 1, Order: 1, Rect: r,
			Inside:    func(*uilib.UIElement, int, int) { hot = true },
			NotInside: func(*uilib.UIElement) { hot = false },
			LeftClick: func(*uilib.UIElement) {
				if !detail.blocked {
					choose(u)
				}
			},
			Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
				alpha := a()
				skin.Inset(dst, r, hot && !detail.blocked, alpha)
				ink := skin.Quiet
				if detail.blocked {
					ink = skin.Negative
					alpha *= .57
				} else if detail.warning {
					ink = skin.Gold
				}
				pic := skin.UnitPortrait(u)
				if pic == nil {
					pic = skin.Emblem(2)
				}
				left := r.Min.X + 2
				skin.Icon(dst, pic, left, y+1, h-2, alpha)
				if len(u.GetEnchantments()) > 0 {
					skin.Outline(dst, image.Rect(left, y+1, left+h-2, y+h-1), skin.Gold, alpha)
				}
				stats := r.Max.X - 154
				name := image.Rect(left+24, y, stats-1, y+h)
				if detail.status != "" {
					name.Max.Y = y + h/2 + 1
					skin.Text(dst, detail.status, image.Rect(name.Min.X, name.Max.Y, name.Max.X, y+h-1), 6.6, ink, a())
				}
				skin.Text(dst, units.DisplayName(u), name, min(9.2, float64(name.Dy())-.8), skin.Cream, alpha)
				for col, index := range []int{0, 1, 2, 4, 5} {
					x := stats + col*31
					var icon *ebiten.Image
					var value string
					if index == 4 {
						icon = skin.Badge(skin.Heart)
						value = companyHealth(u.GetMaxHealth(), u.GetDamage())
					} else if index == 5 {
						_, icon = Movement(u.IsFlying(), u.IsSailing(), u.IsSwimmer())
						value = fmt.Sprintf("%g", u.GetMovementSpeed(true).ToFloat())
					} else {
						stat := readStat(u, index)
						icon = stat.image
						value = stat.value()
					}
					skin.Icon(dst, icon, x, y+(h-12)/2, 12, alpha)
					skin.Center(dst, value, image.Rect(x+12, y, x+29, y+h), 8.8, skin.Cream, alpha)
				}
			},
		})
	}
	return elements
}

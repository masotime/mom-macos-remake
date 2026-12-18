package unitview

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Spell targeting and other stack pickers use the same list. The full
// nine-unit stack must fit with a title and an explicit way out.
func hdUnitChoices(ui *uilib.UI, stack []UnitView, title string, clicked func(UnitView)) []*uilib.UIElement {
	h := min(23, 158/max(1, len(stack)))
	top := (200 - h*len(stack) - 36) / 2
	box := image.Rect(26, top, 294, 200-top)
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
		r := image.Rect(33, y, 287, y+h)
		hot := false
		elements = append(elements, &uilib.UIElement{Layer: 1, Order: 1, Rect: r,
			Inside:    func(*uilib.UIElement, int, int) { hot = true },
			NotInside: func(*uilib.UIElement) { hot = false },
			LeftClick: func(*uilib.UIElement) { choose(u) },
			Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
				alpha := a()
				skin.Inset(dst, r, hot, alpha)
				pic := skin.UnitPortrait(u)
				if pic == nil {
					pic = skin.Emblem(2)
				}
				skin.Icon(dst, pic, 35, y+1, h-2, alpha)
				if len(u.GetEnchantments()) > 0 {
					skin.Outline(dst, image.Rect(35, y+1, 35+h-2, y+h-1), skin.Gold, alpha)
				}
				skin.Text(dst, units.DisplayName(u), image.Rect(59, y, 132, y+h), 9.2, skin.Cream, alpha)
				for col, index := range []int{0, 1, 2, 4, 5} {
					x := 133 + col*31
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

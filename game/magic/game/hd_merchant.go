package game

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// The shop and the vault describe the same item, including its chosen
// appearance, spell charges and every power. The price is the actual offer.
func merchantOffer(ui *uilib.UI, item *artifact.Artifact, cost int, action func(bool), balance []int) []*uilib.UIElement {
	const fadeTicks = 7
	fade := ui.MakeFadeIn(fadeTicks)
	closing := false
	var elements []*uilib.UIElement
	price := fmt.Sprintf("%d gold", cost)
	elements = append(elements, &uilib.UIElement{
		Layer: 1,
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			a := fade()
			uilib.DrawHDPanel(dst, image.Rect(8, 14, 312, 186), a)
			skin.Center(dst, "Travelling merchant", image.Rect(20, 21, 300, 42), 13, skin.Gold, a)
			skin.Line(dst, 19, 44, 282, a)
			portrait := image.Rect(19, 51, 105, 137)
			skin.Image(dst, skin.Merchant(), portrait, a)
			skin.Outline(dst, portrait, skin.Brass, a)
			artifact.DrawHDItem(dst, image.Rect(112, 51, 301, 137), *item, a)
			skin.Icon(dst, skin.Emblem(7), 20, 147, 23, a)
			skin.Text(dst, price, image.Rect(48, 142, 157, 161), 10.6, skin.Gold, a)
			if len(balance) > 0 {
				skin.Text(dst, fmt.Sprintf("Treasury   %d gold", balance[0]), image.Rect(48, 160, 159, 174), 7.5, skin.Quiet, a)
			}
		},
	})
	add := func(box image.Rectangle, label string, buy bool) {
		pressed := false
		elements = append(elements, &uilib.UIElement{
			Layer: 1, Rect: box,
			LeftClick: func(*uilib.UIElement) { pressed = true },
			LeftClickRelease: func(*uilib.UIElement) {
				pressed = false
				if closing || !image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(box)) {
					return
				}
				closing = true
				fade = ui.MakeFadeOut(fadeTicks)
				ui.AddDelay(fadeTicks, func() {
					ui.RemoveElements(elements)
					action(buy)
				})
			},
			Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
				uilib.DrawHDButton(dst, box, label, pressed, fade())
			},
		})
	}
	add(image.Rect(164, 146, 229, 173), "Decline", false)
	add(image.Rect(236, 146, 301, 173), "Buy", true)
	return elements
}

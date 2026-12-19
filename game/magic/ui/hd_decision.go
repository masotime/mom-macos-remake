package ui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/util"
)

// Compute panel geometry from the same typeface and line breaks that will
// be drawn. Keep button hit regions and labels together, including the
// reversed, destructive choice when a captured city is offered to the player.
type decisionBox struct {
	panel, picture, body image.Rectangle
	lines                []string
	size                 float64
	step                 int
}

func layoutDecision(message string, imagePresent bool) decisionBox {
	var d decisionBox
	textLeft := 70
	if imagePresent {
		textLeft = 122
	}
	const right = 250
	d.size = 8.3
	for {
		d.lines = skin.Lines(message, right-textLeft, d.size)
		d.step = int(math.Ceil(d.size * 1.18))
		if d.step*len(d.lines) <= 138 || d.size <= 4.5 {
			break
		}
		d.size -= .25
	}
	d.step = min(d.step, 138/max(1, len(d.lines)))
	h := max(31, len(d.lines)*d.step)
	if imagePresent {
		h = max(h, 53)
	}
	top := 100 - (h+44)/2
	d.panel = image.Rect(58, top, 262, top+h+44)
	d.body = image.Rect(textLeft, top+10, right, top+10+h)
	d.picture = image.Rect(68, d.body.Min.Y, 115, d.body.Max.Y)
	return d
}

func (d decisionBox) draw(dst *ebiten.Image, pic *util.Animation, center bool, alpha float32) {
	DrawHDPanel(dst, d.panel, alpha)
	if pic != nil {
		skin.Image(dst, pic.Frame(), d.picture, alpha)
	}
	draw := skin.Text
	if center {
		draw = skin.Center
	}
	y := d.body.Min.Y + (d.body.Dy()-len(d.lines)*d.step)/2
	for _, s := range d.lines {
		draw(dst, s, image.Rect(d.body.Min.X, y, d.body.Max.X, y+d.step), d.size, skin.Cream, alpha)
		y += d.step
	}
	skin.Line(dst, 79, d.panel.Max.Y-30, 162, alpha)
}

// MakeHDDecision presents up to three choices in left-to-right order. A
// single informational choice can also be dismissed by clicking the panel.
func MakeHDDecision(c UIContainer, layer UILayer, message string, center bool, picture *util.Animation, choices ...Selection) []*UIElement {
	d := layoutDecision(message, picture != nil)
	return decisionControls(c, layer, d.panel.Max.Y-25, func(dst *ebiten.Image, alpha float32) {
		d.draw(dst, picture, center, alpha)
	}, choices)
}

func decisionControls(c UIContainer, layer UILayer, y int, draw func(*ebiten.Image, float32), choices []Selection) []*UIElement {
	const ticks = 7
	a := c.MakeFadeIn(ticks)
	closing := false
	var elements []*UIElement
	decide := func(action func()) {
		if closing {
			return
		}
		closing = true
		a = c.MakeFadeOut(ticks)
		c.AddDelay(ticks, func() {
			c.RemoveElements(elements)
			if action != nil {
				action()
			}
		})
	}
	shield := &UIElement{
		Layer: layer, Rect: image.Rect(0, 0, data.ScreenWidth, data.ScreenHeight),
		LeftClick: func(*UIElement) {},
		LeftClickRelease: func(*UIElement) {
			if len(choices) == 1 {
				decide(choices[0].Action)
			}
		},
		RightClick: func(*UIElement) {},
		Draw:       func(_ *UIElement, dst *ebiten.Image) { draw(dst, a()) },
	}
	elements = append(elements, shield)
	for i, choice := range choices {
		if choice.Cancel || len(choices) == 1 {
			shield.Escape = func(*UIElement) { decide(choice.Action) }
		}
		spacing, halfWidth := 43, 32
		if len(choices) == 3 {
			spacing, halfWidth = 32, 29
		}
		cx := 160 + (2*i+1-len(choices))*spacing
		pressed := false
		elements = append(elements, &UIElement{
			Layer: layer, Rect: image.Rect(cx-halfWidth, y, cx+halfWidth, y+16),
			PlaySoundLeftClick: true,
			LeftClick:          func(*UIElement) { pressed = true },
			LeftClickRelease: func(e *UIElement) {
				// The cursor may have moved since mouse-up. A choice such as
				// Delete must be released on the same button that was pressed.
				if pressed && (len(choices) == 1 || image.Pt(inputmanager.LeftReleasePosition()).In(scale.ScaleRect(e.Rect))) {
					decide(choice.Action)
				}
				pressed = false
			},
			Draw: func(e *UIElement, dst *ebiten.Image) { DrawHDButton(dst, e.Rect, choice.Name, pressed, a()) },
		})
	}
	return elements
}

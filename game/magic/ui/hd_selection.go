package ui

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// Animate Dead can draw from both armies. Keep the typical nine choices
// in one list and let longer lists use two columns with a shared heading.
// Every slot uses its painted rectangle for input, even after a page turn.
const selectionPage = 18

type selectionLayout struct {
	panel                image.Rectangle
	rows, columns, pages int
}

func selectionBounds(x, y, n int) selectionLayout {
	columns := 1
	if n > 9 {
		columns = 2
	}
	rows := (min(n, selectionPage) + columns - 1) / columns
	w, h := 165, 30+rows*17
	if columns == 2 {
		w = 296
		x = (320 - w) / 2
	}
	x = max(3, min(317-w, x))
	y = max(3, min(197-h, y))
	return selectionLayout{image.Rect(x, y, x+w, y+h), rows, columns, max(1, (n+selectionPage-1)/selectionPage)}
}

func (l selectionLayout) slot(i int) image.Rectangle {
	width := (l.panel.Dx() - 16) / l.columns
	x := l.panel.Min.X + 8 + width*(i/l.rows)
	y := l.panel.Min.Y + 22 + 17*(i%l.rows)
	return image.Rect(x+1, y, x+width-1, y+16)
}

func drawChoice(dst *ebiten.Image, c Selection, r image.Rectangle, hover bool, a float32) {
	skin.Inset(dst, r, hover || c.Selected, a)
	label := r.Inset(3)
	if c.Icon != nil {
		skin.Icon(dst, c.Icon, r.Min.X+3, r.Min.Y+1, 14, a)
		label.Min.X = r.Min.X + 21
	}
	ink := skin.Cream
	if hover || c.Selected {
		ink = skin.Gold
	}
	if c.Hotkey != "" {
		key := image.Rect(r.Max.X-33, r.Min.Y+2, r.Max.X-3, r.Max.Y-2)
		skin.Center(dst, c.Hotkey, key, 7.5, skin.Quiet, a)
		label.Max.X = key.Min.X - 1
	} else if c.Selected {
		skin.Center(dst, "Current", image.Rect(r.Max.X-35, r.Min.Y, r.Max.X-2, r.Max.Y), 7.2, skin.Positive, a)
		label.Max.X = r.Max.X - 36
	}
	skin.Text(dst, c.Name, label, 9.2, ink, a)
}

func makeHDSelection(container UIContainer, x, y int, title string, choices []Selection, cancel bool) []*UIElement {
	const ticks = 6
	layout := selectionBounds(x, y, len(choices))
	r := layout.panel
	fade := container.MakeFadeIn(ticks)
	var elements []*UIElement
	closing := false
	page, hover := 0, -1
	closeMenu := func(action func()) {
		if closing {
			return
		}
		closing = true
		fade = container.MakeFadeOut(ticks)
		container.AddDelay(ticks, func() {
			container.RemoveElements(elements)
			if action != nil {
				action()
			}
		})
	}
	change := func(delta int) {
		if !closing {
			page = min(layout.pages-1, max(0, page+delta))
			hover = -1
		}
	}
	outside := func(*UIElement) {
		if cancel {
			closeMenu(nil)
		}
	}
	back := &UIElement{
		Layer: 1, Rect: image.Rect(0, 0, 320, 200),
		LeftClick: outside, RightClick: outside,
		modalKeys: func(keys []ebiten.Key) {
			for _, key := range keys {
				for _, c := range choices {
					if c.Hotkey != "" && key.String() == c.Hotkey {
						closeMenu(c.Action)
						return
					}
				}
				switch key {
				case ebiten.KeyEscape:
					if cancel {
						closeMenu(nil)
					}
				case ebiten.KeyPageDown:
					change(1)
				case ebiten.KeyPageUp:
					change(-1)
				}
			}
		},
		Draw: func(_ *UIElement, dst *ebiten.Image) {
			DrawHDPanel(dst, r, fade())
			caption := title
			if layout.pages > 1 {
				caption += fmt.Sprintf("   %d / %d", page+1, layout.pages)
			}
			skin.Center(dst, caption, image.Rect(r.Min.X+12, r.Min.Y+3, r.Max.X-12, r.Min.Y+20), 11, skin.Gold, fade())
			skin.Line(dst, r.Min.X+11, r.Min.Y+20, r.Dx()-22, fade())
		},
	}
	elements = append(elements, back)
	for i := range min(selectionPage, len(choices)) {
		index := func() int { return i + page*selectionPage }
		elements = append(elements, &UIElement{
			Layer: 1, Rect: layout.slot(i),
			Inside: func(*UIElement, int, int) { hover = index() },
			NotInside: func(*UIElement) {
				if hover == index() {
					hover = -1
				}
			},
			PlaySoundLeftClick: true,
			LeftClick: func(*UIElement) {
				if j := index(); j < len(choices) {
					closeMenu(choices[j].Action)
				}
			},
			Draw: func(e *UIElement, dst *ebiten.Image) {
				if j := index(); j < len(choices) {
					drawChoice(dst, choices[j], e.Rect, hover == j, fade())
				}
			},
		})
	}
	if layout.pages > 1 {
		for _, direction := range []int{-1, 1} {
			left, caption := r.Min.X+9, "‹"
			if direction > 0 {
				left, caption = r.Max.X-29, "›"
			}
			elements = append(elements, &UIElement{
				Layer: 1, Rect: image.Rect(left, r.Min.Y+4, left+20, r.Min.Y+19),
				LeftClick: func(*UIElement) { change(direction) },
				Draw: func(e *UIElement, dst *ebiten.Image) {
					if next := page + direction; next >= 0 && next < layout.pages {
						DrawHDButton(dst, e.Rect, caption, false, fade())
					}
				},
			})
		}
	}
	return elements
}

// OnModalKeys handles keys while this layer is on top, even when a
// different widget in the window has focus.
func (e *UIElement) OnModalKeys(f UIKeyFunc) { e.modalKeys = f }

// A modal shortcut must not also issue an order to the underlying map.
func (ui *UI) routeModalKeys(keys []ebiten.Key) bool {
	escape := slices.Contains(keys, ebiten.KeyEscape)
	for _, e := range slices.Backward(ui.GetHighestLayer()) {
		if escape && e.Escape != nil {
			e.Escape(e)
			return true
		}
		if e.modalKeys != nil {
			e.modalKeys(keys)
			return true
		}
	}
	return false
}

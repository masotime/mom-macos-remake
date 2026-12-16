package setup

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

const (
	landIndex   = 2
	cancelIndex = len(campaignOptions)
	acceptIndex = cancelIndex + 1
	mapIndex    = acceptIndex + 1
)

func optionRowHeight(i int) int {
	if i == len(campaignOptions)-1 {
		return 12
	}
	return 14
}

func optionField(i int) image.Rectangle {
	if i == mapIndex {
		return image.Rect(10, 167, 106, 185)
	}
	y := 37 + 29*i
	return image.Rect(211, y, 305, y+18)
}

// The last list opens upwards so the actions are never underneath a choice.
func optionList(i int) image.Rectangle {
	f := optionField(i)
	height := optionRowHeight(i) * len(campaignOptions[i].choices)
	y := f.Max.Y + 3
	if y+height > 165 {
		y = f.Min.Y - height - 2
	}
	return image.Rect(f.Min.X, y, f.Max.X, y+height)
}

func optionRowAt(i int, p image.Point) int {
	list := optionList(i)
	if !p.In(list) {
		return -1
	}
	return (p.Y - list.Min.Y) / optionRowHeight(i)
}

func setupPointer() image.Point { return image.Pt(scale.Unscale2(inputmanager.MousePosition())) }
func setupRelease() image.Point { return image.Pt(scale.Unscale2(inputmanager.LeftReleasePosition())) }

// The highlighted item is a preview. Only an explicit selection edits the
// draft. The popup takes the entire input layer while the list is open.
type optionMenu struct {
	s             *NewGameScreen
	ui            *uilib.UI
	popup         *uilib.UIElement
	focus, cursor int
	lastMouse     image.Point
	mapNames      []string
	mapScroll     presetScroll
	scrollbar     *uilib.UIElement
}

func (m *optionMenu) close() {
	if m.popup != nil {
		m.ui.RemoveElement(m.popup)
		m.popup = nil
		if m.scrollbar != nil {
			m.ui.RemoveElement(m.scrollbar)
			m.scrollbar = nil
		}
	}
}

func (m *optionMenu) choose(i int) {
	if m.focus == mapIndex {
		m.close()
		if err := m.s.pickMap(m.mapNames[i]); err != nil {
			m.s.ShowMapError(err)
		}
		return
	}
	campaignOptions[m.focus].selectIndex(&m.s.Settings, i)
	m.close()
}

func (m *optionMenu) outside(p image.Point) {
	m.close()
	for j := range campaignOptions {
		if j != m.focus && p.In(optionField(j)) {
			m.open(j)
			return
		}
	}
	if m.focus != mapIndex && p.In(optionField(mapIndex)) {
		m.open(mapIndex)
		return
	}
	m.focus = -1
}

func (m *optionMenu) open(i int) {
	m.close()
	if i == landIndex && m.s.SelectedMap() != nil {
		return
	}
	m.focus = i
	m.lastMouse = setupPointer()
	marginX, marginY := scale.Unscale2(scale.PanelX, scale.PanelY)
	bounds := image.Rect(-marginX-1, -marginY-1, 321+marginX, 201+marginY)
	if i == mapIndex {
		m.openMaps(bounds)
		return
	}
	m.cursor = campaignOptions[i].index(&m.s.Settings)
	m.popup = &uilib.UIElement{
		Layer: 1,
		// Include the outer widescreen margins in outside-click dismissal.
		Rect: bounds,
		Inside: func(_ *uilib.UIElement, _, _ int) {
			if p := setupPointer(); p != m.lastMouse {
				m.lastMouse = p
				m.cursor = optionRowAt(i, p)
			}
		},
		LeftClick: func(*uilib.UIElement) {
			p := setupPointer()
			if row := optionRowAt(i, p); row >= 0 {
				m.choose(row)
				return
			}
			m.outside(p)
		},
		RightClick: func(*uilib.UIElement) { m.close() },
		Draw:       func(_ *uilib.UIElement, dst *ebiten.Image) { m.drawList(dst) },
	}
	m.ui.AddElement(m.popup)
}

func (m *optionMenu) keys(keys []ebiten.Key) {
	for _, key := range keys {
		switch {
		case inputmanager.IsQuitKey(key):
			if m.popup != nil {
				m.close()
			} else {
				m.s.State = NewGameStateCancel
			}
			return
		case key == ebiten.KeyTab:
			m.close()
			step := 1
			if ebiten.IsKeyPressed(ebiten.KeyShift) {
				step = -1
				if m.focus < 0 {
					m.focus = 0
				}
			}
			m.focus = (m.focus + step + mapIndex + 1) % (mapIndex + 1)
			if m.focus == landIndex && m.s.SelectedMap() != nil {
				m.focus += step
			}
		case m.focus == mapIndex && (key == ebiten.KeyArrowDown || key == ebiten.KeyArrowUp || key == ebiten.KeyHome || key == ebiten.KeyEnd || key == ebiten.KeyPageUp || key == ebiten.KeyPageDown):
			if m.popup == nil {
				m.open(mapIndex)
			}
			if m.popup != nil {
				m.navigateMaps(key)
			}
		case key == ebiten.KeyArrowDown || key == ebiten.KeyArrowUp || key == ebiten.KeyHome || key == ebiten.KeyEnd:
			if m.popup == nil {
				m.open(max(0, min(m.focus, len(campaignOptions)-1)))
			}
			last := len(campaignOptions[m.focus].choices) - 1
			if m.cursor < 0 {
				m.cursor = campaignOptions[m.focus].index(&m.s.Settings)
			}
			switch key {
			case ebiten.KeyArrowDown:
				m.cursor = min(last, m.cursor+1)
			case ebiten.KeyArrowUp:
				m.cursor = max(0, m.cursor-1)
			case ebiten.KeyHome:
				m.cursor = 0
			case ebiten.KeyEnd:
				m.cursor = last
			}
		case key == ebiten.KeySpace || key == ebiten.KeyEnter || key == ebiten.KeyNumpadEnter:
			switch {
			case m.popup != nil:
				if m.cursor >= 0 {
					m.choose(m.cursor)
				} else {
					m.close()
				}
			case m.focus == cancelIndex:
				m.s.State = NewGameStateCancel
			case m.focus == acceptIndex || (m.focus < 0 && key != ebiten.KeySpace):
				m.s.State = NewGameStateOk
			default:
				m.open(max(0, m.focus))
			}
			return
		}
	}
}

func optionMark(dst *ebiten.Image, x, y int, check, up bool) {
	// Two antialiased strokes, independent of the font's symbol coverage.
	x0, y0 := scale.Scale2(float32(x), float32(y))
	d := scale.Scale(float32(3))
	path := float32(1)
	if up {
		path = -1
	}
	bend, end := x0, y0-path*d*.4
	if check {
		bend -= d * .34
		end = y0 - d*.83
	}
	width := scale.Scale(float32(.68))
	vector.StrokeLine(dst, x0-d, y0-path*d*.4, bend, y0+path*d*.6, width, skin.Gold, true)
	vector.StrokeLine(dst, bend, y0+path*d*.6, x0+d, end, width, skin.Gold, true)
}

func (m *optionMenu) drawList(dst *ebiten.Image) {
	o := campaignOptions[m.focus]
	r := optionList(m.focus)
	skin.Fill(dst, r.Inset(-1).Add(image.Pt(1, 2)), color.NRGBA{0, 0, 0, 255}, .62)
	skin.Fill(dst, r.Inset(-1), color.NRGBA{6, 26, 30, 255}, 1)
	skin.Outline(dst, r.Inset(-1), skin.Gold, .95)
	h := optionRowHeight(m.focus)
	for i, name := range o.choices {
		y := r.Min.Y + i*h
		row := image.Rect(r.Min.X, y, r.Max.X, y+h)
		c := skin.Cream
		if i == m.cursor {
			skin.Fill(dst, row, skin.Selected, 1)
		}
		if i == o.index(&m.s.Settings) {
			c = skin.Gold
			optionMark(dst, row.Max.X-10, y+h/2, true, false)
		}
		row.Min.X += 6
		skin.Text(dst, name, row, 9, c, 1)
	}
}

func (s *NewGameScreen) hdOptions() *uilib.UI {
	ui := &uilib.UI{Elements: make(map[uilib.UILayer][]*uilib.UIElement), Draw: func(ui *uilib.UI, dst *ebiten.Image) {
		frame(dst, "Game Options")
		s.maps.draw(dst)
		ui.StandardDraw(dst)
	}}
	m := &optionMenu{s: s, ui: ui, focus: -1}
	ui.HandleKeys = m.keys
	for i, o := range campaignOptions {
		f := optionField(i)
		ui.AddElement(&uilib.UIElement{
			Rect:      f,
			LeftClick: func(*uilib.UIElement) { m.open(i) },
			LeftClickRelease: func(*uilib.UIElement) {
				// Also support pressing the field, dragging and releasing on a row.
				if m.popup != nil && m.focus == i {
					if row := optionRowAt(i, setupRelease()); row >= 0 {
						m.choose(row)
					}
				}
			},
			Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
				if i == landIndex && s.SelectedMap() != nil {
					skin.Text(dst, "Map size", image.Rect(131, f.Min.Y, 207, f.Max.Y), 10, skin.Cream, 1)
					skin.Center(dst, "60 × 40", f, 9.8, skin.Quiet, 1)
					return
				}
				skin.Text(dst, o.caption, image.Rect(131, f.Min.Y, 207, f.Max.Y), 10, skin.Cream, 1)
				open := m.popup != nil && m.focus == i
				skin.Inset(dst, f, open || (m.popup == nil && hover(f)), 1)
				if m.focus == i {
					skin.Outline(dst, f, skin.Gold, 1)
				}
				text := f
				text.Min.X += 6
				text.Max.X -= 20
				skin.Text(dst, o.name(&s.Settings), text, 9.8, skin.Cream, 1)
				skin.Fill(dst, image.Rect(f.Max.X-19, f.Min.Y+3, f.Max.X-18, f.Max.Y-3), skin.Brass, .45)
				optionMark(dst, f.Max.X-10, f.Min.Y+9, false, open)
			},
		})
	}
	ui.AddElement(m.mapButton())
	for i, name := range []string{"Cancel", "OK"} {
		x := 131 + i*93
		box := image.Rect(x, 168, x+81, 185)
		btn := namedButton(box, func() string { return name }, func() {
			if !setupRelease().In(box) {
				return
			}
			m.focus = -1
			if i == 0 {
				s.State = NewGameStateCancel
			} else {
				s.State = NewGameStateOk
			}
		})
		draw := btn.Draw
		btn.Draw = func(e *uilib.UIElement, dst *ebiten.Image) {
			draw(e, dst)
			if m.focus == cancelIndex+i {
				skin.Outline(dst, e.Rect, skin.Gold, 1)
			}
		}
		ui.AddElement(btn)
	}
	return ui
}

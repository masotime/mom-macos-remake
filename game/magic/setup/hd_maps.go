package setup

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// A map is a snapshot for this visit to New Game. Neither the preferences
// nor a saved campaign depend on its file surviving a rename or edit.
type campaignMap struct {
	library maplib.MapLibrary
	name    string
	layout  *maplib.WorldLayout
	terrain *terrain.TerrainData
	images  [2]*ebiten.Image
}

func (s *NewGameScreen) UseMapLibrary(profile string) {
	s.maps.library = maplib.MapLibrary(filepath.Join(profile, "Maps"))
}

func (s *NewGameScreen) SelectedMap() *maplib.WorldLayout { return s.maps.layout }

func (s *NewGameScreen) ShowMapError(err error) {
	msg := uilib.MakeErrorElement(s.UI, s.Cache, &s.ImageCache, err.Error(), func() {})
	msg.OnModalKeys(func(keys []ebiten.Key) {
		if slices.Contains(keys, ebiten.KeyEscape) || slices.Contains(keys, ebiten.KeyEnter) || slices.Contains(keys, ebiten.KeyNumpadEnter) {
			s.UI.RemoveElement(msg)
		}
	})
	s.UI.AddElement(msg)
}

func (s *NewGameScreen) pickMap(name string) error {
	var layout *maplib.WorldLayout
	if name != "" {
		w, err := s.maps.library.Load(name)
		if err != nil {
			return fmt.Errorf("Could not open %q. %w", name, err)
		}
		if s.maps.terrain == nil {
			td, err := terrain.ReadCampaignTerrain(s.Cache)
			if err != nil {
				return fmt.Errorf("Could not load map terrain. %w", err)
			}
			s.maps.terrain = td
		}
		layout = w
	}
	s.maps.name, s.maps.layout = name, layout
	s.maps.images = [2]*ebiten.Image{}
	return nil
}

func (c *campaignMap) draw(dst *ebiten.Image) {
	if c.layout == nil {
		skin.Image(dst, skin.Emblem(6), image.Rect(13, 20, 103, 108), 1)
		skin.Center(dst, "Master of Magic", image.Rect(11, 109, 105, 127), 12, skin.Gold, 1)
		skin.Line(dst, 15, 138, 86, .65)
	} else {
		// Draw the actual two landscapes once at the active display scale.
		// Reusing these textures avoids redrawing 4,800 tiles every frame.
		width, height := scale.Scale2(84, 56)
		if c.images[0] == nil || c.images[0].Bounds().Dx() != width {
			d := c.layout.RestoreDraft(c.terrain)
			for i, world := range d.Maps {
				img := ebiten.NewImage(width, height)
				world.DrawHDRegion(img, 0, 0, 60, 40, 0)
				for _, p := range d.Starts[i] {
					x := (float32(p.X) + .5) * float32(width) / 60
					y := (float32(p.Y) + .5) * float32(height) / 40
					vector.FillCircle(img, x, y, scale.Scale(float32(1.85)), skin.Ink, true)
					vector.FillCircle(img, x, y, scale.Scale(float32(1.25)), skin.Gold, true)
				}
				c.images[i] = img
			}
		}
		for i, l := range []*maplib.PlaneLayout{&c.layout.Arcanus, &c.layout.Myrror} {
			y := 19 + i*72
			title := []string{"Arcanus", "Myrror"}[i]
			switch len(l.Starts) {
			case 0:
				title += "  ·  Auto"
			case 1:
				title += "  ·  1 start"
			default:
				title += fmt.Sprintf("  ·  %d starts", len(l.Starts))
			}
			skin.Center(dst, title, image.Rect(10, y-12, 106, y), 7.5, skin.Gold, 1)
			frame := image.Rect(16, y, 100, y+56)
			skin.Image(dst, c.images[i], frame, 1)
			skin.Outline(dst, frame, skin.Brass, 1)
		}
	}
	skin.Center(dst, "Campaign map", image.Rect(10, 150, 106, 165), 9, skin.Gold, 1)
}

func mapLabel(name string) string {
	if name == "" {
		return "Random map"
	}
	return name
}

func (m *optionMenu) mapButton() *uilib.UIElement {
	r := optionField(mapIndex)
	return &uilib.UIElement{
		Rect:      r,
		LeftClick: func(*uilib.UIElement) { m.open(mapIndex) },
		LeftClickRelease: func(*uilib.UIElement) {
			if m.popup != nil && m.focus == mapIndex {
				if i := m.mapRow(setupRelease()); i >= 0 {
					m.choose(i)
				}
			}
		},
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			open := m.popup != nil && m.focus == mapIndex
			skin.Inset(dst, r, open || (m.popup == nil && hover(r)), 1)
			if m.focus == mapIndex {
				skin.Outline(dst, r, skin.Gold, 1)
			}
			skin.Text(dst, mapLabel(m.s.maps.name), image.Rect(r.Min.X+5, r.Min.Y, r.Max.X-17, r.Max.Y), 9, skin.Cream, 1)
			optionMark(dst, r.Max.X-9, r.Min.Y+9, false, !open)
		},
	}
}

const mapRowHeight = 14

func (m *optionMenu) mapList() image.Rectangle {
	return image.Rect(10, 163-mapRowHeight*min(len(m.mapNames), m.mapScroll.visible), 193, 163)
}

func (m *optionMenu) mapRow(p image.Point) int {
	r := m.mapList()
	if !p.In(r) || p.In(m.mapScroll.track) {
		return -1
	}
	return m.mapScroll.top + (p.Y-r.Min.Y)/mapRowHeight
}

func (m *optionMenu) navigateMaps(key ebiten.Key) {
	scroll := &m.mapScroll
	last := len(m.mapNames) - 1
	if m.cursor < 0 {
		m.cursor = max(0, slices.Index(m.mapNames, m.s.maps.name))
	}
	switch key {
	case ebiten.KeyHome:
		m.cursor = 0
	case ebiten.KeyEnd:
		m.cursor = last
	case ebiten.KeyArrowUp:
		m.cursor = max(0, m.cursor-1)
	case ebiten.KeyArrowDown:
		m.cursor = min(last, m.cursor+1)
	case ebiten.KeyPageUp:
		m.cursor = max(0, m.cursor-scroll.visible)
	case ebiten.KeyPageDown:
		m.cursor = min(last, m.cursor+scroll.visible)
	}
	scroll.move(max(m.cursor-scroll.visible+1, min(m.cursor, scroll.top)))
}

func (m *optionMenu) openMaps(bounds image.Rectangle) {
	names, err := m.s.maps.library.Names()
	if err != nil {
		m.s.ShowMapError(fmt.Errorf("Cannot read the Map Studio library. %w", err))
		return
	}
	m.mapNames = append([]string{""}, names...)
	m.mapScroll = presetScroll{visible: 9, total: len(m.mapNames)}
	r := m.mapList()
	if m.mapScroll.last() > 0 {
		m.mapScroll.track = image.Rect(r.Max.X-8, r.Min.Y, r.Max.X, r.Max.Y)
	}
	m.cursor = max(0, slices.Index(m.mapNames, m.s.maps.name))
	m.mapScroll.move(m.cursor - m.mapScroll.visible/2)
	controls := m.mapScroll.elements(r)
	m.popup = &uilib.UIElement{
		Layer: 1, Rect: bounds,
		Inside: func(_ *uilib.UIElement, _, _ int) {
			p := setupPointer()
			m.mapScroll.drag(p.Y)
			if p != m.lastMouse {
				m.lastMouse = p
				m.cursor = m.mapRow(p)
			}
		},
		Scroll: func(e *uilib.UIElement, dx, dy float64) {
			if dy == 0 {
				return
			}
			controls[0].Scroll(e, dx, dy)
			m.cursor = m.mapRow(setupPointer())
		},
		LeftClick: func(*uilib.UIElement) {
			p := setupPointer()
			if i := m.mapRow(p); i >= 0 {
				m.choose(i)
			} else {
				m.outside(p)
			}
		},
		RightClick: func(*uilib.UIElement) { m.close() },
		Draw:       func(_ *uilib.UIElement, dst *ebiten.Image) { m.drawMaps(dst) },
	}
	m.ui.AddElement(m.popup)
	if m.mapScroll.last() > 0 {
		m.scrollbar = controls[1]
		m.scrollbar.Layer = 1
		m.ui.AddElement(m.scrollbar)
	}
}

func (m *optionMenu) drawMaps(dst *ebiten.Image) {
	r := m.mapList()
	panel := r
	panel.Min.Y -= 15
	skin.Fill(dst, panel.Inset(-1).Add(image.Pt(1, 2)), color.NRGBA{0, 0, 0, 255}, .62)
	skin.Fill(dst, panel.Inset(-1), color.NRGBA{6, 26, 30, 255}, 1)
	skin.Outline(dst, panel.Inset(-1), skin.Gold, .95)
	title := "Campaign maps"
	if len(m.mapNames) == 1 {
		title = "Save a map in Map Studio to list it here"
	}
	skin.Center(dst, title, image.Rect(r.Min.X+3, panel.Min.Y, r.Max.X-3, r.Min.Y), 8, skin.Gold, 1)
	skin.Line(dst, r.Min.X, r.Min.Y, r.Dx(), .65)
	if m.mapScroll.last() > 0 {
		r.Max.X -= 8
	}
	for j := 0; j < min(len(m.mapNames), m.mapScroll.visible); j++ {
		i := j + m.mapScroll.top
		y := r.Min.Y + j*mapRowHeight
		row := image.Rect(r.Min.X, y, r.Max.X, y+mapRowHeight)
		if i == m.cursor {
			skin.Fill(dst, row, skin.Selected, 1)
		}
		c := skin.Cream
		if m.mapNames[i] == m.s.maps.name {
			c = skin.Gold
			optionMark(dst, row.Max.X-10, y+mapRowHeight/2, true, false)
		}
		row.Min.X += 5
		row.Max.X -= 17
		skin.Text(dst, mapLabel(m.mapNames[i]), row, 8.6, c, 1)
	}
}

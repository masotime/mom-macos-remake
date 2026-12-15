package setup

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

// Both panes scroll in whole rows. A trackpad may report fractions of
// a wheel tick while a drag may end outside the track.
type presetScroll struct {
	track               image.Rectangle
	top, visible, total int
	wheel               float64
	dragging            bool
	grab                int
}

func (s *presetScroll) last() int    { return max(0, s.total-s.visible) }
func (s *presetScroll) move(top int) { s.top = min(max(top, 0), s.last()) }

func (s *presetScroll) thumb() image.Rectangle {
	if s.last() == 0 {
		return image.Rectangle{}
	}
	h := max(9, s.track.Dy()*s.visible/s.total)
	y := s.track.Min.Y + (s.track.Dy()-h)*s.top/s.last()
	return image.Rect(s.track.Min.X, y, s.track.Max.X, y+h)
}

func (s *presetScroll) drag(y int) {
	if !s.dragging {
		return
	}
	travel := s.track.Dy() - s.thumb().Dy()
	s.move(int(math.Round(float64((y-s.grab-s.track.Min.Y)*s.last()) / float64(travel))))
}

func (s *presetScroll) elements(area image.Rectangle) []*uilib.UIElement {
	return []*uilib.UIElement{{
		Rect: area,
		Scroll: func(_ *uilib.UIElement, _, dy float64) {
			if dy == 0 || s.dragging || s.last() == 0 {
				return
			}
			if s.wheel*dy < 0 {
				s.wheel = 0
			}
			s.wheel += dy
			s.move(s.top - int(s.wheel))
			s.wheel -= math.Trunc(s.wheel)
		},
	}, {
		Rect: s.track,
		LeftClick: func(_ *uilib.UIElement) {
			if s.last() == 0 {
				return
			}
			p, knob := setupPointer(), s.thumb()
			switch {
			case p.In(knob):
				s.dragging = true
				s.grab = p.Y - knob.Min.Y
			case p.Y < knob.Min.Y:
				s.move(s.top - s.visible)
			default:
				s.move(s.top + s.visible)
			}
		},
		LeftClickCancel: func(*uilib.UIElement) { s.dragging = false },
		LeftClickRelease: func(_ *uilib.UIElement) {
			s.drag(setupRelease().Y)
			s.dragging = false
		},
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			if s.last() == 0 {
				return
			}
			r := s.track.Inset(1)
			skin.Inset(dst, r, false, 1)
			knob := s.thumb().Inset(1)
			skin.Fill(dst, knob, skin.Brass, 1)
			skin.Outline(dst, knob, skin.Gold, 1)
			for _, dy := range []int{-1, 1} {
				skin.Fill(dst, image.Rect(knob.Min.X+1, knob.Min.Y+knob.Dy()/2+dy, knob.Max.X-1, knob.Min.Y+knob.Dy()/2+dy+1), skin.Field, .8)
			}
		},
	}}
}

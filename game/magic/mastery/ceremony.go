package mastery

import (
	"image"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cinema"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Durations of the original six opening, eight sparkle, sixty orbit and
// six closing frames at nine ticks per frame. HD playback doesn't need to
// decode those images. The opening and the close each happen only once.
const (
	form       = 6 * 9
	FirstRival = form + 8*9
	RivalTicks = 60 * 9
	FadeTicks  = 10
	ReignTicks = 67 * 9
)

type Ceremony struct {
	caster *cinema.Actor
	rivals []*cinema.Actor
}

func NewCeremony(caster data.WizardBase, losers []data.WizardBase) (*Ceremony, error) {
	actor, err := cinema.Open(cinema.Vortex, caster)
	if err != nil {
		return nil, err
	}
	s := &Ceremony{caster: actor}
	for _, base := range losers {
		r, err := cinema.Open(cinema.Vision, base)
		if err != nil {
			s.Close()
			return nil, err
		}
		s.rivals = append(s.rivals, r)
	}
	return s, nil
}

func (s *Ceremony) Close() {
	if s == nil {
		return
	}
	s.caster.Close()
	for _, r := range s.rivals {
		r.Close()
	}
	s.rivals = nil
}

func (s *Ceremony) Duration() int { return FirstRival + len(s.rivals)*RivalTicks + form }

func (s *Ceremony) at(tick int) (rival, elapsed int, energy float32) {
	n := tick - FirstRival
	if n < 0 || n >= len(s.rivals)*RivalTicks {
		return -1, 0, float32(smooth(float64(min(tick, s.Duration()-tick)) / form))
	}
	return n / RivalTicks, n % RivalTicks, 1
}

// Keep moving as the gate opens and closes. Stretch only the first and
// final gesture so the middle cycles still follow each rival's orbit.
// If nobody is left to banish, play one lift and hold it into the cut.
func (s *Ceremony) handClock(tick int) int {
	tick = max(0, min(tick, s.Duration()))
	if len(s.rivals) == 0 {
		return tick
	}
	n := max(0, min((tick-FirstRival)/RivalTicks, len(s.rivals)-1))
	begin, end := FirstRival+n*RivalTicks, FirstRival+(n+1)*RivalTicks
	if n == 0 {
		begin = 0
	}
	if n == len(s.rivals)-1 {
		end = s.Duration()
	}
	return n*RivalTicks + (tick-begin)*RivalTicks/(end-begin)
}

// Keep the left edge for the full standing figure. The actual shoes and
// the shadow meet a little above the edge of the transparent render.
var standing = image.Rect(1, 70, 113, 182)

func (s *Ceremony) Draw(dst *ebiten.Image, tick int) {
	index, elapsed, energy := s.at(tick)
	skin.DrawChamber(dst, dst.Bounds(), tick)
	w, h := float32(dst.Bounds().Dx()), float32(dst.Bounds().Dy())
	width := scale.Unscale(dst.Bounds().Dx())
	x := focus(width)
	at := uint64(max(0, tick))
	current(dst, at, [2]float32{float32(scale.Scale(x)), .39 * h}, [2]float32{h * (.085 + .424*energy), h * (.054 + .325*energy)}, [3]float32{.22, .69, 1.15}, 1.18*energy, 0)
	skin.Motes(dst, image.Pt(scale.Scale(x), int(h*.807)), int(w*.52), int(h*.619), float64(tick), color.NRGBA{60, 215, 255, 255}, energy)

	figure, u, v := s.caster.At(s.handClock(tick))
	skin.Mist(dst, 55, 179, 47, 7, color.NRGBA{R: 3, G: 4, B: 10, A: 255}, .9)
	cinema.Contact(dst, figure, float64(standing.Min.X), float64(standing.Min.Y), float64(standing.Dx()), float64(standing.Dy()), .71)
	skin.Image(dst, figure, standing, 1)
	hx, hy := float64(standing.Min.X)+u*float64(standing.Dx()), float64(standing.Min.Y)+v*float64(standing.Dy())
	pulse := float64(energy) * (.84 + .16*math.Sin(float64(tick)*.095))
	skin.Glow(dst, hx, hy, 12, 12, color.NRGBA{50, 144, 255, 255}, .51*pulse)
	skin.Glow(dst, hx, hy, 3, 3, skin.Cream, .84*pulse)
	if index < 0 {
		return
	}
	progress := float64(elapsed) / RivalTicks
	rx, ry, size := orbit(width, index, progress)
	alpha := smooth(float64(elapsed)/27) * smooth((size-2)/7)
	if alpha > 0 {
		rival, _, _ := s.rivals[index].At(elapsed)
		skin.OrbAt(dst, rival, rx, ry, size, at, float32(alpha))
	}
	skin.Motes(dst, image.Pt(int(scale.Scale(rx)), int(scale.Scale(ry+size))), int(scale.Scale(size*3+13)), int(scale.Scale(size*2+32)), float64(tick)*1.94, skin.Gold, float32(math.Sin(progress*math.Pi)))
}

func focus(width int) int { return 205 + (width-320)/3 }

func orbit(width, index int, progress float64) (x, y, radius float64) {
	u := smooth(progress)
	angle := u*math.Pi*2.12 - 1.15 + float64(index)*math.Pi
	pivot := focus(width)
	span := min(pivot-standing.Max.X-39, width-pivot-42)
	x = float64(pivot) + float64(span)*(1-u)*math.Cos(angle)
	y = 81 + 39*(1-u)*math.Sin(angle)
	radius = 29 * (1 - smooth((progress-.36)/.64))
	return
}

func runCeremony(caster data.WizardBase, losers []data.WizardBase) (coroutine.AcceptYieldFunc, func(*ebiten.Image)) {
	s, err := NewCeremony(caster, losers)
	if err != nil {
		return failed(err)
	}
	tick := 0
	return func(yield coroutine.YieldFunc) error {
		defer s.Close()
		for tick < s.Duration() && !inputmanager.DismissNotice() {
			tick++
			if yield() != nil {
				break
			}
		}
		return nil
	}, func(dst *ebiten.Image) { s.Draw(dst, tick) }
}

// Finale overlays the winner on the terrain of this campaign. The caller
// owns the planet textures, which can also be absent in the studio.
type Finale struct {
	actor *cinema.Actor
	reign *Reign
}

func NewFinale(wizard data.WizardBase, reign *Reign) (*Finale, error) {
	if reign == nil {
		reign = previewReign(wizard)
	}
	actor, err := cinema.Open(cinema.Vision, wizard)
	if err != nil {
		return nil, err
	}
	return &Finale{actor: actor, reign: reign}, nil
}

func (s *Finale) Close() {
	if s != nil {
		s.actor.Close()
	}
}

func (s *Finale) Draw(dst *ebiten.Image, tick int, opacity float32) {
	image, _, _ := s.actor.At(tick)
	s.reign.draw(dst, image, uint64(tick), opacity)
}

func runFinale(wizard data.WizardBase, reign *Reign) (coroutine.AcceptYieldFunc, func(*ebiten.Image)) {
	s, err := NewFinale(wizard, reign)
	if err != nil {
		return failed(err)
	}
	tick, fade := 0, 0
	return func(yield coroutine.YieldFunc) error {
		defer s.Close()
		if yield() != nil {
			return nil
		}
		for tick < ReignTicks && !inputmanager.DismissNotice() {
			tick++
			if yield() != nil {
				return nil
			}
		}
		for fade < FadeTicks {
			fade++
			if yield() != nil {
				break
			}
		}
		return nil
	}, func(dst *ebiten.Image) { s.Draw(dst, tick, 1-float32(fade)/FadeTicks) }
}

func failed(err error) (coroutine.AcceptYieldFunc, func(*ebiten.Image)) {
	log.Printf("Skipping missing finale art: %v", err)
	return func(coroutine.YieldFunc) error { return err }, func(*ebiten.Image) {}
}

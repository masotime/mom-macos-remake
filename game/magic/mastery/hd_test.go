package mastery

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cinema"
)

func TestMasteryWarningTiming(t *testing.T) {
	for _, tc := range []struct {
		hold          bool
		press, frames int
	}{
		{false, 1000, 602}, // Opening frame, ten seconds, exit frame.
		{false, 50, 51},
		{true, 1800, 1801},
		{true, 50, 51},
	} {
		frames := 0
		play, _ := warning("Sss'ra", tc.hold, func() bool { return frames == 0 || frames == tc.press })
		err := play(func() error {
			frames++
			if frames > tc.frames {
				t.Fatal("dismissal missed", tc)
			}
			return nil
		})
		if err != nil || frames != tc.frames {
			t.Fatal("unexpected warning duration", tc, frames, err)
		}
	}
}

func TestFinaleShaders(t *testing.T) {
	for name, code := range map[string][]byte{"portal": spiralSource, "world": globeSource} {
		t.Run(name, func(t *testing.T) {
			shader, err := ebiten.NewShader(code)
			if err != nil {
				t.Fatal(err)
			}
			shader.Deallocate()
		})
	}
}

func TestRivalsClearCasterAndViewport(t *testing.T) {
	const rim = 4
	for _, width := range []int{320, 365, 366} {
		for rival := range 4 {
			for i := 0; i <= 1000; i++ {
				x, y, radius := orbit(width, rival, float64(i)/1000)
				if radius <= 2 {
					continue
				}
				margin := radius + rim + 7
				if x < margin || y < margin || x > float64(width)-margin || y > 200-margin {
					t.Fatalf("rival %d grazes the viewport at %d: %f, %f", rival, i, x, y)
				}
				dx := x - max(float64(standing.Min.X), min(float64(standing.Max.X), x))
				dy := y - max(float64(standing.Min.Y), min(float64(standing.Max.Y), y))
				if math.Hypot(dx, dy) < radius+rim+5 {
					t.Fatalf("rival %d crosses the caster at %d: %f, %f", rival, i, x, y)
				}
			}
		}
	}
}

func TestCeremonyGestures(t *testing.T) {
	for n := 0; n <= 4; n++ {
		s := Ceremony{rivals: make([]*cinema.Actor, n)}
		previous := 0
		for i := 0; i <= s.Duration(); i++ {
			now := s.handClock(i)
			if now < previous || now > previous+1 || (i >= 2 && now == s.handClock(i-2)) {
				t.Fatalf("hand clock skipped or froze at %d of %d: %d -> %d", i, s.Duration(), previous, now)
			}
			if i >= FirstRival && i < s.Duration()-form && (i-FirstRival)/RivalTicks != now/RivalTicks {
				t.Fatalf("gesture and rival out of phase at %d: %d", i, now)
			}
			previous = now
		}
		if n > 0 && previous != n*RivalTicks {
			t.Fatal(n, previous)
		}
	}
}

func TestCeremonyTiming(t *testing.T) {
	if tl := cinema.Vortex.Timeline(); tl.Count*2 != RivalTicks || tl.Loop != tl.Count {
		t.Fatal("the return no longer meets the opening pose")
	}
	for n := 0; n <= 4; n++ {
		s := Ceremony{rivals: make([]*cinema.Actor, n)}
		if s.Duration() != 180+540*n {
			t.Fatal(s.Duration(), n)
		}
		for i := 0; i <= s.Duration(); i++ {
			rival, elapsed, energy := s.at(i)
			if i < 126 || i >= s.Duration()-54 {
				if rival != -1 || elapsed != 0 {
					t.Fatal(i, rival, elapsed)
				}
				if (i == 0 || i == s.Duration()) && energy != 0 {
					t.Fatal("glow did not fade out", i)
				}
				if i >= 54 && i <= 126 && energy != 1 {
					t.Fatal("glow did not reach full strength", i)
				}
			} else if rival != (i-126)/540 || elapsed != (i-126)%540 || energy != 1 {
				t.Fatal(i, rival, elapsed, energy)
			}
		}
	}
}

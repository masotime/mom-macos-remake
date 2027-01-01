package cinema

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestVisionTimeline(t *testing.T) {
	tl := Vision.Timeline()
	for tick := -4; tick < 1200; tick++ {
		want := max(0, tick/2)
		for want >= 126 {
			want -= 84
		}
		if n := tl.Index(tick); n != want {
			t.Fatalf("tick %d shows %d instead of %d", tick, n, want)
		}
	}
}

func TestVisionScrub(t *testing.T) {
	a, err := Open(Vision, data.WizardMerlin)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	for _, s := range []struct{ tick, exposure, pending int }{
		{0, 0, 1}, {83, 41, 42}, {84, 42, 43}, {251, 125, 42}, {252, 42, 43}, {254, 43, 44},
		{253, 42, 125}, {251, 125, 124}, {419, 125, 124}, {420, 42, 43}, {0, 0, 1},
	} {
		a.At(s.tick)
		if a.current != s.exposure || a.pending != s.pending {
			t.Fatalf("tick %d shows %d prefetches %d", s.tick, a.current, a.pending)
		}
	}
}

func TestVisions(t *testing.T) {
	checkAperture(t, Vision, 0, 9, 42, 69, 98, 125)
}

func TestAudiences(t *testing.T) {
	checkAperture(t, Reply, 0, 9, 37, 61, 83)
}

func checkAperture(t *testing.T, role Role, poses ...int) {
	t.Helper()
	for wizard := data.WizardMerlin; wizard <= data.WizardKali; wizard++ {
		t.Run(fmt.Sprintf("%02d", wizard), func(t *testing.T) {
			r, err := readReel(files, role, wizard)
			if err != nil {
				t.Fatal(err)
			}
			defer r.src.Close()
			p := make([]byte, 4*r.Width*r.Height)
			var first []byte
			for _, n := range poses {
				if err := r.read(n, p); err != nil {
					t.Fatal(err)
				}
				if p[(r.Height/2*r.Width+r.Width/2)*4+3] < 192 {
					t.Errorf("empty aperture at frame %d", n)
				}
				if n == 0 {
					first = bytes.Clone(p)
				} else if bytes.Equal(first, p) {
					t.Errorf("frozen face on frame %d", n)
				}
			}
		})
	}
}

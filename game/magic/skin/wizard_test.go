package skin

import (
	"image"
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestWizardPaintings(t *testing.T) {
	for id := data.WizardMerlin; id <= data.WizardKali; id++ {
		picture := Wizard(int(id))
		if picture != Wizard(int(id)) {
			t.Errorf("wizard %d reloaded its portrait", id)
		}
		switch id {
		case data.WizardMerlin, data.WizardRaven, data.WizardFreya, data.WizardTlaloc:
			size := picture.Bounds().Size()
			if size.X != size.Y || size.X < 93*7 {
				t.Errorf("wizard %d has a %v painting for the square HD card", id, size)
			}
		default:
			if picture != sages()[id] {
				t.Errorf("wizard %d lost its atlas portrait", id)
			}
		}
	}
	for _, id := range []int{-1, 14, 100} {
		if picture := Wizard(id); picture != sages()[14] || picture.Bounds().Size() != image.Pt(300, 300) {
			t.Errorf("wizard %d should use the anonymous portrait", id)
		}
	}
}

func TestWizardMedallion(t *testing.T) {
	for i := -1; i <= 14; i++ {
		card, disc := Wizard(i), WizardMedallion(i)
		if disc != WizardMedallion(i) || card.Bounds().Size() != disc.Bounds().Size() {
			t.Errorf("unstable portrait for %d", i)
		}
		if (card != disc) != (i == int(data.WizardRaven)) {
			t.Errorf("unexpected circular framing for %d", i)
		}
	}
	for _, x := range []float64{-.6, -.22, 0, .22, .6} {
		for _, y := range []float64{-.235, -.11, .145, .7} {
			if u, v := ravenCap(x, y); u != x || v != y {
				t.Errorf("moved facial feature at (%g,%g)", x, y)
			}
		}
	}
	// At the two horn tips the upper arc must reach the strip of sky
	// above them before hitting the gold rim.
	for _, x := range []float64{-.54, .54} {
		u, v := ravenCap(x, -math.Sqrt(.96*.96-x*x))
		if math.Abs(u-math.Copysign(.65, x)) > .012 || v > -.973 {
			t.Errorf("missing tip near (%g,%g)", u, v)
		}
	}
}

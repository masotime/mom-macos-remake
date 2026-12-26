package skin

import (
	"image"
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

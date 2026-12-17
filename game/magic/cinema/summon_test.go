package cinema

import (
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestSummoning(t *testing.T) {
	for wizard := data.WizardMerlin; wizard <= data.WizardMerlin; wizard++ {
		checkSummoner(t, wizard)
	}
}

func checkSummoner(t *testing.T, wizard data.WizardBase) {
	t.Helper()
	r, err := readReel(files, Summon, wizard)
	if err != nil {
		t.Fatal(err)
	}
	defer r.src.Close()
	if r.Index(300) != 150 || r.Index(400) != 200 || r.Index(500) != 200 {
		t.Fatal("incorrect final or foreign report pose")
	}
	if r.hand[0][1]-r.hand[64][1] < .16 || r.hand[200][1]-r.hand[64][1] < .14 {
		t.Fatal(wizard, "palm missed arrival")
	}
	frame := make([]byte, 4*r.Width*r.Height)
	floor := 0
	for _, n := range []int{0, 24, 64, 105, 150, 175, 200} {
		if err := r.read(n, frame); err != nil {
			t.Fatal(err)
		}
		b := extent(frame, r.Width, r.Height)
		if n == 0 {
			floor = b.Max.Y
		}
		if b.Empty() || b.Min.X < 1 || b.Min.Y < 1 || b.Max.X >= r.Width || b.Max.Y < 758 || b.Max.Y > 776 || math.Abs(float64(b.Max.Y-floor)) > 3 {
			t.Fatal(wizard, n, b)
		}
		x, y := r.hand[n][0], r.hand[n][1]
		if x < .64 || x > .95 || y < .06 || y > .56 {
			t.Fatal(wizard, n, "palm", x, y)
		}
	}
}

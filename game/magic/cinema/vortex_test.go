package cinema

import (
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestInvocation(t *testing.T) {
	for wizard := data.WizardMerlin; wizard <= data.WizardSharee; wizard++ {
		verifyInvocation(t, wizard)
	}
}

func verifyInvocation(t *testing.T, wizard data.WizardBase) {
	t.Helper()
	r, err := readReel(files, Vortex, wizard)
	if err != nil {
		t.Fatal(err)
	}
	defer r.src.Close()

	// The hands must rise, hold, then meet the next opening pose with
	// both elbows and the hems still in shot. Check contact on the floor.
	if r.hand[0][1]-r.hand[44][1] < .12 || math.Hypot(r.hand[269][0]-r.hand[0][0], r.hand[269][1]-r.hand[0][1]) > .009 {
		t.Fatalf("%v: discontinuous hand motion", wizard)
	}
	p := make([]byte, 4*r.Width*r.Height)
	first := 0
	for _, n := range []int{0, 22, 46, 125, 221, 247, 269} {
		if err := r.read(n, p); err != nil {
			t.Fatal(err)
		}
		b := extent(p, r.Width, r.Height)
		if n == 0 {
			first = b.Max.Y
		}
		if b.Empty() || b.Min.X < 1 || b.Max.X >= r.Width || b.Min.Y < 1 || b.Max.Y >= r.Height || math.Abs(float64(first-b.Max.Y)) > 3 {
			t.Fatalf("%v at %d: motion off stage, %v", wizard, n, b)
		}
	}
}

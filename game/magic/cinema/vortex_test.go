package cinema

import (
	"fmt"
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestInvocation(t *testing.T) {
	for wizard := data.WizardMerlin; wizard <= data.WizardKali; wizard++ {
		t.Run(fmt.Sprintf("%02d", wizard), func(t *testing.T) {
			verifyInvocation(t, wizard)
		})
	}
}

func verifyInvocation(t *testing.T, wizard data.WizardBase) {
	t.Helper()
	r, err := readReel(files, Vortex, wizard)
	if err != nil {
		t.Fatal(err)
	}
	defer r.src.Close()

	// The spell light follows the far hand, which starts high and
	// draws inward as it rises. Keep the light up throughout the hold.
	start, peak, end := r.hand[0], r.hand[44], r.hand[269]
	if start[0]-peak[0] < .05 || start[1]-peak[1] < .05 || math.Hypot(end[0]-start[0], end[1]-start[1]) > .009 {
		t.Fatalf("far hand: start %v, peak %v, end %v", start, peak, end)
	}
	for n := 44; n <= 221; n++ {
		if h := r.hand[n]; math.Hypot(h[0]-peak[0], h[1]-peak[1]) > .03 {
			t.Fatalf("lost hold at %d: %v from %v", n, h, peak)
		}
	}
	p := make([]byte, 4*r.Width*r.Height)
	first := 0
	near := make(map[int]int)
	for _, n := range []int{0, 22, 44, 46, 125, 221, 247, 269} {
		if err := r.read(n, p); err != nil {
			t.Fatal(err)
		}
		b := extent(p, r.Width, r.Height)
		// The near hand makes the wide sweep in the Classic animation.
		// Stop just short of the centre to exclude the headdresses.
		near[n] = topOfPose(t, wizard, p, r.Width, r.Width*47/100)
		if n == 0 {
			first = b.Max.Y
		}
		if b.Empty() || b.Min.X < 1 || b.Max.X >= r.Width || b.Min.Y < 1 || b.Max.Y >= r.Height || math.Abs(float64(first-b.Max.Y)) > 3 {
			t.Fatalf("%v at %d: motion off stage, %v", wizard, n, b)
		}
	}
	for _, n := range []int{44, 46, 125, 221} {
		if float64(near[0]-near[n]) < .12*float64(r.Height) {
			t.Fatalf("missing near hand lift at %d: %v", n, near)
		}
	}
	if !(near[0] > near[22] && near[22] > near[44] && near[221] < near[247] && near[247] < near[269]) ||
		math.Abs(float64(near[269]-near[0])) > 3 {
		t.Fatalf("discontinuous near hand sweep: %v", near)
	}
}

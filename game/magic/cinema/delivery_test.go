package cinema

import (
	"fmt"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Run this release check with MOM_CHECK_REELS=1, -count=1 and -parallel 4.
// The regular tests sample each action and the transitions between them.
// This also checks the intervening exposures in the actual playback format.
func TestDeliveredFrames(t *testing.T) {
	if os.Getenv("MOM_CHECK_REELS") != "1" {
		t.Skip("set MOM_CHECK_REELS=1 to decode the entire cast")
	}
	for wizard := data.WizardMerlin; wizard <= data.WizardKali; wizard++ {
		for _, role := range []Role{Study, Cast, Defend, Vision, Reply, Vortex, Summon, Surrender} {
			t.Run(fmt.Sprintf("%02d/%s", wizard, role), func(t *testing.T) {
				t.Parallel()
				r, err := readReel(files, role, wizard)
				if err != nil {
					t.Fatal(err)
				}
				defer r.src.Close()
				frame := make([]byte, 4*r.Width*r.Height)
				for n := range r.Count {
					if err := r.read(n, frame); err != nil {
						t.Fatal(err)
					}
					if role == Vision || role == Reply {
						if frame[4*(r.Height/2*r.Width+r.Width/2)+3] < 192 {
							t.Fatalf("empty aperture at %d", n)
						}
						continue
					}
					b := extent(frame, r.Width, r.Height)
					if b.Empty() || b.Min.X < 1 || b.Max.X >= r.Width || b.Min.Y < 1 || role != Cast && b.Max.Y >= r.Height {
						t.Fatalf("bad framing at %d: %v", n, b)
					}
					if role == Summon && (b.Max.Y < 758 || b.Max.Y > 776) {
						t.Fatalf("wizard off the paving at %d: %v", n, b)
					}
					if (role == Defend || role == Surrender) && (b.Max.Y < 706 || b.Max.Y > 721) {
						t.Fatalf("feet off the floor at %d: %v", n, b)
					}
				}
				t.Logf("decoded %d exposures", r.Count)
			})
		}
	}
}

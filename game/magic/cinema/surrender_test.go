package cinema

import (
	"fmt"
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// The guard and raider takes share their 93-frame run-up in Blender. Compare
// the actual delivered silhouettes as well, to catch a shifted camera, a
// different actor or a restart of the cloth solve at the cut.
func TestSurrender(t *testing.T) {
	for wizard := data.WizardMerlin; wizard <= data.WizardKali; wizard++ {
		t.Run(fmt.Sprintf("%02d", wizard), func(t *testing.T) {
			g, err := readReel(files, Defend, wizard)
			if err != nil {
				t.Fatal(err)
			}
			defer g.src.Close()
			r, err := readReel(files, Surrender, wizard)
			if err != nil {
				t.Fatal(err)
			}
			defer r.src.Close()
			if g.Width != r.Width || g.Height != r.Height || g.Index(r.Start-1) != 92 || r.Index(447) != 130 {
				t.Fatal("shield pose does not meet the continuation")
			}
			shield := make([]byte, 4*g.Width*g.Height)
			if err := g.read(92, shield); err != nil {
				t.Fatal(err)
			}
			feet := extent(shield, r.Width, r.Height).Max.Y
			shoulders := make(map[int]int)
			frame := make([]byte, len(shield))
			for _, n := range []int{0, 26, 57, 94, 120, 130} {
				if err := r.read(n, frame); err != nil {
					t.Fatal(err)
				}
				b := extent(frame, r.Width, r.Height)
				if b.Empty() || b.Min.X < 1 || b.Min.Y < 1 || b.Max.X >= r.Width || math.Abs(float64(b.Max.Y-feet)) > 3 {
					t.Fatal("lost contact or clipped at", n, b)
				}
				shoulders[n] = bowHeight(t, wizard, frame, r.Width, r.Height)
				if n == 0 {
					union, change := 0, 0
					for j := 3; j < len(frame); j += 4 {
						a, b := frame[j] >= 96, shield[j] >= 96
						if a || b {
							union++
						}
						if a != b {
							change++
						}
					}
					if 20*change > union {
						t.Fatalf("pose jumped at first exposure (%d of %d pixels)", change, union)
					}
				}
			}
			if shoulders[120]-shoulders[26] < 24 || r.hand[120][1]-r.hand[0][1] < .13 {
				t.Fatalf("missing bow or hand drop: %v, %v to %v", shoulders, r.hand[0], r.hand[120])
			}
		})
	}
}

func bowHeight(t *testing.T, wizard data.WizardBase, frame []byte, width, height int) int {
	t.Helper()
	// Sss'ra keeps his wings raised throughout the bow. His head is
	// the highest patch of scales, well above the hands at both cues.
	if wizard == data.WizardSssra {
		return topOfPose(t, wizard, frame, width, width)
	}
	// Raven's loose hair rises above his head in the bow. Follow the
	// upper fifth of the silhouette, including the guard and shoulders.
	rows := make([]int, height)
	area := 0
	for j := 3; j < len(frame); j += 4 {
		if frame[j] >= 96 {
			rows[j/(4*width)]++
			area++
		}
	}
	if area == 0 {
		t.Fatal("empty actor")
	}
	total := 0
	for y, row := range rows {
		total += row
		if total*5 >= area {
			return y
		}
	}
	t.Fatal("missing shoulders")
	return -1
}

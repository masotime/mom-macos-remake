package cinema

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Check the delivered frames, including the alpha after scaling and encoding.
// Zero-based bottom edges in the defense take should land at y=167 in the lab.
func extent(p []byte, width, height int) image.Rectangle {
	r := image.Rect(0, 0, width, height)
	r.Min, r.Max = r.Max, r.Min
	for y := range height {
		row := p[4*y*width : 4*(y+1)*width]
		for x := range width {
			if row[x*4+3] >= 96 {
				r.Min.X = min(x, r.Min.X)
				r.Min.Y = min(y, r.Min.Y)
				r.Max.X = max(x+1, r.Max.X)
				r.Max.Y = y + 1
			}
		}
	}
	return r
}

// Measure the top of a moving part in the delivered picture. Count a
// small patch of opaque pixels so a single stray hair or feather cannot
// set the height. Sss'ra's green scales move in front of his purple wings.
func topOfPose(t *testing.T, wizard data.WizardBase, p []byte, width, columns int) int {
	t.Helper()
	area := 0
	for y := range len(p) / (4 * width) {
		row := p[4*y*width : 4*(y*width+columns)]
		for x := 0; x < len(row); x += 4 {
			if row[x+3] < 96 {
				continue
			}
			if wizard == data.WizardSssra && (row[x+1] <= row[x] || row[x+1] <= row[x+2]) {
				continue
			}
			area++
			if area == 300 {
				return y
			}
		}
	}
	t.Fatalf("%v: no figure in the first %d columns", wizard, columns)
	return -1
}

func TestPerformances(t *testing.T) {
	for wizard := data.WizardMerlin; wizard <= data.WizardKali; wizard++ {
		for _, role := range []Role{Study, Defend, Cast} {
			t.Run(fmt.Sprintf("%02d/%s", wizard, role), func(t *testing.T) {
				r, err := readReel(files, role, wizard)
				if err != nil {
					t.Fatal(err)
				}
				defer r.src.Close()
				if role == Cast {
					for i := 40; i <= 121; i++ {
						h := r.hand[i]
						if math.Abs(192+128*h[0]-214.75) > .24 || math.Abs(44+156*h[1]-91.7) > .24 {
							t.Fatalf("lightning misses hand on exposure %d: %v", i, h)
						}
					}
				}
				if role == Study && r.hand[0][1]-r.hand[193][1] < .18 {
					t.Fatal("no rise into spell light")
				}
				frames := map[Role][]int{
					Study:  {0, 78, 148, 193, 205},
					Cast:   {0, 40, 75, 121, 197},
					Defend: {0, 42, 87, 92, 106, 139, 171},
				}[role]
				frame := make([]byte, r.Width*r.Height*4)
				tops := map[int]int{}
				floor, high := -1, r.Height
				var first []byte
				for _, n := range frames {
					if err := r.read(n, frame); err != nil {
						t.Fatal(err)
					}
					if n == 0 {
						first = bytes.Clone(frame)
					} else if bytes.Equal(frame, first) {
						t.Errorf("frozen actor at %d", n)
					}
					box := extent(frame, r.Width, r.Height)
					if box.Empty() || box.Min.X < 1 || box.Max.X >= r.Width || box.Min.Y < 1 || role != Cast && box.Max.Y >= r.Height {
						t.Fatalf("cut off or empty at %d: %v", n, box)
					}
					floor = max(floor, box.Max.Y)
					high = min(high, box.Max.Y)
					tops[n] = box.Min.Y
				}
				if role == Defend {
					if floor > 721 || high < 706 || floor-high > 3 {
						t.Errorf("feet leave the floor: %d..%d", high, floor)
					}
					if tops[87] < tops[0]+30 || tops[87] < tops[106]+18 {
						t.Errorf("missing cower or recoil: %v", tops)
					}
				}
			})
		}
	}
}

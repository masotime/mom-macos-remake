package hdart

import (
	"fmt"
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Inspect the shipped alpha channels, including transitions between sheets.
// A detached ground shadow, raised hem or clipped headdress should fail here.
func TestDefenderFooting(t *testing.T) {
	const width, height = 560, 756
	for wizard := data.WizardMerlin; wizard <= data.WizardKali; wizard++ {
		var top [48]int
		floor := 0
		for sheet := range 3 {
			name := fmt.Sprintf("banish-def%02d-%d.webp", wizard, sheet)
			im, err := decode(name)
			if err != nil {
				t.Fatal(err)
			}
			p, ok := im.(*image.NRGBA)
			if !ok || p.Bounds() != image.Rect(0, 0, 4*width, 4*height) {
				t.Fatalf("bad sheet %s: %T %v", name, im, im.Bounds())
			}
			for n := range 16 {
				frame := 16*sheet + n
				x0, y0 := n%4*width, n/4*height
				top[frame] = height
				bottom := -1
				for y := range height {
					i := p.PixOffset(x0, y0+y)
					row := p.Pix[i : i+width*4]
					for x := range width {
						if row[x*4+3] < 96 {
							continue
						}
						if x < 4 || x >= width-4 || y < 4 {
							t.Fatalf("%s clips pose %d at %d,%d", name, frame, x, y)
						}
						top[frame] = min(top[frame], y)
						bottom = y
					}
				}
				if frame == 0 {
					floor = bottom
				}
				if bottom < 707 || bottom > 719 || bottom < floor-2 || bottom > floor+2 {
					t.Fatalf("%s pose %d lost contact, foot at %d vs %d", name, frame, bottom, floor)
				}
			}
		}
		// All hats and the dragon's wings dip with the head and rise at impact.
		if top[33]-top[0] < 35 || top[33]-top[42] < 20 {
			t.Fatalf("defender %d lacks crouch or recoil: %d / %d / %d", wizard, top[0], top[33], top[42])
		}
	}
}

package cinema

import (
	"fmt"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Check every packed pose. Use the opaque silhouette so movement in the
// floor shadow, noise and the spell light cannot pass as animal movement.
func TestFamiliarTakes(t *testing.T) {
	for realm := data.LifeMagic; realm <= data.ChaosMagic; realm++ {
		t.Run(fmt.Sprintf("%02d", realm), func(t *testing.T) {
			r, err := readFamiliar(files, realm)
			if err != nil {
				t.Fatal(err)
			}
			defer r.src.Close()
			frame := make([]byte, 4*r.Width*r.Height)
			first := make([]bool, r.Width*r.Height)
			planted := make([]bool, len(first))
			low, high, difference := 0, r.Height, 0
			for n := range r.Count {
				if err := r.read(n, frame); err != nil {
					t.Fatal(n, err)
				}
				bottom, changed := 0, 0
				for i := range first {
					x, y := i%r.Width, i/r.Width
					a := frame[4*i+3]
					if (x == 0 || y == 0 || x == r.Width-1 || y == r.Height-1) && a != 0 {
						t.Fatalf("visible plate edge at %d, %d on frame %d", x, y, n)
					}
					solid := a >= 196
					if n == 0 {
						first[i] = solid
						planted[i] = solid
					}
					planted[i] = planted[i] && solid
					if solid {
						bottom = y + 1
					}
					if first[i] != solid {
						changed++
					}
				}
				difference = max(difference, changed)
				low, high = max(low, bottom), min(high, bottom)
			}
			if high < 165 || low > 208 || low-high > 2 {
				t.Fatalf("contact moved from %d to %d", high, low)
			}
			contact := 0
			for _, on := range planted[(low-6)*r.Width:] {
				if on {
					contact++
				}
			}
			if contact < 5 || difference < 250 {
				t.Errorf("expected planted feet and an animated silhouette, got %d fixed, %d changed", contact, difference)
			}
			t.Logf("%d exposures, contact %d–%d, %d fixed and %d moving pixels", r.Count, high, low, contact, difference)
		})
	}
}

func TestFamiliarScrub(t *testing.T) {
	a, err := OpenFamiliar(data.SorceryMagic)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	for _, tick := range []int{0, 100, 378, 399, 378, 100, 100, 101, 37, 424, 425} {
		_, x, y := a.At(tick)
		if a.current != Study.Timeline().Index(tick) || x != 0 || y != 0 {
			t.Fatalf("wrong pose or unexpected hand marker at tick %d", tick)
		}
	}
}

func TestFamiliarIdentity(t *testing.T) {
	for _, realm := range []data.MagicType{data.MagicNone, data.ArcaneMagic, -1} {
		if _, err := readFamiliar(files, realm); err == nil {
			t.Fatal("accepted invalid realm", realm)
		}
	}
	if _, err := readReel(files, familiar, data.WizardRaven); err == nil {
		t.Fatal("confused a wizard with a realm")
	}
	dove, err := fs.ReadFile(files, "familiar-01.reel")
	if err != nil {
		t.Fatal(err)
	}
	wrong := fstest.MapFS{"familiar-02.reel": &fstest.MapFile{Data: dove}}
	if _, err := readFamiliar(wrong, data.SorceryMagic); err == nil {
		t.Fatal("accepted a dove in place of a scarab")
	}
}

package skin

import (
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestOrbitingHighlights(t *testing.T) {
	// Exercise the whole stream and all of the overlapping beads using
	// fractional positions. No screenshot data is needed in this package.
	dst := ebiten.NewImage(1024, 1024)
	defer dst.Deallocate()
	face := ebiten.NewImage(512, 512)
	defer face.Deallocate()
	for _, tick := range []uint64{1, 92, 603} {
		Motes(dst, image.Pt(575, 720), 330, 525, float64(tick), Gold, .89)
		OrbMotes(dst, 77.25, 68.75, 29.5, float64(tick), .89)
		OrbAt(dst, face, 77.25, 68.75, 29.5, tick, .97)
		SummoningRing(dst, 288, 488, 240, float64(tick), Gold)
	}
	var b beads
	b.ring(20.5, 12.25, 6, 1, Gold)
	for _, v := range b.corners[:4] {
		if v.DstX-v.SrcX != 20.5 || v.DstY-v.SrcY != 12.25 || v.Custom0 != 6.5 || v.Custom1 != 5.5 {
			t.Fatal("ring moved off centre", v)
		}
	}
}

func TestOrbMotesStayClearOfFace(t *testing.T) {
	// The rising lights should clear both sides of the rim during the
	// fade. The central part of the face must stay clear at every tick.
	for tick := range 540 {
		now := float64(tick) * 1.94
		left, right := false, false
		for i := range moteCount {
			life := moteLife(float64(i), now)
			x, y := orbMote(i, life, now)
			r := math.Hypot(x, y)
			if !(r > .8 && r < 1.4) {
				t.Fatalf("tick %d, mote %d at radius %.3f", tick, i, r)
			}
			left = left || x < -1.08
			right = right || x > 1.08
		}
		if !left || !right {
			t.Fatalf("missing sparks beside the orb at tick %d", tick)
		}
	}
}

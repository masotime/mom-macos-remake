package skin

import (
	"image"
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

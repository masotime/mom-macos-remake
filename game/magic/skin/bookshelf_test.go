package skin

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestSpellbookBindings(t *testing.T) {
	pixels := painting("bindings")
	var seen []image.Rectangle
	for i, m := range []data.MagicType{data.LifeMagic, data.DeathMagic, data.ChaosMagic, data.NatureMagic, data.SorceryMagic} {
		if bindingColumn(m) != i {
			t.Fatal("wrong realm", m)
		}
		for _, spine := range bindings()[i] {
			r := spine.Bounds()
			if !r.In(pixels.Bounds()) || r.Dx() < 125 || r.Dy() < 360 {
				t.Fatal("invalid spine", m, r)
			}
			for _, prev := range seen {
				if r.Overlaps(prev) {
					t.Fatal("overlapping bindings", prev, r)
				}
			}
			seen = append(seen, r)
			// Sample the painted interior and check there is a transparent
			// gutter between this binding and the next row.
			for y := r.Min.Y + 15; y < r.Max.Y-15; y += 12 {
				for x := r.Min.X + 18; x < r.Max.X-18; x += 12 {
					if _, _, _, a := pixels.At(x, y).RGBA(); a < 0xc000 {
						t.Fatalf("gap in %s binding at %d,%d", m, x, y)
					}
				}
			}
			for _, y := range []int{r.Min.Y - 3, r.Max.Y + 3} {
				if _, _, _, a := pixels.At(r.Min.X+r.Dx()/2, y).RGBA(); a > 0x4000 {
					t.Fatal("adjacent binding in gutter", m, r)
				}
			}
		}
	}
	if len(seen) != 15 {
		t.Fatal(len(seen))
	}
}

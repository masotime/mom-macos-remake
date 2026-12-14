package ui

import (
	"image"
	"testing"
)

func TestTooltipFits(t *testing.T) {
	for _, area := range []image.Rectangle{image.Rect(2, 2, 318, 198), image.Rect(11, 21, 131, 81)} {
		for _, size := range []image.Point{{24, 14}, {95, 14}, {188, 24}, {400, 24}} {
			for y := area.Min.Y; y < area.Max.Y; y++ {
				for _, x := range []int{area.Min.X, area.Min.X + 50, area.Max.X - 1} {
					p := image.Pt(x, y)
					r := tooltipBox(area, image.Rect(0, 0, 0, 0), p, size)
					if !r.In(area) || p.In(r) || r.Dx() != min(size.X, area.Dx()) || r.Dy() != size.Y {
						t.Fatalf("pointer %v in %v, size %v produced %v", p, area, size, r)
					}
				}
			}
		}
	}
	field := image.Rect(2, 2, 318, 198)
	for _, r := range []image.Rectangle{image.Rect(90, 82, 118, 107), image.Rect(9, 51, 70, 59), image.Rect(283, 2, 318, 22)} {
		if tooltipBox(field, r, r.Min.Add(image.Pt(4, 3)), image.Pt(76, 14)).Overlaps(r) {
			t.Fatal("obscured the active label", r)
		}
	}
}

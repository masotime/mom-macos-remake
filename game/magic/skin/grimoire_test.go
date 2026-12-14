package skin

import (
	"image"
	"testing"
)

func TestSigilCuts(t *testing.T) {
	for _, p := range append(sigilPages, deedPages...) {
		src := painting(p.name)
		for i, key := range p.titles {
			rect := p.cell(i, src.Bounds())
			margin := rect.Inset(1)
			border, pixels := 0, 0
			for y := rect.Min.Y; y < rect.Max.Y; y++ {
				for x := rect.Min.X; x < rect.Max.X; x++ {
					_, _, _, a := src.At(x, y).RGBA()
					if a <= 96*257 {
						continue
					}
					pixels++
					if !image.Pt(x, y).In(margin) {
						border++
					}
				}
			}
			if border > 0 || pixels < 8000 || pixels > rect.Dx()*rect.Dy()*9/10 {
				t.Errorf("%s %s: %d painted pixels, %d across a cut", p.name, key, pixels, border)
			}
		}
	}
}

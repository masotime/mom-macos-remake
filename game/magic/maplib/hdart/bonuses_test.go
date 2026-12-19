package hdart

import (
	"image"
	"image/color"
	"testing"
)

func TestMineralEdge(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 100, 80))
	coal := color.NRGBA{23, 21, 20, 255}
	src.SetNRGBA(60, 40, coal)
	src.SetNRGBA(29, 40, coal) // adjacent sprite
	got := rimOre(src, image.Rect(30, 10, 90, 70))
	if got.NRGBAAt(30, 30) != coal || got.NRGBAAt(37, 30).R < 200 || got.NRGBAAt(40, 30).R > 60 || got.NRGBAAt(40, 30).A == 0 {
		t.Fatal("lost mineral, light rim or dark contour")
	}
	if got.NRGBAAt(0, 30).A != 0 || got.NRGBAAt(49, 30).A != 0 {
		t.Fatal("edge escaped the cutout")
	}
}

func TestAdamantiumFacets(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 6, 1))
	green := color.NRGBA{14, 175, 37, 210}
	palette := []color.NRGBA{green, green, {143, 127, 111, 255}, {248, 248, 248, 255}, {0, 255, 0, 255}, green}
	for x, c := range palette {
		src.SetNRGBA(x, 0, c)
	}
	roseOre(src, image.Rect(1, 0, 5, 1))
	for x, c := range palette {
		got := src.NRGBAAt(x, 0)
		if x == 1 || x == 4 {
			if !(got.R > got.B && got.B > got.G && got.A == c.A && got.R >= c.G) {
				t.Errorf("facet %d did not turn rose: %v", x, got)
			}
		} else if got != c {
			t.Errorf("changed rock, glint or neighboring cell %d: %v", x, got)
		}
	}
}

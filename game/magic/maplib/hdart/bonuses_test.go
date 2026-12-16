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

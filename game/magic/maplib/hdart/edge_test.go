package hdart

import (
	"image"
	"image/color"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestSiteContour(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 60, 60))
	stone := color.NRGBA{121, 112, 107, 255}
	src.SetNRGBA(10, 9, stone)
	src.SetNRGBA(50, 10, stone)                    // over the cut
	src.SetNRGBA(40, 45, color.NRGBA{0, 0, 0, 58}) // faint contact shadow
	out := outlined(src, image.Rect(10, 9, 50, 52), sitePadding, siteEdge)
	at := func(x, y int) color.NRGBA { return out.NRGBAAt(x+sitePadding, y+sitePadding) }
	if at(0, 0) != stone || at(-3, 0).R < 220 || at(-3, 0).B >= at(-3, 0).R {
		t.Fatal("lost masonry or light rim across the edge of a cell")
	}
	shadow, fade := at(-11, 0), at(-18, 0)
	if shadow.R > 50 || shadow.A <= fade.A || fade.A == 0 || at(-sitePadding, 0).A != 0 {
		t.Fatal("shadow must feather out into the gutter")
	}
	if at(40, 1).A != 0 || at(29, 36).A != 0 {
		t.Fatal("outlined the neighboring cell or a contact shadow")
	}
}

func TestGuardedSiteArt(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		r := Landscape(plane)
		for i, orig := range r.Sites {
			got, pad := r.MapSite(i)
			if i < 8 {
				if orig == nil || got == nil || got == orig || pad == 0 || got.Bounds().Inset(pad).Size() != orig.Bounds().Size() {
					t.Fatalf("%v site %d missing or rescaled", plane, i)
				}
			} else if got != orig || pad != 0 {
				t.Fatalf("%v node or open tower %d decorated as a lair", plane, i)
			}
		}
	}
}

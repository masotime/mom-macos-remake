package hdart

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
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

func TestFineContour(t *testing.T) {
	near, far := fineEdge(6), fineEdge(27)
	if near.R < 200 || near.A < 140 || far.R > 50 || far.A == 0 || far.A >= near.A {
		t.Fatal("missing light line or feathered shadow")
	}
	for d := 33; d < edgeLimit; d++ {
		if fineEdge(d).A != 0 {
			t.Fatal("contour exceeds the clear space between cells")
		}
	}
}

func TestTownContour(t *testing.T) {
	inner, ink, fade := townEdge(3), townEdge(16), townEdge(32)
	if inner.R < 220 || inner.B >= inner.G || ink.R > 35 || ink.A < 220 ||
		fade.A == 0 || fade.A >= ink.A || townEdge(edgeLimit-1).A != 0 {
		t.Fatal("expected gilt, dark outline and a transparent gutter")
	}
}

func TestMapContours(t *testing.T) {
	check := func(name string, orig, got *ebiten.Image, pad int) {
		t.Helper()
		if orig == nil || got == nil || got == orig || got.Bounds().Inset(pad).Size() != orig.Bounds().Size() {
			t.Fatalf("%s missing or rescaled", name)
		}
	}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		r := Landscape(plane)
		for i, orig := range r.Sites {
			got, pad := r.MapSite(i)
			check(fmt.Sprintf("%v site %d", plane, i), orig, got, pad)
		}
	}
	for k := data.BonusWildGame; k <= data.BonusCrysxCrystal; k++ {
		check(k.String(), Bonus(k), MapBonus(k), 0)
	}
}

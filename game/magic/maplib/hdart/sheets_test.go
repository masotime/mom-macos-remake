package hdart

import (
	"image"
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestLandscapeSheets(t *testing.T) {
	plates := append(settlements[:], features[:]...)
	for _, p := range append(plates, minerals) {
		src := p.read()
		want := image.Pt(1448, 1086)
		if p.three {
			want = image.Pt(1254, 1254)
		}
		if src.Bounds().Size() != want || src.ColorModel() != color.NRGBAModel {
			t.Errorf("expected a transparent %v sheet for %s", want, p.file)
		}
		for i := range p.columns() * 3 {
			rect := p.box(i, src.Bounds())
			inner := rect.Inset(1)
			count, cut := 0, 0
			for y := rect.Min.Y; y < rect.Max.Y; y++ {
				for x := rect.Min.X; x < rect.Max.X; x++ {
					_, _, _, a := src.At(x, y).RGBA()
					if a <= 96*257 {
						continue
					}
					count++
					if !image.Pt(x, y).In(inner) {
						cut++
					}
				}
			}
			if cut > 0 || count < 9000 || count > rect.Dx()*rect.Dy()*9/10 {
				t.Errorf("%s %d: %d painted pixels, %d on edge", p.file, i, count, cut)
			}
		}
	}
}

func TestRangePaintings(t *testing.T) {
	seen := map[*ebiten.Image]bool{}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		r := Landscape(plane)
		for _, sheet := range append(r.Ranges[:], r.Ground, r.Slopes, r.Passes, r.Foothills) {
			if sheet == nil || seen[sheet] {
				t.Fatalf("missing or repeated terrain painting for %v", plane)
			}
			seen[sheet] = true
			if size := sheet.Bounds().Size(); size.X < 1000 || size.Y < 1000 || size.X != size.Y {
				t.Errorf("expected square high-resolution terrain for %v, got %v", plane, size)
			}
		}
	}
}

func TestEverySettlement(t *testing.T) {
	seen := map[*ebiten.Image]bool{}
	mapped := map[*ebiten.Image]bool{}
	check := func(plain, bordered *ebiten.Image, pad int) {
		t.Helper()
		if plain == nil || bordered == nil || plain == bordered || pad <= 0 ||
			plain.Bounds().Size() != bordered.Bounds().Inset(pad).Size() {
			t.Fatal("settlement contour changed the size of the original art")
		}
		seen[plain], mapped[bordered] = true, true
	}
	for _, race := range []data.Race{data.RaceHighMen, data.RaceHighElf, data.RaceTroll} {
		town, _ := Settlement(race, 0, true, false, false)
		camp, _, pad := MapSettlement(race, 0, true, false, false)
		check(town, camp, pad)
		for i := 0; i < 5; i++ {
			for _, walls := range []bool{false, true} {
				ground, none := Settlement(race, i, false, walls, false)
				flying, island := Settlement(race, i, false, walls, true)
				if ground == nil || flying != ground || none != nil || island == nil {
					t.Errorf("town %v size %d walls %t", race, i, walls)
				}
				onMap, base, pad := MapSettlement(race, i, false, walls, false)
				lifted, rock, _ := MapSettlement(race, i, false, walls, true)
				if onMap != lifted || base != nil {
					t.Fatal("unexpected map artwork for Flying Fortress")
				}
				check(ground, onMap, pad)
				check(island, rock, pad)
			}
		}
	}
	if len(seen) != 36 || len(mapped) != 36 {
		t.Errorf("expected 36 settlement images, found %d plain and %d outlined", len(seen), len(mapped))
	}
}

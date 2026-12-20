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

func TestReliefFootprint(t *testing.T) {
	// Same hillside with two different source margins. A tiny fleck of
	// paint below the foot should not produce a vertical streak.
	for _, profile := range []reliefFade{treeFade, peakFade, hillFade} {
		src := image.NewNRGBA(image.Rect(0, 0, 170, 90))
		for _, x := range []int{12, 102} {
			for y := 10; y < 70; y++ {
				for dx := range 56 {
					src.SetNRGBA(x+dx, y, color.NRGBA{22, 33, 44, 255})
				}
			}
		}
		src.SetNRGBA(41, 73, color.NRGBA{22, 33, 44, 150})
		a := softenFoot(src, image.Rect(0, 0, 80, 90), profile)
		b := softenFoot(src, image.Rect(80, 0, 170, 90), profile)
		if a.Dx() != b.Dx() || a.Min.X >= 12 || a.Max.X > 80 || b.Min.X < 80 {
			t.Fatalf("unexpected painted extents %v %v", a, b)
		}
		crest := src.NRGBAAt(40, 10).A
		if crest == 0 || (crest < 255) != (profile == hillFade) || src.NRGBAAt(40, 28).A != 255 {
			t.Fatalf("unexpected crest or core fade with %+v", profile)
		}
		foot := src.NRGBAAt(40, 67).A
		if foot == 0 || foot >= src.NRGBAAt(40, 62).A || src.NRGBAAt(40, 69).A >= foot ||
			src.NRGBAAt(12, 50).A >= 255 || src.NRGBAAt(41, 67).A != foot {
			t.Fatal("expected continuous fading across the flank and foot")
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

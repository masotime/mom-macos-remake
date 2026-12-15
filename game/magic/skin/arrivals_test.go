package skin

import (
	"image"
	"testing"
)

func TestArrivalSeparation(t *testing.T) {
	seen := map[int]bool{62: true}
	for i, k := range []int{34, 56} {
		seen[k] = true
		portrait := PortraitFor("units2.lbx", k)
		summon := Arrival(k)
		if portrait != spirits()[i] || summon == nil || summon.Bounds().Dx() < 500 || summon.Bounds().Min.X/summon.Bounds().Dx() != i {
			t.Errorf("spirit %d has the wrong portrait or arrival", k)
		}
	}
	basilisk := painting("basilisk")
	if basilisk.Bounds().Dx() < 720 {
		t.Fatal("undersized basilisk")
	}
	for y := range basilisk.Bounds().Dy() {
		for x := range basilisk.Bounds().Dx() {
			if !image.Pt(x, y).In(basilisk.Bounds().Inset(2)) {
				_, _, _, a := basilisk.At(x, y).RGBA()
				if a > 64*257 {
					t.Fatal("clipped basilisk")
				}
			}
		}
	}
	for _, page := range arrivals {
		art := painting(page.name)
		if art.Bounds().Size() != image.Pt(1536, 1024) {
			t.Fatalf("unexpected size %s %v", page.name, art.Bounds())
		}
		for n, k := range page.slots {
			if k == 0 {
				continue
			}
			if seen[k] {
				t.Errorf("duplicate visitor %d", k)
			}
			seen[k] = true
			box := page.rect(n)
			opaque, border := 0, 0
			for y := box.Min.Y; y < box.Max.Y; y++ {
				for x := box.Min.X; x < box.Max.X; x++ {
					_, _, _, a := art.At(x, y).RGBA()
					if a < 64*257 {
						continue
					}
					opaque++
					if !image.Pt(x, y).In(box.Inset(1)) {
						border++
					}
				}
			}
			if opaque < 8000 || opaque > 220000 || border > 0 {
				t.Errorf("%s cell %d contains %d visible pixels, %d on boundary", page.name, n, opaque, border)
			}
		}
	}
	for i := 34; i <= 77; i++ {
		if !seen[i] {
			t.Errorf("missing arrival %d", i)
		}
	}
	for _, id := range []int{UnknownHero, UnknownHeroine, UnknownChampion, UnknownArtifact} {
		if !seen[id] {
			t.Errorf("missing private announcement %d", id)
		}
	}
}

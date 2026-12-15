package unitview

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestFoundersHaveRoomToMove(t *testing.T) {
	art := founderAtlas()
	if art.Bounds() != image.Rect(0, 0, founderCell*founderPoses, founderCell*len(founders)) {
		t.Fatal(art.Bounds())
	}
	for _, race := range append(data.ArcanianRaces(), data.MyrranRaces()...) {
		row := slices.Index(founders, race)
		if row < 0 {
			t.Fatalf("no founder for %v", race)
		}
		for i := range founderPoses {
			count := 0
			for x := range founderCell {
				for y := range founderCell {
					_, _, _, alpha := art.At(i*founderCell+x, row*founderCell+y).RGBA()
					if alpha <= 0x1400 {
						continue
					}
					if min(x, y, founderCell-1-x, founderCell-1-y) < 2 {
						t.Fatalf("clipped %v frame %d", race, i)
					}
					count++
				}
			}
			if count < 400 {
				t.Fatalf("missing %v frame %d", race, i)
			}
		}
	}
}

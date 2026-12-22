package cityview

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestGarrisonLabel(t *testing.T) {
	guard := units.MakeOverworldUnit(units.HighElfSwordsmen, 0, 0, data.PlaneArcanus)
	for status, want := range map[units.BusyStatus]string{
		units.BusyStatusNone:   "High Elf Swordsmen",
		units.BusyStatusPatrol: "High Elf Swordsmen  ·  On patrol",
		units.BusyStatusStasis: "High Elf Swordsmen  ·  Stasis",
	} {
		guard.SetBusy(status)
		if got := GarrisonLabel(guard); got != want || guard.GetBusy() != status {
			t.Errorf("hovering %v guard gave %q, want %q", status, got, want)
		}
	}
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.SetName("Stonehand")
	if got := GarrisonLabel(h); got != "Stonehand" {
		t.Fatal("lost hero name", got)
	}
}

func TestPlotCaptionBox(t *testing.T) {
	for _, origin := range []image.Point{image.Pt(4, 101), image.Pt(56, 43)} {
		area := image.Rect(0, 0, 206, 96).Add(origin)
		for _, foot := range []image.Point{area.Min, area.Max, area.Min.Add(image.Pt(102, 54)), area.Min.Add(image.Pt(98, 90))} {
			for _, w := range []int{18, 74, 143, 240} {
				box := plotCaptionBox(area, foot, w)
				if !box.In(area.Inset(1)) || box.Dy() != 12 || box.Dx() != min(w+8, 204) {
					t.Errorf("caption at %v with width %d gave %v in %v", foot, w, box, area)
				}
			}
		}
	}
}

// The lower centre of each ruin must stay selectable after a sale,
// including variants with a gap in the upper structure.
func TestRubbleCaptionHit(t *testing.T) {
	oldHD, oldScale := scale.HD, scale.ScaleAmount
	defer func() { scale.HD = oldHD; scale.UpdateScale(oldScale) }()
	scale.HD = true
	scale.UpdateScale(7)
	for i := 105; i < 109; i++ {
		sprite := replacement(i)
		if sprite == nil || !sprite.contains(image.Pt(9, -5).Mul(7), image.Point{}) {
			t.Errorf("rubble %d lacks a lower-centre hit", i)
		}
	}
}

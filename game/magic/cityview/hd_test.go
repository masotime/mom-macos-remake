package cityview

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func TestBuildingHitMasks(t *testing.T) {
	oldHD, oldScale := scale.HD, scale.ScaleAmount
	defer func() { scale.HD = oldHD; scale.UpdateScale(oldScale) }()
	scale.HD = true
	scale.UpdateScale(7)
	anchor := image.Pt(105, 455)
	for _, b := range []building.Building{building.BuildingBarracks, building.BuildingSmithy, building.BuildingLibrary} {
		sprite := replacement(GetBuildingIndex(b))
		if sprite == nil {
			t.Fatalf("No painting for %v", b)
		}
		if sprite.Forge != (b == building.BuildingSmithy) {
			t.Errorf("Wrong animation on %v", b)
		}
		size := sprite.Size.Mul(7)
		topLeft := anchor.Sub(image.Pt(0, size.Y))
		if !sprite.contains(topLeft.Add(size.Div(2)), anchor) {
			t.Errorf("Building center missed on %v", b)
		}
		for _, p := range []image.Point{topLeft, anchor, topLeft.Add(image.Pt(-1, size.Y/2)), topLeft.Add(image.Pt(size.X, size.Y/2))} {
			if sprite.contains(p, anchor) {
				t.Errorf("Transparent or exterior point %v picked %v", p, b)
			}
		}
	}
	slots := []BuildingSlot{
		{Building: building.BuildingSmithy, Point: image.Pt(20, 30)},
		{Building: BuildingTree1, Point: image.Pt(29, 33)},
		{Building: BuildingTree2, Point: image.Pt(30, 28)},
	}
	got := clearDoorways(slots)
	if len(got) != 2 || got[0].Building != building.BuildingSmithy || got[1].Building != BuildingTree2 {
		t.Errorf("Forecourt occlusion, got %v", got)
	}
	scale.HD = false
	if replacement(building.BuildingSmithy.Index()) != nil {
		t.Error("painting leaking into classic mode")
	}
}

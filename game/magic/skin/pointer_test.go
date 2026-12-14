package skin

import (
	"image"
	"testing"
)

func TestPointerEdges(t *testing.T) {
	field := image.Rect(0, 0, 2240, 1162)
	for _, p := range []image.Point{{0, 0}, {2239, 1161}, {120, 40}, {2239, 12}, {73, 1161}, {-1, 1}, {12, 1162}, {2240, 0}} {
		q, ok := pointerCenter(p, field, 34, 21)
		box := image.Rectangle{Min: q, Max: q}.Inset(-34)
		if ok != p.In(field) || ok && (!box.In(field) || p.In(box)) {
			t.Errorf("pointer %v gives badge %v, shown %v", p, box, ok)
		}
	}
}

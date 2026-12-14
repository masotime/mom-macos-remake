package cityview

import (
	"image"
	"testing"
)

func TestSpellWindow(t *testing.T) {
	for _, area := range []image.Rectangle{
		image.Rect(140, 51, 209, 92), image.Rect(141, 52, 213, 90), image.Rect(111, 55, 176, 95),
	} {
		for count := 0; count <= 40; count++ {
			w := spellWindow{area: area, count: count}
			w.move(-999)
			if w.first != 0 {
				t.Fatal(w)
			}
			seen := make(map[int]bool)
			for {
				var targets []image.Rectangle
				if count > cityMagicRows {
					targets = append(targets, w.arrow(-1), w.arrow(1))
				}
				for i := -1; i <= cityMagicRows; i++ {
					r := w.row(i)
					if i < 0 || i >= min(count, cityMagicRows) {
						if !r.Empty() {
							t.Fatalf("%v out-of-range row %d: %v", w, i, r)
						}
						continue
					}
					seen[w.first+i] = true
					targets = append(targets, r)
				}
				for i, r := range targets {
					if r.Empty() || !r.In(area) {
						t.Fatalf("%v target outside panel %v", w, r)
					}
					for _, old := range targets[:i] {
						if r.Overlaps(old) {
							t.Fatalf("%v overlapping targets %v %v", w, old, r)
						}
					}
				}
				last := w.first
				w.move(cityMagicRows)
				if w.first == last {
					break
				}
				if w.first >= count {
					t.Fatalf("scrolled past last entry %v", w)
				}
			}
			if len(seen) != count || w.first != max(0, count-cityMagicRows) {
				t.Fatalf("%v reached rows %v", w, seen)
			}
			w.move(999)
			w.move(-1)
			if w.first != max(0, count-cityMagicRows-1) {
				t.Fatal(w)
			}
			w.move(-999)
			if w.first != 0 {
				t.Fatal(w)
			}
		}
	}
}

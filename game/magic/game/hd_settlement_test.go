package game

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCompactTitleSize(t *testing.T) {
	for _, name := range []string{"Karsol", "Rivendale", "Ashenwood", "Bjørn Northeastern Anchorage"} {
		lines, width, n := settlementTitle(name, 1.0/3)
		if len(lines) != 1 || !utf8.ValidString(lines[0]) || n < 18 || width > 100 {
			t.Fatalf("42-column label %q at %d pt with width %d", lines, n, width)
		}
		if len(name) < 10 && lines[0] != name {
			t.Fatalf("short name %s clipped to %q", name, lines)
		}
	}
}

func TestMapTitleSize(t *testing.T) {
	for _, zoom := range []float64{.5, .6, .8, 1} {
		for _, name := range []string{"Alderkeep", "Northwind Crossing", "Bjørn", "Númenorianthalasdorothirion"} {
			lines, w, n := settlementTitle(name, zoom)
			if len(lines) > 2 || n < 20 || w > int(2*150*zoom) {
				t.Errorf("bad size for %s at %g", name, zoom)
			}
			if name == "Northwind Crossing" && strings.Join(lines, " ") != name {
				t.Error("expected full two word name")
			}
			for _, line := range lines {
				width, _ := text.Measure(line, labelFace(n, false), 0)
				if !utf8.ValidString(line) || line == "" || width > float64(w-14)*1.3 {
					t.Errorf("shrunk word %q at %g width %g / %d", line, zoom, width, w-14)
				}
			}
		}
	}
}

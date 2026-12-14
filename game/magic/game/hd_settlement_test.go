package game

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"strings"
	"testing"
	"unicode/utf8"
)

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

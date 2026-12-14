package gamemenu

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNameMeasure(t *testing.T) {
	for _, s := range []string{"", "Égide", strings.Repeat("Été", 36), strings.Repeat("WWW", 20)} {
		for _, mark := range []string{"", "…"} {
			got := fitSlotName(s, mark)
			w, _ := text.Measure(got, slotFace(minNameSize), 0)
			if !utf8.ValidString(got) || w > scale.Scale(float64(nameRight-nameLeft-1)) || len(s) > 50 && (got == mark || !strings.HasSuffix(got, mark)) || len(s) < 12 && got != s {
				t.Errorf("invalid display %q at %f for %q", got, w, s)
			}
		}
	}
}

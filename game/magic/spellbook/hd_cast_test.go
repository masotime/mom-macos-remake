package spellbook

import (
	"image"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// The training wizard opens the book with no spells and no mana. Reusing
// a previous page must not leave any live selection targets behind.
func TestHDEmptyCastBook(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA for the casting book")
	}
	cache := lbx.CacheFromPath(path)
	if cache == nil {
		t.Fatal("invalid MOM_DATA")
	}
	original := scale.HD
	scale.HD = true
	t.Cleanup(func() { scale.HD = original })
	for _, overland := range []bool{false, true} {
		hud := &ui.UI{}
		hud.SetElementsFromArray([]*ui.UIElement{{Layer: 0}})
		page, calls := 4, 0
		book := MakeSpellBookCastUI(hud, cache, Spells{}, nil, 0, Spell{}, 0, overland, testCaster{}, &page, func(s Spell, picked bool) {
			calls++
			if picked || s.Valid() {
				t.Fatal("closing an empty book picked a spell")
			}
		})
		hud.AddElements(book)
		hud.StandardUpdate()
		var closeButton *ui.UIElement
		for _, button := range hud.GetHighestLayer() {
			if button.LeftClick == nil {
				continue
			}
			if image.Pt(175, 180).In(button.Rect) {
				closeButton = button
			}
			if button.Rect == castBox(0, 0) || button.Rect == castBox(1, 0) {
				t.Fatal("empty book contains a selectable spell")
			}
		}
		if page != 0 || closeButton == nil {
			t.Fatalf("empty book page %d, close present %v", page, closeButton != nil)
		}
		closeButton.LeftClick(closeButton)
		for range 60 {
			hud.StandardUpdate()
		}
		if calls != 1 || len(hud.Groups) != 0 || hud.GetHighestLayerValue() != 0 {
			t.Fatalf("overland=%v, close callbacks=%d, groups=%d", overland, calls, len(hud.Groups))
		}
	}
}

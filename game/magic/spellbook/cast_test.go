package spellbook

import (
	"fmt"
	"image"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

type testCaster struct{ SpellCaster }

func (testCaster) ComputeEffectiveSpellCost(s Spell, _ bool) int { return s.CastCost }
func (testCaster) ComputeTurnsToCast(int) int                    { return 1 }

func TestCastBookMissingData(t *testing.T) {
	hud := &ui.UI{}
	cache := lbx.MakeCacheFromLbxFiles(nil)
	book := MakeSpellBookCastUI(hud, cache, Spells{}, nil, 0, Spell{}, 0, true, testCaster{}, new(int), nil)
	if len(book) != 0 || len(hud.Groups) != 0 || len(hud.Delays) != 0 {
		t.Fatal("missing data left a partial spellbook in the HUD")
	}
}

// Exercise the actual book callbacks and delay queues without running a game
// or writing a save. MOM_DATA points at a local copy of the original LBX files.
func TestCastBookClose(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to the game data directory to test the casting book")
	}
	cache := lbx.CacheFromPath(path)
	if cache == nil {
		t.Fatal("MOM_DATA does not contain game data")
	}
	var spells Spells
	for i := range 13 {
		spells.AddSpell(Spell{Name: fmt.Sprint("Spell ", i), Section: SectionSpecial, Magic: data.NatureMagic, CastCost: i + 1})
	}
	for _, tc := range []struct {
		name string
		page int
		turn image.Point
		cast bool
	}{
		{"cancel", 0, image.Point{}, false},
		{"cancel during right turn", 0, image.Pt(268, 14), false},
		{"cancel during left turn", 2, image.Pt(23, 14), false},
		{"cast", 0, image.Point{}, true},
		{"cast after right turn", 0, image.Pt(268, 14), true},
		{"cast after left turn", 2, image.Pt(23, 14), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hud := &ui.UI{}
			hud.SetElementsFromArray([]*ui.UIElement{{Layer: 0}})
			base := ui.MakeGroup()
			hud.AddGroup(base)
			page, wantPage, calls := tc.page, tc.page, 0
			checkClosed := func() {
				if len(hud.Groups) != 1 || hud.Groups[0] != base || hud.GetHighestLayerValue() != 0 {
					t.Fatalf("closed book left %d groups and active layer %d", len(hud.Groups), hud.GetHighestLayerValue())
				}
			}
			book := MakeSpellBookCastUI(hud, cache, spells, nil, 100, Spell{}, 0, true, testCaster{}, &page, func(s Spell, picked bool) {
				checkClosed()
				calls++
				if picked != tc.cast || s.Valid() != tc.cast {
					t.Fatalf("unexpected spell %q, picked %t", s.Name, picked)
				}
				if picked && s != spells.Spells[wantPage*6] {
					t.Fatalf("picked %q from the wrong spread", s.Name)
				}
			})
			hud.AddElements(book)
			hud.StandardUpdate()
			click := func(p image.Point) {
				for _, button := range hud.GetHighestLayer() {
					if button.Rect.Min == p && button.LeftClick != nil {
						button.LeftClick(button)
						return
					}
				}
				t.Fatalf("no control at %v", p)
			}
			if tc.turn != (image.Point{}) {
				click(tc.turn)
				if tc.cast {
					wantPage = 2 - tc.page
					for range 60 {
						hud.StandardUpdate()
					}
				}
			}
			if tc.cast {
				click(image.Pt(24, 30))
			} else {
				click(image.Pt(170, 170))
			}
			// A second click during the fade must not deliver a second result.
			click(image.Pt(170, 170))
			for range 60 {
				hud.StandardUpdate()
			}
			checkClosed()
			if calls != 1 || page != wantPage {
				t.Fatalf("callbacks=%d, page=%d", calls, page)
			}
		})
	}
}

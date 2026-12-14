package unitview

import (
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestAbilityCoverage(t *testing.T) {
	var topics *help.Help
	if root := os.Getenv("MOM_DATA"); root != "" {
		book, err := lbx.MakeLbxCache(os.DirFS(root)).GetLbxFile("HELP.LBX")
		if err != nil {
			t.Fatal(err)
		}
		entries, err := help.ReadHelp(book, 2)
		if err != nil {
			t.Fatal(err)
		}
		topics = &entries
	}
	for _, typ := range data.AllAbilities() {
		for _, power := range []float32{0, 2, 30} {
			ability := data.MakeAbilityValue(typ, power)
			icon := skin.Symbol(ability.Name())
			if icon == nil || icon == skin.Badge(skin.Staff) {
				t.Errorf("generic icon for %q", ability.Name())
			}
			if topics != nil {
				if items := AbilityHelp(topics, ability); len(items) == 0 || items[0].Text == "" {
					t.Errorf("missing help topic for %q", ability.Name())
				}
			}
		}
	}
}

func TestShipMovement(t *testing.T) {
	sail, ship := Movement(false, true, true)
	swim, wave := Movement(false, false, true)
	fly, wings := Movement(true, true, true)
	if sail != "Sail" || swim != "Swim" || fly != "Flight" || ship == wave || ship == wings || wave == wings {
		t.Fatal("ships, swimmers and flying units need separate cues")
	}
}

func TestTransportCaption(t *testing.T) {
	for capacity, name := range map[int]string{0: "Transport", 2: "Transport 2", 3: "Transport 3", 5: "Transport 5", 8: "Transport 8"} {
		a := data.MakeAbilityValue(data.AbilityTransport, float32(capacity))
		if a.Name() != name || skin.Symbol(a.Name()) != skin.Symbol("Transport") || AbilityHelp(nil, a)[0].Headline != name {
			t.Errorf("carrier capacity %d missing from name, icon or help", capacity)
		}
	}
}

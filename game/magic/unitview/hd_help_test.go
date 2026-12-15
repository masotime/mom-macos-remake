package unitview

import (
	"os"
	"strings"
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

func TestCardRules(t *testing.T) {
	for id, terms := range map[data.AbilityType][]string{
		data.AbilityMissileImmunity: {"50 defense dice", "sling", "Boulders", "magical shots"},
		data.AbilityMagicImmunity:   {"50 defense dice", "Poison"},
		data.AbilityWeaponImmunity:  {"at least 10"},
		data.AbilityFireImmunity:    {"50 defense dice", "Immolation"},
		data.AbilityColdImmunity:    {"50 defense dice"},
		data.AbilityWallCrusher:     {"50%", "25%"},
		data.AbilityHealer:          {"fifth", "maximum HP"},
		data.AbilityLongRange:       {"10 percentage points"},
		data.AbilityDeathGaze:       {"Subtract 3", "each enemy figure"},
		data.AbilityLifeSteal:       {"Subtract 3", "heals"},
	} {
		a := data.MakeAbilityValue(id, -3)
		rows := AbilityHelp(&help.Help{}, a)
		if len(rows) != 1 || rows[0].Headline != a.Name() {
			t.Fatalf("missing rule for %v", a)
		}
		for _, term := range terms {
			if !strings.Contains(rows[0].Text, term) {
				t.Errorf("%v missing %q", a, term)
			}
		}
	}
	wind := data.UnitEnchantmentGuardianWind
	old := help.HelpEntry{Headline: wind.Name(), Lbx: wind.LbxFile(), LbxIndex: wind.LbxIndex(), Text: "old"}
	book := help.Help{Entries: []help.HelpEntry{old}}
	rows := effectHelp(&book, wind)
	if len(rows) != 1 || rows[0].Text != abilityRule(data.MakeAbility(data.AbilityMissileImmunity)) || rows[0].Lbx != old.Lbx || book.Entries[0] != old {
		t.Fatal("Guardian Wind must share the rule while retaining its own art and leaving the book untouched")
	}
}

func TestGuardianAura(t *testing.T) {
	aura := data.MakeAbilityValue(data.AbilityResistanceToAll, 1)
	if !strings.Contains(AbilityLabel(aura), "+1") || !strings.Contains(abilityRule(aura), "+1 resistance") {
		t.Fatal("missing aura strength")
	}
}

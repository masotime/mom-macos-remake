package skin_test

import (
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestPowerIcons(t *testing.T) {
	for label, plain := range map[string]string{
		"-3 Spell Save": "Spell Save", "+1 To Hit": "To Hit", "+2 Defense": "Defense",
		"4 Charges of Confusion": "Confusion", "Water Walking, as water walking spell": "Water Walking",
		"Super Leadership +2": "Super Leadership",
	} {
		if skin.Symbol(label) != skin.Symbol(plain) || skin.Symbol(plain) == skin.Badge(skin.Staff) {
			t.Errorf("failed to resolve %q", label)
		}
	}
	if path := os.Getenv("MOM_DATA"); path != "" {
		items, err := artifact.ReadArtifacts(lbx.MakeLbxCache(os.DirFS(path)))
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range items {
			for _, p := range item.Powers {
				if pic := skin.Symbol(p.Name); pic == nil || pic == skin.Badge(skin.Staff) {
					t.Errorf("missing illustration for %q in %s", p.Name, item.Name)
				}
			}
		}
	}
}

func TestEnhancedPowers(t *testing.T) {
	for _, s := range []string{"Agility", "Arcane Power", "Armsmaster", "Blademaster", "Constitution", "Leadership", "Legendary", "Might", "Prayermaster", "Sage"} {
		pic := skin.Symbol("Super " + s)
		if pic == nil || pic == skin.Badge(skin.Staff) || pic == skin.Symbol(s) || pic != skin.Symbol("SUPER "+s+" +3") {
			t.Errorf("Enhanced %s must keep its own icon regardless of bonus", s)
		}
	}
	if skin.Symbol("Super Hero") == skin.Symbol("Hero") {
		t.Fatal("lost distinct hero rank")
	}
}

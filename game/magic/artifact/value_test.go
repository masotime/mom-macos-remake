package artifact

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"slices"
	"testing"
)

type crafter []data.Retort

func (c crafter) RetortEnabled(r data.Retort) bool { return slices.Contains(c, r) }
func (c crafter) MagicLevel(data.MagicType) int    { return 0 }

func TestEnchantAndSalvage(t *testing.T) {
	attr := Power{Type: PowerTypeAttack, Amount: 2}
	ability := Power{Type: PowerTypeAbility1, Name: "Light"}
	gem := Artifact{Type: ArtifactTypeMisc, Powers: []Power{attr, ability}}
	gem.Cost = calculateCost(&gem, map[Power]int{attr: 100, ability: 150})
	if gem.Cost != 400 {
		t.Fatalf("attribute doubles, ability stays at face value, got %d", gem.Cost)
	}
	for _, name := range []string{"Create Artifact", "Enchant Item"} {
		spell := spellbook.Spell{Name: name, Magic: data.ArcaneMagic, OverrideCost: gem.Cost}
		for _, test := range []struct {
			traits []data.Retort
			price  int
		}{
			{nil, 400}, {[]data.Retort{data.RetortArtificer}, 200}, {[]data.Retort{data.RetortRunemaster}, 300}, {[]data.Retort{data.RetortArtificer, data.RetortRunemaster}, 100},
		} {
			w := crafter(test.traits)
			if got := spellbook.ComputeSpellCost(w, spell, true, false); got != test.price || gem.SalvageMana() != 200 {
				t.Fatalf("%s %v cost %d salvage %d", name, test.traits, got, gem.SalvageMana())
			}
		}
	}
}

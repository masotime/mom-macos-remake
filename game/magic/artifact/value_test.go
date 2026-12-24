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

func TestCraftingChoices(t *testing.T) {
	attr := Power{Type: PowerTypeAttack, Amount: 3}
	minor := Power{Type: PowerTypeAbility3, Amount: 2}
	major := Power{Type: PowerTypeAbility2, Amount: 4}
	costs := map[Power]int{attr: 200, minor: 200, major: 201}
	entries := []Power{major, minor, attr}
	wall := spellbook.Spell{Name: "Wall", Eligibility: spellbook.EligibilityBothFriendlyCity}
	spell := spellbook.Spell{Name: "Bolt", CastCost: 5, OverrideCost: 20}
	spells := spellbook.Spells{Spells: []spellbook.Spell{wall, spell, {Name: "Town", Eligibility: spellbook.EligibilityOverlandOnly}}}
	list, available := forgeChoices(entries, costs, CreationEnchantItem, spells)
	if !slices.Equal(list, []Power{minor, attr}) || len(available.Spells) != 0 {
		t.Fatal("minor enchantment allowed a major power or charges")
	}
	list, available = forgeChoices(entries, costs, CreationCreateArtifact, spells)
	if !slices.Equal(list, []Power{major, minor, attr}) || !slices.Equal(available.Spells, []spellbook.Spell{wall, spell}) {
		t.Fatal("missing choices")
	}
	staff := Artifact{Type: ArtifactTypeStaff, Powers: []Power{{Type: PowerTypeSpellCharges, Amount: 3, Spell: spell}}}
	if cost := calculateCost(&staff, costs); cost != 600 {
		t.Fatalf("charge cost with stale spell price %d", cost)
	}
	if !staff.canAddPower(maxCraftedPowers) {
		t.Fatal("each use occupied a power slot")
	}
	staff.Powers = append(staff.Powers, list...)
	if staff.canAddPower(maxCraftedPowers) {
		t.Fatal("four powers including charges should fill the item")
	}
	staff.RemovePower(attr)
	if !staff.canAddPower(maxCraftedPowers) {
		t.Fatal("missing slot after removal")
	}
}

func TestRandomItemPowerRolls(t *testing.T) {
	var table [33]Power
	table[1] = Power{Index: 1, Type: PowerTypeAttack, Amount: 2}
	table[2] = Power{Index: 2, Type: PowerTypeAttack, Amount: 3}
	table[9] = Power{Index: 9, Type: PowerTypeDefense, Amount: 4}
	cost := map[Power]int{table[1]: 100, table[2]: 200, table[9]: 400}
	for _, tc := range []struct {
		defenseAt, budget, draws, powers int
	}{
		{4, 199, 2, 1},  // base plus first power exceeds target
		{4, 200, 4, 2},  // exact price permits another draw
		{51, 900, 51, 2},
		{52, 900, 51, 1},
	} {
		item := Artifact{Type: ArtifactTypeSword}
		draws := 0
		item.rollBasicPowers(table, cost, tc.budget, 2, func(n int) int {
			draws++
			if n != 33 || draws > tc.draws {
				t.Fatalf("unexpected roll %d of d%d", draws, n)
			}
			switch draws {
			case 1:
				return 32 // incompatible
			case 2:
				return 1
			case tc.defenseAt:
				return 9
			}
			return 2 // same group
		})
		if draws != tc.draws || len(item.Powers) != tc.powers || item.Powers[0] != table[1] {
			t.Errorf("%+v got %v in %d draws", tc, item.Powers, draws)
		}
	}
}

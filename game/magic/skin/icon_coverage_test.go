package skin_test

import (
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestDistinctSpells(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to the game archives")
	}
	spells, err := spellbook.ReadSpellsFromCache(lbx.MakeLbxCache(os.DirFS(path)))
	if err != nil {
		t.Fatal(err)
	}
	used := map[*ebiten.Image]string{}
	for _, spell := range spells.Spells {
		if !spell.Valid() {
			continue
		}
		pic := skin.Charm(spell.Name, nil)
		if pic == nil || pic == skin.Badge(skin.Staff) || pic != skin.Symbol(spell.Name) {
			t.Errorf("spell %d %q missing or inconsistent artwork", spell.Index, spell.Name)
			continue
		}
		if prev, ok := used[pic]; ok {
			t.Errorf("%q shares artwork with %q", spell.Name, prev)
		}
		used[pic] = spell.Name
	}
	if len(used) < 214 {
		t.Errorf("only %d distinct spell pictures", len(used))
	}
}

func TestSpellAliases(t *testing.T) {
	for key, target := range map[string]string{
		"Lionheart": "Lion Heart", "Invisiblity": "Invisibility", "Pathfinding": "Path Finding",
		"Wraithform": "Wraith Form", "Nature's Awareness": "Nature Awareness", "Armagedon": "Armageddon",
		"Water Walking, as water walking spell": "Water Walking", "2 Charges of Spell Blast": "Spell Blast",
	} {
		if skin.Symbol(target) != skin.Symbol(key) || skin.Symbol(target) == skin.Badge(skin.Staff) {
			t.Errorf("different or missing icons for %q and %q", key, target)
		}
	}
	if skin.Charm("mod-specific spell", skin.Emblem(2)) != skin.Emblem(2) {
		t.Fatal("lost the supplied mod fallback")
	}
}

func TestEnchantmentCoverage(t *testing.T) {
	check := func(name string) {
		if p := skin.Symbol(name); p == nil || p == skin.Badge(skin.Staff) {
			t.Errorf("no image for %q", name)
		}
	}
	for i := data.EnchantmentAwareness; i <= data.DeathWish; i++ {
		if skin.Symbol(i.String()) != skin.Vision(i) {
			t.Errorf("mismatched portal for %s", i)
		}
	}
	for i := data.UnitEnchantmentNone + 1; i <= data.UnitEnchantmentWraithForm; i++ {
		check(i.Name())
	}
	for i := data.CityEnchantmentNone + 1; i <= data.CityEnchantmentWallOfFire; i++ {
		check(i.Name())
	}
	for i := data.CombatEnchantmentNone + 1; i <= data.CombatEnchantmentWrack; i++ {
		check(i.Name())
	}
	for i := data.AbilityNone + 1; i <= data.AbilitySuperSage; i++ {
		check(data.MakeAbilityValue(i, 3).Name())
	}
	for i := data.ItemAbilityNone + 1; i <= data.ItemAbilityInvulnerability; i++ {
		check(i.Name())
	}
}

// Shared effects must retain their visual identity across item and unit
// descriptions. An item granting Stoning Touch is distinct from a gaze.
func TestHDAbilitySymbols(t *testing.T) {
	check := func(family string, names []string) {
		t.Helper()
		seen := make(map[*ebiten.Image]string)
		for _, name := range names {
			icon := skin.Symbol(name)
			if prev, found := seen[icon]; found {
				t.Errorf("shared %s icons for %q and %q", family, prev, name)
			}
			seen[icon] = name
		}
	}
	var skills, items []string
	for i := data.AbilityNone + 1; i <= data.AbilitySuperSage; i++ {
		skills = append(skills, data.MakeAbilityValue(i, 3).Name())
	}
	for i := data.ItemAbilityNone + 1; i <= data.ItemAbilityInvulnerability; i++ {
		items = append(items, i.Name())
	}
	check("unit", skills)
	check("item", items)
	for _, pair := range [][2]string{
		{"Stoning", "Stoning Touch 3"}, {"Cloak of Fear", "Cause Fear"},
	} {
		if skin.Symbol(pair[0]) != skin.Symbol(pair[1]) {
			t.Errorf("inconsistent effect %v", pair)
		}
	}
}

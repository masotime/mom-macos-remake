package units

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"testing"
)

func TestOverlandRestrictions(t *testing.T) {
	makeUnit := func(raw Unit) *OverworldUnit { return MakeOverworldUnit(raw, 0, 0, data.PlaneMyrror) }
	check := func(u StackUnit, expected bool, names ...string) {
		t.Helper()
		for _, name := range names {
			if AcceptsOverlandSpell(u, spellbook.Spell{Name: name}) != expected {
				t.Errorf("%s on %s expected %v", name, u.GetName(), expected)
			}
		}
	}
	u := makeUnit(HighMenSwordsmen)
	check(u, true, "Heroism", "Giant Strength", "Chaos Channels", "Black Channels")
	check(makeUnit(WarBear), false, "Holy Armor", "Heroism", "Black Channels", "Chaos Channels", "Lycanthropy")
	check(makeUnit(WarBear), true, "Giant Strength")
	u.AddEnchantment(data.UnitEnchantmentStoneSkin)
	base := u.GetDefense()
	u.AddEnchantment(data.UnitEnchantmentIronSkin)
	if u.GetDefense()-base != 4 {
		t.Fatal("stone and iron do not stack")
	}
	u.AddEnchantment(data.UnitEnchantmentElementalArmor)
	u.AddEnchantment(data.UnitEnchantmentWraithForm)
	check(u, false, "Iron Skin", "Stone Skin", "Resist Elements", "Resist Magic")
	u.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	check(u, false, "Chaos Channels", "Lycanthropy")
	check(u, true, "Holy Armor", "Black Channels")
	u.SetUndead()
	check(u, false, "Holy Armor", "Heroism")
	check(u, true, "Black Channels")
	u.AddEnchantment(data.UnitEnchantmentBlackChannels)
	check(u, false, "Black Channels")
}

func TestChaosMutation(t *testing.T) {
	wings := data.UnitEnchantmentChaosChannelsDemonWings
	breath := data.UnitEnchantmentChaosChannelsFireBreath
	skin := data.UnitEnchantmentChaosChannelsDemonSkin
	for _, tc := range []struct {
		raw   Unit
		faces []int
		want  data.UnitEnchantment
	}{
		{BarbarianSpearmen, []int{0}, wings},
		{BarbarianSpearmen, []int{1}, breath},
		{BarbarianSpearmen, []int{2}, skin},
		{HighMenBowmen, []int{1, 0}, wings},
		{DraconianBowmen, []int{0, 1, 2}, skin},
		{DraconianSpearmen, []int{1, 0, 2}, skin},
		{Trireme, []int{0, 1}, breath},
	} {
		u := MakeOverworldUnit(tc.raw, 0, 0, data.PlaneArcanus)
		i := 0
		got := ChaosMutation(u, func(n int) int {
			if n != 3 || i == len(tc.faces) {
				t.Fatalf("%s unexpected d%d at draw %d", tc.raw.Name, n, i+1)
			}
			i++
			return tc.faces[i-1]
		})
		if got != tc.want || i != len(tc.faces) {
			t.Errorf("%s rolled %v, got %v in %d draws, want %v", tc.raw.Name, tc.faces, got, i, tc.want)
		}
	}
	u := MakeOverworldUnit(BarbarianSpearmen, 0, 0, data.PlaneArcanus)
	u.AddEnchantment(data.UnitEnchantmentChaosChannelsFireBreath)
	if u.GetAbilityValue(data.AbilityThrown) != 0 || u.HasAbility(data.AbilityThrown) || u.GetAbilityValue(data.AbilityFireBreath) != 2 {
		t.Fatal("breath replaces thrown")
	}
}

func TestWingAndFlightMinimum(t *testing.T) {
	u := MakeOverworldUnit(HighMenSwordsmen, 0, 0, data.PlaneArcanus)
	for i, e := range []data.UnitEnchantment{data.UnitEnchantmentChaosChannelsDemonWings, data.UnitEnchantmentEndurance, data.UnitEnchantmentFlight} {
		u.AddEnchantment(e)
		if got := u.GetMovementSpeed(true).ToInt(); got != i+2 {
			t.Fatal(e, got)
		}
	}
}

func TestUndeadAndBlackChannelsImmunities(t *testing.T) {
	unit := MakeOverworldUnit(HighMenSpearmen, 0, 0, data.PlaneArcanus)
	unit.SetUndead()
	check := func(channelled bool) {
		t.Helper()
		if !unit.HasAbility(data.AbilityDeathImmunity) {
			t.Error("undead lost Death immunity")
		}
		for _, a := range []data.AbilityType{data.AbilityIllusionsImmunity, data.AbilityColdImmunity, data.AbilityPoisonImmunity} {
			if unit.HasAbility(a) != channelled {
				t.Errorf("ability %v with Black Channels %v", a, channelled)
			}
		}
	}
	check(false)
	unit.AddEnchantment(data.UnitEnchantmentBlackChannels)
	check(true)
	unit.RemoveEnchantment(data.UnitEnchantmentBlackChannels)
	check(false)
}

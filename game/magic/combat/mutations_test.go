package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestCombatMutations(t *testing.T) {
	m, u, _ := dispelFixture()
	u.Unit = units.MakeOverworldUnit(units.BarbarianSpearmen, 0, 0, data.PlaneArcanus)
	base := u.GetDefense()
	u.Unit.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	if got := u.GetDefense() - base; got != 2 {
		t.Error("combat armor", got)
	}
	if got := u.Unit.GetDefense() - base; got != 2 {
		t.Error("map armor", got)
	}
	u.Unit.SetWeaponBonus(data.WeaponMythril)
	m.refreshBattleStats()
	var trace units.StatTrace
	if got := u.StatValue(units.Armor, &trace); got != base+3 || contribution(trace, "Demon Skin") != 2 || contribution(trace, "Mithril") != 1 {
		t.Errorf("defense %d, base %d, contributions %+v", got, base, trace)
	}
	checkCardTotals(t, u)
	u.Unit.RemoveEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	if u.GetDefense() != base+1 || u.Unit.GetDefense() != base+1 {
		t.Fatal("removing the mutation should leave equipment intact")
	}
	u.Unit.AddEnchantment(data.UnitEnchantmentChaosChannelsFireBreath)
	m.Influence = data.ChaosMagic
	if u.GetAbilityValue(data.AbilityFireBreath) != 2 || u.HasAbility(data.AbilityThrown) {
		t.Fatal("fixed breath")
	}
}

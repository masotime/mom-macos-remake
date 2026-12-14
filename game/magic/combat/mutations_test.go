package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestCombatMutations(t *testing.T) {
	m, u, _ := dispelFixture()
	u.Unit = units.MakeOverworldUnit(units.BarbarianSpearmen, 0, 0, data.PlaneArcanus)
	base := u.GetDefense()
	u.Unit.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	if got := u.GetDefense() - base; got != 6 {
		t.Fatal("combat armor", got)
	}
	if got := u.Unit.GetDefense() - base; got != 3 {
		t.Fatal("map armor", got)
	}
	u.Unit.RemoveEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	u.Unit.AddEnchantment(data.UnitEnchantmentChaosChannelsFireBreath)
	m.Influence = data.ChaosMagic
	if u.GetAbilityValue(data.AbilityFireBreath) != 2 || u.HasAbility(data.AbilityThrown) {
		t.Fatal("fixed breath")
	}
}

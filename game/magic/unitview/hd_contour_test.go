package unitview

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestCombatOutline(t *testing.T) {
	for _, tc := range []struct {
		effects []data.UnitEnchantment
		want    data.UnitEnchantment
		harm    bool
	}{
		{nil, data.UnitEnchantmentNone, false},
		{[]data.UnitEnchantment{data.UnitEnchantmentHolyWeapon}, data.UnitEnchantmentHolyWeapon, false},
		{[]data.UnitEnchantment{data.UnitCurseWarpCreatureMelee}, data.UnitEnchantmentNone, true},
		{[]data.UnitEnchantment{data.UnitEnchantmentHeroism, data.UnitEnchantmentHaste, data.UnitCurseConfusion}, data.UnitEnchantmentHaste, true},
		{[]data.UnitEnchantment{data.UnitCurseConfusion, data.UnitEnchantmentHaste, data.UnitEnchantmentHeroism}, data.UnitEnchantmentHaste, true},
	} {
		if e, harm := outlineEffects(tc.effects, false); e != tc.want || harm != tc.harm {
			t.Errorf("outline for %v = %v harm=%v", tc.effects, e, harm)
		}
		if e, harm := outlineEffects(tc.effects, true); e != data.UnitEnchantmentNone || harm {
			t.Error("invisible company outlined")
		}
	}
	for e := range realmPriority {
		if outlineColors[e.Magic()] == [3]float32{} || e.IsCurse() {
			t.Errorf("bad realm for %v", e)
		}
	}
}

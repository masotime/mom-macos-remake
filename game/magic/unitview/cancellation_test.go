package unitview

import (
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestCancelPrompt(t *testing.T) {
	u := units.MakeOverworldUnit(units.HighMenSwordsmen, 0, 0, data.PlaneArcanus)
	u.AddEnchantment(data.UnitEnchantmentWaterWalking)
	u.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonWings)
	closed := false
	c := cardAbilities{u, CardSafety{Risk: func(data.UnitEnchantment) int { return 1 }, Resolve: func() bool { return true }}, func() { closed = true }}
	if !strings.Contains(cancelPrompt(c, data.UnitEnchantmentWaterWalking, "Water Walking"), "One unit will drown") || cancelPrompt(c, data.UnitEnchantmentChaosChannelsDemonWings, "Mutation") != "" || cancelPrompt(c, data.UnitEnchantmentHolyWeapon, "Granted") != "" {
		t.Fatal("incorrect prompts")
	}
	c.RemoveEnchantment(data.UnitEnchantmentWaterWalking)
	if !closed || u.HasEnchantment(data.UnitEnchantmentWaterWalking) {
		t.Fatal("cancel")
	}
}

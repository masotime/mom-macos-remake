package city

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestWardChecksNativeRealmAndMutations(t *testing.T) {
	life, _, _ := economyTown()
	life.AddEnchantment(data.CityEnchantmentLifeWard, data.BannerBlue)
	chaos, _, _ := economyTown()
	chaos.AddEnchantment(data.CityEnchantmentChaosWard, data.BannerBlue)
	death, _, _ := economyTown()
	death.AddEnchantment(data.CityEnchantmentDeathWard, data.BannerBlue)

	torin := units.MakeOverworldUnit(units.HeroTorin, 1, 2, data.PlaneArcanus)
	torin.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonWings)
	if life.CanEnter(torin) || chaos.CanEnter(torin) || !death.CanEnter(torin) || torin.GetRealm() != data.ChaosMagic {
		t.Fatal("Torin with demon wings should be barred by Life and Chaos")
	}

	orc := units.MakeOverworldUnit(units.OrcSwordsmen, 1, 2, data.PlaneArcanus)
	if !life.CanEnter(orc) || !chaos.CanEnter(orc) || !death.CanEnter(orc) {
		t.Fatal("wards excluded an ordinary unit")
	}
	orc.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	orc.SetUndead()
	if !life.CanEnter(orc) || chaos.CanEnter(orc) || death.CanEnter(orc) || orc.GetRealm() != data.DeathMagic {
		t.Fatal("undead orcs with demon skin should be barred by Chaos and Death")
	}
}

package data

import "slices"

// UnitEnchantmentSlots maps DOS enchantment bits to their HD counterparts.
// Permanent and temporary benefits use separate masks with the same layout.
func UnitEnchantmentSlots() [32]UnitEnchantment {
	return [32]UnitEnchantment{
		UnitEnchantmentImmolation,
		UnitEnchantmentGuardianWind,
		UnitEnchantmentBerserk,
		UnitEnchantmentCloakOfFear,
		UnitEnchantmentBlackChannels,
		UnitEnchantmentWraithForm,
		UnitEnchantmentRegeneration,
		UnitEnchantmentPathFinding,
		UnitEnchantmentWaterWalking,
		UnitEnchantmentResistElements,
		UnitEnchantmentElementalArmor,
		UnitEnchantmentStoneSkin,
		UnitEnchantmentIronSkin,
		UnitEnchantmentEndurance,
		UnitEnchantmentSpellLock,
		UnitEnchantmentInvisibility,
		UnitEnchantmentWindWalking,
		UnitEnchantmentFlight,
		UnitEnchantmentResistMagic,
		UnitEnchantmentMagicImmunity,
		UnitEnchantmentFlameBlade,
		UnitEnchantmentEldritchWeapon,
		UnitEnchantmentTrueSight,
		UnitEnchantmentHolyWeapon,
		UnitEnchantmentHeroism,
		UnitEnchantmentBless,
		UnitEnchantmentLionHeart,
		UnitEnchantmentGiantStrength,
		UnitEnchantmentPlanarTravel,
		UnitEnchantmentHolyArmor,
		UnitEnchantmentRighteousness,
		UnitEnchantmentInvulnerability,
	}
}

// SortUnitEnchantments orders a working copy for the dispel rolls.
// Chaos Channels mutations are separate flags and do not consume rolls.
func SortUnitEnchantments(effects []UnitEnchantment) {
	slots := UnitEnchantmentSlots()
	slices.SortStableFunc(effects, func(a, b UnitEnchantment) int {
		return slices.Index(slots[:], a) - slices.Index(slots[:], b)
	})
}

// CityEnchantmentSlots is the DOS town record order. The next byte holds
// the Nightshade count and has no spell or caster.
func CityEnchantmentSlots() [25]CityEnchantment {
	return [25]CityEnchantment{
		CityEnchantmentWallOfFire,
		CityEnchantmentChaosRift,
		CityEnchantmentDarkRituals,
		CityEnchantmentEvilPresence,
		CityEnchantmentCursedLands,
		CityEnchantmentPestilence,
		CityEnchantmentCloudOfShadow,
		CityEnchantmentFamine,
		CityEnchantmentFlyingFortress,
		CityEnchantmentNatureWard,
		CityEnchantmentSorceryWard,
		CityEnchantmentChaosWard,
		CityEnchantmentLifeWard,
		CityEnchantmentDeathWard,
		CityEnchantmentNaturesEye,
		CityEnchantmentEarthGate,
		CityEnchantmentStreamOfLife,
		CityEnchantmentGaiasBlessing,
		CityEnchantmentInspirations,
		CityEnchantmentProsperity,
		CityEnchantmentAstralGate,
		CityEnchantmentHeavenlyLight,
		CityEnchantmentConsecration,
		CityEnchantmentWallOfDarkness,
		CityEnchantmentAltarOfBattle,
	}
}

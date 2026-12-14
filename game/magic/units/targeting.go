package units

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

// More restrictive than simply checking if the exact spell is already active.
// Use the base race for the original overland normal-unit test. Chaos mutation
// changes the battle race but leaves the base unit intact.
func AcceptsOverlandSpell(u StackUnit, s spellbook.Spell) bool {
	if u == nil {
		return false
	}
	e := s.GetUnitEnchantment()
	if e != data.UnitEnchantmentNone && u.HasEnchantment(e) {
		return false
	}
	raw := u.GetRawUnit()
	normal := raw.Race != data.RaceFantastic && !u.IsUndead()
	switch s.Name {
	case "Lycanthropy", "Chaos Channels":
		return normal && (s.Name != "Lycanthropy" || !u.IsHero()) &&
			!u.HasEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin) &&
			!u.HasEnchantment(data.UnitEnchantmentChaosChannelsFireBreath) &&
			!u.HasEnchantment(data.UnitEnchantmentChaosChannelsDemonWings)
	case "Black Channels":
		return normal || u.IsUndead()
	case "Eldritch Weapon", "Flame Blade", "Holy Weapon", "Holy Armor", "Heroism":
		return normal
	case "Stone Skin":
		return !u.HasEnchantment(data.UnitEnchantmentIronSkin)
	case "Resist Elements":
		return !u.HasEnchantment(data.UnitEnchantmentElementalArmor)
	case "Resist Magic":
		return !u.HasEnchantment(data.UnitEnchantmentWraithForm)
	case "Immolation":
		return !raw.HasAbility(data.AbilityImmolation)
	case "Cloak of Fear":
		return !raw.HasAbility(data.AbilityCauseFear)
	case "True Sight":
		return !raw.HasAbility(data.AbilityIllusionsImmunity)
	case "Magic Immunity":
		return !raw.HasAbility(data.AbilityMagicImmunity)
	case "Planar Travel":
		return !raw.HasAbility(data.AbilityPlaneShift)
	case "Invisiblity", "Invisibility":
		return !raw.HasAbility(data.AbilityInvisibility)
	case "Wraith Form":
		return !raw.HasAbility(data.AbilityNonCorporeal)
	case "Wind Walking":
		return !raw.HasAbility(data.AbilityWindWalking)
	case "Regeneration":
		return !raw.HasAbility(data.AbilityRegeneration)
	}
	return s.SpellType != 15 || normal
}

// Choose once a legal target is known. The original re-rolls until it draws
// an eligible mutation. Throwing occupies the same slot as breath.
func ChaosMutation(u StackUnit, roll func(int) int) data.UnitEnchantment {
	raw := u.GetRawUnit()
	choices := []data.UnitEnchantment{data.UnitEnchantmentChaosChannelsDemonSkin}
	if !raw.Flying && !raw.Sailing {
		choices = append(choices, data.UnitEnchantmentChaosChannelsDemonWings)
	}
	if raw.RangedAttackPower == 0 && !raw.HasAbility(data.AbilityFireBreath) && !raw.HasAbility(data.AbilityLightningBreath) && raw.GetAbilityValue(data.AbilityThrown) <= 3 {
		choices = append(choices, data.UnitEnchantmentChaosChannelsFireBreath)
	}
	return choices[roll(len(choices))]
}

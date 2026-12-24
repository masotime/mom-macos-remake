package units

import (
	"slices"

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
	// The 1.31 target check reads the unit's own enchantment bits.
	// Item powers disappear with the item and global grants can lapse.
	spells := u.GetUpkeepEnchantments()
	if e != data.UnitEnchantmentNone && slices.Contains(spells, e) {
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
		return !slices.Contains(spells, data.UnitEnchantmentIronSkin)
	case "Resist Elements":
		return !slices.Contains(spells, data.UnitEnchantmentElementalArmor)
	case "Resist Magic":
		return !slices.Contains(spells, data.UnitEnchantmentWraithForm)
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

// The nine-bit die has 171 wing, 171 breath and 170 skin outcomes.
// Retry a blocked face on the same die to preserve the odds and draw order.
func ChaosMutation(u StackUnit, roll func(int) int) data.UnitEnchantment {
	raw := u.GetRawUnit()
	for {
		switch roll(3) {
		case 0:
			if !raw.Flying && !raw.Sailing {
				return data.UnitEnchantmentChaosChannelsDemonWings
			}
		case 1:
			// Breath can replace a weak thrown attack, but no other ranged special.
			if raw.RangedAttackPower == 0 && raw.BaseGazeStrength() == 0 && !raw.HasAbility(data.AbilityFireBreath) && !raw.HasAbility(data.AbilityLightningBreath) && raw.GetAbilityValue(data.AbilityThrown) <= 3 {
				return data.UnitEnchantmentChaosChannelsFireBreath
			}
		case 2:
			return data.UnitEnchantmentChaosChannelsDemonSkin
		}
	}
}

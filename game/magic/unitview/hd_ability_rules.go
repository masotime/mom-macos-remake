package unitview

import (
	"fmt"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// AbilityLabel includes numeric auras without changing the icon key.
func AbilityLabel(a data.Ability) string {
	switch a.Ability {
	case data.AbilityResistanceToAll, data.AbilityHolyBonus:
		if a.Value > 0 {
			return fmt.Sprintf("%s +%g", a.Name(), a.Value)
		}
	case data.AbilityNonCorporeal:
		return "Non-Corporeal"
	}
	return a.Name()
}

// Keep rules shared between recruitment and both inspection screens.
// In particular, combat.defenseDice and spell targeting handle different
// kinds of immunity. A large pool of dice can still fail to stop a hit.
func abilityRule(a data.Ability) string {
	switch a.Ability {
	case data.AbilityMissileImmunity:
		return "Rolls 50 defense dice against arrows and sling stones. Some hits can still get through. Boulders and magical shots bypass this protection. If Weapon Immunity applies to the same shot, it takes priority."
	case data.AbilityWeaponImmunity:
		return "Gives at least 10 defense dice against ordinary weapons, including missiles and boulders. Magical weapons, heroes and fantastic creatures bypass this protection."
	case data.AbilityFireImmunity:
		return "Rolls 50 defense dice against fire damage, including Fire Breath and Immolation. A powerful hit can still cause damage."
	case data.AbilityColdImmunity:
		return "Rolls 50 defense dice against cold damage. A powerful hit can still cause damage."
	case data.AbilityMagicImmunity:
		return "Blocks most hostile spells and magical touches. Against magical shots, the unit rolls 50 defense dice and can still take damage. Poison and unblockable attacks can get through."
	case data.AbilityDeathImmunity:
		return "Protects against Death magic, fear, Life Steal, Death Touch and Death Gaze. The ordinary damage from a Death creature’s attack can still get through."
	case data.AbilityStoningImmunity:
		return "Prevents petrification from touch, gaze and spell effects. The attack itself can still deal damage."
	case data.AbilityPoisonImmunity:
		return "Prevents the extra damage from Poison Touch. The attack itself still resolves normally."
	case data.AbilityIllusionsImmunity:
		return "Sees invisible enemies and uses normal defense against illusion attacks. True Sight also lets the unit shoot into a Wall of Darkness."
	case data.AbilityInvisibility:
		return "Enemies without Illusions Immunity need to be adjacent to see this unit, cannot shoot at it and take a 10 percentage point penalty to hit it."
	case data.AbilityIllusion:
		return "Bypasses a defender’s normal armor. Wall protection still applies. A defender with Illusions Immunity rolls defense as usual."
	case data.AbilityLargeShield:
		return "Adds 2 defense dice against non-melee damage, including missiles, boulders and magical shots. Attacks that bypass defense also bypass the shield."
	case data.AbilityArmorPiercing:
		return "Halves the target’s defense dice, rounding down. Immunities and wall protection are applied afterward."
	case data.AbilityLongRange:
		return "Limits the distance penalty on physical shots to 10 percentage points, even at the far end of the battlefield."
	case data.AbilityToHit:
		return fmt.Sprintf("Adds %g percentage points to the chance of a hit on each attack die. Distance, equipment and other combat effects can modify that chance.", a.Value)
	case data.AbilityFirstStrike:
		return "When this unit starts melee, its first blow lands after opening attacks but before the counterattack. Figures it kills cannot strike back."
	case data.AbilityNegateFirstStrike:
		return "When defending, cancels the attacker’s First Strike. Breath, gaze and thrown attacks still happen before melee."
	case data.AbilityImmolation:
		return "Hits each enemy figure with a strength 4 fire attack when this unit strikes. A volley triggers it once. Magic Immunity stops it and Fire Immunity grants 50 defense dice."
	case data.AbilityPoisonTouch:
		return "Each striking figure forces a resistance roll for every point of poison, even on a miss. Each failed roll costs 1 HP. Poison Immunity stops this effect. Magic Immunity alone does not."
	case data.AbilityCauseFear:
		return "In melee, enemy figures that fail a resistance check can lose their chance to strike. Death Immunity, Magic Immunity and Charmed protect against fear."
	case data.AbilityDeathTouch, data.AbilityStoningTouch, data.AbilityLifeSteal, data.AbilityDeathGaze, data.AbilityStoningGaze:
		opening := "Each striking figure forces a resistance check, even on a miss."
		if a.Ability == data.AbilityDeathGaze || a.Ability == data.AbilityStoningGaze {
			opening = "Before melee, each enemy figure makes a resistance check against the gaze."
		}
		if penalty := max(a.Value, -a.Value); penalty > 0 {
			opening += fmt.Sprintf(" Subtract %g from resistance.", penalty)
		}
		switch a.Ability {
		case data.AbilityStoningGaze, data.AbilityStoningTouch:
			return opening + " Failure petrifies a figure permanently. Stoning Immunity or Magic Immunity stops the effect."
		case data.AbilityLifeSteal:
			return opening + " Each point by which the roll exceeds resistance drains 1 HP and heals the attacker. Death Immunity or Magic Immunity prevents this."
		default:
			return opening + " Failure costs a figure’s worth of HP. Death Immunity or Magic Immunity stops the effect."
		}
	case data.AbilityDispelEvil:
		return "Each strike forces a Chaos or Death creature to resist at a penalty of 4, or 9 if undead. Failure destroys a figure permanently. Magic Immunity prevents this effect."
	case data.AbilityRegeneration:
		return "Heals 1 HP on the unit’s combat turn and restores survivors to full health after battle. If its side wins, even a unit killed by ordinary damage can return."
	case data.AbilityWallCrusher:
		return "While assaulting a city, each attack on a wall square has a 50% chance to breach it from the next square, or 25% from farther away. You can target an empty wall section."
	case data.AbilityHealer:
		return "Each turn, eligible units on this tile recover an extra fifth of their maximum HP, rounded down. Multiple healers do not stack. Undead and Death creatures cannot heal this way."
	case data.AbilityLucky:
		return "Adds 10 percentage points to hit and to block, and adds 1 to resistance."
	case data.AbilityCharmed:
		return "Adds 30 to effective resistance in combat and protects against fear. Attacks that bypass resistance can still harm this hero."
	case data.AbilityArmsmaster, data.AbilitySuperArmsmaster:
		return "Each turn, living normal troops on the hero’s tile gain the listed bonus XP. Only the highest Armsmaster bonus on a tile applies."
	case data.AbilityLegendary, data.AbilitySuperLegendary:
		return "Adds the listed amount to your wizard’s fame. This increases the gold discount on unit upkeep and helps attract new heroes."
	case data.AbilitySage, data.AbilitySuperSage:
		return "Adds the listed research points each turn. The bonus grows as the hero gains experience."
	case data.AbilityForester:
		return "The party crosses forest for 1 movement point. With a Mountaineer in the same party, it gains Pathfinding."
	case data.AbilityMountaineer:
		return "The party crosses mountains for 1 movement point but spends 3 on ordinary grassland. With a Forester in the same party, it gains Pathfinding."
	case data.AbilityPathfinding:
		return "The party crosses land for half a movement point per tile. Crossing water still requires suitable travel abilities or space aboard a ship."
	case data.AbilityResistanceToAll:
		return fmt.Sprintf("Gives friendly units +%g resistance in battle. Only the strongest bonus from Resistance to All or Prayermaster applies.", a.Value)
	case data.AbilityHolyBonus:
		return fmt.Sprintf("Adds %g to friendly melee strength and defense. A wizard’s army also gains this much resistance. Only the strongest Holy Bonus applies.", a.Value)
	case data.AbilityNonCorporeal:
		return "Can pass through city walls in combat. A party made entirely of non-corporeal units gains Pathfinding and can cross water."
	case data.AbilityMeld:
		return "Use Meld on a cleared magic node to claim its power. A Guardian Spirit leaves a ward that limits a rival’s chance of taking the node to 25%. Each attempt consumes one spirit, even if it fails."
	}
	return ""
}

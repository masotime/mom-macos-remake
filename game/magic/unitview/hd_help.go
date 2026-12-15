package unitview

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	helplib "github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// AbilityHelp resolves a topic identically in recruitment, garrisons and combat.
// HELP.LBX omits ranks and uses different spelling for some ability names.
func AbilityHelp(help *helplib.Help, ability data.Ability) []helplib.HelpEntry {
	name := ability.Name()
	if rule := abilityRule(ability); rule != "" {
		return []helplib.HelpEntry{{Headline: name, Text: rule}}
	}
	if ability.IsHeroAbility() {
		name, _, _ = strings.Cut(strings.TrimPrefix(name, "Super "), " +")
	}
	switch ability.Ability {
	case data.AbilityScouting:
		name = "Scouting"
	case data.AbilityFireBreath:
		name = "Fire Breath"
	case data.AbilityThrown:
		name = "Thrown"
	case data.AbilityFireballSpell:
		name = "Fire Ball Spell"
	case data.AbilityDoomBoltSpell:
		name = "Doombolt Spell"
	case data.AbilityCaster:
		name = "Caster"
	case data.AbilityLightningBreath:
		name = "Lightning Breath"
	case data.AbilityAgility, data.AbilitySuperAgility:
		return []helplib.HelpEntry{{Headline: ability.Name(), Text: "This hero gains a defense bonus that increases with experience. Super Agility increases the bonus by half, rounded down."}}
	case data.AbilityNoble:
		return []helplib.HelpEntry{{Headline: name, Text: "This hero needs no gold upkeep and adds 10 gold to your treasury each turn."}}
	case data.AbilityTransport:
		// No help record exists for ships.
		return []helplib.HelpEntry{{Headline: name, Text: "The number shows how many land units this ship can carry. Heroes need no berth. Each extra ship in the fleet takes one berth. All units count toward the limit of nine. Sail out of port, then move troops onto the ship. Select passengers with moves left to go ashore."}}
	}
	return help.GetEntriesByName(name)
}

// Champion is the highest rank of ordinary troops and also the middle
// rank for heroes. Only the latter should show the hero's diadem.
func rankArt(level units.ExperienceData) *ebiten.Image {
	if v, ok := level.(*units.HeroExperienceLevel); ok && *v == units.ExperienceChampionHero {
		return skin.Symbol("Hero Champion")
	}
	return skin.Symbol(level.Name())
}

func rankHelp(h *helplib.Help, level units.ExperienceData) []helplib.HelpEntry {
	index := 527
	if _, ok := level.(*units.HeroExperienceLevel); ok {
		index = 533
	}
	rows := h.GetEntries(index + level.ToInt())
	if len(rows) > 0 && strings.EqualFold(strings.ReplaceAll(rows[0].Headline, "-", ""), level.Name()) {
		return rows
	}
	return h.GetEntriesByName(level.Name())
}

// The three Chaos Channels and Warp Creature variants have identical
// HELP headings. Their effect IDs are stable even for translated titles.
func effectHelp(h *helplib.Help, e data.UnitEnchantment) []helplib.HelpEntry {
	for i := len(h.Entries) - 1; i >= 0; i-- {
		row := h.Entries[i]
		if row.LbxIndex == e.LbxIndex() && strings.EqualFold(row.Lbx, e.LbxFile()) {
			entries := h.GetEntries(i)
			// Preserve the spell record's artwork while explaining what the
			// granted ability does with the same rules as its own card row.
			var text string
			switch e {
			case data.UnitEnchantmentInvulnerability:
				text = "Grants Weapon Immunity and subtracts 2 damage after a figure rolls defense. Unblockable hits bypass that reduction."
			case data.UnitEnchantmentTrueSight:
				text = "Grants Illusions Immunity and lets the unit shoot into a Wall of Darkness."
			case data.UnitEnchantmentGuardianWind, data.UnitEnchantmentMagicImmunity, data.UnitEnchantmentInvisibility, data.UnitEnchantmentRegeneration, data.UnitEnchantmentCloakOfFear:
				if granted := e.Abilities(); len(granted) == 1 {
					text = abilityRule(granted[0])
				}
			}
			if text != "" && len(entries) > 0 {
				entries[0].Text = text
				return entries[:1]
			}
			return entries
		}
	}
	return h.GetEntriesByName(e.Name())
}

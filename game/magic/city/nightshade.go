package city

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

// NightshadeProtection describes the local defense, including deposits the
// town cannot currently use. Strength is shared by all dispel checks.
type NightshadeProtection struct {
	Building          building.Building
	Usable, Corrupted int
}

func (n NightshadeProtection) Active() int {
	if n.Building == building.BuildingNone {
		return 0
	}
	return n.Usable
}

func (n NightshadeProtection) Strength() int { return 100 * n.Active() }

// Nightshade reads current buildings and tiles so a sale, meteor or
// purification takes effect immediately.
func (c *City) Nightshade() NightshadeProtection { return c.nightshade(true) }

func (c *City) nightshade(includeInactive bool) NightshadeProtection {
	var n NightshadeProtection
	if c.Outpost || c.CatchmentProvider == nil {
		return n
	}
	for _, b := range []building.Building{
		building.BuildingShrine, building.BuildingTemple, building.BuildingParthenon, building.BuildingCathedral,
		building.BuildingSagesGuild, building.BuildingOracle, building.BuildingAlchemistsGuild,
		building.BuildingWizardsGuild, building.BuildingAnimistsGuild,
	} {
		if c.Buildings != nil && c.Buildings.Contains(b) {
			n.Building = b
			break
		}
	}
	// Turn processing can skip the catchment scan in unequipped towns.
	if n.Building == building.BuildingNone && !includeInactive {
		return n
	}
	for _, tile := range c.GetCatchmentArea() {
		if tile.RawBonus() != data.BonusNightshade {
			continue
		}
		if tile.GetBonus() == data.BonusNone {
			n.Corrupted++
		} else {
			n.Usable++
		}
	}
	return n
}

func (c *City) EffectiveNightshade() int {
	return c.nightshade(false).Active()
}

// A single cast can meet several defenses. Report what actually fired
// without having the UI reroll a Nightshade check.
type SpellCounters struct {
	Consecration, Ward, Nightshade bool
}

func (r SpellCounters) Blocked() bool {
	return r.Consecration || r.Ward || r.Nightshade
}

// Only hostile spells subject to automatic counters reach this point.
// Earthquake, for example, bypasses the check entirely.
func (c *City) CheckSpellCounters(spell spellbook.Spell, cost int, owner spellbook.RetortOwner) SpellCounters {
	r := SpellCounters{
		Consecration: (spell.Magic == data.ChaosMagic || spell.Magic == data.DeathMagic) && c.HasEnchantment(data.CityEnchantmentConsecration),
		Ward:         c.IsProtectedAgainst(spell.Magic),
	}
	if strength := c.nightshade(false).Strength(); strength > 0 {
		r.Nightshade = spellbook.RollDispelChance(spellbook.ComputeDispelChance(strength, cost, spell.Magic, owner))
	}
	return r
}

func (c *City) Counters(spell spellbook.Spell, cost int, owner spellbook.RetortOwner) bool {
	return c.CheckSpellCounters(spell, cost, owner).Blocked()
}

func (c *City) MaybeDispelNightshade() {
	c.dispelCurses(dice.IntN)
}

func (c *City) dispelCurses(roll func(int) int) {
	strength := c.nightshade(false).Strength()
	if strength == 0 {
		return
	}
	provider, _ := c.CityServices.(interface {
		DispelOwner(data.BannerType) spellbook.RetortOwner
	})
	var removed bool
	for _, e := range c.Enchantments.Values() {
		if e.Owner == c.GetBanner() {
			continue
		}
		s := c.CityServices.GetSpellByName(e.Enchantment.SpellName())
		if s.CastCost <= 0 {
			continue
		}
		var owner spellbook.RetortOwner
		if provider != nil {
			owner = provider.DispelOwner(e.Owner)
		}
		if roll(250) < spellbook.ComputeDispelChance(strength, s.CastCost, s.Magic, owner) {
			c.CancelEnchantment(e.Enchantment, e.Owner)
			removed = true
		}
	}
	if removed && c.Citizens() > 0 {
		c.UpdateUnrest()
	}
}

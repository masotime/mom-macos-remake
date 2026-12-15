package city

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func (c *City) EffectiveNightshade() int {
	if c.Outpost {
		return 0
	}
	for _, b := range []building.Building{
		building.BuildingShrine, building.BuildingTemple, building.BuildingParthenon, building.BuildingCathedral,
		building.BuildingSagesGuild, building.BuildingOracle, building.BuildingAlchemistsGuild,
		building.BuildingWizardsGuild, building.BuildingAnimistsGuild,
	} {
		if c.Buildings.Contains(b) {
			count := 0
			for _, tile := range c.GetCatchmentArea() {
				if tile.GetBonus() == data.BonusNightshade {
					count++
				}
			}
			return count
		}
	}
	return 0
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
	if plants := c.EffectiveNightshade(); plants > 0 {
		r.Nightshade = spellbook.RollDispelChance(spellbook.ComputeDispelChance(100*plants, cost, spell.Magic, owner))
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
	strength := 100 * c.EffectiveNightshade()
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

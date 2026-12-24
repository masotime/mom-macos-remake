package player

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

// SpellTradeValue is the price to this wizard, including whether the
// spell is already offered for research, in the library, or outside it.
func (p *Player) SpellTradeValue(s spellbook.Spell) int {
	if !p.Wizard.CanAcquireSpell(s) {
		return -1
	}
	cost := s.ResearchCost
	switch {
	case p.KnownSpells.Contains(s):
		return 0
	case p.ResearchCandidateSpells.Contains(s):
		return cost - cost/10
	case p.ResearchPoolSpells.Contains(s):
		return cost
	default:
		return cost + cost/2
	}
}

func (p *Player) sharesRealm(other *Player, s spellbook.Spell) bool {
	return s.Magic == data.ArcaneMagic || p.Wizard.MagicLevel(s.Magic) > 0 && other.Wizard.MagicLevel(s.Magic) > 0
}

func (p *Player) CanOfferSpell(to *Player, s spellbook.Spell) bool {
	return p.KnownSpells.Contains(s) && !to.KnownSpells.Contains(s) && p.sharesRealm(to, s) && to.Wizard.CanAcquireSpell(s)
}

// ExchangeSpells supplies both diplomatic offers and fortress loot.
// Roll against the whole shared-realm list in spell number order. A miss
// (including a duplicate or an unaffordable rarity) consumes a trial.
func (p *Player) ExchangeSpells(to *Player, minimum int, roll func(int) int) []spellbook.Spell {
	var pool []spellbook.Spell
	for _, s := range p.KnownSpells.Spells {
		if s.Valid() && s.Name != "Spell of Return" && !s.IsSpellOfMastery() && p.sharesRealm(to, s) && !to.KnownSpells.Contains(s) {
			pool = append(pool, s)
		}
	}
	if len(pool) == 0 {
		return nil
	}
	slices.SortStableFunc(pool, func(a, b spellbook.Spell) int { return cmp.Compare(a.Index, b.Index) })
	var offers []spellbook.Spell
	for attempts := 0; attempts < 100 && len(offers) < 10; attempts++ {
		i := roll(len(pool))
		s := pool[i]
		pool[i] = spellbook.Spell{}
		if s.Valid() && to.SpellTradeValue(s) >= minimum {
			offers = append(offers, s)
		}
	}
	return offers
}

package player

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

const baseMasteryResearch = 60000

// OrderResearchCandidates ranks the wizard's actual slots. Their order also
// determines the AI's fallback choice and which spell gets each die result.
// The HD book independently presents the current per-spell estimates.
func (p *Player) OrderResearchCandidates() {
	offers := p.ResearchCandidateSpells.Spells
	if len(offers) < 2 {
		return
	}
	power := 0
	if world, ok := p.GlobalEnchantmentsProvider.(interface{ ComputePower(*Player) int }); ok {
		power = world.ComputePower(p)
	}
	points := p.SpellResearchPerTurn(power)
	estimate := func(s spellbook.Spell) int {
		// 1.31 estimates one rate per realm using its first spell. Only
		// Skeletons and Magic Spirit qualify for Conjurer in this estimate.
		first := spellbook.Spell{Magic: s.Magic}
		if s.Magic == data.DeathMagic || s.Magic == data.ArcaneMagic {
			first.Section = spellbook.SectionSummoning
		}
		cost := s.ResearchCost
		if s.IsSpellOfMastery() {
			// The slot uses the catalog price even as the wizard's debt falls.
			cost = baseMasteryResearch
		}
		return cost / max(1, p.ComputeEffectiveResearchPerTurn(points, first))
	}
	slices.SortStableFunc(offers, func(a, b spellbook.Spell) int {
		return cmp.Compare(estimate(a), estimate(b))
	})
}

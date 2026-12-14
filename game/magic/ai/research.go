package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

// Only the planner passes a realm number where a spell number was
// expected. Zero looks up None and 1..5 look up Nature spells. Actual
// research still receives the selected spell's own bonuses.
func researchEstimate(p *player.Player, s spellbook.Spell) int {
	proxy := spellbook.Spell{Magic: data.NatureMagic}
	if s.Magic == data.NatureMagic {
		proxy.Magic = data.MagicNone
	}
	return s.ResearchCost * 100 / spellbook.ResearchIncome(&p.Wizard, proxy, 100)
}

func researchPenalty(p *player.Player, s spellbook.Spell, familiar bool, humanRealm data.MagicType, rate int) int {
	if s.AiGroup == 0 {
		return 0
	}
	cost := researchEstimate(p, s)
	value := cost
	// Spell groups are indices in the original spell database.
	combatSummon := 0
	switch s.AiGroup {
	case 16:
		combatSummon = 10
	case 35:
		combatSummon = 7
	case 59:
		combatSummon = 5
	case 81:
		combatSummon = 3
	}
	if familiar {
		value *= 4
	} else {
		if combatSummon != 0 {
			value /= 10
		}
		switch s.AiGroup {
		case 5, 12, 16, 17, 24, 31, 35, 36, 47, 55, 59, 60, 70, 77, 81, 82:
			value /= 5
		}
	}
	if combatSummon != 0 {
		if p.Objective == player.Militarist {
			value /= 2
		}
		if !familiar {
			value /= combatSummon
		}
	}
	switch s.Name {
	case "Consecration":
		if humanRealm == data.ChaosMagic || humanRealm == data.DeathMagic {
			value /= 2
		}
	case "Spell Ward", "Disenchant Area", "Disjunction":
		value /= 2
	case "Disenchant True", "Disjunction True", "Summon Hero":
		value /= 5
	case "Summoning Circle":
		value *= 2
	}
	if familiar {
		value *= 3
	}
	if cost/20 > rate {
		value *= 2
	}
	if cost/50 > rate {
		value *= 5
	}
	if cost > 0 {
		return max(1, value)
	}
	return 0
}

// The most expensive viable choice gets two chances. A cheap, novel
// category can get up to 52. A wholly unranked hand defaults to slot one.
func chooseResearch(p *player.Player, others []*player.Player, power int, roll func(int) int) {
	candidates := p.ResearchCandidateSpells.Spells
	if len(candidates) == 0 {
		p.PowerDistribution = player.PowerDistribution{Mana: .5, Skill: .5}
		return
	}
	humanRealm := data.MagicNone
	for _, other := range others {
		if other.IsHuman() {
			humanRealm = player.PrimaryRealm(other.Wizard)
			break
		}
	}
	rate := p.ComputeEffectiveResearchPerTurn(p.SpellResearchPerTurn(power), spellbook.Spell{Magic: data.NatureMagic})
	groups := make(map[int]bool)
	for _, s := range p.KnownSpells.Spells {
		groups[s.AiGroup] = true
	}
	penalties := make([]int, len(candidates))
	worst := 0
	for i, s := range candidates {
		penalties[i] = researchPenalty(p, s, groups[s.AiGroup], humanRealm, rate)
		worst = max(worst, penalties[i])
	}
	p.ResearchingSpell = candidates[0]
	if worst == 0 {
		return
	}
	total := 0
	for i, x := range penalties {
		if x > 0 {
			penalties[i] = 52 - x*50/worst
			total += penalties[i]
		}
	}
	draw := roll(total)
	for i, weight := range penalties {
		draw -= weight
		if draw < 0 {
			p.ResearchingSpell = candidates[i]
			return
		}
	}
}

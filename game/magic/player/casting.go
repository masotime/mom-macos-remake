package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

const ReserveLimit = 30000

// One-off awards are capped immediately. Monthly income has its own
// temporary headroom until the upkeep phase.
func (p *Player) AddGold(n int) { p.Gold = min(ReserveLimit, p.Gold+n) }
func (p *Player) AddMana(n int) { p.Mana = min(ReserveLimit, p.Mana+n) }

// CastingPayment resolves the two passes at the turn boundary. Fortress
// casters can help with the ending turn only. Spend new skill only when
// that investment completes the spell. The second result is skill left.
func CastingPayment(cost, mana, remaining, fortress, next int) (int, int) {
	paid := max(0, min(cost, mana, remaining+fortress))
	need := cost - paid
	if need > 0 && need <= next && need <= mana-paid {
		return cost, next - need
	}
	return paid, next
}

func (p *Player) OrderSpell(spell spellbook.Spell) {
	p.InterruptCastingSpell()
	if spell.Valid() {
		p.CastingCost = p.ComputeEffectiveSpellCost(spell, true)
		p.CastingSpell = spell
	}
}

// Spell Blast subtracts remaining cost from the original counter amount for
// the human and from the raw spell record for an AI. The latter is signed.
func (p *Player) SpellBlastPrice(computer bool) int {
	s := p.CastingSpell
	if !s.Valid() {
		return 0
	}
	base := s.CastCost
	if !computer {
		base = s.CounterCost(p.ComputeEffectiveSpellCost(s, true))
	}
	return base - p.RemainingSpellCost()
}

func (p *Player) RemainingSpellCost() int {
	if !p.CastingSpell.Valid() {
		return 0
	}
	return max(0, p.ComputeEffectiveSpellCost(p.CastingSpell, true)-p.CastingSpellProgress)
}

// AdvanceCasting runs after income, training and maintenance. Return true
// when the caller should resolve the spell and then clear its target.
func (p *Player) AdvanceCasting() bool {
	p.trainingFromDrain = 0
	nominal := p.ComputeCastingSkill()
	if !p.CastingSpell.Valid() {
		p.RemainingCastingSkill = nominal
		return false
	}
	left := p.RemainingSpellCost()
	if p.IsAI() && p.CastingSpell.Name == "Spell of Return" {
		// The DOS computer pays its entire base skill even with an
		// empty reserve. A final, affordable top-up is still possible.
		p.Mana = max(0, p.Mana-nominal)
		spent := min(nominal, left)
		p.CastingSpellProgress += spent
		left -= spent
		p.RemainingCastingSkill = 0
	}
	paid, available := CastingPayment(left, p.Mana, p.RemainingCastingSkill, p.FortressSkill(), nominal)
	p.RemainingCastingSkill = available
	p.IncreaseCastingSkillProgress(paid)
	return left == paid
}

// Project the trained value without changing the current turn's budget.
func (p *Player) SkillAfterTraining(power int) int {
	projected := Player{Wizard: p.Wizard, CastingSkillPower: p.CastingSkillPower + power}
	return projected.ComputeCastingSkill()
}

func (p *Player) InExile() bool {
	return p.Banished || p.CastingSpell.Name == "Spell of Return"
}

func (p *Player) MagicSuspended() bool {
	return p.InExile() || (p.GlobalEnchantments != nil && p.HasEnchantment(data.EnchantmentTimeStop))
}

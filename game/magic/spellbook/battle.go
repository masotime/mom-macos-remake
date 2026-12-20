package spellbook

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// BattleBook quotes wizard spells only. Unit spells, charges and overland
// casting have separate budgets. The army pays from these same two pools.
type BattleBook struct {
	SpellCaster
	Wizard         Wizard
	Skill, Reserve int
	UpkeepReserve  int
	Range          fraction.Fraction
	EvilOmens      bool
	Exiled         bool
}

func CombatMana(skill int, distance fraction.Fraction) int {
	if distance.Denominator <= 0 {
		return 0
	}
	return skill * distance.Numerator / distance.Denominator
}

// The next upkeep payment is only a warning. Tactical choices can be
// worth the risk, especially when the last fortress is at stake.
func (b BattleBook) upkeepShortfall(skill int) int {
	left := max(0, b.Reserve-CombatMana(skill, b.Range))
	return max(0, b.UpkeepReserve-left)
}

func reserveSkill(reserve int, distance fraction.Fraction) int {
	if distance.Numerator <= 0 {
		return 0
	}
	return max(0, reserve*distance.Denominator/distance.Numerator)
}

func AvailableCombatSkill(skill, reserve int, distance fraction.Fraction) int {
	return max(0, min(skill, reserveSkill(reserve, distance)))
}

func (b BattleBook) AvailableSkill() int {
	return AvailableCombatSkill(b.Skill, b.Reserve, b.Range)
}

// CanAfford uses the same range and entry cost as the tactical spellbook.
func (b BattleBook) CanAfford(s Spell) bool {
	return !b.Exiled && b.required(s) <= b.AvailableSkill()
}

// Classic checks the base price with Evil Omens when entering the
// power picker. Its actual infused price then skips the surcharge.
func (b BattleBook) required(s Spell) int {
	if b.EvilOmens && s.IsVariableCost() {
		s.OverrideCost = s.baseCost(false, true)
	}
	return b.ComputeEffectiveSpellCost(s, false)
}

// SPLMASTR uses two different limits. Skill can pay a discounted
// infusion. Reserve limits the raw extra power after the entry cost.
func (b BattleBook) extraPower(s Spell) int {
	if !s.IsVariableCost() {
		return 0
	}
	base := s.BaseCost(false)
	maxExtra := min(4*base, b.Skill*(100+SpellBonus(b.Wizard, s))/100, reserveSkill(b.Reserve, b.Range)-b.required(s))
	for extra := maxExtra; extra > 0; extra-- {
		s.OverrideCost = base + extra
		if b.ComputeEffectiveSpellCost(s, false) <= b.Skill {
			return extra
		}
	}
	return 0
}

func (b BattleBook) quote(s Spell, skill int) (price, detail string) {
	suffix := ""
	if s.IsVariableCost() && s.OverrideCost == 0 && b.extraPower(s) > 0 {
		suffix = "+"
	}
	price = fmt.Sprintf("%d%s MP", CombatMana(skill, b.Range), suffix)
	detail = fmt.Sprintf("%d%s skill", skill, suffix)
	return
}

// blockedBy explains the same entry check as CanAfford. Admission divides
// the reserve before checking the cost, so the minimum balance can be one
// point higher than the eventual rounded-down mana payment.
func (b BattleBook) blockedBy(s Spell) string {
	if b.Exiled {
		return "Banished"
	}
	need := b.required(s)
	skill := max(0, need-b.Skill)
	if b.Range.Numerator <= 0 || b.Range.Denominator <= 0 {
		return "Unavailable"
	}
	mana := max(0, (need*b.Range.Numerator+b.Range.Denominator-1)/b.Range.Denominator-b.Reserve)
	switch {
	case skill > 0 && mana > 0:
		return fmt.Sprintf("Short %d mana and %d skill", mana, skill)
	case skill > 0:
		return fmt.Sprintf("Short %d skill", skill)
	case mana > 0:
		return fmt.Sprintf("Short %d mana", mana)
	}
	return ""
}

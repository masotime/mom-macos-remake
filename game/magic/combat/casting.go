package combat

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func initialSkill(p ArmyPlayer) int {
	// Standalone arena players have no overland banishment state.
	if caster, ok := p.(interface{ ComputeCombatCastingSkill() int }); ok {
		return caster.ComputeCombatCastingSkill()
	}
	return p.ComputeCastingSkill()
}

func (army *Army) battleBook() spellbook.BattleBook {
	p := army.Player
	book := spellbook.BattleBook{
		SpellCaster: p, Wizard: p.GetWizard(), Skill: army.ManaPool,
		Reserve: p.GetMana(), Range: army.Range, UpkeepReserve: army.UpkeepReserve,
	}
	if wizard, ok := p.(interface{ InExile() bool }); ok {
		book.Exiled = wizard.InExile()
	}
	if world, ok := p.(interface{ EvilOmensActive() bool }); ok {
		book.EvilOmens = world.EvilOmensActive()
	}
	return book
}

// Wizard spells and unit charges have independent once-per-round limits.
// Keep the wizard book browsable when there is no unit choice. A caster
// with no affordable spell must not obstruct a unit that can still act.
func (army *Army) spellOptions(selected *ArmyUnit, defendingCity bool) (wizard, unit bool) {
	unit = selected != nil && selected.CanCast()
	if army.Casted || !unit {
		return !army.Casted, unit
	}
	book := army.battleBook()
	for _, sp := range army.Player.GetKnownSpells().CombatSpells(defendingCity).Spells {
		if book.CanAfford(sp) {
			return true, true
		}
	}
	return false, true
}

func (army *Army) availableSkill() int {
	return spellbook.AvailableCombatSkill(army.ManaPool, army.Player.GetMana(), army.Range)
}

// Pick strength before applying discounts. The classic AI spends full strength
// on bolts and uses a random number of five-point increments on three spells.
func (army *Army) infuseSpell(spell spellbook.Spell, roll func(int) int) spellbook.Spell {
	return infuse(spell, army.availableSkill(), roll)
}

func infuse(spell spellbook.Spell, limit int, roll func(int) int) spellbook.Spell {
	base := spell.BaseCost(false)
	if !spell.IsVariableCost() || base <= 0 {
		return spell
	}
	extra := min(4*base, max(0, limit-base))
	switch spell.Name {
	case "Life Drain", "Banish", "Counter Magic":
		extra = 5 * roll(extra/5+1)
	}
	spell.OverrideCost = base + extra
	return spell
}

type counterResult int

const (
	unopposed counterResult = iota
	counteredByArmy
	counteredByNode
)

func (model *CombatModel) payWizard(army *Army, spell spellbook.Spell, result counterResult) {
	cost := army.Player.ComputeEffectiveSpellCost(spell, false)
	if result == counteredByNode && spell.IsVariableCost() {
		// The node failure branch uses the infused total before discounts.
		cost = spell.Cost(false)
	}
	mana := spellbook.CombatMana(cost, army.Range)
	army.ManaPool = max(0, army.ManaPool-cost)
	army.Player.UseMana(mana)
	army.Casted = true
	model.RemoteUseMana(army, cost, mana)
}

// The payment callback consumes an item charge, the unit's own skill,
// or both wizard resources. Report the actual deduction, including the
// range and node rules, without quoting the spell a second time.
func (model *CombatModel) finishCounter(army *Army, caster *ArmyUnit, spell spellbook.Spell, result counterResult, pay func(bool)) {
	if army.IsAI() {
		pay(false)
		return
	}
	var cost string
	if caster == nil {
		skill, mana := army.ManaPool, army.Player.GetMana()
		pay(false)
		cost = fmt.Sprintf("Spent %d casting skill and %d mana.", skill-army.ManaPool, mana-army.Player.GetMana())
	} else {
		base := spell
		base.OverrideCost = 0
		charges, skill := caster.SpellCharges[base], caster.CastingSkill
		pay(false)
		if caster.SpellCharges[base] < charges {
			cost = fmt.Sprintf("%s spent one charge.", units.DisplayName(caster.Unit))
		} else {
			cost = fmt.Sprintf("%s spent %g casting skill.", units.DisplayName(caster.Unit), skill-caster.CastingSkill)
		}
	}
	source := "Counter Magic"
	if result == counteredByNode {
		source = "The " + model.Zone.GetMagic().String() + " node"
	}
	message := source + " stopped " + spell.DisplayName() + ".\n" + cost
	model.Events <- &CombatEventMessage{Message: message}
}

func (model *CombatModel) weakenCounter(army *Army) {
	if army.CounterMagic <= 0 {
		return
	}
	army.CounterMagic = max(0, army.CounterMagic-5)
	model.RemoteCounterMagic(army, army.CounterMagic)
	if army.CounterMagic == 0 {
		army.RemoveEnchantment(data.CombatEnchantmentCounterMagic)
		model.RemoteRemoveEnchantmentArmy(army, data.CombatEnchantmentCounterMagic)
	}
}

// DOS 1.31 reuses the counter slot variable for the wizard's range multiplier
// after a successful counter. Model just the valid slots of that 30-byte array.
func (model *CombatModel) weakenAtRange(army *Army) {
	var target *Army
	var enchantment data.CombatEnchantment
	switch int(army.Range.ToFloat() * 10) {
	case 5:
		target, enchantment = model.DefendingArmy, data.CombatEnchantmentWarpReality
	case 10:
		target, enchantment = model.AttackingArmy, data.CombatEnchantmentMetalFires
	case 15:
		target, enchantment = model.DefendingArmy, data.CombatEnchantmentHighPrayer
	case 20:
		model.weakenCounter(model.AttackingArmy)
		return
	case 25:
		target, enchantment = model.DefendingArmy, data.CombatEnchantmentEntangle
	default:
		return
	}
	if target.HasEnchantment(enchantment) {
		target.RemoveEnchantment(enchantment)
		model.RemoteRemoveEnchantmentArmy(target, enchantment)
	}
}

func (model *CombatModel) counterSpell(spell spellbook.Spell, army *Army, unit *ArmyUnit, roll func(int) int) counterResult {
	if unit != nil && unit.SpellCharges[spell] > 0 {
		// Web and Summon Demons bypass counters for both controllers.
		// In the AI loop Doom Bolt and Fireball are direct actions too.
		// Hero item charges and mana-backed spells still use the normal check.
		switch spell.Name {
		case "Web":
			if unit.Unit.HasAbility(data.AbilityWebSpell) {
				return unopposed
			}
		case "Summon Demons":
			if unit.Unit.HasAbility(data.AbilitySummonDemons) {
				return unopposed
			}
		case "Doom Bolt":
			if army.IsAI() && unit.Unit.HasAbility(data.AbilityDoomBoltSpell) {
				return unopposed
			}
		case "Fireball":
			if army.IsAI() && unit.Unit.HasAbility(data.AbilityFireballSpell) {
				return unopposed
			}
		}
	}
	wizard := army.Player.GetWizard()
	cost := spell.Cost(false)
	if unit == nil && !spell.IsVariableCost() {
		cost = army.Player.ComputeEffectiveSpellCost(spell, false)
	}
	succeeds := func(strength int) bool {
		return roll(250) < spellbook.ComputeDispelChance(strength, cost, spell.Magic, wizard)
	}
	opponent := model.GetOppositeArmyForPlayer(army.Player)
	if opponent.CounterMagic > 0 {
		blocked := succeeds(opponent.CounterMagic)
		if blocked && unit == nil {
			model.weakenAtRange(army)
		} else {
			model.weakenCounter(opponent)
		}
		if blocked {
			return counteredByArmy
		}
	}
	if node := model.Zone.GetMagic(); node != data.MagicNone && node != spell.Magic &&
		!wizard.RetortEnabled(data.RetortNodeMastery) && succeeds(50) {
		return counteredByNode
	}
	return unopposed
}

// CheckDispel is the wizard-only check used by standalone combat clients.
func (model *CombatModel) CheckDispel(spell spellbook.Spell, caster ArmyPlayer) bool {
	return model.counterSpell(spell, model.GetArmyForPlayer(caster), nil, dice.IntN) != unopposed
}

func combatDispelStrength(spell spellbook.Spell, army *Army, unit *ArmyUnit) int {
	strength := spell.Cost(false)
	if spell.Name == "Disenchant True" || spell.Name == "Dispel Magic True" {
		strength *= 3
	}
	if unit == nil && army.Player.GetWizard().RetortEnabled(data.RetortRunemaster) {
		strength *= 2
	}
	return strength
}

// A shortcut is safe only when there is one castable effect and no further
// choice of strength. Innate abilities always fire at their listed strength.
func (u *ArmyUnit) singleCast() (spellbook.Spell, bool) {
	var choice spellbook.Spell
	for s, n := range u.SpellCharges {
		if n <= 0 {
			continue
		}
		if choice.Valid() {
			return spellbook.Spell{}, false
		}
		choice = s
	}
	for _, s := range u.Spells.Spells {
		if s.Cost(false) > int(u.CastingSkill) {
			continue
		}
		if choice.Valid() && choice != s {
			return spellbook.Spell{}, false
		}
		choice = s
	}
	if choice.IsVariableCost() && int(u.CastingSkill) > choice.CastCost && (u.Unit.IsHero() || u.SpellCharges[choice] == 0) {
		return spellbook.Spell{}, false
	}
	return choice, choice.Valid()
}

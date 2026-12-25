package spellbook

import (
    "github.com/kazzmir/master-of-magic/game/magic/data"
    "github.com/kazzmir/master-of-magic/game/magic/dice"
)

type RetortOwner interface {
    RetortEnabled(retort data.Retort) bool
}

func HasMastery(owner RetortOwner, realm data.MagicType) bool {
    switch realm {
        case data.NatureMagic: return owner.RetortEnabled(data.RetortNatureMastery)
        case data.SorceryMagic: return owner.RetortEnabled(data.RetortSorceryMastery)
        case data.ChaosMagic: return owner.RetortEnabled(data.RetortChaosMastery)
    }
    return false
}

// The two resistance bonuses are additive. A node has no caster.
func DispelDifficulty(cost int, realm data.MagicType, caster RetortOwner) int {
    multiplier := 1
    if caster != nil {
        if caster.RetortEnabled(data.RetortArchmage) { multiplier++ }
        if HasMastery(caster, realm) { multiplier++ }
    }
    return max(0, cost) * multiplier
}

// 1.31 stores the larger of raw database cost and actual order price.
// A variable spell records the chosen strength before discounts.
func (s Spell) CounterCost(paid int) int {
    // Banishment writes the discounted return price into both cost fields.
    if s.Name == "Spell of Return" && paid > 0 { return paid }
    if s.OverrideCost > 0 { return s.OverrideCost }
    return max(s.CastCost, paid)
}

func ComputeDispelChance(strength int, cost int, realm data.MagicType, caster RetortOwner) int {
    if strength <= 0 { return 0 }
    return 250 * strength / (strength + DispelDifficulty(cost, realm, caster))
}

// The human global enchantment screen multiplies an already rounded
// threshold by the defender's retorts, using the attacking spell's realm.
// AI targeting takes a separate path with the usual resistance formula.
func GlobalDispelChance(action Spell, strength int, human bool, actor RetortOwner, target Spell, owner RetortOwner) int {
    if action.Name == "Disjunction True" { strength *= 3 }
    if human {
        if action.Name == "Spell Binding" { strength *= 20 }
        threshold := ComputeDispelChance(strength, target.CastCost, target.Magic, nil)
        return min(250, DispelDifficulty(threshold, action.Magic, owner))
    }
    if action.Name != "Spell Binding" && actor != nil && actor.RetortEnabled(data.RetortRunemaster) { strength *= 2 }
    return ComputeDispelChance(strength, target.CastCost, target.Magic, owner)
}

// Returns true if dispel is successful.
// The original game uses the check in multiples of 250, and not as a percentage (https://masterofmagic.fandom.com/wiki/Casting_Cost#Dispelling_Magic)
func RollDispelChance(chanceAgainst250 int) bool {
    return dice.IntN(250) < chanceAgainst250
}

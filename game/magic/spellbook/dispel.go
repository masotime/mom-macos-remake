package spellbook

import (
    "math/rand/v2"

    "github.com/kazzmir/master-of-magic/game/magic/data"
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

// Returns dispel chance against 250.
// TargetSpellCost may be either a base cost or an effective cost (https://masterofmagic.fandom.com/wiki/Casting_Cost#Dispelling_Magic)
// If checkTargetSpellOwnerRetorts is true, then Archmage and Mastery retorts will be taken into consideration for dispel resistance
// Runemaster is handled at the callsites where dispelling actually takes place
func ComputeDispelChance(dispelStrength int, targetSpellCost int, targetSpellRealm data.MagicType, targetSpellOwner RetortOwner) int {

    dispelResistanceModifier := 1

    if targetSpellOwner.RetortEnabled(data.RetortArchmage) {
        dispelResistanceModifier += 1
    }

    if HasMastery(targetSpellOwner, targetSpellRealm) {
        dispelResistanceModifier += 1
    }
    if dispelStrength <= 0 {
        return 0
    }

    // The original game uses the check in multiples of 250, and not as a percentage (https://masterofmagic.fandom.com/wiki/Casting_Cost#Dispelling_Magic)
    return (250 * dispelStrength) / (dispelStrength + (targetSpellCost * dispelResistanceModifier))
}

// Returns true if dispel is successful.
// The original game uses the check in multiples of 250, and not as a percentage (https://masterofmagic.fandom.com/wiki/Casting_Cost#Dispelling_Magic)
func RollDispelChance(chanceAgainst250 int) bool {
    return rand.N(250) < chanceAgainst250
}

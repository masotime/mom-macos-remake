package hero

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// A spell already on the hero isn't applied twice through an artifact.
// Credit the first equipped source when it supplies the effect.
func (h *Hero) spellSource(t *units.StatTrace, e data.UnitEnchantment, n int) int {
	if t != nil && n != 0 && !h.OverworldUnit.HasEnchantment(e) {
		for _, a := range h.Equipment {
			if a != nil && a.HasEnchantment(e) {
				return t.Add(a.Name+" · "+e.Name(), n)
			}
		}
	}
	return t.Spell(e, n)
}

func (h *Hero) talent(t *units.StatTrace, name string, super data.AbilityType, n int) int {
	if t != nil && n != 0 && h.HasAbility(super) {
		name = "Super " + name
	}
	return t.Add(name, n)
}

func (h *Hero) StatValue(k units.Stat, t *units.StatTrace) int {
	var n int
	switch k {
	case units.Melee:
		n = h.GetBaseMeleeAttackPower()
		for _, a := range h.Equipment {
			n += t.Item(a, a.StrengthFor(artifact.Melee))
		}
		for _, e := range h.GetEnchantments() {
			n += h.spellSource(t, e, h.MeleeEnchantmentBonus(e))
		}
		if h.GetRealm() == data.ChaosMagic && h.OverworldUnit.GlobalEnchantments.HasEnchantment(data.EnchantmentChaosSurge) {
			n += t.Add("Chaos Surge", 2)
		}
		n += h.talent(t, "Might", data.AbilitySuperMight, h.GetAbilityMelee())
	case units.Ranged:
		n = h.GetBaseRangedAttackPower()
		if n == 0 {
			return 0
		}
		attack := artifact.Missile
		if h.Unit.GetRangedAttackDamageType() == units.DamageRangedMagical {
			attack = artifact.MagicShot
			n += h.talent(t, "Arcane Power", data.AbilitySuperArcanePower, h.GetAbilityMagicRangedAttack())
		}
		for _, a := range h.Equipment {
			n += t.Item(a, a.StrengthFor(attack))
		}
		for _, e := range h.GetEnchantments() {
			n += h.spellSource(t, e, h.RangedEnchantmentBonus(e))
		}
	case units.Armor:
		n = h.GetBaseDefense()
		for _, a := range h.Equipment {
			if a != nil {
				n += t.Item(a, a.DefenseBonus())
			}
		}
		for _, e := range h.GetEnchantments() {
			n += h.spellSource(t, e, h.DefenseEnchantmentBonus(e))
		}
		n += h.talent(t, "Agility", data.AbilitySuperAgility, h.GetAbilityDefense())
	case units.Resist:
		n = h.GetBaseResistance()
		for _, a := range h.Equipment {
			if a != nil {
				n += t.Item(a, a.ResistanceBonus())
			}
		}
		for _, e := range h.GetEnchantments() {
			n += h.spellSource(t, e, h.ResistanceEnchantmentBonus(e))
		}
		n += h.talent(t, "Prayermaster", data.AbilitySuperPrayermaster, h.GetAbilityResistance())
	case units.Hits:
		return h.FigureHits(t)
	}
	return n
}

func (h *Hero) MeleeAccuracy(t *units.StatTrace) int {
	n := 30
	for _, item := range h.Equipment {
		n += t.Item(item, item.AccuracyFor(artifact.Melee))
	}
	n += t.Add("Rank", 10*((int(h.GetHeroExperienceLevel())+1)/3))
	if h.HasAbility(data.AbilityLucky) {
		n += t.Add("Lucky", 10)
	}
	if h.HasEnchantment(data.UnitEnchantmentHolyWeapon) {
		n += t.Spell(data.UnitEnchantmentHolyWeapon, 10)
	}
	return n + h.talent(t, "Blademaster", data.AbilitySuperBlademaster, h.GetAbilityToHit())
}

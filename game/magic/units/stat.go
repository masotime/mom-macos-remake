package units

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Stat numbers follow the inspection card from top to bottom.
type Stat int

const (
	Melee Stat = iota
	Ranged
	Armor
	Resist
	Hits
)

type Change struct {
	Source string
	Amount int
}

// A nil trace takes the normal gameplay path. The inspector requests a
// trace only while opening a report, never while drawing or rolling dice.
type StatTrace []Change

func (t *StatTrace) Add(source string, delta int) int {
	if t != nil && delta != 0 {
		for i, c := range *t {
			if c.Source == source {
				(*t)[i].Amount += delta
				return delta
			}
		}
		*t = append(*t, Change{source, delta})
	}
	return delta
}

func (t *StatTrace) Spell(e data.UnitEnchantment, n int) int {
	if t != nil && n != 0 {
		t.Add(e.Name(), n)
	}
	return n
}

func (t *StatTrace) Item(item *artifact.Artifact, n int) int {
	if t == nil || n == 0 || item == nil {
		return n
	}
	name := item.Name
	if name == "" {
		name = "Equipped item"
	}
	return t.Add(name, n)
}

type StatSource interface {
	StatValue(Stat, *StatTrace) int
	MeleeAccuracy(*StatTrace) int
}

// WeaponName is for display. Keep the serialized spelling "mythril" unchanged.
func WeaponName(w data.WeaponBonus) string {
	switch w {
	case data.WeaponMagic:
		return "Magic"
	case data.WeaponMythril:
		return "Mithril"
	case data.WeaponAdamantium:
		return "Adamantium"
	}
	return ""
}

func weaponPower(w data.WeaponBonus) int {
	switch w {
	case data.WeaponMythril:
		return 1
	case data.WeaponAdamantium:
		return 2
	}
	return 0
}

func (u *OverworldUnit) StatValue(k Stat, t *StatTrace) int {
	var n int
	switch k {
	case Melee:
		n = u.GetBaseMeleeAttackPower()
		if n == 0 {
			return 0
		}
		n += t.Add(WeaponName(u.WeaponBonus), weaponPower(u.WeaponBonus))
		for _, e := range u.Enchantments {
			n += t.Spell(e, u.MeleeEnchantmentBonus(e))
		}
	case Ranged:
		n = u.GetBaseRangedAttackPower()
		if n == 0 {
			return 0
		}
		if u.GetRangedAttackDamageType() == DamageRangedPhysical || u.GetRangedAttackDamageType() == DamageRangedBoulder {
			n += t.Add(WeaponName(u.WeaponBonus), weaponPower(u.WeaponBonus))
		}
		for _, e := range u.Enchantments {
			n += t.Spell(e, u.RangedEnchantmentBonus(e))
		}
	case Armor:
		n = u.GetBaseDefense() + t.Add(WeaponName(u.WeaponBonus), weaponPower(u.WeaponBonus))
		for _, e := range u.Enchantments {
			n += t.Spell(e, u.DefenseEnchantmentBonus(e))
		}
	case Resist:
		n = u.GetBaseResistance()
		for _, e := range u.Enchantments {
			n += t.Spell(e, u.ResistanceEnchantmentBonus(e))
		}
	case Hits:
		return u.FigureHits(t)
	}
	if (k == Melee || k == Ranged) && u.GetRealm() == data.ChaosMagic && u.GlobalEnchantments.HasEnchantment(data.EnchantmentChaosSurge) {
		n += t.Add("Chaos Surge", 2)
	}
	return n
}

// ReceivesArmyWeapons follows the base creature flag used for Holy Arms
// and Metal Fires. Chaos Channels changes the battle race, not that flag.
func ReceivesArmyWeapons(u StackUnit) bool {
	return !u.IsUndead() && u.GetRawUnit().Race != data.RaceFantastic
}

// 1.31 gives material accuracy to ordinary shots (including boulders),
// never to thrown, magical, gaze or breath attacks.
func weaponAttack(kind artifact.Attack) bool {
	return kind == artifact.Melee || kind == artifact.Missile || kind == artifact.OtherRanged
}

// MeleeAccuracy is in percentage points per die, before range and defender effects.
func (u *OverworldUnit) MeleeAccuracy(t *StatTrace) int {
	n := 30 + t.Add("Innate accuracy", int(u.GetAbilityValue(data.AbilityToHit)))
	n += t.Add("Rank", 10*max(0, int(u.GetExperienceLevel())-2))
	if u.HasAbility(data.AbilityLucky) {
		n += t.Add("Lucky", 10)
	}
	if u.WeaponBonus != data.WeaponNone {
		n += t.Add(WeaponName(u.WeaponBonus), 10)
	}
	if u.HasEnchantment(data.UnitEnchantmentHolyWeapon) {
		n += t.Spell(data.UnitEnchantmentHolyWeapon, 10)
	}
	return n
}

// AttackAccuracy follows the sheet's melee rating, then switches to the
// applicable item slot. Special attacks lose the weapon accuracy bonus.
func AttackAccuracy(u StackUnit, kind artifact.Attack, t *StatTrace) int {
	var n int
	if t == nil {
		n = u.GetToHitMelee()
	} else {
		n = u.MeleeAccuracy(t)
	}
	if kind != artifact.Melee {
		for _, item := range u.GetArtifacts() {
			n += t.Item(item, -item.AccuracyFor(artifact.Melee))
			if kind == artifact.Missile || kind == artifact.OtherRanged || kind == artifact.MagicShot {
				n += t.Item(item, item.AccuracyFor(kind))
			}
		}
	}
	if !weaponAttack(kind) {
		if u.HasEnchantment(data.UnitEnchantmentHolyWeapon) {
			n += t.Spell(data.UnitEnchantmentHolyWeapon, -10)
		}
		if u.GetWeaponBonus() != data.WeaponNone {
			n += t.Add(WeaponName(u.GetWeaponBonus()), -10)
		}
	}
	return n
}

package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Only a compatible attack slot supplies a weapon power. A hero's
// HasAbility also reports equipment in every other slot.
func (u *ArmyUnit) itemPower(kind artifact.Attack, power data.ItemAbility) bool {
	for _, item := range u.GetArtifacts() {
		if item.Supports(kind) && item.HasItemAbility(power) {
			return true
		}
	}
	return false
}

func (u *ArmyUnit) attackAbility(kind artifact.Attack, ability data.AbilityType, power data.ItemAbility) bool {
	if u.itemPower(kind, power) {
		return true
	}
	if !u.Unit.HasItemAbility(power) {
		return u.HasAbility(ability)
	}
	raw := u.Unit.GetRawUnit()
	return raw.HasAbility(ability)
}

// Accuracy includes battlefield modifiers that don't depend on a target.
// Range, counterattacks, concealment and enemy defense are applied next.
func (u *ArmyUnit) Accuracy(kind artifact.Attack, t *units.StatTrace) int {
	chance := units.AttackAccuracy(u.Unit, kind, t)
	if u.highPrayer() {
		chance += t.Add("High Prayer", 10)
	} else if u.prayer() {
		chance += t.Add("Prayer", 10)
	}
	if u.HasCurse(data.UnitCurseVertigo) {
		chance += t.Add("Vertigo", -20)
	}
	if !u.awaitingStats && u.Model.IsEnchantmentActive(data.CombatEnchantmentWarpReality, TeamEither) && u.GetRealm() != data.ChaosMagic {
		chance += t.Add("Warp Reality", -20)
	}

	return chance
}

func (u *ArmyUnit) attackChance(d *ArmyUnit, kind artifact.Attack, distance int, counter bool) int {
	chance := u.Accuracy(kind, nil)
	switch kind {
	case artifact.Melee:
		chance -= d.ToDefend(DamageModifiers{}) - 30
	case artifact.Missile, artifact.OtherRanged:
		penalty := distance / 3
		if u.HasAbility(data.AbilityLongRange) {
			penalty = min(penalty, 1)
		}
		chance -= penalty * 10
	}
	if d.IsInvisible() && !u.HasAbility(data.AbilityIllusionsImmunity) {
		chance -= 10
	}
	if counter {
		chance -= 10 * (u.Attacked / 2)
	}
	return max(10, chance)
}

func (u *ArmyUnit) GetCounterAttackToHit(d *ArmyUnit) int {
	return u.attackChance(d, artifact.Melee, 0, true)
}
func (u *ArmyUnit) GetToHitMelee(d *ArmyUnit) int {
	return u.attackChance(d, artifact.Melee, 0, false)
}

func ComputeRoll(strength, chance int) int {
	return combatRoll(strength, chance, dice.IntN)
}

// Attack and defense rolls succeed on the high faces of a d10. Callers
// apply the natural-ten floor to attacks only, before the roll.
func combatRoll(strength, chance int, roll func(int) int) int {
	n := 0
	for range strength {
		if roll(10) >= 10-chance/10 {
			n++
		}
	}
	return n
}

func blurHits(hits int, roll func(int) int) int {
	// The 1.31 loop rechecks the *remaining* total after each evasion.
	for i := 0; i < hits; i++ {
		if roll(10) == 9 {
			hits--
		}
	}
	return hits
}

func (u *ArmyUnit) strikeRolls(d *ArmyUnit, kind artifact.Attack, distance, figures, strength int, counter bool) []int {
	if strength <= 0 || figures <= 0 {
		return nil
	}
	chance := u.attackChance(d, kind, distance, counter)
	chaos := u.itemPower(kind, data.ItemAbilityChaos)
	blur := d.Model.IsEnchantmentActive(data.CombatEnchantmentBlur, d.controller()) && !d.HasAbility(data.AbilityIllusionsImmunity)
	rolls := make([]int, figures)
	for i := range rolls {
		switch {
		case chaos:
			rolls[i] = strength / 2
		case d.IsAsleep() || kind == artifact.Gaze && u.HasAbility(data.AbilityDoomGaze):
			rolls[i] = strength
		default:
			rolls[i] = ComputeRoll(strength, chance)
			if blur {
				rolls[i] = blurHits(rolls[i], dice.IntN)
			}
		}
	}
	return rolls
}

func (u *ArmyUnit) ComputeRangeDamage(d *ArmyUnit, distance int) int {
	rolls := u.strikeRolls(d, u.shotType(), distance, 1, u.GetRangedAttackPower(), false)
	if len(rolls) == 0 {
		return 0
	}
	return rolls[0]
}

func (u *ArmyUnit) ComputeMeleeDamage(d *ArmyUnit, fear int, counter bool) ([]int, bool) {
	rolls := u.strikeRolls(d, artifact.Melee, 0, u.Figures()-fear, u.GetMeleeAttackPower(), counter)
	return rolls, len(rolls) > 0
}

func (m *CombatModel) doThrowAttack(u, d *ArmyUnit) ([]int, bool) {
	if !u.HasAbility(data.AbilityThrown) {
		return nil, false
	}
	rolls := u.strikeRolls(d, artifact.Thrown, 0, u.Figures(), int(u.GetAbilityValue(data.AbilityThrown)), false)
	return rolls, len(rolls) > 0
}

// The combat and strategic rolls both read the power on the specific attack.
func (u *ArmyUnit) eldritchAttack(kind artifact.Attack) bool {
	return (kind == artifact.Melee || kind == artifact.Thrown || kind == artifact.Missile) &&
		(u.retained.eldritch || u.HasEnchantment(data.UnitEnchantmentEldritchWeapon))
}

func (u *ArmyUnit) strikeModifiers(d *ArmyUnit, kind artifact.Attack) DamageModifiers {
	mods := DamageModifiers{
		WallDefense:          u.Model.ComputeWallDefense(u, d),
		ArmorPiercing:        u.attackAbility(kind, data.AbilityArmorPiercing, data.ItemAbilityLightning),
		Illusion:             u.attackAbility(kind, data.AbilityIllusion, data.ItemAbilityPhantasmal),
		NegateWeaponImmunity: u.CanNegateWeaponImmunity(),
		EldritchWeapon:       u.eldritchAttack(kind),
		Unblockable:          d.IsAsleep() || u.itemPower(kind, data.ItemAbilityChaos),
	}
	switch kind {
	case artifact.Melee:
		mods.Magic = u.GetRealm()
	case artifact.MagicShot:
		mods.Magic = u.GetRangedMagicRealm()
	case artifact.Gaze:
		switch {
		case u.HasAbility(data.AbilityDoomGaze):
			mods.Magic, mods.Unblockable = data.ChaosMagic, true
		case u.HasAbility(data.AbilityStoningGaze):
			mods.Magic = data.NatureMagic
		default:
			mods.Magic = data.DeathMagic
		}
	}
	if u.HasAbility(data.AbilityCreateUndead) && !d.HasAbility(data.AbilityMagicImmunity) {
		mods.DamageType = DamageUndead
	}
	return mods
}

// Return the size of the defense pool before rolling for each figure.
// A spell and a unit's magical projectile have separate immunity rules.
func defenseDice(u UnitDamage, typ units.Damage, source DamageSource, p DamageModifiers) int {
	if p.Unblockable {
		return 0
	}
	if source != DamageSourceSpell && u.IsAsleep() {
		return 0
	}
	if p.Illusion && !u.HasAbility(data.AbilityIllusionsImmunity) {
		return p.WallDefense
	}
	melee := typ == units.DamageMeleePhysical
	magic := p.Magic
	if typ == units.DamageImmolation || typ == units.DamageFire && magic == data.MagicNone {
		magic = data.ChaosMagic
	}
	if typ == units.DamageCold {
		magic = data.NatureMagic
	}
	dice := u.GetDefense()
	if melee {
		if (magic == data.ChaosMagic || magic == data.DeathMagic) && u.HasEnchantment(data.UnitEnchantmentBless) {
			dice += 3
		}
	} else {
		dice = GetDefenseFor(u, magic)
		if u.HasAbility(data.AbilityLargeShield) {
			dice += 2
		}
	}
	if p.ArmorPiercing {
		dice /= 2
	}
	weapon := source == DamageSourceNormal && !p.NegateWeaponImmunity && (melee || typ == units.DamageRangedBoulder || typ == units.DamageRangedPhysical) && u.HasAbility(data.AbilityWeaponImmunity)
	switch {
	case weapon:
		dice = max(10, dice)
	case typ == units.DamageRangedPhysical && u.HasAbility(data.AbilityMissileImmunity):
		dice = 50
	case (typ == units.DamageFire || typ == units.DamageImmolation) && u.HasAbility(data.AbilityFireImmunity):
		dice = 50
	case typ == units.DamageCold && u.HasAbility(data.AbilityColdImmunity):
		dice = 50
	case !melee && source != DamageSourceSpell && magic == data.DeathMagic:
		// Death immunity stops the special effect. Only Magic Immunity
		// or Righteousness grants 50 dice against the underlying shot.
		if u.HasAbility(data.AbilityMagicImmunity) || u.HasEnchantment(data.UnitEnchantmentRighteousness) {
			dice = 50
		}
	case !melee && (magic != data.MagicNone || typ == units.DamageRangedMagical) && u.IsMagicImmune(magic):
		dice = 50
	}
	return max(0, dice+p.WallDefense)
}

func ComputeDefense(u UnitDamage, typ units.Damage, source DamageSource, p DamageModifiers) int {
	return ComputeRoll(defenseDice(u, typ, source, p), u.ToDefend(p))
}

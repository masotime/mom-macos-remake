package combat

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Until both melee orders have resolved, losses from a regular strike
// cannot suppress the simultaneous counter. Keep the three causes apart
// even for lethal overkill. They decide whether a corpse can be raised.
type wounds [3]int

func (w wounds) total() int { return w[0] + w[1] + w[2] }
func (w wounds) survivors(u *ArmyUnit) int {
	return max(0, (u.GetHealth()-w.total()+u.GetFullHitPoints()-1)/u.GetFullHitPoints())
}
func (w wounds) commit(m *CombatModel, d *ArmyUnit) int {
	n := min(w.total(), d.GetHealth())
	for kind, hurt := range w {
		if hurt > 0 {
			d.TakeDamage(hurt, DamageType(kind))
			m.RemoteDamage(d, DamageType(kind), hurt)
		}
	}
	if n > 0 && m.outcomeVisible(d) {
		m.AddLogEvent(fmt.Sprintf("%s %v damage. HP now %v", d.action("takes", "take"), n, d.GetHealth()))
	}
	return n
}

func (w *wounds) record(a, d *ArmyUnit, label string, kind DamageType, n int, notify func(*ArmyUnit, *ArmyUnit, int)) {
	w[kind] += n
	notify(a, d, n)
	if a.Model.outcomeVisible(a) && a.Model.outcomeVisible(d) {
		a.Model.AddLogEvent(fmt.Sprintf("%s %s on %v for %v", a.action("uses", "use"), label, units.DisplayName(d.Unit), n))
	}
}

func drainOrNormal(a, d *ArmyUnit) DamageType {
	if a.HasAbility(data.AbilityCreateUndead) && !d.HasAbility(data.AbilityMagicImmunity) {
		return DamageUndead
	}
	return DamageNormal
}

func touchPenalty(a *ArmyUnit, ability data.AbilityType) int {
	n := int(a.GetAbilityValue(ability))
	return max(n, -n)
}

// A touch and its underlying strike resolve separately. Show a save even
// when the strike kills the defender, without suppressing the attempt.
func (m *CombatModel) resistedAttack(a, d *ArmyUnit, label, caption string, save int) {
	if m.outcomeVisible(a) {
		m.reportOutcome(d, caption, fmt.Sprintf("%s %s (save %d vs d10)", d.action("resists", "resist"), label, save))
	}
}

// Elemental and item attacks use the same resistance checks as an
// innate ability. Poison has its own strength and ignores Magic Immunity.
func (w *wounds) touches(a, d *ArmyUnit, kind artifact.Attack, count int, roll func(int) int) {
	if count <= 0 {
		return
	}
	m := a.Model
	apply := func(label string, kind DamageType, amount, save int, notify func(*ArmyUnit, *ArmyUnit, int)) {
		if amount > 0 {
			w.record(a, d, label, kind, amount, notify)
			return
		}
		notify(a, d, 0)
		m.resistedAttack(a, d, label, label+" resisted", save)
	}
	touch := func(label string, kind DamageType, realm data.MagicType, penalty, attempts, damage int, notify func(*ArmyUnit, *ArmyUnit, int)) {
		resist := GetResistanceFor(d, realm) - penalty
		n := 0
		for range attempts {
			if roll(10)+1 > resist {
				n++
			}
		}
		apply(label, kind, n*damage, resist, notify)
	}
	if !d.HasAbility(data.AbilityMagicImmunity) {
		hitPoints := d.GetFullHitPoints()
		if (d.GetRealm() == data.ChaosMagic || d.GetRealm() == data.DeathMagic) && a.attackAbility(kind, data.AbilityDispelEvil, data.ItemAbilityHolyAvenger) {
			penalty := 4
			if d.IsUndead() {
				penalty = 9
			}
			touch("Dispel Evil", DamageIrreversable, data.LifeMagic, penalty, count, hitPoints, m.Observer.DispelEvilTouchAttack)
		}
		if !d.HasAbility(data.AbilityStoningImmunity) && a.attackAbility(kind, data.AbilityStoningTouch, data.ItemAbilityStoning) {
			penalty := touchPenalty(a, data.AbilityStoningTouch)
			if a.itemPower(kind, data.ItemAbilityStoning) {
				penalty++
			}
			touch("Stoning Touch", DamageIrreversable, data.NatureMagic, penalty, count, hitPoints, m.Observer.StoningTouchAttack)
		}
		if !d.HasAbility(data.AbilityDeathImmunity) {
			if a.attackAbility(kind, data.AbilityDeathTouch, data.ItemAbilityDeath) {
				penalty := touchPenalty(a, data.AbilityDeathTouch)
				if a.itemPower(kind, data.ItemAbilityDeath) {
					penalty += 3
				}
				touch("Death Touch", DamageNormal, data.DeathMagic, penalty, count, hitPoints, m.Observer.DeathTouchAttack)
			}
			if a.attackAbility(kind, data.AbilityLifeSteal, data.ItemAbilityVampiric) {
				save := GetResistanceFor(d, data.DeathMagic) - touchPenalty(a, data.AbilityLifeSteal)
				drained := 0
				for range count {
					points := max(0, roll(10)+1-save)
					if points > 0 {
						m.drainHealing(a, points)
					}
					drained += points
				}
				apply("Life Steal", DamageUndead, drained, save, m.Observer.LifeStealTouchAttack)
			}
		}
		if a.itemPower(kind, data.ItemAbilityDestruction) {
			touch("Destruction", DamageIrreversable, data.ChaosMagic, 0, count, hitPoints, m.Observer.DestructionAttack)
		}
	}
	if a.HasAbility(data.AbilityPoisonTouch) && !d.HasAbility(data.AbilityPoisonImmunity) {
		attempts := int(a.GetAbilityValue(data.AbilityPoisonTouch)) * count
		if attempts > 0 {
			touch("Poison", drainOrNormal(a, d), data.MagicNone, 0, attempts, 1, m.Observer.PoisonTouchAttack)
		}
	}
}

func (w *wounds) immolate(a, d *ArmyUnit) {
	if a.HasAbility(data.AbilityImmolation) && !d.HasAbility(data.AbilityMagicImmunity) {
		w.record(a, d, "Immolation", DamageNormal, areaDamage(d, 4, units.DamageImmolation, 0), a.Model.Observer.ImmolationAttack)
	}
}

// Resolve one attack across the participating figures. A volley has one
// immolation effect. Touch attacks trigger even on a miss.
func (w *wounds) strike(a, d *ArmyUnit, kind artifact.Attack, typ units.Damage, rolls []int) int {
	if len(rolls) == 0 {
		return 0
	}
	w.immolate(a, d)
	w.touches(a, d, kind, len(rolls), dice.IntN)
	mods := a.strikeModifiers(d, kind)
	if kind == artifact.Breath {
		mods.Magic = data.ChaosMagic
		mods.ArmorPiercing = mods.ArmorPiercing || typ == units.DamageRangedMagical
	}
	amount := unitAttackDamage(d, rolls, typ, a.GetDamageSource(), mods, dice.IntN)
	w[mods.DamageType] += amount
	return min(amount, d.GetHealth())
}

// Each attacking figure starts its own sequence of defense rolls. After
// a block, only damage beyond a full figure's HP can be blocked again.
// Wounds on the front figure affect casualties when damage is committed.
// Keep overkill here because it also counts toward the cause of death.
func unitAttackDamage(d UnitDamage, rolls []int, typ units.Damage, source DamageSource, mods DamageModifiers, roll func(int) int) int {
	hp := d.GetMaxHealth() / max(1, d.GetCount())
	if hp <= 0 {
		return 0
	}
	block := !mods.Unblockable && !d.IsAsleep()
	defense, chance := 0, 0
	if block {
		defense, chance = defenseDice(d, typ, source, mods), d.ToDefend(mods)
	}
	amount := 0
	for _, hits := range rolls {
		for hits > 0 {
			if block {
				hits = d.ReduceInvulnerability(hits - combatRoll(defense, chance, roll))
			}
			if hits <= 0 {
				break
			}
			amount += min(hp, hits)
			hits -= hp
		}
	}
	return amount
}

func (u *ArmyUnit) gaze() bool {
	return u.HasAbility(data.AbilityStoningGaze) || u.HasAbility(data.AbilityDeathGaze) || u.HasAbility(data.AbilityDoomGaze)
}

// 1.31 has one short-range slot. Unlike an ordinary missile attack,
// this attack can neither be selected at a distance nor run out of shots.
func (u *ArmyUnit) shortRange() (data.AbilityType, int) {
	for _, ability := range []data.AbilityType{data.AbilityFireBreath, data.AbilityLightningBreath, data.AbilityThrown, data.AbilityDoomGaze} {
		if u.HasAbility(ability) {
			return ability, int(u.GetAbilityValue(ability))
		}
	}
	for _, ability := range []data.AbilityType{data.AbilityStoningGaze, data.AbilityDeathGaze} {
		if u.HasAbility(ability) {
			raw := u.Unit.GetRawUnit()
			power := raw.BaseGazeStrength()
			// Raised creatures can receive Black Channels. The extra
			// ranged point strengthens the strike, leaving the save alone.
			if u.HasEnchantment(data.UnitEnchantmentBlackChannels) {
				power++
			}
			return ability, u.attackPower(power+u.commonBonus(nil)+u.Model.GetLeadershipBonus(u)/2, nil)
		}
	}
	return data.AbilityNone, 0
}

// Each enemy figure makes one save per gaze, even against a multi-figure
// attacker. Only the underlying short-range strike scales with survivors.
func (w *wounds) gazeAt(a, d *ArmyUnit, figures int, counter bool) {
	if figures <= 0 || !a.gaze() {
		return
	}
	_, power := a.shortRange()
	if power <= 0 {
		return
	}
	m := a.Model
	gaze := func(realm data.MagicType, ability data.AbilityType, label string, kind DamageType, notify func(*ArmyUnit, *ArmyUnit, int)) {
		penalty := touchPenalty(a, ability)
		hits := 0
		for range d.Figures() {
			if FailsResistance(d, realm, -penalty, dice.IntN) {
				hits += d.GetFullHitPoints()
			}
		}
		if hits > 0 {
			w.record(a, d, label, kind, hits, notify)
			return
		}
		// The gaze still plays. Its separate magical strike and the melee
		// exchange can hurt even when every figure saved against the effect.
		notify(a, d, 0)
		m.resistedAttack(a, d, label, "Gaze resisted", effectiveResistance(d, realm)-penalty)
	}
	if !d.HasAbility(data.AbilityMagicImmunity) {
		if a.HasAbility(data.AbilityStoningGaze) && !d.HasAbility(data.AbilityStoningImmunity) {
			gaze(data.NatureMagic, data.AbilityStoningGaze, "Stoning Gaze", DamageIrreversable, m.Observer.StoneGazeAttack)
		}
		if a.HasAbility(data.AbilityDeathGaze) && !d.HasAbility(data.AbilityDeathImmunity) {
			gaze(data.DeathMagic, data.AbilityDeathGaze, "Death Gaze", DamageNormal, m.Observer.DeathGazeAttack)
		}
	}
	rolls := a.strikeRolls(d, artifact.Gaze, 0, figures, power, counter)
	hurt := w.strike(a, d, artifact.Gaze, units.DamageRangedMagical, rolls)
	if a.HasAbility(data.AbilityDoomGaze) {
		m.Observer.DoomGazeAttack(a, d, hurt)
	}
	if m.outcomeVisible(a) && m.outcomeVisible(d) {
		if a.HasAbility(data.AbilityDoomGaze) {
			m.AddLogEvent(fmt.Sprintf("%s Doom Gaze on %v for %d damage", a.action("uses", "use"), units.DisplayName(d.Unit), hurt))
		} else if hurt > 0 {
			m.AddLogEvent(fmt.Sprintf("%s %v with a gaze for %d damage", a.action("strikes", "strike"), units.DisplayName(d.Unit), hurt))
		}
	}
}

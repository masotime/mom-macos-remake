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
	if n > 0 {
		m.AddLogEvent(fmt.Sprintf("%v takes %v damage. HP now %v", d.Unit.GetName(), n, d.GetHealth()))
	}
	return n
}

func (w *wounds) record(a, d *ArmyUnit, label string, kind DamageType, n int, notify func(*ArmyUnit, *ArmyUnit, int)) {
	w[kind] += n
	notify(a, d, n)
	a.Model.AddLogEvent(fmt.Sprintf("%v uses %s on %v for %v", a.Unit.GetName(), label, d.Unit.GetName(), n))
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

// Elemental and item attacks use the same resistance checks as an
// innate ability. Poison has its own strength and ignores Magic Immunity.
func (w *wounds) touches(a, d *ArmyUnit, kind artifact.Attack, count int, roll func(int) int) {
	if count <= 0 {
		return
	}
	m := a.Model
	saves := func(realm data.MagicType, penalty, attempts int) int {
		resist := GetResistanceFor(d, realm) - penalty
		n := 0
		for range attempts {
			if roll(10)+1 > resist {
				n++
			}
		}
		return n
	}
	if !d.HasAbility(data.AbilityMagicImmunity) {
		hitPoints := d.GetFullHitPoints()
		if (d.GetRealm() == data.ChaosMagic || d.GetRealm() == data.DeathMagic) && a.attackAbility(kind, data.AbilityDispelEvil, data.ItemAbilityHolyAvenger) {
			penalty := 4
			if d.IsUndead() {
				penalty = 9
			}
			w.record(a, d, "Dispel Evil", DamageIrreversable, hitPoints*saves(data.LifeMagic, penalty, count), m.Observer.DispelEvilTouchAttack)
		}
		if !d.HasAbility(data.AbilityStoningImmunity) && a.attackAbility(kind, data.AbilityStoningTouch, data.ItemAbilityStoning) {
			penalty := touchPenalty(a, data.AbilityStoningTouch)
			if a.itemPower(kind, data.ItemAbilityStoning) {
				penalty++
			}
			w.record(a, d, "Stoning Touch", DamageIrreversable, hitPoints*saves(data.NatureMagic, penalty, count), m.Observer.StoningTouchAttack)
		}
		if !d.HasAbility(data.AbilityDeathImmunity) {
			if a.attackAbility(kind, data.AbilityDeathTouch, data.ItemAbilityDeath) {
				penalty := touchPenalty(a, data.AbilityDeathTouch)
				if a.itemPower(kind, data.ItemAbilityDeath) {
					penalty += 3
				}
				w.record(a, d, "Death Touch", DamageNormal, hitPoints*saves(data.DeathMagic, penalty, count), m.Observer.DeathTouchAttack)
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
				w.record(a, d, "Life Steal", DamageUndead, drained, m.Observer.LifeStealTouchAttack)
			}
		}
		if a.itemPower(kind, data.ItemAbilityDestruction) {
			w.record(a, d, "Destruction", DamageIrreversable, hitPoints*saves(data.ChaosMagic, 0, count), m.Observer.DestructionAttack)
		}
	}
	if a.HasAbility(data.AbilityPoisonTouch) && !d.HasAbility(data.AbilityPoisonImmunity) {
		attempts := int(a.GetAbilityValue(data.AbilityPoisonTouch)) * count
		w.record(a, d, "Poison", drainOrNormal(a, d), saves(data.MagicNone, 0, attempts), m.Observer.PoisonTouchAttack)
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
	// Damage from a new attack starts at the current front figure. The
	// defender gets fresh defense rolls as that attack crosses each figure.
	hp := d.GetFullHitPoints()
	front := d.GetLeadUnitHealth()
	amount := 0
	for _, n := range rolls {
		for n > 0 && amount < d.GetHealth() {
			if !mods.Unblockable {
				n = d.ReduceInvulnerability(n - ComputeDefense(d, typ, a.GetDamageSource(), mods))
			}
			if n <= 0 {
				break
			}
			taken := min(front, n)
			amount += taken
			front -= taken
			if front == 0 {
				front = hp
			}
			n -= taken
		}
	}
	w[mods.DamageType] += amount
	return amount
}

func (u *ArmyUnit) gaze() bool {
	return u.HasAbility(data.AbilityStoningGaze) || u.HasAbility(data.AbilityDeathGaze) || u.HasAbility(data.AbilityDoomGaze)
}

func (w *wounds) gazeAt(a, d *ArmyUnit, figures int) {
	if figures <= 0 || !a.gaze() {
		return
	}
	w.immolate(a, d)
	normal, permanent, _ := a.Model.doGazeAttack(a, d)
	w[DamageNormal] += normal
	w[DamageIrreversable] += permanent
	// The combined gaze has conventional strength as well as the two
	// saving throws. It alone gets the per-figure touch pass.
	if a.HasAbility(data.AbilityDoomGaze) {
		w.touches(a, d, artifact.OtherRanged, figures, dice.IntN)
	}
}

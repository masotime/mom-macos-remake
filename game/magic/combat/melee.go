package combat

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func (m *CombatModel) spendMelee(u *ArmyUnit) {
	// The cost is half the allowance rounded up to the next half-step,
	// before subtracting Entangle's penalty from the starting allowance.
	steps := u.Unit.CombatMovementSpeed(u.GetEnchantments()).Multiply(fraction.FromInt(2)).ToInt()
	cost := fraction.Make((steps+1)/2, 2)
	u.MovesLeft = fraction.Zero().Max(u.MovesLeft.Subtract(cost))
	m.RemoteUnitMovesLeft(u, u.MovesLeft)
}

// A crusher makes one percentile check for the square, even if an
// occupant absorbs every hit or Haste grants a second volley. Distance
// sets the threshold regardless of how the occupant was attacked.
const (
	distantBreach  = 25
	adjacentBreach = 50
)

func (m *CombatModel) breachThreshold(a *ArmyUnit, x, y int) int {
	if a.controller() != TeamAttacker || !m.ContainsWall(x, y) || !a.HasAbility(data.AbilityWallCrusher) {
		return 0
	}
	if max(abs(a.X-x), abs(a.Y-y)) > 1 {
		return distantBreach
	}
	return adjacentBreach
}

// Empty wall squares are their own targets. A nearby strike is always
// melee and preserves ammunition. Occupants take priority over the wall.
func (m *CombatModel) wallAttack(a *ArmyUnit, x, y int) int {
	threshold := m.breachThreshold(a, x, y)
	if threshold == 0 || m.GetUnit(x, y) != nil || a.IsAsleep() || a.MovesLeft.LessThanEqual(fraction.Zero()) {
		return 0
	}
	if threshold == distantBreach && (!a.CanRangeAttack() || a.GetRangedAttackPower() <= 0) {
		return 0
	}
	return threshold
}

func (m *CombatModel) crush(a *ArmyUnit, x, y int) {
	if threshold := m.breachThreshold(a, x, y); threshold > 0 && chance(threshold) && m.DestroyWall(x, y) {
		m.RemoteDestroyWall(x, y)
		a.Paths = make(map[image.Point]pathfinding.Path)
	}
}

func (m *CombatModel) meleeAttackWall(a *ArmyUnit, x, y int) {
	m.spendMelee(a)
	m.crush(a, x, y)
}

func strikes(u *ArmyUnit) int {
	if u.HasEnchantment(data.UnitEnchantmentHaste) {
		return 2
	}
	return 1
}

func (w *wounds) opening(a, d *ArmyUnit) {
	m := a.Model
	for range strikes(a) {
		if rolls, ok := m.doThrowAttack(a, d); ok {
			dealt := w.strike(a, d, artifact.Thrown, units.DamageThrown, rolls)
			m.Observer.ThrowAttack(a, d, dealt)
		}
		for _, ability := range []data.AbilityType{data.AbilityFireBreath, data.AbilityLightningBreath} {
			if !a.HasAbility(ability) {
				continue
			}
			typ, notify := units.DamageFire, m.Observer.FireBreathAttack
			if ability == data.AbilityLightningBreath {
				typ, notify = units.DamageRangedMagical, m.Observer.LightningBreathAttack
			}
			rolls := a.strikeRolls(d, artifact.Breath, 0, a.Figures(), int(a.GetAbilityValue(ability)), false)
			notify(a, d, w.strike(a, d, artifact.Breath, typ, rolls))
		}
	}
	w.gazeAt(a, d, a.Figures(), false)
}

func (w *wounds) melee(a, d *ArmyUnit, n, repeat int, counter bool) {
	if n <= 0 || repeat <= 0 || a.GetMeleeAttackPower() <= 0 {
		return
	}
	for range repeat {
		rolls := a.strikeRolls(d, artifact.Melee, 0, n, a.GetMeleeAttackPower(), counter)
		a.Model.Observer.MeleeAttack(a, d, rolls)
		w.strike(a, d, artifact.Melee, units.DamageMeleePhysical, rolls)
	}
}

func (m *CombatModel) fear(a, d *ArmyUnit) int {
	if !a.HasAbility(data.AbilityCauseFear) {
		return 0
	}
	n := d.CauseFear()
	m.Observer.CauseFear(a, d, n)
	return n
}

func (m *CombatModel) defeated(u *ArmyUnit) {
	if u.GetHealth() <= 0 {
		if m.outcomeVisible(u) {
			m.AddLogEvent(u.action("is killed", "are killed"))
		}
		m.KillUnit(u)
		m.Observer.UnitKilled(u)
	}
}

func (m *CombatModel) meleeAttack(a, d *ArmyUnit) (int, int) {
	m.spendMelee(a)
	var toDefender, toAttacker wounds
	toDefender.opening(a, d)
	if !d.IsAsleep() {
		toAttacker.gazeAt(d, a, toDefender.survivors(d), true)
	}

	wall := 0
	if !a.IsFlying() && !a.CanTeleport() && !m.InsideWallOfFire(a.X, a.Y) && m.InsideWallOfFire(d.X, d.Y) {
		wall = m.ApplyWallOfFireDamage(a)
	}
	if a.GetHealth() > 0 && toDefender.survivors(d) > 0 {
		// Both calls in the retail code check the attacker's Fear against the
		// defender. They roll independently, even when suppressing the attacker.
		n := toAttacker.survivors(a) - m.fear(a, d)
		remaining := strikes(a)
		if a.HasAbility(data.AbilityFirstStrike) && !d.HasAbility(data.AbilityNegateFirstStrike) {
			toDefender.melee(a, d, n, 1, false)
			remaining--
		}
		if !d.IsAsleep() {
			counter := toDefender.survivors(d) - m.fear(a, d)
			toAttacker.melee(d, a, counter, strikes(d), true)
		}
		toDefender.melee(a, d, n, remaining, false)
	}
	d.Attacked++
	m.crush(a, d.X, d.Y)
	inflicted := toDefender.commit(m, d)
	returned := toAttacker.commit(m, a)
	m.defeated(d)
	m.defeated(a)
	return inflicted, returned + wall
}

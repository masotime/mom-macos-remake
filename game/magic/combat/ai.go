package combat

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

type AIUnitActionsInterface interface {
	RangeAttack(attacker *ArmyUnit, defender RangeTarget)
	MeleeAttack(attacker *ArmyUnit, defender *ArmyUnit)
	MeleeAttackWall(attacker *ArmyUnit, x int, y int)
	MoveMagicVortex(vortex *MagicVortex, path pathfinding.Path)
	MoveUnit(unit *ArmyUnit, path pathfinding.Path)
	Teleport(unit *ArmyUnit, x, y int, merge bool)
	DoProjectiles()
}

func (m *CombatModel) acted(u *ArmyUnit) {
	if !m.GetArmyForTeam(u.controller()).Player.IsHuman() {
		m.aiImmobile = -1
	}
}

// A stationary neutral defender can guard a lair indefinitely. Only the
// neutral attacker is removed when four idle rounds have accumulated.
func (m *CombatModel) stuckRaid() bool {
	if m.aiImmobile <= 3 || m.CampaignDifficulty == nil || m.Remote != nil ||
		m.AttackingArmy.Player.GetWizard().Banner != data.BannerBrown {
		return false
	}
	m.AddLogEvent("The immobilized raiders disperse.")
	for len(m.AttackingArmy.units) > 0 {
		u := m.AttackingArmy.units[0]
		u.TakeDamage(u.GetHealth(), DamageNormal)
		m.doKillUnit(u)
	}
	return true
}

// A hero with no order waits until the other troops have had a chance.
// All waiting heroes use the same risk policy, even if the first one attacks.
type heroOrders struct {
	waiting              map[*ArmyUnit]bool
	reviewing, takeRisks bool
}

func (h *heroOrders) next(available []*ArmyUnit, idle bool) *ArmyUnit {
	if len(h.waiting) == 0 {
		return nil
	}
	if !h.reviewing {
		h.reviewing, h.takeRisks = true, idle
	}
	for _, u := range available {
		if h.waiting[u] {
			delete(h.waiting, u)
			if u.hasAction() && u.GetHealth() > 0 {
				return u
			}
		}
	}
	return nil
}

func (m *CombatModel) cautious(u *ArmyUnit) bool {
	return u.Unit.IsHero() && !m.GetArmyForTeam(u.controller()).heroes.takeRisks
}

// One activation may move and then attack, or strike twice. The target
// lasts only for that order. previousTarget separately influences the
// next scoring pass, even across turns.
type aiOrder struct {
	meleeTarget *ArmyUnit
}

// Report whether the unit performed an action. A waiting hero still has moves.
func (order *aiOrder) step(m *CombatModel, spells SpellSystem, actions AIUnitActionsInterface, u *ArmyUnit) bool {
	other := m.GetOppositeArmyForTeam(u.controller())
	if u.controller() == TeamDefender && !m.wallsAbandoned && !m.siegeOrdersSet {
		m.siegeOrdersSet = true
		m.wallsAbandoned = m.siegeHazard()
	}
	preferred := order.meleeTarget
	if preferred == nil || preferred.GetHealth() <= 0 || m.GetUnit(preferred.X, preferred.Y) != preferred ||
		!m.canMeleeAttack(u, preferred, false) {
		order.meleeTarget = nil
		var cast bool
		cast, preferred = m.tryUnitSpell(spells, u)
		if cast {
			actions.DoProjectiles()
			return true
		}

		u.chargeTarget = false
		if u.CanRangeAttack() {
			d := preferred
			if d == nil {
				d = m.chooseOpponent(u, other, true, false)
			}
			preferred = nil
			if d != nil && !(u.shotType() == artifact.Missile && d.HasAbility(data.AbilityMissileImmunity) &&
				u.GetMeleeAttackPower()*3 >= u.GetRangedAttackPower()*2) {
				u.previousTarget = d
				m.acted(u)
				m.RemoteRangeAttack(u, d)
				actions.RangeAttack(u, d)
				return true
			}
		}
	}
	var acted bool
	if preferred != nil {
		acted = m.followMeleeOrder(actions, u, other, preferred)
	} else {
		acted = doAIMovementPathfinding(m, actions, u, other)
	}
	if acted {
		order.meleeTarget = u.previousTarget
	} else {
		a := m.GetArmyForTeam(u.controller())
		if m.Remote == nil && a.IsAI() && u.Unit.IsHero() && !a.heroes.reviewing && u.hasAction() {
			if a.heroes.waiting == nil {
				a.heroes.waiting = make(map[*ArmyUnit]bool)
			}
			a.heroes.waiting[u] = true
		} else {
			u.MovesLeft = fraction.Zero()
			m.RemoteUnitMovesLeft(u, u.MovesLeft)
		}
	}
	return acted
}

func distanceTo(x, y int, d *ArmyUnit) int {
	return max(abs(x-d.X), abs(y-d.Y))
}

func heroAtRisk(u, d *ArmyUnit) bool {
	_, special := d.shortRange()
	attack := max(d.GetMeleeAttackPower(), special)
	return u.GetMeleeAttackPower() < d.GetDefense() || u.GetDefense() < attack*2/3
}

// The 1.31 routine assigns the most recent ranged strength, despite
// its name suggesting a total. This affects the decision to sally out.
func (m *CombatModel) lastShooter(a *Army) int {
	n := 0
	for _, u := range m.controlledUnits(a) {
		if u.CanRangeAttack() && u.GetRangedAttackPower() > 0 {
			n = u.GetRangedAttackPower()
		}
	}
	return n
}

func (m *CombatModel) holdWalls(u *ArmyUnit) bool {
	return !m.wallsAbandoned && u.controller() == TeamDefender && m.InsideAnyWall(u.X, u.Y)
}

// Set the order once per defending turn. An archer using its last shot
// cannot change it mid-turn. Once the defenders leave, they stay out.
func (m *CombatModel) siegeHazard() bool {
	if m.lastShooter(m.AttackingArmy) > 30 && m.lastShooter(m.DefendingArmy) == 0 {
		return true
	}
	for _, v := range m.MagicVortexes {
		if v.Team == TeamAttacker {
			return true
		}
	}
	return m.IsEnchantmentActive(data.CombatEnchantmentWrack, TeamAttacker) ||
		m.IsEnchantmentActive(data.CombatEnchantmentCallLightning, TeamAttacker) ||
		m.IsEnchantmentActive(data.CombatEnchantmentManaLeak, TeamAttacker) && m.DefendingArmy.Player.GetWizard().Banner != data.BannerBrown
}

// Target_Unit_Value uses the defense pool, not a rolled combat result.
// Wall of Fire is the exception: simulate one exposed figure without
// actually applying the damage.
// The original ranged field also holds thrown, breath and gaze attacks.
// A spent missile attack leaves that field empty.
func (u *ArmyUnit) rangedThreat() int {
	if u.CanRangeAttack() {
		return u.GetRangedAttackPower()
	}
	_, power := u.shortRange()
	return power
}

func (m *CombatModel) targetPriority(u, d *ArmyUnit, shoot bool) int {
	strength, kind, damage := u.GetMeleeAttackPower(), artifact.Melee, units.DamageMeleePhysical
	if shoot {
		strength, kind, damage = u.GetRangedAttackPower(), u.shotType(), u.GetRangedAttackDamageType()
	}
	p := u.strikeModifiers(d, kind)
	p.WallDefense = 0
	score := strength - defenseDice(d, damage, u.GetDamageSource(), p)
	if d.CanRangeAttack() && d.GetRangedAttackPower() > 0 {
		score += 2 + d.GetRangedAttackPower()/3
	}
	if d.HasCurse(data.UnitCurseConfusion) {
		score -= 10
	}
	if score > 0 {
		// The 1.31 backdrop threshold includes fallen temples.
		nodeOrTemple := m.Zone.GetMagic() != data.MagicNone || m.Zone.Encounter == ZoneFallenTemple
		if u.controller() == TeamDefender && nodeOrTemple && d.HasAbility(data.AbilityMeld) {
			score += 3
		} else if u.GetDefense()/2 > max(d.GetMeleeAttackPower(), d.rangedThreat()) {
			score -= 10
		}
	}
	if u.previousTarget == d {
		score += 10
	}
	if !shoot && u.controller() == TeamAttacker {
		if !u.CanTraverseWall() && m.InsideCityWall(d.X, d.Y) && !m.Tiles[d.Y][d.X].WallDestroyed {
			if m.IsCityWallGate(d.X, d.Y) {
				score += 5
			} else {
				score = -20
			}
		}
		if !u.IsFlying() && !u.CanTeleport() && m.InsideWallOfFire(d.X, d.Y) && !m.InsideWallOfFire(u.X, u.Y) {
			if fire(5, true).damage(u, ComputeRoll) > 1 {
				score = -20
			}
		}
	}
	close := !shoot && distanceTo(u.X, u.Y, d) <= u.MovesLeft.ToInt()
	if (close || shoot) && d.IsAsleep() {
		score += 20
	}
	if close {
		score += 25
	}
	return score
}

// A troop's innate Fireball or Doom Bolt enters the same contest as
// its ordinary attacks. An ordinary attack can win even on the same enemy.
type attackChoice struct {
	target *ArmyUnit
	score  int
	charge bool
}

func (b *attackChoice) consider(d *ArmyUnit, value int, shoot bool) {
	if b.target != nil && shoot && abs(value-b.score) <= 3 {
		if d.GetHealth() < b.target.GetHealth() {
			*b = attackChoice{target: d, score: max(b.score, value)}
		}
	} else if b.target == nil || value > b.score || (!shoot && value == b.score && d.GetHealth() > b.target.GetHealth()) {
		*b = attackChoice{target: d, score: value}
	}
}

func (m *CombatModel) chooseOpponent(u *ArmyUnit, other *Army, shoot, cautious bool) *ArmyUnit {
	return m.bestAttack(u, other, shoot, cautious, attackChoice{}).target
}

func (m *CombatModel) bestAttack(u *ArmyUnit, other *Army, shoot, cautious bool, choice attackChoice) attackChoice {
	own := m.GetArmyForTeam(u.controller())
	hold := !shoot && m.holdWalls(u)
	var candidates []*ArmyUnit
	for _, d := range m.controlledUnits(other) {
		if d == u || d.GetHealth() <= 0 || !m.IsInsideMap(d.X, d.Y) {
			continue
		}
		if shoot {
			if d.IsInvisible() || !m.canRangeAttack(u, d) {
				continue
			}
		} else {
			if !own.sees(d) || !m.canMeleeAttack(u, d, false) || (cautious && heroAtRisk(u, d)) {
				continue
			}
			if hold && !m.withinMeleeRange(u, d) && (m.IsCityWallGate(u.X, u.Y) || !m.InsideAnyWall(d.X, d.Y)) {
				continue
			}
		}
		candidates = append(candidates, d)
		choice.consider(d, m.targetPriority(u, d, shoot), shoot)
	}
	best := choice.target
	// In a siege the attacker skips the second pass over identical
	// targets, even when both of them are outside the town.
	if choice.charge || best == nil || (u.controller() == TeamAttacker && m.InsideAnyWall(TownCenterX, TownCenterY)) {
		return choice
	}
	// Prefer a nearer equivalent target, or concentrate melee attacks
	// on the equivalent target that a comrade has already engaged.
	raw, defense := best.Unit.GetRawUnit(), best.GetDefense()
	equivalent := func(d *ArmyUnit) bool {
		return raw.Equals(d.Unit.GetRawUnit()) && defense == d.GetDefense()
	}
	for _, d := range candidates {
		if equivalent(d) && distanceTo(u.X, u.Y, d) < distanceTo(u.X, u.Y, best) {
			best = d
		}
	}
	if !shoot {
		for _, friend := range m.controlledUnits(own) {
			if friend == u {
				break
			}
			if d := friend.previousTarget; d != nil && slices.Contains(candidates, d) && equivalent(d) {
				best = d
			}
		}
	}
	choice.target = best
	return choice
}

func (m *CombatModel) approach(u *ArmyUnit, actions AIUnitActionsInterface, goal func(image.Point) bool) bool {
	path, _ := m.route(u.X, u.Y, u, nil, goal)
	return m.advanceAlong(u, actions, path)
}

func (m *CombatModel) advanceAlong(u *ArmyUnit, actions AIUnitActionsInterface, path pathfinding.Path) bool {
	if len(path) < 2 {
		return false
	}
	v, left, n := u.travel(), u.MovesLeft, 1
	for n < len(path) {
		next, ok := v.advance(left, path[n-1], path[n])
		if !ok {
			break
		}
		left = next
		n++
	}
	if n <= 1 {
		return false
	}
	m.acted(u)
	m.RemoteMove(u, path[1:n])
	actions.MoveUnit(u, path[1:n])
	return true
}

func (m *CombatModel) blinkToward(actions AIUnitActionsInterface, u, d *ArmyUnit) bool {
	shortest := distanceTo(u.X, u.Y, d)
	var to image.Point
	for x := u.X - 10; x <= u.X+10; x++ {
		for y := u.Y - 10; y <= u.Y+10; y++ {
			dist := distanceTo(x, y, d)
			if dist < shortest && m.CanMoveTo(u, x, y, false) {
				to, shortest = image.Pt(x, y), dist
			}
		}
	}
	if shortest >= distanceTo(u.X, u.Y, d) {
		return false
	}
	m.acted(u)
	m.RemoteTeleport(u, to.X, to.Y)
	actions.Teleport(u, to.X, to.Y, u.HasAbility(data.AbilityMerging))
	return true
}

// Single-unit Auto and remote peers do not run the local second pass.
func (m *CombatModel) immediateRetry(u *ArmyUnit) bool {
	return m.aiImmobile >= 0 && (m.Remote != nil || !m.GetArmyForTeam(u.controller()).IsAI())
}

func doAIMovementPathfinding(m *CombatModel, actions AIUnitActionsInterface, u *ArmyUnit, other *Army) bool {
	if !m.IsInsideMap(u.X, u.Y) {
		return false
	}
	d := m.chooseOpponent(u, other, false, m.cautious(u))
	if d == nil && u.Unit.IsHero() && m.immediateRetry(u) {
		d = m.chooseOpponent(u, other, false, false)
	}
	return m.followMeleeOrder(actions, u, other, d)
}

func (m *CombatModel) followMeleeOrder(actions AIUnitActionsInterface, u *ArmyUnit, other *Army, d *ArmyUnit) bool {
	engage := func(target *ArmyUnit) bool {
		if m.withinMeleeRange(u, target) && m.canMeleeAttack(u, target, true) {
			m.acted(u)
			m.RemoteMeleeAttack(u, target)
			actions.MeleeAttack(u, target)
			return true
		}
		if u.CanTeleport() {
			return m.blinkToward(actions, u, target)
		}
		canStrike := func(p image.Point) bool {
			return distanceTo(p.X, p.Y, target) == 1 && m.canStrikeFrom(u, p.X, p.Y, target)
		}
		if m.Zone.Site != nil {
			// Price the complete route including the attack square. This
			// chooses a different approach when the last step is diagonal.
			dest := image.Pt(target.X, target.Y)
			path, _ := m.route(u.X, u.Y, u, target, func(p image.Point) bool { return p == dest })
			if n := len(path); n > 2 && canStrike(path[n-2]) {
				return m.advanceAlong(u, actions, path[:n-1])
			}
		}
		// A legal strike may still be possible from a deck or a gate
		// when the enemy stands on impassable ground.
		return m.approach(u, actions, canStrike)
	}
	// Even a failed search replaces the previous order.
	u.previousTarget = d
	if d != nil {
		if engage(d) {
			return true
		}
	}
	if u.CanTeleport() {
		return false
	}
	// A preferred target behind a closed gate can have no legal
	// approach. Finish the classic controller's unreachable gatekeeper
	// branch without identifying hidden defenders or bypassing the wall.
	if d != nil && u.controller() == TeamAttacker && other == m.DefendingArmy &&
		!u.CanTraverseWall() && !m.InsideCityWall(u.X, u.Y) && m.InsideCityWall(d.X, d.Y) {
		x, y := m.GetCityGateCoordinates()
		if m.IsCityWallGate(x, y) {
			guard := m.GetUnit(x, y)
			if guard != nil && guard != d && guard.controller() == TeamDefender &&
				m.AttackingArmy.sees(guard) && m.canMeleeAttack(u, guard, false) &&
				(!m.cautious(u) || m.immediateRetry(u) || !heroAtRisk(u, guard)) && engage(guard) {
				u.previousTarget = guard
				return true
			}
		}
	}
	if u.controller() == TeamDefender && m.InsideCityWall(u.X, u.Y) {
		x, y := m.GetCityGateCoordinates()
		return x >= 0 && m.GetUnit(x, y) == nil && m.approach(u, actions, func(p image.Point) bool { return p.X == x && p.Y == y })
	}
	if u.controller() == TeamAttacker && m.Zone.City != nil && !m.InsideTown(u.X, u.Y) {
		return m.approach(u, actions, func(p image.Point) bool { return m.InsideTown(p.X, p.Y) })
	}
	return false
}

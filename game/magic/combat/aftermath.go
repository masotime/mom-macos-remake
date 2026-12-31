package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"slices"
)

// Removal alone also represents a successful recall. Send the lethal hit
// before the removal so both peers and the campaign see a destroyed unit.
func (m *CombatModel) erase(u *ArmyUnit) {
	wounds{DamageIrreversable: 200}.commit(m, u)
	if m.outcomeVisible(u) {
		m.AddLogEvent(u.action("is destroyed", "are destroyed"))
	}
	m.RemoveUnit(u)
}

func (u *ArmyUnit) RaiseFromDead() { u.revive(false) }

func (u *ArmyUnit) revive(animate bool) {
	if u.HasEnchantment(data.UnitEnchantmentFlight) && u.flightFlag() {
		u.retained.flying = true
	}
	for _, e := range u.GetEnchantments() {
		u.retainTraits(e)
	}
	u.Enchantments, u.Curses = nil, nil
	u.ConfusionAction, u.confusionReversed = ConfusionActionNone, false
	u.WebHealth, u.extraHits, u.UndeadDamage, u.IrreversableDamage = 0, 0, 0, 0
	for _, e := range u.Unit.GetUpkeepEnchantments() {
		u.Unit.RemoveEnchantment(e)
	}
	damage := 0
	if !animate {
		if u.GetCount() == 1 {
			damage = u.GetMaxHealth() / 2
		} else {
			damage = (u.GetCount() - u.GetCount()/2) * u.Unit.GetFullHitPoints()
		}
	}
	u.Unit.AdjustHealth(u.GetDamage() - damage)
	u.NormalDamage = damage
	if u.Model != nil {
		u.ResetTurnData(u.Model)
		u.LastTurn = u.Model.CurrentTurn - 1
	}
}

func (u *ArmyUnit) regenerate() {
	u.Unit.AdjustHealth(u.GetDamage())
	u.NormalDamage, u.UndeadDamage, u.IrreversableDamage = 0, 0, 0
}

// AddNoncombatant keeps passengers, docked ships and Floating Islands in
// deployment order without making them selectable or valid spell targets.
func (army *Army) AddNoncombatant(u units.StackUnit) {
	army.deployed = append(army.deployed, &ArmyUnit{Unit: u, uninvolved: true})
}

// ExperienceRecipients uses the original roster, even after a recalled
// unit changes stacks. Never include replacements or newly raised troops.
func (army *Army) ExperienceRecipients() []units.StackUnit {
	var survivors []units.StackUnit
	for _, u := range army.deployed {
		if !u.Summoned && u.GetHealth() > 0 && u.GetRace() != data.RaceFantastic {
			survivors = append(survivors, u.Unit)
		}
	}
	return survivors
}

// Tally the original slots once. A lethal hit followed by a revival or a
// successful recall is not a casualty. Temporary control ends here.
func (m *CombatModel) survivors(army *Army, side Team) (alive, lost int) {
	won := m.FinishState.HoldsField(side)
	fled := side == TeamAttacker && m.FinishState == CombatStateAttackerFlee ||
		side == TeamDefender && m.FinishState == CombatStateDefenderFlee
	for _, u := range army.deployed {
		// 1.31 tallies experience from the controller at cleanup, even
		// when the enemy's unit is lost for good (Combat.c:16404).
		// Deployment stays in original slot order. Animate Dead changes which
		// army owns a casualty even after the raised unit leaves the field.
		raisedEnemy := u.animatedBy != nil && u.animatedBy != army
		owner := side
		if raisedEnemy {
			owner = m.GetTeamForArmy(u.animatedBy)
		}
		held := m.FinishState.HoldsField(owner)
		controlled := u.HasCurse(data.UnitCurseConfusion) || u.HasCurse(data.UnitCurseCreatureBinding) || u.HasCurse(data.UnitCursePossession)
		if !won && m.FinishState.HoldsField(u.controller()) && (raisedEnemy || controlled) {
			if army.Uncredited == nil {
				army.Uncredited = make(map[units.StackUnit]bool)
			}
			army.Uncredited[u.Unit] = true
		}
		if !held && u.HasCurse(data.UnitCurseConfusion) && u.GetHealth() > 0 {
			u.TakeDamage(u.GetHealth(), DamageNormal)
		}
		if u.uninvolved {
			u.Model, u.Team = m, side
			// The human Flee command also marks passengers and docked
			// ships as fleeing. The computer leaves those slots behind.
			escaping := fled && army.Player.IsHuman() && canEscape(u, m.protectedRetreat(army), dice.IntN)
			if !won && !escaping {
				u.Unit.AdjustHealth(-u.GetHealth())
				if fled {
					m.DiedWhileFleeing++
				}
			}
		}
		if u.HasCurse(data.UnitCurseCreatureBinding) || u.HasCurse(data.UnitCursePossession) {
			if !held && u.Team != owner {
				u.TakeDamage(200, DamageIrreversable)
			}
			u.Team = owner
		}
		dead := u.GetHealth() <= 0
		if dead && u.DeathReason() == DamageIrreversable {
			m.Erased[u.Unit] = true
		} else if (!dead || held && u.DeathReason() == DamageNormal) && u.HasAbility(data.AbilityRegeneration) {
			u.regenerate()
			if dead && !u.Summoned {
				army.RegeneratedUnits = append(army.RegeneratedUnits, u)
			}
		}
		if u.Summoned {
			// Count live battle slots after control and regeneration. Even
			// temporary troops use room during raising and the raze decision.
			if u.GetHealth() > 0 {
				m.SurvivingSummons++
				alive++
			}
			// The later cleanup still credits the loser's combat-only troops
			// as casualties and leaves no permanent unit on the map.
			u.Unit.AdjustHealth(-u.GetHealth())
			lost++
			continue
		}
		if won && raisedEnemy {
			if u.GetHealth() <= 0 {
				u.animatedBy.RaisedLosses = append(u.animatedBy.RaisedLosses, u.Unit)
			} else {
				// The animator may have recalled the unit or escaped with it.
				u.animatedBy.EscapedUndead = append(u.animatedBy.EscapedUndead, u.Unit)
			}
		}
		if u.GetHealth() <= 0 || u.Team != side {
			lost++
		} else {
			alive++
		}
	}
	army.KilledUnits = slices.DeleteFunc(army.KilledUnits, func(u *ArmyUnit) bool { return u.GetHealth() > 0 || m.Erased[u.Unit] })
	return
}

// A recall records the unit's team at cast time. Resolve both lists together
// after temporary control ends and both armies have settled their casualties.
// In 1.31 a winning regenerator stays on the field instead of returning home.
func (m *CombatModel) settleRecalls() {
	a, d := m.AttackingArmy, m.DefendingArmy
	pending := slices.Concat(a.RecalledUnits, d.RecalledUnits)
	a.RecalledUnits, d.RecalledUnits = nil, nil
	for _, u := range pending {
		if u.GetHealth() <= 0 || slices.Contains(m.UndeadUnits, u) {
			continue
		}
		if m.FinishState.HoldsField(u.Team) && u.HasAbility(data.AbilityRegeneration) {
			continue
		}
		owner := m.GetArmy(u)
		owner.RecalledUnits = append(owner.RecalledUnits, u)
	}
}

// Keep the original slot order even when kills occur in a different order.
// A surviving Animate Dead target already fights for its new owner.
func (m *CombatModel) raiseAfterBattle(winner, loser *Army, free int) {
	for _, u := range loser.deployed {
		if u.Summoned || u.GetHealth() <= 0 || !u.IsUndead() || m.GetArmy(u) != winner {
			continue
		}
		if free > 0 {
			m.Captured = append(m.Captured, u)
			free--
		} else {
			u.Unit.AdjustHealth(-u.GetHealth())
		}
	}
	mastery := winner.Player != nil && winner.Player.HasEnchantment(data.EnchantmentZombieMastery)
	for _, army := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		for _, u := range army.deployed {
			if free <= 0 {
				return
			}
			if u.Summoned || u.GetHealth() > 0 || u.Unit.IsHero() || m.Erased[u.Unit] {
				continue
			}
			switch {
			case army == loser && u.DeathReason() == DamageUndead && u.GetRealm() != data.DeathMagic:
				u.Unit.SetUndead()
				u.regenerate()
				m.UndeadUnits = append(m.UndeadUnits, u)
				army.KilledUnits = slices.DeleteFunc(army.KilledUnits, func(k *ArmyUnit) bool { return u == k })
			case mastery && u.DeathReason() == DamageNormal && u.GetRace() != data.RaceFantastic:
				m.ZombieSources = append(m.ZombieSources, u.Unit)
			default:
				continue
			}
			free--
		}
	}
}

// TacticalRelationLoss runs after revivals and before campaign transfers.
// DOS rolls for each fallen defender but resets the loss on every battle
// slot. A surviving last unit or even a dead temporary summon cancels it.
// Strategic combat puts the attackers last, so it never incurs this loss.
func (m *CombatModel) TacticalRelationLoss(roll func(int) int) int {
	loss := 0
	for _, u := range m.battleSlots() {
		loss = 0
		if u.Team != TeamDefender || u.Summoned || u.GetHealth() > 0 || slices.Contains(m.ZombieSources, u.Unit) {
			continue
		}
		if u.Unit.IsHero() {
			loss = 20
		} else {
			loss = 1 + roll(20)
		}
		if u.Unit.HasAbility(data.AbilityConstruction) || u.Unit.HasAbility(data.AbilityCreateOutpost) {
			loss += 1 + roll(10)
		}
	}
	return loss
}

func (m *CombatModel) FinishCombat(state CombatState) {
	m.FinishState = state
	m.Erased = make(map[units.StackUnit]bool)
	a, la := m.survivors(m.AttackingArmy, TeamAttacker)
	d, ld := m.survivors(m.DefendingArmy, TeamDefender)
	m.DefeatedAttackers, m.DefeatedDefenders = la, ld
	switch {
	case state.HoldsField(TeamAttacker):
		m.raiseAfterBattle(m.AttackingArmy, m.DefendingArmy, data.MaxUnitsInStack-a)
	case state.HoldsField(TeamDefender):
		m.raiseAfterBattle(m.DefendingArmy, m.AttackingArmy, data.MaxUnitsInStack-d)
	}
	m.settleRecalls()
	m.DefendingArmy.Cleanup()
	m.AttackingArmy.Cleanup()
	for _, cleanup := range m.Cleanups {
		cleanup()
	}
}

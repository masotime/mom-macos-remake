package game

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

type battleItems struct {
	recipient *player.Player
	pool      []*artifact.Artifact
	lost      int
}

func gatherItems(m *combat.CombatModel, strategic bool, attacker, defender *player.Player, attack, defense *player.UnitStack) battleItems {
	var b battleItems
	state := m.FinishState
	if !strategic {
		if state.HoldsField(combat.TeamAttacker) {
			b.recipient = attacker
		}
		if state.HoldsField(combat.TeamDefender) {
			b.recipient = defender
		}
	}
	if b.recipient != nil && b.recipient.IsNeutral() {
		b.recipient = nil
	}
	collect := func(p *player.Player, s *player.UnitStack) {
		for _, u := range s.Units() {
			h, ok := u.(*hero.Hero)
			if !ok {
				continue
			}
			if h.GetHealth() > 0 {
				// Regeneration or a tactical revival can undo the lethal hit.
				if h.Status == hero.StatusDead {
					h.SetStatus(hero.StatusEmployed)
				}
				continue
			}
			if m.Erased[u] || h.IsUndead() {
				h.SetStatus(hero.StatusUnavailable)
			}
			for i, item := range h.Equipment {
				if item == nil {
					continue
				}
				h.Equipment[i] = nil
				if p.IsHuman() && p != b.recipient {
					b.lost++
				}
				if !m.Erased[u] && b.recipient != nil && len(b.pool) < 18 {
					b.pool = append(b.pool, item)
				}
			}
		}
	}
	collect(defender, defense)
	collect(attacker, attack)
	return b
}

func (b battleItems) report() string {
	count, verb := b.lost, "lost"
	if b.recipient != nil && b.recipient.IsHuman() {
		count, verb = len(b.pool), "recovered"
	}
	if count == 0 {
		return ""
	}
	if count == 1 {
		return "1 artifact " + verb
	}
	return fmt.Sprintf("%d artifacts %s", count, verb)
}

func enlistBattleUnit(owner *player.Player, stack *player.UnitStack, u units.StackUnit) {
	u.SetX(stack.X())
	u.SetY(stack.Y())
	u.SetPlane(stack.Plane())
	u.SetBusy(units.BusyStatusNone)
	owner.AddUnitToStack(stack, owner.UpdateUnit(u))
}

// Animate Dead can transfer recruits in both directions. Enlist survivors
// before detaching the last original member of either company, since an
// empty stack loses its location and registration. Only report the victor's
// recruits. The other side can still take theirs home by retreat or recall.
func joinBattleRecruits(m *combat.CombatModel, winner, loser *player.Player, holding, withdrawing *player.UnitStack) []*combat.ArmyUnit {
	escaped := m.GetArmyForPlayer(loser).EscapedUndead
	for _, u := range escaped {
		enlistBattleUnit(loser, withdrawing, u)
	}
	raised := joinRaised(m, winner, loser, holding)
	for _, u := range escaped {
		winner.RemoveUnit(u)
	}
	return raised
}

// Recruits join this particular company before casualties are detached.
// This keeps the stack registered even if its last survivor is a newly
// animated enemy. The combat model has already reserved the living slots.
func joinRaised(m *combat.CombatModel, winner, loser *player.Player, stack *player.UnitStack) []*combat.ArmyUnit {
	if len(m.ZombieSources)+len(m.UndeadUnits)+len(m.Captured) == 0 {
		return nil
	}
	var raised []*combat.ArmyUnit
	x, y, plane := stack.X(), stack.Y(), stack.Plane()
	// Temporary guardian stacks retain two types. Both slots stay
	// reserved until settlement, even if a type fell in this battle.
	lair := m.Zone.Encounter != combat.ZoneNone && winner.IsNeutral() && !winner.OwnsStack(stack)
	enlist := func(u units.StackUnit) {
		if lair && !guardSlotAvailable(stack, u.GetRawUnit()) {
			return
		}
		enlistBattleUnit(winner, stack, u)
		raised = append(raised, &combat.ArmyUnit{Unit: u})
	}
	for _, a := range m.Captured {
		loser.RemoveUnit(a.Unit)
		enlist(a.Unit)
	}
	for _, a := range m.UndeadUnits {
		loser.RemoveUnit(a.Unit)
		enlist(a.Unit)
		a.Unit.AdjustHealth(a.Unit.GetDamage())
	}
	for range m.ZombieSources {
		enlist(units.MakeOverworldUnitFromUnit(units.Zombie, x, y, plane, winner.GetBanner(), winner.MakeExperienceInfo(), winner.MakeUnitEnchantmentProvider()))
	}
	return raised
}
